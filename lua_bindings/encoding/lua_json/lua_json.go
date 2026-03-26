package lua_json

import (
	"bytes"
	"encoding/json"
	"io"
	"luacodegenerator/pkg/converter"
	"reflect"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "json"

// ============================================================
//
// # Decoder - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.Decoder
// Lua 类型: Decoder
// Metatable 名称: json.Decoder
// LuaValueToDecoder 将 Lua 值转换为 Go *json.Decoder 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.Decoder: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDecoder(L *lua.LState, lv lua.LValue) *json.Decoder {
	return converter.LuaValueToGoGeneric[*json.Decoder](L, lv)
}

// DecoderToLuaValue 将 Go *json.Decoder 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DecoderToLuaValue(L *lua.LState, obj *json.Decoder) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Decoder_Buffered(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		result1 := obj.Buffered()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Buffered'")
	return 0
}

func lua_Decoder_Decode(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		result1 := obj.Decode(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Decode'")
	return 0
}

func lua_Decoder_DisallowUnknownFields(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		obj.DisallowUnknownFields()

		return 0
	}
	L.ArgError(1, "does not 'DisallowUnknownFields'")
	return 0
}

func lua_Decoder_InputOffset(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		result1 := obj.InputOffset()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'InputOffset'")
	return 0
}

func lua_Decoder_More(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		result1 := obj.More()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'More'")
	return 0
}

func lua_Decoder_Token(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Token()

		var lresult1 = TokenToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Token'")
	return 0
}

func lua_Decoder_UseNumber(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		obj.UseNumber()

		return 0
	}
	L.ArgError(1, "does not 'UseNumber'")
	return 0
}

// registerDecoder 注册 Decoder 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDecoder(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.Decoder](L)
	L.SetField(mt, "__metatable", lua.LString("json.Decoder"))
	getter := map[string]func(L *lua.LState, obj *json.Decoder) lua.LValue{
		"Buffered": func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_Buffered) },
		"Decode":   func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_Decode) },
		"DisallowUnknownFields": func(L *lua.LState, obj *json.Decoder) lua.LValue {
			return L.NewFunction(lua_Decoder_DisallowUnknownFields)
		},
		"InputOffset": func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_InputOffset) },
		"More":        func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_More) },
		"Token":       func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_Token) },
		"UseNumber":   func(L *lua.LState, obj *json.Decoder) lua.LValue { return L.NewFunction(lua_Decoder_UseNumber) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDecoder)))

	setter := map[string]func(L *lua.LState, obj *json.Decoder, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDecoder)))

	// 注册构造方法
	creatorFunc := func() *json.Decoder { return new(json.Decoder) }
	convertFunc := DecoderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Decoder"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.Decoder](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Decoder", tb)
}

// ============================================================
//
// # Delim - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.Delim
// Lua 类型: Delim
// Metatable 名称: json.Delim
// LuaValueToDelim 将 Lua 值转换为 Go *json.Delim 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.Delim: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDelim(L *lua.LState, lv lua.LValue) *json.Delim {
	return converter.LuaValueToGoGeneric[*json.Delim](L, lv)
}

// DelimToLuaValue 将 Go *json.Delim 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DelimToLuaValue(L *lua.LState, obj *json.Delim) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Delim_String(L *lua.LState) int {
	if obj := LuaValueToDelim(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerDelim 注册 Delim 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDelim(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.Delim](L)
	L.SetField(mt, "__metatable", lua.LString("json.Delim"))
	getter := map[string]func(L *lua.LState, obj *json.Delim) lua.LValue{
		"String": func(L *lua.LState, obj *json.Delim) lua.LValue { return L.NewFunction(lua_Delim_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDelim)))

	setter := map[string]func(L *lua.LState, obj *json.Delim, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDelim)))

	// 注册构造方法
	creatorFunc := func() *json.Delim { return new(json.Delim) }
	convertFunc := DelimToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Delim"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.Delim](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Delim", tb)
}

// ============================================================
//
// # Encoder - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.Encoder
// Lua 类型: Encoder
// Metatable 名称: json.Encoder
// LuaValueToEncoder 将 Lua 值转换为 Go *json.Encoder 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.Encoder: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToEncoder(L *lua.LState, lv lua.LValue) *json.Encoder {
	return converter.LuaValueToGoGeneric[*json.Encoder](L, lv)
}

// EncoderToLuaValue 将 Go *json.Encoder 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func EncoderToLuaValue(L *lua.LState, obj *json.Encoder) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Encoder_Encode(L *lua.LState) int {
	if obj := LuaValueToEncoder(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		result1 := obj.Encode(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Encode'")
	return 0
}

func lua_Encoder_SetEscapeHTML(L *lua.LState) int {
	if obj := LuaValueToEncoder(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetEscapeHTML(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetEscapeHTML'")
	return 0
}

func lua_Encoder_SetIndent(L *lua.LState) int {
	if obj := LuaValueToEncoder(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.SetIndent(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetIndent'")
	return 0
}

// registerEncoder 注册 Encoder 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerEncoder(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.Encoder](L)
	L.SetField(mt, "__metatable", lua.LString("json.Encoder"))
	getter := map[string]func(L *lua.LState, obj *json.Encoder) lua.LValue{
		"Encode":        func(L *lua.LState, obj *json.Encoder) lua.LValue { return L.NewFunction(lua_Encoder_Encode) },
		"SetEscapeHTML": func(L *lua.LState, obj *json.Encoder) lua.LValue { return L.NewFunction(lua_Encoder_SetEscapeHTML) },
		"SetIndent":     func(L *lua.LState, obj *json.Encoder) lua.LValue { return L.NewFunction(lua_Encoder_SetIndent) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToEncoder)))

	setter := map[string]func(L *lua.LState, obj *json.Encoder, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToEncoder)))

	// 注册构造方法
	creatorFunc := func() *json.Encoder { return new(json.Encoder) }
	convertFunc := EncoderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Encoder"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.Encoder](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Encoder", tb)
}

// ============================================================
//
// # InvalidUTF8Error - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.InvalidUTF8Error
// Lua 类型: InvalidUTF8Error
// Metatable 名称: json.InvalidUTF8Error
// LuaValueToInvalidUTF8Error 将 Lua 值转换为 Go *json.InvalidUTF8Error 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.InvalidUTF8Error: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInvalidUTF8Error(L *lua.LState, lv lua.LValue) *json.InvalidUTF8Error {
	return converter.LuaValueToGoGeneric[*json.InvalidUTF8Error](L, lv)
}

// InvalidUTF8ErrorToLuaValue 将 Go *json.InvalidUTF8Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidUTF8ErrorToLuaValue(L *lua.LState, obj *json.InvalidUTF8Error) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_InvalidUTF8Error_S_getter 获取 InvalidUTF8Error.S 字段值
// Lua 用法: local value = obj.S
func lua_InvalidUTF8Error_S_getter(L *lua.LState, obj *json.InvalidUTF8Error) lua.LValue {
	var S = lua.LString(obj.S)
	return S
}

// lua_InvalidUTF8Error_S_setter 设置 InvalidUTF8Error.S 字段值
// Lua 用法: obj.S = value
func lua_InvalidUTF8Error_S_setter(L *lua.LState, obj *json.InvalidUTF8Error, index int) int {
	var S = (string)(lua.LVAsString(L.Get(index)))
	obj.S = S
	return 0
}

func lua_InvalidUTF8Error_Error(L *lua.LState) int {
	if obj := LuaValueToInvalidUTF8Error(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerInvalidUTF8Error 注册 InvalidUTF8Error 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInvalidUTF8Error(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.InvalidUTF8Error](L)
	L.SetField(mt, "__metatable", lua.LString("json.InvalidUTF8Error"))
	getter := map[string]func(L *lua.LState, obj *json.InvalidUTF8Error) lua.LValue{
		"S": lua_InvalidUTF8Error_S_getter,
		"Error": func(L *lua.LState, obj *json.InvalidUTF8Error) lua.LValue {
			return L.NewFunction(lua_InvalidUTF8Error_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInvalidUTF8Error)))

	setter := map[string]func(L *lua.LState, obj *json.InvalidUTF8Error, idx int) int{
		"S": lua_InvalidUTF8Error_S_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInvalidUTF8Error)))

	// 注册构造方法
	creatorFunc := func() *json.InvalidUTF8Error { return new(json.InvalidUTF8Error) }
	convertFunc := InvalidUTF8ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidUTF8Error"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.InvalidUTF8Error](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InvalidUTF8Error", tb)
}

// ============================================================
//
// # InvalidUnmarshalError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.InvalidUnmarshalError
// Lua 类型: InvalidUnmarshalError
// Metatable 名称: json.InvalidUnmarshalError
// LuaValueToInvalidUnmarshalError 将 Lua 值转换为 Go *json.InvalidUnmarshalError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.InvalidUnmarshalError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInvalidUnmarshalError(L *lua.LState, lv lua.LValue) *json.InvalidUnmarshalError {
	return converter.LuaValueToGoGeneric[*json.InvalidUnmarshalError](L, lv)
}

// InvalidUnmarshalErrorToLuaValue 将 Go *json.InvalidUnmarshalError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidUnmarshalErrorToLuaValue(L *lua.LState, obj *json.InvalidUnmarshalError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_InvalidUnmarshalError_Type_getter 获取 InvalidUnmarshalError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_InvalidUnmarshalError_Type_getter(L *lua.LState, obj *json.InvalidUnmarshalError) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_InvalidUnmarshalError_Type_setter 设置 InvalidUnmarshalError.Type 字段值
// Lua 用法: obj.Type = value
func lua_InvalidUnmarshalError_Type_setter(L *lua.LState, obj *json.InvalidUnmarshalError, index int) int {
	var Type = converter.LuaValueToGoGeneric[reflect.Type](L, L.Get(index))
	obj.Type = Type
	return 0
}

func lua_InvalidUnmarshalError_Error(L *lua.LState) int {
	if obj := LuaValueToInvalidUnmarshalError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerInvalidUnmarshalError 注册 InvalidUnmarshalError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInvalidUnmarshalError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.InvalidUnmarshalError](L)
	L.SetField(mt, "__metatable", lua.LString("json.InvalidUnmarshalError"))
	getter := map[string]func(L *lua.LState, obj *json.InvalidUnmarshalError) lua.LValue{
		"Type": lua_InvalidUnmarshalError_Type_getter,
		"Error": func(L *lua.LState, obj *json.InvalidUnmarshalError) lua.LValue {
			return L.NewFunction(lua_InvalidUnmarshalError_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInvalidUnmarshalError)))

	setter := map[string]func(L *lua.LState, obj *json.InvalidUnmarshalError, idx int) int{
		"Type": lua_InvalidUnmarshalError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInvalidUnmarshalError)))

	// 注册构造方法
	creatorFunc := func() *json.InvalidUnmarshalError { return new(json.InvalidUnmarshalError) }
	convertFunc := InvalidUnmarshalErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidUnmarshalError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.InvalidUnmarshalError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InvalidUnmarshalError", tb)
}

// ============================================================
//
// # Marshaler - Lua 类型绑定
//
// ============================================================

// Go 类型: json.Marshaler
// Lua 类型: Marshaler
// Metatable 名称: json.Marshaler
// LuaValueToMarshaler 将 Lua 值转换为 Go json.Marshaler 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - json.Marshaler: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMarshaler(L *lua.LState, lv lua.LValue) json.Marshaler {
	return converter.LuaValueToGoGeneric[json.Marshaler](L, lv)
}

// MarshalerToLuaValue 将 Go json.Marshaler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MarshalerToLuaValue(L *lua.LState, obj json.Marshaler) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Marshaler_MarshalJSON(L *lua.LState) int {
	if obj := LuaValueToMarshaler(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalJSON()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalJSON'")
	return 0
}

// registerMarshaler 注册 Marshaler 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMarshaler(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[json.Marshaler](L)
	L.SetField(mt, "__metatable", lua.LString("json.Marshaler"))
	getter := map[string]func(L *lua.LState, obj json.Marshaler) lua.LValue{
		"MarshalJSON": func(L *lua.LState, obj json.Marshaler) lua.LValue { return L.NewFunction(lua_Marshaler_MarshalJSON) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMarshaler)))

	setter := map[string]func(L *lua.LState, obj json.Marshaler, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMarshaler)))

	// 注册构造方法
	creatorFunc := func() json.Marshaler { return nil }
	convertFunc := MarshalerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Marshaler"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[json.Marshaler](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Marshaler", tb)
}

// ============================================================
//
// # MarshalerError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.MarshalerError
// Lua 类型: MarshalerError
// Metatable 名称: json.MarshalerError
// LuaValueToMarshalerError 将 Lua 值转换为 Go *json.MarshalerError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.MarshalerError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMarshalerError(L *lua.LState, lv lua.LValue) *json.MarshalerError {
	return converter.LuaValueToGoGeneric[*json.MarshalerError](L, lv)
}

// MarshalerErrorToLuaValue 将 Go *json.MarshalerError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MarshalerErrorToLuaValue(L *lua.LState, obj *json.MarshalerError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_MarshalerError_Err_getter 获取 MarshalerError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_MarshalerError_Err_getter(L *lua.LState, obj *json.MarshalerError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_MarshalerError_Err_setter 设置 MarshalerError.Err 字段值
// Lua 用法: obj.Err = value
func lua_MarshalerError_Err_setter(L *lua.LState, obj *json.MarshalerError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_MarshalerError_Type_getter 获取 MarshalerError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_MarshalerError_Type_getter(L *lua.LState, obj *json.MarshalerError) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_MarshalerError_Type_setter 设置 MarshalerError.Type 字段值
// Lua 用法: obj.Type = value
func lua_MarshalerError_Type_setter(L *lua.LState, obj *json.MarshalerError, index int) int {
	var Type = converter.LuaValueToGoGeneric[reflect.Type](L, L.Get(index))
	obj.Type = Type
	return 0
}

func lua_MarshalerError_Error(L *lua.LState) int {
	if obj := LuaValueToMarshalerError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_MarshalerError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToMarshalerError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerMarshalerError 注册 MarshalerError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMarshalerError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.MarshalerError](L)
	L.SetField(mt, "__metatable", lua.LString("json.MarshalerError"))
	getter := map[string]func(L *lua.LState, obj *json.MarshalerError) lua.LValue{
		"Err":  lua_MarshalerError_Err_getter,
		"Type": lua_MarshalerError_Type_getter,
		"Error": func(L *lua.LState, obj *json.MarshalerError) lua.LValue {
			return L.NewFunction(lua_MarshalerError_Error)
		},
		"Unwrap": func(L *lua.LState, obj *json.MarshalerError) lua.LValue {
			return L.NewFunction(lua_MarshalerError_Unwrap)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMarshalerError)))

	setter := map[string]func(L *lua.LState, obj *json.MarshalerError, idx int) int{
		"Err":  lua_MarshalerError_Err_setter,
		"Type": lua_MarshalerError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMarshalerError)))

	// 注册构造方法
	creatorFunc := func() *json.MarshalerError { return new(json.MarshalerError) }
	convertFunc := MarshalerErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MarshalerError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.MarshalerError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MarshalerError", tb)
}

// ============================================================
//
// # Number - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.Number
// Lua 类型: Number
// Metatable 名称: json.Number
// LuaValueToNumber 将 Lua 值转换为 Go *json.Number 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.Number: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNumber(L *lua.LState, lv lua.LValue) *json.Number {
	return converter.LuaValueToGoGeneric[*json.Number](L, lv)
}

// NumberToLuaValue 将 Go *json.Number 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NumberToLuaValue(L *lua.LState, obj *json.Number) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Number_Float64(L *lua.LState) int {
	if obj := LuaValueToNumber(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Float64()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Float64'")
	return 0
}

func lua_Number_Int64(L *lua.LState) int {
	if obj := LuaValueToNumber(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Int64()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Int64'")
	return 0
}

func lua_Number_String(L *lua.LState) int {
	if obj := LuaValueToNumber(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerNumber 注册 Number 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNumber(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.Number](L)
	L.SetField(mt, "__metatable", lua.LString("json.Number"))
	getter := map[string]func(L *lua.LState, obj *json.Number) lua.LValue{
		"Float64": func(L *lua.LState, obj *json.Number) lua.LValue { return L.NewFunction(lua_Number_Float64) },
		"Int64":   func(L *lua.LState, obj *json.Number) lua.LValue { return L.NewFunction(lua_Number_Int64) },
		"String":  func(L *lua.LState, obj *json.Number) lua.LValue { return L.NewFunction(lua_Number_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToNumber)))

	setter := map[string]func(L *lua.LState, obj *json.Number, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToNumber)))

	// 注册构造方法
	creatorFunc := func() *json.Number { return new(json.Number) }
	convertFunc := NumberToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Number"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.Number](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Number", tb)
}

// ============================================================
//
// # RawMessage - Lua 类型绑定
//
// ============================================================

// Go 类型: json.RawMessage
// Lua 类型: RawMessage
// Metatable 名称: json.RawMessage
// LuaValueToRawMessage 将 Lua 值转换为 Go json.RawMessage 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - json.RawMessage: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRawMessage(L *lua.LState, lv lua.LValue) json.RawMessage {
	return converter.LuaValueToGoGeneric[json.RawMessage](L, lv)
}

// RawMessageToLuaValue 将 Go json.RawMessage 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RawMessageToLuaValue(L *lua.LState, obj json.RawMessage) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_RawMessage_MarshalJSON(L *lua.LState) int {
	if obj := LuaValueToRawMessage(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalJSON()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalJSON'")
	return 0
}

func lua_RawMessage_UnmarshalJSON(L *lua.LState) int {
	if obj := LuaValueToRawMessage(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalJSON(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalJSON'")
	return 0
}

// registerRawMessage 注册 RawMessage 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRawMessage(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[json.RawMessage](L)
	L.SetField(mt, "__metatable", lua.LString("json.RawMessage"))
	getter := map[string]func(L *lua.LState, obj json.RawMessage) lua.LValue{
		"MarshalJSON": func(L *lua.LState, obj json.RawMessage) lua.LValue { return L.NewFunction(lua_RawMessage_MarshalJSON) },
		"UnmarshalJSON": func(L *lua.LState, obj json.RawMessage) lua.LValue {
			return L.NewFunction(lua_RawMessage_UnmarshalJSON)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRawMessage)))

	setter := map[string]func(L *lua.LState, obj json.RawMessage, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRawMessage)))

	// 注册构造方法
	creatorFunc := func() json.RawMessage { return nil }
	convertFunc := RawMessageToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RawMessage"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[json.RawMessage](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RawMessage", tb)
}

// ============================================================
//
// # SyntaxError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.SyntaxError
// Lua 类型: SyntaxError
// Metatable 名称: json.SyntaxError
// LuaValueToSyntaxError 将 Lua 值转换为 Go *json.SyntaxError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.SyntaxError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSyntaxError(L *lua.LState, lv lua.LValue) *json.SyntaxError {
	return converter.LuaValueToGoGeneric[*json.SyntaxError](L, lv)
}

// SyntaxErrorToLuaValue 将 Go *json.SyntaxError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SyntaxErrorToLuaValue(L *lua.LState, obj *json.SyntaxError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SyntaxError_Offset_getter 获取 SyntaxError.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_SyntaxError_Offset_getter(L *lua.LState, obj *json.SyntaxError) lua.LValue {
	var Offset = lua.LNumber(obj.Offset)
	return Offset
}

// lua_SyntaxError_Offset_setter 设置 SyntaxError.Offset 字段值
// Lua 用法: obj.Offset = value
func lua_SyntaxError_Offset_setter(L *lua.LState, obj *json.SyntaxError, index int) int {
	var Offset = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.Offset = Offset
	return 0
}

func lua_SyntaxError_Error(L *lua.LState) int {
	if obj := LuaValueToSyntaxError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerSyntaxError 注册 SyntaxError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSyntaxError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.SyntaxError](L)
	L.SetField(mt, "__metatable", lua.LString("json.SyntaxError"))
	getter := map[string]func(L *lua.LState, obj *json.SyntaxError) lua.LValue{
		"Offset": lua_SyntaxError_Offset_getter,
		"Error":  func(L *lua.LState, obj *json.SyntaxError) lua.LValue { return L.NewFunction(lua_SyntaxError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSyntaxError)))

	setter := map[string]func(L *lua.LState, obj *json.SyntaxError, idx int) int{
		"Offset": lua_SyntaxError_Offset_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSyntaxError)))

	// 注册构造方法
	creatorFunc := func() *json.SyntaxError { return new(json.SyntaxError) }
	convertFunc := SyntaxErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SyntaxError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.SyntaxError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SyntaxError", tb)
}

// ============================================================
//
// # Token - Lua 类型绑定
//
// ============================================================

// Go 类型: json.Token
// Lua 类型: Token
// Metatable 名称: json.Token
// LuaValueToToken 将 Lua 值转换为 Go json.Token 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - json.Token: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToToken(L *lua.LState, lv lua.LValue) json.Token {
	return converter.LuaValueToGoGeneric[json.Token](L, lv)
}

// TokenToLuaValue 将 Go json.Token 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TokenToLuaValue(L *lua.LState, obj json.Token) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerToken 注册 Token 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerToken(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[json.Token](L)
	L.SetField(mt, "__metatable", lua.LString("json.Token"))
	getter := map[string]func(L *lua.LState, obj json.Token) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToToken)))

	setter := map[string]func(L *lua.LState, obj json.Token, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToToken)))

	// 注册构造方法
	creatorFunc := func() json.Token { return nil }
	convertFunc := TokenToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Token"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[json.Token](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Token", tb)
}

// ============================================================
//
// # UnmarshalFieldError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.UnmarshalFieldError
// Lua 类型: UnmarshalFieldError
// Metatable 名称: json.UnmarshalFieldError
// LuaValueToUnmarshalFieldError 将 Lua 值转换为 Go *json.UnmarshalFieldError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.UnmarshalFieldError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnmarshalFieldError(L *lua.LState, lv lua.LValue) *json.UnmarshalFieldError {
	return converter.LuaValueToGoGeneric[*json.UnmarshalFieldError](L, lv)
}

// UnmarshalFieldErrorToLuaValue 将 Go *json.UnmarshalFieldError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalFieldErrorToLuaValue(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnmarshalFieldError_Field_getter 获取 UnmarshalFieldError.Field 字段值
// Lua 用法: local value = obj.Field
func lua_UnmarshalFieldError_Field_getter(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
	var Field = converter.GoGenericToLuaValue(L, &obj.Field)
	return Field
}

// lua_UnmarshalFieldError_Field_setter 设置 UnmarshalFieldError.Field 字段值
// Lua 用法: obj.Field = value
func lua_UnmarshalFieldError_Field_setter(L *lua.LState, obj *json.UnmarshalFieldError, index int) int {
	var Field reflect.StructField
	if value := converter.LuaValueToGoGeneric[*reflect.StructField](L, L.Get(index)); value != nil {
		Field = *value
	}
	obj.Field = Field
	return 0
}

// lua_UnmarshalFieldError_Key_getter 获取 UnmarshalFieldError.Key 字段值
// Lua 用法: local value = obj.Key
func lua_UnmarshalFieldError_Key_getter(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
	var Key = lua.LString(obj.Key)
	return Key
}

// lua_UnmarshalFieldError_Key_setter 设置 UnmarshalFieldError.Key 字段值
// Lua 用法: obj.Key = value
func lua_UnmarshalFieldError_Key_setter(L *lua.LState, obj *json.UnmarshalFieldError, index int) int {
	var Key = (string)(lua.LVAsString(L.Get(index)))
	obj.Key = Key
	return 0
}

// lua_UnmarshalFieldError_Type_getter 获取 UnmarshalFieldError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_UnmarshalFieldError_Type_getter(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_UnmarshalFieldError_Type_setter 设置 UnmarshalFieldError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnmarshalFieldError_Type_setter(L *lua.LState, obj *json.UnmarshalFieldError, index int) int {
	var Type = converter.LuaValueToGoGeneric[reflect.Type](L, L.Get(index))
	obj.Type = Type
	return 0
}

func lua_UnmarshalFieldError_Error(L *lua.LState) int {
	if obj := LuaValueToUnmarshalFieldError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerUnmarshalFieldError 注册 UnmarshalFieldError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnmarshalFieldError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.UnmarshalFieldError](L)
	L.SetField(mt, "__metatable", lua.LString("json.UnmarshalFieldError"))
	getter := map[string]func(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue{
		"Field": lua_UnmarshalFieldError_Field_getter,
		"Key":   lua_UnmarshalFieldError_Key_getter,
		"Type":  lua_UnmarshalFieldError_Type_getter,
		"Error": func(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
			return L.NewFunction(lua_UnmarshalFieldError_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnmarshalFieldError)))

	setter := map[string]func(L *lua.LState, obj *json.UnmarshalFieldError, idx int) int{
		"Field": lua_UnmarshalFieldError_Field_setter,
		"Key":   lua_UnmarshalFieldError_Key_setter,
		"Type":  lua_UnmarshalFieldError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnmarshalFieldError)))

	// 注册构造方法
	creatorFunc := func() *json.UnmarshalFieldError { return new(json.UnmarshalFieldError) }
	convertFunc := UnmarshalFieldErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnmarshalFieldError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.UnmarshalFieldError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnmarshalFieldError", tb)
}

// ============================================================
//
// # UnmarshalTypeError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.UnmarshalTypeError
// Lua 类型: UnmarshalTypeError
// Metatable 名称: json.UnmarshalTypeError
// LuaValueToUnmarshalTypeError 将 Lua 值转换为 Go *json.UnmarshalTypeError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.UnmarshalTypeError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnmarshalTypeError(L *lua.LState, lv lua.LValue) *json.UnmarshalTypeError {
	return converter.LuaValueToGoGeneric[*json.UnmarshalTypeError](L, lv)
}

// UnmarshalTypeErrorToLuaValue 将 Go *json.UnmarshalTypeError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalTypeErrorToLuaValue(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnmarshalTypeError_Field_getter 获取 UnmarshalTypeError.Field 字段值
// Lua 用法: local value = obj.Field
func lua_UnmarshalTypeError_Field_getter(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	var Field = lua.LString(obj.Field)
	return Field
}

// lua_UnmarshalTypeError_Field_setter 设置 UnmarshalTypeError.Field 字段值
// Lua 用法: obj.Field = value
func lua_UnmarshalTypeError_Field_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Field = (string)(lua.LVAsString(L.Get(index)))
	obj.Field = Field
	return 0
}

// lua_UnmarshalTypeError_Offset_getter 获取 UnmarshalTypeError.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_UnmarshalTypeError_Offset_getter(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	var Offset = lua.LNumber(obj.Offset)
	return Offset
}

// lua_UnmarshalTypeError_Offset_setter 设置 UnmarshalTypeError.Offset 字段值
// Lua 用法: obj.Offset = value
func lua_UnmarshalTypeError_Offset_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Offset = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.Offset = Offset
	return 0
}

// lua_UnmarshalTypeError_Struct_getter 获取 UnmarshalTypeError.Struct 字段值
// Lua 用法: local value = obj.Struct
func lua_UnmarshalTypeError_Struct_getter(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	var Struct = lua.LString(obj.Struct)
	return Struct
}

// lua_UnmarshalTypeError_Struct_setter 设置 UnmarshalTypeError.Struct 字段值
// Lua 用法: obj.Struct = value
func lua_UnmarshalTypeError_Struct_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Struct = (string)(lua.LVAsString(L.Get(index)))
	obj.Struct = Struct
	return 0
}

// lua_UnmarshalTypeError_Type_getter 获取 UnmarshalTypeError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_UnmarshalTypeError_Type_getter(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_UnmarshalTypeError_Type_setter 设置 UnmarshalTypeError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnmarshalTypeError_Type_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Type = converter.LuaValueToGoGeneric[reflect.Type](L, L.Get(index))
	obj.Type = Type
	return 0
}

// lua_UnmarshalTypeError_Value_getter 获取 UnmarshalTypeError.Value 字段值
// Lua 用法: local value = obj.Value
func lua_UnmarshalTypeError_Value_getter(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	var Value = lua.LString(obj.Value)
	return Value
}

// lua_UnmarshalTypeError_Value_setter 设置 UnmarshalTypeError.Value 字段值
// Lua 用法: obj.Value = value
func lua_UnmarshalTypeError_Value_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

func lua_UnmarshalTypeError_Error(L *lua.LState) int {
	if obj := LuaValueToUnmarshalTypeError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerUnmarshalTypeError 注册 UnmarshalTypeError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnmarshalTypeError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.UnmarshalTypeError](L)
	L.SetField(mt, "__metatable", lua.LString("json.UnmarshalTypeError"))
	getter := map[string]func(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue{
		"Field":  lua_UnmarshalTypeError_Field_getter,
		"Offset": lua_UnmarshalTypeError_Offset_getter,
		"Struct": lua_UnmarshalTypeError_Struct_getter,
		"Type":   lua_UnmarshalTypeError_Type_getter,
		"Value":  lua_UnmarshalTypeError_Value_getter,
		"Error": func(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
			return L.NewFunction(lua_UnmarshalTypeError_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnmarshalTypeError)))

	setter := map[string]func(L *lua.LState, obj *json.UnmarshalTypeError, idx int) int{
		"Field":  lua_UnmarshalTypeError_Field_setter,
		"Offset": lua_UnmarshalTypeError_Offset_setter,
		"Struct": lua_UnmarshalTypeError_Struct_setter,
		"Type":   lua_UnmarshalTypeError_Type_setter,
		"Value":  lua_UnmarshalTypeError_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnmarshalTypeError)))

	// 注册构造方法
	creatorFunc := func() *json.UnmarshalTypeError { return new(json.UnmarshalTypeError) }
	convertFunc := UnmarshalTypeErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnmarshalTypeError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.UnmarshalTypeError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnmarshalTypeError", tb)
}

// ============================================================
//
// # Unmarshaler - Lua 类型绑定
//
// ============================================================

// Go 类型: json.Unmarshaler
// Lua 类型: Unmarshaler
// Metatable 名称: json.Unmarshaler
// LuaValueToUnmarshaler 将 Lua 值转换为 Go json.Unmarshaler 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - json.Unmarshaler: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnmarshaler(L *lua.LState, lv lua.LValue) json.Unmarshaler {
	return converter.LuaValueToGoGeneric[json.Unmarshaler](L, lv)
}

// UnmarshalerToLuaValue 将 Go json.Unmarshaler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalerToLuaValue(L *lua.LState, obj json.Unmarshaler) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Unmarshaler_UnmarshalJSON(L *lua.LState) int {
	if obj := LuaValueToUnmarshaler(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalJSON(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalJSON'")
	return 0
}

// registerUnmarshaler 注册 Unmarshaler 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnmarshaler(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[json.Unmarshaler](L)
	L.SetField(mt, "__metatable", lua.LString("json.Unmarshaler"))
	getter := map[string]func(L *lua.LState, obj json.Unmarshaler) lua.LValue{
		"UnmarshalJSON": func(L *lua.LState, obj json.Unmarshaler) lua.LValue {
			return L.NewFunction(lua_Unmarshaler_UnmarshalJSON)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnmarshaler)))

	setter := map[string]func(L *lua.LState, obj json.Unmarshaler, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnmarshaler)))

	// 注册构造方法
	creatorFunc := func() json.Unmarshaler { return nil }
	convertFunc := UnmarshalerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Unmarshaler"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[json.Unmarshaler](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Unmarshaler", tb)
}

// ============================================================
//
// # UnsupportedTypeError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.UnsupportedTypeError
// Lua 类型: UnsupportedTypeError
// Metatable 名称: json.UnsupportedTypeError
// LuaValueToUnsupportedTypeError 将 Lua 值转换为 Go *json.UnsupportedTypeError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.UnsupportedTypeError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnsupportedTypeError(L *lua.LState, lv lua.LValue) *json.UnsupportedTypeError {
	return converter.LuaValueToGoGeneric[*json.UnsupportedTypeError](L, lv)
}

// UnsupportedTypeErrorToLuaValue 将 Go *json.UnsupportedTypeError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnsupportedTypeErrorToLuaValue(L *lua.LState, obj *json.UnsupportedTypeError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnsupportedTypeError_Type_getter 获取 UnsupportedTypeError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_UnsupportedTypeError_Type_getter(L *lua.LState, obj *json.UnsupportedTypeError) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_UnsupportedTypeError_Type_setter 设置 UnsupportedTypeError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnsupportedTypeError_Type_setter(L *lua.LState, obj *json.UnsupportedTypeError, index int) int {
	var Type = converter.LuaValueToGoGeneric[reflect.Type](L, L.Get(index))
	obj.Type = Type
	return 0
}

func lua_UnsupportedTypeError_Error(L *lua.LState) int {
	if obj := LuaValueToUnsupportedTypeError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerUnsupportedTypeError 注册 UnsupportedTypeError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnsupportedTypeError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.UnsupportedTypeError](L)
	L.SetField(mt, "__metatable", lua.LString("json.UnsupportedTypeError"))
	getter := map[string]func(L *lua.LState, obj *json.UnsupportedTypeError) lua.LValue{
		"Type": lua_UnsupportedTypeError_Type_getter,
		"Error": func(L *lua.LState, obj *json.UnsupportedTypeError) lua.LValue {
			return L.NewFunction(lua_UnsupportedTypeError_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnsupportedTypeError)))

	setter := map[string]func(L *lua.LState, obj *json.UnsupportedTypeError, idx int) int{
		"Type": lua_UnsupportedTypeError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnsupportedTypeError)))

	// 注册构造方法
	creatorFunc := func() *json.UnsupportedTypeError { return new(json.UnsupportedTypeError) }
	convertFunc := UnsupportedTypeErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnsupportedTypeError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.UnsupportedTypeError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnsupportedTypeError", tb)
}

// ============================================================
//
// # UnsupportedValueError - Lua 类型绑定
//
// ============================================================

// Go 类型: *json.UnsupportedValueError
// Lua 类型: UnsupportedValueError
// Metatable 名称: json.UnsupportedValueError
// LuaValueToUnsupportedValueError 将 Lua 值转换为 Go *json.UnsupportedValueError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.UnsupportedValueError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnsupportedValueError(L *lua.LState, lv lua.LValue) *json.UnsupportedValueError {
	return converter.LuaValueToGoGeneric[*json.UnsupportedValueError](L, lv)
}

// UnsupportedValueErrorToLuaValue 将 Go *json.UnsupportedValueError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnsupportedValueErrorToLuaValue(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnsupportedValueError_Str_getter 获取 UnsupportedValueError.Str 字段值
// Lua 用法: local value = obj.Str
func lua_UnsupportedValueError_Str_getter(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue {
	var Str = lua.LString(obj.Str)
	return Str
}

// lua_UnsupportedValueError_Str_setter 设置 UnsupportedValueError.Str 字段值
// Lua 用法: obj.Str = value
func lua_UnsupportedValueError_Str_setter(L *lua.LState, obj *json.UnsupportedValueError, index int) int {
	var Str = (string)(lua.LVAsString(L.Get(index)))
	obj.Str = Str
	return 0
}

// lua_UnsupportedValueError_Value_getter 获取 UnsupportedValueError.Value 字段值
// Lua 用法: local value = obj.Value
func lua_UnsupportedValueError_Value_getter(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue {
	var Value = converter.GoGenericToLuaValue(L, &obj.Value)
	return Value
}

// lua_UnsupportedValueError_Value_setter 设置 UnsupportedValueError.Value 字段值
// Lua 用法: obj.Value = value
func lua_UnsupportedValueError_Value_setter(L *lua.LState, obj *json.UnsupportedValueError, index int) int {
	var Value reflect.Value
	if value := converter.LuaValueToGoGeneric[*reflect.Value](L, L.Get(index)); value != nil {
		Value = *value
	}
	obj.Value = Value
	return 0
}

func lua_UnsupportedValueError_Error(L *lua.LState) int {
	if obj := LuaValueToUnsupportedValueError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerUnsupportedValueError 注册 UnsupportedValueError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnsupportedValueError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*json.UnsupportedValueError](L)
	L.SetField(mt, "__metatable", lua.LString("json.UnsupportedValueError"))
	getter := map[string]func(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue{
		"Str":   lua_UnsupportedValueError_Str_getter,
		"Value": lua_UnsupportedValueError_Value_getter,
		"Error": func(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue {
			return L.NewFunction(lua_UnsupportedValueError_Error)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnsupportedValueError)))

	setter := map[string]func(L *lua.LState, obj *json.UnsupportedValueError, idx int) int{
		"Str":   lua_UnsupportedValueError_Str_setter,
		"Value": lua_UnsupportedValueError_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnsupportedValueError)))

	// 注册构造方法
	creatorFunc := func() *json.UnsupportedValueError { return new(json.UnsupportedValueError) }
	convertFunc := UnsupportedValueErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnsupportedValueError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*json.UnsupportedValueError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnsupportedValueError", tb)
}

func lua_Compact(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := json.Compact(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_HTMLEscape(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	json.HTMLEscape(arg1, arg2)

	return 0
}

func lua_Indent(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	result1 := json.Indent(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Marshal(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))

	result1, result2 := json.Marshal(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_MarshalIndent(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1, result2 := json.MarshalIndent(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewDecoder(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(1))

	result1 := json.NewDecoder(arg1)

	var lresult1 = DecoderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewEncoder(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))

	result1 := json.NewEncoder(arg1)

	var lresult1 = EncoderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Unmarshal(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := json.Unmarshal(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Valid(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := json.Valid(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("json") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Compact", L.NewFunction(lua_Compact))
	tb.RawSetString("HTMLEscape", L.NewFunction(lua_HTMLEscape))
	tb.RawSetString("Indent", L.NewFunction(lua_Indent))
	tb.RawSetString("Marshal", L.NewFunction(lua_Marshal))
	tb.RawSetString("MarshalIndent", L.NewFunction(lua_MarshalIndent))
	tb.RawSetString("NewDecoder", L.NewFunction(lua_NewDecoder))
	tb.RawSetString("NewEncoder", L.NewFunction(lua_NewEncoder))
	tb.RawSetString("Unmarshal", L.NewFunction(lua_Unmarshal))
	tb.RawSetString("Valid", L.NewFunction(lua_Valid))

	// 注册所有类型
	registerDecoder(L, tb)
	registerDelim(L, tb)
	registerEncoder(L, tb)
	registerInvalidUTF8Error(L, tb)
	registerInvalidUnmarshalError(L, tb)
	registerMarshaler(L, tb)
	registerMarshalerError(L, tb)
	registerNumber(L, tb)
	registerRawMessage(L, tb)
	registerSyntaxError(L, tb)
	registerToken(L, tb)
	registerUnmarshalFieldError(L, tb)
	registerUnmarshalTypeError(L, tb)
	registerUnmarshaler(L, tb)
	registerUnsupportedTypeError(L, tb)
	registerUnsupportedValueError(L, tb)

	L.Push(tb)
	return 1
}

// Preload 注册模块到 Lua 的 package.preload 表
// 使用方式:
//
//	L := lua.NewState()
//	defer L.Close()
//	Preload(L)
//	if err := L.DoFile("script.lua"); err != nil {
//	    panic(err)
//	}
//
// Lua 脚本中:
//
//	local mypkg = require("json")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
