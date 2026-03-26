---@meta

error("DO NOT REQUIRE THIS FILE")


---@class generator
generator = {}


---@class generator.Config
local Config = {}
generator.Config = Config

---check Type "*generator.Config"
---@param value? any
---@return boolean
function Config.Check(value) end

---create Go "generator.Config"
---@param value? any
---@return generator.Config|any "*generator.Config"
function Config.New(value) end

---create Go "generator.Config"
---@param value? table|any
---@return generator.Config|any "*generator.Config"
function Config.NewFromTable(value) end

---create Go "generator.Config"
---@param value? string|any
---@return generator.Config|any "*generator.Config"
function Config.NewFromJson(value) end

---create Go "generator.Config"
---@param value? userdata|any
---@return generator.Config|any "*generator.Config"
function Config.NewFromUserData(value) end

---ExcludeFuncs
---[]string
---@type string[]|any
Config.ExcludeFuncs = nil

---ExcludeTypes
---[]string
---@type string[]|any
Config.ExcludeTypes = nil

---IncludeFuncs
---[]string
---@type string[]|any
Config.IncludeFuncs = nil

---IncludeTypes
---[]string
---@type string[]|any
Config.IncludeTypes = nil

---OutputDir
---string
---@type string|any
Config.OutputDir = nil

---PackageName
---string
---@type string|any
Config.PackageName = nil

---TemplateDir
---string
---@type string|any
Config.TemplateDir = nil


---@class generator.Generator
local Generator = {}
generator.Generator = Generator

---check Type "*generator.Generator"
---@param value? any
---@return boolean
function Generator.Check(value) end

---create Go "generator.Generator"
---@param value? any
---@return generator.Generator|any "*generator.Generator"
function Generator.New(value) end

---create Go "generator.Generator"
---@param value? table|any
---@return generator.Generator|any "*generator.Generator"
function Generator.NewFromTable(value) end

---create Go "generator.Generator"
---@param value? string|any
---@return generator.Generator|any "*generator.Generator"
function Generator.NewFromJson(value) end

---create Go "generator.Generator"
---@param value? userdata|any
---@return generator.Generator|any "*generator.Generator"
function Generator.NewFromUserData(value) end


---GenerateGoBindingFile
---func([]string) error
---@param files string[]|any "[]string"
---@return string|nil|any r1 "error"
function Generator:GenerateGoBindingFile(files) end


---GenerateLuaBindingFile
---func([]string) error
---@param files string[]|any "[]string"
---@return string|nil|any r1 "error"
function Generator:GenerateLuaBindingFile(files) end


---LoadTemplates
---func(string) error
-- loadTemplates 加载模板
---@param customTemplateDir string|any "string"
---@return string|nil|any r1 "error"
function Generator:LoadTemplates(customTemplateDir) end


---RegistTemplateFun
---func(string, generator.TemplateFun)
---@param name string|any "string"
---@param templateFun generator.TemplateFun|any "generator.TemplateFun"
function Generator:RegistTemplateFun(name, templateFun) end


---@class generator.TemplateData
local TemplateData = {}
generator.TemplateData = TemplateData

---check Type "*generator.TemplateData"
---@param value? any
---@return boolean
function TemplateData.Check(value) end

---create Go "generator.TemplateData"
---@param value? any
---@return generator.TemplateData|any "*generator.TemplateData"
function TemplateData.New(value) end

---create Go "generator.TemplateData"
---@param value? table|any
---@return generator.TemplateData|any "*generator.TemplateData"
function TemplateData.NewFromTable(value) end

---create Go "generator.TemplateData"
---@param value? string|any
---@return generator.TemplateData|any "*generator.TemplateData"
function TemplateData.NewFromJson(value) end

---create Go "generator.TemplateData"
---@param value? userdata|any
---@return generator.TemplateData|any "*generator.TemplateData"
function TemplateData.NewFromUserData(value) end

---Constants
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
TemplateData.Constants = nil

---Doc
---string
---@type string|any
TemplateData.Doc = nil

---Functions
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
TemplateData.Functions = nil

---Interfaces
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
TemplateData.Interfaces = nil

---PackageInfo
---*parser.PackageInfo
---@type parser.PackageInfo|any
TemplateData.PackageInfo = nil

---PackageName
---string
---@type string|any
TemplateData.PackageName = nil

---Types
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
TemplateData.Types = nil

---Variables
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
TemplateData.Variables = nil


---@class generator.TemplateFun
local TemplateFun = {}
generator.TemplateFun = TemplateFun

---check Type "generator.TemplateFun"
---@param value? any
---@return boolean
function TemplateFun.Check(value) end

---create Go "generator.TemplateFun"
---@param value? any
---@return generator.TemplateFun|any "generator.TemplateFun"
function TemplateFun.New(value) end

---create Go "generator.TemplateFun"
---@param value? table|any
---@return generator.TemplateFun|any "generator.TemplateFun"
function TemplateFun.NewFromTable(value) end

---create Go "generator.TemplateFun"
---@param value? string|any
---@return generator.TemplateFun|any "generator.TemplateFun"
function TemplateFun.NewFromJson(value) end

---create Go "generator.TemplateFun"
---@param value? userdata|any
---@return generator.TemplateFun|any "generator.TemplateFun"
function TemplateFun.NewFromUserData(value) end




---At
---func([]any, int) any
---@param slice T[]|any "[]any"
---@param index number|any "int"
---@return any|any r1 "any"
function generator.At(slice, index) end




---Contains
---func([]any, any) bool
---@param slice T[]|any "[]any"
---@param element any|any "any"
---@return boolean|any r1 "bool"
function generator.Contains(slice, element) end


-- 判断首字母是否小写

---IsFirstLetterLower
---func(string) bool
-- 判断首字母是否小写
---@param s string|any "string"
---@return boolean|any r1 "bool"
function generator.IsFirstLetterLower(s) end


-- 判断首字母是否大写

---IsFirstLetterUpper
---func(string) bool
-- 判断首字母是否大写
---@param s string|any "string"
---@return boolean|any r1 "bool"
function generator.IsFirstLetterUpper(s) end




---NewGenerator
---func(*parser.ParseResult, *generator.Config) (*generator.Generator, error)
---@param result parser.ParseResult|any "*parser.ParseResult"
---@param config generator.Config|any "*generator.Config"
---@return generator.Generator|any r1 "*generator.Generator"
---@return string|nil|any r2 "error"
function generator.NewGenerator(result, config) end


-- parseList 解析逗号分隔的列表

---ParseList
---func(string) []string
-- parseList 解析逗号分隔的列表
---@param s string|any "string"
---@return string[]|any r1 "[]string"
function generator.ParseList(s) end




---Qualifier
---func(*types.Package) string
---@param p types.Package|any "*types.Package"
---@return string|any r1 "string"
function generator.Qualifier(p) end



return generator