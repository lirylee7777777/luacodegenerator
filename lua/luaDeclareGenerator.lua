--lua声明代码生成
---@class LuaDeclareGenerator
local LuaDeclareGenerator = {}

---gLuaType
---@param varInfo parser.VarInfo
function LuaDeclareGenerator.gLuaType(varInfo)
    local packageName = varInfo.CommonInfo.PackageName
    local name = varInfo.CommonInfo.Name
    local text = ""
    text = text .. string.format("---@class %s.%s\n", packageName, name)
    text = text .. string.format("local %s = {}\n", name)
    text = text .. string.format("%s.%s = %s\n", packageName, name, name)
    text = text .. "\n"

    local createName = { "New", "NewFromTable", "NewFromJson", "NewFromUserData" }
    local createType = { "any", "table", "string", "userdata" }
    for i = 1, #createName, 1 do
        local name = createName[i]
        local typ = createType[i]
        text = text .. string.format("---create Go %s.%s\n", varInfo.CommonInfo.PackageName, varInfo.CommonInfo.Name)
        text = text .. string.format("---@param value? %s\n", typ)
        text = text .. string.format("---@return %s.%s \"%s\" \n", varInfo.CommonInfo.PackageName,
            varInfo.CommonInfo.Name, varInfo.CommonInfo.Name)
        text = text .. string.format("function %s.%s(value) end\n\n", varInfo.CommonInfo.Name, name)
    end

    local fields = nil
    local methods = nil
    if varInfo.StructInfo ~= nil then
        fields = varInfo.StructInfo.Fields
        methods = varInfo.StructInfo.Methods
    end
    if varInfo.InterfaceInfo ~= nil then
        methods = varInfo.InterfaceInfo.Methods
    end
    if fields ~= nil then
        for i = 1, #fields, 1 do
            local v = fields[i]
            text = text .. LuaDeclareGenerator.gLuaVariable(v, name)
            text = text .. "\n"
        end
    end

    if methods ~= nil then
        for i = 1, #methods, 1 do
            local v = methods[i]
            text = text .. LuaDeclareGenerator.gLuaFunction(v, name, true)
        end
    end

    return text
end

---gLuaFunction
---@param varInfo parser.VarInfo
---@param name string|nil
---@param isMethod? boolean
function LuaDeclareGenerator.gLuaFunction(varInfo, name, isMethod)
    local text = ""
    local funcInfo = varInfo.FuncInfo
    if funcInfo ~= nil then
        text = text .. "\n"
        text = text .. string.format("---%s\n", varInfo.CommonInfo.Name)
        local TypeName = varInfo.CommonInfo.TypeName
        if #TypeName <= 0 then
            TypeName = varInfo.CommonInfo.GoTypeName
        end
        text = text .. string.format("---%s\n", TypeName)
        if #varInfo.CommonInfo.Doc > 0 then
            text = text .. string.format("%s\n", strings.ReplaceAll(varInfo.CommonInfo.Doc, "//", "--"))
        end
        local params = ""
        local paramsInfo = funcInfo.ParamsInfo
        if paramsInfo ~= nil then
            for j = 1, #paramsInfo, 1 do
                local paramInfo = paramsInfo[j]
                local paramName = paramInfo.CommonInfo.Name
                if strings.HasPrefix(paramName, "...") then
                    paramName = "..."
                end
                if #paramName <= 0 then
                    paramName = string.format("a%d", j)
                end
                local TypeName = paramInfo.CommonInfo.TypeName
                if #TypeName <= 0 then
                    TypeName = paramInfo.CommonInfo.GoTypeName
                end
                text = text ..
                    string.format("---@param %s %s \"%s\"\n", paramName, paramInfo.CommonInfo.LuaTypeName, TypeName)
                params = params .. paramName .. ", "
            end
        end
        local resultsInfo = funcInfo.ResultsInfo
        if resultsInfo ~= nil then
            for j = 1, #resultsInfo, 1 do
                local resultInfo = resultsInfo[j]
                local TypeName = resultInfo.CommonInfo.TypeName
                if #TypeName <= 0 then
                    TypeName = resultInfo.CommonInfo.GoTypeName
                end
                if #resultInfo.CommonInfo.Name > 0 then
                    text = text ..
                        string.format("---@return %s %s \"%s\"\n", resultInfo.CommonInfo.LuaTypeName,
                            resultInfo.CommonInfo.Name, TypeName)
                else
                    text = text ..
                        string.format("---@return %s r%d \"%s\"\n", resultInfo.CommonInfo.LuaTypeName, j, TypeName)
                end
            end
        end
        if #params > 0 then
            params = string.sub(params, 0, -3)
        end
        if name ~= nil then
            if isMethod then
                text = text .. string.format("function %s:%s(%s) end\n", name, varInfo.CommonInfo.Name, params)
            else
                text = text .. string.format("function %s.%s(%s) end\n", name, varInfo.CommonInfo.Name, params)
            end
        else
            text = text .. string.format("function %s(%s) end\n", varInfo.CommonInfo.Name, params)
        end
        text = text .. "\n"
    end
    return text
end

---gLuaVariable
---@param varInfo parser.VarInfo
function LuaDeclareGenerator.gLuaVariable(varInfo, name)
    local text = ""
    text = text .. string.format("---%s\n", varInfo.CommonInfo.Name)
    local TypeName = varInfo.CommonInfo.TypeName
    if #TypeName <= 0 then
        TypeName = varInfo.CommonInfo.GoTypeName
    end
    text = text .. string.format("---%s\n", TypeName)
    if #varInfo.CommonInfo.Doc > 0 then
        text = text .. string.format("%s\n", strings.ReplaceAll(varInfo.CommonInfo.Doc, "//", "--"))
    end
    text = text .. string.format("---@type %s\n", varInfo.CommonInfo.LuaTypeName)
    text = text .. string.format("%s.%s = nil\n", name, varInfo.CommonInfo.Name)
    return text
end

---gTypeCreate
---@param varInfo parser.VarInfo
function LuaDeclareGenerator.gTypeCreate(varInfo)
    local text = ""

    return text
end

return LuaDeclareGenerator
