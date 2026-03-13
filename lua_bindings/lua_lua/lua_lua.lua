---@meta

error("DO NOT REQUIRE THIS FILE")


---@class lua
lua = {}



---@class lua.ApiError
local ApiError = {}
lua.ApiError = ApiError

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



---@class lua.CompileError
local CompileError = {}
lua.CompileError = CompileError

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



---@class lua.LFunction
local LFunction = {}
lua.LFunction = LFunction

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



---@class lua.LGFunction
local LGFunction = {}
lua.LGFunction = LGFunction



---@class lua.LNilType
local LNilType = {}
lua.LNilType = LNilType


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


---String
---func() string
---@return string r1 "string"
function LNumber:String() end


---Type
---func() lua.LValueType
---@return number r1 "lua.LValueType"
function LNumber:Type() end


---Format
---func(fmt.State, rune)
-- fmt.Formatter interface
---@param f fmt.State "fmt.State"
---@param c number "rune"
function LNumber:Format(f, c) end



---@class lua.LState
local LState = {}
lua.LState = LState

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


---Len
---func() int
-- Len returns length of this LTable without using __len.
---@return number r1 "int"
function LTable:Len() end


---Append
---func(lua.LValue)
-- Append appends a given LValue to this LTable.
---@param value lua.LValue "lua.LValue"
function LTable:Append(value) end


---Insert
---func(int, lua.LValue)
-- Insert inserts a given LValue at position `i` in this table.
---@param i number "int"
---@param value lua.LValue "lua.LValue"
function LTable:Insert(i, value) end


---MaxN
---func() int
-- MaxN returns a maximum number key that nil value does not exist before it.
---@return number r1 "int"
function LTable:MaxN() end


---Remove
---func(int) lua.LValue
-- Remove removes from this table the element at a given position.
---@param pos number "int"
---@return lua.LValue r1 "lua.LValue"
function LTable:Remove(pos) end


---RawSet
---func(lua.LValue, lua.LValue)
-- RawSet sets a given LValue to a given index without the __newindex metamethod.
-- It is recommended to use `RawSetString` or `RawSetInt` for performance
-- if you already know the given LValue is a string or number.
---@param key lua.LValue "lua.LValue"
---@param value lua.LValue "lua.LValue"
function LTable:RawSet(key, value) end


---RawSetInt
---func(int, lua.LValue)
-- RawSetInt sets a given LValue at a position `key` without the __newindex metamethod.
---@param key number "int"
---@param value lua.LValue "lua.LValue"
function LTable:RawSetInt(key, value) end


---RawSetString
---func(string, lua.LValue)
-- RawSetString sets a given LValue to a given string index without the __newindex metamethod.
---@param key string "string"
---@param value lua.LValue "lua.LValue"
function LTable:RawSetString(key, value) end


---RawSetH
---func(lua.LValue, lua.LValue)
-- RawSetH sets a given LValue to a given index without the __newindex metamethod.
---@param key lua.LValue "lua.LValue"
---@param value lua.LValue "lua.LValue"
function LTable:RawSetH(key, value) end


---RawGet
---func(lua.LValue) lua.LValue
-- RawGet returns an LValue associated with a given key without __index metamethod.
---@param key lua.LValue "lua.LValue"
---@return lua.LValue r1 "lua.LValue"
function LTable:RawGet(key) end


---RawGetInt
---func(int) lua.LValue
-- RawGetInt returns an LValue at position `key` without __index metamethod.
---@param key number "int"
---@return lua.LValue r1 "lua.LValue"
function LTable:RawGetInt(key) end


---RawGetH
---func(lua.LValue) lua.LValue
-- RawGet returns an LValue associated with a given key without __index metamethod.
---@param key lua.LValue "lua.LValue"
---@return lua.LValue r1 "lua.LValue"
function LTable:RawGetH(key) end


---RawGetString
---func(string) lua.LValue
-- RawGetString returns an LValue associated with a given key without __index metamethod.
---@param key string "string"
---@return lua.LValue r1 "lua.LValue"
function LTable:RawGetString(key) end


---ForEach
---func(func(lua.LValue, lua.LValue))
-- ForEach iterates over this table of elements, yielding each in turn to a given function.
---@param cb function "func(lua.LValue, lua.LValue)"
function LTable:ForEach(cb) end


---Next
---func(lua.LValue) (lua.LValue, lua.LValue)
-- This function is equivalent to lua_next ( http:--www.lua.org/manual/5.1/manual.html#lua_next ).
---@param key lua.LValue "lua.LValue"
---@return lua.LValue r1 "lua.LValue"
---@return lua.LValue r2 "lua.LValue"
function LTable:Next(key) end



---@class lua.LUserData
local LUserData = {}
lua.LUserData = LUserData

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


---String
---func() string
---@return string r1 "string"
function LValueType:String() end


-- Options is a configuration that is used to create a new LState.
---@class lua.Options
local Options = {}
lua.Options = Options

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



---@class lua.Upvalue
local Upvalue = {}
lua.Upvalue = Upvalue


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



---@class lua.GoTypeCreator
local GoTypeCreator = {}
lua.GoTypeCreator = GoTypeCreator


---create Go lua.ApiError
---@param value? table|string|lua.ApiError|userdata|nil
---@return lua.ApiError "ApiError" 
function GoTypeCreator.NewApiError(value) end

---create Go lua.ApiErrorType
---@param value? table|string|lua.ApiErrorType|userdata|nil
---@return lua.ApiErrorType "ApiErrorType" 
function GoTypeCreator.NewApiErrorType(value) end

---create Go lua.CompileError
---@param value? table|string|lua.CompileError|userdata|nil
---@return lua.CompileError "CompileError" 
function GoTypeCreator.NewCompileError(value) end

---create Go lua.DbgCall
---@param value? table|string|lua.DbgCall|userdata|nil
---@return lua.DbgCall "DbgCall" 
function GoTypeCreator.NewDbgCall(value) end

---create Go lua.DbgLocalInfo
---@param value? table|string|lua.DbgLocalInfo|userdata|nil
---@return lua.DbgLocalInfo "DbgLocalInfo" 
function GoTypeCreator.NewDbgLocalInfo(value) end

---create Go lua.Debug
---@param value? table|string|lua.Debug|userdata|nil
---@return lua.Debug "Debug" 
function GoTypeCreator.NewDebug(value) end

---create Go lua.FunctionProto
---@param value? table|string|lua.FunctionProto|userdata|nil
---@return lua.FunctionProto "FunctionProto" 
function GoTypeCreator.NewFunctionProto(value) end

---create Go lua.Global
---@param value? table|string|lua.Global|userdata|nil
---@return lua.Global "Global" 
function GoTypeCreator.NewGlobal(value) end

---create Go lua.LBool
---@param value? table|string|lua.LBool|userdata|nil
---@return lua.LBool "LBool" 
function GoTypeCreator.NewLBool(value) end

---create Go lua.LChannel
---@param value? table|string|lua.LChannel|userdata|nil
---@return lua.LChannel "LChannel" 
function GoTypeCreator.NewLChannel(value) end

---create Go lua.LFunction
---@param value? table|string|lua.LFunction|userdata|nil
---@return lua.LFunction "LFunction" 
function GoTypeCreator.NewLFunction(value) end

---create Go lua.LGFunction
---@param value? table|string|lua.LGFunction|userdata|nil
---@return lua.LGFunction "LGFunction" 
function GoTypeCreator.NewLGFunction(value) end

---create Go lua.LNilType
---@param value? table|string|lua.LNilType|userdata|nil
---@return lua.LNilType "LNilType" 
function GoTypeCreator.NewLNilType(value) end

---create Go lua.LNumber
---@param value? table|string|lua.LNumber|userdata|nil
---@return lua.LNumber "LNumber" 
function GoTypeCreator.NewLNumber(value) end

---create Go lua.LState
---@param value? table|string|lua.LState|userdata|nil
---@return lua.LState "LState" 
function GoTypeCreator.NewLState(value) end

---create Go lua.LString
---@param value? table|string|lua.LString|userdata|nil
---@return lua.LString "LString" 
function GoTypeCreator.NewLString(value) end

---create Go lua.LTable
---@param value? table|string|lua.LTable|userdata|nil
---@return lua.LTable "LTable" 
function GoTypeCreator.NewLTable(value) end

---create Go lua.LUserData
---@param value? table|string|lua.LUserData|userdata|nil
---@return lua.LUserData "LUserData" 
function GoTypeCreator.NewLUserData(value) end

---create Go lua.LValue
---@param value? table|string|lua.LValue|userdata|nil
---@return lua.LValue "LValue" 
function GoTypeCreator.NewLValue(value) end

---create Go lua.LValueType
---@param value? table|string|lua.LValueType|userdata|nil
---@return lua.LValueType "LValueType" 
function GoTypeCreator.NewLValueType(value) end

---create Go lua.Options
---@param value? table|string|lua.Options|userdata|nil
---@return lua.Options "Options" 
function GoTypeCreator.NewOptions(value) end

---create Go lua.P
---@param value? table|string|lua.P|userdata|nil
---@return lua.P "P" 
function GoTypeCreator.NewP(value) end

---create Go lua.ResumeState
---@param value? table|string|lua.ResumeState|userdata|nil
---@return lua.ResumeState "ResumeState" 
function GoTypeCreator.NewResumeState(value) end

---create Go lua.Upvalue
---@param value? table|string|lua.Upvalue|userdata|nil
---@return lua.Upvalue "Upvalue" 
function GoTypeCreator.NewUpvalue(value) end


return lua