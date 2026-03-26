require("regexp")

--go绑定代码生成
---@class GoBindingGenerator
---@field regBytes regexp.Regexp
local GoBindingGenerator = {}

---isBasicBool
---@param typeName string
---@return boolean
local function isBasicBool(typeName)
    if typeName == "bool" or
        typeName == "untyped bool"
    then
        return true
    end
    return false
end

---isBasicString
---@param typeName string
---@return boolean
local function isBasicString(typeName)
    if typeName == "string" or
        typeName == "untyped string"
    then
        return true
    end
    return false
end

---isBasicNumber
---@param typeName string
---@return boolean
local function isBasicNumber(typeName)
    if strings.HasPrefix(typeName, "int") or
        strings.HasPrefix(typeName, "untyped int") or
        strings.HasPrefix(typeName, "uint") or
        strings.HasPrefix(typeName, "untyped uint") or
        strings.HasPrefix(typeName, "float") or
        strings.HasPrefix(typeName, "untyped float") or
        strings.HasPrefix(typeName, "rune") or
        strings.HasPrefix(typeName, "untyped rune")
    then
        return true
    end
    return false
end

---Init
---@param packageInfo parser.PackageInfo
function GoBindingGenerator.Init(packageInfo)
    -- 用以识别特殊类型如: [16]byte
    local regBytes, err = regexp.Compile("^\\[[0-9]*\\]byte$")
    if err ~= nil then
        fmt.Printf("regexp Compile error: %s\n", err)
    end
    -- 当前go包的导出类型
    local allTypes = {}
    for i = 1, #packageInfo.Types, 1 do
        local varInfo = packageInfo.Types[i]
        if varInfo.CommonInfo.IsExported and (varInfo.VarType == "struct" or varInfo.VarType == "interface") then
            allTypes[#allTypes + 1] = varInfo.CommonInfo.PackageName .. "." .. varInfo.CommonInfo.Name
        end
    end
    GoBindingGenerator.regBytes = regBytes
    GoBindingGenerator.allTypes = allTypes

    -- 🔥 优化：使用set实现O(1)查找
    GoBindingGenerator.allTypesSet = {}
    for _, name in ipairs(allTypes) do
        GoBindingGenerator.allTypesSet[name] = true
        GoBindingGenerator.allTypesSet["*" .. name] = true
    end
end

---isPackageType
---@param varInfo parser.VarInfo
function GoBindingGenerator.isPackageType(varInfo)
    -- 🔥 优化：从O(n)改进为O(1)
    local fullName = varInfo.CommonInfo.PackageName .. "." .. varInfo.CommonInfo.Name
    if GoBindingGenerator.allTypesSet[fullName] then
        return true
    end
    if GoBindingGenerator.allTypesSet[varInfo.CommonInfo.TypeName] then
        return true
    end
    return false
end

---gv2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gv2lv(varInfo, valueName, typeName)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.GoTypeName
    end
    if TypeName == "interface" then -- 提前处理的特殊类型: interface
        return string.format("var %s = converter.GoAnyToLuaValue(L, %s)", typeName, valueName)
    end
    if TypeName == "error" then -- 提前处理的特殊类型: error
        return string.format("var %s = converter.GoErrorToLuaValue(%s)", typeName, valueName)
    end
    if TypeName == "lua.LValue" or
        TypeName == "lua.LChannel" or
        TypeName == "*lua.LTable" or
        TypeName == "*lua.LFunction" or
        TypeName == "*lua.LUserData" or
        TypeName == "lua.LBool" or
        TypeName == "LBool"
    then -- 提前处理的特殊类型: lua.LValue等
        return string.format("var %s = %s", typeName, valueName)
    end
    if typeName == "chan lua.LValue" then -- 提前处理的特殊类型: lua.LChannel
        return string.format("var %s = lua.LChannel(%s)", typeName, valueName)
    end
    if varInfo.VarType == "func" then          -- 函数类型
        text = text .. GoBindingGenerator.gFunc2lv(varInfo, valueName, typeName)
    elseif varInfo.VarType == "array" then     -- 数组类型
        text = text .. GoBindingGenerator.gArray2lv(varInfo, valueName, typeName)
    elseif varInfo.VarType == "pointer" then   -- 指针类型
        text = text .. GoBindingGenerator.gPointer2lv(varInfo, valueName, typeName)
    elseif varInfo.VarType == "struct" then    -- 结构体类型
        text = text .. GoBindingGenerator.gStruct2lv(varInfo, valueName, typeName)
    elseif varInfo.VarType == "interface" then -- 接口类型
        text = text .. GoBindingGenerator.gInterface2lv(varInfo, valueName, typeName)
    else                                       -- 其它类型
        local BasicTypeName = varInfo.CommonInfo.BasicTypeName
        if #BasicTypeName <= 0 then
            BasicTypeName = varInfo.CommonInfo.GoTypeName
        end
        if isBasicBool(BasicTypeName) then       -- 基础类型: bool
            text = text .. string.format("var %s = lua.LBool(%s)", typeName, valueName)
        elseif isBasicString(BasicTypeName) then -- 基础类型: string
            text = text .. string.format("var %s = lua.LString(%s)", typeName, valueName)
        elseif isBasicNumber(BasicTypeName) then -- 基础类型: number
            text = text .. string.format("var %s = lua.LNumber(%s)", typeName, valueName)
        else
            text = text .. string.format("var %s = converter.GoGenericToLuaValue(L, %s)", typeName, valueName)
        end
    end

    return text
end

---gFunc2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gFunc2lv(varInfo, valueName, typeName)
    local idx = 1
    local text = ""
    text = text .. string.format("var %s = L.NewFunction(func(L *lua.LState) int {\n", typeName)
    text = text .. GoBindingGenerator.callGoFunc(varInfo, valueName, idx)
    text = text .. string.format("})")
    return text
end

---callGoFunc
---@param varInfo parser.VarInfo
---@param funcName string
---@param idx number
function GoBindingGenerator.callGoFunc(varInfo, funcName, idx)
    local funcInfo = varInfo.FuncInfo
    -- 参数列表
    local text = ""
    local argList = ""
    if funcInfo.ParamsInfo ~= nil then
        for i = 1, #funcInfo.ParamsInfo, 1 do
            local paramInfo = funcInfo.ParamsInfo[i]
            if paramInfo.CommonInfo.TypeName == "*lua.LState" then
                argList = argList .. "L,"
                idx = idx - 1
            else
                local argName = string.format("arg%d", i)
                if strings.HasPrefix(paramInfo.CommonInfo.Name, "...") then
                    argList = argList .. argName .. "..." .. ","
                else
                    argList = argList .. argName .. ","
                end
                text = text ..
                    GoBindingGenerator.lv2gv(paramInfo, argName, paramInfo.CommonInfo.TypeName,
                        string.format("L.Get(%d)", (i - 1 + idx)),
                        tostring(i - 1 + idx))
                text = text .. "\n"
            end
        end
        if #argList > 0 then
            argList = string.sub(argList, 1, -2)
        end
    end

    -- 返回值列表
    local resultList = ""
    local resultText = ""
    if funcInfo.ResultsInfo ~= nil then
        for i = 1, #funcInfo.ResultsInfo, 1 do
            local resultInfo = funcInfo.ResultsInfo[i]
            local resultName = string.format("result%d", i)
            resultList = resultList .. resultName .. ","
            local resultValue = string.format("lresult%d", i)
            resultText = resultText .. GoBindingGenerator.gv2lv(resultInfo, resultName, resultValue)
            resultText = resultText .. string.format("\nL.Push(%s)\n", resultValue)
        end
        if #resultList > 0 then
            resultList = string.sub(resultList, 1, -2)
        end
    end

    -- 调用函数
    if #resultList > 0 then
        text = text .. string.format("\n%s := %s(%s)\n\n", resultList, funcName, argList)
    else
        text = text .. string.format("\n%s(%s)\n\n", funcName, argList)
    end

    text = text .. resultText
    if funcInfo.ResultsInfo ~= nil then
        text = text .. string.format("return %d\n", #funcInfo.ResultsInfo)
    else
        text = text .. "return 0\n"
    end

    return text
end

---gArray2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gArray2lv(varInfo, valueName, typeName)
    local text = ""
    if varInfo.CommonInfo.TypeName == "[]byte" then
        return text .. string.format("var %s = lua.LString(%s)", typeName, valueName)
    elseif GoBindingGenerator.regBytes:MatchString(varInfo.CommonInfo.TypeName) then
        return text .. string.format("var %s = lua.LString(%s[:])", typeName, valueName)
    end

    local itemName = typeName .. "_item"
    text = text .. string.format("var %s = L.NewTable()\n", typeName)
    text = text .. string.format("if len(%s) > 0 {\n", valueName)
    text = text .. string.format("    for _, gv := range %s {\n", valueName)
    text = text .. GoBindingGenerator.gv2lv(varInfo.ArrayInfo.ItemInfo, "gv", itemName)
    text = text .. string.format("\n        %s.Append(%s)\n", typeName, itemName)
    text = text .. string.format("    }\n")
    text = text .. string.format("}")

    return text
end

---gPointer2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gPointer2lv(varInfo, valueName, typeName)
    local text = ""
    if GoBindingGenerator.isPackageType(varInfo) then
        text = text .. string.format("var %s = %sToLuaValue(L, %s)", typeName, varInfo.CommonInfo.GoTypeName, valueName)
    else
        text = text .. string.format("var %s = converter.GoGenericToLuaValue(L, %s)", typeName, valueName)
    end
    return text
end

---gStruct2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gStruct2lv(varInfo, valueName, typeName)
    local text = ""
    if GoBindingGenerator.isPackageType(varInfo) then
        text = text ..
            string.format("var %s = %sToLuaValue(L, &%s)", typeName, varInfo.CommonInfo.GoTypeName, valueName)
    else
        text = text .. string.format("var %s = converter.GoGenericToLuaValue(L, &%s)", typeName, valueName)
    end
    return text
end

---gInterface2lv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
function GoBindingGenerator.gInterface2lv(varInfo, valueName, typeName)
    local text = ""
    if GoBindingGenerator.isPackageType(varInfo) then
        text = text .. string.format("var %s = %sToLuaValue(L, %s)", typeName, varInfo.CommonInfo.GoTypeName, valueName)
    else
        text = text .. string.format("var %s = converter.GoGenericToLuaValue(L, %s)", typeName, valueName)
    end
    return text
end

---lv2gv
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gv(varInfo, valueName, typeName, indexName, index)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.GoTypeName
    end
    if TypeName == "interface" then -- 提前处理的特殊类型: interface
        return string.format("var %s = converter.LuaValueToGoAny(L, %s)", valueName, indexName)
    end
    if TypeName == "error" then -- 提前处理的特殊类型: error
        return string.format("var %s = converter.LuaValueToGoError(L, %s)", valueName, indexName)
    end
    if TypeName == "lua.LValue" then -- 提前处理的特殊类型: lua.LValue等
        return string.format("var %s = %s", valueName, indexName)
    end
    if TypeName == "lua.LChannel" or
        TypeName == "*lua.LTable" or
        TypeName == "*lua.LFunction" or
        TypeName == "*lua.LUserData" or
        TypeName == "LBool"
    then -- 提前处理的特殊类型: lua.LValue等
        return string.format("var %s = %s.(%s)", valueName, indexName, TypeName)
    end
    if TypeName == "chan lua.LValue" then -- 提前处理的特殊类型: lua.LChannel
        return string.format("var %s = %s.(lua.LChannel)", valueName, indexName)
    end

    if varInfo.VarType == "func" then          -- 函数类型
        text = text .. GoBindingGenerator.lv2gFunc(varInfo, valueName, typeName, indexName, index)
    elseif varInfo.VarType == "array" then     -- 数组类型
        text = text .. GoBindingGenerator.lv2gArray(varInfo, valueName, typeName, indexName, index)
    elseif varInfo.VarType == "pointer" then   -- 指针类型
        text = text .. GoBindingGenerator.lv2gPointer(varInfo, valueName, typeName, indexName, index)
    elseif varInfo.VarType == "struct" then    -- 结构体类型
        text = text .. GoBindingGenerator.lv2gStruct(varInfo, valueName, typeName, indexName, index)
    elseif varInfo.VarType == "interface" then -- 接口类型
        text = text .. GoBindingGenerator.lv2gInterface(varInfo, valueName, typeName, indexName, index)
    else                                       -- 其它类型
        local BasicTypeName = varInfo.CommonInfo.BasicTypeName
        local CommonTypeName = varInfo.CommonInfo.TypeName
        if #BasicTypeName <= 0 then
            BasicTypeName = varInfo.CommonInfo.GoTypeName
        end
        if isBasicBool(BasicTypeName) then -- 基础类型: bool
            if #CommonTypeName <= 0 then
                text = text .. string.format("var %s = (bool)(lua.LVAsBool(%s))", valueName, indexName)
            else
                text = text .. string.format("var %s = (%s)(lua.LVAsBool(%s))", valueName, CommonTypeName, indexName)
            end
        elseif isBasicString(BasicTypeName) then -- 基础类型: string
            if #CommonTypeName <= 0 then
                text = text .. string.format("var %s = (string)(lua.LVAsString(%s))", valueName, indexName)
            else
                text = text .. string.format("var %s = (%s)(lua.LVAsString(%s))", valueName, CommonTypeName, indexName)
            end
        elseif isBasicNumber(BasicTypeName) then -- 基础类型: number
            if #CommonTypeName <= 0 then
                text = text .. string.format("var %s = (int)(lua.LVAsNumber(%s))", valueName, indexName)
            else
                text = text .. string.format("var %s = (%s)(lua.LVAsNumber(%s))", valueName, CommonTypeName, indexName)
            end
        else
            if typeName == "any" or typeName == "interface{}" then
                text = text .. string.format("var %s = converter.LuaValueToGoAny(L, %s)", valueName, indexName)
            else
                -- text = text ..
                --     string.format("var %s = converter.LuaValueToGoAny(L, %s).(%s)", valueName, indexName, TypeName)
                text = text ..
                    string.format("var %s = converter.LuaValueToGoGeneric[%s](L, %s)", valueName, TypeName, indexName)
            end
        end
    end

    return text
end

---lv2gFunc
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gFunc(varInfo, valueName, typeName, indexName, index)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.GoTypeName
    end
    text = text .. string.format("var %s %s\n", valueName, TypeName)
    text = text .. string.format("if value, ok := (%s).(*lua.LFunction); ok {\n", indexName)
    text = text .. string.format("    isAsync := converter.IsAsyncFunction(value)\n", indexName)
    text = text .. GoBindingGenerator.callLuaFunc(varInfo, valueName, "value")
    text = text .. string.format("}")
    return text
end

---callLuaFunc
---@param varInfo parser.VarInfo
---@param valueName string
---@param funcName string
---@param index? string
function GoBindingGenerator.callLuaFunc(varInfo, valueName, funcName, index)
    local funcInfo = varInfo.FuncInfo
    local text = ""

    local goArgList = ""
    local luaArgList = ""
    if funcInfo.ParamsInfo ~= nil then
        for i = 1, #funcInfo.ParamsInfo, 1 do
            local paramInfo = funcInfo.ParamsInfo[i]
            if strings.HasPrefix(paramInfo.CommonInfo.Name, "...") then
                goArgList = goArgList .. string.format("a%d ...%s,", i, string.sub(paramInfo.CommonInfo.TypeName, 3, -1))
            else
                goArgList = goArgList .. string.format("a%d %s,", i, paramInfo.CommonInfo.TypeName)
            end
            -- 数组特殊处理
            if paramInfo.VarType == "array" then
                local valueName = string.format("a%d", i)
                local typeName = string.format("arg%d", i)
                local itemName = valueName .. "item"
                luaArgList = luaArgList .. string.format("if len(%s) > 0 {\n", valueName)
                luaArgList = luaArgList .. string.format("    for _, gv := range %s {\n", valueName)
                luaArgList = luaArgList .. GoBindingGenerator.gv2lv(paramInfo.ArrayInfo.ItemInfo, "gv", itemName)
                luaArgList = luaArgList .. string.format("\n        luaArgs = append(luaArgs, %s)\n", itemName)
                luaArgList = luaArgList .. string.format("    }\n")
                luaArgList = luaArgList .. string.format("}\n")
            else
                luaArgList = luaArgList ..
                    GoBindingGenerator.gv2lv(paramInfo, string.format("a%d", i), string.format("arg%d", i)) .. "\n"
                luaArgList = luaArgList .. string.format("luaArgs = append(luaArgs, %s)\n", string.format("arg%d", i))
            end
        end
        if #goArgList > 0 then
            goArgList = string.sub(goArgList, 1, -2)
        end
    end

    local goResultList = ""
    local luaResultList = ""
    local goReturnList = ""
    if funcInfo.ResultsInfo ~= nil then
        for i = 1, #funcInfo.ResultsInfo, 1 do
            local resultInfo = funcInfo.ResultsInfo[i]
            goResultList = goResultList .. string.format("%s,", resultInfo.CommonInfo.TypeName)
            goReturnList = goReturnList .. string.format("r%d,", i)
            luaResultList = luaResultList ..
                GoBindingGenerator.lv2gv(resultInfo, string.format("r%d", i), resultInfo.CommonInfo.TypeName,
                    string.format("L.Get(%d)", (i - 1) - #funcInfo.ResultsInfo), index)
            luaResultList = luaResultList .. "\n"
        end
        if #goResultList > 0 then
            goResultList = string.sub(goResultList, 1, -2)
        end
        if #goReturnList > 0 then
            goReturnList = string.sub(goReturnList, 1, -2)
        end
    end

    if #goResultList > 0 then
        text = text .. string.format("%s = func (%s) (%s) {\n", valueName, goArgList, goResultList)
    else
        text = text .. string.format("%s = func (%s) {\n", valueName, goArgList)
    end
    text = text .. "L, value := L, value\n"
    text = text .. "if isAsync {\n"
    text = text .. "    main, thread := L, converter.GetLState(L)\n"
    text = text .. "    threadFn := converter.NewFunction(L, value)\n"
    text = text .. "    defer converter.PutLState(main, thread)\n"
    text = text .. "    L, value = thread, threadFn\n"
    text = text .. "}\n"
    text = text .. "luaArgs := []lua.LValue{}\n"
    text = text .. luaArgList
    text = text ..
        string.format("var err = L.CallByParam(lua.P{Fn: %s, NRet: %d, Protect: true}, luaArgs...)\n", funcName,
            #funcInfo.ResultsInfo)
    text = text .. string.format("    if err != nil {\n")
    text = text .. string.format("        L.RaiseError(\"CallByParam Err %%s\\n\", err.Error())\n")
    text = text .. string.format("    }\n")
    text = text .. luaResultList
    text = text .. string.format("L.Pop(%d)\n", #funcInfo.ResultsInfo)
    text = text .. string.format("return %s\n", goReturnList)
    text = text .. string.format("}\n")
    return text
end

---lv2gArray
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gArray(varInfo, valueName, typeName, indexName, index)
    local text = ""
    if varInfo.CommonInfo.TypeName == "[]byte" then
        return text .. string.format("var %s = ([]byte)(lua.LVAsString(%s))", valueName, indexName)
    elseif GoBindingGenerator.regBytes:MatchString(varInfo.CommonInfo.TypeName) then
        -- return text ..
        --     string.format("var %s = (%s)(lua.LVAsString(%s))", valueName, varInfo.CommonInfo.TypeName, indexName)
        text = text .. string.format("var %s %s\n", valueName, varInfo.CommonInfo.TypeName)
        text = text .. string.format("copy(%s[:], lua.LVAsString(%s))", valueName, indexName)
        return text
    end
    if varInfo.ArrayInfo.ItemInfo.CommonInfo.TypeName == "interface" then
        text = text .. string.format("var %s = []any{}\n", valueName)
    else
        text = text .. string.format("var %s = []%s{}\n", valueName, varInfo.ArrayInfo.ItemInfo.CommonInfo.TypeName)
    end
    if strings.HasPrefix(varInfo.CommonInfo.Name, "...") then
        text = text .. string.format("for i, top := %s, L.GetTop(); i <= top; i++ {\n", index)
        text = text ..
            GoBindingGenerator.lv2gv(varInfo.ArrayInfo.ItemInfo, "gv", varInfo.ArrayInfo.ItemInfo.CommonInfo.GoTypeName,
                "L.Get(i)",
                "i")
        text = text .. string.format("\n%s = append(%s, gv)\n", valueName, valueName)
        text = text .. string.format("}")
    else
        text = text .. string.format("if tb, ok := (%s).(*lua.LTable); ok {\n", indexName)
        text = text .. string.format("    for i, len := 1, tb.Len(); i <= len; i++ {\n")
        text = text ..
            GoBindingGenerator.lv2gv(varInfo.ArrayInfo.ItemInfo, "gv", varInfo.ArrayInfo.ItemInfo.CommonInfo.GoTypeName,
                "tb.RawGetInt(i)", index)
        text = text .. string.format("\n    %s = append(%s, gv)\n", valueName, valueName)
        text = text .. string.format("    }\n")
        text = text .. string.format("}")
    end
    return text
end

---lv2gPointer
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gPointer(varInfo, valueName, typeName, indexName, index)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.PackageName .. "." .. varInfo.CommonInfo.GoTypeName
    end
    if not strings.HasPrefix(TypeName, "*") then
        TypeName = "*" .. TypeName
    end
    if GoBindingGenerator.isPackageType(varInfo.PointerInfo.ElemInfo) then
        text = text .. string.format("var %s %s\n", valueName, TypeName)
        text = text ..
            string.format("if value := LuaValueTo%s(L, %s); value != nil {\n", varInfo.PointerInfo.ElemInfo.CommonInfo
                .GoTypeName,
                indexName)
        text = text .. string.format("    %s = value\n", valueName)
        text = text .. "}"
    else
        if typeName == "any" or typeName == "interface{}" then
            text = text ..
                string.format("var %s = converter.LuaValueToGoAny(L, %s)", valueName, indexName)
        else
            -- text = text ..
            --     string.format("var %s = converter.LuaValueToGoAny(L, %s).(%s)", valueName, indexName, TypeName)
            text = text ..
                string.format("var %s = converter.LuaValueToGoGeneric[%s](L, %s)", valueName, TypeName, indexName)
        end
    end
    return text
end

---lv2gStruct
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gStruct(varInfo, valueName, typeName, indexName, index)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.PackageName .. "." .. varInfo.CommonInfo.GoTypeName
    end
    if GoBindingGenerator.isPackageType(varInfo) then
        text = text .. string.format("var %s %s\n", valueName, TypeName)
        text = text ..
            string.format("if value := LuaValueTo%s(L, %s); value != nil {\n", varInfo.CommonInfo.GoTypeName,
                indexName)
        if strings.HasPrefix(TypeName, "*") then
            text = text .. string.format("    %s = value\n", valueName)
        else
            text = text .. string.format("    %s = *value\n", valueName)
        end
        text = text .. string.format("}")
    else
        text = text .. string.format("var %s %s\n", valueName, TypeName)
        if strings.HasPrefix(TypeName, "*") then
            -- text = text ..
            --     string.format("if value := converter.LuaValueToGoAny(L, %s).(%s); value != nil {\n",
            --         indexName, TypeName)
            text = text ..
                string.format("if value := converter.LuaValueToGoGeneric[%s](L, %s); value != nil {\n",
                    TypeName, indexName)
            text = text .. string.format("    %s = value\n", valueName)
        else
            -- text = text ..
            --     string.format("if value := converter.LuaValueToGoAny(L, %s).(*%s); value != nil {\n",
            --         indexName, TypeName)
            text = text ..
                string.format("if value := converter.LuaValueToGoGeneric[*%s](L, %s); value != nil {\n",
                    TypeName, indexName)
            text = text .. string.format("    %s = *value\n", valueName)
        end
        text = text .. string.format("}")
    end
    return text
end

---lv2gInterface
---@param varInfo parser.VarInfo
---@param valueName string
---@param typeName string
---@param indexName string
---@param index? string
function GoBindingGenerator.lv2gInterface(varInfo, valueName, typeName, indexName, index)
    local text = ""
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.PackageName .. "." .. varInfo.CommonInfo.GoTypeName
    end
    if GoBindingGenerator.isPackageType(varInfo) then
        text = text .. string.format("var %s %s\n", valueName, TypeName)
        text = text ..
            string.format("if value := LuaValueTo%s(L, %s); value != nil {\n", varInfo.CommonInfo.GoTypeName, indexName)
        text = text .. string.format("    %s = value\n", valueName)
        text = text .. "}"
    else
        if typeName == "any" or typeName == "interface{}" then
            text = text ..
                string.format("var %s = converter.LuaValueToGoAny(L, %s)", valueName, indexName)
        else
            text = text ..
                string.format("var %s = converter.LuaValueToGoGeneric[%s](L, %s)", valueName, TypeName, indexName)
        end
    end
    return text
end

---gMethod
---@param varInfo parser.VarInfo
---@param typename string
function GoBindingGenerator.gMethod(varInfo, typename)
    if varInfo.FuncInfo == nil then
        return ""
    end
    local text = ""
    text = text .. string.format("func lua_%s_%s(L *lua.LState) int {\n", typename, varInfo.CommonInfo.Name)
    text = text ..
        string.format("    if obj := LuaValueTo%s(L, L.Get(1)); obj != nil {\n", typename, varInfo.CommonInfo.Name)
    text = text .. GoBindingGenerator.callGoFunc(varInfo, string.format("obj.%s", varInfo.CommonInfo.Name), 2)
    text = text .. string.format("    }\n")
    text = text .. string.format("    L.ArgError(1, \"does not '%s'\")\n", varInfo.CommonInfo.Name)
    text = text .. string.format("    return 0\n")
    text = text .. string.format("}")
    return text
end

---gFunction
---@param varInfo parser.VarInfo
function GoBindingGenerator.gFunction(varInfo)
    local text = ""
    text = text .. string.format("func lua_%s(L *lua.LState) int {\n", varInfo.CommonInfo.Name)
    text = text ..
        GoBindingGenerator.callGoFunc(varInfo,
            string.format("%s.%s", varInfo.CommonInfo.PackageName, varInfo.CommonInfo.Name),
            1)
    text = text .. string.format("}")
    return text
end

return GoBindingGenerator
