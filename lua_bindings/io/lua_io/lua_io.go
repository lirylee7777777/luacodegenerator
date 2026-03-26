package lua_io

import (
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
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
	return converter.LuaValueToGoGeneric[io.ByteReader](L, lv)
}

// ByteReaderToLuaValue 将 Go io.ByteReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteReaderToLuaValue(L *lua.LState, obj io.ByteReader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ByteReader_ReadByte(L *lua.LState) int {
	if obj := LuaValueToByteReader(L, L.Get(1)); obj != nil {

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

// registerByteReader 注册 ByteReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerByteReader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ByteReader](L)
	L.SetField(mt, "__metatable", lua.LString("io.ByteReader"))
	getter := map[string]func(L *lua.LState, obj io.ByteReader) lua.LValue{
		"ReadByte": func(L *lua.LState, obj io.ByteReader) lua.LValue { return L.NewFunction(lua_ByteReader_ReadByte) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToByteReader)))

	setter := map[string]func(L *lua.LState, obj io.ByteReader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToByteReader)))

	// 注册构造方法
	creatorFunc := func() io.ByteReader { return nil }
	convertFunc := ByteReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteReader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ByteReader](L) }))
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
	return converter.LuaValueToGoGeneric[io.ByteScanner](L, lv)
}

// ByteScannerToLuaValue 将 Go io.ByteScanner 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteScannerToLuaValue(L *lua.LState, obj io.ByteScanner) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ByteScanner_ReadByte(L *lua.LState) int {
	if obj := LuaValueToByteScanner(L, L.Get(1)); obj != nil {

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

	mt := converter.RegisterTypeMetatable[io.ByteScanner](L)
	L.SetField(mt, "__metatable", lua.LString("io.ByteScanner"))
	getter := map[string]func(L *lua.LState, obj io.ByteScanner) lua.LValue{
		"ReadByte":   func(L *lua.LState, obj io.ByteScanner) lua.LValue { return L.NewFunction(lua_ByteScanner_ReadByte) },
		"UnreadByte": func(L *lua.LState, obj io.ByteScanner) lua.LValue { return L.NewFunction(lua_ByteScanner_UnreadByte) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToByteScanner)))

	setter := map[string]func(L *lua.LState, obj io.ByteScanner, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToByteScanner)))

	// 注册构造方法
	creatorFunc := func() io.ByteScanner { return nil }
	convertFunc := ByteScannerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteScanner"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ByteScanner](L) }))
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
	return converter.LuaValueToGoGeneric[io.ByteWriter](L, lv)
}

// ByteWriterToLuaValue 将 Go io.ByteWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ByteWriterToLuaValue(L *lua.LState, obj io.ByteWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ByteWriter_WriteByte(L *lua.LState) int {
	if obj := LuaValueToByteWriter(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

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

	mt := converter.RegisterTypeMetatable[io.ByteWriter](L)
	L.SetField(mt, "__metatable", lua.LString("io.ByteWriter"))
	getter := map[string]func(L *lua.LState, obj io.ByteWriter) lua.LValue{
		"WriteByte": func(L *lua.LState, obj io.ByteWriter) lua.LValue { return L.NewFunction(lua_ByteWriter_WriteByte) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToByteWriter)))

	setter := map[string]func(L *lua.LState, obj io.ByteWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToByteWriter)))

	// 注册构造方法
	creatorFunc := func() io.ByteWriter { return nil }
	convertFunc := ByteWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ByteWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ByteWriter](L) }))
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
	return converter.LuaValueToGoGeneric[io.Closer](L, lv)
}

// CloserToLuaValue 将 Go io.Closer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CloserToLuaValue(L *lua.LState, obj io.Closer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.Closer](L)
	L.SetField(mt, "__metatable", lua.LString("io.Closer"))
	getter := map[string]func(L *lua.LState, obj io.Closer) lua.LValue{
		"Close": func(L *lua.LState, obj io.Closer) lua.LValue { return L.NewFunction(lua_Closer_Close) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCloser)))

	setter := map[string]func(L *lua.LState, obj io.Closer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCloser)))

	// 注册构造方法
	creatorFunc := func() io.Closer { return nil }
	convertFunc := CloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Closer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.Closer](L) }))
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
	return converter.LuaValueToGoGeneric[*io.LimitedReader](L, lv)
}

// LimitedReaderToLuaValue 将 Go *io.LimitedReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LimitedReaderToLuaValue(L *lua.LState, obj *io.LimitedReader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LimitedReader_N_getter 获取 LimitedReader.N 字段值
// Lua 用法: local value = obj.N
func lua_LimitedReader_N_getter(L *lua.LState, obj *io.LimitedReader) lua.LValue {
	var N = lua.LNumber(obj.N)
	return N
}

// lua_LimitedReader_N_setter 设置 LimitedReader.N 字段值
// Lua 用法: obj.N = value
func lua_LimitedReader_N_setter(L *lua.LState, obj *io.LimitedReader, index int) int {
	var N = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.N = N
	return 0
}

// lua_LimitedReader_R_getter 获取 LimitedReader.R 字段值
// Lua 用法: local value = obj.R
func lua_LimitedReader_R_getter(L *lua.LState, obj *io.LimitedReader) lua.LValue {
	var R = ReaderToLuaValue(L, obj.R)
	return R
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

	mt := converter.RegisterTypeMetatable[*io.LimitedReader](L)
	L.SetField(mt, "__metatable", lua.LString("io.LimitedReader"))
	getter := map[string]func(L *lua.LState, obj *io.LimitedReader) lua.LValue{
		"N":    lua_LimitedReader_N_getter,
		"R":    lua_LimitedReader_R_getter,
		"Read": func(L *lua.LState, obj *io.LimitedReader) lua.LValue { return L.NewFunction(lua_LimitedReader_Read) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLimitedReader)))

	setter := map[string]func(L *lua.LState, obj *io.LimitedReader, idx int) int{
		"N": lua_LimitedReader_N_setter,
		"R": lua_LimitedReader_R_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLimitedReader)))

	// 注册构造方法
	creatorFunc := func() *io.LimitedReader { return new(io.LimitedReader) }
	convertFunc := LimitedReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LimitedReader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*io.LimitedReader](L) }))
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
	return converter.LuaValueToGoGeneric[*io.OffsetWriter](L, lv)
}

// OffsetWriterToLuaValue 将 Go *io.OffsetWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OffsetWriterToLuaValue(L *lua.LState, obj *io.OffsetWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerOffsetWriter 注册 OffsetWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOffsetWriter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*io.OffsetWriter](L)
	L.SetField(mt, "__metatable", lua.LString("io.OffsetWriter"))
	getter := map[string]func(L *lua.LState, obj *io.OffsetWriter) lua.LValue{
		"Seek":    func(L *lua.LState, obj *io.OffsetWriter) lua.LValue { return L.NewFunction(lua_OffsetWriter_Seek) },
		"Write":   func(L *lua.LState, obj *io.OffsetWriter) lua.LValue { return L.NewFunction(lua_OffsetWriter_Write) },
		"WriteAt": func(L *lua.LState, obj *io.OffsetWriter) lua.LValue { return L.NewFunction(lua_OffsetWriter_WriteAt) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToOffsetWriter)))

	setter := map[string]func(L *lua.LState, obj *io.OffsetWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToOffsetWriter)))

	// 注册构造方法
	creatorFunc := func() *io.OffsetWriter { return new(io.OffsetWriter) }
	convertFunc := OffsetWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("OffsetWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*io.OffsetWriter](L) }))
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
	return converter.LuaValueToGoGeneric[*io.PipeReader](L, lv)
}

// PipeReaderToLuaValue 将 Go *io.PipeReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PipeReaderToLuaValue(L *lua.LState, obj *io.PipeReader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerPipeReader 注册 PipeReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPipeReader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*io.PipeReader](L)
	L.SetField(mt, "__metatable", lua.LString("io.PipeReader"))
	getter := map[string]func(L *lua.LState, obj *io.PipeReader) lua.LValue{
		"Close": func(L *lua.LState, obj *io.PipeReader) lua.LValue { return L.NewFunction(lua_PipeReader_Close) },
		"CloseWithError": func(L *lua.LState, obj *io.PipeReader) lua.LValue {
			return L.NewFunction(lua_PipeReader_CloseWithError)
		},
		"Read": func(L *lua.LState, obj *io.PipeReader) lua.LValue { return L.NewFunction(lua_PipeReader_Read) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPipeReader)))

	setter := map[string]func(L *lua.LState, obj *io.PipeReader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPipeReader)))

	// 注册构造方法
	creatorFunc := func() *io.PipeReader { return new(io.PipeReader) }
	convertFunc := PipeReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PipeReader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*io.PipeReader](L) }))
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
	return converter.LuaValueToGoGeneric[*io.PipeWriter](L, lv)
}

// PipeWriterToLuaValue 将 Go *io.PipeWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PipeWriterToLuaValue(L *lua.LState, obj *io.PipeWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerPipeWriter 注册 PipeWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPipeWriter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*io.PipeWriter](L)
	L.SetField(mt, "__metatable", lua.LString("io.PipeWriter"))
	getter := map[string]func(L *lua.LState, obj *io.PipeWriter) lua.LValue{
		"Close": func(L *lua.LState, obj *io.PipeWriter) lua.LValue { return L.NewFunction(lua_PipeWriter_Close) },
		"CloseWithError": func(L *lua.LState, obj *io.PipeWriter) lua.LValue {
			return L.NewFunction(lua_PipeWriter_CloseWithError)
		},
		"Write": func(L *lua.LState, obj *io.PipeWriter) lua.LValue { return L.NewFunction(lua_PipeWriter_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPipeWriter)))

	setter := map[string]func(L *lua.LState, obj *io.PipeWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPipeWriter)))

	// 注册构造方法
	creatorFunc := func() *io.PipeWriter { return new(io.PipeWriter) }
	convertFunc := PipeWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PipeWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*io.PipeWriter](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadCloser](L, lv)
}

// ReadCloserToLuaValue 将 Go io.ReadCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadCloserToLuaValue(L *lua.LState, obj io.ReadCloser) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadCloser_Close(L *lua.LState) int {
	if obj := LuaValueToReadCloser(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_ReadCloser_Read(L *lua.LState) int {
	if obj := LuaValueToReadCloser(L, L.Get(1)); obj != nil {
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

// registerReadCloser 注册 ReadCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadCloser(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadCloser](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadCloser"))
	getter := map[string]func(L *lua.LState, obj io.ReadCloser) lua.LValue{
		"Close": func(L *lua.LState, obj io.ReadCloser) lua.LValue { return L.NewFunction(lua_ReadCloser_Close) },
		"Read":  func(L *lua.LState, obj io.ReadCloser) lua.LValue { return L.NewFunction(lua_ReadCloser_Read) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadCloser)))

	setter := map[string]func(L *lua.LState, obj io.ReadCloser, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadCloser)))

	// 注册构造方法
	creatorFunc := func() io.ReadCloser { return nil }
	convertFunc := ReadCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadCloser"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadCloser](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadSeekCloser](L, lv)
}

// ReadSeekCloserToLuaValue 将 Go io.ReadSeekCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadSeekCloserToLuaValue(L *lua.LState, obj io.ReadSeekCloser) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadSeekCloser_Close(L *lua.LState) int {
	if obj := LuaValueToReadSeekCloser(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_ReadSeekCloser_Read(L *lua.LState) int {
	if obj := LuaValueToReadSeekCloser(L, L.Get(1)); obj != nil {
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

func lua_ReadSeekCloser_Seek(L *lua.LState) int {
	if obj := LuaValueToReadSeekCloser(L, L.Get(1)); obj != nil {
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

// registerReadSeekCloser 注册 ReadSeekCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadSeekCloser(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadSeekCloser](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadSeekCloser"))
	getter := map[string]func(L *lua.LState, obj io.ReadSeekCloser) lua.LValue{
		"Close": func(L *lua.LState, obj io.ReadSeekCloser) lua.LValue { return L.NewFunction(lua_ReadSeekCloser_Close) },
		"Read":  func(L *lua.LState, obj io.ReadSeekCloser) lua.LValue { return L.NewFunction(lua_ReadSeekCloser_Read) },
		"Seek":  func(L *lua.LState, obj io.ReadSeekCloser) lua.LValue { return L.NewFunction(lua_ReadSeekCloser_Seek) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadSeekCloser)))

	setter := map[string]func(L *lua.LState, obj io.ReadSeekCloser, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadSeekCloser)))

	// 注册构造方法
	creatorFunc := func() io.ReadSeekCloser { return nil }
	convertFunc := ReadSeekCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadSeekCloser"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadSeekCloser](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadSeeker](L, lv)
}

// ReadSeekerToLuaValue 将 Go io.ReadSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadSeekerToLuaValue(L *lua.LState, obj io.ReadSeeker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadSeeker_Read(L *lua.LState) int {
	if obj := LuaValueToReadSeeker(L, L.Get(1)); obj != nil {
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

func lua_ReadSeeker_Seek(L *lua.LState) int {
	if obj := LuaValueToReadSeeker(L, L.Get(1)); obj != nil {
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

// registerReadSeeker 注册 ReadSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadSeeker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadSeeker](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadSeeker"))
	getter := map[string]func(L *lua.LState, obj io.ReadSeeker) lua.LValue{
		"Read": func(L *lua.LState, obj io.ReadSeeker) lua.LValue { return L.NewFunction(lua_ReadSeeker_Read) },
		"Seek": func(L *lua.LState, obj io.ReadSeeker) lua.LValue { return L.NewFunction(lua_ReadSeeker_Seek) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadSeeker)))

	setter := map[string]func(L *lua.LState, obj io.ReadSeeker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadSeeker)))

	// 注册构造方法
	creatorFunc := func() io.ReadSeeker { return nil }
	convertFunc := ReadSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadSeeker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadSeeker](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadWriteCloser](L, lv)
}

// ReadWriteCloserToLuaValue 将 Go io.ReadWriteCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriteCloserToLuaValue(L *lua.LState, obj io.ReadWriteCloser) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadWriteCloser_Close(L *lua.LState) int {
	if obj := LuaValueToReadWriteCloser(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_ReadWriteCloser_Read(L *lua.LState) int {
	if obj := LuaValueToReadWriteCloser(L, L.Get(1)); obj != nil {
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

func lua_ReadWriteCloser_Write(L *lua.LState) int {
	if obj := LuaValueToReadWriteCloser(L, L.Get(1)); obj != nil {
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

// registerReadWriteCloser 注册 ReadWriteCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriteCloser(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadWriteCloser](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadWriteCloser"))
	getter := map[string]func(L *lua.LState, obj io.ReadWriteCloser) lua.LValue{
		"Close": func(L *lua.LState, obj io.ReadWriteCloser) lua.LValue {
			return L.NewFunction(lua_ReadWriteCloser_Close)
		},
		"Read": func(L *lua.LState, obj io.ReadWriteCloser) lua.LValue { return L.NewFunction(lua_ReadWriteCloser_Read) },
		"Write": func(L *lua.LState, obj io.ReadWriteCloser) lua.LValue {
			return L.NewFunction(lua_ReadWriteCloser_Write)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadWriteCloser)))

	setter := map[string]func(L *lua.LState, obj io.ReadWriteCloser, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadWriteCloser)))

	// 注册构造方法
	creatorFunc := func() io.ReadWriteCloser { return nil }
	convertFunc := ReadWriteCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriteCloser"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadWriteCloser](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadWriteSeeker](L, lv)
}

// ReadWriteSeekerToLuaValue 将 Go io.ReadWriteSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriteSeekerToLuaValue(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadWriteSeeker_Read(L *lua.LState) int {
	if obj := LuaValueToReadWriteSeeker(L, L.Get(1)); obj != nil {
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

func lua_ReadWriteSeeker_Seek(L *lua.LState) int {
	if obj := LuaValueToReadWriteSeeker(L, L.Get(1)); obj != nil {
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

func lua_ReadWriteSeeker_Write(L *lua.LState) int {
	if obj := LuaValueToReadWriteSeeker(L, L.Get(1)); obj != nil {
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

// registerReadWriteSeeker 注册 ReadWriteSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriteSeeker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadWriteSeeker](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadWriteSeeker"))
	getter := map[string]func(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue{
		"Read": func(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue { return L.NewFunction(lua_ReadWriteSeeker_Read) },
		"Seek": func(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue { return L.NewFunction(lua_ReadWriteSeeker_Seek) },
		"Write": func(L *lua.LState, obj io.ReadWriteSeeker) lua.LValue {
			return L.NewFunction(lua_ReadWriteSeeker_Write)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadWriteSeeker)))

	setter := map[string]func(L *lua.LState, obj io.ReadWriteSeeker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadWriteSeeker)))

	// 注册构造方法
	creatorFunc := func() io.ReadWriteSeeker { return nil }
	convertFunc := ReadWriteSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriteSeeker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadWriteSeeker](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReadWriter](L, lv)
}

// ReadWriterToLuaValue 将 Go io.ReadWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadWriterToLuaValue(L *lua.LState, obj io.ReadWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadWriter_Read(L *lua.LState) int {
	if obj := LuaValueToReadWriter(L, L.Get(1)); obj != nil {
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

func lua_ReadWriter_Write(L *lua.LState) int {
	if obj := LuaValueToReadWriter(L, L.Get(1)); obj != nil {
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

// registerReadWriter 注册 ReadWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadWriter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.ReadWriter](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReadWriter"))
	getter := map[string]func(L *lua.LState, obj io.ReadWriter) lua.LValue{
		"Read":  func(L *lua.LState, obj io.ReadWriter) lua.LValue { return L.NewFunction(lua_ReadWriter_Read) },
		"Write": func(L *lua.LState, obj io.ReadWriter) lua.LValue { return L.NewFunction(lua_ReadWriter_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadWriter)))

	setter := map[string]func(L *lua.LState, obj io.ReadWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadWriter)))

	// 注册构造方法
	creatorFunc := func() io.ReadWriter { return nil }
	convertFunc := ReadWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReadWriter](L) }))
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
	return converter.LuaValueToGoGeneric[io.Reader](L, lv)
}

// ReaderToLuaValue 将 Go io.Reader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderToLuaValue(L *lua.LState, obj io.Reader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.Reader](L)
	L.SetField(mt, "__metatable", lua.LString("io.Reader"))
	getter := map[string]func(L *lua.LState, obj io.Reader) lua.LValue{
		"Read": func(L *lua.LState, obj io.Reader) lua.LValue { return L.NewFunction(lua_Reader_Read) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReader)))

	setter := map[string]func(L *lua.LState, obj io.Reader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReader)))

	// 注册构造方法
	creatorFunc := func() io.Reader { return nil }
	convertFunc := ReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Reader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.Reader](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReaderAt](L, lv)
}

// ReaderAtToLuaValue 将 Go io.ReaderAt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderAtToLuaValue(L *lua.LState, obj io.ReaderAt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.ReaderAt](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReaderAt"))
	getter := map[string]func(L *lua.LState, obj io.ReaderAt) lua.LValue{
		"ReadAt": func(L *lua.LState, obj io.ReaderAt) lua.LValue { return L.NewFunction(lua_ReaderAt_ReadAt) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReaderAt)))

	setter := map[string]func(L *lua.LState, obj io.ReaderAt, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReaderAt)))

	// 注册构造方法
	creatorFunc := func() io.ReaderAt { return nil }
	convertFunc := ReaderAtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReaderAt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReaderAt](L) }))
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
	return converter.LuaValueToGoGeneric[io.ReaderFrom](L, lv)
}

// ReaderFromToLuaValue 将 Go io.ReaderFrom 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderFromToLuaValue(L *lua.LState, obj io.ReaderFrom) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.ReaderFrom](L)
	L.SetField(mt, "__metatable", lua.LString("io.ReaderFrom"))
	getter := map[string]func(L *lua.LState, obj io.ReaderFrom) lua.LValue{
		"ReadFrom": func(L *lua.LState, obj io.ReaderFrom) lua.LValue { return L.NewFunction(lua_ReaderFrom_ReadFrom) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReaderFrom)))

	setter := map[string]func(L *lua.LState, obj io.ReaderFrom, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReaderFrom)))

	// 注册构造方法
	creatorFunc := func() io.ReaderFrom { return nil }
	convertFunc := ReaderFromToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReaderFrom"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.ReaderFrom](L) }))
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
	return converter.LuaValueToGoGeneric[io.RuneReader](L, lv)
}

// RuneReaderToLuaValue 将 Go io.RuneReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RuneReaderToLuaValue(L *lua.LState, obj io.RuneReader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.RuneReader](L)
	L.SetField(mt, "__metatable", lua.LString("io.RuneReader"))
	getter := map[string]func(L *lua.LState, obj io.RuneReader) lua.LValue{
		"ReadRune": func(L *lua.LState, obj io.RuneReader) lua.LValue { return L.NewFunction(lua_RuneReader_ReadRune) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRuneReader)))

	setter := map[string]func(L *lua.LState, obj io.RuneReader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRuneReader)))

	// 注册构造方法
	creatorFunc := func() io.RuneReader { return nil }
	convertFunc := RuneReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RuneReader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.RuneReader](L) }))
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
	return converter.LuaValueToGoGeneric[io.RuneScanner](L, lv)
}

// RuneScannerToLuaValue 将 Go io.RuneScanner 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RuneScannerToLuaValue(L *lua.LState, obj io.RuneScanner) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_RuneScanner_ReadRune(L *lua.LState) int {
	if obj := LuaValueToRuneScanner(L, L.Get(1)); obj != nil {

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

	mt := converter.RegisterTypeMetatable[io.RuneScanner](L)
	L.SetField(mt, "__metatable", lua.LString("io.RuneScanner"))
	getter := map[string]func(L *lua.LState, obj io.RuneScanner) lua.LValue{
		"ReadRune":   func(L *lua.LState, obj io.RuneScanner) lua.LValue { return L.NewFunction(lua_RuneScanner_ReadRune) },
		"UnreadRune": func(L *lua.LState, obj io.RuneScanner) lua.LValue { return L.NewFunction(lua_RuneScanner_UnreadRune) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRuneScanner)))

	setter := map[string]func(L *lua.LState, obj io.RuneScanner, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRuneScanner)))

	// 注册构造方法
	creatorFunc := func() io.RuneScanner { return nil }
	convertFunc := RuneScannerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RuneScanner"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.RuneScanner](L) }))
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
	return converter.LuaValueToGoGeneric[*io.SectionReader](L, lv)
}

// SectionReaderToLuaValue 将 Go *io.SectionReader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SectionReaderToLuaValue(L *lua.LState, obj *io.SectionReader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerSectionReader 注册 SectionReader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSectionReader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*io.SectionReader](L)
	L.SetField(mt, "__metatable", lua.LString("io.SectionReader"))
	getter := map[string]func(L *lua.LState, obj *io.SectionReader) lua.LValue{
		"Outer":  func(L *lua.LState, obj *io.SectionReader) lua.LValue { return L.NewFunction(lua_SectionReader_Outer) },
		"Read":   func(L *lua.LState, obj *io.SectionReader) lua.LValue { return L.NewFunction(lua_SectionReader_Read) },
		"ReadAt": func(L *lua.LState, obj *io.SectionReader) lua.LValue { return L.NewFunction(lua_SectionReader_ReadAt) },
		"Seek":   func(L *lua.LState, obj *io.SectionReader) lua.LValue { return L.NewFunction(lua_SectionReader_Seek) },
		"Size":   func(L *lua.LState, obj *io.SectionReader) lua.LValue { return L.NewFunction(lua_SectionReader_Size) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSectionReader)))

	setter := map[string]func(L *lua.LState, obj *io.SectionReader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSectionReader)))

	// 注册构造方法
	creatorFunc := func() *io.SectionReader { return new(io.SectionReader) }
	convertFunc := SectionReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SectionReader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*io.SectionReader](L) }))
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
	return converter.LuaValueToGoGeneric[io.Seeker](L, lv)
}

// SeekerToLuaValue 将 Go io.Seeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SeekerToLuaValue(L *lua.LState, obj io.Seeker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.Seeker](L)
	L.SetField(mt, "__metatable", lua.LString("io.Seeker"))
	getter := map[string]func(L *lua.LState, obj io.Seeker) lua.LValue{
		"Seek": func(L *lua.LState, obj io.Seeker) lua.LValue { return L.NewFunction(lua_Seeker_Seek) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSeeker)))

	setter := map[string]func(L *lua.LState, obj io.Seeker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSeeker)))

	// 注册构造方法
	creatorFunc := func() io.Seeker { return nil }
	convertFunc := SeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Seeker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.Seeker](L) }))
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
	return converter.LuaValueToGoGeneric[io.StringWriter](L, lv)
}

// StringWriterToLuaValue 将 Go io.StringWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StringWriterToLuaValue(L *lua.LState, obj io.StringWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.StringWriter](L)
	L.SetField(mt, "__metatable", lua.LString("io.StringWriter"))
	getter := map[string]func(L *lua.LState, obj io.StringWriter) lua.LValue{
		"WriteString": func(L *lua.LState, obj io.StringWriter) lua.LValue {
			return L.NewFunction(lua_StringWriter_WriteString)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStringWriter)))

	setter := map[string]func(L *lua.LState, obj io.StringWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStringWriter)))

	// 注册构造方法
	creatorFunc := func() io.StringWriter { return nil }
	convertFunc := StringWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StringWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.StringWriter](L) }))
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
	return converter.LuaValueToGoGeneric[io.WriteCloser](L, lv)
}

// WriteCloserToLuaValue 将 Go io.WriteCloser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriteCloserToLuaValue(L *lua.LState, obj io.WriteCloser) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_WriteCloser_Close(L *lua.LState) int {
	if obj := LuaValueToWriteCloser(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_WriteCloser_Write(L *lua.LState) int {
	if obj := LuaValueToWriteCloser(L, L.Get(1)); obj != nil {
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

// registerWriteCloser 注册 WriteCloser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriteCloser(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.WriteCloser](L)
	L.SetField(mt, "__metatable", lua.LString("io.WriteCloser"))
	getter := map[string]func(L *lua.LState, obj io.WriteCloser) lua.LValue{
		"Close": func(L *lua.LState, obj io.WriteCloser) lua.LValue { return L.NewFunction(lua_WriteCloser_Close) },
		"Write": func(L *lua.LState, obj io.WriteCloser) lua.LValue { return L.NewFunction(lua_WriteCloser_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWriteCloser)))

	setter := map[string]func(L *lua.LState, obj io.WriteCloser, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWriteCloser)))

	// 注册构造方法
	creatorFunc := func() io.WriteCloser { return nil }
	convertFunc := WriteCloserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriteCloser"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.WriteCloser](L) }))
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
	return converter.LuaValueToGoGeneric[io.WriteSeeker](L, lv)
}

// WriteSeekerToLuaValue 将 Go io.WriteSeeker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriteSeekerToLuaValue(L *lua.LState, obj io.WriteSeeker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_WriteSeeker_Seek(L *lua.LState) int {
	if obj := LuaValueToWriteSeeker(L, L.Get(1)); obj != nil {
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

func lua_WriteSeeker_Write(L *lua.LState) int {
	if obj := LuaValueToWriteSeeker(L, L.Get(1)); obj != nil {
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

// registerWriteSeeker 注册 WriteSeeker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWriteSeeker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[io.WriteSeeker](L)
	L.SetField(mt, "__metatable", lua.LString("io.WriteSeeker"))
	getter := map[string]func(L *lua.LState, obj io.WriteSeeker) lua.LValue{
		"Seek":  func(L *lua.LState, obj io.WriteSeeker) lua.LValue { return L.NewFunction(lua_WriteSeeker_Seek) },
		"Write": func(L *lua.LState, obj io.WriteSeeker) lua.LValue { return L.NewFunction(lua_WriteSeeker_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWriteSeeker)))

	setter := map[string]func(L *lua.LState, obj io.WriteSeeker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWriteSeeker)))

	// 注册构造方法
	creatorFunc := func() io.WriteSeeker { return nil }
	convertFunc := WriteSeekerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriteSeeker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.WriteSeeker](L) }))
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
	return converter.LuaValueToGoGeneric[io.Writer](L, lv)
}

// WriterToLuaValue 将 Go io.Writer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterToLuaValue(L *lua.LState, obj io.Writer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.Writer](L)
	L.SetField(mt, "__metatable", lua.LString("io.Writer"))
	getter := map[string]func(L *lua.LState, obj io.Writer) lua.LValue{
		"Write": func(L *lua.LState, obj io.Writer) lua.LValue { return L.NewFunction(lua_Writer_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWriter)))

	setter := map[string]func(L *lua.LState, obj io.Writer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWriter)))

	// 注册构造方法
	creatorFunc := func() io.Writer { return nil }
	convertFunc := WriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Writer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.Writer](L) }))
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
	return converter.LuaValueToGoGeneric[io.WriterAt](L, lv)
}

// WriterAtToLuaValue 将 Go io.WriterAt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterAtToLuaValue(L *lua.LState, obj io.WriterAt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.WriterAt](L)
	L.SetField(mt, "__metatable", lua.LString("io.WriterAt"))
	getter := map[string]func(L *lua.LState, obj io.WriterAt) lua.LValue{
		"WriteAt": func(L *lua.LState, obj io.WriterAt) lua.LValue { return L.NewFunction(lua_WriterAt_WriteAt) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWriterAt)))

	setter := map[string]func(L *lua.LState, obj io.WriterAt, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWriterAt)))

	// 注册构造方法
	creatorFunc := func() io.WriterAt { return nil }
	convertFunc := WriterAtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriterAt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.WriterAt](L) }))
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
	return converter.LuaValueToGoGeneric[io.WriterTo](L, lv)
}

// WriterToToLuaValue 将 Go io.WriterTo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WriterToToLuaValue(L *lua.LState, obj io.WriterTo) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[io.WriterTo](L)
	L.SetField(mt, "__metatable", lua.LString("io.WriterTo"))
	getter := map[string]func(L *lua.LState, obj io.WriterTo) lua.LValue{
		"WriteTo": func(L *lua.LState, obj io.WriterTo) lua.LValue { return L.NewFunction(lua_WriterTo_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWriterTo)))

	setter := map[string]func(L *lua.LState, obj io.WriterTo, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWriterTo)))

	// 注册构造方法
	creatorFunc := func() io.WriterTo { return nil }
	convertFunc := WriterToToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WriterTo"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[io.WriterTo](L) }))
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
func lua_Discard_getter(L *lua.LState) lua.LValue {
	var Discard = WriterToLuaValue(L, io.Discard)
	return Discard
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
func lua_EOF_getter(L *lua.LState) lua.LValue {
	var EOF = converter.GoErrorToLuaValue(io.EOF)
	return EOF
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
func lua_ErrClosedPipe_getter(L *lua.LState) lua.LValue {
	var ErrClosedPipe = converter.GoErrorToLuaValue(io.ErrClosedPipe)
	return ErrClosedPipe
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
func lua_ErrNoProgress_getter(L *lua.LState) lua.LValue {
	var ErrNoProgress = converter.GoErrorToLuaValue(io.ErrNoProgress)
	return ErrNoProgress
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
func lua_ErrShortBuffer_getter(L *lua.LState) lua.LValue {
	var ErrShortBuffer = converter.GoErrorToLuaValue(io.ErrShortBuffer)
	return ErrShortBuffer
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
func lua_ErrShortWrite_getter(L *lua.LState) lua.LValue {
	var ErrShortWrite = converter.GoErrorToLuaValue(io.ErrShortWrite)
	return ErrShortWrite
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
func lua_ErrUnexpectedEOF_getter(L *lua.LState) lua.LValue {
	var ErrUnexpectedEOF = converter.GoErrorToLuaValue(io.ErrUnexpectedEOF)
	return ErrUnexpectedEOF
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
func lua_SeekCurrent_getter(L *lua.LState) lua.LValue {
	var SeekCurrent = lua.LNumber(io.SeekCurrent)
	return SeekCurrent
}

// lua_SeekEnd_getter 获取常量 SeekEnd 的值
// Lua 用法: local value = mypkg.SeekEnd
// 注意: 常量只读，无 setter
func lua_SeekEnd_getter(L *lua.LState) lua.LValue {
	var SeekEnd = lua.LNumber(io.SeekEnd)
	return SeekEnd
}

// lua_SeekStart_getter 获取常量 SeekStart 的值
// Lua 用法: local value = mypkg.SeekStart
// 注意: 常量只读，无 setter
func lua_SeekStart_getter(L *lua.LState) lua.LValue {
	var SeekStart = lua.LNumber(io.SeekStart)
	return SeekStart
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
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"Discard":          lua_Discard_getter,
		"EOF":              lua_EOF_getter,
		"ErrClosedPipe":    lua_ErrClosedPipe_getter,
		"ErrNoProgress":    lua_ErrNoProgress_getter,
		"ErrShortBuffer":   lua_ErrShortBuffer_getter,
		"ErrShortWrite":    lua_ErrShortWrite_getter,
		"ErrUnexpectedEOF": lua_ErrUnexpectedEOF_getter,
		"SeekCurrent":      lua_SeekCurrent_getter,
		"SeekEnd":          lua_SeekEnd_getter,
		"SeekStart":        lua_SeekStart_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"Discard":          lua_Discard_setter,
		"EOF":              lua_EOF_setter,
		"ErrClosedPipe":    lua_ErrClosedPipe_setter,
		"ErrNoProgress":    lua_ErrNoProgress_setter,
		"ErrShortBuffer":   lua_ErrShortBuffer_setter,
		"ErrShortWrite":    lua_ErrShortWrite_setter,
		"ErrUnexpectedEOF": lua_ErrUnexpectedEOF_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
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
//	local mypkg = require("io")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
