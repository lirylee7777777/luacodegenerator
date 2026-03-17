---@meta

error("DO NOT REQUIRE THIS FILE")


---@class lua
lua = {}



---@class lua.ApiError
local ApiError = {}
lua.ApiError = ApiError

---create Go lua.ApiError
---@param value? any
---@return lua.ApiError "ApiError" 
function ApiError.New(value) end

---create Go lua.ApiError
---@param value? table
---@return lua.ApiError "ApiError" 
function ApiError.NewFromTable(value) end

---create Go lua.ApiError
---@param value? string
---@return lua.ApiError "ApiError" 
function ApiError.NewFromJson(value) end

---create Go lua.ApiError
---@param value? userdata
---@return lua.ApiError "ApiError" 
function ApiError.NewFromUserData(value) end

---Type
---lua.ApiErrorType
---@type number
ApiError.Type = nil

---Object
---lua.LValue
---@type lua.LValue
ApiError.Object = nil

---StackTrace
---string
---@type string
ApiError.StackTrace = nil

---Cause
---error
-- Underlying error. This attribute is set only if the Type is ApiErrorFile or ApiErrorSyntax
---@type string|nil
ApiError.Cause = nil


---Error
---func() string
---@return string r1 "string"
function ApiError:Error() end



---@class lua.ApiErrorType
local ApiErrorType = {}
lua.ApiErrorType = ApiErrorType

---create Go lua.ApiErrorType
---@param value? any
---@return lua.ApiErrorType "ApiErrorType" 
function ApiErrorType.New(value) end

---create Go lua.ApiErrorType
---@param value? table
---@return lua.ApiErrorType "ApiErrorType" 
function ApiErrorType.NewFromTable(value) end

---create Go lua.ApiErrorType
---@param value? string
---@return lua.ApiErrorType "ApiErrorType" 
function ApiErrorType.NewFromJson(value) end

---create Go lua.ApiErrorType
---@param value? userdata
---@return lua.ApiErrorType "ApiErrorType" 
function ApiErrorType.NewFromUserData(value) end



---@class lua.CompileError
local CompileError = {}
lua.CompileError = CompileError

---create Go lua.CompileError
---@param value? any
---@return lua.CompileError "CompileError" 
function CompileError.New(value) end

---create Go lua.CompileError
---@param value? table
---@return lua.CompileError "CompileError" 
function CompileError.NewFromTable(value) end

---create Go lua.CompileError
---@param value? string
---@return lua.CompileError "CompileError" 
function CompileError.NewFromJson(value) end

---create Go lua.CompileError
---@param value? userdata
---@return lua.CompileError "CompileError" 
function CompileError.NewFromUserData(value) end

---Line
---int
---@type number
CompileError.Line = nil

---Message
---string
---@type string
CompileError.Message = nil


---Error
---func() string
---@return string r1 "string"
function CompileError:Error() end



---@class lua.DbgCall
local DbgCall = {}
lua.DbgCall = DbgCall

---create Go lua.DbgCall
---@param value? any
---@return lua.DbgCall "DbgCall" 
function DbgCall.New(value) end

---create Go lua.DbgCall
---@param value? table
---@return lua.DbgCall "DbgCall" 
function DbgCall.NewFromTable(value) end

---create Go lua.DbgCall
---@param value? string
---@return lua.DbgCall "DbgCall" 
function DbgCall.NewFromJson(value) end

---create Go lua.DbgCall
---@param value? userdata
---@return lua.DbgCall "DbgCall" 
function DbgCall.NewFromUserData(value) end

---Name
---string
---@type string
DbgCall.Name = nil

---Pc
---int
---@type number
DbgCall.Pc = nil



---@class lua.DbgLocalInfo
local DbgLocalInfo = {}
lua.DbgLocalInfo = DbgLocalInfo

---create Go lua.DbgLocalInfo
---@param value? any
---@return lua.DbgLocalInfo "DbgLocalInfo" 
function DbgLocalInfo.New(value) end

---create Go lua.DbgLocalInfo
---@param value? table
---@return lua.DbgLocalInfo "DbgLocalInfo" 
function DbgLocalInfo.NewFromTable(value) end

---create Go lua.DbgLocalInfo
---@param value? string
---@return lua.DbgLocalInfo "DbgLocalInfo" 
function DbgLocalInfo.NewFromJson(value) end

---create Go lua.DbgLocalInfo
---@param value? userdata
---@return lua.DbgLocalInfo "DbgLocalInfo" 
function DbgLocalInfo.NewFromUserData(value) end

---Name
---string
---@type string
DbgLocalInfo.Name = nil

---StartPc
---int
---@type number
DbgLocalInfo.StartPc = nil

---EndPc
---int
---@type number
DbgLocalInfo.EndPc = nil



---@class lua.Debug
local Debug = {}
lua.Debug = Debug

---create Go lua.Debug
---@param value? any
---@return lua.Debug "Debug" 
function Debug.New(value) end

---create Go lua.Debug
---@param value? table
---@return lua.Debug "Debug" 
function Debug.NewFromTable(value) end

---create Go lua.Debug
---@param value? string
---@return lua.Debug "Debug" 
function Debug.NewFromJson(value) end

---create Go lua.Debug
---@param value? userdata
---@return lua.Debug "Debug" 
function Debug.NewFromUserData(value) end

---Name
---string
---@type string
Debug.Name = nil

---What
---string
---@type string
Debug.What = nil

---Source
---string
---@type string
Debug.Source = nil

---CurrentLine
---int
---@type number
Debug.CurrentLine = nil

---NUpvalues
---int
---@type number
Debug.NUpvalues = nil

---LineDefined
---int
---@type number
Debug.LineDefined = nil

---LastLineDefined
---int
---@type number
Debug.LastLineDefined = nil



---@class lua.FunctionProto
local FunctionProto = {}
lua.FunctionProto = FunctionProto

---create Go lua.FunctionProto
---@param value? any
---@return lua.FunctionProto "FunctionProto" 
function FunctionProto.New(value) end

---create Go lua.FunctionProto
---@param value? table
---@return lua.FunctionProto "FunctionProto" 
function FunctionProto.NewFromTable(value) end

---create Go lua.FunctionProto
---@param value? string
---@return lua.FunctionProto "FunctionProto" 
function FunctionProto.NewFromJson(value) end

---create Go lua.FunctionProto
---@param value? userdata
---@return lua.FunctionProto "FunctionProto" 
function FunctionProto.NewFromUserData(value) end

---SourceName
---string
---@type string
FunctionProto.SourceName = nil

---LineDefined
---int
---@type number
FunctionProto.LineDefined = nil

---LastLineDefined
---int
---@type number
FunctionProto.LastLineDefined = nil

---NumUpvalues
---uint8
---@type number
FunctionProto.NumUpvalues = nil

---NumParameters
---uint8
---@type number
FunctionProto.NumParameters = nil

---IsVarArg
---uint8
---@type number
FunctionProto.IsVarArg = nil

---NumUsedRegisters
---uint8
---@type number
FunctionProto.NumUsedRegisters = nil

---Code
---[]uint32
---@type uint32[]
FunctionProto.Code = nil

---Constants
---[]lua.LValue
---@type lua.LValue[]
FunctionProto.Constants = nil

---FunctionPrototypes
---[]*lua.FunctionProto
---@type lua.FunctionProto[]
FunctionProto.FunctionPrototypes = nil

---DbgSourcePositions
---[]int
---@type int[]
FunctionProto.DbgSourcePositions = nil

---DbgLocals
---[]*lua.DbgLocalInfo
---@type lua.DbgLocalInfo[]
FunctionProto.DbgLocals = nil

---DbgCalls
---[]lua.DbgCall
---@type lua.DbgCall[]
FunctionProto.DbgCalls = nil

---DbgUpvalues
---[]string
---@type string[]
FunctionProto.DbgUpvalues = nil


---String
---func() string
---@return string r1 "string"
function FunctionProto:String() end



---@class lua.Global
local Global = {}
lua.Global = Global

---create Go lua.Global
---@param value? any
---@return lua.Global "Global" 
function Global.New(value) end

---create Go lua.Global
---@param value? table
---@return lua.Global "Global" 
function Global.NewFromTable(value) end

---create Go lua.Global
---@param value? string
---@return lua.Global "Global" 
function Global.NewFromJson(value) end

---create Go lua.Global
---@param value? userdata
---@return lua.Global "Global" 
function Global.NewFromUserData(value) end

---MainThread
---*lua.LState
---@type lua.LState
Global.MainThread = nil

---CurrentThread
---*lua.LState
---@type lua.LState
Global.CurrentThread = nil

---Registry
---*lua.LTable
---@type lua.LTable
Global.Registry = nil

---Global
---*lua.LTable
---@type lua.LTable
Global.Global = nil



---@class lua.LBool
local LBool = {}
lua.LBool = LBool

---create Go lua.LBool
---@param value? any
---@return lua.LBool "LBool" 
function LBool.New(value) end

---create Go lua.LBool
---@param value? table
---@return lua.LBool "LBool" 
function LBool.NewFromTable(value) end

---create Go lua.LBool
---@param value? string
---@return lua.LBool "LBool" 
function LBool.NewFromJson(value) end

---create Go lua.LBool
---@param value? userdata
---@return lua.LBool "LBool" 
function LBool.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function LBool:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LBool:Type() end



---@class lua.LChannel
local LChannel = {}
lua.LChannel = LChannel

---create Go lua.LChannel
---@param value? any
---@return lua.LChannel "LChannel" 
function LChannel.New(value) end

---create Go lua.LChannel
---@param value? table
---@return lua.LChannel "LChannel" 
function LChannel.NewFromTable(value) end

---create Go lua.LChannel
---@param value? string
---@return lua.LChannel "LChannel" 
function LChannel.NewFromJson(value) end

---create Go lua.LChannel
---@param value? userdata
---@return lua.LChannel "LChannel" 
function LChannel.NewFromUserData(value) end



---@class lua.LFunction
local LFunction = {}
lua.LFunction = LFunction

---create Go lua.LFunction
---@param value? any
---@return lua.LFunction "LFunction" 
function LFunction.New(value) end

---create Go lua.LFunction
---@param value? table
---@return lua.LFunction "LFunction" 
function LFunction.NewFromTable(value) end

---create Go lua.LFunction
---@param value? string
---@return lua.LFunction "LFunction" 
function LFunction.NewFromJson(value) end

---create Go lua.LFunction
---@param value? userdata
---@return lua.LFunction "LFunction" 
function LFunction.NewFromUserData(value) end

---IsG
---bool
---@type boolean
LFunction.IsG = nil

---Env
---*lua.LTable
---@type lua.LTable
LFunction.Env = nil

---Proto
---*lua.FunctionProto
---@type lua.FunctionProto
LFunction.Proto = nil

---GFunction
---lua.LGFunction
---@type lua.LGFunction
LFunction.GFunction = nil

---Upvalues
---[]*lua.Upvalue
---@type lua.Upvalue[]
LFunction.Upvalues = nil


---String
---func() string
---@return string r1 "string"
function LFunction:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LFunction:Type() end


---LocalName
---func(int, int) (string, bool)
---@param regno number "int"
---@param pc number "int"
---@return string r1 "string"
---@return boolean r2 "bool"
function LFunction:LocalName(regno, pc) end



---@class lua.LGFunction
local LGFunction = {}
lua.LGFunction = LGFunction

---create Go lua.LGFunction
---@param value? any
---@return lua.LGFunction "LGFunction" 
function LGFunction.New(value) end

---create Go lua.LGFunction
---@param value? table
---@return lua.LGFunction "LGFunction" 
function LGFunction.NewFromTable(value) end

---create Go lua.LGFunction
---@param value? string
---@return lua.LGFunction "LGFunction" 
function LGFunction.NewFromJson(value) end

---create Go lua.LGFunction
---@param value? userdata
---@return lua.LGFunction "LGFunction" 
function LGFunction.NewFromUserData(value) end



---@class lua.LNilType
local LNilType = {}
lua.LNilType = LNilType

---create Go lua.LNilType
---@param value? any
---@return lua.LNilType "LNilType" 
function LNilType.New(value) end

---create Go lua.LNilType
---@param value? table
---@return lua.LNilType "LNilType" 
function LNilType.NewFromTable(value) end

---create Go lua.LNilType
---@param value? string
---@return lua.LNilType "LNilType" 
function LNilType.NewFromJson(value) end

---create Go lua.LNilType
---@param value? userdata
---@return lua.LNilType "LNilType" 
function LNilType.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function LNilType:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LNilType:Type() end



---@class lua.LNumber
local LNumber = {}
lua.LNumber = LNumber

---create Go lua.LNumber
---@param value? any
---@return lua.LNumber "LNumber" 
function LNumber.New(value) end

---create Go lua.LNumber
---@param value? table
---@return lua.LNumber "LNumber" 
function LNumber.NewFromTable(value) end

---create Go lua.LNumber
---@param value? string
---@return lua.LNumber "LNumber" 
function LNumber.NewFromJson(value) end

---create Go lua.LNumber
---@param value? userdata
---@return lua.LNumber "LNumber" 
function LNumber.NewFromUserData(value) end



---@class lua.LState
local LState = {}
lua.LState = LState

---create Go lua.LState
---@param value? any
---@return lua.LState "LState" 
function LState.New(value) end

---create Go lua.LState
---@param value? table
---@return lua.LState "LState" 
function LState.NewFromTable(value) end

---create Go lua.LState
---@param value? string
---@return lua.LState "LState" 
function LState.NewFromJson(value) end

---create Go lua.LState
---@param value? userdata
---@return lua.LState "LState" 
function LState.NewFromUserData(value) end

---G
---*lua.Global
---@type lua.Global
LState.G = nil

---Parent
---*lua.LState
---@type lua.LState
LState.Parent = nil

---Env
---*lua.LTable
---@type lua.LTable
LState.Env = nil

---Panic
---func(*lua.LState)
---@type function
LState.Panic = nil

---Dead
---bool
---@type boolean
LState.Dead = nil

---Options
---lua.Options
---@type lua.Options
LState.Options = nil


---String
---func() string
---@return string r1 "string"
function LState:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LState:Type() end



---@class lua.LString
local LString = {}
lua.LString = LString

---create Go lua.LString
---@param value? any
---@return lua.LString "LString" 
function LString.New(value) end

---create Go lua.LString
---@param value? table
---@return lua.LString "LString" 
function LString.NewFromTable(value) end

---create Go lua.LString
---@param value? string
---@return lua.LString "LString" 
function LString.NewFromJson(value) end

---create Go lua.LString
---@param value? userdata
---@return lua.LString "LString" 
function LString.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function LString:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LString:Type() end


---Format
---func(fmt.State, rune)
-- fmt.Formatter interface
---@param f fmt.State "fmt.State"
---@param c number "rune"
function LString:Format(f, c) end



---@class lua.LTable
local LTable = {}
lua.LTable = LTable

---create Go lua.LTable
---@param value? any
---@return lua.LTable "LTable" 
function LTable.New(value) end

---create Go lua.LTable
---@param value? table
---@return lua.LTable "LTable" 
function LTable.NewFromTable(value) end

---create Go lua.LTable
---@param value? string
---@return lua.LTable "LTable" 
function LTable.NewFromJson(value) end

---create Go lua.LTable
---@param value? userdata
---@return lua.LTable "LTable" 
function LTable.NewFromUserData(value) end

---Metatable
---lua.LValue
---@type lua.LValue
LTable.Metatable = nil


---String
---func() string
---@return string r1 "string"
function LTable:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LTable:Type() end



---@class lua.LUserData
local LUserData = {}
lua.LUserData = LUserData

---create Go lua.LUserData
---@param value? any
---@return lua.LUserData "LUserData" 
function LUserData.New(value) end

---create Go lua.LUserData
---@param value? table
---@return lua.LUserData "LUserData" 
function LUserData.NewFromTable(value) end

---create Go lua.LUserData
---@param value? string
---@return lua.LUserData "LUserData" 
function LUserData.NewFromJson(value) end

---create Go lua.LUserData
---@param value? userdata
---@return lua.LUserData "LUserData" 
function LUserData.NewFromUserData(value) end

---Value
---any
---@type interface{}
LUserData.Value = nil

---Env
---*lua.LTable
---@type lua.LTable
LUserData.Env = nil

---Metatable
---lua.LValue
---@type lua.LValue
LUserData.Metatable = nil


---String
---func() string
---@return string r1 "string"
function LUserData:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LUserData:Type() end



---@class lua.LValue
local LValue = {}
lua.LValue = LValue

---create Go lua.LValue
---@param value? any
---@return lua.LValue "LValue" 
function LValue.New(value) end

---create Go lua.LValue
---@param value? table
---@return lua.LValue "LValue" 
function LValue.NewFromTable(value) end

---create Go lua.LValue
---@param value? string
---@return lua.LValue "LValue" 
function LValue.NewFromJson(value) end

---create Go lua.LValue
---@param value? userdata
---@return lua.LValue "LValue" 
function LValue.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function LValue:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LValue:Type() end



---@class lua.LValueType
local LValueType = {}
lua.LValueType = LValueType

---create Go lua.LValueType
---@param value? any
---@return lua.LValueType "LValueType" 
function LValueType.New(value) end

---create Go lua.LValueType
---@param value? table
---@return lua.LValueType "LValueType" 
function LValueType.NewFromTable(value) end

---create Go lua.LValueType
---@param value? string
---@return lua.LValueType "LValueType" 
function LValueType.NewFromJson(value) end

---create Go lua.LValueType
---@param value? userdata
---@return lua.LValueType "LValueType" 
function LValueType.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function LValueType:String() end


-- Options is a configuration that is used to create a new LState.
---@class lua.Options
local Options = {}
lua.Options = Options

---create Go lua.Options
---@param value? any
---@return lua.Options "Options" 
function Options.New(value) end

---create Go lua.Options
---@param value? table
---@return lua.Options "Options" 
function Options.NewFromTable(value) end

---create Go lua.Options
---@param value? string
---@return lua.Options "Options" 
function Options.NewFromJson(value) end

---create Go lua.Options
---@param value? userdata
---@return lua.Options "Options" 
function Options.NewFromUserData(value) end

---CallStackSize
---int
-- Call stack size. This defaults to `lua.CallStackSize`.
---@type number
Options.CallStackSize = nil

---RegistrySize
---int
-- Data stack size. This defaults to `lua.RegistrySize`.
---@type number
Options.RegistrySize = nil

---RegistryMaxSize
---int
-- Allow the registry to grow from the registry size specified up to a value of RegistryMaxSize. A value of 0
-- indicates no growth is permitted. The registry will not shrink again after any growth.
---@type number
Options.RegistryMaxSize = nil

---RegistryGrowStep
---int
-- If growth is enabled, step up by an additional `RegistryGrowStep` each time to avoid having to resize too often.
-- This defaults to `lua.RegistryGrowStep`
---@type number
Options.RegistryGrowStep = nil

---SkipOpenLibs
---bool
-- Controls whether or not libraries are opened by default
---@type boolean
Options.SkipOpenLibs = nil

---IncludeGoStackTrace
---bool
-- Tells whether a Go stacktrace should be included in a Lua stacktrace when panics occur.
---@type boolean
Options.IncludeGoStackTrace = nil

---MinimizeStackMemory
---bool
-- If `MinimizeStackMemory` is set, the call stack will be automatically grown or shrank up to a limit of
-- `CallStackSize` in order to minimize memory usage. This does incur a slight performance penalty.
---@type boolean
Options.MinimizeStackMemory = nil



---@class lua.P
local P = {}
lua.P = P

---create Go lua.P
---@param value? any
---@return lua.P "P" 
function P.New(value) end

---create Go lua.P
---@param value? table
---@return lua.P "P" 
function P.NewFromTable(value) end

---create Go lua.P
---@param value? string
---@return lua.P "P" 
function P.NewFromJson(value) end

---create Go lua.P
---@param value? userdata
---@return lua.P "P" 
function P.NewFromUserData(value) end

---Fn
---lua.LValue
---@type lua.LValue
P.Fn = nil

---NRet
---int
---@type number
P.NRet = nil

---Protect
---bool
---@type boolean
P.Protect = nil

---Handler
---*lua.LFunction
---@type lua.LFunction
P.Handler = nil



---@class lua.ResumeState
local ResumeState = {}
lua.ResumeState = ResumeState

---create Go lua.ResumeState
---@param value? any
---@return lua.ResumeState "ResumeState" 
function ResumeState.New(value) end

---create Go lua.ResumeState
---@param value? table
---@return lua.ResumeState "ResumeState" 
function ResumeState.NewFromTable(value) end

---create Go lua.ResumeState
---@param value? string
---@return lua.ResumeState "ResumeState" 
function ResumeState.NewFromJson(value) end

---create Go lua.ResumeState
---@param value? userdata
---@return lua.ResumeState "ResumeState" 
function ResumeState.NewFromUserData(value) end



---@class lua.Upvalue
local Upvalue = {}
lua.Upvalue = Upvalue

---create Go lua.Upvalue
---@param value? any
---@return lua.Upvalue "Upvalue" 
function Upvalue.New(value) end

---create Go lua.Upvalue
---@param value? table
---@return lua.Upvalue "Upvalue" 
function Upvalue.NewFromTable(value) end

---create Go lua.Upvalue
---@param value? string
---@return lua.Upvalue "Upvalue" 
function Upvalue.NewFromJson(value) end

---create Go lua.Upvalue
---@param value? userdata
---@return lua.Upvalue "Upvalue" 
function Upvalue.NewFromUserData(value) end


---Value
---func() lua.LValue
---@return lua.LValue r1 "lua.LValue"
function Upvalue:Value() end


---SetValue
---func(lua.LValue)
---@param value lua.LValue "lua.LValue"
function Upvalue:SetValue(value) end


---Close
---func()
function Upvalue:Close() end


---IsClosed
---func() bool
---@return boolean r1 "bool"
function Upvalue:IsClosed() end




---Compile
---func([]ast.Stmt, string) (*lua.FunctionProto, error)
---@param chunk ast.Stmt[] "[]ast.Stmt"
---@param name string "string"
---@return lua.FunctionProto proto "*lua.FunctionProto"
---@return string|nil err "error"
function lua.Compile(chunk, name) end


-- LVIsFalse returns false if a given LValue is a nil or false otherwise true.

---LVAsBool
---func(lua.LValue) bool
-- LVIsFalse returns false if a given LValue is a nil or false otherwise true.
---@param v lua.LValue "lua.LValue"
---@return boolean r1 "bool"
function lua.LVAsBool(v) end


-- LVAsNumber tries to convert a given LValue to a number.

---LVAsNumber
---func(lua.LValue) lua.LNumber
-- LVAsNumber tries to convert a given LValue to a number.
---@param v lua.LValue "lua.LValue"
---@return number r1 "lua.LNumber"
function lua.LVAsNumber(v) end


-- LVAsString returns string representation of a given LValue
-- if the LValue is a string or number, otherwise an empty string.

---LVAsString
---func(lua.LValue) string
-- LVAsString returns string representation of a given LValue
-- if the LValue is a string or number, otherwise an empty string.
---@param v lua.LValue "lua.LValue"
---@return string r1 "string"
function lua.LVAsString(v) end


-- LVCanConvToString returns true if a given LValue is a string or number
-- otherwise false.

---LVCanConvToString
---func(lua.LValue) bool
-- LVCanConvToString returns true if a given LValue is a string or number
-- otherwise false.
---@param v lua.LValue "lua.LValue"
---@return boolean r1 "bool"
function lua.LVCanConvToString(v) end


-- LVIsFalse returns true if a given LValue is a nil or false otherwise false.

---LVIsFalse
---func(lua.LValue) bool
-- LVIsFalse returns true if a given LValue is a nil or false otherwise false.
---@param v lua.LValue "lua.LValue"
---@return boolean r1 "bool"
function lua.LVIsFalse(v) end




---NewState
---func(...lua.Options) *lua.LState
---@param ... lua.Options "[]lua.Options"
---@return lua.LState r1 "*lua.LState"
function lua.NewState(...) end




---OpenBase
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenBase(L) end




---OpenChannel
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenChannel(L) end




---OpenCoroutine
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenCoroutine(L) end




---OpenDebug
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenDebug(L) end




---OpenIo
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenIo(L) end




---OpenMath
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenMath(L) end




---OpenOs
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenOs(L) end




---OpenPackage
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenPackage(L) end




---OpenString
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenString(L) end




---OpenTable
---func(*lua.LState) int
---@param L lua.LState "*lua.LState"
---@return number r1 "int"
function lua.OpenTable(L) end




---UpvalueIndex
---func(int) int
---@param i number "int"
---@return number r1 "int"
function lua.UpvalueIndex(i) end


---CallStackSize
---int
---@type number
lua.CallStackSize = nil

---CompatVarArg
---bool
---@type boolean
lua.CompatVarArg = nil

---FieldsPerFlush
---int
---@type number
lua.FieldsPerFlush = nil

---LFalse
---lua.LBool
---@type boolean
lua.LFalse = nil

---LNil
---lua.LValue
---@type lua.LValue
lua.LNil = nil

---LTrue
---lua.LBool
---@type boolean
lua.LTrue = nil

---LuaDirSep
---string
---@type string
lua.LuaDirSep = nil

---LuaExecDir
---string
---@type string
lua.LuaExecDir = nil

---LuaIgMark
---string
---@type string
lua.LuaIgMark = nil

---LuaLDir
---string
---@type string
lua.LuaLDir = nil

---LuaOS
---string
---@type string
lua.LuaOS = nil

---LuaPath
---string
---@type string
lua.LuaPath = nil

---LuaPathDefault
---string
---@type string
lua.LuaPathDefault = nil

---LuaPathMark
---string
---@type string
lua.LuaPathMark = nil

---LuaPathSep
---string
---@type string
lua.LuaPathSep = nil

---MaxArrayIndex
---int
---@type number
lua.MaxArrayIndex = nil

---MaxTableGetLoop
---int
---@type number
lua.MaxTableGetLoop = nil

---RegistryGrowStep
---int
---@type number
lua.RegistryGrowStep = nil

---RegistrySize
---int
---@type number
lua.RegistrySize = nil

---ApiErrorError
---lua.ApiErrorType
---@type number
lua.ApiErrorError = nil

---ApiErrorFile
---lua.ApiErrorType
---@type number
lua.ApiErrorFile = nil

---ApiErrorPanic
---lua.ApiErrorType
---@type number
lua.ApiErrorPanic = nil

---ApiErrorRun
---lua.ApiErrorType
---@type number
lua.ApiErrorRun = nil

---ApiErrorSyntax
---lua.ApiErrorType
---@type number
lua.ApiErrorSyntax = nil

---BaseLibName
---untyped string
-- BaseLibName is here for consistency; the base functions have no namespace/library.
---@type string
lua.BaseLibName = nil

---ChannelLibName
---untyped string
-- ChannelLibName is the name of the channel Library.
---@type string
lua.ChannelLibName = nil

---CoroutineLibName
---untyped string
-- CoroutineLibName is the name of the coroutine Library.
---@type string
lua.CoroutineLibName = nil

---DebugLibName
---untyped string
-- DebugLibName is the name of the debug Library.
---@type string
lua.DebugLibName = nil

---EnvironIndex
---untyped int
---@type number
lua.EnvironIndex = nil

---FramesPerSegment
---untyped int
-- FramesPerSegment should be a power of 2 constant for performance reasons. It will allow the go compiler to change
-- the divs and mods into bitshifts. Max is 256 due to current use of uint8 to count how many frames in a segment are
-- used.
---@type number
lua.FramesPerSegment = nil

---GlobalsIndex
---untyped int
---@type number
lua.GlobalsIndex = nil

---IoLibName
---untyped string
-- IoLibName is the name of the io Library.
---@type string
lua.IoLibName = nil

---LNumberBit
---untyped int
---@type number
lua.LNumberBit = nil

---LNumberScanFormat
---untyped string
---@type string
lua.LNumberScanFormat = nil

---LTBool
---lua.LValueType
---@type number
lua.LTBool = nil

---LTChannel
---lua.LValueType
---@type number
lua.LTChannel = nil

---LTFunction
---lua.LValueType
---@type number
lua.LTFunction = nil

---LTNil
---lua.LValueType
---@type number
lua.LTNil = nil

---LTNumber
---lua.LValueType
---@type number
lua.LTNumber = nil

---LTString
---lua.LValueType
---@type number
lua.LTString = nil

---LTTable
---lua.LValueType
---@type number
lua.LTTable = nil

---LTThread
---lua.LValueType
---@type number
lua.LTThread = nil

---LTUserData
---lua.LValueType
---@type number
lua.LTUserData = nil

---LoadLibName
---untyped string
-- LoadLibName is here for consistency; the loading system has no namespace/library.
---@type string
lua.LoadLibName = nil

---LuaVersion
---untyped string
---@type string
lua.LuaVersion = nil

---MathLibName
---untyped string
-- MathLibName is the name of the math Library.
---@type string
lua.MathLibName = nil

---MultRet
---untyped int
---@type number
lua.MultRet = nil

---OP_ADD
---int
---@type number
lua.OP_ADD = nil

---OP_CALL
---int
---@type number
lua.OP_CALL = nil

---OP_CLOSE
---int
---@type number
lua.OP_CLOSE = nil

---OP_CLOSURE
---int
---@type number
lua.OP_CLOSURE = nil

---OP_CONCAT
---int
---@type number
lua.OP_CONCAT = nil

---OP_DIV
---int
---@type number
lua.OP_DIV = nil

---OP_EQ
---int
---@type number
lua.OP_EQ = nil

---OP_FORLOOP
---int
---@type number
lua.OP_FORLOOP = nil

---OP_FORPREP
---int
---@type number
lua.OP_FORPREP = nil

---OP_GETGLOBAL
---int
---@type number
lua.OP_GETGLOBAL = nil

---OP_GETTABLE
---int
---@type number
lua.OP_GETTABLE = nil

---OP_GETTABLEKS
---int
---@type number
lua.OP_GETTABLEKS = nil

---OP_GETUPVAL
---int
---@type number
lua.OP_GETUPVAL = nil

---OP_JMP
---int
---@type number
lua.OP_JMP = nil

---OP_LE
---int
---@type number
lua.OP_LE = nil

---OP_LEN
---int
---@type number
lua.OP_LEN = nil

---OP_LOADBOOL
---int
---@type number
lua.OP_LOADBOOL = nil

---OP_LOADK
---int
---@type number
lua.OP_LOADK = nil

---OP_LOADNIL
---int
---@type number
lua.OP_LOADNIL = nil

---OP_LT
---int
---@type number
lua.OP_LT = nil

---OP_MOD
---int
---@type number
lua.OP_MOD = nil

---OP_MOVE
---int
---@type number
lua.OP_MOVE = nil

---OP_MOVEN
---int
---@type number
lua.OP_MOVEN = nil

---OP_MUL
---int
---@type number
lua.OP_MUL = nil

---OP_NEWTABLE
---int
---@type number
lua.OP_NEWTABLE = nil

---OP_NOP
---int
---@type number
lua.OP_NOP = nil

---OP_NOT
---int
---@type number
lua.OP_NOT = nil

---OP_POW
---int
---@type number
lua.OP_POW = nil

---OP_RETURN
---int
---@type number
lua.OP_RETURN = nil

---OP_SELF
---int
---@type number
lua.OP_SELF = nil

---OP_SETGLOBAL
---int
---@type number
lua.OP_SETGLOBAL = nil

---OP_SETLIST
---int
---@type number
lua.OP_SETLIST = nil

---OP_SETTABLE
---int
---@type number
lua.OP_SETTABLE = nil

---OP_SETTABLEKS
---int
---@type number
lua.OP_SETTABLEKS = nil

---OP_SETUPVAL
---int
---@type number
lua.OP_SETUPVAL = nil

---OP_SUB
---int
---@type number
lua.OP_SUB = nil

---OP_TAILCALL
---int
---@type number
lua.OP_TAILCALL = nil

---OP_TEST
---int
---@type number
lua.OP_TEST = nil

---OP_TESTSET
---int
---@type number
lua.OP_TESTSET = nil

---OP_TFORLOOP
---int
---@type number
lua.OP_TFORLOOP = nil

---OP_UNM
---int
---@type number
lua.OP_UNM = nil

---OP_VARARG
---int
---@type number
lua.OP_VARARG = nil

---OsLibName
---untyped string
-- OsLibName is the name of the os Library.
---@type string
lua.OsLibName = nil

---PackageAuthors
---untyped string
---@type string
lua.PackageAuthors = nil

---PackageCopyRight
---untyped string
---@type string
lua.PackageCopyRight = nil

---PackageName
---untyped string
---@type string
lua.PackageName = nil

---PackageVersion
---untyped string
---@type string
lua.PackageVersion = nil

---RegistryIndex
---untyped int
---@type number
lua.RegistryIndex = nil

---ResumeError
---lua.ResumeState
---@type number
lua.ResumeError = nil

---ResumeOK
---lua.ResumeState
---@type number
lua.ResumeOK = nil

---ResumeYield
---lua.ResumeState
---@type number
lua.ResumeYield = nil

---StringLibName
---untyped string
-- StringLibName is the name of the string Library.
---@type string
lua.StringLibName = nil

---TabLibName
---untyped string
-- TabLibName is the name of the table Library.
---@type string
lua.TabLibName = nil

---VarArgHasArg
---uint8
---@type number
lua.VarArgHasArg = nil

---VarArgIsVarArg
---uint8
---@type number
lua.VarArgIsVarArg = nil

---VarArgNeedsArg
---uint8
---@type number
lua.VarArgNeedsArg = nil




























return lua