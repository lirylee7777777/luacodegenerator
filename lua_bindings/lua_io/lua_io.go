package lua_io

import (
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "io"

// ============================================================
//
// # ByteReader - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ByteReader
// Lua 类型: ByteReader
// Metatable 名称: io.ByteReader
// LuaValueToByteReader 将 Lua 值转换为 Go io.ByteReader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ByteReader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToByteReader(L *lua.LState, lv lua.LValue) io.ByteReader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ByteReader)
	if !ok {
		L.ArgError(1, "is not 'io.ByteReader'")
		return nil
	}
	return obj
}

// ByteReaderToLuaValue 将 Go io.ByteReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteReaderToLuaValue(L *lua.LState, obj io.ByteReader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ByteReader")
}

func lua_ByteReader_ReadByte(L *lua.LState) int {
	if obj := LuaValueToByteReader(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ReadByte()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadByte'")
	return 0
}

// registerByteReader 注册 ByteReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerByteReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ByteReader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ReadByte":
				L.Push(L.NewFunction(lua_ByteReader_ReadByte))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteReader(L, L.Get(1))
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
	creatorFunc := func() io.ByteReader { return nil }
	convertFunc := ByteReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteReader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ByteReader", tb)
}

// ============================================================
//
// # ByteScanner - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ByteScanner
// Lua 类型: ByteScanner
// Metatable 名称: io.ByteScanner
// LuaValueToByteScanner 将 Lua 值转换为 Go io.ByteScanner 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ByteScanner: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToByteScanner(L *lua.LState, lv lua.LValue) io.ByteScanner {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ByteScanner)
	if !ok {
		L.ArgError(1, "is not 'io.ByteScanner'")
		return nil
	}
	return obj
}

// ByteScannerToLuaValue 将 Go io.ByteScanner 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteScannerToLuaValue(L *lua.LState, obj io.ByteScanner) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ByteScanner")
}

func lua_ByteScanner_UnreadByte(L *lua.LState) int {
	if obj := LuaValueToByteScanner(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadByte()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadByte'")
	return 0
}

// registerByteScanner 注册 ByteScanner 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerByteScanner(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ByteScanner")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteScanner(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "UnreadByte":
				L.Push(L.NewFunction(lua_ByteScanner_UnreadByte))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteScanner(L, L.Get(1))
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
	creatorFunc := func() io.ByteScanner { return nil }
	convertFunc := ByteScannerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteScanner"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ByteScanner", tb)
}

// ============================================================
//
// # ByteWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ByteWriter
// Lua 类型: ByteWriter
// Metatable 名称: io.ByteWriter
// LuaValueToByteWriter 将 Lua 值转换为 Go io.ByteWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ByteWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToByteWriter(L *lua.LState, lv lua.LValue) io.ByteWriter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ByteWriter)
	if !ok {
		L.ArgError(1, "is not 'io.ByteWriter'")
		return nil
	}
	return obj
}

// ByteWriterToLuaValue 将 Go io.ByteWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteWriterToLuaValue(L *lua.LState, obj io.ByteWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ByteWriter")
}

func lua_ByteWriter_WriteByte(L *lua.LState) int {
	if obj := LuaValueToByteWriter(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(byte)

		result1 := obj.WriteByte(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteByte'")
	return 0
}

// registerByteWriter 注册 ByteWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerByteWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ByteWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "WriteByte":
				L.Push(L.NewFunction(lua_ByteWriter_WriteByte))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToByteWriter(L, L.Get(1))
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
	creatorFunc := func() io.ByteWriter { return nil }
	convertFunc := ByteWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteWriter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ByteWriter", tb)
}

// ============================================================
//
// # Closer - Lua 类型绑定
//
// ============================================================

// Go 类型: io.Closer
// Lua 类型: Closer
// Metatable 名称: io.Closer
// LuaValueToCloser 将 Lua 值转换为 Go io.Closer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.Closer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCloser(L *lua.LState, lv lua.LValue) io.Closer {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.Closer)
	if !ok {
		L.ArgError(1, "is not 'io.Closer'")
		return nil
	}
	return obj
}

// CloserToLuaValue 将 Go io.Closer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CloserToLuaValue(L *lua.LState, obj io.Closer) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.Closer")
}

func lua_Closer_Close(L *lua.LState) int {
	if obj := LuaValueToCloser(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

// registerCloser 注册 Closer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCloser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.Closer")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCloser(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Close":
				L.Push(L.NewFunction(lua_Closer_Close))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCloser(L, L.Get(1))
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
	creatorFunc := func() io.Closer { return nil }
	convertFunc := CloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Closer"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Closer", tb)
}

// ============================================================
//
// # LimitedReader - Lua 类型绑定
//
// ============================================================

// Go 类型: *io.LimitedReader
// Lua 类型: LimitedReader
// Metatable 名称: io.LimitedReader
// LuaValueToLimitedReader 将 Lua 值转换为 Go *io.LimitedReader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *io.LimitedReader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLimitedReader(L *lua.LState, lv lua.LValue) *io.LimitedReader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*io.LimitedReader)
	if !ok {
		L.ArgError(1, "is not '*io.LimitedReader'")
		return nil
	}
	return obj
}

// LimitedReaderToLuaValue 将 Go *io.LimitedReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LimitedReaderToLuaValue(L *lua.LState, obj *io.LimitedReader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.LimitedReader")
}

// lua_LimitedReader_R_getter 获取 LimitedReader.R 字段值
// Lua 用法: local value = obj.R
func lua_LimitedReader_R_getter(L *lua.LState, obj *io.LimitedReader) int {
	var R = ReaderToLuaValue(L, obj.R)
	L.Push(R)
	return 1
}

// lua_LimitedReader_R_setter 设置 LimitedReader.R 字段值
// Lua 用法: obj.R = value
func lua_LimitedReader_R_setter(L *lua.LState, obj *io.LimitedReader, index int) int {
	var R io.Reader
	if value := LuaValueToReader(L, L.Get(index)); value != nil {
		R = value
	}
	obj.R = R
	return 0
}

// lua_LimitedReader_N_getter 获取 LimitedReader.N 字段值
// Lua 用法: local value = obj.N
func lua_LimitedReader_N_getter(L *lua.LState, obj *io.LimitedReader) int {
	var N = lua.LNumber(obj.N)
	L.Push(N)
	return 1
}

// lua_LimitedReader_N_setter 设置 LimitedReader.N 字段值
// Lua 用法: obj.N = value
func lua_LimitedReader_N_setter(L *lua.LState, obj *io.LimitedReader, index int) int {
	var N = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.N = N
	return 0
}

func lua_LimitedReader_Read(L *lua.LState) int {
	if obj := LuaValueToLimitedReader(L, L.Get(1)); obj != nil {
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

// registerLimitedReader 注册 LimitedReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLimitedReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.LimitedReader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLimitedReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Read":
				L.Push(L.NewFunction(lua_LimitedReader_Read))
				return 1
			case "R":
				return lua_LimitedReader_R_getter(L, obj)
			case "N":
				return lua_LimitedReader_N_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLimitedReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "R":
				return lua_LimitedReader_R_setter(L, obj, 3)
			case "N":
				return lua_LimitedReader_N_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *io.LimitedReader { return new(io.LimitedReader) }
	convertFunc := LimitedReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LimitedReader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LimitedReader", tb)
}

// ============================================================
//
// # OffsetWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: *io.OffsetWriter
// Lua 类型: OffsetWriter
// Metatable 名称: io.OffsetWriter
// LuaValueToOffsetWriter 将 Lua 值转换为 Go *io.OffsetWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *io.OffsetWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToOffsetWriter(L *lua.LState, lv lua.LValue) *io.OffsetWriter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*io.OffsetWriter)
	if !ok {
		L.ArgError(1, "is not '*io.OffsetWriter'")
		return nil
	}
	return obj
}

// OffsetWriterToLuaValue 将 Go *io.OffsetWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OffsetWriterToLuaValue(L *lua.LState, obj *io.OffsetWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.OffsetWriter")
}

func lua_OffsetWriter_Write(L *lua.LState) int {
	if obj := LuaValueToOffsetWriter(L, L.Get(1)); obj != nil {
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

func lua_OffsetWriter_WriteAt(L *lua.LState) int {
	if obj := LuaValueToOffsetWriter(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.WriteAt(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteAt'")
	return 0
}

func lua_OffsetWriter_Seek(L *lua.LState) int {
	if obj := LuaValueToOffsetWriter(L, L.Get(1)); obj != nil {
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

// registerOffsetWriter 注册 OffsetWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOffsetWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.OffsetWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToOffsetWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Write":
				L.Push(L.NewFunction(lua_OffsetWriter_Write))
				return 1
			case "WriteAt":
				L.Push(L.NewFunction(lua_OffsetWriter_WriteAt))
				return 1
			case "Seek":
				L.Push(L.NewFunction(lua_OffsetWriter_Seek))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToOffsetWriter(L, L.Get(1))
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
	creatorFunc := func() *io.OffsetWriter { return new(io.OffsetWriter) }
	convertFunc := OffsetWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("OffsetWriter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("OffsetWriter", tb)
}

// ============================================================
//
// # PipeReader - Lua 类型绑定
//
// ============================================================

// Go 类型: *io.PipeReader
// Lua 类型: PipeReader
// Metatable 名称: io.PipeReader
// LuaValueToPipeReader 将 Lua 值转换为 Go *io.PipeReader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *io.PipeReader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPipeReader(L *lua.LState, lv lua.LValue) *io.PipeReader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*io.PipeReader)
	if !ok {
		L.ArgError(1, "is not '*io.PipeReader'")
		return nil
	}
	return obj
}

// PipeReaderToLuaValue 将 Go *io.PipeReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PipeReaderToLuaValue(L *lua.LState, obj *io.PipeReader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.PipeReader")
}

func lua_PipeReader_Read(L *lua.LState) int {
	if obj := LuaValueToPipeReader(L, L.Get(1)); obj != nil {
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

func lua_PipeReader_Close(L *lua.LState) int {
	if obj := LuaValueToPipeReader(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_PipeReader_CloseWithError(L *lua.LState) int {
	if obj := LuaValueToPipeReader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoError(L, L.Get(2))

		result1 := obj.CloseWithError(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseWithError'")
	return 0
}

// registerPipeReader 注册 PipeReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPipeReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.PipeReader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPipeReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Read":
				L.Push(L.NewFunction(lua_PipeReader_Read))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_PipeReader_Close))
				return 1
			case "CloseWithError":
				L.Push(L.NewFunction(lua_PipeReader_CloseWithError))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPipeReader(L, L.Get(1))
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
	creatorFunc := func() *io.PipeReader { return new(io.PipeReader) }
	convertFunc := PipeReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PipeReader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PipeReader", tb)
}

// ============================================================
//
// # PipeWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: *io.PipeWriter
// Lua 类型: PipeWriter
// Metatable 名称: io.PipeWriter
// LuaValueToPipeWriter 将 Lua 值转换为 Go *io.PipeWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *io.PipeWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPipeWriter(L *lua.LState, lv lua.LValue) *io.PipeWriter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*io.PipeWriter)
	if !ok {
		L.ArgError(1, "is not '*io.PipeWriter'")
		return nil
	}
	return obj
}

// PipeWriterToLuaValue 将 Go *io.PipeWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PipeWriterToLuaValue(L *lua.LState, obj *io.PipeWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.PipeWriter")
}

func lua_PipeWriter_Write(L *lua.LState) int {
	if obj := LuaValueToPipeWriter(L, L.Get(1)); obj != nil {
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

func lua_PipeWriter_Close(L *lua.LState) int {
	if obj := LuaValueToPipeWriter(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_PipeWriter_CloseWithError(L *lua.LState) int {
	if obj := LuaValueToPipeWriter(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoError(L, L.Get(2))

		result1 := obj.CloseWithError(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseWithError'")
	return 0
}

// registerPipeWriter 注册 PipeWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPipeWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.PipeWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPipeWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Write":
				L.Push(L.NewFunction(lua_PipeWriter_Write))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_PipeWriter_Close))
				return 1
			case "CloseWithError":
				L.Push(L.NewFunction(lua_PipeWriter_CloseWithError))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPipeWriter(L, L.Get(1))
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
	creatorFunc := func() *io.PipeWriter { return new(io.PipeWriter) }
	convertFunc := PipeWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PipeWriter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PipeWriter", tb)
}

// ============================================================
//
// # ReadCloser - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadCloser
// Lua 类型: ReadCloser
// Metatable 名称: io.ReadCloser
// LuaValueToReadCloser 将 Lua 值转换为 Go io.ReadCloser 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadCloser: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadCloser(L *lua.LState, lv lua.LValue) io.ReadCloser {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadCloser)
	if !ok {
		L.ArgError(1, "is not 'io.ReadCloser'")
		return nil
	}
	return obj
}

// ReadCloserToLuaValue 将 Go io.ReadCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadCloserToLuaValue(L *lua.LState, obj io.ReadCloser) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadCloser")
}

// registerReadCloser 注册 ReadCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadCloser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadCloser")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadCloser(L, L.Get(1))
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
		obj := LuaValueToReadCloser(L, L.Get(1))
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
	creatorFunc := func() io.ReadCloser { return nil }
	convertFunc := ReadCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadCloser"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadCloser", tb)
}

// ============================================================
//
// # ReadSeekCloser - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadSeekCloser
// Lua 类型: ReadSeekCloser
// Metatable 名称: io.ReadSeekCloser
// LuaValueToReadSeekCloser 将 Lua 值转换为 Go io.ReadSeekCloser 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadSeekCloser: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadSeekCloser(L *lua.LState, lv lua.LValue) io.ReadSeekCloser {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadSeekCloser)
	if !ok {
		L.ArgError(1, "is not 'io.ReadSeekCloser'")
		return nil
	}
	return obj
}

// ReadSeekCloserToLuaValue 将 Go io.ReadSeekCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadSeekCloserToLuaValue(L *lua.LState, obj io.ReadSeekCloser) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadSeekCloser")
}

// registerReadSeekCloser 注册 ReadSeekCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadSeekCloser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadSeekCloser")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadSeekCloser(L, L.Get(1))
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
		obj := LuaValueToReadSeekCloser(L, L.Get(1))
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
	creatorFunc := func() io.ReadSeekCloser { return nil }
	convertFunc := ReadSeekCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadSeekCloser"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadSeekCloser", tb)
}

// ============================================================
//
// # ReadSeeker - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadSeeker
// Lua 类型: ReadSeeker
// Metatable 名称: io.ReadSeeker
// LuaValueToReadSeeker 将 Lua 值转换为 Go io.ReadSeeker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadSeeker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadSeeker(L *lua.LState, lv lua.LValue) io.ReadSeeker {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadSeeker)
	if !ok {
		L.ArgError(1, "is not 'io.ReadSeeker'")
		return nil
	}
	return obj
}

// ReadSeekerToLuaValue 将 Go io.ReadSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadSeekerToLuaValue(L *lua.LState, obj io.ReadSeeker) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadSeeker")
}

// registerReadSeeker 注册 ReadSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadSeeker(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadSeeker")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadSeeker(L, L.Get(1))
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
		obj := LuaValueToReadSeeker(L, L.Get(1))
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
	creatorFunc := func() io.ReadSeeker { return nil }
	convertFunc := ReadSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadSeeker"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadSeeker", tb)
}

// ============================================================
//
// # ReadWriteCloser - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadWriteCloser
// Lua 类型: ReadWriteCloser
// Metatable 名称: io.ReadWriteCloser
// LuaValueToReadWriteCloser 将 Lua 值转换为 Go io.ReadWriteCloser 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadWriteCloser: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadWriteCloser(L *lua.LState, lv lua.LValue) io.ReadWriteCloser {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadWriteCloser)
	if !ok {
		L.ArgError(1, "is not 'io.ReadWriteCloser'")
		return nil
	}
	return obj
}

// ReadWriteCloserToLuaValue 将 Go io.ReadWriteCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriteCloserToLuaValue(L *lua.LState, obj io.ReadWriteCloser) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadWriteCloser")
}

// registerReadWriteCloser 注册 ReadWriteCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriteCloser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadWriteCloser")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadWriteCloser(L, L.Get(1))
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
		obj := LuaValueToReadWriteCloser(L, L.Get(1))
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
	creatorFunc := func() io.ReadWriteCloser { return nil }
	convertFunc := ReadWriteCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriteCloser"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadWriteCloser", tb)
}

// ============================================================
//
// # ReadWriteSeeker - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadWriteSeeker
// Lua 类型: ReadWriteSeeker
// Metatable 名称: io.ReadWriteSeeker
// LuaValueToReadWriteSeeker 将 Lua 值转换为 Go io.ReadWriteSeeker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadWriteSeeker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadWriteSeeker(L *lua.LState, lv lua.LValue) io.ReadWriteSeeker {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadWriteSeeker)
	if !ok {
		L.ArgError(1, "is not 'io.ReadWriteSeeker'")
		return nil
	}
	return obj
}

// ReadWriteSeekerToLuaValue 将 Go io.ReadWriteSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriteSeekerToLuaValue(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadWriteSeeker")
}

// registerReadWriteSeeker 注册 ReadWriteSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriteSeeker(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadWriteSeeker")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadWriteSeeker(L, L.Get(1))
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
		obj := LuaValueToReadWriteSeeker(L, L.Get(1))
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
	creatorFunc := func() io.ReadWriteSeeker { return nil }
	convertFunc := ReadWriteSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriteSeeker"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadWriteSeeker", tb)
}

// ============================================================
//
// # ReadWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReadWriter
// Lua 类型: ReadWriter
// Metatable 名称: io.ReadWriter
// LuaValueToReadWriter 将 Lua 值转换为 Go io.ReadWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReadWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadWriter(L *lua.LState, lv lua.LValue) io.ReadWriter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReadWriter)
	if !ok {
		L.ArgError(1, "is not 'io.ReadWriter'")
		return nil
	}
	return obj
}

// ReadWriterToLuaValue 将 Go io.ReadWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriterToLuaValue(L *lua.LState, obj io.ReadWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReadWriter")
}

// registerReadWriter 注册 ReadWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReadWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReadWriter(L, L.Get(1))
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
		obj := LuaValueToReadWriter(L, L.Get(1))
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
	creatorFunc := func() io.ReadWriter { return nil }
	convertFunc := ReadWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadWriter", tb)
}

// ============================================================
//
// # Reader - Lua 类型绑定
//
// ============================================================

// Go 类型: io.Reader
// Lua 类型: Reader
// Metatable 名称: io.Reader
// LuaValueToReader 将 Lua 值转换为 Go io.Reader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.Reader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReader(L *lua.LState, lv lua.LValue) io.Reader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.Reader)
	if !ok {
		L.ArgError(1, "is not 'io.Reader'")
		return nil
	}
	return obj
}

// ReaderToLuaValue 将 Go io.Reader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderToLuaValue(L *lua.LState, obj io.Reader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.Reader")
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

// registerReader 注册 Reader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.Reader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Read":
				L.Push(L.NewFunction(lua_Reader_Read))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReader(L, L.Get(1))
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
	creatorFunc := func() io.Reader { return nil }
	convertFunc := ReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Reader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Reader", tb)
}

// ============================================================
//
// # ReaderAt - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReaderAt
// Lua 类型: ReaderAt
// Metatable 名称: io.ReaderAt
// LuaValueToReaderAt 将 Lua 值转换为 Go io.ReaderAt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReaderAt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReaderAt(L *lua.LState, lv lua.LValue) io.ReaderAt {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReaderAt)
	if !ok {
		L.ArgError(1, "is not 'io.ReaderAt'")
		return nil
	}
	return obj
}

// ReaderAtToLuaValue 将 Go io.ReaderAt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderAtToLuaValue(L *lua.LState, obj io.ReaderAt) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReaderAt")
}

func lua_ReaderAt_ReadAt(L *lua.LState) int {
	if obj := LuaValueToReaderAt(L, L.Get(1)); obj != nil {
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

// registerReaderAt 注册 ReaderAt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReaderAt(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReaderAt")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReaderAt(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ReadAt":
				L.Push(L.NewFunction(lua_ReaderAt_ReadAt))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReaderAt(L, L.Get(1))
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
	creatorFunc := func() io.ReaderAt { return nil }
	convertFunc := ReaderAtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReaderAt"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReaderAt", tb)
}

// ============================================================
//
// # ReaderFrom - Lua 类型绑定
//
// ============================================================

// Go 类型: io.ReaderFrom
// Lua 类型: ReaderFrom
// Metatable 名称: io.ReaderFrom
// LuaValueToReaderFrom 将 Lua 值转换为 Go io.ReaderFrom 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.ReaderFrom: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReaderFrom(L *lua.LState, lv lua.LValue) io.ReaderFrom {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.ReaderFrom)
	if !ok {
		L.ArgError(1, "is not 'io.ReaderFrom'")
		return nil
	}
	return obj
}

// ReaderFromToLuaValue 将 Go io.ReaderFrom 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderFromToLuaValue(L *lua.LState, obj io.ReaderFrom) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.ReaderFrom")
}

func lua_ReaderFrom_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToReaderFrom(L, L.Get(1)); obj != nil {
		var arg1 io.Reader
		if value := LuaValueToReader(L, L.Get(2)); value != nil {
			arg1 = value
		}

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

// registerReaderFrom 注册 ReaderFrom 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReaderFrom(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.ReaderFrom")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReaderFrom(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ReadFrom":
				L.Push(L.NewFunction(lua_ReaderFrom_ReadFrom))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToReaderFrom(L, L.Get(1))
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
	creatorFunc := func() io.ReaderFrom { return nil }
	convertFunc := ReaderFromToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReaderFrom"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReaderFrom", tb)
}

// ============================================================
//
// # RuneReader - Lua 类型绑定
//
// ============================================================

// Go 类型: io.RuneReader
// Lua 类型: RuneReader
// Metatable 名称: io.RuneReader
// LuaValueToRuneReader 将 Lua 值转换为 Go io.RuneReader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.RuneReader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRuneReader(L *lua.LState, lv lua.LValue) io.RuneReader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.RuneReader)
	if !ok {
		L.ArgError(1, "is not 'io.RuneReader'")
		return nil
	}
	return obj
}

// RuneReaderToLuaValue 将 Go io.RuneReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RuneReaderToLuaValue(L *lua.LState, obj io.RuneReader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.RuneReader")
}

func lua_RuneReader_ReadRune(L *lua.LState) int {
	if obj := LuaValueToRuneReader(L, L.Get(1)); obj != nil {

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

// registerRuneReader 注册 RuneReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRuneReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.RuneReader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRuneReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ReadRune":
				L.Push(L.NewFunction(lua_RuneReader_ReadRune))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRuneReader(L, L.Get(1))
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
	creatorFunc := func() io.RuneReader { return nil }
	convertFunc := RuneReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RuneReader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RuneReader", tb)
}

// ============================================================
//
// # RuneScanner - Lua 类型绑定
//
// ============================================================

// Go 类型: io.RuneScanner
// Lua 类型: RuneScanner
// Metatable 名称: io.RuneScanner
// LuaValueToRuneScanner 将 Lua 值转换为 Go io.RuneScanner 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.RuneScanner: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRuneScanner(L *lua.LState, lv lua.LValue) io.RuneScanner {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.RuneScanner)
	if !ok {
		L.ArgError(1, "is not 'io.RuneScanner'")
		return nil
	}
	return obj
}

// RuneScannerToLuaValue 将 Go io.RuneScanner 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RuneScannerToLuaValue(L *lua.LState, obj io.RuneScanner) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.RuneScanner")
}

func lua_RuneScanner_UnreadRune(L *lua.LState) int {
	if obj := LuaValueToRuneScanner(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadRune()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadRune'")
	return 0
}

// registerRuneScanner 注册 RuneScanner 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRuneScanner(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.RuneScanner")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRuneScanner(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "UnreadRune":
				L.Push(L.NewFunction(lua_RuneScanner_UnreadRune))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRuneScanner(L, L.Get(1))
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
	creatorFunc := func() io.RuneScanner { return nil }
	convertFunc := RuneScannerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RuneScanner"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RuneScanner", tb)
}

// ============================================================
//
// # SectionReader - Lua 类型绑定
//
// ============================================================

// Go 类型: *io.SectionReader
// Lua 类型: SectionReader
// Metatable 名称: io.SectionReader
// LuaValueToSectionReader 将 Lua 值转换为 Go *io.SectionReader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *io.SectionReader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSectionReader(L *lua.LState, lv lua.LValue) *io.SectionReader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*io.SectionReader)
	if !ok {
		L.ArgError(1, "is not '*io.SectionReader'")
		return nil
	}
	return obj
}

// SectionReaderToLuaValue 将 Go *io.SectionReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SectionReaderToLuaValue(L *lua.LState, obj *io.SectionReader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.SectionReader")
}

func lua_SectionReader_Read(L *lua.LState) int {
	if obj := LuaValueToSectionReader(L, L.Get(1)); obj != nil {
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

func lua_SectionReader_Seek(L *lua.LState) int {
	if obj := LuaValueToSectionReader(L, L.Get(1)); obj != nil {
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

func lua_SectionReader_ReadAt(L *lua.LState) int {
	if obj := LuaValueToSectionReader(L, L.Get(1)); obj != nil {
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

func lua_SectionReader_Size(L *lua.LState) int {
	if obj := LuaValueToSectionReader(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_SectionReader_Outer(L *lua.LState) int {
	if obj := LuaValueToSectionReader(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Outer()

		var lresult1 = ReaderAtToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Outer'")
	return 0
}

// registerSectionReader 注册 SectionReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSectionReader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.SectionReader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSectionReader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Read":
				L.Push(L.NewFunction(lua_SectionReader_Read))
				return 1
			case "Seek":
				L.Push(L.NewFunction(lua_SectionReader_Seek))
				return 1
			case "ReadAt":
				L.Push(L.NewFunction(lua_SectionReader_ReadAt))
				return 1
			case "Size":
				L.Push(L.NewFunction(lua_SectionReader_Size))
				return 1
			case "Outer":
				L.Push(L.NewFunction(lua_SectionReader_Outer))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSectionReader(L, L.Get(1))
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
	creatorFunc := func() *io.SectionReader { return new(io.SectionReader) }
	convertFunc := SectionReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SectionReader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SectionReader", tb)
}

// ============================================================
//
// # Seeker - Lua 类型绑定
//
// ============================================================

// Go 类型: io.Seeker
// Lua 类型: Seeker
// Metatable 名称: io.Seeker
// LuaValueToSeeker 将 Lua 值转换为 Go io.Seeker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.Seeker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSeeker(L *lua.LState, lv lua.LValue) io.Seeker {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.Seeker)
	if !ok {
		L.ArgError(1, "is not 'io.Seeker'")
		return nil
	}
	return obj
}

// SeekerToLuaValue 将 Go io.Seeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SeekerToLuaValue(L *lua.LState, obj io.Seeker) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.Seeker")
}

func lua_Seeker_Seek(L *lua.LState) int {
	if obj := LuaValueToSeeker(L, L.Get(1)); obj != nil {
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

// registerSeeker 注册 Seeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSeeker(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.Seeker")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSeeker(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Seek":
				L.Push(L.NewFunction(lua_Seeker_Seek))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSeeker(L, L.Get(1))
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
	creatorFunc := func() io.Seeker { return nil }
	convertFunc := SeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Seeker"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Seeker", tb)
}

// ============================================================
//
// # StringWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: io.StringWriter
// Lua 类型: StringWriter
// Metatable 名称: io.StringWriter
// LuaValueToStringWriter 将 Lua 值转换为 Go io.StringWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.StringWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStringWriter(L *lua.LState, lv lua.LValue) io.StringWriter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.StringWriter)
	if !ok {
		L.ArgError(1, "is not 'io.StringWriter'")
		return nil
	}
	return obj
}

// StringWriterToLuaValue 将 Go io.StringWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StringWriterToLuaValue(L *lua.LState, obj io.StringWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.StringWriter")
}

func lua_StringWriter_WriteString(L *lua.LState) int {
	if obj := LuaValueToStringWriter(L, L.Get(1)); obj != nil {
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

// registerStringWriter 注册 StringWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStringWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.StringWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "WriteString":
				L.Push(L.NewFunction(lua_StringWriter_WriteString))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringWriter(L, L.Get(1))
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
	creatorFunc := func() io.StringWriter { return nil }
	convertFunc := StringWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StringWriter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StringWriter", tb)
}

// ============================================================
//
// # WriteCloser - Lua 类型绑定
//
// ============================================================

// Go 类型: io.WriteCloser
// Lua 类型: WriteCloser
// Metatable 名称: io.WriteCloser
// LuaValueToWriteCloser 将 Lua 值转换为 Go io.WriteCloser 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.WriteCloser: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWriteCloser(L *lua.LState, lv lua.LValue) io.WriteCloser {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.WriteCloser)
	if !ok {
		L.ArgError(1, "is not 'io.WriteCloser'")
		return nil
	}
	return obj
}

// WriteCloserToLuaValue 将 Go io.WriteCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriteCloserToLuaValue(L *lua.LState, obj io.WriteCloser) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.WriteCloser")
}

// registerWriteCloser 注册 WriteCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriteCloser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.WriteCloser")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriteCloser(L, L.Get(1))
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
		obj := LuaValueToWriteCloser(L, L.Get(1))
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
	creatorFunc := func() io.WriteCloser { return nil }
	convertFunc := WriteCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriteCloser"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("WriteCloser", tb)
}

// ============================================================
//
// # WriteSeeker - Lua 类型绑定
//
// ============================================================

// Go 类型: io.WriteSeeker
// Lua 类型: WriteSeeker
// Metatable 名称: io.WriteSeeker
// LuaValueToWriteSeeker 将 Lua 值转换为 Go io.WriteSeeker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.WriteSeeker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWriteSeeker(L *lua.LState, lv lua.LValue) io.WriteSeeker {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.WriteSeeker)
	if !ok {
		L.ArgError(1, "is not 'io.WriteSeeker'")
		return nil
	}
	return obj
}

// WriteSeekerToLuaValue 将 Go io.WriteSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriteSeekerToLuaValue(L *lua.LState, obj io.WriteSeeker) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.WriteSeeker")
}

// registerWriteSeeker 注册 WriteSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriteSeeker(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.WriteSeeker")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriteSeeker(L, L.Get(1))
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
		obj := LuaValueToWriteSeeker(L, L.Get(1))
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
	creatorFunc := func() io.WriteSeeker { return nil }
	convertFunc := WriteSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriteSeeker"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("WriteSeeker", tb)
}

// ============================================================
//
// # Writer - Lua 类型绑定
//
// ============================================================

// Go 类型: io.Writer
// Lua 类型: Writer
// Metatable 名称: io.Writer
// LuaValueToWriter 将 Lua 值转换为 Go io.Writer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.Writer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWriter(L *lua.LState, lv lua.LValue) io.Writer {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.Writer)
	if !ok {
		L.ArgError(1, "is not 'io.Writer'")
		return nil
	}
	return obj
}

// WriterToLuaValue 将 Go io.Writer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterToLuaValue(L *lua.LState, obj io.Writer) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.Writer")
}

func lua_Writer_Write(L *lua.LState) int {
	if obj := LuaValueToWriter(L, L.Get(1)); obj != nil {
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

// registerWriter 注册 Writer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.Writer")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Write":
				L.Push(L.NewFunction(lua_Writer_Write))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriter(L, L.Get(1))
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
	creatorFunc := func() io.Writer { return nil }
	convertFunc := WriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Writer"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Writer", tb)
}

// ============================================================
//
// # WriterAt - Lua 类型绑定
//
// ============================================================

// Go 类型: io.WriterAt
// Lua 类型: WriterAt
// Metatable 名称: io.WriterAt
// LuaValueToWriterAt 将 Lua 值转换为 Go io.WriterAt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.WriterAt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWriterAt(L *lua.LState, lv lua.LValue) io.WriterAt {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.WriterAt)
	if !ok {
		L.ArgError(1, "is not 'io.WriterAt'")
		return nil
	}
	return obj
}

// WriterAtToLuaValue 将 Go io.WriterAt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterAtToLuaValue(L *lua.LState, obj io.WriterAt) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.WriterAt")
}

func lua_WriterAt_WriteAt(L *lua.LState) int {
	if obj := LuaValueToWriterAt(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.WriteAt(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteAt'")
	return 0
}

// registerWriterAt 注册 WriterAt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriterAt(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.WriterAt")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriterAt(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "WriteAt":
				L.Push(L.NewFunction(lua_WriterAt_WriteAt))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriterAt(L, L.Get(1))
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
	creatorFunc := func() io.WriterAt { return nil }
	convertFunc := WriterAtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriterAt"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("WriterAt", tb)
}

// ============================================================
//
// # WriterTo - Lua 类型绑定
//
// ============================================================

// Go 类型: io.WriterTo
// Lua 类型: WriterTo
// Metatable 名称: io.WriterTo
// LuaValueToWriterTo 将 Lua 值转换为 Go io.WriterTo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - io.WriterTo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWriterTo(L *lua.LState, lv lua.LValue) io.WriterTo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(io.WriterTo)
	if !ok {
		L.ArgError(1, "is not 'io.WriterTo'")
		return nil
	}
	return obj
}

// WriterToToLuaValue 将 Go io.WriterTo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterToToLuaValue(L *lua.LState, obj io.WriterTo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "io.WriterTo")
}

func lua_WriterTo_WriteTo(L *lua.LState) int {
	if obj := LuaValueToWriterTo(L, L.Get(1)); obj != nil {
		var arg1 io.Writer
		if value := LuaValueToWriter(L, L.Get(2)); value != nil {
			arg1 = value
		}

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

// registerWriterTo 注册 WriterTo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriterTo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("io.WriterTo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriterTo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "WriteTo":
				L.Push(L.NewFunction(lua_WriterTo_WriteTo))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToWriterTo(L, L.Get(1))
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
	creatorFunc := func() io.WriterTo { return nil }
	convertFunc := WriterToToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriterTo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("WriterTo", tb)
}

func lua_Copy(L *lua.LState) int {
	var arg1 io.Writer
	if value := LuaValueToWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 io.Reader
	if value := LuaValueToReader(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := io.Copy(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_CopyBuffer(L *lua.LState) int {
	var arg1 io.Writer
	if value := LuaValueToWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 io.Reader
	if value := LuaValueToReader(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = ([]byte)(lua.LVAsString(L.Get(3)))

	result1, result2 := io.CopyBuffer(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_CopyN(L *lua.LState) int {
	var arg1 io.Writer
	if value := LuaValueToWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 io.Reader
	if value := LuaValueToReader(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (int64)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := io.CopyN(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LimitReader(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := io.LimitReader(arg1, arg2)

	var lresult1 = ReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_MultiReader(L *lua.LState) int {
	var arg1 = []io.Reader{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv io.Reader
		if value := LuaValueToReader(L, L.Get(i)); value != nil {
			gv = value
		}
		arg1 = append(arg1, gv)
	}

	result1 := io.MultiReader(arg1...)

	var lresult1 = ReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_MultiWriter(L *lua.LState) int {
	var arg1 = []io.Writer{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv io.Writer
		if value := LuaValueToWriter(L, L.Get(i)); value != nil {
			gv = value
		}
		arg1 = append(arg1, gv)
	}

	result1 := io.MultiWriter(arg1...)

	var lresult1 = WriterToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewOffsetWriter(L *lua.LState) int {
	var arg1 io.WriterAt
	if value := LuaValueToWriterAt(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := io.NewOffsetWriter(arg1, arg2)

	var lresult1 = OffsetWriterToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewSectionReader(L *lua.LState) int {
	var arg1 io.ReaderAt
	if value := LuaValueToReaderAt(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int64)(lua.LVAsNumber(L.Get(3)))

	result1 := io.NewSectionReader(arg1, arg2, arg3)

	var lresult1 = SectionReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NopCloser(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := io.NopCloser(arg1)

	var lresult1 = ReadCloserToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Pipe(L *lua.LState) int {

	result1, result2 := io.Pipe()

	var lresult1 = PipeReaderToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = PipeWriterToLuaValue(L, result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadAll(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1, result2 := io.ReadAll(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadAtLeast(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := io.ReadAtLeast(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadFull(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2 := io.ReadFull(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_TeeReader(L *lua.LState) int {
	var arg1 io.Reader
	if value := LuaValueToReader(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 io.Writer
	if value := LuaValueToWriter(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := io.TeeReader(arg1, arg2)

	var lresult1 = ReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_WriteString(L *lua.LState) int {
	var arg1 io.Writer
	if value := LuaValueToWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := io.WriteString(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

// lua_Discard_getter 获取 Discard 字段值
// Lua 用法: local value = obj.Discard
func lua_Discard_getter(L *lua.LState) int {
	var Discard = WriterToLuaValue(L, io.Discard)
	L.Push(Discard)
	return 1
}

// lua_Discard_setter 设置 Discard 字段值
// Lua 用法: obj.Discard = value
func lua_Discard_setter(L *lua.LState, index int) int {
	var Discard io.Writer
	if value := LuaValueToWriter(L, L.Get(index)); value != nil {
		Discard = value
	}
	io.Discard = Discard
	return 0
}

// lua_EOF_getter 获取 EOF 字段值
// Lua 用法: local value = obj.EOF
func lua_EOF_getter(L *lua.LState) int {
	var EOF = converter.GoErrorToLuaValue(io.EOF)
	L.Push(EOF)
	return 1
}

// lua_EOF_setter 设置 EOF 字段值
// Lua 用法: obj.EOF = value
func lua_EOF_setter(L *lua.LState, index int) int {
	var EOF = converter.LuaValueToGoError(L, L.Get(index))
	io.EOF = EOF
	return 0
}

// lua_ErrClosedPipe_getter 获取 ErrClosedPipe 字段值
// Lua 用法: local value = obj.ErrClosedPipe
func lua_ErrClosedPipe_getter(L *lua.LState) int {
	var ErrClosedPipe = converter.GoErrorToLuaValue(io.ErrClosedPipe)
	L.Push(ErrClosedPipe)
	return 1
}

// lua_ErrClosedPipe_setter 设置 ErrClosedPipe 字段值
// Lua 用法: obj.ErrClosedPipe = value
func lua_ErrClosedPipe_setter(L *lua.LState, index int) int {
	var ErrClosedPipe = converter.LuaValueToGoError(L, L.Get(index))
	io.ErrClosedPipe = ErrClosedPipe
	return 0
}

// lua_ErrNoProgress_getter 获取 ErrNoProgress 字段值
// Lua 用法: local value = obj.ErrNoProgress
func lua_ErrNoProgress_getter(L *lua.LState) int {
	var ErrNoProgress = converter.GoErrorToLuaValue(io.ErrNoProgress)
	L.Push(ErrNoProgress)
	return 1
}

// lua_ErrNoProgress_setter 设置 ErrNoProgress 字段值
// Lua 用法: obj.ErrNoProgress = value
func lua_ErrNoProgress_setter(L *lua.LState, index int) int {
	var ErrNoProgress = converter.LuaValueToGoError(L, L.Get(index))
	io.ErrNoProgress = ErrNoProgress
	return 0
}

// lua_ErrShortBuffer_getter 获取 ErrShortBuffer 字段值
// Lua 用法: local value = obj.ErrShortBuffer
func lua_ErrShortBuffer_getter(L *lua.LState) int {
	var ErrShortBuffer = converter.GoErrorToLuaValue(io.ErrShortBuffer)
	L.Push(ErrShortBuffer)
	return 1
}

// lua_ErrShortBuffer_setter 设置 ErrShortBuffer 字段值
// Lua 用法: obj.ErrShortBuffer = value
func lua_ErrShortBuffer_setter(L *lua.LState, index int) int {
	var ErrShortBuffer = converter.LuaValueToGoError(L, L.Get(index))
	io.ErrShortBuffer = ErrShortBuffer
	return 0
}

// lua_ErrShortWrite_getter 获取 ErrShortWrite 字段值
// Lua 用法: local value = obj.ErrShortWrite
func lua_ErrShortWrite_getter(L *lua.LState) int {
	var ErrShortWrite = converter.GoErrorToLuaValue(io.ErrShortWrite)
	L.Push(ErrShortWrite)
	return 1
}

// lua_ErrShortWrite_setter 设置 ErrShortWrite 字段值
// Lua 用法: obj.ErrShortWrite = value
func lua_ErrShortWrite_setter(L *lua.LState, index int) int {
	var ErrShortWrite = converter.LuaValueToGoError(L, L.Get(index))
	io.ErrShortWrite = ErrShortWrite
	return 0
}

// lua_ErrUnexpectedEOF_getter 获取 ErrUnexpectedEOF 字段值
// Lua 用法: local value = obj.ErrUnexpectedEOF
func lua_ErrUnexpectedEOF_getter(L *lua.LState) int {
	var ErrUnexpectedEOF = converter.GoErrorToLuaValue(io.ErrUnexpectedEOF)
	L.Push(ErrUnexpectedEOF)
	return 1
}

// lua_ErrUnexpectedEOF_setter 设置 ErrUnexpectedEOF 字段值
// Lua 用法: obj.ErrUnexpectedEOF = value
func lua_ErrUnexpectedEOF_setter(L *lua.LState, index int) int {
	var ErrUnexpectedEOF = converter.LuaValueToGoError(L, L.Get(index))
	io.ErrUnexpectedEOF = ErrUnexpectedEOF
	return 0
}

// lua_SeekCurrent_getter 获取常量 SeekCurrent 的值
// Lua 用法: local value = mypkg.SeekCurrent
// 注意: 常量只读，无 setter
func lua_SeekCurrent_getter(L *lua.LState) int {
	var SeekCurrent = lua.LNumber(io.SeekCurrent)
	L.Push(SeekCurrent)
	return 1
}

// lua_SeekEnd_getter 获取常量 SeekEnd 的值
// Lua 用法: local value = mypkg.SeekEnd
// 注意: 常量只读，无 setter
func lua_SeekEnd_getter(L *lua.LState) int {
	var SeekEnd = lua.LNumber(io.SeekEnd)
	L.Push(SeekEnd)
	return 1
}

// lua_SeekStart_getter 获取常量 SeekStart 的值
// Lua 用法: local value = mypkg.SeekStart
// 注意: 常量只读，无 setter
func lua_SeekStart_getter(L *lua.LState) int {
	var SeekStart = lua.LNumber(io.SeekStart)
	L.Push(SeekStart)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("io") 时执行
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
			case "Discard":
				return lua_Discard_getter(L)
			case "EOF":
				return lua_EOF_getter(L)
			case "ErrClosedPipe":
				return lua_ErrClosedPipe_getter(L)
			case "ErrNoProgress":
				return lua_ErrNoProgress_getter(L)
			case "ErrShortBuffer":
				return lua_ErrShortBuffer_getter(L)
			case "ErrShortWrite":
				return lua_ErrShortWrite_getter(L)
			case "ErrUnexpectedEOF":
				return lua_ErrUnexpectedEOF_getter(L)
			case "SeekCurrent":
				return lua_SeekCurrent_getter(L)
			case "SeekEnd":
				return lua_SeekEnd_getter(L)
			case "SeekStart":
				return lua_SeekStart_getter(L)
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
			case "Discard":
				return lua_Discard_setter(L, 3)
			case "EOF":
				return lua_EOF_setter(L, 3)
			case "ErrClosedPipe":
				return lua_ErrClosedPipe_setter(L, 3)
			case "ErrNoProgress":
				return lua_ErrNoProgress_setter(L, 3)
			case "ErrShortBuffer":
				return lua_ErrShortBuffer_setter(L, 3)
			case "ErrShortWrite":
				return lua_ErrShortWrite_setter(L, 3)
			case "ErrUnexpectedEOF":
				return lua_ErrUnexpectedEOF_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Copy", L.NewFunction(lua_Copy))
	tb.RawSetString("CopyBuffer", L.NewFunction(lua_CopyBuffer))
	tb.RawSetString("CopyN", L.NewFunction(lua_CopyN))
	tb.RawSetString("LimitReader", L.NewFunction(lua_LimitReader))
	tb.RawSetString("MultiReader", L.NewFunction(lua_MultiReader))
	tb.RawSetString("MultiWriter", L.NewFunction(lua_MultiWriter))
	tb.RawSetString("NewOffsetWriter", L.NewFunction(lua_NewOffsetWriter))
	tb.RawSetString("NewSectionReader", L.NewFunction(lua_NewSectionReader))
	tb.RawSetString("NopCloser", L.NewFunction(lua_NopCloser))
	tb.RawSetString("Pipe", L.NewFunction(lua_Pipe))
	tb.RawSetString("ReadAll", L.NewFunction(lua_ReadAll))
	tb.RawSetString("ReadAtLeast", L.NewFunction(lua_ReadAtLeast))
	tb.RawSetString("ReadFull", L.NewFunction(lua_ReadFull))
	tb.RawSetString("TeeReader", L.NewFunction(lua_TeeReader))
	tb.RawSetString("WriteString", L.NewFunction(lua_WriteString))

	// 注册所有类型
	registerByteReader(L, tb)
	registerByteScanner(L, tb)
	registerByteWriter(L, tb)
	registerCloser(L, tb)
	registerLimitedReader(L, tb)
	registerOffsetWriter(L, tb)
	registerPipeReader(L, tb)
	registerPipeWriter(L, tb)
	registerReadCloser(L, tb)
	registerReadSeekCloser(L, tb)
	registerReadSeeker(L, tb)
	registerReadWriteCloser(L, tb)
	registerReadWriteSeeker(L, tb)
	registerReadWriter(L, tb)
	registerReader(L, tb)
	registerReaderAt(L, tb)
	registerReaderFrom(L, tb)
	registerRuneReader(L, tb)
	registerRuneScanner(L, tb)
	registerSectionReader(L, tb)
	registerSeeker(L, tb)
	registerStringWriter(L, tb)
	registerWriteCloser(L, tb)
	registerWriteSeeker(L, tb)
	registerWriter(L, tb)
	registerWriterAt(L, tb)
	registerWriterTo(L, tb)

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
//	local mypkg = require("io")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
