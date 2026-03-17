---@meta

error("DO NOT REQUIRE THIS FILE")


---@class parser
parser = {}



---@class parser.ArrayInfo
local ArrayInfo = {}
parser.ArrayInfo = ArrayInfo

---create Go parser.ArrayInfo
---@param value? any
---@return parser.ArrayInfo "ArrayInfo" 
function ArrayInfo.New(value) end

---create Go parser.ArrayInfo
---@param value? table
---@return parser.ArrayInfo "ArrayInfo" 
function ArrayInfo.NewFromTable(value) end

---create Go parser.ArrayInfo
---@param value? string
---@return parser.ArrayInfo "ArrayInfo" 
function ArrayInfo.NewFromJson(value) end

---create Go parser.ArrayInfo
---@param value? userdata
---@return parser.ArrayInfo "ArrayInfo" 
function ArrayInfo.NewFromUserData(value) end

---ItemInfo
---*parser.VarInfo
---@type parser.VarInfo
ArrayInfo.ItemInfo = nil



---@class parser.CommonInfo
local CommonInfo = {}
parser.CommonInfo = CommonInfo

---create Go parser.CommonInfo
---@param value? any
---@return parser.CommonInfo "CommonInfo" 
function CommonInfo.New(value) end

---create Go parser.CommonInfo
---@param value? table
---@return parser.CommonInfo "CommonInfo" 
function CommonInfo.NewFromTable(value) end

---create Go parser.CommonInfo
---@param value? string
---@return parser.CommonInfo "CommonInfo" 
function CommonInfo.NewFromJson(value) end

---create Go parser.CommonInfo
---@param value? userdata
---@return parser.CommonInfo "CommonInfo" 
function CommonInfo.NewFromUserData(value) end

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

---create Go parser.FuncInfo
---@param value? any
---@return parser.FuncInfo "FuncInfo" 
function FuncInfo.New(value) end

---create Go parser.FuncInfo
---@param value? table
---@return parser.FuncInfo "FuncInfo" 
function FuncInfo.NewFromTable(value) end

---create Go parser.FuncInfo
---@param value? string
---@return parser.FuncInfo "FuncInfo" 
function FuncInfo.NewFromJson(value) end

---create Go parser.FuncInfo
---@param value? userdata
---@return parser.FuncInfo "FuncInfo" 
function FuncInfo.NewFromUserData(value) end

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

---create Go parser.InterfaceInfo
---@param value? any
---@return parser.InterfaceInfo "InterfaceInfo" 
function InterfaceInfo.New(value) end

---create Go parser.InterfaceInfo
---@param value? table
---@return parser.InterfaceInfo "InterfaceInfo" 
function InterfaceInfo.NewFromTable(value) end

---create Go parser.InterfaceInfo
---@param value? string
---@return parser.InterfaceInfo "InterfaceInfo" 
function InterfaceInfo.NewFromJson(value) end

---create Go parser.InterfaceInfo
---@param value? userdata
---@return parser.InterfaceInfo "InterfaceInfo" 
function InterfaceInfo.NewFromUserData(value) end

---Methods
---[]*parser.VarInfo
---@type parser.VarInfo[]
InterfaceInfo.Methods = nil



---@class parser.PackageInfo
local PackageInfo = {}
parser.PackageInfo = PackageInfo

---create Go parser.PackageInfo
---@param value? any
---@return parser.PackageInfo "PackageInfo" 
function PackageInfo.New(value) end

---create Go parser.PackageInfo
---@param value? table
---@return parser.PackageInfo "PackageInfo" 
function PackageInfo.NewFromTable(value) end

---create Go parser.PackageInfo
---@param value? string
---@return parser.PackageInfo "PackageInfo" 
function PackageInfo.NewFromJson(value) end

---create Go parser.PackageInfo
---@param value? userdata
---@return parser.PackageInfo "PackageInfo" 
function PackageInfo.NewFromUserData(value) end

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

---create Go parser.ParseResult
---@param value? any
---@return parser.ParseResult "ParseResult" 
function ParseResult.New(value) end

---create Go parser.ParseResult
---@param value? table
---@return parser.ParseResult "ParseResult" 
function ParseResult.NewFromTable(value) end

---create Go parser.ParseResult
---@param value? string
---@return parser.ParseResult "ParseResult" 
function ParseResult.NewFromJson(value) end

---create Go parser.ParseResult
---@param value? userdata
---@return parser.ParseResult "ParseResult" 
function ParseResult.NewFromUserData(value) end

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

---create Go parser.Parser
---@param value? any
---@return parser.Parser "Parser" 
function Parser.New(value) end

---create Go parser.Parser
---@param value? table
---@return parser.Parser "Parser" 
function Parser.NewFromTable(value) end

---create Go parser.Parser
---@param value? string
---@return parser.Parser "Parser" 
function Parser.NewFromJson(value) end

---create Go parser.Parser
---@param value? userdata
---@return parser.Parser "Parser" 
function Parser.NewFromUserData(value) end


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

---create Go parser.PointerInfo
---@param value? any
---@return parser.PointerInfo "PointerInfo" 
function PointerInfo.New(value) end

---create Go parser.PointerInfo
---@param value? table
---@return parser.PointerInfo "PointerInfo" 
function PointerInfo.NewFromTable(value) end

---create Go parser.PointerInfo
---@param value? string
---@return parser.PointerInfo "PointerInfo" 
function PointerInfo.NewFromJson(value) end

---create Go parser.PointerInfo
---@param value? userdata
---@return parser.PointerInfo "PointerInfo" 
function PointerInfo.NewFromUserData(value) end

---ElemInfo
---*parser.VarInfo
---@type parser.VarInfo
PointerInfo.ElemInfo = nil



---@class parser.StructInfo
local StructInfo = {}
parser.StructInfo = StructInfo

---create Go parser.StructInfo
---@param value? any
---@return parser.StructInfo "StructInfo" 
function StructInfo.New(value) end

---create Go parser.StructInfo
---@param value? table
---@return parser.StructInfo "StructInfo" 
function StructInfo.NewFromTable(value) end

---create Go parser.StructInfo
---@param value? string
---@return parser.StructInfo "StructInfo" 
function StructInfo.NewFromJson(value) end

---create Go parser.StructInfo
---@param value? userdata
---@return parser.StructInfo "StructInfo" 
function StructInfo.NewFromUserData(value) end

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

---create Go parser.VarInfo
---@param value? any
---@return parser.VarInfo "VarInfo" 
function VarInfo.New(value) end

---create Go parser.VarInfo
---@param value? table
---@return parser.VarInfo "VarInfo" 
function VarInfo.NewFromTable(value) end

---create Go parser.VarInfo
---@param value? string
---@return parser.VarInfo "VarInfo" 
function VarInfo.NewFromJson(value) end

---create Go parser.VarInfo
---@param value? userdata
---@return parser.VarInfo "VarInfo" 
function VarInfo.NewFromUserData(value) end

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

---create Go parser.VarType
---@param value? any
---@return parser.VarType "VarType" 
function VarType.New(value) end

---create Go parser.VarType
---@param value? table
---@return parser.VarType "VarType" 
function VarType.NewFromTable(value) end

---create Go parser.VarType
---@param value? string
---@return parser.VarType "VarType" 
function VarType.NewFromJson(value) end

---create Go parser.VarType
---@param value? userdata
---@return parser.VarType "VarType" 
function VarType.NewFromUserData(value) end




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















return parser