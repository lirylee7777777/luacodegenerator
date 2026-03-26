--lua声明代码生成
---@class LuaDeclareGenerator
local LuaDeclareGenerator = {}

local function formatName(name)
    local names = {
        "and", "break", "do", "else", "elseif", "end",
        "false", "for", "function", "goto", "if", "in",
        "local", "nil", "not", "or", "repeat", "return",
        "then", "true", "until", "while", }
    for _, n in ipairs(names) do
        if n == name then
            return "_" .. name
        end
    end
    return name
end

---gLuaType
---@param varInfo parser.VarInfo
function LuaDeclareGenerator.gLuaType(varInfo)
    local packageName = varInfo.CommonInfo.PackageName
    local name = varInfo.CommonInfo.Name
    local text = ""

    local fields = nil
    local methods = nil
    if varInfo.VarType == "struct" then
        fields = varInfo.StructInfo.Fields
        methods = varInfo.StructInfo.Methods
    end
    if varInfo.VarType == "interface" then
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
        if varInfo.CommonInfo.Doc ~= nil and #varInfo.CommonInfo.Doc > 0 then
            text = text .. string.format("%s\n", strings.ReplaceAll(varInfo.CommonInfo.Doc, "//", "--"))
        end
        local params = ""
        local paramsInfo = funcInfo.ParamsInfo
        if paramsInfo ~= nil then
            for j = 1, #paramsInfo, 1 do
                local paramInfo = paramsInfo[j]
                if paramInfo.CommonInfo.TypeName == "*lua.LState" then

                else
                    local paramName = paramInfo.CommonInfo.Name
                    if strings.HasPrefix(paramName, "...") then
                        paramName = "..."
                    end
                    if #paramName <= 0 then
                        paramName = string.format("a%d", j)
                    end
                    paramName = formatName(paramName)
                    local TypeName = paramInfo.CommonInfo.TypeName
                    if #TypeName <= 0 then
                        TypeName = paramInfo.CommonInfo.GoTypeName
                    end
                    text = text ..
                        string.format("---@param %s %s|any \"%s\"\n", paramName, paramInfo.CommonInfo.LuaTypeName,
                            TypeName)
                    params = params .. paramName .. ", "
                end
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
                        string.format("---@return %s|any %s \"%s\"\n", resultInfo.CommonInfo.LuaTypeName,
                            resultInfo.CommonInfo.Name, TypeName)
                else
                    text = text ..
                        string.format("---@return %s|any r%d \"%s\"\n", resultInfo.CommonInfo.LuaTypeName, j, TypeName)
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
    text = text .. string.format("---@type %s|any\n", varInfo.CommonInfo.LuaTypeName)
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
