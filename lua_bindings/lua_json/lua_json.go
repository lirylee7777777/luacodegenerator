package lua_json

import (
	"bytes"
	"encoding/json"
	"io"
	"luacodegenerator/pkg/converter"
	"reflect"

	lua "github.com/yuin/gopher-lua"
)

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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.Decoder)
	if !ok {
		L.ArgError(1, "is not '*json.Decoder'")
		return nil
	}
	return obj
}

// DecoderToLuaValue 将 Go *json.Decoder 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DecoderToLuaValue(L *lua.LState, obj *json.Decoder) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Decoder")
}

func lua_Decoder_UseNumber(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		obj.UseNumber()

		return 0
	}
	L.ArgError(1, "does not 'UseNumber'")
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

func lua_Decoder_Buffered(L *lua.LState) int {
	if obj := LuaValueToDecoder(L, L.Get(1)); obj != nil {

		result1 := obj.Buffered()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Buffered'")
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

// registerDecoder 注册 Decoder 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDecoder(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("json.Decoder")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDecoder(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "UseNumber":
				L.Push(L.NewFunction(lua_Decoder_UseNumber))
				return 1
			case "DisallowUnknownFields":
				L.Push(L.NewFunction(lua_Decoder_DisallowUnknownFields))
				return 1
			case "Decode":
				L.Push(L.NewFunction(lua_Decoder_Decode))
				return 1
			case "Buffered":
				L.Push(L.NewFunction(lua_Decoder_Buffered))
				return 1
			case "Token":
				L.Push(L.NewFunction(lua_Decoder_Token))
				return 1
			case "More":
				L.Push(L.NewFunction(lua_Decoder_More))
				return 1
			case "InputOffset":
				L.Push(L.NewFunction(lua_Decoder_InputOffset))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDecoder(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.Decoder { return new(json.Decoder) }
	convertFunc := DecoderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Decoder"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.Delim)
	if !ok {
		L.ArgError(1, "is not '*json.Delim'")
		return nil
	}
	return obj
}

// DelimToLuaValue 将 Go *json.Delim 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DelimToLuaValue(L *lua.LState, obj *json.Delim) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Delim")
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
	mt := L.NewTypeMetatable("json.Delim")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDelim(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Delim_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDelim(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.Delim { return new(json.Delim) }
	convertFunc := DelimToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Delim"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.Encoder)
	if !ok {
		L.ArgError(1, "is not '*json.Encoder'")
		return nil
	}
	return obj
}

// EncoderToLuaValue 将 Go *json.Encoder 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func EncoderToLuaValue(L *lua.LState, obj *json.Encoder) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Encoder")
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

func lua_Encoder_SetEscapeHTML(L *lua.LState) int {
	if obj := LuaValueToEncoder(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetEscapeHTML(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetEscapeHTML'")
	return 0
}

// registerEncoder 注册 Encoder 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerEncoder(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("json.Encoder")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToEncoder(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Encode":
				L.Push(L.NewFunction(lua_Encoder_Encode))
				return 1
			case "SetIndent":
				L.Push(L.NewFunction(lua_Encoder_SetIndent))
				return 1
			case "SetEscapeHTML":
				L.Push(L.NewFunction(lua_Encoder_SetEscapeHTML))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToEncoder(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.Encoder { return new(json.Encoder) }
	convertFunc := EncoderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Encoder"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.InvalidUTF8Error)
	if !ok {
		L.ArgError(1, "is not '*json.InvalidUTF8Error'")
		return nil
	}
	return obj
}

// InvalidUTF8ErrorToLuaValue 将 Go *json.InvalidUTF8Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidUTF8ErrorToLuaValue(L *lua.LState, obj *json.InvalidUTF8Error) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.InvalidUTF8Error")
}

// lua_InvalidUTF8Error_S_getter 获取 InvalidUTF8Error.S 字段值
// Lua 用法: local value = obj.S
func lua_InvalidUTF8Error_S_getter(L *lua.LState, obj *json.InvalidUTF8Error) int {
	var S = lua.LString(obj.S)
	L.Push(S)
	return 1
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
	mt := L.NewTypeMetatable("json.InvalidUTF8Error")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidUTF8Error(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_InvalidUTF8Error_Error))
				return 1
			case "S":
				return lua_InvalidUTF8Error_S_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidUTF8Error(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "S":
				return lua_InvalidUTF8Error_S_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.InvalidUTF8Error { return new(json.InvalidUTF8Error) }
	convertFunc := InvalidUTF8ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidUTF8Error"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.InvalidUnmarshalError)
	if !ok {
		L.ArgError(1, "is not '*json.InvalidUnmarshalError'")
		return nil
	}
	return obj
}

// InvalidUnmarshalErrorToLuaValue 将 Go *json.InvalidUnmarshalError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidUnmarshalErrorToLuaValue(L *lua.LState, obj *json.InvalidUnmarshalError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.InvalidUnmarshalError")
}

// lua_InvalidUnmarshalError_Type_getter 获取 InvalidUnmarshalError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_InvalidUnmarshalError_Type_getter(L *lua.LState, obj *json.InvalidUnmarshalError) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_InvalidUnmarshalError_Type_setter 设置 InvalidUnmarshalError.Type 字段值
// Lua 用法: obj.Type = value
func lua_InvalidUnmarshalError_Type_setter(L *lua.LState, obj *json.InvalidUnmarshalError, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(reflect.Type)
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
	mt := L.NewTypeMetatable("json.InvalidUnmarshalError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidUnmarshalError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_InvalidUnmarshalError_Error))
				return 1
			case "Type":
				return lua_InvalidUnmarshalError_Type_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidUnmarshalError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Type":
				return lua_InvalidUnmarshalError_Type_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.InvalidUnmarshalError { return new(json.InvalidUnmarshalError) }
	convertFunc := InvalidUnmarshalErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidUnmarshalError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(json.Marshaler)
	if !ok {
		L.ArgError(1, "is not 'json.Marshaler'")
		return nil
	}
	return obj
}

// MarshalerToLuaValue 将 Go json.Marshaler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MarshalerToLuaValue(L *lua.LState, obj json.Marshaler) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Marshaler")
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
	mt := L.NewTypeMetatable("json.Marshaler")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMarshaler(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MarshalJSON":
				L.Push(L.NewFunction(lua_Marshaler_MarshalJSON))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMarshaler(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() json.Marshaler { return nil }
	convertFunc := MarshalerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Marshaler"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.MarshalerError)
	if !ok {
		L.ArgError(1, "is not '*json.MarshalerError'")
		return nil
	}
	return obj
}

// MarshalerErrorToLuaValue 将 Go *json.MarshalerError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MarshalerErrorToLuaValue(L *lua.LState, obj *json.MarshalerError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.MarshalerError")
}

// lua_MarshalerError_Type_getter 获取 MarshalerError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_MarshalerError_Type_getter(L *lua.LState, obj *json.MarshalerError) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_MarshalerError_Type_setter 设置 MarshalerError.Type 字段值
// Lua 用法: obj.Type = value
func lua_MarshalerError_Type_setter(L *lua.LState, obj *json.MarshalerError, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(reflect.Type)
	obj.Type = Type
	return 0
}

// lua_MarshalerError_Err_getter 获取 MarshalerError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_MarshalerError_Err_getter(L *lua.LState, obj *json.MarshalerError) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_MarshalerError_Err_setter 设置 MarshalerError.Err 字段值
// Lua 用法: obj.Err = value
func lua_MarshalerError_Err_setter(L *lua.LState, obj *json.MarshalerError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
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
	mt := L.NewTypeMetatable("json.MarshalerError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMarshalerError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_MarshalerError_Error))
				return 1
			case "Unwrap":
				L.Push(L.NewFunction(lua_MarshalerError_Unwrap))
				return 1
			case "Type":
				return lua_MarshalerError_Type_getter(L, obj)
			case "Err":
				return lua_MarshalerError_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMarshalerError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Type":
				return lua_MarshalerError_Type_setter(L, obj, 3)
			case "Err":
				return lua_MarshalerError_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.MarshalerError { return new(json.MarshalerError) }
	convertFunc := MarshalerErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MarshalerError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.Number)
	if !ok {
		L.ArgError(1, "is not '*json.Number'")
		return nil
	}
	return obj
}

// NumberToLuaValue 将 Go *json.Number 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NumberToLuaValue(L *lua.LState, obj *json.Number) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Number")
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

// registerNumber 注册 Number 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNumber(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("json.Number")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToNumber(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Number_String))
				return 1
			case "Float64":
				L.Push(L.NewFunction(lua_Number_Float64))
				return 1
			case "Int64":
				L.Push(L.NewFunction(lua_Number_Int64))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToNumber(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.Number { return new(json.Number) }
	convertFunc := NumberToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Number"))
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

// Go 类型: *json.RawMessage
// Lua 类型: RawMessage
// Metatable 名称: json.RawMessage
// LuaValueToRawMessage 将 Lua 值转换为 Go *json.RawMessage 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *json.RawMessage: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRawMessage(L *lua.LState, lv lua.LValue) *json.RawMessage {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.RawMessage)
	if !ok {
		L.ArgError(1, "is not '*json.RawMessage'")
		return nil
	}
	return obj
}

// RawMessageToLuaValue 将 Go *json.RawMessage 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RawMessageToLuaValue(L *lua.LState, obj *json.RawMessage) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.RawMessage")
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
	mt := L.NewTypeMetatable("json.RawMessage")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRawMessage(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MarshalJSON":
				L.Push(L.NewFunction(lua_RawMessage_MarshalJSON))
				return 1
			case "UnmarshalJSON":
				L.Push(L.NewFunction(lua_RawMessage_UnmarshalJSON))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRawMessage(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.RawMessage { return new(json.RawMessage) }
	convertFunc := RawMessageToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RawMessage"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.SyntaxError)
	if !ok {
		L.ArgError(1, "is not '*json.SyntaxError'")
		return nil
	}
	return obj
}

// SyntaxErrorToLuaValue 将 Go *json.SyntaxError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SyntaxErrorToLuaValue(L *lua.LState, obj *json.SyntaxError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.SyntaxError")
}

// lua_SyntaxError_Offset_getter 获取 SyntaxError.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_SyntaxError_Offset_getter(L *lua.LState, obj *json.SyntaxError) int {
	var Offset = lua.LNumber(obj.Offset)
	L.Push(Offset)
	return 1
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
	mt := L.NewTypeMetatable("json.SyntaxError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSyntaxError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_SyntaxError_Error))
				return 1
			case "Offset":
				return lua_SyntaxError_Offset_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSyntaxError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Offset":
				return lua_SyntaxError_Offset_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.SyntaxError { return new(json.SyntaxError) }
	convertFunc := SyntaxErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SyntaxError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(json.Token)
	if !ok {
		L.ArgError(1, "is not 'json.Token'")
		return nil
	}
	return obj
}

// TokenToLuaValue 将 Go json.Token 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TokenToLuaValue(L *lua.LState, obj json.Token) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Token")
} // registerToken 注册 Token 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerToken(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("json.Token")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToToken(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToToken(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() json.Token { return nil }
	convertFunc := TokenToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Token"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.UnmarshalFieldError)
	if !ok {
		L.ArgError(1, "is not '*json.UnmarshalFieldError'")
		return nil
	}
	return obj
}

// UnmarshalFieldErrorToLuaValue 将 Go *json.UnmarshalFieldError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalFieldErrorToLuaValue(L *lua.LState, obj *json.UnmarshalFieldError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.UnmarshalFieldError")
}

// lua_UnmarshalFieldError_Key_getter 获取 UnmarshalFieldError.Key 字段值
// Lua 用法: local value = obj.Key
func lua_UnmarshalFieldError_Key_getter(L *lua.LState, obj *json.UnmarshalFieldError) int {
	var Key = lua.LString(obj.Key)
	L.Push(Key)
	return 1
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
func lua_UnmarshalFieldError_Type_getter(L *lua.LState, obj *json.UnmarshalFieldError) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_UnmarshalFieldError_Type_setter 设置 UnmarshalFieldError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnmarshalFieldError_Type_setter(L *lua.LState, obj *json.UnmarshalFieldError, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(reflect.Type)
	obj.Type = Type
	return 0
}

// lua_UnmarshalFieldError_Field_getter 获取 UnmarshalFieldError.Field 字段值
// Lua 用法: local value = obj.Field
func lua_UnmarshalFieldError_Field_getter(L *lua.LState, obj *json.UnmarshalFieldError) int {
	var Field = converter.GoAnyToLuaValue(L, &obj.Field)
	L.Push(Field)
	return 1
}

// lua_UnmarshalFieldError_Field_setter 设置 UnmarshalFieldError.Field 字段值
// Lua 用法: obj.Field = value
func lua_UnmarshalFieldError_Field_setter(L *lua.LState, obj *json.UnmarshalFieldError, index int) int {
	var Field reflect.StructField
	if value := converter.LuaValueToGoAny(L, L.Get(index)).(*reflect.StructField); value != nil {
		Field = *value
	}
	obj.Field = Field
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
	mt := L.NewTypeMetatable("json.UnmarshalFieldError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshalFieldError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_UnmarshalFieldError_Error))
				return 1
			case "Key":
				return lua_UnmarshalFieldError_Key_getter(L, obj)
			case "Type":
				return lua_UnmarshalFieldError_Type_getter(L, obj)
			case "Field":
				return lua_UnmarshalFieldError_Field_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshalFieldError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Key":
				return lua_UnmarshalFieldError_Key_setter(L, obj, 3)
			case "Type":
				return lua_UnmarshalFieldError_Type_setter(L, obj, 3)
			case "Field":
				return lua_UnmarshalFieldError_Field_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.UnmarshalFieldError { return new(json.UnmarshalFieldError) }
	convertFunc := UnmarshalFieldErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnmarshalFieldError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.UnmarshalTypeError)
	if !ok {
		L.ArgError(1, "is not '*json.UnmarshalTypeError'")
		return nil
	}
	return obj
}

// UnmarshalTypeErrorToLuaValue 将 Go *json.UnmarshalTypeError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalTypeErrorToLuaValue(L *lua.LState, obj *json.UnmarshalTypeError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.UnmarshalTypeError")
}

// lua_UnmarshalTypeError_Value_getter 获取 UnmarshalTypeError.Value 字段值
// Lua 用法: local value = obj.Value
func lua_UnmarshalTypeError_Value_getter(L *lua.LState, obj *json.UnmarshalTypeError) int {
	var Value = lua.LString(obj.Value)
	L.Push(Value)
	return 1
}

// lua_UnmarshalTypeError_Value_setter 设置 UnmarshalTypeError.Value 字段值
// Lua 用法: obj.Value = value
func lua_UnmarshalTypeError_Value_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

// lua_UnmarshalTypeError_Type_getter 获取 UnmarshalTypeError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_UnmarshalTypeError_Type_getter(L *lua.LState, obj *json.UnmarshalTypeError) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_UnmarshalTypeError_Type_setter 设置 UnmarshalTypeError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnmarshalTypeError_Type_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(reflect.Type)
	obj.Type = Type
	return 0
}

// lua_UnmarshalTypeError_Offset_getter 获取 UnmarshalTypeError.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_UnmarshalTypeError_Offset_getter(L *lua.LState, obj *json.UnmarshalTypeError) int {
	var Offset = lua.LNumber(obj.Offset)
	L.Push(Offset)
	return 1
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
func lua_UnmarshalTypeError_Struct_getter(L *lua.LState, obj *json.UnmarshalTypeError) int {
	var Struct = lua.LString(obj.Struct)
	L.Push(Struct)
	return 1
}

// lua_UnmarshalTypeError_Struct_setter 设置 UnmarshalTypeError.Struct 字段值
// Lua 用法: obj.Struct = value
func lua_UnmarshalTypeError_Struct_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Struct = (string)(lua.LVAsString(L.Get(index)))
	obj.Struct = Struct
	return 0
}

// lua_UnmarshalTypeError_Field_getter 获取 UnmarshalTypeError.Field 字段值
// Lua 用法: local value = obj.Field
func lua_UnmarshalTypeError_Field_getter(L *lua.LState, obj *json.UnmarshalTypeError) int {
	var Field = lua.LString(obj.Field)
	L.Push(Field)
	return 1
}

// lua_UnmarshalTypeError_Field_setter 设置 UnmarshalTypeError.Field 字段值
// Lua 用法: obj.Field = value
func lua_UnmarshalTypeError_Field_setter(L *lua.LState, obj *json.UnmarshalTypeError, index int) int {
	var Field = (string)(lua.LVAsString(L.Get(index)))
	obj.Field = Field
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
	mt := L.NewTypeMetatable("json.UnmarshalTypeError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshalTypeError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_UnmarshalTypeError_Error))
				return 1
			case "Value":
				return lua_UnmarshalTypeError_Value_getter(L, obj)
			case "Type":
				return lua_UnmarshalTypeError_Type_getter(L, obj)
			case "Offset":
				return lua_UnmarshalTypeError_Offset_getter(L, obj)
			case "Struct":
				return lua_UnmarshalTypeError_Struct_getter(L, obj)
			case "Field":
				return lua_UnmarshalTypeError_Field_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshalTypeError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Value":
				return lua_UnmarshalTypeError_Value_setter(L, obj, 3)
			case "Type":
				return lua_UnmarshalTypeError_Type_setter(L, obj, 3)
			case "Offset":
				return lua_UnmarshalTypeError_Offset_setter(L, obj, 3)
			case "Struct":
				return lua_UnmarshalTypeError_Struct_setter(L, obj, 3)
			case "Field":
				return lua_UnmarshalTypeError_Field_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.UnmarshalTypeError { return new(json.UnmarshalTypeError) }
	convertFunc := UnmarshalTypeErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnmarshalTypeError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(json.Unmarshaler)
	if !ok {
		L.ArgError(1, "is not 'json.Unmarshaler'")
		return nil
	}
	return obj
}

// UnmarshalerToLuaValue 将 Go json.Unmarshaler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnmarshalerToLuaValue(L *lua.LState, obj json.Unmarshaler) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.Unmarshaler")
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
	mt := L.NewTypeMetatable("json.Unmarshaler")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshaler(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "UnmarshalJSON":
				L.Push(L.NewFunction(lua_Unmarshaler_UnmarshalJSON))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnmarshaler(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() json.Unmarshaler { return nil }
	convertFunc := UnmarshalerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Unmarshaler"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.UnsupportedTypeError)
	if !ok {
		L.ArgError(1, "is not '*json.UnsupportedTypeError'")
		return nil
	}
	return obj
}

// UnsupportedTypeErrorToLuaValue 将 Go *json.UnsupportedTypeError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnsupportedTypeErrorToLuaValue(L *lua.LState, obj *json.UnsupportedTypeError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.UnsupportedTypeError")
}

// lua_UnsupportedTypeError_Type_getter 获取 UnsupportedTypeError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_UnsupportedTypeError_Type_getter(L *lua.LState, obj *json.UnsupportedTypeError) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_UnsupportedTypeError_Type_setter 设置 UnsupportedTypeError.Type 字段值
// Lua 用法: obj.Type = value
func lua_UnsupportedTypeError_Type_setter(L *lua.LState, obj *json.UnsupportedTypeError, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(reflect.Type)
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
	mt := L.NewTypeMetatable("json.UnsupportedTypeError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnsupportedTypeError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_UnsupportedTypeError_Error))
				return 1
			case "Type":
				return lua_UnsupportedTypeError_Type_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnsupportedTypeError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Type":
				return lua_UnsupportedTypeError_Type_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.UnsupportedTypeError { return new(json.UnsupportedTypeError) }
	convertFunc := UnsupportedTypeErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnsupportedTypeError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*json.UnsupportedValueError)
	if !ok {
		L.ArgError(1, "is not '*json.UnsupportedValueError'")
		return nil
	}
	return obj
}

// UnsupportedValueErrorToLuaValue 将 Go *json.UnsupportedValueError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnsupportedValueErrorToLuaValue(L *lua.LState, obj *json.UnsupportedValueError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "json.UnsupportedValueError")
}

// lua_UnsupportedValueError_Value_getter 获取 UnsupportedValueError.Value 字段值
// Lua 用法: local value = obj.Value
func lua_UnsupportedValueError_Value_getter(L *lua.LState, obj *json.UnsupportedValueError) int {
	var Value = converter.GoAnyToLuaValue(L, &obj.Value)
	L.Push(Value)
	return 1
}

// lua_UnsupportedValueError_Value_setter 设置 UnsupportedValueError.Value 字段值
// Lua 用法: obj.Value = value
func lua_UnsupportedValueError_Value_setter(L *lua.LState, obj *json.UnsupportedValueError, index int) int {
	var Value reflect.Value
	if value := converter.LuaValueToGoAny(L, L.Get(index)).(*reflect.Value); value != nil {
		Value = *value
	}
	obj.Value = Value
	return 0
}

// lua_UnsupportedValueError_Str_getter 获取 UnsupportedValueError.Str 字段值
// Lua 用法: local value = obj.Str
func lua_UnsupportedValueError_Str_getter(L *lua.LState, obj *json.UnsupportedValueError) int {
	var Str = lua.LString(obj.Str)
	L.Push(Str)
	return 1
}

// lua_UnsupportedValueError_Str_setter 设置 UnsupportedValueError.Str 字段值
// Lua 用法: obj.Str = value
func lua_UnsupportedValueError_Str_setter(L *lua.LState, obj *json.UnsupportedValueError, index int) int {
	var Str = (string)(lua.LVAsString(L.Get(index)))
	obj.Str = Str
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
	mt := L.NewTypeMetatable("json.UnsupportedValueError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnsupportedValueError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_UnsupportedValueError_Error))
				return 1
			case "Value":
				return lua_UnsupportedValueError_Value_getter(L, obj)
			case "Str":
				return lua_UnsupportedValueError_Str_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUnsupportedValueError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Value":
				return lua_UnsupportedValueError_Value_setter(L, obj, 3)
			case "Str":
				return lua_UnsupportedValueError_Str_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *json.UnsupportedValueError { return new(json.UnsupportedValueError) }
	convertFunc := UnsupportedValueErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnsupportedValueError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnsupportedValueError", tb)
}

func lua_Compact(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bytes.Buffer)
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := json.Compact(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_HTMLEscape(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bytes.Buffer)
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	json.HTMLEscape(arg1, arg2)

	return 0
}

func lua_Indent(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bytes.Buffer)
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Reader)

	result1 := json.NewDecoder(arg1)

	var lresult1 = DecoderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewEncoder(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)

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
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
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
