---@meta

error("DO NOT REQUIRE THIS FILE")


---@class generator
generator = {}



---@class generator.Config
local Config = {}
generator.Config = Config

---OutputDir
---string
---@type string
Config.OutputDir = nil

---PackageName
---string
---@type string
Config.PackageName = nil

---TemplateDir
---string
---@type string
Config.TemplateDir = nil

---ExcludeTypes
---[]string
---@type string[]
Config.ExcludeTypes = nil

---ExcludeFuncs
---[]string
---@type string[]
Config.ExcludeFuncs = nil

---IncludeTypes
---[]string
---@type string[]
Config.IncludeTypes = nil

---IncludeFuncs
---[]string
---@type string[]
Config.IncludeFuncs = nil



---@class generator.Generator
local Generator = {}
generator.Generator = Generator


---RegistTemplateFun
---func(string, generator.TemplateFun)
---@param name string "string"
---@param templateFun generator.TemplateFun "generator.TemplateFun"
function Generator:RegistTemplateFun(name, templateFun) end


---LoadTemplates
---func(string) error
-- loadTemplates 加载模板
---@param customTemplateDir string "string"
---@return string|nil r1 "error"
function Generator:LoadTemplates(customTemplateDir) end


---GenerateGoBindingFile
---func([]string) error
---@param files string[] "[]string"
---@return string|nil r1 "error"
function Generator:GenerateGoBindingFile(files) end


---GenerateLuaBindingFile
---func([]string) error
---@param files string[] "[]string"
---@return string|nil r1 "error"
function Generator:GenerateLuaBindingFile(files) end



---@class generator.TemplateData
local TemplateData = {}
generator.TemplateData = TemplateData

---PackageName
---string
---@type string
TemplateData.PackageName = nil

---PackageInfo
---*parser.PackageInfo
---@type parser.PackageInfo
TemplateData.PackageInfo = nil

---Doc
---string
---@type string
TemplateData.Doc = nil

---Types
---[]*parser.VarInfo
---@type parser.VarInfo[]
TemplateData.Types = nil

---Functions
---[]*parser.VarInfo
---@type parser.VarInfo[]
TemplateData.Functions = nil

---Interfaces
---[]*parser.VarInfo
---@type parser.VarInfo[]
TemplateData.Interfaces = nil

---Variables
---[]*parser.VarInfo
---@type parser.VarInfo[]
TemplateData.Variables = nil

---Constants
---[]*parser.VarInfo
---@type parser.VarInfo[]
TemplateData.Constants = nil



---@class generator.TemplateFun
local TemplateFun = {}
generator.TemplateFun = TemplateFun




---At
---func([]any, int) any
---@param slice T[] "[]any"
---@param index number "int"
---@return any r1 "any"
function generator.At(slice, index) end




---Contains
---func([]any, any) bool
---@param slice T[] "[]any"
---@param element any "any"
---@return boolean r1 "bool"
function generator.Contains(slice, element) end


-- 判断首字母是否小写

---IsFirstLetterLower
---func(string) bool
-- 判断首字母是否小写
---@param s string "string"
---@return boolean r1 "bool"
function generator.IsFirstLetterLower(s) end


-- 判断首字母是否大写

---IsFirstLetterUpper
---func(string) bool
-- 判断首字母是否大写
---@param s string "string"
---@return boolean r1 "bool"
function generator.IsFirstLetterUpper(s) end




---NewGenerator
---func(*parser.ParseResult, *generator.Config) (*generator.Generator, error)
---@param result parser.ParseResult "*parser.ParseResult"
---@param config generator.Config "*generator.Config"
---@return generator.Generator r1 "*generator.Generator"
---@return string|nil r2 "error"
function generator.NewGenerator(result, config) end


-- parseList 解析逗号分隔的列表

---ParseList
---func(string) []string
-- parseList 解析逗号分隔的列表
---@param s string "string"
---@return string[] r1 "[]string"
function generator.ParseList(s) end




---Qualifier
---func(*types.Package) string
---@param p types.Package "*types.Package"
---@return string r1 "string"
function generator.Qualifier(p) end




---@class generator.GoTypeCreator
local GoTypeCreator = {}
generator.GoTypeCreator = GoTypeCreator


---create Go generator.Config
---@param value? table|string|generator.Config|userdata|nil
---@return generator.Config "Config" 
function GoTypeCreator.NewConfig(value) end

---create Go generator.Generator
---@param value? table|string|generator.Generator|userdata|nil
---@return generator.Generator "Generator" 
function GoTypeCreator.NewGenerator(value) end

---create Go generator.TemplateData
---@param value? table|string|generator.TemplateData|userdata|nil
---@return generator.TemplateData "TemplateData" 
function GoTypeCreator.NewTemplateData(value) end

---create Go generator.TemplateFun
---@param value? table|string|generator.TemplateFun|userdata|nil
---@return generator.TemplateFun "TemplateFun" 
function GoTypeCreator.NewTemplateFun(value) end


return generator