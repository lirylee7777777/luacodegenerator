require(".class")
require("fmt")
require("strings")
require("filepath")
require("bytes")

---@type os
local os = require("go_os")

---@class Generator
local Generator = Class("Generator")
local templates = require(".templates")

-- 辅助函数: GoQualifier
local function GoQualifier(p)
    return p:Name()
end

-- 辅助函数: LuaQualifier
local function LuaQualifier(p)
    return p:Name()
end

---ParseList 解析逗号分隔的列表
---@param s string
---@return string[]|nil
function Generator.ParseList(s)
    if s == "" then
        return nil
    end

    local parts = strings.Split(s, ",")
    local result = {}

    for _, part in ipairs(parts) do
        local trimmed = strings.TrimSpace(part)
        if trimmed ~= "" then
            result[#result + 1] = trimmed
        end
    end

    return result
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

---@class Config
---@field OutputDir string 输出目录
---@field PackageName string 包名
---@field TemplateDir string 自定义模板目录
---@field ExcludeTypes string[] 排除的类型列表
---@field ExcludeFuncs string[] 排除的函数列表
---@field IncludeTypes string[] 包含的类型列表
---@field IncludeFuncs string[] 包含的函数列表

---Constructor 创建 Generator 实例
---@param parseResult table ParsePackage 的返回结果
---@param config Config|nil 配置对象
function Generator:Constructor(parseResult, config)
    if config == nil then
        config = {
            OutputDir    = "./lua_bindings/lua_" .. parseResult.Package.Name,
            PackageName  = "bindings",
            TemplateDir  = "",
            ExcludeTypes = {},
            ExcludeFuncs = {},
            IncludeTypes = {},
            IncludeFuncs = {},
        }
    end

    self.pkg           = parseResult.Package
    self.config        = config
    self.outputDir     = config.OutputDir
    self.funcMap       = {} -- 模板函数映射表
    self.templates     = nil
    self.templateData  = nil -- 🔥 新增：缓存模板数据
end

---RegistTemplateFun 注册模板函数
---@param name string 函数名
---@param templateFun function 模板函数: fun(v: VarInfo, ...: string[]): any
function Generator:RegistTemplateFun(name, templateFun)
    self.funcMap[name] = templateFun
end

---LoadTemplates 加载模板
---@param customTemplateDir string|nil 自定义模板目录
---@return string|nil 错误信息
function Generator:LoadTemplates(TemplateFS, customTemplateDir)
    local tmpl, err = templates.LoadTemplates(TemplateFS, self.funcMap)
    if err ~= nil then
        return fmt.Errorf("failed to load builtin templates: %w", err)
    end
    self.templates = tmpl

    if customTemplateDir ~= "" then
        local _, err = self.templates:ParseGlob(filepath.Join(customTemplateDir, "*.tmpl"))
        if err ~= nil then
            return fmt.Errorf("failed to parse custom templates: %w", err)
        end
    end

    return nil
end

---GenerateGoBindingFile 生成 Go 绑定文件
---@param files string[] 模板文件名列表
---@return string|nil 错误信息
function Generator:GenerateGoBindingFile(files)
    -- 创建输出目录
    local err = os.MkdirAll(self.outputDir, tonumber("0755", 8))
    if err ~= nil then
        return fmt.Errorf("failed to create output directory: %s %v", self.outputDir, err)
    end

    local outputName = "lua_" .. self.pkg.Name .. ".go"
    local outputContent = ""

    for _, templateName in ipairs(files) do
        local content, err = self:generateFile(templateName)
        if err ~= nil then
            return fmt.Errorf("failed to generate %s: %v", templateName, err)
        end
        outputContent = outputContent .. content
    end

    local outputPath = filepath.Join(self.outputDir, outputName)
    local err = os.WriteFile(outputPath, outputContent, tonumber("0644", 8))
    if err ~= nil then
        return fmt.Errorf("failed to write %s: %v", outputName, err)
    end

    return nil
end

---GenerateLuaBindingFile 生成 Lua 绑定文件
---@param files string[] 模板文件名列表
---@return string|nil 错误信息
function Generator:GenerateLuaBindingFile(files)
    -- 创建输出目录
    local err = os.MkdirAll(self.outputDir, tonumber("0755", 8))
    if err ~= nil then
        return fmt.Errorf("failed to create output directory: %v", err)
    end

    local outputName = "lua_" .. self.pkg.Name .. ".lua"
    local outputContent = ""

    for _, templateName in ipairs(files) do
        local content, err = self:generateFile(templateName)
        if err ~= nil then
            return fmt.Errorf("failed to generate %s: %v", templateName, err)
        end
        outputContent = outputContent .. content
    end

    local outputPath = filepath.Join(self.outputDir, outputName)
    local err = os.WriteFile(outputPath, outputContent, tonumber("0644", 8))
    if err ~= nil then
        return fmt.Errorf("failed to write %s: %v", outputName, err)
    end

    return nil
end

---generateFile 生成单个文件的内容
---@param templateName string 模板名称
---@return string|nil 内容
---@return string|nil 错误信息
function Generator:generateFile(templateName)
    local tmpl = self.templates:Lookup(templateName)
    if tmpl == nil then
        return "", fmt.Errorf("template not found: %s", templateName)
    end

    local buf = bytes.Buffer.New()
    -- 🔥 优化：使用缓存的模板数据
    local data = self.templateData
    if data == nil then
        data = self:buildTemplateData()
        self.templateData = data
    end

    local err = tmpl:Execute(buf, data)
    if err ~= nil then
        return "", fmt.Errorf("template execution failed: %w", err)
    end

    return buf:String(), nil
end

---buildTemplateData 构建模板数据
---@return table
function Generator:buildTemplateData()
    local types = self:filterTypes()
    local functions = self:filterFunctions()
    local variables = self.pkg.Variables or {}
    local constants = self.pkg.Constants or {}

    -- 排序
    types = sortSlice(types, function(a, b)
        return a.CommonInfo.Name < b.CommonInfo.Name
    end)

    functions = sortSlice(functions, function(a, b)
        return a.CommonInfo.Name < b.CommonInfo.Name
    end)

    variables = sortSlice(variables, function(a, b)
        return a.CommonInfo.Name < b.CommonInfo.Name
    end)

    constants = sortSlice(constants, function(a, b)
        return a.CommonInfo.Name < b.CommonInfo.Name
    end)

    for _, v in ipairs(types) do
        local structInfo = v.StructInfo
        if structInfo ~= nil then
            structInfo.Fields = sortSlice(structInfo.Fields, function(a, b)
                return a.CommonInfo.Name < b.CommonInfo.Name
            end)
            structInfo.Methods = sortSlice(structInfo.Methods, function(a, b)
                return a.CommonInfo.Name < b.CommonInfo.Name
            end)
        end
        local interfaceInfo = v.InterfaceInfo
        if interfaceInfo ~= nil then
            interfaceInfo.Methods = sortSlice(interfaceInfo.Methods, function(a, b)
                return a.CommonInfo.Name < b.CommonInfo.Name
            end)
        end
    end

    return {
        PackageName = self.pkg.Name,
        PackageInfo = self.pkg,
        Doc = self.pkg.Doc or "",
        Types = types,
        Functions = functions,
        Variables = variables,
        Constants = constants,
    }
end

---filterTypes 过滤类型
---@return table[]
function Generator:filterTypes()
    local types = {}

    for _, typ in ipairs(self.pkg.Types or {}) do
        -- 检查排除列表
        if self:isExcluded(typ.CommonInfo.Name, self.config.ExcludeTypes) then
            -- 跳过
        elseif self:isIncluded(typ.CommonInfo.Name, self.config.IncludeTypes) then
            types[#types + 1] = typ
        elseif (self.config.IncludeTypes == nil or #self.config.IncludeTypes == 0) then
            -- 如果没有包含列表，则包含所有未排除的
            types[#types + 1] = typ
        end
    end

    return types
end

---filterFunctions 过滤函数
---@return table[]
function Generator:filterFunctions()
    local funcs = {}

    for _, fn in ipairs(self.pkg.Functions or {}) do
        -- 检查排除列表
        if self:isExcluded(fn.CommonInfo.Name, self.config.ExcludeFuncs) then
            -- 跳过
        elseif self:isIncluded(fn.CommonInfo.Name, self.config.IncludeFuncs) then
            funcs[#funcs + 1] = fn
        elseif (self.config.IncludeFuncs == nil or #self.config.IncludeFuncs == 0) then
            -- 如果没有包含列表，则包含所有未排除的
            funcs[#funcs + 1] = fn
        end
    end

    return funcs
end

---isExcluded 检查是否被排除
---@param name string 名称
---@param excludeList string[] 排除列表
---@return boolean
function Generator:isExcluded(name, excludeList)
    if excludeList == nil then
        return false
    end

    -- 🔥 优化：构建excludeSet缓存（只构建一次）
    if self.excludeSet == nil then
        self.excludeSet = {}
        for _, excl in ipairs(excludeList) do
            self.excludeSet[excl] = true
        end
    end

    return self.excludeSet[name] == true
end

---isIncluded 检查是否被包含
---@param name string 名称
---@param includeList string[] 包含列表
---@return boolean
function Generator:isIncluded(name, includeList)
    if includeList == nil or #includeList == 0 then
        return true -- 空列表表示包含所有
    end

    -- 🔥 优化：构建includeSet缓存（只构建一次）
    if self.includeSet == nil then
        self.includeSet = {}
        for _, incl in ipairs(includeList) do
            self.includeSet[incl] = true
        end
    end

    return self.includeSet[name] == true
end

return Generator
