require("strings")

---@class TemplateFuncMap
---@field GoBindingGenerator GoBindingGenerator|nil
---@field LuaDeclareGenerator LuaDeclareGenerator|nil
local TemplateFuncMap = {
    GoBindingGenerator = nil,
    LuaDeclareGenerator = nil,
}

-- 判断首字母是否为大写
local function isFirstLetterUppercase(str)
    if not str or str == "" then
        return false
    end
    -- %u 匹配大写字母
    return string.match(str, "^%u") ~= nil
end

-- 判断首字母是否为小写
local function isFirstLetterLowercase(str)
    if not str or str == "" then
        return false
    end
    -- %l 匹配小写字母
    return string.match(str, "^%l") ~= nil
end

---formatDoc
---@param varInfo parser.VarInfo
---@return string
function TemplateFuncMap.formatDoc(varInfo)
    local doc = varInfo.CommonInfo.Doc
    return strings.ReplaceAll(doc, "//", "--")
end

---formatDoc
---@param varInfo parser.VarInfo
---@return boolean
function TemplateFuncMap.isExportType(varInfo)
    if not varInfo.CommonInfo.IsExported then
        return false
    end
    if varInfo.VarType ~= "struct" and varInfo.VarType ~= "interface" then
        return false
    end
    return true
end

---isExportField
---@param varInfo parser.VarInfo
---@return boolean
function TemplateFuncMap.isExportField(varInfo)
    if not varInfo.CommonInfo.IsExported then
        return false
    end
    if strings.Contains(varInfo.CommonInfo.GoTypeName, "chan ") then
        return false
    end
    if strings.Contains(varInfo.CommonInfo.LuaTypeName, ".") then
        local tpy = strings.Split(varInfo.CommonInfo.LuaTypeName, ".")[2]
        if not isFirstLetterUppercase(tpy) then
            return false
        end
    end
    return true
end

---isExportMethod
---@param varInfo parser.VarInfo
---@return boolean
function TemplateFuncMap.isExportMethod(varInfo)
    if not varInfo.CommonInfo.IsExported then
        return false
    end
    if varInfo.FuncInfo == nil then
        return false
    end
    return true
end

---getFields
---@param varInfo parser.VarInfo
function TemplateFuncMap.getFields(varInfo)
    if varInfo.StructInfo ~= nil then
        return varInfo.StructInfo.Fields
    end
    return nil
end

---getMethods
---@param varInfo parser.VarInfo
function TemplateFuncMap.getMethods(varInfo)
    if varInfo.VarType == "struct" then
        return varInfo.StructInfo.Methods
    end
    if varInfo.VarType == "interface" then
        return varInfo.InterfaceInfo.Methods
    end
    return nil
end

---goValueToLuaValue
---@param varInfo parser.VarInfo
---@param valuename string
---@param typename string
function TemplateFuncMap.goValueToLuaValue(varInfo, valuename, typename)
    return TemplateFuncMap.GoBindingGenerator.gv2lv(varInfo, valuename, typename)
end

---luaValueToGoValue
---@param varInfo parser.VarInfo
---@param valuename string
---@param typename string
function TemplateFuncMap.luaValueToGoValue(varInfo, valuename, typename)
    return TemplateFuncMap.GoBindingGenerator.lv2gv(varInfo, valuename, typename, "L.Get(index)", "index")
end

---generateMethod
---@param varInfo parser.VarInfo
---@param typename string
function TemplateFuncMap.generateMethod(varInfo, typename)
    return TemplateFuncMap.GoBindingGenerator.gMethod(varInfo, typename)
end

---generateFunction
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateFunction(varInfo)
    return TemplateFuncMap.GoBindingGenerator.gFunction(varInfo)
end

---generateLuaType
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateLuaType(varInfo)
    return TemplateFuncMap.LuaDeclareGenerator.gLuaType(varInfo)
end

---generateLuaFunction
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateLuaFunction(varInfo)
    return TemplateFuncMap.LuaDeclareGenerator.gLuaFunction(varInfo, varInfo.CommonInfo.PackageName)
end

---generateLuaVariable
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateLuaVariable(varInfo)
    return TemplateFuncMap.LuaDeclareGenerator.gLuaVariable(varInfo, varInfo.CommonInfo.PackageName)
end

---generateLuaConstant
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateLuaConstant(varInfo)
    return TemplateFuncMap.LuaDeclareGenerator.gLuaVariable(varInfo, varInfo.CommonInfo.PackageName)
end

---generateLuaConstant
---@param varInfo parser.VarInfo
function TemplateFuncMap.generateLuaTypeCreate(varInfo)
    return TemplateFuncMap.LuaDeclareGenerator.gTypeCreate(varInfo)
end

return TemplateFuncMap
