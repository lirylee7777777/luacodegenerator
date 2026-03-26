---@meta

error("DO NOT REQUIRE THIS FILE")


---@class lua
lua = {}


---@class lua.ApiError
local ApiError = {}
lua.ApiError = ApiError

---check Type "*lua.ApiError"
---@param value? any
---@return boolean
function ApiError.Check(value) end

---create Go "lua.ApiError"
---@param value? any
---@return lua.ApiError|any "*lua.ApiError"
function ApiError.New(value) end

---create Go "lua.ApiError"
---@param value? table|any
---@return lua.ApiError|any "*lua.ApiError"
function ApiError.NewFromTable(value) end

---create Go "lua.ApiError"
---@param value? string|any
---@return lua.ApiError|any "*lua.ApiError"
function ApiError.NewFromJson(value) end

---create Go "lua.ApiError"
---@param value? userdata|any
---@return lua.ApiError|any "*lua.ApiError"
function ApiError.NewFromUserData(value) end

---Cause
---error
-- Underlying error. This attribute is set only if the Type is ApiErrorFile or ApiErrorSyntax
---@type string|nil|any
ApiError.Cause = nil

---Object
---lua.LValue
---@type lua.LValue|any
ApiError.Object = nil

---StackTrace
---string
---@type string|any
ApiError.StackTrace = nil

---Type
---lua.ApiErrorType
---@type number|any
ApiError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function ApiError:Error() end


---@class lua.ApiErrorType
local ApiErrorType = {}
lua.ApiErrorType = ApiErrorType

---check Type "*lua.ApiErrorType"
---@param value? any
---@return boolean
function ApiErrorType.Check(value) end

---create Go "lua.ApiErrorType"
---@param value? any
---@return lua.ApiErrorType|any "*lua.ApiErrorType"
function ApiErrorType.New(value) end

---create Go "lua.ApiErrorType"
---@param value? table|any
---@return lua.ApiErrorType|any "*lua.ApiErrorType"
function ApiErrorType.NewFromTable(value) end

---create Go "lua.ApiErrorType"
---@param value? string|any
---@return lua.ApiErrorType|any "*lua.ApiErrorType"
function ApiErrorType.NewFromJson(value) end

---create Go "lua.ApiErrorType"
---@param value? userdata|any
---@return lua.ApiErrorType|any "*lua.ApiErrorType"
function ApiErrorType.NewFromUserData(value) end


---@class lua.CompileError
local CompileError = {}
lua.CompileError = CompileError

---check Type "*lua.CompileError"
---@param value? any
---@return boolean
function CompileError.Check(value) end

---create Go "lua.CompileError"
---@param value? any
---@return lua.CompileError|any "*lua.CompileError"
function CompileError.New(value) end

---create Go "lua.CompileError"
---@param value? table|any
---@return lua.CompileError|any "*lua.CompileError"
function CompileError.NewFromTable(value) end

---create Go "lua.CompileError"
---@param value? string|any
---@return lua.CompileError|any "*lua.CompileError"
function CompileError.NewFromJson(value) end

---create Go "lua.CompileError"
---@param value? userdata|any
---@return lua.CompileError|any "*lua.CompileError"
function CompileError.NewFromUserData(value) end

---Line
---int
---@type number|any
CompileError.Line = nil

---Message
---string
---@type string|any
CompileError.Message = nil


---Error
---func() string
---@return string|any r1 "string"
function CompileError:Error() end


---@class lua.DbgCall
local DbgCall = {}
lua.DbgCall = DbgCall

---check Type "*lua.DbgCall"
---@param value? any
---@return boolean
function DbgCall.Check(value) end

---create Go "lua.DbgCall"
---@param value? any
---@return lua.DbgCall|any "*lua.DbgCall"
function DbgCall.New(value) end

---create Go "lua.DbgCall"
---@param value? table|any
---@return lua.DbgCall|any "*lua.DbgCall"
function DbgCall.NewFromTable(value) end

---create Go "lua.DbgCall"
---@param value? string|any
---@return lua.DbgCall|any "*lua.DbgCall"
function DbgCall.NewFromJson(value) end

---create Go "lua.DbgCall"
---@param value? userdata|any
---@return lua.DbgCall|any "*lua.DbgCall"
function DbgCall.NewFromUserData(value) end

---Name
---string
---@type string|any
DbgCall.Name = nil

---Pc
---int
---@type number|any
DbgCall.Pc = nil


---@class lua.DbgLocalInfo
local DbgLocalInfo = {}
lua.DbgLocalInfo = DbgLocalInfo

---check Type "*lua.DbgLocalInfo"
---@param value? any
---@return boolean
function DbgLocalInfo.Check(value) end

---create Go "lua.DbgLocalInfo"
---@param value? any
---@return lua.DbgLocalInfo|any "*lua.DbgLocalInfo"
function DbgLocalInfo.New(value) end

---create Go "lua.DbgLocalInfo"
---@param value? table|any
---@return lua.DbgLocalInfo|any "*lua.DbgLocalInfo"
function DbgLocalInfo.NewFromTable(value) end

---create Go "lua.DbgLocalInfo"
---@param value? string|any
---@return lua.DbgLocalInfo|any "*lua.DbgLocalInfo"
function DbgLocalInfo.NewFromJson(value) end

---create Go "lua.DbgLocalInfo"
---@param value? userdata|any
---@return lua.DbgLocalInfo|any "*lua.DbgLocalInfo"
function DbgLocalInfo.NewFromUserData(value) end

---EndPc
---int
---@type number|any
DbgLocalInfo.EndPc = nil

---Name
---string
---@type string|any
DbgLocalInfo.Name = nil

---StartPc
---int
---@type number|any
DbgLocalInfo.StartPc = nil


---@class lua.Debug
local Debug = {}
lua.Debug = Debug

---check Type "*lua.Debug"
---@param value? any
---@return boolean
function Debug.Check(value) end

---create Go "lua.Debug"
---@param value? any
---@return lua.Debug|any "*lua.Debug"
function Debug.New(value) end

---create Go "lua.Debug"
---@param value? table|any
---@return lua.Debug|any "*lua.Debug"
function Debug.NewFromTable(value) end

---create Go "lua.Debug"
---@param value? string|any
---@return lua.Debug|any "*lua.Debug"
function Debug.NewFromJson(value) end

---create Go "lua.Debug"
---@param value? userdata|any
---@return lua.Debug|any "*lua.Debug"
function Debug.NewFromUserData(value) end

---CurrentLine
---int
---@type number|any
Debug.CurrentLine = nil

---LastLineDefined
---int
---@type number|any
Debug.LastLineDefined = nil

---LineDefined
---int
---@type number|any
Debug.LineDefined = nil

---NUpvalues
---int
---@type number|any
Debug.NUpvalues = nil

---Name
---string
---@type string|any
Debug.Name = nil

---Source
---string
---@type string|any
Debug.Source = nil

---What
---string
---@type string|any
Debug.What = nil


---@class lua.FunctionProto
local FunctionProto = {}
lua.FunctionProto = FunctionProto

---check Type "*lua.FunctionProto"
---@param value? any
---@return boolean
function FunctionProto.Check(value) end

---create Go "lua.FunctionProto"
---@param value? any
---@return lua.FunctionProto|any "*lua.FunctionProto"
function FunctionProto.New(value) end

---create Go "lua.FunctionProto"
---@param value? table|any
---@return lua.FunctionProto|any "*lua.FunctionProto"
function FunctionProto.NewFromTable(value) end

---create Go "lua.FunctionProto"
---@param value? string|any
---@return lua.FunctionProto|any "*lua.FunctionProto"
function FunctionProto.NewFromJson(value) end

---create Go "lua.FunctionProto"
---@param value? userdata|any
---@return lua.FunctionProto|any "*lua.FunctionProto"
function FunctionProto.NewFromUserData(value) end

---Code
---[]uint32
---@type uint32[]|any
FunctionProto.Code = nil

---Constants
---[]lua.LValue
---@type lua.LValue[]|any
FunctionProto.Constants = nil

---DbgCalls
---[]lua.DbgCall
---@type lua.DbgCall[]|any
FunctionProto.DbgCalls = nil

---DbgLocals
---[]*lua.DbgLocalInfo
---@type lua.DbgLocalInfo[]|any
FunctionProto.DbgLocals = nil

---DbgSourcePositions
---[]int
---@type int[]|any
FunctionProto.DbgSourcePositions = nil

---DbgUpvalues
---[]string
---@type string[]|any
FunctionProto.DbgUpvalues = nil

---FunctionPrototypes
---[]*lua.FunctionProto
---@type lua.FunctionProto[]|any
FunctionProto.FunctionPrototypes = nil

---IsVarArg
---uint8
---@type number|any
FunctionProto.IsVarArg = nil

---LastLineDefined
---int
---@type number|any
FunctionProto.LastLineDefined = nil

---LineDefined
---int
---@type number|any
FunctionProto.LineDefined = nil

---NumParameters
---uint8
---@type number|any
FunctionProto.NumParameters = nil

---NumUpvalues
---uint8
---@type number|any
FunctionProto.NumUpvalues = nil

---NumUsedRegisters
---uint8
---@type number|any
FunctionProto.NumUsedRegisters = nil

---SourceName
---string
---@type string|any
FunctionProto.SourceName = nil


---String
---func() string
---@return string|any r1 "string"
function FunctionProto:String() end


---@class lua.Global
local Global = {}
lua.Global = Global

---check Type "*lua.Global"
---@param value? any
---@return boolean
function Global.Check(value) end

---create Go "lua.Global"
---@param value? any
---@return lua.Global|any "*lua.Global"
function Global.New(value) end

---create Go "lua.Global"
---@param value? table|any
---@return lua.Global|any "*lua.Global"
function Global.NewFromTable(value) end

---create Go "lua.Global"
---@param value? string|any
---@return lua.Global|any "*lua.Global"
function Global.NewFromJson(value) end

---create Go "lua.Global"
---@param value? userdata|any
---@return lua.Global|any "*lua.Global"
function Global.NewFromUserData(value) end

---CurrentThread
---*lua.LState
---@type lua.LState|any
Global.CurrentThread = nil

---Global
---*lua.LTable
---@type lua.LTable|any
Global.Global = nil

---MainThread
---*lua.LState
---@type lua.LState|any
Global.MainThread = nil

---Registry
---*lua.LTable
---@type lua.LTable|any
Global.Registry = nil


---@class lua.LBool
local LBool = {}
lua.LBool = LBool

---check Type "*lua.LBool"
---@param value? any
---@return boolean
function LBool.Check(value) end

---create Go "lua.LBool"
---@param value? any
---@return lua.LBool|any "*lua.LBool"
function LBool.New(value) end

---create Go "lua.LBool"
---@param value? table|any
---@return lua.LBool|any "*lua.LBool"
function LBool.NewFromTable(value) end

---create Go "lua.LBool"
---@param value? string|any
---@return lua.LBool|any "*lua.LBool"
function LBool.NewFromJson(value) end

---create Go "lua.LBool"
---@param value? userdata|any
---@return lua.LBool|any "*lua.LBool"
function LBool.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function LBool:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LBool:Type() end


---@class lua.LChannel
local LChannel = {}
lua.LChannel = LChannel

---check Type "lua.LChannel"
---@param value? any
---@return boolean
function LChannel.Check(value) end

---create Go "lua.LChannel"
---@param value? any
---@return lua.LChannel|any "lua.LChannel"
function LChannel.New(value) end

---create Go "lua.LChannel"
---@param value? table|any
---@return lua.LChannel|any "lua.LChannel"
function LChannel.NewFromTable(value) end

---create Go "lua.LChannel"
---@param value? string|any
---@return lua.LChannel|any "lua.LChannel"
function LChannel.NewFromJson(value) end

---create Go "lua.LChannel"
---@param value? userdata|any
---@return lua.LChannel|any "lua.LChannel"
function LChannel.NewFromUserData(value) end


---@class lua.LFunction
local LFunction = {}
lua.LFunction = LFunction

---check Type "*lua.LFunction"
---@param value? any
---@return boolean
function LFunction.Check(value) end

---create Go "lua.LFunction"
---@param value? any
---@return lua.LFunction|any "*lua.LFunction"
function LFunction.New(value) end

---create Go "lua.LFunction"
---@param value? table|any
---@return lua.LFunction|any "*lua.LFunction"
function LFunction.NewFromTable(value) end

---create Go "lua.LFunction"
---@param value? string|any
---@return lua.LFunction|any "*lua.LFunction"
function LFunction.NewFromJson(value) end

---create Go "lua.LFunction"
---@param value? userdata|any
---@return lua.LFunction|any "*lua.LFunction"
function LFunction.NewFromUserData(value) end

---Env
---*lua.LTable
---@type lua.LTable|any
LFunction.Env = nil

---GFunction
---lua.LGFunction
---@type lua.LGFunction|any
LFunction.GFunction = nil

---IsG
---bool
---@type boolean|any
LFunction.IsG = nil

---Proto
---*lua.FunctionProto
---@type lua.FunctionProto|any
LFunction.Proto = nil

---Upvalues
---[]*lua.Upvalue
---@type lua.Upvalue[]|any
LFunction.Upvalues = nil


---LocalName
---func(int, int) (string, bool)
---@param regno number|any "int"
---@param pc number|any "int"
---@return string|any r1 "string"
---@return boolean|any r2 "bool"
function LFunction:LocalName(regno, pc) end


---String
---func() string
---@return string|any r1 "string"
function LFunction:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LFunction:Type() end


---@class lua.LGFunction
local LGFunction = {}
lua.LGFunction = LGFunction

---check Type "lua.LGFunction"
---@param value? any
---@return boolean
function LGFunction.Check(value) end

---create Go "lua.LGFunction"
---@param value? any
---@return lua.LGFunction|any "lua.LGFunction"
function LGFunction.New(value) end

---create Go "lua.LGFunction"
---@param value? table|any
---@return lua.LGFunction|any "lua.LGFunction"
function LGFunction.NewFromTable(value) end

---create Go "lua.LGFunction"
---@param value? string|any
---@return lua.LGFunction|any "lua.LGFunction"
function LGFunction.NewFromJson(value) end

---create Go "lua.LGFunction"
---@param value? userdata|any
---@return lua.LGFunction|any "lua.LGFunction"
function LGFunction.NewFromUserData(value) end


---@class lua.LNilType
local LNilType = {}
lua.LNilType = LNilType

---check Type "*lua.LNilType"
---@param value? any
---@return boolean
function LNilType.Check(value) end

---create Go "lua.LNilType"
---@param value? any
---@return lua.LNilType|any "*lua.LNilType"
function LNilType.New(value) end

---create Go "lua.LNilType"
---@param value? table|any
---@return lua.LNilType|any "*lua.LNilType"
function LNilType.NewFromTable(value) end

---create Go "lua.LNilType"
---@param value? string|any
---@return lua.LNilType|any "*lua.LNilType"
function LNilType.NewFromJson(value) end

---create Go "lua.LNilType"
---@param value? userdata|any
---@return lua.LNilType|any "*lua.LNilType"
function LNilType.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function LNilType:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LNilType:Type() end


---@class lua.LNumber
local LNumber = {}
lua.LNumber = LNumber

---check Type "*lua.LNumber"
---@param value? any
---@return boolean
function LNumber.Check(value) end

---create Go "lua.LNumber"
---@param value? any
---@return lua.LNumber|any "*lua.LNumber"
function LNumber.New(value) end

---create Go "lua.LNumber"
---@param value? table|any
---@return lua.LNumber|any "*lua.LNumber"
function LNumber.NewFromTable(value) end

---create Go "lua.LNumber"
---@param value? string|any
---@return lua.LNumber|any "*lua.LNumber"
function LNumber.NewFromJson(value) end

---create Go "lua.LNumber"
---@param value? userdata|any
---@return lua.LNumber|any "*lua.LNumber"
function LNumber.NewFromUserData(value) end


---Format
---func(fmt.State, rune)
-- fmt.Formatter interface
---@param f fmt.State|any "fmt.State"
---@param c number|any "rune"
function LNumber:Format(f, c) end


---String
---func() string
---@return string|any r1 "string"
function LNumber:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LNumber:Type() end


---@class lua.LState
local LState = {}
lua.LState = LState

---check Type "*lua.LState"
---@param value? any
---@return boolean
function LState.Check(value) end

---create Go "lua.LState"
---@param value? any
---@return lua.LState|any "*lua.LState"
function LState.New(value) end

---create Go "lua.LState"
---@param value? table|any
---@return lua.LState|any "*lua.LState"
function LState.NewFromTable(value) end

---create Go "lua.LState"
---@param value? string|any
---@return lua.LState|any "*lua.LState"
function LState.NewFromJson(value) end

---create Go "lua.LState"
---@param value? userdata|any
---@return lua.LState|any "*lua.LState"
function LState.NewFromUserData(value) end

---Dead
---bool
---@type boolean|any
LState.Dead = nil

---Env
---*lua.LTable
---@type lua.LTable|any
LState.Env = nil

---G
---*lua.Global
---@type lua.Global|any
LState.G = nil

---Options
---lua.Options
---@type lua.Options|any
LState.Options = nil

---Panic
---func(*lua.LState)
---@type function|any
LState.Panic = nil

---Parent
---*lua.LState
---@type lua.LState|any
LState.Parent = nil


---ArgError
---func(int, string)
---@param n number|any "int"
---@param message string|any "string"
function LState:ArgError(n, message) end


---Call
---func(int, int)
---@param nargs number|any "int"
---@param nret number|any "int"
function LState:Call(nargs, nret) end


---CallByParam
---func(lua.P, ...lua.LValue) error
---@param cp lua.P|any "lua.P"
---@param ... lua.LValue|any "[]lua.LValue"
---@return string|nil|any r1 "error"
function LState:CallByParam(cp, ...) end


---CallMeta
---func(lua.LValue, string) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@param event string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LState:CallMeta(obj, event) end


---CheckAny
---func(int) lua.LValue
---@param n number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LState:CheckAny(n) end


---CheckBool
---func(int) bool
---@param n number|any "int"
---@return boolean|any r1 "bool"
function LState:CheckBool(n) end


---CheckChannel
---func(int) chan lua.LValue
-- Checks whether the given index is an LChannel and returns this channel.
---@param n number|any "int"
---@return chan|any r1 "chan lua.LValue"
function LState:CheckChannel(n) end


---CheckFunction
---func(int) *lua.LFunction
---@param n number|any "int"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:CheckFunction(n) end


---CheckInt
---func(int) int
---@param n number|any "int"
---@return number|any r1 "int"
function LState:CheckInt(n) end


---CheckInt64
---func(int) int64
---@param n number|any "int"
---@return number|any r1 "int64"
function LState:CheckInt64(n) end


---CheckNumber
---func(int) lua.LNumber
---@param n number|any "int"
---@return number|any r1 "lua.LNumber"
function LState:CheckNumber(n) end


---CheckOption
---func(int, []string) int
---@param n number|any "int"
---@param options string[]|any "[]string"
---@return number|any r1 "int"
function LState:CheckOption(n, options) end


---CheckString
---func(int) string
---@param n number|any "int"
---@return string|any r1 "string"
function LState:CheckString(n) end


---CheckTable
---func(int) *lua.LTable
---@param n number|any "int"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:CheckTable(n) end


---CheckThread
---func(int) *lua.LState
---@param n number|any "int"
---@return lua.LState|any r1 "*lua.LState"
function LState:CheckThread(n) end


---CheckType
---func(int, lua.LValueType)
---@param n number|any "int"
---@param typ number|any "lua.LValueType"
function LState:CheckType(n, typ) end


---CheckTypes
---func(int, ...lua.LValueType)
---@param n number|any "int"
---@param ... lua.LValueType|any "[]lua.LValueType"
function LState:CheckTypes(n, ...) end


---CheckUserData
---func(int) *lua.LUserData
---@param n number|any "int"
---@return lua.LUserData|any r1 "*lua.LUserData"
function LState:CheckUserData(n) end


---Close
---func()
function LState:Close() end


---Concat
---func(...lua.LValue) string
---@param ... lua.LValue|any "[]lua.LValue"
---@return string|any r1 "string"
function LState:Concat(...) end


---Context
---func() context.Context
-- Context returns the LState's context. To change the context, use WithContext.
---@return context.Context|any r1 "context.Context"
function LState:Context() end


---CreateTable
---func(int, int) *lua.LTable
---@param acap number|any "int"
---@param hcap number|any "int"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:CreateTable(acap, hcap) end


---DoFile
---func(string) error
---@param path string|any "string"
---@return string|nil|any r1 "error"
function LState:DoFile(path) end


---DoString
---func(string) error
---@param source string|any "string"
---@return string|nil|any r1 "error"
function LState:DoString(source) end


---Equal
---func(lua.LValue, lua.LValue) bool
---@param lhs lua.LValue|any "lua.LValue"
---@param rhs lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function LState:Equal(lhs, rhs) end


---Error
---func(lua.LValue, int)
-- This function is equivalent to lua_error( http:--www.lua.org/manual/5.1/manual.html#lua_error ).
---@param lv lua.LValue|any "lua.LValue"
---@param level number|any "int"
function LState:Error(lv, level) end


---FindTable
---func(*lua.LTable, string, int) lua.LValue
---@param obj lua.LTable|any "*lua.LTable"
---@param n string|any "string"
---@param size number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LState:FindTable(obj, n, size) end


---ForEach
---func(*lua.LTable, func(lua.LValue, lua.LValue))
---@param tb lua.LTable|any "*lua.LTable"
---@param cb function|any "func(lua.LValue, lua.LValue)"
function LState:ForEach(tb, cb) end


---GPCall
---func(lua.LGFunction, lua.LValue) error
---@param fn lua.LGFunction|any "lua.LGFunction"
---@param data lua.LValue|any "lua.LValue"
---@return string|nil|any r1 "error"
function LState:GPCall(fn, data) end


---Get
---func(int) lua.LValue
---@param idx number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LState:Get(idx) end


---GetFEnv
---func(lua.LValue) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetFEnv(obj) end


---GetField
---func(lua.LValue, string) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@param skey string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetField(obj, skey) end


---GetGlobal
---func(string) lua.LValue
---@param name string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetGlobal(name) end


---GetInfo
---func(string, *lua.Debug, lua.LValue) (lua.LValue, error)
---@param what string|any "string"
---@param dbg lua.Debug|any "*lua.Debug"
---@param fn lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
---@return string|nil|any r2 "error"
function LState:GetInfo(what, dbg, fn) end


---GetLocal
---func(*lua.Debug, int) (string, lua.LValue)
---@param dbg lua.Debug|any "*lua.Debug"
---@param no number|any "int"
---@return string|any r1 "string"
---@return lua.LValue|any r2 "lua.LValue"
function LState:GetLocal(dbg, no) end


---GetMetaField
---func(lua.LValue, string) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@param event string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetMetaField(obj, event) end


---GetMetatable
---func(lua.LValue) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetMetatable(obj) end


---GetStack
---func(int) (*lua.Debug, bool)
---@param level number|any "int"
---@return lua.Debug|any r1 "*lua.Debug"
---@return boolean|any r2 "bool"
function LState:GetStack(level) end


---GetTable
---func(lua.LValue, lua.LValue) lua.LValue
---@param obj lua.LValue|any "lua.LValue"
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetTable(obj, key) end


---GetTop
---func() int
---@return number|any r1 "int"
function LState:GetTop() end


---GetTypeMetatable
---func(string) lua.LValue
---@param typ string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LState:GetTypeMetatable(typ) end


---GetUpvalue
---func(*lua.LFunction, int) (string, lua.LValue)
---@param fn lua.LFunction|any "*lua.LFunction"
---@param no number|any "int"
---@return string|any r1 "string"
---@return lua.LValue|any r2 "lua.LValue"
function LState:GetUpvalue(fn, no) end


---Insert
---func(lua.LValue, int)
---@param value lua.LValue|any "lua.LValue"
---@param index number|any "int"
function LState:Insert(value, index) end


---IsClosed
---func() bool
---@return boolean|any r1 "bool"
function LState:IsClosed() end


---LessThan
---func(lua.LValue, lua.LValue) bool
---@param lhs lua.LValue|any "lua.LValue"
---@param rhs lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function LState:LessThan(lhs, rhs) end


---Load
---func(io.Reader, string) (*lua.LFunction, error)
---@param reader io.Reader|any "io.Reader"
---@param name string|any "string"
---@return lua.LFunction|any r1 "*lua.LFunction"
---@return string|nil|any r2 "error"
function LState:Load(reader, name) end


---LoadFile
---func(string) (*lua.LFunction, error)
---@param path string|any "string"
---@return lua.LFunction|any r1 "*lua.LFunction"
---@return string|nil|any r2 "error"
function LState:LoadFile(path) end


---LoadString
---func(string) (*lua.LFunction, error)
---@param source string|any "string"
---@return lua.LFunction|any r1 "*lua.LFunction"
---@return string|nil|any r2 "error"
function LState:LoadString(source) end


---NewClosure
---func(lua.LGFunction, ...lua.LValue) *lua.LFunction
---@param fn lua.LGFunction|any "lua.LGFunction"
---@param ... lua.LValue|any "[]lua.LValue"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:NewClosure(fn, ...) end


---NewFunction
---func(lua.LGFunction) *lua.LFunction
---@param fn lua.LGFunction|any "lua.LGFunction"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:NewFunction(fn) end


---NewFunctionFromProto
---func(*lua.FunctionProto) *lua.LFunction
---@param proto lua.FunctionProto|any "*lua.FunctionProto"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:NewFunctionFromProto(proto) end


---NewTable
---func() *lua.LTable
---@return lua.LTable|any r1 "*lua.LTable"
function LState:NewTable() end


---NewThread
---func() (*lua.LState, context.CancelFunc)
-- NewThread returns a new LState that shares with the original state all global objects.
-- If the original state has context.Context, the new state has a new child context of the original state and this function returns its cancel function.
---@return lua.LState|any r1 "*lua.LState"
---@return context.CancelFunc|any r2 "context.CancelFunc"
function LState:NewThread() end


---NewTypeMetatable
---func(string) *lua.LTable
---@param typ string|any "string"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:NewTypeMetatable(typ) end


---NewUserData
---func() *lua.LUserData
---@return lua.LUserData|any r1 "*lua.LUserData"
function LState:NewUserData() end


---Next
---func(*lua.LTable, lua.LValue) (lua.LValue, lua.LValue)
---@param tb lua.LTable|any "*lua.LTable"
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
---@return lua.LValue|any r2 "lua.LValue"
function LState:Next(tb, key) end


---ObjLen
---func(lua.LValue) int
---@param v1 lua.LValue|any "lua.LValue"
---@return number|any r1 "int"
function LState:ObjLen(v1) end


---OpenLibs
---func()
-- OpenLibs loads the built-in libraries. It is equivalent to running OpenLoad,
-- then OpenBase, then iterating over the other OpenXXX functions in any order.
function LState:OpenLibs() end


---OptBool
---func(int, bool) bool
---@param n number|any "int"
---@param d boolean|any "bool"
---@return boolean|any r1 "bool"
function LState:OptBool(n, d) end


---OptChannel
---func(int, chan lua.LValue) chan lua.LValue
-- If the given index is a LChannel, returns this channel. If this argument is absent or is nil, returns ch. Otherwise, raises an error.
---@param n number|any "int"
---@param ch chan|any "chan lua.LValue"
---@return chan|any r1 "chan lua.LValue"
function LState:OptChannel(n, ch) end


---OptFunction
---func(int, *lua.LFunction) *lua.LFunction
---@param n number|any "int"
---@param d lua.LFunction|any "*lua.LFunction"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:OptFunction(n, d) end


---OptInt
---func(int, int) int
---@param n number|any "int"
---@param d number|any "int"
---@return number|any r1 "int"
function LState:OptInt(n, d) end


---OptInt64
---func(int, int64) int64
---@param n number|any "int"
---@param d number|any "int64"
---@return number|any r1 "int64"
function LState:OptInt64(n, d) end


---OptNumber
---func(int, lua.LNumber) lua.LNumber
---@param n number|any "int"
---@param d number|any "lua.LNumber"
---@return number|any r1 "lua.LNumber"
function LState:OptNumber(n, d) end


---OptString
---func(int, string) string
---@param n number|any "int"
---@param d string|any "string"
---@return string|any r1 "string"
function LState:OptString(n, d) end


---OptTable
---func(int, *lua.LTable) *lua.LTable
---@param n number|any "int"
---@param d lua.LTable|any "*lua.LTable"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:OptTable(n, d) end


---OptUserData
---func(int, *lua.LUserData) *lua.LUserData
---@param n number|any "int"
---@param d lua.LUserData|any "*lua.LUserData"
---@return lua.LUserData|any r1 "*lua.LUserData"
function LState:OptUserData(n, d) end


---PCall
---func(int, int, *lua.LFunction) error
---@param nargs number|any "int"
---@param nret number|any "int"
---@param errfunc lua.LFunction|any "*lua.LFunction"
---@return string|nil|any err "error"
function LState:PCall(nargs, nret, errfunc) end


---Pop
---func(int)
---@param n number|any "int"
function LState:Pop(n) end


---PreloadModule
---func(string, lua.LGFunction)
-- Set a module loader to the package.preload table.
---@param name string|any "string"
---@param loader lua.LGFunction|any "lua.LGFunction"
function LState:PreloadModule(name, loader) end


---Push
---func(lua.LValue)
---@param value lua.LValue|any "lua.LValue"
function LState:Push(value) end


---RaiseError
---func(string, ...any)
-- This function is equivalent to luaL_error( http:--www.lua.org/manual/5.1/manual.html#luaL_error ).
---@param format string|any "string"
---@param ... interface{}|any "[]any"
function LState:RaiseError(format, ...) end


---RawEqual
---func(lua.LValue, lua.LValue) bool
---@param lhs lua.LValue|any "lua.LValue"
---@param rhs lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function LState:RawEqual(lhs, rhs) end


---RawGet
---func(*lua.LTable, lua.LValue) lua.LValue
---@param tb lua.LTable|any "*lua.LTable"
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LState:RawGet(tb, key) end


---RawGetInt
---func(*lua.LTable, int) lua.LValue
---@param tb lua.LTable|any "*lua.LTable"
---@param key number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LState:RawGetInt(tb, key) end


---RawSet
---func(*lua.LTable, lua.LValue, lua.LValue)
---@param tb lua.LTable|any "*lua.LTable"
---@param key lua.LValue|any "lua.LValue"
---@param value lua.LValue|any "lua.LValue"
function LState:RawSet(tb, key, value) end


---RawSetInt
---func(*lua.LTable, int, lua.LValue)
---@param tb lua.LTable|any "*lua.LTable"
---@param key number|any "int"
---@param value lua.LValue|any "lua.LValue"
function LState:RawSetInt(tb, key, value) end


---Register
---func(string, lua.LGFunction)
---@param name string|any "string"
---@param fn lua.LGFunction|any "lua.LGFunction"
function LState:Register(name, fn) end


---RegisterModule
---func(string, map[string]lua.LGFunction) lua.LValue
---@param name string|any "string"
---@param funcs table|any "map[string]lua.LGFunction"
---@return lua.LValue|any r1 "lua.LValue"
function LState:RegisterModule(name, funcs) end


---Remove
---func(int)
---@param index number|any "int"
function LState:Remove(index) end


---RemoveCallerFrame
---func() *lua.callFrame
-- RemoveCallerFrame removes the stack frame above the current stack frame. This is useful in tail calls. It returns
-- the new current frame.
---@return lua.callFrame|any r1 "*lua.callFrame"
function LState:RemoveCallerFrame() end


---RemoveContext
---func() context.Context
-- RemoveContext removes the context associated with this LState and returns this context.
---@return context.Context|any r1 "context.Context"
function LState:RemoveContext() end


---Replace
---func(int, lua.LValue)
---@param idx number|any "int"
---@param value lua.LValue|any "lua.LValue"
function LState:Replace(idx, value) end


---Resume
---func(*lua.LState, *lua.LFunction, ...lua.LValue) (lua.ResumeState, error, []lua.LValue)
---@param fn lua.LFunction|any "*lua.LFunction"
---@param ... lua.LValue|any "[]lua.LValue"
---@return number|any r1 "lua.ResumeState"
---@return string|nil|any r2 "error"
---@return lua.LValue[]|any r3 "[]lua.LValue"
function LState:Resume(fn, ...) end


---SetContext
---func(context.Context)
-- SetContext set a context ctx to this LState. The provided ctx must be non-nil.
---@param ctx context.Context|any "context.Context"
function LState:SetContext(ctx) end


---SetFEnv
---func(lua.LValue, lua.LValue)
---@param obj lua.LValue|any "lua.LValue"
---@param env lua.LValue|any "lua.LValue"
function LState:SetFEnv(obj, env) end


---SetField
---func(lua.LValue, string, lua.LValue)
---@param obj lua.LValue|any "lua.LValue"
---@param key string|any "string"
---@param value lua.LValue|any "lua.LValue"
function LState:SetField(obj, key, value) end


---SetFuncs
---func(*lua.LTable, map[string]lua.LGFunction, ...lua.LValue) *lua.LTable
---@param tb lua.LTable|any "*lua.LTable"
---@param funcs table|any "map[string]lua.LGFunction"
---@param ... lua.LValue|any "[]lua.LValue"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:SetFuncs(tb, funcs, ...) end


---SetGlobal
---func(string, lua.LValue)
---@param name string|any "string"
---@param value lua.LValue|any "lua.LValue"
function LState:SetGlobal(name, value) end


---SetLocal
---func(*lua.Debug, int, lua.LValue) string
---@param dbg lua.Debug|any "*lua.Debug"
---@param no number|any "int"
---@param lv lua.LValue|any "lua.LValue"
---@return string|any r1 "string"
function LState:SetLocal(dbg, no, lv) end


---SetMetatable
---func(lua.LValue, lua.LValue)
---@param obj lua.LValue|any "lua.LValue"
---@param mt lua.LValue|any "lua.LValue"
function LState:SetMetatable(obj, mt) end


---SetMx
---func(int)
-- Set maximum memory size. This function can only be called from the main thread.
---@param mx number|any "int"
function LState:SetMx(mx) end


---SetTable
---func(lua.LValue, lua.LValue, lua.LValue)
---@param obj lua.LValue|any "lua.LValue"
---@param key lua.LValue|any "lua.LValue"
---@param value lua.LValue|any "lua.LValue"
function LState:SetTable(obj, key, value) end


---SetTop
---func(int)
---@param idx number|any "int"
function LState:SetTop(idx) end


---SetUpvalue
---func(*lua.LFunction, int, lua.LValue) string
---@param fn lua.LFunction|any "*lua.LFunction"
---@param no number|any "int"
---@param lv lua.LValue|any "lua.LValue"
---@return string|any r1 "string"
function LState:SetUpvalue(fn, no, lv) end


---Status
---func(*lua.LState) string
---@return string|any r1 "string"
function LState:Status() end


---String
---func() string
---@return string|any r1 "string"
function LState:String() end


---ToBool
---func(int) bool
---@param n number|any "int"
---@return boolean|any r1 "bool"
function LState:ToBool(n) end


---ToChannel
---func(int) chan lua.LValue
-- Converts the Lua value at the given acceptable index to the chan LValue.
---@param n number|any "int"
---@return chan|any r1 "chan lua.LValue"
function LState:ToChannel(n) end


---ToFunction
---func(int) *lua.LFunction
---@param n number|any "int"
---@return lua.LFunction|any r1 "*lua.LFunction"
function LState:ToFunction(n) end


---ToInt
---func(int) int
---@param n number|any "int"
---@return number|any r1 "int"
function LState:ToInt(n) end


---ToInt64
---func(int) int64
---@param n number|any "int"
---@return number|any r1 "int64"
function LState:ToInt64(n) end


---ToNumber
---func(int) lua.LNumber
---@param n number|any "int"
---@return number|any r1 "lua.LNumber"
function LState:ToNumber(n) end


---ToString
---func(int) string
---@param n number|any "int"
---@return string|any r1 "string"
function LState:ToString(n) end


---ToStringMeta
---func(lua.LValue) lua.LValue
-- ToStringMeta returns string representation of given LValue.
-- This method calls the `__tostring` meta method if defined.
---@param lv lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LState:ToStringMeta(lv) end


---ToTable
---func(int) *lua.LTable
---@param n number|any "int"
---@return lua.LTable|any r1 "*lua.LTable"
function LState:ToTable(n) end


---ToThread
---func(int) *lua.LState
---@param n number|any "int"
---@return lua.LState|any r1 "*lua.LState"
function LState:ToThread(n) end


---ToUserData
---func(int) *lua.LUserData
---@param n number|any "int"
---@return lua.LUserData|any r1 "*lua.LUserData"
function LState:ToUserData(n) end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LState:Type() end


---TypeError
---func(int, lua.LValueType)
---@param n number|any "int"
---@param typ number|any "lua.LValueType"
function LState:TypeError(n, typ) end


---Where
---func(int) string
---@param level number|any "int"
---@return string|any r1 "string"
function LState:Where(level) end


---XMoveTo
---func(*lua.LState, int)
---@param n number|any "int"
function LState:XMoveTo(n) end


---Yield
---func(...lua.LValue) int
---@param ... lua.LValue|any "[]lua.LValue"
---@return number|any r1 "int"
function LState:Yield(...) end


---@class lua.LString
local LString = {}
lua.LString = LString

---check Type "*lua.LString"
---@param value? any
---@return boolean
function LString.Check(value) end

---create Go "lua.LString"
---@param value? any
---@return lua.LString|any "*lua.LString"
function LString.New(value) end

---create Go "lua.LString"
---@param value? table|any
---@return lua.LString|any "*lua.LString"
function LString.NewFromTable(value) end

---create Go "lua.LString"
---@param value? string|any
---@return lua.LString|any "*lua.LString"
function LString.NewFromJson(value) end

---create Go "lua.LString"
---@param value? userdata|any
---@return lua.LString|any "*lua.LString"
function LString.NewFromUserData(value) end


---Format
---func(fmt.State, rune)
-- fmt.Formatter interface
---@param f fmt.State|any "fmt.State"
---@param c number|any "rune"
function LString:Format(f, c) end


---String
---func() string
---@return string|any r1 "string"
function LString:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LString:Type() end


---@class lua.LTable
local LTable = {}
lua.LTable = LTable

---check Type "*lua.LTable"
---@param value? any
---@return boolean
function LTable.Check(value) end

---create Go "lua.LTable"
---@param value? any
---@return lua.LTable|any "*lua.LTable"
function LTable.New(value) end

---create Go "lua.LTable"
---@param value? table|any
---@return lua.LTable|any "*lua.LTable"
function LTable.NewFromTable(value) end

---create Go "lua.LTable"
---@param value? string|any
---@return lua.LTable|any "*lua.LTable"
function LTable.NewFromJson(value) end

---create Go "lua.LTable"
---@param value? userdata|any
---@return lua.LTable|any "*lua.LTable"
function LTable.NewFromUserData(value) end

---Metatable
---lua.LValue
---@type lua.LValue|any
LTable.Metatable = nil


---Append
---func(lua.LValue)
-- Append appends a given LValue to this LTable.
---@param value lua.LValue|any "lua.LValue"
function LTable:Append(value) end


---ForEach
---func(func(lua.LValue, lua.LValue))
-- ForEach iterates over this table of elements, yielding each in turn to a given function.
---@param cb function|any "func(lua.LValue, lua.LValue)"
function LTable:ForEach(cb) end


---Insert
---func(int, lua.LValue)
-- Insert inserts a given LValue at position `i` in this table.
---@param i number|any "int"
---@param value lua.LValue|any "lua.LValue"
function LTable:Insert(i, value) end


---Len
---func() int
-- Len returns length of this LTable without using __len.
---@return number|any r1 "int"
function LTable:Len() end


---MaxN
---func() int
-- MaxN returns a maximum number key that nil value does not exist before it.
---@return number|any r1 "int"
function LTable:MaxN() end


---Next
---func(lua.LValue) (lua.LValue, lua.LValue)
-- This function is equivalent to lua_next ( http:--www.lua.org/manual/5.1/manual.html#lua_next ).
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
---@return lua.LValue|any r2 "lua.LValue"
function LTable:Next(key) end


---RawGet
---func(lua.LValue) lua.LValue
-- RawGet returns an LValue associated with a given key without __index metamethod.
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LTable:RawGet(key) end


---RawGetH
---func(lua.LValue) lua.LValue
-- RawGet returns an LValue associated with a given key without __index metamethod.
---@param key lua.LValue|any "lua.LValue"
---@return lua.LValue|any r1 "lua.LValue"
function LTable:RawGetH(key) end


---RawGetInt
---func(int) lua.LValue
-- RawGetInt returns an LValue at position `key` without __index metamethod.
---@param key number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LTable:RawGetInt(key) end


---RawGetString
---func(string) lua.LValue
-- RawGetString returns an LValue associated with a given key without __index metamethod.
---@param key string|any "string"
---@return lua.LValue|any r1 "lua.LValue"
function LTable:RawGetString(key) end


---RawSet
---func(lua.LValue, lua.LValue)
-- RawSet sets a given LValue to a given index without the __newindex metamethod.
-- It is recommended to use `RawSetString` or `RawSetInt` for performance
-- if you already know the given LValue is a string or number.
---@param key lua.LValue|any "lua.LValue"
---@param value lua.LValue|any "lua.LValue"
function LTable:RawSet(key, value) end


---RawSetH
---func(lua.LValue, lua.LValue)
-- RawSetH sets a given LValue to a given index without the __newindex metamethod.
---@param key lua.LValue|any "lua.LValue"
---@param value lua.LValue|any "lua.LValue"
function LTable:RawSetH(key, value) end


---RawSetInt
---func(int, lua.LValue)
-- RawSetInt sets a given LValue at a position `key` without the __newindex metamethod.
---@param key number|any "int"
---@param value lua.LValue|any "lua.LValue"
function LTable:RawSetInt(key, value) end


---RawSetString
---func(string, lua.LValue)
-- RawSetString sets a given LValue to a given string index without the __newindex metamethod.
---@param key string|any "string"
---@param value lua.LValue|any "lua.LValue"
function LTable:RawSetString(key, value) end


---Remove
---func(int) lua.LValue
-- Remove removes from this table the element at a given position.
---@param pos number|any "int"
---@return lua.LValue|any r1 "lua.LValue"
function LTable:Remove(pos) end


---String
---func() string
---@return string|any r1 "string"
function LTable:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LTable:Type() end


---@class lua.LUserData
local LUserData = {}
lua.LUserData = LUserData

---check Type "*lua.LUserData"
---@param value? any
---@return boolean
function LUserData.Check(value) end

---create Go "lua.LUserData"
---@param value? any
---@return lua.LUserData|any "*lua.LUserData"
function LUserData.New(value) end

---create Go "lua.LUserData"
---@param value? table|any
---@return lua.LUserData|any "*lua.LUserData"
function LUserData.NewFromTable(value) end

---create Go "lua.LUserData"
---@param value? string|any
---@return lua.LUserData|any "*lua.LUserData"
function LUserData.NewFromJson(value) end

---create Go "lua.LUserData"
---@param value? userdata|any
---@return lua.LUserData|any "*lua.LUserData"
function LUserData.NewFromUserData(value) end

---Env
---*lua.LTable
---@type lua.LTable|any
LUserData.Env = nil

---Metatable
---lua.LValue
---@type lua.LValue|any
LUserData.Metatable = nil

---Value
---any
---@type interface{}|any
LUserData.Value = nil


---String
---func() string
---@return string|any r1 "string"
function LUserData:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LUserData:Type() end


---@class lua.LValue
local LValue = {}
lua.LValue = LValue

---check Type "lua.LValue"
---@param value? any
---@return boolean
function LValue.Check(value) end

---create Go "lua.LValue"
---@param value? any
---@return lua.LValue|any "lua.LValue"
function LValue.New(value) end

---create Go "lua.LValue"
---@param value? table|any
---@return lua.LValue|any "lua.LValue"
function LValue.NewFromTable(value) end

---create Go "lua.LValue"
---@param value? string|any
---@return lua.LValue|any "lua.LValue"
function LValue.NewFromJson(value) end

---create Go "lua.LValue"
---@param value? userdata|any
---@return lua.LValue|any "lua.LValue"
function LValue.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function LValue:String() end


---Type
---func() lua.LValueType
---@return number|any r1 "lua.LValueType"
function LValue:Type() end


---@class lua.LValueType
local LValueType = {}
lua.LValueType = LValueType

---check Type "*lua.LValueType"
---@param value? any
---@return boolean
function LValueType.Check(value) end

---create Go "lua.LValueType"
---@param value? any
---@return lua.LValueType|any "*lua.LValueType"
function LValueType.New(value) end

---create Go "lua.LValueType"
---@param value? table|any
---@return lua.LValueType|any "*lua.LValueType"
function LValueType.NewFromTable(value) end

---create Go "lua.LValueType"
---@param value? string|any
---@return lua.LValueType|any "*lua.LValueType"
function LValueType.NewFromJson(value) end

---create Go "lua.LValueType"
---@param value? userdata|any
---@return lua.LValueType|any "*lua.LValueType"
function LValueType.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function LValueType:String() end

-- Options is a configuration that is used to create a new LState.
---@class lua.Options
local Options = {}
lua.Options = Options

---check Type "*lua.Options"
---@param value? any
---@return boolean
function Options.Check(value) end

---create Go "lua.Options"
---@param value? any
---@return lua.Options|any "*lua.Options"
function Options.New(value) end

---create Go "lua.Options"
---@param value? table|any
---@return lua.Options|any "*lua.Options"
function Options.NewFromTable(value) end

---create Go "lua.Options"
---@param value? string|any
---@return lua.Options|any "*lua.Options"
function Options.NewFromJson(value) end

---create Go "lua.Options"
---@param value? userdata|any
---@return lua.Options|any "*lua.Options"
function Options.NewFromUserData(value) end

---CallStackSize
---int
-- Call stack size. This defaults to `lua.CallStackSize`.
---@type number|any
Options.CallStackSize = nil

---IncludeGoStackTrace
---bool
-- Tells whether a Go stacktrace should be included in a Lua stacktrace when panics occur.
---@type boolean|any
Options.IncludeGoStackTrace = nil

---MinimizeStackMemory
---bool
-- If `MinimizeStackMemory` is set, the call stack will be automatically grown or shrank up to a limit of
-- `CallStackSize` in order to minimize memory usage. This does incur a slight performance penalty.
---@type boolean|any
Options.MinimizeStackMemory = nil

---RegistryGrowStep
---int
-- If growth is enabled, step up by an additional `RegistryGrowStep` each time to avoid having to resize too often.
-- This defaults to `lua.RegistryGrowStep`
---@type number|any
Options.RegistryGrowStep = nil

---RegistryMaxSize
---int
-- Allow the registry to grow from the registry size specified up to a value of RegistryMaxSize. A value of 0
-- indicates no growth is permitted. The registry will not shrink again after any growth.
---@type number|any
Options.RegistryMaxSize = nil

---RegistrySize
---int
-- Data stack size. This defaults to `lua.RegistrySize`.
---@type number|any
Options.RegistrySize = nil

---SkipOpenLibs
---bool
-- Controls whether or not libraries are opened by default
---@type boolean|any
Options.SkipOpenLibs = nil


---@class lua.P
local P = {}
lua.P = P

---check Type "*lua.P"
---@param value? any
---@return boolean
function P.Check(value) end

---create Go "lua.P"
---@param value? any
---@return lua.P|any "*lua.P"
function P.New(value) end

---create Go "lua.P"
---@param value? table|any
---@return lua.P|any "*lua.P"
function P.NewFromTable(value) end

---create Go "lua.P"
---@param value? string|any
---@return lua.P|any "*lua.P"
function P.NewFromJson(value) end

---create Go "lua.P"
---@param value? userdata|any
---@return lua.P|any "*lua.P"
function P.NewFromUserData(value) end

---Fn
---lua.LValue
---@type lua.LValue|any
P.Fn = nil

---Handler
---*lua.LFunction
---@type lua.LFunction|any
P.Handler = nil

---NRet
---int
---@type number|any
P.NRet = nil

---Protect
---bool
---@type boolean|any
P.Protect = nil


---@class lua.ResumeState
local ResumeState = {}
lua.ResumeState = ResumeState

---check Type "*lua.ResumeState"
---@param value? any
---@return boolean
function ResumeState.Check(value) end

---create Go "lua.ResumeState"
---@param value? any
---@return lua.ResumeState|any "*lua.ResumeState"
function ResumeState.New(value) end

---create Go "lua.ResumeState"
---@param value? table|any
---@return lua.ResumeState|any "*lua.ResumeState"
function ResumeState.NewFromTable(value) end

---create Go "lua.ResumeState"
---@param value? string|any
---@return lua.ResumeState|any "*lua.ResumeState"
function ResumeState.NewFromJson(value) end

---create Go "lua.ResumeState"
---@param value? userdata|any
---@return lua.ResumeState|any "*lua.ResumeState"
function ResumeState.NewFromUserData(value) end


---@class lua.Upvalue
local Upvalue = {}
lua.Upvalue = Upvalue

---check Type "*lua.Upvalue"
---@param value? any
---@return boolean
function Upvalue.Check(value) end

---create Go "lua.Upvalue"
---@param value? any
---@return lua.Upvalue|any "*lua.Upvalue"
function Upvalue.New(value) end

---create Go "lua.Upvalue"
---@param value? table|any
---@return lua.Upvalue|any "*lua.Upvalue"
function Upvalue.NewFromTable(value) end

---create Go "lua.Upvalue"
---@param value? string|any
---@return lua.Upvalue|any "*lua.Upvalue"
function Upvalue.NewFromJson(value) end

---create Go "lua.Upvalue"
---@param value? userdata|any
---@return lua.Upvalue|any "*lua.Upvalue"
function Upvalue.NewFromUserData(value) end


---Close
---func()
function Upvalue:Close() end


---IsClosed
---func() bool
---@return boolean|any r1 "bool"
function Upvalue:IsClosed() end


---SetValue
---func(lua.LValue)
---@param value lua.LValue|any "lua.LValue"
function Upvalue:SetValue(value) end


---Value
---func() lua.LValue
---@return lua.LValue|any r1 "lua.LValue"
function Upvalue:Value() end




---Compile
---func([]ast.Stmt, string) (*lua.FunctionProto, error)
---@param chunk ast.Stmt[]|any "[]ast.Stmt"
---@param name string|any "string"
---@return lua.FunctionProto|any proto "*lua.FunctionProto"
---@return string|nil|any err "error"
function lua.Compile(chunk, name) end


-- LVIsFalse returns false if a given LValue is a nil or false otherwise true.

---LVAsBool
---func(lua.LValue) bool
-- LVIsFalse returns false if a given LValue is a nil or false otherwise true.
---@param v lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function lua.LVAsBool(v) end


-- LVAsNumber tries to convert a given LValue to a number.

---LVAsNumber
---func(lua.LValue) lua.LNumber
-- LVAsNumber tries to convert a given LValue to a number.
---@param v lua.LValue|any "lua.LValue"
---@return number|any r1 "lua.LNumber"
function lua.LVAsNumber(v) end


-- LVAsString returns string representation of a given LValue
-- if the LValue is a string or number, otherwise an empty string.

---LVAsString
---func(lua.LValue) string
-- LVAsString returns string representation of a given LValue
-- if the LValue is a string or number, otherwise an empty string.
---@param v lua.LValue|any "lua.LValue"
---@return string|any r1 "string"
function lua.LVAsString(v) end


-- LVCanConvToString returns true if a given LValue is a string or number
-- otherwise false.

---LVCanConvToString
---func(lua.LValue) bool
-- LVCanConvToString returns true if a given LValue is a string or number
-- otherwise false.
---@param v lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function lua.LVCanConvToString(v) end


-- LVIsFalse returns true if a given LValue is a nil or false otherwise false.

---LVIsFalse
---func(lua.LValue) bool
-- LVIsFalse returns true if a given LValue is a nil or false otherwise false.
---@param v lua.LValue|any "lua.LValue"
---@return boolean|any r1 "bool"
function lua.LVIsFalse(v) end




---NewState
---func(...lua.Options) *lua.LState
---@param ... lua.Options|any "[]lua.Options"
---@return lua.LState|any r1 "*lua.LState"
function lua.NewState(...) end




---OpenBase
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenBase() end




---OpenChannel
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenChannel() end




---OpenCoroutine
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenCoroutine() end




---OpenDebug
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenDebug() end




---OpenIo
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenIo() end




---OpenMath
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenMath() end




---OpenOs
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenOs() end




---OpenPackage
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenPackage() end




---OpenString
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenString() end




---OpenTable
---func(*lua.LState) int
---@return number|any r1 "int"
function lua.OpenTable() end




---UpvalueIndex
---func(int) int
---@param i number|any "int"
---@return number|any r1 "int"
function lua.UpvalueIndex(i) end


---CallStackSize
---int
---@type number|any
lua.CallStackSize = nil

---CompatVarArg
---bool
---@type boolean|any
lua.CompatVarArg = nil

---FieldsPerFlush
---int
---@type number|any
lua.FieldsPerFlush = nil

---LFalse
---lua.LBool
---@type boolean|any
lua.LFalse = nil

---LNil
---lua.LValue
---@type lua.LValue|any
lua.LNil = nil

---LTrue
---lua.LBool
---@type boolean|any
lua.LTrue = nil

---LuaDirSep
---string
---@type string|any
lua.LuaDirSep = nil

---LuaExecDir
---string
---@type string|any
lua.LuaExecDir = nil

---LuaIgMark
---string
---@type string|any
lua.LuaIgMark = nil

---LuaLDir
---string
---@type string|any
lua.LuaLDir = nil

---LuaOS
---string
---@type string|any
lua.LuaOS = nil

---LuaPath
---string
---@type string|any
lua.LuaPath = nil

---LuaPathDefault
---string
---@type string|any
lua.LuaPathDefault = nil

---LuaPathMark
---string
---@type string|any
lua.LuaPathMark = nil

---LuaPathSep
---string
---@type string|any
lua.LuaPathSep = nil

---MaxArrayIndex
---int
---@type number|any
lua.MaxArrayIndex = nil

---MaxTableGetLoop
---int
---@type number|any
lua.MaxTableGetLoop = nil

---RegistryGrowStep
---int
---@type number|any
lua.RegistryGrowStep = nil

---RegistrySize
---int
---@type number|any
lua.RegistrySize = nil

---ApiErrorError
---lua.ApiErrorType
---@type number|any
lua.ApiErrorError = nil

---ApiErrorFile
---lua.ApiErrorType
---@type number|any
lua.ApiErrorFile = nil

---ApiErrorPanic
---lua.ApiErrorType
---@type number|any
lua.ApiErrorPanic = nil

---ApiErrorRun
---lua.ApiErrorType
---@type number|any
lua.ApiErrorRun = nil

---ApiErrorSyntax
---lua.ApiErrorType
---@type number|any
lua.ApiErrorSyntax = nil

---BaseLibName
---untyped string
-- BaseLibName is here for consistency; the base functions have no namespace/library.
---@type string|any
lua.BaseLibName = nil

---ChannelLibName
---untyped string
-- ChannelLibName is the name of the channel Library.
---@type string|any
lua.ChannelLibName = nil

---CoroutineLibName
---untyped string
-- CoroutineLibName is the name of the coroutine Library.
---@type string|any
lua.CoroutineLibName = nil

---DebugLibName
---untyped string
-- DebugLibName is the name of the debug Library.
---@type string|any
lua.DebugLibName = nil

---EnvironIndex
---untyped int
---@type number|any
lua.EnvironIndex = nil

---FramesPerSegment
---untyped int
-- FramesPerSegment should be a power of 2 constant for performance reasons. It will allow the go compiler to change
-- the divs and mods into bitshifts. Max is 256 due to current use of uint8 to count how many frames in a segment are
-- used.
---@type number|any
lua.FramesPerSegment = nil

---GlobalsIndex
---untyped int
---@type number|any
lua.GlobalsIndex = nil

---IoLibName
---untyped string
-- IoLibName is the name of the io Library.
---@type string|any
lua.IoLibName = nil

---LNumberBit
---untyped int
---@type number|any
lua.LNumberBit = nil

---LNumberScanFormat
---untyped string
---@type string|any
lua.LNumberScanFormat = nil

---LTBool
---lua.LValueType
---@type number|any
lua.LTBool = nil

---LTChannel
---lua.LValueType
---@type number|any
lua.LTChannel = nil

---LTFunction
---lua.LValueType
---@type number|any
lua.LTFunction = nil

---LTNil
---lua.LValueType
---@type number|any
lua.LTNil = nil

---LTNumber
---lua.LValueType
---@type number|any
lua.LTNumber = nil

---LTString
---lua.LValueType
---@type number|any
lua.LTString = nil

---LTTable
---lua.LValueType
---@type number|any
lua.LTTable = nil

---LTThread
---lua.LValueType
---@type number|any
lua.LTThread = nil

---LTUserData
---lua.LValueType
---@type number|any
lua.LTUserData = nil

---LoadLibName
---untyped string
-- LoadLibName is here for consistency; the loading system has no namespace/library.
---@type string|any
lua.LoadLibName = nil

---LuaVersion
---untyped string
---@type string|any
lua.LuaVersion = nil

---MathLibName
---untyped string
-- MathLibName is the name of the math Library.
---@type string|any
lua.MathLibName = nil

---MultRet
---untyped int
---@type number|any
lua.MultRet = nil

---OP_ADD
---int
---@type number|any
lua.OP_ADD = nil

---OP_CALL
---int
---@type number|any
lua.OP_CALL = nil

---OP_CLOSE
---int
---@type number|any
lua.OP_CLOSE = nil

---OP_CLOSURE
---int
---@type number|any
lua.OP_CLOSURE = nil

---OP_CONCAT
---int
---@type number|any
lua.OP_CONCAT = nil

---OP_DIV
---int
---@type number|any
lua.OP_DIV = nil

---OP_EQ
---int
---@type number|any
lua.OP_EQ = nil

---OP_FORLOOP
---int
---@type number|any
lua.OP_FORLOOP = nil

---OP_FORPREP
---int
---@type number|any
lua.OP_FORPREP = nil

---OP_GETGLOBAL
---int
---@type number|any
lua.OP_GETGLOBAL = nil

---OP_GETTABLE
---int
---@type number|any
lua.OP_GETTABLE = nil

---OP_GETTABLEKS
---int
---@type number|any
lua.OP_GETTABLEKS = nil

---OP_GETUPVAL
---int
---@type number|any
lua.OP_GETUPVAL = nil

---OP_JMP
---int
---@type number|any
lua.OP_JMP = nil

---OP_LE
---int
---@type number|any
lua.OP_LE = nil

---OP_LEN
---int
---@type number|any
lua.OP_LEN = nil

---OP_LOADBOOL
---int
---@type number|any
lua.OP_LOADBOOL = nil

---OP_LOADK
---int
---@type number|any
lua.OP_LOADK = nil

---OP_LOADNIL
---int
---@type number|any
lua.OP_LOADNIL = nil

---OP_LT
---int
---@type number|any
lua.OP_LT = nil

---OP_MOD
---int
---@type number|any
lua.OP_MOD = nil

---OP_MOVE
---int
---@type number|any
lua.OP_MOVE = nil

---OP_MOVEN
---int
---@type number|any
lua.OP_MOVEN = nil

---OP_MUL
---int
---@type number|any
lua.OP_MUL = nil

---OP_NEWTABLE
---int
---@type number|any
lua.OP_NEWTABLE = nil

---OP_NOP
---int
---@type number|any
lua.OP_NOP = nil

---OP_NOT
---int
---@type number|any
lua.OP_NOT = nil

---OP_POW
---int
---@type number|any
lua.OP_POW = nil

---OP_RETURN
---int
---@type number|any
lua.OP_RETURN = nil

---OP_SELF
---int
---@type number|any
lua.OP_SELF = nil

---OP_SETGLOBAL
---int
---@type number|any
lua.OP_SETGLOBAL = nil

---OP_SETLIST
---int
---@type number|any
lua.OP_SETLIST = nil

---OP_SETTABLE
---int
---@type number|any
lua.OP_SETTABLE = nil

---OP_SETTABLEKS
---int
---@type number|any
lua.OP_SETTABLEKS = nil

---OP_SETUPVAL
---int
---@type number|any
lua.OP_SETUPVAL = nil

---OP_SUB
---int
---@type number|any
lua.OP_SUB = nil

---OP_TAILCALL
---int
---@type number|any
lua.OP_TAILCALL = nil

---OP_TEST
---int
---@type number|any
lua.OP_TEST = nil

---OP_TESTSET
---int
---@type number|any
lua.OP_TESTSET = nil

---OP_TFORLOOP
---int
---@type number|any
lua.OP_TFORLOOP = nil

---OP_UNM
---int
---@type number|any
lua.OP_UNM = nil

---OP_VARARG
---int
---@type number|any
lua.OP_VARARG = nil

---OsLibName
---untyped string
-- OsLibName is the name of the os Library.
---@type string|any
lua.OsLibName = nil

---PackageAuthors
---untyped string
---@type string|any
lua.PackageAuthors = nil

---PackageCopyRight
---untyped string
---@type string|any
lua.PackageCopyRight = nil

---PackageName
---untyped string
---@type string|any
lua.PackageName = nil

---PackageVersion
---untyped string
---@type string|any
lua.PackageVersion = nil

---RegistryIndex
---untyped int
---@type number|any
lua.RegistryIndex = nil

---ResumeError
---lua.ResumeState
---@type number|any
lua.ResumeError = nil

---ResumeOK
---lua.ResumeState
---@type number|any
lua.ResumeOK = nil

---ResumeYield
---lua.ResumeState
---@type number|any
lua.ResumeYield = nil

---StringLibName
---untyped string
-- StringLibName is the name of the string Library.
---@type string|any
lua.StringLibName = nil

---TabLibName
---untyped string
-- TabLibName is the name of the table Library.
---@type string|any
lua.TabLibName = nil

---VarArgHasArg
---uint8
---@type number|any
lua.VarArgHasArg = nil

---VarArgIsVarArg
---uint8
---@type number|any
lua.VarArgIsVarArg = nil

---VarArgNeedsArg
---uint8
---@type number|any
lua.VarArgNeedsArg = nil


return lua