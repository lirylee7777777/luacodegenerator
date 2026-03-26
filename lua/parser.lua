require(".class")
require("parser")
require("token")
require("fmt")
require("strings")
require("types")
require("importer")
require("ast")

local VarType = {
    Var       = "var",       -- 普通类型
    Struct    = "struct",    -- 结构体类型
    Interface = "interface", -- 接口类型
    Array     = "array",     -- 数组/切片类型
    Func      = "func",      -- 函数类型
    Pointer   = "pointer",   -- 指针类型
}

---@type utils
local myUtils = require("myUtils")

---@class Parser : class
local Parser = Class("Parser")

-- Helper function for GoQualifier
local function GoQualifier(p)
    return p:Name()
end

-- Helper function for LuaQualifier
local function LuaQualifier(p)
    return p:Name()
end

---formatName
---@param name string
---@return string
local function formatName(name)
    name = strings.TrimPrefix(name, "*")
    if strings.Contains(name, ".") then
        local parts = strings.Split(name, ".")
        if #parts > 1 then
            name = parts[2]
        end
    end
    return name
end

---sortSlice 对切片进行排序
---@generic T
---@param slice T[]
---@param compare fun(a: T, b: T): boolean
---@return T[]
local function sortSlice(slice, compare)
    local result = {}
    for i, v in ipairs(slice) do
        result[i] = v
    end

    table.sort(result, compare)
    return result
end

---include
---@generic T
---@param value T
---@param array T[]
---@param eq fun(a: T, b: T): boolean
---@return boolean
local function include(value, array, eq)
    for _, v in ipairs(array) do
        if eq(v, value) then
            return true
        end
    end
    return false
end

---deduplication
---@generic T
---@param array T[]
---@param eq fun(a: T, b: T): boolean
---@return T[]
local function deduplication(array, eq)
    local newArray = {}
    for _, v in ipairs(array) do
        if not include(v, newArray, eq) then
            newArray[#newArray + 1] = v
        end
    end
    return newArray
end

---filter
---@generic T
---@param array T[]
---@param check fun(a: T, b: T[]): boolean
---@return T[]
local function filter(array, check)
    local newArray = {}
    for _, v in ipairs(array) do
        if (check(v, newArray)) then
            newArray[#newArray + 1] = v
        end
    end
    return newArray
end

---getMapValue
---@param tb table
---@param key any
local function getMapValue(tb, key)
    local pKey = fmt.Sprintf("%p", key)
    -- for k, v in pairs(tb) do
    --     local pK = fmt.Sprintf("%p", k)
    --     if pK == pKey then
    --         return v
    --     end
    -- end
    -- return nil
    return tb[pKey]
end

local InfoTypes = {}
local InfoDefs = {}

function Parser:Constructor()
    self.fset = token.NewFileSet()
    self.info = types.Info.NewFromTable({
        Types = {},
        Defs = {},
        Uses = {},
        Implicits = {},
        Selections = {},
    })
    self.config = types.Config.New()
    self.config.Importer = importer.ForCompiler(self.fset, "source", nil)
    self.config.DisableUnusedImportCheck = true
    self.config.IgnoreFuncBodies = true
    self.config.Error = function(error)
        self.errors[#self.errors + 1] = error
    end
    self.errors = {}

    -- Add circular reference detection (similar to Go version)
    self.processedTypes = {}
    self.processingStack = {}
end

---ParsePackage
---@param pkgPath string
---@return nil
---@return string|nil
function Parser:ParsePackage(pkgPath)
    -- Reset circular reference detection cache (similar to Go version line 45-47)
    self.processedTypes = {}
    self.processingStack = {}

    local pkgs, err = parser.ParseDir(self.fset, pkgPath, nil, parser.ParseComments)
    if err ~= nil then
        return nil, fmt.Errorf("failed to parse directory: %s", err)
    end

    ---@type ast.Package
    local astPkg = nil
    for name, pkg in pairs(pkgs) do
        if not strings.HasSuffix(name, "_test") and name ~= "main" then
            astPkg = pkg
            break
        end
    end

    if astPkg == nil then
        return nil, fmt.Errorf("no non-test package found in %s", pkgPath)
    end
    -- if #astPkg.Files == 0 then
    --     return nil, fmt.Errorf("package %s has no Go source files", pkgPath)
    -- end

    local files = {}
    local filePaths = {}
    for filename, file in pairs(astPkg.Files) do
        if not strings.HasSuffix(filename, "_test.go") then
            files[#files + 1] = file
            filePaths[#filePaths + 1] = filename
        end
    end

    local tpkg, err = self.config:Check(pkgPath, self.fset, files, self.info)
    if err ~= nil then
        self.errors[#self.errors + 1] = fmt.Errorf("type check error: %w", err)
    end

    for k, v in pairs(self.info.Types) do
        InfoTypes[fmt.Sprintf("%p", k)] = v
    end
    for k, v in pairs(self.info.Defs) do
        InfoDefs[fmt.Sprintf("%p", k)] = v
    end

    local pkgInfo = self:buildPackageInfo(astPkg, tpkg, filePaths)

    -- 先进行名称格式化（与Go版本一致：先格式化，再去重）
    for _, v in ipairs(pkgInfo.Types) do
        v.CommonInfo.Name = formatName(v.CommonInfo.Name)
        if v.StructInfo ~= nil then
            for _, field in ipairs(v.StructInfo.Fields) do
                field.CommonInfo.Name = formatName(field.CommonInfo.Name)
            end
            for _, method in ipairs(v.StructInfo.Methods) do
                method.CommonInfo.Name = formatName(method.CommonInfo.Name)
            end
        end
        if v.InterfaceInfo ~= nil then
            for _, method in ipairs(v.InterfaceInfo.Methods) do
                method.CommonInfo.Name = formatName(method.CommonInfo.Name)
            end
        end
    end

    local includeFun = function(a, b)
        return a.CommonInfo.Name == b.CommonInfo.Name
    end

    local filterFun = function(v, array)
        if v.CommonInfo == nil then
            return false
        end
        if include(v, array, includeFun) then
            return false
        end
        return true
    end

    -- 再去重（此时名称已经格式化，与Go版本一致）
    pkgInfo.Types = filter(pkgInfo.Types, filterFun)
    pkgInfo.Functions = filter(pkgInfo.Functions, filterFun)
    for _, v in ipairs(pkgInfo.Types) do
        if v.StructInfo ~= nil then
            v.StructInfo.Methods = filter(v.StructInfo.Methods, filterFun)
        end
        if v.InterfaceInfo ~= nil then
            v.InterfaceInfo.Methods = filter(v.InterfaceInfo.Methods, filterFun)
        end
    end

    return {
        Package = pkgInfo,
        Errors = self.errors,
    }, nil
end

---buildPackageInfo
---@param astPkg ast.Package
---@param tpkg types.Package
---@param filePaths string[]
function Parser:buildPackageInfo(astPkg, tpkg, filePaths)
    local pkgInfo = {
        Name = astPkg.Name,
        Path = tpkg:Path(),
        Types = {},
        Functions = {},
        Variables = {},
        Constants = {},
        Files = filePaths,
        Doc = "",
    }

    local names = {}
    for filename, file in pairs(astPkg.Files) do
        names[#names + 1] = filename
    end
    names = sortSlice(names, function(a, b)
        return a < b
    end)

    for _, name in ipairs(names) do
        local file = astPkg.Files[name]
        if file.Doc ~= nil then
            pkgInfo.Doc = pkgInfo.Doc .. fmt.Sprintf("file: %s\n%s\n", name, self:extractDoc(file.Doc))
        end
        for i = 1, #file.Decls, 1 do
            local decl = file.Decls[i]
            if ast.GenDecl.Check(decl) then
                self:processGenDecl(ast.GenDecl.NewFromUserData(decl), tpkg, pkgInfo)
            end
        end
    end

    for _, name in ipairs(names) do
        local file = astPkg.Files[name]
        for i = 1, #file.Decls, 1 do
            local decl = file.Decls[i]
            if ast.FuncDecl.Check(decl) then
                self:processFuncDecl(ast.FuncDecl.NewFromUserData(decl), tpkg, pkgInfo)
            end
        end
    end

    return pkgInfo
end

---comment
---@param docGroup ast.CommentGroup
---@return string
function Parser:extractDoc(docGroup)
    if docGroup == nil then
        return ""
    end
    local list = strings.Split(strings.TrimSpace(docGroup:Text()), "\n")
    for i = 1, #list, 1 do
        list[i] = "-- " .. list[i]
    end
    return strings.Join(list, "\n")
end

---processGenDecl
---@param decl ast.GenDecl
---@param tpkg types.Package
---@param pkgInfo table
function Parser:processGenDecl(decl, tpkg, pkgInfo)
    local doc = ""
    if decl.Doc ~= nil then
        doc = self:extractDoc(decl.Doc)
    end

    for _, spec in ipairs(decl.Specs) do
        if ast.TypeSpec.Check(spec) then
            local typeSpec = ast.TypeSpec.NewFromUserData(spec)
            if typeSpec.Name:IsExported() then
                local typeInfo = self:buildTypeInfo(typeSpec, tpkg, doc)
                -- local typeInfo = self:buildTypeInfo(spec, tpkg, doc)
                if typeInfo ~= nil then
                    pkgInfo.Types[#pkgInfo.Types + 1] = typeInfo
                end
            end
        elseif ast.ValueSpec.Check(spec) then
            local valueSpec = ast.ValueSpec.NewFromUserData(spec)
            -- Handle value specifications (variables and constants)
            for _, name in ipairs(valueSpec.Names) do
                if name:IsExported() then
                    local obj = getMapValue(InfoDefs, name)
                    if obj ~= nil then
                        local valueDoc = doc
                        if valueSpec.Doc ~= nil then
                            valueDoc = self:extractDoc(valueSpec.Doc)
                        end

                        local varInfo = self:buildValueInfo(name.Name, obj:Type(), tpkg:Name())
                        varInfo.CommonInfo.Doc = valueDoc
                        varInfo.CommonInfo.IsExported = true

                        if decl.Tok == token.VAR then
                            pkgInfo.Variables[#pkgInfo.Variables + 1] = varInfo
                        elseif decl.Tok == token.CONST then
                            pkgInfo.Constants[#pkgInfo.Constants + 1] = varInfo
                        end
                    end
                end
            end
        end
    end
end

---processFuncDecl
---@param decl ast.FuncDecl
---@param tpkg types.Package
---@param pkgInfo table
function Parser:processFuncDecl(decl, tpkg, pkgInfo)
    if not decl.Name:IsExported() then
        return
    end

    local doc = ""
    if decl.Doc ~= nil then
        doc = self:extractDoc(decl.Doc)
    end

    local obj = getMapValue(InfoDefs, decl.Name)
    if obj == nil then
        return
    end

    local funcType = types.Object.NewFromUserData(obj):Type()
    if not types.Signature.Check(funcType) then
        return
    end
    funcType = types.Signature.NewFromUserData(funcType)
    local tpkgName = tpkg:Name()

    local funcInfo = {
        VarType = VarType.Func,
        CommonInfo = {
            Name = decl.Name.Name,
            PackageName = tpkgName,
            Doc = doc,
            IsExported = true,
            Type = funcType,
            TypeName = self:getTypeName(funcType),
            BasicTypeName = self:getBasicTypeName(funcType),
            GoTypeName = self:toGoType(funcType, tpkgName),
            LuaTypeName = self:toLuaType(funcType, tpkgName),
        },
        FuncInfo = self:buildFuncInfoFromSignature(funcType, tpkgName),
    }

    if decl.Recv == nil then
        pkgInfo.Functions[#pkgInfo.Functions + 1] = funcInfo
    else
        -- Method with receiver
        if #decl.Recv.List > 0 then
            local recvField = decl.Recv.List[1]
            local recvType = self:getTypeNameFromExpr(recvField.Type, tpkg)
            -- local formatRecvType = formatName(recvType)
            -- Find the type by name and add this method to it
            for i, typeInfo in ipairs(pkgInfo.Types) do
                if typeInfo.CommonInfo.Name == recvType then
                    if typeInfo.StructInfo ~= nil then
                        if typeInfo.StructInfo.Methods == nil then
                            typeInfo.StructInfo.Methods = {}
                        end
                        typeInfo.StructInfo.Methods[#typeInfo.StructInfo.Methods + 1] = funcInfo
                        break
                    end
                    if typeInfo.InterfaceInfo ~= nil then
                        if typeInfo.InterfaceInfo.Methods == nil then
                            typeInfo.InterfaceInfo.Methods = {}
                        end
                        typeInfo.InterfaceInfo.Methods[#typeInfo.InterfaceInfo.Methods + 1] = funcInfo
                        break
                    end
                end
            end
        end
    end
end

---buildTypeInfo
---@param spec ast.TypeSpec
---@param tpkg types.Package
---@param doc string
---@return table|nil
function Parser:buildTypeInfo(spec, tpkg, doc)
    ---@type types.Object
    local obj = getMapValue(InfoDefs, spec.Name)
    if obj == nil then
        return nil
    end
    local typ = types.Object.NewFromUserData(obj):Type()
    local specName = spec.Name.Name
    local typeInfo = {
        CommonInfo = {
            Name = specName,
            Doc = doc,
            Type = typ,
            IsExported = true,
            PackageName = tpkg:Name(),
            TypeName = self:getTypeName(typ),
            BasicTypeName = self:getBasicTypeName(typ),
            GoTypeName = self:toGoType(typ, specName),
            LuaTypeName = self:toLuaType(typ, specName),
        }
    }

    -- Extract doc from spec if available
    if spec.Doc ~= nil then
        typeInfo.CommonInfo.Doc = self:extractDoc(spec.Doc)
    end

    -- Determine underlying type
    local underlying = self:getUnderlyingType(typ)
    if underlying == "struct" then
        typeInfo.VarType = VarType.Struct
        typeInfo.StructInfo = { Fields = {}, Methods = {} }
        self:extractStructFields(spec, typeInfo)
    elseif underlying == "interface" then
        typeInfo.VarType = VarType.Interface
        typeInfo.InterfaceInfo = { Methods = {} }
        self:extractInterfaceMethods(spec, typeInfo)
    else
        typeInfo.VarType = VarType.Var
    end

    return typeInfo
end

---extractStructFields
---@param spec ast.TypeSpec
---@param typeInfo table
function Parser:extractStructFields(spec, typeInfo)
    if not ast.StructType.Check(spec.Type) then
        return
    end
    local structType = ast.StructType.NewFromUserData(spec.Type)

    if structType.Fields == nil then
        return
    end

    for _, field in ipairs(structType.Fields.List) do
        local fieldType = nil
        if field.Type ~= nil then
            local tv = getMapValue(InfoTypes, field.Type)
            if tv ~= nil then
                fieldType = tv.Type
            end
        end

        local fieldDoc = ""
        if field.Doc ~= nil then
            fieldDoc = self:extractDoc(field.Doc)
        elseif field.Comment ~= nil then
            fieldDoc = self:extractDoc(field.Comment)
        end

        local fieldTags = ""
        if field.Tag ~= nil then
            fieldTags = field.Tag.Value
        end

        -- Embedded field (no names)
        if #field.Names == 0 then
            if fieldType ~= nil then
                local typeName = self:getTypeName(fieldType)
                local embeddedField = {
                    VarType = VarType.Var,
                    CommonInfo = {
                        Name = typeName,
                        PackageName = typeInfo.CommonInfo.PackageName,
                        Doc = fieldDoc,
                        IsExported = true,
                        Type = fieldType,
                        TypeName = typeName,
                        BasicTypeName = self:getBasicTypeName(fieldType),
                        Tags = fieldTags,
                        GoTypeName = self:toGoType(fieldType, typeName),
                        LuaTypeName = self:toLuaType(fieldType, typeName),
                    }
                }

                self:identificationValueInfo(embeddedField, embeddedField.CommonInfo.Name, fieldType,
                    typeInfo.CommonInfo.PackageName)
                typeInfo.StructInfo.Fields[#typeInfo.StructInfo.Fields + 1] = embeddedField

                if types.Named.Check(fieldType) then
                    local namedType = types.Named.NewFromUserData(fieldType)
                    local methods = self:extractMethodsFromNamedType(namedType, typeInfo.CommonInfo.PackageName)
                    -- 将方法数组展开添加，而不是将整个数组作为一个元素
                    for _, method in ipairs(methods) do
                        typeInfo.StructInfo.Methods[#typeInfo.StructInfo.Methods + 1] = method
                    end
                end
            end
        else
            -- Regular field
            for _, name in ipairs(field.Names) do
                if name:IsExported() then
                    local fieldName = name.Name
                    local fieldInfo = {
                        VarType = VarType.Var,
                        CommonInfo = {
                            Name = fieldName,
                            PackageName = typeInfo.CommonInfo.PackageName,
                            Doc = fieldDoc,
                            IsExported = name:IsExported(),
                            Type = fieldType,
                            TypeName = self:getTypeName(fieldType),
                            BasicTypeName = self:getBasicTypeName(fieldType),
                            Tags = fieldTags,
                            GoTypeName = self:toGoType(fieldType, fieldName),
                            LuaTypeName = self:toLuaType(fieldType, fieldName),
                        }
                    }

                    self:identificationValueInfo(fieldInfo, fieldName, fieldType,
                        typeInfo.CommonInfo.PackageName)
                    typeInfo.StructInfo.Fields[#typeInfo.StructInfo.Fields + 1] = fieldInfo
                end
            end
        end
    end
end

---extractMethodsFromNamedType
---@param namedType types.Named
---@param pkgName string
---@return table
function Parser:extractMethodsFromNamedType(namedType, pkgName)
    local methods = {}

    for i = 0, namedType:NumMethods() - 1, 1 do
        local method = namedType:Method(i)
        if method:Exported() then
            local methodName = method:Name()
            local methodType = method:Type()
            local methodInfo = {
                VarType = VarType.Func,
                CommonInfo = {
                    Name = methodName,
                    PackageName = pkgName,
                    IsExported = true,
                    Type = methodType,
                    TypeName = self:getTypeName(methodType),
                    BasicTypeName = self:getBasicTypeName(methodType),
                    GoTypeName = self:toGoType(methodType, methodName),
                    LuaTypeName = self:toLuaType(methodType, methodName),
                }
            }
            if types.Signature.Check(methodType) then
                methodInfo.FuncInfo = self:buildFuncInfoFromSignature(types.Signature.NewFromUserData(methodType),
                    pkgName)
            end
            methods[#methods + 1] = methodInfo
        end
    end

    return methods
end

---extractInterfaceMethods
---@param spec ast.TypeSpec
---@param typeInfo table
function Parser:extractInterfaceMethods(spec, typeInfo)
    local processedInterfaces = {}

    if ast.InterfaceType.Check(spec.Type) then
        local interfaceType = ast.InterfaceType.NewFromUserData(spec.Type)
        if interfaceType.Methods == nil then
            return
        else
            self:extractInterfaceMethodsRecursive(interfaceType, typeInfo, processedInterfaces)
        end
    end

    if self.info ~= nil then
        local tv = getMapValue(InfoTypes, spec.Type)
        if tv ~= nil then
            local underlyingInterface = nil
            if types.Interface.Check(tv.Type) then
                underlyingInterface = types.Interface.NewFromUserData(tv.Type)
            elseif types.Named.Check(tv.Type) then
                local namedType = types.Named.NewFromUserData(tv.Type)
                local underlying = namedType:Underlying()
                if types.Interface.Check(underlying) then
                    underlyingInterface = types.Interface.NewFromUserData(underlying)
                end
            elseif types.Alias.Check(tv.Type) then
                local aliasType = types.Alias.NewFromUserData(tv.Type)
                local unalias = types.Unalias(aliasType)
                if types.Interface.Check(unalias) then
                    underlyingInterface = types.Interface.NewFromUserData(unalias)
                end
            end
            if underlyingInterface ~= nil then
                self:extractInterfaceMethodsFromTypesInterface(underlyingInterface, typeInfo, "", processedInterfaces)
            end
        end
    end
end

---extractInterfaceMethodsRecursive
---@param interfaceType ast.InterfaceType
---@param typeInfo table
---@param processedInterfaces table
function Parser:extractInterfaceMethodsRecursive(interfaceType, typeInfo, processedInterfaces)
    for _, method in ipairs(interfaceType.Methods.List) do
        local methodDoc = ""
        if method.Doc ~= nil then
            methodDoc = self:extractDoc(method.Doc)
        elseif method.Comment ~= nil then
            methodDoc = self:extractDoc(method.Comment)
        end

        -- Handle embedded interface (no method names)
        if #method.Names == 0 then
            if method.Type ~= nil then
                local tv = getMapValue(InfoTypes, method.Type)
                if tv ~= nil and not processedInterfaces[tv.Type] then
                    processedInterfaces[tv.Type:String()] = true
                    self:extractEmbeddedInterfaceMethods(tv.Type, typeInfo, methodDoc, processedInterfaces)
                end
            end
        else
            -- Regular method
            for _, name in ipairs(method.Names) do
                if name:IsExported() then
                    local methodType = nil
                    if method.Type ~= nil then
                        local tv = getMapValue(InfoTypes, method.Type)
                        if tv ~= nil then
                            methodType = tv.Type
                        end
                    end

                    local methodName = name.Name
                    local methodInfo = {
                        VarType = VarType.Func,
                        CommonInfo = {
                            Name = methodName,
                            PackageName = typeInfo.CommonInfo.PackageName,
                            Doc = methodDoc,
                            IsExported = name:IsExported(),
                            Type = methodType,
                            TypeName = self:getTypeName(methodType),
                            BasicTypeName = self:getBasicTypeName(methodType),
                            GoTypeName = self:toGoType(methodType, methodName),
                            LuaTypeName = self:toLuaType(methodType, methodName),
                        },
                    }

                    if types.Signature.Check(methodType) then
                        methodInfo.FuncInfo = self:buildFuncInfoFromSignature(
                            types.Signature.NewFromUserData(methodType), typeInfo.CommonInfo.PackageName)
                    end
                    typeInfo.InterfaceInfo.Methods[#typeInfo.InterfaceInfo.Methods + 1] = methodInfo
                end
            end
        end
    end
end

---extractInterfaceMethodsFromTypesInterface
---@param interfaceType types.Interface
---@param typeInfo table
---@param doc string
---@param processedInterfaces table
function Parser:extractInterfaceMethodsFromTypesInterface(interfaceType, typeInfo, doc, processedInterfaces)
    if interfaceType == nil then
        return
    end
    for i = 0, interfaceType:NumMethods() - 1, 1 do
        local method = interfaceType:Method(i)
        if method:Exported() then
            local methodType = method:Type()
            local methodName = method:Name()
            local methodInfo = {
                VarType = VarType.Func,
                CommonInfo = {
                    Name = methodName,
                    PackageName = typeInfo.CommonInfo.PackageName,
                    Doc = doc,
                    IsExported = methodType,
                    Type = methodType,
                    TypeName = self:getTypeName(methodType),
                    BasicTypeName = self:getBasicTypeName(methodType),
                    GoTypeName = self:toGoType(methodType, methodName),
                    LuaTypeName = self:toLuaType(methodType, methodName),
                }
            }
            if types.Signature.Check(methodType) then
                methodInfo.FuncInfo = self:buildFuncInfoFromSignature(types.Signature.NewFromUserData(methodType),
                    typeInfo.CommonInfo.PackageName)
            end
            typeInfo.InterfaceInfo.Methods[#typeInfo.InterfaceInfo.Methods + 1] = methodInfo
        end
    end
    for i = 0, interfaceType:NumEmbeddeds() - 1, 1 do
        local embedded = interfaceType:EmbeddedType(i)
        if processedInterfaces[embedded:String()] ~= true then
            processedInterfaces[embedded:String()] = true
            self:extractEmbeddedInterfaceMethods(embedded, typeInfo, doc, processedInterfaces)
        end
    end
end

---extractEmbeddedInterfaceMethods
---@param embeddedType types.Type
---@param typeInfo table
---@param doc string
---@param processedInterfaces table
function Parser:extractEmbeddedInterfaceMethods(embeddedType, typeInfo, doc, processedInterfaces)
    -- 获取底层的接口类型
    local underlyingInterface = nil

    if types.Interface.Check(embeddedType) then
        underlyingInterface = types.Interface.NewFromUserData(embeddedType)
    elseif types.Named.Check(embeddedType) then
        local namedType = types.Named.NewFromUserData(embeddedType)
        local underlying = namedType:Underlying()
        if types.Interface.Check(underlying) then
            underlyingInterface = types.Interface.NewFromUserData(underlying)
        end
    elseif types.Alias.Check(embeddedType) then
        local aliasType = types.Alias.NewFromUserData(embeddedType)
        local unalias = types.Unalias(aliasType)
        if types.Interface.Check(unalias) then
            underlyingInterface = types.Interface.NewFromUserData(unalias)
        end
    end

    if underlyingInterface == nil then
        return
    end

    -- 递归提取嵌入接口的方法
    for i = 0, underlyingInterface:NumMethods() - 1 do
        local method = underlyingInterface:Method(i)
        if method:Exported() then
            local methodName = method:Name()
            local methodType = method:Type()
            local methodInfo = {
                VarType = VarType.Func,
                CommonInfo = {
                    Name = methodName,
                    PackageName = typeInfo.CommonInfo.PackageName,
                    Doc = doc,
                    IsExported = true,
                    Type = methodType,
                    TypeName = self:getTypeName(methodType),
                    BasicTypeName = self:getBasicTypeName(methodType),
                    GoTypeName = self:toGoType(methodType, methodName),
                    LuaTypeName = self:toLuaType(methodType, methodName),
                }
            }

            if types.Signature.Check(methodType) then
                methodInfo.FuncInfo = self:buildFuncInfoFromSignature(
                    types.Signature.NewFromUserData(methodType), typeInfo.CommonInfo.PackageName)
            end

            typeInfo.InterfaceInfo.Methods[#typeInfo.InterfaceInfo.Methods + 1] = methodInfo
        end
    end

    -- 处理嵌入接口的嵌入接口（递归）
    for i = 0, underlyingInterface:NumEmbeddeds() - 1, 1 do
        local embedded = underlyingInterface:EmbeddedType(i)
        if processedInterfaces[embedded:String()] ~= true then
            processedInterfaces[embedded:String()] = true
            self:extractEmbeddedInterfaceMethods(embedded, typeInfo, doc, processedInterfaces)
        end
    end
end

---buildValueInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildValueInfo(name, typ, pkgName)
    local varInfo = {
        CommonInfo = {
            Name = name,
            Type = typ,
            PackageName = pkgName,
            TypeName = self:getTypeName(typ),
            BasicTypeName = self:getBasicTypeName(typ),
            GoTypeName = self:toGoType(typ, name),
            LuaTypeName = self:toLuaType(typ, name),
        }
    }

    self:identificationValueInfo(varInfo, name, typ, pkgName)

    return varInfo
end

---identificationValueInfo
---@param varInfo table
---@param name string
---@param typ types.Type|any
---@param pkgName string
function Parser:identificationValueInfo(varInfo, name, typ, pkgName)
    -- Check for circular reference
    for _, t in ipairs(self.processingStack) do
        -- Use type string comparison for circular reference detection
        -- types.Identical is not directly exposed in Lua bindings
        if self:getTypeName(typ) == self:getTypeName(t) then
            return
        end
    end

    -- Add to processing stack
    self.processingStack[#self.processingStack + 1] = typ

    -- Process after cleanup
    local function cleanup()
        self.processingStack[#self.processingStack] = nil
    end

    -- Type switching logic
    if types.Alias.Check(typ) then
        local aliasType = types.Alias.NewFromUserData(typ)
        self:identificationValueInfo(varInfo, name, types.Unalias(aliasType), pkgName)
    elseif types.Named.Check(typ) then
        local namedType = types.Named.NewFromUserData(typ)
        self:identificationValueInfo(varInfo, name, namedType:Underlying(), pkgName)
    elseif types.Pointer.Check(typ) then
        varInfo.VarType = VarType.Pointer
        local ptr = types.Pointer.NewFromUserData(typ)
        varInfo.PointerInfo = self:buildPointerInfo(name, ptr:Elem(), pkgName)
    elseif types.Struct.Check(typ) then
        varInfo.VarType = VarType.Struct
        varInfo.StructInfo = self:buildStructInfo(name, typ, pkgName)
    elseif types.Interface.Check(typ) then
        varInfo.VarType = VarType.Interface
        varInfo.InterfaceInfo = self:buildInterfaceInfo(name, typ, pkgName)
    elseif types.Slice.Check(typ) then
        varInfo.VarType = VarType.Array
        local slice = types.Slice.NewFromUserData(typ)
        varInfo.ArrayInfo = self:buildArrayInfo(name, slice:Elem(), pkgName)
    elseif types.Array.Check(typ) then
        varInfo.VarType = VarType.Array
        local arr = types.Array.NewFromUserData(typ)
        varInfo.ArrayInfo = self:buildArrayInfo(name, arr:Elem(), pkgName)
    elseif types.Signature.Check(typ) then
        varInfo.VarType = VarType.Func
        varInfo.FuncInfo = self:buildFuncInfo(name, typ, pkgName)
    end

    cleanup()
end

---buildFuncInfoFromSignature
---@param sig types.Signature
---@param pkgName string
---@return table
function Parser:buildFuncInfoFromSignature(sig, pkgName)
    local funcInfo = {
        ParamsInfo = {},
        ResultsInfo = {},
        IsVariadic = sig:Variadic(),
    }

    local params = sig:Params()
    if params ~= nil then
        for i = 0, params:Len() - 1 do
            local param = params:At(i)
            local paramName = param:Name()
            local paramType = param:Type()

            if sig:Variadic() and i == params:Len() - 1 then
                paramName = "..." .. paramName
            end

            local paramInfo = {
                VarType = VarType.Var,
                CommonInfo = {
                    Name = paramName,
                    PackageName = pkgName,
                    Type = paramType,
                    TypeName = self:getTypeName(paramType),
                    BasicTypeName = self:getBasicTypeName(paramType),
                    GoTypeName = self:toGoType(paramType, paramName),
                    LuaTypeName = self:toLuaType(paramType, paramName),
                }
            }

            self:identificationValueInfo(paramInfo, paramName, paramType, pkgName)
            funcInfo.ParamsInfo[#funcInfo.ParamsInfo + 1] = paramInfo
        end
    end

    local results = sig:Results()
    if results ~= nil then
        for i = 0, results:Len() - 1 do
            local result = results:At(i)
            local resultName = result:Name()
            local resultType = result:Type()

            local resultInfo = {
                VarType = VarType.Var,
                CommonInfo = {
                    Name = resultName,
                    PackageName = pkgName,
                    Type = resultType,
                    TypeName = self:getTypeName(resultType),
                    BasicTypeName = self:getBasicTypeName(resultType),
                    GoTypeName = self:toGoType(resultType, resultName),
                    LuaTypeName = self:toLuaType(resultType, resultName),
                }
            }

            self:identificationValueInfo(resultInfo, resultName, resultType, pkgName)
            funcInfo.ResultsInfo[#funcInfo.ResultsInfo + 1] = resultInfo
        end
    end

    return funcInfo
end

---buildFuncInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildFuncInfo(name, typ, pkgName)
    if not types.Signature.Check(typ) then
        return {
            ParamsInfo = {},
            ResultsInfo = {},
            IsVariadic = false,
        }
    end

    local sig = types.Signature.NewFromUserData(typ)
    return self:buildFuncInfoFromSignature(sig, pkgName)
end

---buildStructInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildStructInfo(name, typ, pkgName)
    -- 检查是否已经在处理此结构体
    for _, t in ipairs(self.processingStack) do
        if typ == t then
            return {
                Fields = {},
                Methods = {},
            }
        end
    end

    self.processingStack[#self.processingStack + 1] = typ

    local structInfo = {
        Fields = {},
        Methods = {},
    }

    local structType = nil
    if types.Struct.Check(typ) then
        structType = types.Struct.NewFromUserData(typ)
    elseif types.Named.Check(typ) then
        local namedType = types.Named.NewFromUserData(typ)
        local underlying = namedType:Underlying()
        if types.Struct.Check(underlying) then
            structType = types.Struct.NewFromUserData(underlying)
        end
    elseif types.Alias.Check(typ) then
        local aliasType = types.Alias.NewFromUserData(typ)
        local unalias = types.Unalias(aliasType)
        if types.Struct.Check(unalias) then
            structType = types.Struct.NewFromUserData(unalias)
        end
    end

    if structType ~= nil then
        for i = 0, structType:NumFields() - 1 do
            local field = structType:Field(i)
            if field:Exported() then
                local fieldName = field:Name()
                local fieldType = field:Type()

                local fieldInfo = {
                    VarType = VarType.Var,
                    CommonInfo = {
                        Name = fieldName,
                        PackageName = pkgName,
                        IsExported = true,
                        Type = fieldType,
                        TypeName = self:getTypeName(fieldType),
                        BasicTypeName = self:getBasicTypeName(fieldType),
                        Tags = structType:Tag(i),
                        GoTypeName = self:toGoType(fieldType, fieldName),
                        LuaTypeName = self:toLuaType(fieldType, fieldName),
                    }
                }

                self:identificationValueInfo(fieldInfo, fieldName, fieldType, pkgName)
                structInfo.Fields[#structInfo.Fields + 1] = fieldInfo

                -- 如果是内嵌字段，提取其方法
                if field:Embedded() then
                    if types.Named.Check(fieldType) then
                        local namedType = types.Named.NewFromUserData(fieldType)
                        local methods = self:extractMethodsFromNamedType(namedType, pkgName)
                        for _, method in ipairs(methods) do
                            structInfo.Methods[#structInfo.Methods + 1] = method
                        end
                    end
                end
            end
        end
    end

    self.processingStack[#self.processingStack] = nil
    return structInfo
end

---buildInterfaceInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildInterfaceInfo(name, typ, pkgName)
    local interfaceInfo = {
        Methods = {},
    }

    local interfaceType = nil
    if types.Interface.Check(typ) then
        interfaceType = types.Interface.NewFromUserData(typ)
    elseif types.Named.Check(typ) then
        local namedType = types.Named.NewFromUserData(typ)
        local underlying = namedType:Underlying()
        if types.Interface.Check(underlying) then
            interfaceType = types.Interface.NewFromUserData(underlying)
        end
    elseif types.Alias.Check(typ) then
        local aliasType = types.Alias.NewFromUserData(typ)
        local unalias = types.Unalias(aliasType)
        if types.Interface.Check(unalias) then
            interfaceType = types.Interface.NewFromUserData(unalias)
        end
    end

    if interfaceType ~= nil then
        for i = 0, interfaceType:NumMethods() - 1 do
            local method = interfaceType:Method(i)
            if method:Exported() then
                local methodName = method:Name()
                local methodType = method:Type()

                local methodInfo = {
                    VarType = VarType.Func,
                    CommonInfo = {
                        Name = methodName,
                        PackageName = pkgName,
                        IsExported = true,
                        Type = methodType,
                        TypeName = self:getTypeName(methodType),
                        BasicTypeName = self:getBasicTypeName(methodType),
                        GoTypeName = self:toGoType(methodType, methodName),
                        LuaTypeName = self:toLuaType(methodType, methodName),
                    }
                }

                if types.Signature.Check(methodType) then
                    local sig = types.Signature.NewFromUserData(methodType)
                    methodInfo.FuncInfo = self:buildFuncInfoFromSignature(sig, pkgName)
                end

                interfaceInfo.Methods[#interfaceInfo.Methods + 1] = methodInfo
            end
        end
    end

    return interfaceInfo
end

---buildArrayInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildArrayInfo(name, typ, pkgName)
    local itemInfo = {
        VarType = VarType.Var,
        CommonInfo = {
            Name = name,
            PackageName = pkgName,
            Type = typ,
            TypeName = self:getTypeName(typ),
            BasicTypeName = self:getBasicTypeName(typ),
            GoTypeName = self:toGoType(typ, name),
            LuaTypeName = self:toLuaType(typ, name),
        }
    }

    self:identificationValueInfo(itemInfo, name, typ, pkgName)

    return {
        ItemInfo = itemInfo,
    }
end

---buildPointerInfo
---@param name string
---@param typ types.Type
---@param pkgName string
---@return table
function Parser:buildPointerInfo(name, typ, pkgName)
    local elemInfo = {
        VarType = VarType.Var,
        CommonInfo = {
            Name = name,
            PackageName = pkgName,
            Type = typ,
            TypeName = self:getTypeName(typ),
            BasicTypeName = self:getBasicTypeName(typ),
            GoTypeName = self:toGoType(typ, name),
            LuaTypeName = self:toLuaType(typ, name),
        }
    }

    self:identificationValueInfo(elemInfo, name, typ, pkgName)

    return {
        ElemInfo = elemInfo,
    }
end

---getUnderlyingType
---@param t types.Type
---@return string
function Parser:getUnderlyingType(t)
    if types.Basic.Check(t) then
        return types.Basic.NewFromUserData(t):Name()
    elseif types.Alias.Check(t) then
        return self:getUnderlyingType(types.Unalias(types.Alias.NewFromUserData(t)))
    elseif types.Named.Check(t) then
        local named = types.Named.NewFromUserData(t)
        local underlying = named:Underlying()
        -- Check if underlying is Basic, Slice, Array, or Map
        if types.Basic.Check(underlying) then
            return "struct"
        elseif types.Slice.Check(underlying) then
            return "interface"
        elseif types.Array.Check(underlying) then
            return "interface"
        elseif types.Map.Check(underlying) then
            return "interface"
        end
        return self:getUnderlyingType(underlying)
    elseif types.Struct.Check(t) then
        return "struct"
    elseif types.Interface.Check(t) then
        return "interface"
    elseif types.Pointer.Check(t) then
        local ptr = types.Pointer.NewFromUserData(t)
        return "*" .. self:getUnderlyingType(ptr:Elem())
    elseif types.Slice.Check(t) then
        local slice = types.Slice.NewFromUserData(t)
        return "[]" .. self:getUnderlyingType(slice:Elem())
    elseif types.Array.Check(t) then
        local arr = types.Array.NewFromUserData(t)
        return fmt.Sprintf("[%d]%s", arr:Len(), self:getUnderlyingType(arr:Elem()))
    elseif types.Map.Check(t) then
        local mp = types.Map.NewFromUserData(t)
        return fmt.Sprintf("map[%s]%s", self:getUnderlyingType(mp:Key()), self:getUnderlyingType(mp:Elem()))
    elseif types.Chan.Check(t) then
        return "chan"
    else
        return "any"
    end
end

---getTypeName
---@param t types.Type|any
---@return string
function Parser:getTypeName(t)
    if t == nil then
        return "any"
    end
    if types.Basic.Check(t) then
        return types.Basic.NewFromUserData(t):Name()
    elseif types.Pointer.Check(t) then
        local ptr = types.Pointer.NewFromUserData(t)
        return "*" .. self:getTypeName(ptr:Elem())
    elseif types.Slice.Check(t) then
        local slice = types.Slice.NewFromUserData(t)
        return "[]" .. self:getTypeName(slice:Elem())
    elseif types.Array.Check(t) then
        local tt = types.Array.NewFromUserData(t)
        return fmt.Sprintf("[%d]%s", tt:Len(), self:getTypeName(tt:Elem()))
    elseif types.Map.Check(t) then
        local tt = types.Map.NewFromUserData(t)
        return fmt.Sprintf("map[%s]%s", self:getTypeName(tt:Key()), self:getTypeName(tt:Elem()))
    elseif types.Chan.Check(t) then
        local tt = types.Chan.NewFromUserData(t)
        local dir = tt:Dir()
        if dir == types.SendOnly then
            return "chan<- " .. self:getTypeName(tt:Elem())
        elseif dir == types.RecvOnly then
            return "<-chan " .. self:getTypeName(tt:Elem())
        else
            return "chan " .. self:getTypeName(tt:Elem())
        end
    elseif types.Signature.Check(t) then
        local tt = types.Signature.NewFromUserData(t)
        return self:buildSignatureString(tt)
    elseif types.Named.Check(t) then
        local tt = types.Named.NewFromUserData(t)
        if tt:Obj() ~= nil then
            local pkg = tt:Obj():Pkg()
            if pkg ~= nil then
                return pkg:Name() .. "." .. tt:Obj():Name()
            end
            return tt:Obj():Name()
        end
        return "any"
    elseif types.Alias.Check(t) then
        return self:getTypeName(types.Unalias(types.Alias.NewFromUserData(t)))
    elseif types.Struct.Check(t) then
        return "struct"
    elseif types.Interface.Check(t) then
        return "any"
    elseif types.Tuple.Check(t) then
        local tt = types.Tuple.NewFromUserData(t)
        local parts = {}
        for i = 0, tt:Len() - 1 do
            parts[#parts + 1] = self:getTypeName(tt:At(i):Type())
        end
        return strings.Join(parts, ", ")
    else
        return "any"
    end
end

---getBasicTypeName
---@param t types.Type|any
---@return string
function Parser:getBasicTypeName(t)
    if t == nil then
        return "any"
    end
    if types.Basic.Check(t) then
        return types.Basic.NewFromUserData(t):Name()
    elseif types.Pointer.Check(t) then
        local ptr = types.Pointer.NewFromUserData(t)
        return "*" .. self:getBasicTypeName(ptr:Elem())
    elseif types.Slice.Check(t) then
        local slice = types.Slice.NewFromUserData(t)
        return "[]" .. self:getBasicTypeName(slice:Elem())
    elseif types.Array.Check(t) then
        local tt = types.Array.NewFromUserData(t)
        return fmt.Sprintf("[%d]%s", tt:Len(), self:getBasicTypeName(tt:Elem()))
    elseif types.Map.Check(t) then
        local tt = types.Map.NewFromUserData(t)
        return fmt.Sprintf("map[%s]%s", self:getBasicTypeName(tt:Key()), self:getBasicTypeName(tt:Elem()))
    elseif types.Chan.Check(t) then
        local tt = types.Chan.NewFromUserData(t)
        local dir = tt:Dir()
        if dir == types.SendOnly then
            return "chan<- " .. self:getBasicTypeName(tt:Elem())
        elseif dir == types.RecvOnly then
            return "<-chan " .. self:getBasicTypeName(tt:Elem())
        else
            return "chan " .. self:getBasicTypeName(tt:Elem())
        end
    elseif types.Signature.Check(t) then
        local tt = types.Signature.NewFromUserData(t)
        return self:buildBasicSignatureString(tt)
    elseif types.Named.Check(t) then
        local tt = types.Named.NewFromUserData(t)
        return self:getBasicTypeName(tt:Underlying())
    elseif types.Alias.Check(t) then
        return self:getBasicTypeName(types.Unalias(types.Alias.NewFromUserData(t)))
    elseif types.Struct.Check(t) then
        return "struct"
    elseif types.Interface.Check(t) then
        return "any"
    elseif types.Tuple.Check(t) then
        local tt = types.Tuple.NewFromUserData(t)
        local parts = {}
        for i = 0, tt:Len() - 1 do
            parts[#parts + 1] = self:getBasicTypeName(tt:At(i):Type())
        end
        return strings.Join(parts, ", ")
    else
        return "any"
    end
end

---buildSignatureString
---@param sig types.Signature
---@return string
function Parser:buildSignatureString(sig)
    local params = {}
    local paramsTuple = sig:Params()
    if paramsTuple ~= nil then
        for i = 0, paramsTuple:Len() - 1 do
            params[#params + 1] = self:getTypeName(paramsTuple:At(i):Type())
        end
    end

    local results = {}
    local resultsTuple = sig:Results()
    if resultsTuple ~= nil then
        for i = 0, resultsTuple:Len() - 1 do
            results[#results + 1] = self:getTypeName(resultsTuple:At(i):Type())
        end
    end

    local paramStr = strings.Join(params, ", ")
    if sig:Variadic() and #params > 0 then
        -- Remove last param and add ...
        local lastParam = params[#params]
        params[#params] = nil
        paramStr = strings.Join(params, ", ")
        if #params > 0 then
            paramStr = paramStr .. ", "
        end
        paramStr = paramStr .. "..." .. strings.TrimPrefix(lastParam, "[]")
    end

    local resultStr = strings.Join(results, ", ")
    if #results > 1 then
        resultStr = "(" .. resultStr .. ")"
    end

    if #results == 0 then
        return fmt.Sprintf("func(%s)", paramStr)
    end
    return fmt.Sprintf("func(%s) %s", paramStr, resultStr)
end

---buildBasicSignatureString
---@param sig types.Signature
---@return string
function Parser:buildBasicSignatureString(sig)
    local params = {}
    local paramsTuple = sig:Params()
    if paramsTuple ~= nil then
        for i = 0, paramsTuple:Len() - 1 do
            params[#params + 1] = self:getBasicTypeName(paramsTuple:At(i):Type())
        end
    end

    local results = {}
    local resultsTuple = sig:Results()
    if resultsTuple ~= nil then
        for i = 0, resultsTuple:Len() - 1 do
            results[#results + 1] = self:getBasicTypeName(resultsTuple:At(i):Type())
        end
    end

    local paramStr = strings.Join(params, ", ")
    if sig:Variadic() and #params > 0 then
        local lastParam = params[#params]
        params[#params] = nil
        paramStr = strings.Join(params, ", ")
        if #params > 0 then
            paramStr = paramStr .. ", "
        end
        paramStr = paramStr .. "..." .. strings.TrimPrefix(lastParam, "[]")
    end

    local resultStr = strings.Join(results, ", ")
    if #results > 1 then
        resultStr = "(" .. resultStr .. ")"
    end

    if #results == 0 then
        return fmt.Sprintf("func(%s)", paramStr)
    end
    return fmt.Sprintf("func(%s) %s", paramStr, resultStr)
end

---getTypeNameFromExpr
---@param expr ast.Expr
---@param tpkg types.Package
---@return string
function Parser:getTypeNameFromExpr(expr, tpkg)
    if ast.Ident.Check(expr) then
        return ast.Ident.NewFromUserData(expr).Name
    elseif ast.StarExpr.Check(expr) then
        return self:getTypeNameFromExpr(ast.StarExpr.NewFromUserData(expr).X, tpkg)
    elseif ast.SelectorExpr.Check(expr) then
        local e = ast.SelectorExpr.NewFromUserData(expr)
        if ast.Ident.Check(e.X) then
            local ident = ast.Ident.NewFromUserData(e.X)
            return ident.Name .. "." .. e.Sel.Name
        end
        return e.Sel.Name
    else
        local tv = getMapValue(InfoTypes, expr)
        if tv ~= nil then
            return self:getTypeName(tv.Type)
        end
        return "unknown"
    end
end

---toGoType
---@param t types.Type|any
---@param name string
---@return string
function Parser:toGoType(t, name)
    if types.Named.Check(t) then
        local named = types.Named.NewFromUserData(t)
        return named:Obj():Name()
    end

    if types.Basic.Check(t) then
        return types.Basic.NewFromUserData(t):Name()
    elseif types.Pointer.Check(t) then
        local ptr = types.Pointer.NewFromUserData(t)
        return self:toGoType(ptr:Elem(), name)
    elseif types.Slice.Check(t) then
        local slice = types.Slice.NewFromUserData(t)
        if strings.HasPrefix(name, "...") then
            return "..." .. self:toGoType(slice:Elem(), name)
        end
        return "[]" .. self:toGoType(slice:Elem(), name)
    elseif types.Array.Check(t) then
        local arr = types.Array.NewFromUserData(t)
        return fmt.Sprintf("[%d]%s", arr:Len(), self:toGoType(arr:Elem(), name))
    elseif types.Map.Check(t) then
        local mp = types.Map.NewFromUserData(t)
        return fmt.Sprintf("map[%s]%s", self:toGoType(mp:Key(), name), self:toGoType(mp:Elem(), name))
    elseif types.Chan.Check(t) then
        local ch = types.Chan.NewFromUserData(t)
        return fmt.Sprintf("chan %s", self:toGoType(ch:Elem(), name))
    elseif types.Struct.Check(t) then
        return types.TypeString(t, GoQualifier)
    elseif types.Interface.Check(t) then
        return types.TypeString(t, GoQualifier)
    elseif types.Signature.Check(t) then
        return types.TypeString(t, GoQualifier)
    elseif types.Tuple.Check(t) then
        return "tuple"
    elseif types.Alias.Check(t) then
        return self:toGoType(types.Unalias(types.Alias.NewFromUserData(t)), name)
    else
        return "any"
    end
end

---toLuaType
---@param t types.Type|any
---@param name string
---@return string
function Parser:toLuaType(t, name)
    if t:String() == "error" then
        return "string|nil"
    end

    if types.Basic.Check(t) then
        return self:basicTypeToLua(types.Basic.NewFromUserData(t))
    elseif types.Pointer.Check(t) then
        local ptr = types.Pointer.NewFromUserData(t)
        if types.Basic.Check(ptr:Elem()) then
            return "userdata"
        end
        return strings.TrimPrefix(types.TypeString(ptr:Elem(), LuaQualifier), "*")
    elseif types.Slice.Check(t) then
        local slice = types.Slice.NewFromUserData(t)
        if t:String() == "[]byte" then
            return "string"
        else
            if strings.HasPrefix(name, "...") then
                return strings.TrimPrefix(types.TypeString(slice:Elem(), LuaQualifier), "*")
            else
                return strings.TrimPrefix(types.TypeString(slice:Elem(), LuaQualifier), "*") .. "[]"
            end
        end
    elseif types.Array.Check(t) then
        local arr = types.Array.NewFromUserData(t)
        if t:String() == "[]byte" then
            return "string"
        else
            if strings.HasPrefix(name, "...") then
                return strings.TrimPrefix(types.TypeString(arr:Elem(), LuaQualifier), "*")
            else
                return strings.TrimPrefix(types.TypeString(arr:Elem(), LuaQualifier), "*") .. "[]"
            end
        end
    elseif types.Map.Check(t) then
        return "table"
    elseif types.Chan.Check(t) then
        return "chan"
    elseif types.Struct.Check(t) then
        return types.TypeString(t, LuaQualifier)
    elseif types.Interface.Check(t) then
        return types.TypeString(t, LuaQualifier)
    elseif types.Named.Check(t) then
        local named = types.Named.NewFromUserData(t)
        if types.Basic.Check(named:Underlying()) then
            return self:toLuaType(named:Underlying(), name)
        end
        return types.TypeString(t, LuaQualifier)
    elseif types.Signature.Check(t) then
        return "function"
    elseif types.Tuple.Check(t) then
        return "table"
    elseif types.Alias.Check(t) then
        local unaliased = types.Unalias(types.Alias.NewFromUserData(t))
        if types.Basic.Check(unaliased) then
            return self:toLuaType(unaliased, name)
        end
        return types.TypeString(t, LuaQualifier)
    else
        return "any"
    end
end

---basicTypeToLua
---@param t types.Basic
---@return string
function Parser:basicTypeToLua(t)
    local kind = t:Kind()
    -- Map Go basic types to Lua types
    if kind == types.Bool or kind == types.UntypedBool then
        return "boolean"
    elseif kind == types.Int or kind == types.Int8 or kind == types.Int16 or kind == types.Int32 or kind == types.Int64 or
        kind == types.Uint or kind == types.Uint8 or kind == types.Uint16 or kind == types.Uint32 or kind == types.Uint64 or
        kind == types.Float32 or kind == types.Float64 or kind == types.UntypedInt or kind == types.UntypedFloat or
        kind == types.UntypedRune or kind == types.Uintptr then
        return "number"
    elseif kind == types.String or kind == types.UntypedString then
        return "string"
    elseif kind == types.Invalid or kind == types.UntypedNil then
        return "nil"
    else
        return "any"
    end
end

return Parser
