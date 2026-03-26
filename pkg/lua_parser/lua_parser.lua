---@meta

error("DO NOT REQUIRE THIS FILE")


---@class parser
parser = {}


---@class parser.ArrayInfo
local ArrayInfo = {}
parser.ArrayInfo = ArrayInfo

---check Type "*parser.ArrayInfo"
---@param value? any
---@return boolean
function ArrayInfo.Check(value) end

---create Go "parser.ArrayInfo"
---@param value? any
---@return parser.ArrayInfo|any "*parser.ArrayInfo"
function ArrayInfo.New(value) end

---create Go "parser.ArrayInfo"
---@param value? table|any
---@return parser.ArrayInfo|any "*parser.ArrayInfo"
function ArrayInfo.NewFromTable(value) end

---create Go "parser.ArrayInfo"
---@param value? string|any
---@return parser.ArrayInfo|any "*parser.ArrayInfo"
function ArrayInfo.NewFromJson(value) end

---create Go "parser.ArrayInfo"
---@param value? userdata|any
---@return parser.ArrayInfo|any "*parser.ArrayInfo"
function ArrayInfo.NewFromUserData(value) end

---ItemInfo
---*parser.VarInfo
---@type parser.VarInfo|any
ArrayInfo.ItemInfo = nil


---@class parser.CommonInfo
local CommonInfo = {}
parser.CommonInfo = CommonInfo

---check Type "*parser.CommonInfo"
---@param value? any
---@return boolean
function CommonInfo.Check(value) end

---create Go "parser.CommonInfo"
---@param value? any
---@return parser.CommonInfo|any "*parser.CommonInfo"
function CommonInfo.New(value) end

---create Go "parser.CommonInfo"
---@param value? table|any
---@return parser.CommonInfo|any "*parser.CommonInfo"
function CommonInfo.NewFromTable(value) end

---create Go "parser.CommonInfo"
---@param value? string|any
---@return parser.CommonInfo|any "*parser.CommonInfo"
function CommonInfo.NewFromJson(value) end

---create Go "parser.CommonInfo"
---@param value? userdata|any
---@return parser.CommonInfo|any "*parser.CommonInfo"
function CommonInfo.NewFromUserData(value) end

---BasicTypeName
---string
---@type string|any
CommonInfo.BasicTypeName = nil

---Doc
---string
---@type string|any
CommonInfo.Doc = nil

---GoTypeName
---string
---@type string|any
CommonInfo.GoTypeName = nil

---IsExported
---bool
---@type boolean|any
CommonInfo.IsExported = nil

---LuaTypeName
---string
---@type string|any
CommonInfo.LuaTypeName = nil

---Name
---string
---@type string|any
CommonInfo.Name = nil

---PackageName
---string
---@type string|any
CommonInfo.PackageName = nil

---Tags
---string
---@type string|any
CommonInfo.Tags = nil

---Type
---types.Type
---@type types.Type|any
CommonInfo.Type = nil

---TypeName
---string
---@type string|any
CommonInfo.TypeName = nil


---@class parser.FuncInfo
local FuncInfo = {}
parser.FuncInfo = FuncInfo

---check Type "*parser.FuncInfo"
---@param value? any
---@return boolean
function FuncInfo.Check(value) end

---create Go "parser.FuncInfo"
---@param value? any
---@return parser.FuncInfo|any "*parser.FuncInfo"
function FuncInfo.New(value) end

---create Go "parser.FuncInfo"
---@param value? table|any
---@return parser.FuncInfo|any "*parser.FuncInfo"
function FuncInfo.NewFromTable(value) end

---create Go "parser.FuncInfo"
---@param value? string|any
---@return parser.FuncInfo|any "*parser.FuncInfo"
function FuncInfo.NewFromJson(value) end

---create Go "parser.FuncInfo"
---@param value? userdata|any
---@return parser.FuncInfo|any "*parser.FuncInfo"
function FuncInfo.NewFromUserData(value) end

---IsVariadic
---bool
---@type boolean|any
FuncInfo.IsVariadic = nil

---ParamsInfo
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
FuncInfo.ParamsInfo = nil

---ResultsInfo
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
FuncInfo.ResultsInfo = nil


---@class parser.InterfaceInfo
local InterfaceInfo = {}
parser.InterfaceInfo = InterfaceInfo

---check Type "*parser.InterfaceInfo"
---@param value? any
---@return boolean
function InterfaceInfo.Check(value) end

---create Go "parser.InterfaceInfo"
---@param value? any
---@return parser.InterfaceInfo|any "*parser.InterfaceInfo"
function InterfaceInfo.New(value) end

---create Go "parser.InterfaceInfo"
---@param value? table|any
---@return parser.InterfaceInfo|any "*parser.InterfaceInfo"
function InterfaceInfo.NewFromTable(value) end

---create Go "parser.InterfaceInfo"
---@param value? string|any
---@return parser.InterfaceInfo|any "*parser.InterfaceInfo"
function InterfaceInfo.NewFromJson(value) end

---create Go "parser.InterfaceInfo"
---@param value? userdata|any
---@return parser.InterfaceInfo|any "*parser.InterfaceInfo"
function InterfaceInfo.NewFromUserData(value) end

---Methods
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
InterfaceInfo.Methods = nil


---@class parser.PackageInfo
local PackageInfo = {}
parser.PackageInfo = PackageInfo

---check Type "*parser.PackageInfo"
---@param value? any
---@return boolean
function PackageInfo.Check(value) end

---create Go "parser.PackageInfo"
---@param value? any
---@return parser.PackageInfo|any "*parser.PackageInfo"
function PackageInfo.New(value) end

---create Go "parser.PackageInfo"
---@param value? table|any
---@return parser.PackageInfo|any "*parser.PackageInfo"
function PackageInfo.NewFromTable(value) end

---create Go "parser.PackageInfo"
---@param value? string|any
---@return parser.PackageInfo|any "*parser.PackageInfo"
function PackageInfo.NewFromJson(value) end

---create Go "parser.PackageInfo"
---@param value? userdata|any
---@return parser.PackageInfo|any "*parser.PackageInfo"
function PackageInfo.NewFromUserData(value) end

---Constants
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
PackageInfo.Constants = nil

---Doc
---string
---@type string|any
PackageInfo.Doc = nil

---Files
---[]string
---@type string[]|any
PackageInfo.Files = nil

---Functions
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
PackageInfo.Functions = nil

---Name
---string
---@type string|any
PackageInfo.Name = nil

---Path
---string
---@type string|any
PackageInfo.Path = nil

---Types
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
PackageInfo.Types = nil

---Variables
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
PackageInfo.Variables = nil


---@class parser.ParseResult
local ParseResult = {}
parser.ParseResult = ParseResult

---check Type "*parser.ParseResult"
---@param value? any
---@return boolean
function ParseResult.Check(value) end

---create Go "parser.ParseResult"
---@param value? any
---@return parser.ParseResult|any "*parser.ParseResult"
function ParseResult.New(value) end

---create Go "parser.ParseResult"
---@param value? table|any
---@return parser.ParseResult|any "*parser.ParseResult"
function ParseResult.NewFromTable(value) end

---create Go "parser.ParseResult"
---@param value? string|any
---@return parser.ParseResult|any "*parser.ParseResult"
function ParseResult.NewFromJson(value) end

---create Go "parser.ParseResult"
---@param value? userdata|any
---@return parser.ParseResult|any "*parser.ParseResult"
function ParseResult.NewFromUserData(value) end

---Errors
---[]error
---@type error[]|any
ParseResult.Errors = nil

---Package
---*parser.PackageInfo
---@type parser.PackageInfo|any
ParseResult.Package = nil

-- Parser Go 代码解析器
---@class parser.Parser
local Parser = {}
parser.Parser = Parser

---check Type "*parser.Parser"
---@param value? any
---@return boolean
function Parser.Check(value) end

---create Go "parser.Parser"
---@param value? any
---@return parser.Parser|any "*parser.Parser"
function Parser.New(value) end

---create Go "parser.Parser"
---@param value? table|any
---@return parser.Parser|any "*parser.Parser"
function Parser.NewFromTable(value) end

---create Go "parser.Parser"
---@param value? string|any
---@return parser.Parser|any "*parser.Parser"
function Parser.NewFromJson(value) end

---create Go "parser.Parser"
---@param value? userdata|any
---@return parser.Parser|any "*parser.Parser"
function Parser.NewFromUserData(value) end


---GetGoTypeName
---func(*parser.VarInfo) string
---@param varInfo parser.VarInfo|any "*parser.VarInfo"
---@return string|any r1 "string"
function Parser:GetGoTypeName(varInfo) end


---GetLuaTypeName
---func(*parser.VarInfo) string
---@param varInfo parser.VarInfo|any "*parser.VarInfo"
---@return string|any r1 "string"
function Parser:GetLuaTypeName(varInfo) end


---ParsePackage
---func(string) (*parser.ParseResult, error)
---@param pkgPath string|any "string"
---@return parser.ParseResult|any r1 "*parser.ParseResult"
---@return string|nil|any r2 "error"
function Parser:ParsePackage(pkgPath) end


---@class parser.PointerInfo
local PointerInfo = {}
parser.PointerInfo = PointerInfo

---check Type "*parser.PointerInfo"
---@param value? any
---@return boolean
function PointerInfo.Check(value) end

---create Go "parser.PointerInfo"
---@param value? any
---@return parser.PointerInfo|any "*parser.PointerInfo"
function PointerInfo.New(value) end

---create Go "parser.PointerInfo"
---@param value? table|any
---@return parser.PointerInfo|any "*parser.PointerInfo"
function PointerInfo.NewFromTable(value) end

---create Go "parser.PointerInfo"
---@param value? string|any
---@return parser.PointerInfo|any "*parser.PointerInfo"
function PointerInfo.NewFromJson(value) end

---create Go "parser.PointerInfo"
---@param value? userdata|any
---@return parser.PointerInfo|any "*parser.PointerInfo"
function PointerInfo.NewFromUserData(value) end

---ElemInfo
---*parser.VarInfo
---@type parser.VarInfo|any
PointerInfo.ElemInfo = nil


---@class parser.StructInfo
local StructInfo = {}
parser.StructInfo = StructInfo

---check Type "*parser.StructInfo"
---@param value? any
---@return boolean
function StructInfo.Check(value) end

---create Go "parser.StructInfo"
---@param value? any
---@return parser.StructInfo|any "*parser.StructInfo"
function StructInfo.New(value) end

---create Go "parser.StructInfo"
---@param value? table|any
---@return parser.StructInfo|any "*parser.StructInfo"
function StructInfo.NewFromTable(value) end

---create Go "parser.StructInfo"
---@param value? string|any
---@return parser.StructInfo|any "*parser.StructInfo"
function StructInfo.NewFromJson(value) end

---create Go "parser.StructInfo"
---@param value? userdata|any
---@return parser.StructInfo|any "*parser.StructInfo"
function StructInfo.NewFromUserData(value) end

---Fields
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
StructInfo.Fields = nil

---Methods
---[]*parser.VarInfo
---@type parser.VarInfo[]|any
StructInfo.Methods = nil


---@class parser.VarInfo
local VarInfo = {}
parser.VarInfo = VarInfo

---check Type "*parser.VarInfo"
---@param value? any
---@return boolean
function VarInfo.Check(value) end

---create Go "parser.VarInfo"
---@param value? any
---@return parser.VarInfo|any "*parser.VarInfo"
function VarInfo.New(value) end

---create Go "parser.VarInfo"
---@param value? table|any
---@return parser.VarInfo|any "*parser.VarInfo"
function VarInfo.NewFromTable(value) end

---create Go "parser.VarInfo"
---@param value? string|any
---@return parser.VarInfo|any "*parser.VarInfo"
function VarInfo.NewFromJson(value) end

---create Go "parser.VarInfo"
---@param value? userdata|any
---@return parser.VarInfo|any "*parser.VarInfo"
function VarInfo.NewFromUserData(value) end

---ArrayInfo
---*parser.ArrayInfo
---@type parser.ArrayInfo|any
VarInfo.ArrayInfo = nil

---CommonInfo
---*parser.CommonInfo
---@type parser.CommonInfo|any
VarInfo.CommonInfo = nil

---FuncInfo
---*parser.FuncInfo
---@type parser.FuncInfo|any
VarInfo.FuncInfo = nil

---InterfaceInfo
---*parser.InterfaceInfo
---@type parser.InterfaceInfo|any
VarInfo.InterfaceInfo = nil

---PointerInfo
---*parser.PointerInfo
---@type parser.PointerInfo|any
VarInfo.PointerInfo = nil

---StructInfo
---*parser.StructInfo
---@type parser.StructInfo|any
VarInfo.StructInfo = nil

---VarType
---parser.VarType
---@type string|any
VarInfo.VarType = nil


---@class parser.VarType
local VarType = {}
parser.VarType = VarType

---check Type "*parser.VarType"
---@param value? any
---@return boolean
function VarType.Check(value) end

---create Go "parser.VarType"
---@param value? any
---@return parser.VarType|any "*parser.VarType"
function VarType.New(value) end

---create Go "parser.VarType"
---@param value? table|any
---@return parser.VarType|any "*parser.VarType"
function VarType.NewFromTable(value) end

---create Go "parser.VarType"
---@param value? string|any
---@return parser.VarType|any "*parser.VarType"
function VarType.NewFromJson(value) end

---create Go "parser.VarType"
---@param value? userdata|any
---@return parser.VarType|any "*parser.VarType"
function VarType.NewFromUserData(value) end




---GoQualifier
---func(*types.Package) string
---@param p types.Package|any "*types.Package"
---@return string|any r1 "string"
function parser.GoQualifier(p) end




---LuaQualifier
---func(*types.Package) string
---@param p types.Package|any "*types.Package"
---@return string|any r1 "string"
function parser.LuaQualifier(p) end


-- NewParser 创建新的解析器

---NewParser
---func() *parser.Parser
-- NewParser 创建新的解析器
---@return parser.Parser|any r1 "*parser.Parser"
function parser.NewParser() end


---VarTypeArray
---parser.VarType
---@type string|any
parser.VarTypeArray = nil

---VarTypeFunc
---parser.VarType
---@type string|any
parser.VarTypeFunc = nil

---VarTypeInterface
---parser.VarType
---@type string|any
parser.VarTypeInterface = nil

---VarTypePointer
---parser.VarType
---@type string|any
parser.VarTypePointer = nil

---VarTypeStruct
---parser.VarType
---@type string|any
parser.VarTypeStruct = nil

---VarTypeVar
---parser.VarType
---@type string|any
parser.VarTypeVar = nil


return parser