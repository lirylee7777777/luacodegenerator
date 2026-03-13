---@meta

error("DO NOT REQUIRE THIS FILE")


---@class parser
parser = {}



---@class parser.ArrayInfo
local ArrayInfo = {}
parser.ArrayInfo = ArrayInfo

---ItemInfo
---*parser.VarInfo
---@type parser.VarInfo
ArrayInfo.ItemInfo = nil



---@class parser.CommonInfo
local CommonInfo = {}
parser.CommonInfo = CommonInfo

---Name
---string
---@type string
CommonInfo.Name = nil

---PackageName
---string
---@type string
CommonInfo.PackageName = nil

---Doc
---string
---@type string
CommonInfo.Doc = nil

---IsExported
---bool
---@type boolean
CommonInfo.IsExported = nil

---Type
---types.Type
---@type types.Type
CommonInfo.Type = nil

---TypeName
---string
---@type string
CommonInfo.TypeName = nil

---BasicTypeName
---string
---@type string
CommonInfo.BasicTypeName = nil

---Tags
---string
---@type string
CommonInfo.Tags = nil

---GoTypeName
---string
---@type string
CommonInfo.GoTypeName = nil

---LuaTypeName
---string
---@type string
CommonInfo.LuaTypeName = nil



---@class parser.FuncInfo
local FuncInfo = {}
parser.FuncInfo = FuncInfo

---ParamsInfo
---[]*parser.VarInfo
---@type parser.VarInfo[]
FuncInfo.ParamsInfo = nil

---ResultsInfo
---[]*parser.VarInfo
---@type parser.VarInfo[]
FuncInfo.ResultsInfo = nil

---IsVariadic
---bool
---@type boolean
FuncInfo.IsVariadic = nil



---@class parser.InterfaceInfo
local InterfaceInfo = {}
parser.InterfaceInfo = InterfaceInfo

---Methods
---[]*parser.VarInfo
---@type parser.VarInfo[]
InterfaceInfo.Methods = nil



---@class parser.PackageInfo
local PackageInfo = {}
parser.PackageInfo = PackageInfo

---Name
---string
---@type string
PackageInfo.Name = nil

---Path
---string
---@type string
PackageInfo.Path = nil

---Doc
---string
---@type string
PackageInfo.Doc = nil

---Types
---[]*parser.VarInfo
---@type parser.VarInfo[]
PackageInfo.Types = nil

---Functions
---[]*parser.VarInfo
---@type parser.VarInfo[]
PackageInfo.Functions = nil

---Variables
---[]*parser.VarInfo
---@type parser.VarInfo[]
PackageInfo.Variables = nil

---Constants
---[]*parser.VarInfo
---@type parser.VarInfo[]
PackageInfo.Constants = nil

---Files
---[]string
---@type string[]
PackageInfo.Files = nil



---@class parser.ParseResult
local ParseResult = {}
parser.ParseResult = ParseResult

---Package
---*parser.PackageInfo
---@type parser.PackageInfo
ParseResult.Package = nil

---Errors
---[]error
---@type error[]
ParseResult.Errors = nil


-- Parser Go 代码解析器
---@class parser.Parser
local Parser = {}
parser.Parser = Parser


---ParsePackage
---func(string) (*parser.ParseResult, error)
---@param pkgPath string "string"
---@return parser.ParseResult r1 "*parser.ParseResult"
---@return string|nil r2 "error"
function Parser:ParsePackage(pkgPath) end


---GetGoTypeName
---func(*parser.VarInfo) string
---@param varInfo parser.VarInfo "*parser.VarInfo"
---@return string r1 "string"
function Parser:GetGoTypeName(varInfo) end


---GetLuaTypeName
---func(*parser.VarInfo) string
---@param varInfo parser.VarInfo "*parser.VarInfo"
---@return string r1 "string"
function Parser:GetLuaTypeName(varInfo) end



---@class parser.PointerInfo
local PointerInfo = {}
parser.PointerInfo = PointerInfo

---ElemInfo
---*parser.VarInfo
---@type parser.VarInfo
PointerInfo.ElemInfo = nil



---@class parser.StructInfo
local StructInfo = {}
parser.StructInfo = StructInfo

---Fields
---[]*parser.VarInfo
---@type parser.VarInfo[]
StructInfo.Fields = nil

---Methods
---[]*parser.VarInfo
---@type parser.VarInfo[]
StructInfo.Methods = nil



---@class parser.VarInfo
local VarInfo = {}
parser.VarInfo = VarInfo

---VarType
---parser.VarType
---@type string
VarInfo.VarType = nil

---CommonInfo
---*parser.CommonInfo
---@type parser.CommonInfo
VarInfo.CommonInfo = nil

---StructInfo
---*parser.StructInfo
---@type parser.StructInfo
VarInfo.StructInfo = nil

---InterfaceInfo
---*parser.InterfaceInfo
---@type parser.InterfaceInfo
VarInfo.InterfaceInfo = nil

---ArrayInfo
---*parser.ArrayInfo
---@type parser.ArrayInfo
VarInfo.ArrayInfo = nil

---FuncInfo
---*parser.FuncInfo
---@type parser.FuncInfo
VarInfo.FuncInfo = nil

---PointerInfo
---*parser.PointerInfo
---@type parser.PointerInfo
VarInfo.PointerInfo = nil



---@class parser.VarType
local VarType = {}
parser.VarType = VarType




---GoQualifier
---func(*types.Package) string
---@param p types.Package "*types.Package"
---@return string r1 "string"
function parser.GoQualifier(p) end




---LuaQualifier
---func(*types.Package) string
---@param p types.Package "*types.Package"
---@return string r1 "string"
function parser.LuaQualifier(p) end


-- NewParser 创建新的解析器

---NewParser
---func() *parser.Parser
-- NewParser 创建新的解析器
---@return parser.Parser r1 "*parser.Parser"
function parser.NewParser() end


---VarTypeArray
---parser.VarType
---@type string
parser.VarTypeArray = nil

---VarTypeFunc
---parser.VarType
---@type string
parser.VarTypeFunc = nil

---VarTypeInterface
---parser.VarType
---@type string
parser.VarTypeInterface = nil

---VarTypePointer
---parser.VarType
---@type string
parser.VarTypePointer = nil

---VarTypeStruct
---parser.VarType
---@type string
parser.VarTypeStruct = nil

---VarTypeVar
---parser.VarType
---@type string
parser.VarTypeVar = nil



---@class parser.GoTypeCreator
local GoTypeCreator = {}
parser.GoTypeCreator = GoTypeCreator


---create Go parser.ArrayInfo
---@param value? table|string|parser.ArrayInfo|userdata|nil
---@return parser.ArrayInfo "ArrayInfo" 
function GoTypeCreator.NewArrayInfo(value) end

---create Go parser.CommonInfo
---@param value? table|string|parser.CommonInfo|userdata|nil
---@return parser.CommonInfo "CommonInfo" 
function GoTypeCreator.NewCommonInfo(value) end

---create Go parser.FuncInfo
---@param value? table|string|parser.FuncInfo|userdata|nil
---@return parser.FuncInfo "FuncInfo" 
function GoTypeCreator.NewFuncInfo(value) end

---create Go parser.InterfaceInfo
---@param value? table|string|parser.InterfaceInfo|userdata|nil
---@return parser.InterfaceInfo "InterfaceInfo" 
function GoTypeCreator.NewInterfaceInfo(value) end

---create Go parser.PackageInfo
---@param value? table|string|parser.PackageInfo|userdata|nil
---@return parser.PackageInfo "PackageInfo" 
function GoTypeCreator.NewPackageInfo(value) end

---create Go parser.ParseResult
---@param value? table|string|parser.ParseResult|userdata|nil
---@return parser.ParseResult "ParseResult" 
function GoTypeCreator.NewParseResult(value) end

---create Go parser.Parser
---@param value? table|string|parser.Parser|userdata|nil
---@return parser.Parser "Parser" 
function GoTypeCreator.NewParser(value) end

---create Go parser.PointerInfo
---@param value? table|string|parser.PointerInfo|userdata|nil
---@return parser.PointerInfo "PointerInfo" 
function GoTypeCreator.NewPointerInfo(value) end

---create Go parser.StructInfo
---@param value? table|string|parser.StructInfo|userdata|nil
---@return parser.StructInfo "StructInfo" 
function GoTypeCreator.NewStructInfo(value) end

---create Go parser.VarInfo
---@param value? table|string|parser.VarInfo|userdata|nil
---@return parser.VarInfo "VarInfo" 
function GoTypeCreator.NewVarInfo(value) end

---create Go parser.VarType
---@param value? table|string|parser.VarType|userdata|nil
---@return parser.VarType "VarType" 
function GoTypeCreator.NewVarType(value) end


return parser