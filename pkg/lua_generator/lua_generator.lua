---@meta

error("DO NOT REQUIRE THIS FILE")


---@class generator
generator = {}



---@class generator.Config
local Config = {}
generator.Config = Config

---create Go generator.Config
---@param value? any
---@return generator.Config "Config" 
function Config.New(value) end

---create Go generator.Config
---@param value? table
---@return generator.Config "Config" 
function Config.NewFromTable(value) end

---create Go generator.Config
---@param value? string
---@return generator.Config "Config" 
function Config.NewFromJson(value) end

---create Go generator.Config
---@param value? userdata
---@return generator.Config "Config" 
function Config.NewFromUserData(value) end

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

---create Go generator.Generator
---@param value? any
---@return generator.Generator "Generator" 
function Generator.New(value) end

---create Go generator.Generator
---@param value? table
---@return generator.Generator "Generator" 
function Generator.NewFromTable(value) end

---create Go generator.Generator
---@param value? string
---@return generator.Generator "Generator" 
function Generator.NewFromJson(value) end

---create Go generator.Generator
---@param value? userdata
---@return generator.Generator "Generator" 
function Generator.NewFromUserData(value) end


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

---create Go generator.TemplateData
---@param value? any
---@return generator.TemplateData "TemplateData" 
function TemplateData.New(value) end

---create Go generator.TemplateData
---@param value? table
---@return generator.TemplateData "TemplateData" 
function TemplateData.NewFromTable(value) end

---create Go generator.TemplateData
---@param value? string
---@return generator.TemplateData "TemplateData" 
function TemplateData.NewFromJson(value) end

---create Go generator.TemplateData
---@param value? userdata
---@return generator.TemplateData "TemplateData" 
function TemplateData.NewFromUserData(value) end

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

---create Go generator.TemplateFun
---@param value? any
---@return generator.TemplateFun "TemplateFun" 
function TemplateFun.New(value) end

---create Go generator.TemplateFun
---@param value? table
---@return generator.TemplateFun "TemplateFun" 
function TemplateFun.NewFromTable(value) end

---create Go generator.TemplateFun
---@param value? string
---@return generator.TemplateFun "TemplateFun" 
function TemplateFun.NewFromJson(value) end

---create Go generator.TemplateFun
---@param value? userdata
---@return generator.TemplateFun "TemplateFun" 
function TemplateFun.NewFromUserData(value) end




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









return generator