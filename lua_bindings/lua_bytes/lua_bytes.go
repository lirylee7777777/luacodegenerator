package lua_bytes

import (
	"bytes"
	"io"
	"luacodegenerator/pkg/converter"
	"unicode"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "bytes"

// ============================================================
//
// # Buffer - Lua 类型绑定
//
// ============================================================

// Go 类型: *bytes.Buffer
// Lua 类型: Buffer
// Metatable 名称: bytes.Buffer
// LuaValueToBuffer 将 Lua 值转换为 Go *bytes.Buffer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *bytes.Buffer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBuffer(L *lua.LState, lv lua.LValue) *bytes.Buffer {
	return converter.LuaValueToGoGeneric[*bytes.Buffer](L, lv)
}

// BufferToLuaValue 将 Go *bytes.Buffer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BufferToLuaValue(L *lua.LState, obj *bytes.Buffer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Buffer_Available(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.Available()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Available'")
	return 0
}

func lua_Buffer_AvailableBuffer(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.AvailableBuffer()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AvailableBuffer'")
	return 0
}

func lua_Buffer_Bytes(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.Bytes()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bytes'")
	return 0
}

func lua_Buffer_Cap(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.Cap()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cap'")
	return 0
}

func lua_Buffer_Grow(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Grow(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Grow'")
	return 0
}

func lua_Buffer_Len(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Buffer_Next(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Next(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Next'")
	return 0
}

func lua_Buffer_Read(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Read(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Read'")
	return 0
}

func lua_Buffer_ReadByte(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ReadByte()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadByte'")
	return 0
}

func lua_Buffer_ReadBytes(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

		result1, result2 := obj.ReadBytes(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadBytes'")
	return 0
}

func lua_Buffer_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(2))

		result1, result2 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_Buffer_ReadRune(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.ReadRune()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadRune'")
	return 0
}

func lua_Buffer_ReadString(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

		result1, result2 := obj.ReadString(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadString'")
	return 0
}

func lua_Buffer_Reset(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		obj.Reset()

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Buffer_String(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Buffer_Truncate(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Truncate(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Truncate'")
	return 0
}

func lua_Buffer_UnreadByte(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadByte()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadByte'")
	return 0
}

func lua_Buffer_UnreadRune(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadRune()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadRune'")
	return 0
}

func lua_Buffer_Write(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Write(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_Buffer_WriteByte(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

		result1 := obj.WriteByte(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteByte'")
	return 0
}

func lua_Buffer_WriteRune(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.WriteRune(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteRune'")
	return 0
}

func lua_Buffer_WriteString(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.WriteString(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteString'")
	return 0
}

func lua_Buffer_WriteTo(L *lua.LState) int {
	if obj := LuaValueToBuffer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1, result2 := obj.WriteTo(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerBuffer 注册 Buffer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBuffer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*bytes.Buffer](L)
	L.SetField(mt, "__metatable", lua.LString("bytes.Buffer"))
	getter := map[string]func(L *lua.LState, obj *bytes.Buffer) lua.LValue{
		"Available":       func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Available) },
		"AvailableBuffer": func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_AvailableBuffer) },
		"Bytes":           func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Bytes) },
		"Cap":             func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Cap) },
		"Grow":            func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Grow) },
		"Len":             func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Len) },
		"Next":            func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Next) },
		"Read":            func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Read) },
		"ReadByte":        func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_ReadByte) },
		"ReadBytes":       func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_ReadBytes) },
		"ReadFrom":        func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_ReadFrom) },
		"ReadRune":        func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_ReadRune) },
		"ReadString":      func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_ReadString) },
		"Reset":           func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Reset) },
		"String":          func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_String) },
		"Truncate":        func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Truncate) },
		"UnreadByte":      func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_UnreadByte) },
		"UnreadRune":      func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_UnreadRune) },
		"Write":           func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_Write) },
		"WriteByte":       func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_WriteByte) },
		"WriteRune":       func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_WriteRune) },
		"WriteString":     func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_WriteString) },
		"WriteTo":         func(L *lua.LState, obj *bytes.Buffer) lua.LValue { return L.NewFunction(lua_Buffer_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBuffer)))

	setter := map[string]func(L *lua.LState, obj *bytes.Buffer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBuffer)))

	// 注册构造方法
	creatorFunc := func() *bytes.Buffer { return new(bytes.Buffer) }
	convertFunc := BufferToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Buffer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*bytes.Buffer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Buffer", tb)
}

// ============================================================
//
// # Reader - Lua 类型绑定
//
// ============================================================

// Go 类型: *bytes.Reader
// Lua 类型: Reader
// Metatable 名称: bytes.Reader
// LuaValueToReader 将 Lua 值转换为 Go *bytes.Reader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *bytes.Reader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReader(L *lua.LState, lv lua.LValue) *bytes.Reader {
	return converter.LuaValueToGoGeneric[*bytes.Reader](L, lv)
}

// ReaderToLuaValue 将 Go *bytes.Reader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderToLuaValue(L *lua.LState, obj *bytes.Reader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Reader_Len(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Reader_Read(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Read(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Read'")
	return 0
}

func lua_Reader_ReadAt(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.ReadAt(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadAt'")
	return 0
}

func lua_Reader_ReadByte(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ReadByte()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadByte'")
	return 0
}

func lua_Reader_ReadRune(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.ReadRune()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadRune'")
	return 0
}

func lua_Reader_Reset(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		obj.Reset(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Reader_Seek(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.Seek(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Seek'")
	return 0
}

func lua_Reader_Size(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_Reader_UnreadByte(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadByte()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadByte'")
	return 0
}

func lua_Reader_UnreadRune(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadRune()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadRune'")
	return 0
}

func lua_Reader_WriteTo(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1, result2 := obj.WriteTo(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerReader 注册 Reader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*bytes.Reader](L)
	L.SetField(mt, "__metatable", lua.LString("bytes.Reader"))
	getter := map[string]func(L *lua.LState, obj *bytes.Reader) lua.LValue{
		"Len":        func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_Len) },
		"Read":       func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_Read) },
		"ReadAt":     func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadAt) },
		"ReadByte":   func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadByte) },
		"ReadRune":   func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadRune) },
		"Reset":      func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_Reset) },
		"Seek":       func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_Seek) },
		"Size":       func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_Size) },
		"UnreadByte": func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_UnreadByte) },
		"UnreadRune": func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_UnreadRune) },
		"WriteTo":    func(L *lua.LState, obj *bytes.Reader) lua.LValue { return L.NewFunction(lua_Reader_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReader)))

	setter := map[string]func(L *lua.LState, obj *bytes.Reader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReader)))

	// 注册构造方法
	creatorFunc := func() *bytes.Reader { return new(bytes.Reader) }
	convertFunc := ReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Reader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*bytes.Reader](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Reader", tb)
}

func lua_Clone(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.Clone(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Compare(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Compare(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Contains(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Contains(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsAny(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.ContainsAny(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.ContainsFunc(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsRune(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := bytes.ContainsRune(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Count(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Count(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Cut(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2, result3 := bytes.Cut(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LString(result2)
	L.Push(lresult2)
	var lresult3 = lua.LBool(result3)
	L.Push(lresult3)
	return 3
}

func lua_CutPrefix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2 := bytes.CutPrefix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_CutSuffix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2 := bytes.CutSuffix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_Equal(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Equal(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_EqualFold(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.EqualFold(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Fields(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.Fields(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_FieldsFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.FieldsFunc(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_FieldsFuncSeq(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.FieldsFuncSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func([]byte) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 []byte) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoGenericToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_FieldsSeq(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.FieldsSeq(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func([]byte) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 []byte) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoGenericToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_HasPrefix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.HasPrefix(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_HasSuffix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.HasSuffix(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Index(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Index(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexAny(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.IndexAny(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexByte(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

	result1 := bytes.IndexByte(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.IndexFunc(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexRune(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := bytes.IndexRune(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Join(L *lua.LState) int {
	var arg1 = [][]byte{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = ([]byte)(lua.LVAsString(tb.RawGetInt(i)))
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Join(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndex(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.LastIndex(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexAny(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.LastIndexAny(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexByte(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

	result1 := bytes.LastIndexByte(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.LastIndexFunc(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Lines(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.Lines(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func([]byte) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 []byte) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoGenericToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_Map(L *lua.LState) int {
	var arg1 func(rune) rune
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg1 = func(a1 rune) rune {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (rune)(lua.LVAsNumber(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Map(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewBuffer(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.NewBuffer(arg1)

	var lresult1 = BufferToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewBufferString(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := bytes.NewBufferString(arg1)

	var lresult1 = BufferToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewReader(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.NewReader(arg1)

	var lresult1 = ReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Repeat(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := bytes.Repeat(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Replace(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = ([]byte)(lua.LVAsString(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))

	result1 := bytes.Replace(arg1, arg2, arg3, arg4)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ReplaceAll(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = ([]byte)(lua.LVAsString(L.Get(3)))

	result1 := bytes.ReplaceAll(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Runes(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.Runes(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LNumber(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_Split(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Split(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_SplitAfter(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.SplitAfter(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_SplitAfterN(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := bytes.SplitAfterN(arg1, arg2, arg3)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_SplitAfterSeq(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.SplitAfterSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func([]byte) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 []byte) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoGenericToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_SplitN(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := bytes.SplitN(arg1, arg2, arg3)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_SplitSeq(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.SplitSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func([]byte) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 []byte) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoGenericToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_Title(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.Title(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLower(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.ToLower(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLowerSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.ToLowerSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitle(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.ToTitle(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitleSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.ToTitleSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpper(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.ToUpper(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpperSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.ToUpperSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToValidUTF8(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.ToValidUTF8(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Trim(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.Trim(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.TrimFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimLeft(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.TrimLeft(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimLeftFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.TrimLeftFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimPrefix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.TrimPrefix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimRight(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := bytes.TrimRight(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimRightFunc(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := bytes.TrimRightFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimSpace(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := bytes.TrimSpace(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimSuffix(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1 := bytes.TrimSuffix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

// lua_ErrTooLarge_getter 获取 ErrTooLarge 字段值
// Lua 用法: local value = obj.ErrTooLarge
func lua_ErrTooLarge_getter(L *lua.LState) lua.LValue {
	var ErrTooLarge = converter.GoErrorToLuaValue(bytes.ErrTooLarge)
	return ErrTooLarge
}

// lua_ErrTooLarge_setter 设置 ErrTooLarge 字段值
// Lua 用法: obj.ErrTooLarge = value
func lua_ErrTooLarge_setter(L *lua.LState, index int) int {
	var ErrTooLarge = converter.LuaValueToGoError(L, L.Get(index))
	bytes.ErrTooLarge = ErrTooLarge
	return 0
}

// lua_MinRead_getter 获取常量 MinRead 的值
// Lua 用法: local value = mypkg.MinRead
// 注意: 常量只读，无 setter
func lua_MinRead_getter(L *lua.LState) lua.LValue {
	var MinRead = lua.LNumber(bytes.MinRead)
	return MinRead
}

// loader 模块加载函数
// 当 Lua 调用 require("bytes") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"ErrTooLarge": lua_ErrTooLarge_getter,
		"MinRead":     lua_MinRead_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"ErrTooLarge": lua_ErrTooLarge_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Clone", L.NewFunction(lua_Clone))
	tb.RawSetString("Compare", L.NewFunction(lua_Compare))
	tb.RawSetString("Contains", L.NewFunction(lua_Contains))
	tb.RawSetString("ContainsAny", L.NewFunction(lua_ContainsAny))
	tb.RawSetString("ContainsFunc", L.NewFunction(lua_ContainsFunc))
	tb.RawSetString("ContainsRune", L.NewFunction(lua_ContainsRune))
	tb.RawSetString("Count", L.NewFunction(lua_Count))
	tb.RawSetString("Cut", L.NewFunction(lua_Cut))
	tb.RawSetString("CutPrefix", L.NewFunction(lua_CutPrefix))
	tb.RawSetString("CutSuffix", L.NewFunction(lua_CutSuffix))
	tb.RawSetString("Equal", L.NewFunction(lua_Equal))
	tb.RawSetString("EqualFold", L.NewFunction(lua_EqualFold))
	tb.RawSetString("Fields", L.NewFunction(lua_Fields))
	tb.RawSetString("FieldsFunc", L.NewFunction(lua_FieldsFunc))
	tb.RawSetString("FieldsFuncSeq", L.NewFunction(lua_FieldsFuncSeq))
	tb.RawSetString("FieldsSeq", L.NewFunction(lua_FieldsSeq))
	tb.RawSetString("HasPrefix", L.NewFunction(lua_HasPrefix))
	tb.RawSetString("HasSuffix", L.NewFunction(lua_HasSuffix))
	tb.RawSetString("Index", L.NewFunction(lua_Index))
	tb.RawSetString("IndexAny", L.NewFunction(lua_IndexAny))
	tb.RawSetString("IndexByte", L.NewFunction(lua_IndexByte))
	tb.RawSetString("IndexFunc", L.NewFunction(lua_IndexFunc))
	tb.RawSetString("IndexRune", L.NewFunction(lua_IndexRune))
	tb.RawSetString("Join", L.NewFunction(lua_Join))
	tb.RawSetString("LastIndex", L.NewFunction(lua_LastIndex))
	tb.RawSetString("LastIndexAny", L.NewFunction(lua_LastIndexAny))
	tb.RawSetString("LastIndexByte", L.NewFunction(lua_LastIndexByte))
	tb.RawSetString("LastIndexFunc", L.NewFunction(lua_LastIndexFunc))
	tb.RawSetString("Lines", L.NewFunction(lua_Lines))
	tb.RawSetString("Map", L.NewFunction(lua_Map))
	tb.RawSetString("NewBuffer", L.NewFunction(lua_NewBuffer))
	tb.RawSetString("NewBufferString", L.NewFunction(lua_NewBufferString))
	tb.RawSetString("NewReader", L.NewFunction(lua_NewReader))
	tb.RawSetString("Repeat", L.NewFunction(lua_Repeat))
	tb.RawSetString("Replace", L.NewFunction(lua_Replace))
	tb.RawSetString("ReplaceAll", L.NewFunction(lua_ReplaceAll))
	tb.RawSetString("Runes", L.NewFunction(lua_Runes))
	tb.RawSetString("Split", L.NewFunction(lua_Split))
	tb.RawSetString("SplitAfter", L.NewFunction(lua_SplitAfter))
	tb.RawSetString("SplitAfterN", L.NewFunction(lua_SplitAfterN))
	tb.RawSetString("SplitAfterSeq", L.NewFunction(lua_SplitAfterSeq))
	tb.RawSetString("SplitN", L.NewFunction(lua_SplitN))
	tb.RawSetString("SplitSeq", L.NewFunction(lua_SplitSeq))
	tb.RawSetString("Title", L.NewFunction(lua_Title))
	tb.RawSetString("ToLower", L.NewFunction(lua_ToLower))
	tb.RawSetString("ToLowerSpecial", L.NewFunction(lua_ToLowerSpecial))
	tb.RawSetString("ToTitle", L.NewFunction(lua_ToTitle))
	tb.RawSetString("ToTitleSpecial", L.NewFunction(lua_ToTitleSpecial))
	tb.RawSetString("ToUpper", L.NewFunction(lua_ToUpper))
	tb.RawSetString("ToUpperSpecial", L.NewFunction(lua_ToUpperSpecial))
	tb.RawSetString("ToValidUTF8", L.NewFunction(lua_ToValidUTF8))
	tb.RawSetString("Trim", L.NewFunction(lua_Trim))
	tb.RawSetString("TrimFunc", L.NewFunction(lua_TrimFunc))
	tb.RawSetString("TrimLeft", L.NewFunction(lua_TrimLeft))
	tb.RawSetString("TrimLeftFunc", L.NewFunction(lua_TrimLeftFunc))
	tb.RawSetString("TrimPrefix", L.NewFunction(lua_TrimPrefix))
	tb.RawSetString("TrimRight", L.NewFunction(lua_TrimRight))
	tb.RawSetString("TrimRightFunc", L.NewFunction(lua_TrimRightFunc))
	tb.RawSetString("TrimSpace", L.NewFunction(lua_TrimSpace))
	tb.RawSetString("TrimSuffix", L.NewFunction(lua_TrimSuffix))

	// 注册所有类型
	registerBuffer(L, tb)
	registerReader(L, tb)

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
//	local mypkg = require("bytes")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
