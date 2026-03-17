package lua_os

import (
	"io"
	"io/fs"
	"luacodegenerator/pkg/converter"
	"os"
	"syscall"
	"time"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "os"

// ============================================================
//
// # DirEntry - Lua 类型绑定
//
// ============================================================

// Go 类型: os.DirEntry
// Lua 类型: DirEntry
// Metatable 名称: os.DirEntry
// LuaValueToDirEntry 将 Lua 值转换为 Go os.DirEntry 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - os.DirEntry: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDirEntry(L *lua.LState, lv lua.LValue) os.DirEntry {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(os.DirEntry)
	if !ok {
		L.ArgError(1, "is not 'os.DirEntry'")
		return nil
	}
	return obj
}

// DirEntryToLuaValue 将 Go os.DirEntry 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DirEntryToLuaValue(L *lua.LState, obj os.DirEntry) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.DirEntry")
} // registerDirEntry 注册 DirEntry 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDirEntry(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.DirEntry")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDirEntry(L, L.Get(1))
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
		obj := LuaValueToDirEntry(L, L.Get(1))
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
	creatorFunc := func() os.DirEntry { return nil }
	convertFunc := DirEntryToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DirEntry"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DirEntry", tb)
}

// ============================================================
//
// # File - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.File
// Lua 类型: File
// Metatable 名称: os.File
// LuaValueToFile 将 Lua 值转换为 Go *os.File 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.File: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFile(L *lua.LState, lv lua.LValue) *os.File {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.File)
	if !ok {
		L.ArgError(1, "is not '*os.File'")
		return nil
	}
	return obj
}

// FileToLuaValue 将 Go *os.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj *os.File) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.File")
}

func lua_File_Name(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_File_Read(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_ReadAt(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Reader)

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

func lua_File_Write(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_WriteAt(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_WriteTo(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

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

func lua_File_Seek(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_WriteString(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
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

func lua_File_Chmod(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (fs.FileMode)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Chmod(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Chmod'")
	return 0
}

func lua_File_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_File_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
			arg1 = *value
		}

		result1 := obj.SetReadDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadDeadline'")
	return 0
}

func lua_File_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
			arg1 = *value
		}

		result1 := obj.SetWriteDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteDeadline'")
	return 0
}

func lua_File_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

func lua_File_Close(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_File_Chown(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.Chown(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Chown'")
	return 0
}

func lua_File_Truncate(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Truncate(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Truncate'")
	return 0
}

func lua_File_Sync(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Sync()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sync'")
	return 0
}

func lua_File_Chdir(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Chdir()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Chdir'")
	return 0
}

func lua_File_Stat(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Stat()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Stat'")
	return 0
}

// registerFile 注册 File 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFile(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.File")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFile(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				L.Push(L.NewFunction(lua_File_Name))
				return 1
			case "Read":
				L.Push(L.NewFunction(lua_File_Read))
				return 1
			case "ReadAt":
				L.Push(L.NewFunction(lua_File_ReadAt))
				return 1
			case "ReadFrom":
				L.Push(L.NewFunction(lua_File_ReadFrom))
				return 1
			case "Write":
				L.Push(L.NewFunction(lua_File_Write))
				return 1
			case "WriteAt":
				L.Push(L.NewFunction(lua_File_WriteAt))
				return 1
			case "WriteTo":
				L.Push(L.NewFunction(lua_File_WriteTo))
				return 1
			case "Seek":
				L.Push(L.NewFunction(lua_File_Seek))
				return 1
			case "WriteString":
				L.Push(L.NewFunction(lua_File_WriteString))
				return 1
			case "Chmod":
				L.Push(L.NewFunction(lua_File_Chmod))
				return 1
			case "SetDeadline":
				L.Push(L.NewFunction(lua_File_SetDeadline))
				return 1
			case "SetReadDeadline":
				L.Push(L.NewFunction(lua_File_SetReadDeadline))
				return 1
			case "SetWriteDeadline":
				L.Push(L.NewFunction(lua_File_SetWriteDeadline))
				return 1
			case "SyscallConn":
				L.Push(L.NewFunction(lua_File_SyscallConn))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_File_Close))
				return 1
			case "Chown":
				L.Push(L.NewFunction(lua_File_Chown))
				return 1
			case "Truncate":
				L.Push(L.NewFunction(lua_File_Truncate))
				return 1
			case "Sync":
				L.Push(L.NewFunction(lua_File_Sync))
				return 1
			case "Chdir":
				L.Push(L.NewFunction(lua_File_Chdir))
				return 1
			case "Stat":
				L.Push(L.NewFunction(lua_File_Stat))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFile(L, L.Get(1))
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
	creatorFunc := func() *os.File { return new(os.File) }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("File", tb)
}

// ============================================================
//
// # FileInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: os.FileInfo
// Lua 类型: FileInfo
// Metatable 名称: os.FileInfo
// LuaValueToFileInfo 将 Lua 值转换为 Go os.FileInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - os.FileInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileInfo(L *lua.LState, lv lua.LValue) os.FileInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(os.FileInfo)
	if !ok {
		L.ArgError(1, "is not 'os.FileInfo'")
		return nil
	}
	return obj
}

// FileInfoToLuaValue 将 Go os.FileInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileInfoToLuaValue(L *lua.LState, obj os.FileInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.FileInfo")
} // registerFileInfo 注册 FileInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.FileInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFileInfo(L, L.Get(1))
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
		obj := LuaValueToFileInfo(L, L.Get(1))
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
	creatorFunc := func() os.FileInfo { return nil }
	convertFunc := FileInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FileInfo", tb)
}

// ============================================================
//
// # FileMode - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.FileMode
// Lua 类型: FileMode
// Metatable 名称: os.FileMode
// LuaValueToFileMode 将 Lua 值转换为 Go *os.FileMode 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.FileMode: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileMode(L *lua.LState, lv lua.LValue) *os.FileMode {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.FileMode)
	if !ok {
		L.ArgError(1, "is not '*os.FileMode'")
		return nil
	}
	return obj
}

// FileModeToLuaValue 将 Go *os.FileMode 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileModeToLuaValue(L *lua.LState, obj *os.FileMode) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.FileMode")
} // registerFileMode 注册 FileMode 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileMode(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.FileMode")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFileMode(L, L.Get(1))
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
		obj := LuaValueToFileMode(L, L.Get(1))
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
	creatorFunc := func() *os.FileMode { return new(os.FileMode) }
	convertFunc := FileModeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileMode"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FileMode", tb)
}

// ============================================================
//
// # LinkError - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.LinkError
// Lua 类型: LinkError
// Metatable 名称: os.LinkError
// LuaValueToLinkError 将 Lua 值转换为 Go *os.LinkError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.LinkError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLinkError(L *lua.LState, lv lua.LValue) *os.LinkError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.LinkError)
	if !ok {
		L.ArgError(1, "is not '*os.LinkError'")
		return nil
	}
	return obj
}

// LinkErrorToLuaValue 将 Go *os.LinkError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LinkErrorToLuaValue(L *lua.LState, obj *os.LinkError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.LinkError")
}

// lua_LinkError_Op_getter 获取 LinkError.Op 字段值
// Lua 用法: local value = obj.Op
func lua_LinkError_Op_getter(L *lua.LState, obj *os.LinkError) int {
	var Op = lua.LString(obj.Op)
	L.Push(Op)
	return 1
}

// lua_LinkError_Op_setter 设置 LinkError.Op 字段值
// Lua 用法: obj.Op = value
func lua_LinkError_Op_setter(L *lua.LState, obj *os.LinkError, index int) int {
	var Op = (string)(lua.LVAsString(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_LinkError_Old_getter 获取 LinkError.Old 字段值
// Lua 用法: local value = obj.Old
func lua_LinkError_Old_getter(L *lua.LState, obj *os.LinkError) int {
	var Old = lua.LString(obj.Old)
	L.Push(Old)
	return 1
}

// lua_LinkError_Old_setter 设置 LinkError.Old 字段值
// Lua 用法: obj.Old = value
func lua_LinkError_Old_setter(L *lua.LState, obj *os.LinkError, index int) int {
	var Old = (string)(lua.LVAsString(L.Get(index)))
	obj.Old = Old
	return 0
}

// lua_LinkError_New_getter 获取 LinkError.New 字段值
// Lua 用法: local value = obj.New
func lua_LinkError_New_getter(L *lua.LState, obj *os.LinkError) int {
	var New = lua.LString(obj.New)
	L.Push(New)
	return 1
}

// lua_LinkError_New_setter 设置 LinkError.New 字段值
// Lua 用法: obj.New = value
func lua_LinkError_New_setter(L *lua.LState, obj *os.LinkError, index int) int {
	var New = (string)(lua.LVAsString(L.Get(index)))
	obj.New = New
	return 0
}

// lua_LinkError_Err_getter 获取 LinkError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_LinkError_Err_getter(L *lua.LState, obj *os.LinkError) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_LinkError_Err_setter 设置 LinkError.Err 字段值
// Lua 用法: obj.Err = value
func lua_LinkError_Err_setter(L *lua.LState, obj *os.LinkError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

func lua_LinkError_Error(L *lua.LState) int {
	if obj := LuaValueToLinkError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_LinkError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToLinkError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerLinkError 注册 LinkError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLinkError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.LinkError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLinkError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_LinkError_Error))
				return 1
			case "Unwrap":
				L.Push(L.NewFunction(lua_LinkError_Unwrap))
				return 1
			case "Op":
				return lua_LinkError_Op_getter(L, obj)
			case "Old":
				return lua_LinkError_Old_getter(L, obj)
			case "New":
				return lua_LinkError_New_getter(L, obj)
			case "Err":
				return lua_LinkError_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLinkError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Op":
				return lua_LinkError_Op_setter(L, obj, 3)
			case "Old":
				return lua_LinkError_Old_setter(L, obj, 3)
			case "New":
				return lua_LinkError_New_setter(L, obj, 3)
			case "Err":
				return lua_LinkError_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *os.LinkError { return new(os.LinkError) }
	convertFunc := LinkErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LinkError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LinkError", tb)
}

// ============================================================
//
// # PathError - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.PathError
// Lua 类型: PathError
// Metatable 名称: os.PathError
// LuaValueToPathError 将 Lua 值转换为 Go *os.PathError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.PathError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPathError(L *lua.LState, lv lua.LValue) *os.PathError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.PathError)
	if !ok {
		L.ArgError(1, "is not '*os.PathError'")
		return nil
	}
	return obj
}

// PathErrorToLuaValue 将 Go *os.PathError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PathErrorToLuaValue(L *lua.LState, obj *os.PathError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.PathError")
} // registerPathError 注册 PathError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPathError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.PathError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPathError(L, L.Get(1))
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
		obj := LuaValueToPathError(L, L.Get(1))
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
	creatorFunc := func() *os.PathError { return new(os.PathError) }
	convertFunc := PathErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PathError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PathError", tb)
}

// ============================================================
//
// # ProcAttr - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.ProcAttr
// Lua 类型: ProcAttr
// Metatable 名称: os.ProcAttr
// LuaValueToProcAttr 将 Lua 值转换为 Go *os.ProcAttr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.ProcAttr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToProcAttr(L *lua.LState, lv lua.LValue) *os.ProcAttr {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.ProcAttr)
	if !ok {
		L.ArgError(1, "is not '*os.ProcAttr'")
		return nil
	}
	return obj
}

// ProcAttrToLuaValue 将 Go *os.ProcAttr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProcAttrToLuaValue(L *lua.LState, obj *os.ProcAttr) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.ProcAttr")
}

// lua_ProcAttr_Dir_getter 获取 ProcAttr.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_ProcAttr_Dir_getter(L *lua.LState, obj *os.ProcAttr) int {
	var Dir = lua.LString(obj.Dir)
	L.Push(Dir)
	return 1
}

// lua_ProcAttr_Dir_setter 设置 ProcAttr.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_ProcAttr_Dir_setter(L *lua.LState, obj *os.ProcAttr, index int) int {
	var Dir = (string)(lua.LVAsString(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_ProcAttr_Env_getter 获取 ProcAttr.Env 字段值
// Lua 用法: local value = obj.Env
func lua_ProcAttr_Env_getter(L *lua.LState, obj *os.ProcAttr) int {
	var Env = L.NewTable()
	if len(obj.Env) > 0 {
		for _, gv := range obj.Env {
			var Env_item = lua.LString(gv)
			Env.Append(Env_item)
		}
	}
	L.Push(Env)
	return 1
}

// lua_ProcAttr_Env_setter 设置 ProcAttr.Env 字段值
// Lua 用法: obj.Env = value
func lua_ProcAttr_Env_setter(L *lua.LState, obj *os.ProcAttr, index int) int {
	var Env = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Env = append(Env, gv)
		}
	}
	obj.Env = Env
	return 0
}

// lua_ProcAttr_Files_getter 获取 ProcAttr.Files 字段值
// Lua 用法: local value = obj.Files
func lua_ProcAttr_Files_getter(L *lua.LState, obj *os.ProcAttr) int {
	var Files = L.NewTable()
	if len(obj.Files) > 0 {
		for _, gv := range obj.Files {
			var Files_item = FileToLuaValue(L, gv)
			Files.Append(Files_item)
		}
	}
	L.Push(Files)
	return 1
}

// lua_ProcAttr_Files_setter 设置 ProcAttr.Files 字段值
// Lua 用法: obj.Files = value
func lua_ProcAttr_Files_setter(L *lua.LState, obj *os.ProcAttr, index int) int {
	var Files = []*os.File{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *os.File
			if value := LuaValueToFile(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Files = append(Files, gv)
		}
	}
	obj.Files = Files
	return 0
}

// lua_ProcAttr_Sys_getter 获取 ProcAttr.Sys 字段值
// Lua 用法: local value = obj.Sys
func lua_ProcAttr_Sys_getter(L *lua.LState, obj *os.ProcAttr) int {
	var Sys = converter.GoAnyToLuaValue(L, obj.Sys)
	L.Push(Sys)
	return 1
}

// lua_ProcAttr_Sys_setter 设置 ProcAttr.Sys 字段值
// Lua 用法: obj.Sys = value
func lua_ProcAttr_Sys_setter(L *lua.LState, obj *os.ProcAttr, index int) int {
	var Sys = converter.LuaValueToGoAny(L, L.Get(index)).(*syscall.SysProcAttr)
	obj.Sys = Sys
	return 0
}

// registerProcAttr 注册 ProcAttr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProcAttr(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.ProcAttr")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcAttr(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Dir":
				return lua_ProcAttr_Dir_getter(L, obj)
			case "Env":
				return lua_ProcAttr_Env_getter(L, obj)
			case "Files":
				return lua_ProcAttr_Files_getter(L, obj)
			case "Sys":
				return lua_ProcAttr_Sys_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcAttr(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Dir":
				return lua_ProcAttr_Dir_setter(L, obj, 3)
			case "Env":
				return lua_ProcAttr_Env_setter(L, obj, 3)
			case "Files":
				return lua_ProcAttr_Files_setter(L, obj, 3)
			case "Sys":
				return lua_ProcAttr_Sys_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *os.ProcAttr { return new(os.ProcAttr) }
	convertFunc := ProcAttrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ProcAttr"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ProcAttr", tb)
}

// ============================================================
//
// # Process - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.Process
// Lua 类型: Process
// Metatable 名称: os.Process
// LuaValueToProcess 将 Lua 值转换为 Go *os.Process 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.Process: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToProcess(L *lua.LState, lv lua.LValue) *os.Process {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.Process)
	if !ok {
		L.ArgError(1, "is not '*os.Process'")
		return nil
	}
	return obj
}

// ProcessToLuaValue 将 Go *os.Process 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProcessToLuaValue(L *lua.LState, obj *os.Process) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.Process")
}

// lua_Process_Pid_getter 获取 Process.Pid 字段值
// Lua 用法: local value = obj.Pid
func lua_Process_Pid_getter(L *lua.LState, obj *os.Process) int {
	var Pid = lua.LNumber(obj.Pid)
	L.Push(Pid)
	return 1
}

// lua_Process_Pid_setter 设置 Process.Pid 字段值
// Lua 用法: obj.Pid = value
func lua_Process_Pid_setter(L *lua.LState, obj *os.Process, index int) int {
	var Pid = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Pid = Pid
	return 0
}

func lua_Process_Release(L *lua.LState) int {
	if obj := LuaValueToProcess(L, L.Get(1)); obj != nil {

		result1 := obj.Release()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Release'")
	return 0
}

func lua_Process_Kill(L *lua.LState) int {
	if obj := LuaValueToProcess(L, L.Get(1)); obj != nil {

		result1 := obj.Kill()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Kill'")
	return 0
}

func lua_Process_Wait(L *lua.LState) int {
	if obj := LuaValueToProcess(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Wait()

		var lresult1 = ProcessStateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Wait'")
	return 0
}

func lua_Process_Signal(L *lua.LState) int {
	if obj := LuaValueToProcess(L, L.Get(1)); obj != nil {
		var arg1 os.Signal
		if value := LuaValueToSignal(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Signal(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Signal'")
	return 0
}

// registerProcess 注册 Process 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProcess(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.Process")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcess(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Release":
				L.Push(L.NewFunction(lua_Process_Release))
				return 1
			case "Kill":
				L.Push(L.NewFunction(lua_Process_Kill))
				return 1
			case "Wait":
				L.Push(L.NewFunction(lua_Process_Wait))
				return 1
			case "Signal":
				L.Push(L.NewFunction(lua_Process_Signal))
				return 1
			case "Pid":
				return lua_Process_Pid_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcess(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Pid":
				return lua_Process_Pid_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *os.Process { return new(os.Process) }
	convertFunc := ProcessToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Process"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Process", tb)
}

// ============================================================
//
// # ProcessState - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.ProcessState
// Lua 类型: ProcessState
// Metatable 名称: os.ProcessState
// LuaValueToProcessState 将 Lua 值转换为 Go *os.ProcessState 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.ProcessState: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToProcessState(L *lua.LState, lv lua.LValue) *os.ProcessState {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.ProcessState)
	if !ok {
		L.ArgError(1, "is not '*os.ProcessState'")
		return nil
	}
	return obj
}

// ProcessStateToLuaValue 将 Go *os.ProcessState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProcessStateToLuaValue(L *lua.LState, obj *os.ProcessState) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.ProcessState")
}

func lua_ProcessState_Pid(L *lua.LState) int {
	if obj := LuaValueToProcessState(L, L.Get(1)); obj != nil {

		result1 := obj.Pid()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pid'")
	return 0
}

func lua_ProcessState_String(L *lua.LState) int {
	if obj := LuaValueToProcessState(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_ProcessState_ExitCode(L *lua.LState) int {
	if obj := LuaValueToProcessState(L, L.Get(1)); obj != nil {

		result1 := obj.ExitCode()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ExitCode'")
	return 0
}

// registerProcessState 注册 ProcessState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProcessState(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.ProcessState")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcessState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Pid":
				L.Push(L.NewFunction(lua_ProcessState_Pid))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_ProcessState_String))
				return 1
			case "ExitCode":
				L.Push(L.NewFunction(lua_ProcessState_ExitCode))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProcessState(L, L.Get(1))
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
	creatorFunc := func() *os.ProcessState { return new(os.ProcessState) }
	convertFunc := ProcessStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ProcessState"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ProcessState", tb)
}

// ============================================================
//
// # Root - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.Root
// Lua 类型: Root
// Metatable 名称: os.Root
// LuaValueToRoot 将 Lua 值转换为 Go *os.Root 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.Root: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRoot(L *lua.LState, lv lua.LValue) *os.Root {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.Root)
	if !ok {
		L.ArgError(1, "is not '*os.Root'")
		return nil
	}
	return obj
}

// RootToLuaValue 将 Go *os.Root 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RootToLuaValue(L *lua.LState, obj *os.Root) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.Root")
}

func lua_Root_Name(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Root_Close(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_Root_Open(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Open(arg1)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Open'")
	return 0
}

func lua_Root_Create(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Create(arg1)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Create'")
	return 0
}

func lua_Root_OpenFile(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (fs.FileMode)(lua.LVAsNumber(L.Get(4)))

		result1, result2 := obj.OpenFile(arg1, arg2, arg3)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'OpenFile'")
	return 0
}

func lua_Root_OpenRoot(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.OpenRoot(arg1)

		var lresult1 = RootToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'OpenRoot'")
	return 0
}

func lua_Root_Mkdir(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (fs.FileMode)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.Mkdir(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Mkdir'")
	return 0
}

func lua_Root_Remove(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Remove(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Remove'")
	return 0
}

func lua_Root_Stat(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Stat(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Stat'")
	return 0
}

func lua_Root_Lstat(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Lstat(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Lstat'")
	return 0
}

func lua_Root_FS(L *lua.LState) int {
	if obj := LuaValueToRoot(L, L.Get(1)); obj != nil {

		result1 := obj.FS()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FS'")
	return 0
}

// registerRoot 注册 Root 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRoot(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.Root")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRoot(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				L.Push(L.NewFunction(lua_Root_Name))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_Root_Close))
				return 1
			case "Open":
				L.Push(L.NewFunction(lua_Root_Open))
				return 1
			case "Create":
				L.Push(L.NewFunction(lua_Root_Create))
				return 1
			case "OpenFile":
				L.Push(L.NewFunction(lua_Root_OpenFile))
				return 1
			case "OpenRoot":
				L.Push(L.NewFunction(lua_Root_OpenRoot))
				return 1
			case "Mkdir":
				L.Push(L.NewFunction(lua_Root_Mkdir))
				return 1
			case "Remove":
				L.Push(L.NewFunction(lua_Root_Remove))
				return 1
			case "Stat":
				L.Push(L.NewFunction(lua_Root_Stat))
				return 1
			case "Lstat":
				L.Push(L.NewFunction(lua_Root_Lstat))
				return 1
			case "FS":
				L.Push(L.NewFunction(lua_Root_FS))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRoot(L, L.Get(1))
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
	creatorFunc := func() *os.Root { return new(os.Root) }
	convertFunc := RootToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Root"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Root", tb)
}

// ============================================================
//
// # Signal - Lua 类型绑定
//
// ============================================================

// Go 类型: os.Signal
// Lua 类型: Signal
// Metatable 名称: os.Signal
// LuaValueToSignal 将 Lua 值转换为 Go os.Signal 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - os.Signal: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSignal(L *lua.LState, lv lua.LValue) os.Signal {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(os.Signal)
	if !ok {
		L.ArgError(1, "is not 'os.Signal'")
		return nil
	}
	return obj
}

// SignalToLuaValue 将 Go os.Signal 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SignalToLuaValue(L *lua.LState, obj os.Signal) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.Signal")
}

func lua_Signal_String(L *lua.LState) int {
	if obj := LuaValueToSignal(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Signal_Signal(L *lua.LState) int {
	if obj := LuaValueToSignal(L, L.Get(1)); obj != nil {

		obj.Signal()

		return 0
	}
	L.ArgError(1, "does not 'Signal'")
	return 0
}

// registerSignal 注册 Signal 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSignal(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.Signal")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSignal(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Signal_String))
				return 1
			case "Signal":
				L.Push(L.NewFunction(lua_Signal_Signal))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSignal(L, L.Get(1))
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
	creatorFunc := func() os.Signal { return nil }
	convertFunc := SignalToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Signal"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Signal", tb)
}

// ============================================================
//
// # SyscallError - Lua 类型绑定
//
// ============================================================

// Go 类型: *os.SyscallError
// Lua 类型: SyscallError
// Metatable 名称: os.SyscallError
// LuaValueToSyscallError 将 Lua 值转换为 Go *os.SyscallError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *os.SyscallError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSyscallError(L *lua.LState, lv lua.LValue) *os.SyscallError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*os.SyscallError)
	if !ok {
		L.ArgError(1, "is not '*os.SyscallError'")
		return nil
	}
	return obj
}

// SyscallErrorToLuaValue 将 Go *os.SyscallError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SyscallErrorToLuaValue(L *lua.LState, obj *os.SyscallError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "os.SyscallError")
}

// lua_SyscallError_Syscall_getter 获取 SyscallError.Syscall 字段值
// Lua 用法: local value = obj.Syscall
func lua_SyscallError_Syscall_getter(L *lua.LState, obj *os.SyscallError) int {
	var Syscall = lua.LString(obj.Syscall)
	L.Push(Syscall)
	return 1
}

// lua_SyscallError_Syscall_setter 设置 SyscallError.Syscall 字段值
// Lua 用法: obj.Syscall = value
func lua_SyscallError_Syscall_setter(L *lua.LState, obj *os.SyscallError, index int) int {
	var Syscall = (string)(lua.LVAsString(L.Get(index)))
	obj.Syscall = Syscall
	return 0
}

// lua_SyscallError_Err_getter 获取 SyscallError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_SyscallError_Err_getter(L *lua.LState, obj *os.SyscallError) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_SyscallError_Err_setter 设置 SyscallError.Err 字段值
// Lua 用法: obj.Err = value
func lua_SyscallError_Err_setter(L *lua.LState, obj *os.SyscallError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

func lua_SyscallError_Error(L *lua.LState) int {
	if obj := LuaValueToSyscallError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_SyscallError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToSyscallError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

func lua_SyscallError_Timeout(L *lua.LState) int {
	if obj := LuaValueToSyscallError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

// registerSyscallError 注册 SyscallError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSyscallError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("os.SyscallError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSyscallError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_SyscallError_Error))
				return 1
			case "Unwrap":
				L.Push(L.NewFunction(lua_SyscallError_Unwrap))
				return 1
			case "Timeout":
				L.Push(L.NewFunction(lua_SyscallError_Timeout))
				return 1
			case "Syscall":
				return lua_SyscallError_Syscall_getter(L, obj)
			case "Err":
				return lua_SyscallError_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSyscallError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Syscall":
				return lua_SyscallError_Syscall_setter(L, obj, 3)
			case "Err":
				return lua_SyscallError_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *os.SyscallError { return new(os.SyscallError) }
	convertFunc := SyscallErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SyscallError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SyscallError", tb)
}

func lua_Chdir(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.Chdir(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Chmod(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (fs.FileMode)(lua.LVAsNumber(L.Get(2)))

	result1 := os.Chmod(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Chown(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := os.Chown(arg1, arg2, arg3)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Chtimes(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 time.Time
	if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
		arg2 = *value
	}
	var arg3 time.Time
	if value := converter.LuaValueToGoAny(L, L.Get(3)).(*time.Time); value != nil {
		arg3 = *value
	}

	result1 := os.Chtimes(arg1, arg2, arg3)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Clearenv(L *lua.LState) int {

	os.Clearenv()

	return 0
}

func lua_CopyFS(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(fs.FS)

	result1 := os.CopyFS(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Create(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.Create(arg1)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_CreateTemp(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := os.CreateTemp(arg1, arg2)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DirFS(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.DirFS(arg1)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Environ(L *lua.LState) int {

	result1 := os.Environ()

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

func lua_Executable(L *lua.LState) int {

	result1, result2 := os.Executable()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Exit(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	os.Exit(arg1)

	return 0
}

func lua_Expand(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(string) string
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		arg2 = func(a1 string) string {
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (string)(lua.LVAsString(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := os.Expand(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ExpandEnv(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.ExpandEnv(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FindProcess(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := os.FindProcess(arg1)

	var lresult1 = ProcessToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Getegid(L *lua.LState) int {

	result1 := os.Getegid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getenv(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.Getenv(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Geteuid(L *lua.LState) int {

	result1 := os.Geteuid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getgid(L *lua.LState) int {

	result1 := os.Getgid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getgroups(L *lua.LState) int {

	result1, result2 := os.Getgroups()

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LNumber(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Getpagesize(L *lua.LState) int {

	result1 := os.Getpagesize()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getpid(L *lua.LState) int {

	result1 := os.Getpid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getppid(L *lua.LState) int {

	result1 := os.Getppid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getuid(L *lua.LState) int {

	result1 := os.Getuid()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Getwd(L *lua.LState) int {

	result1, result2 := os.Getwd()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Hostname(L *lua.LState) int {

	result1, result2 := os.Hostname()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_IsExist(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))

	result1 := os.IsExist(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsNotExist(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))

	result1 := os.IsNotExist(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPathSeparator(L *lua.LState) int {
	var arg1 = (uint8)(lua.LVAsNumber(L.Get(1)))

	result1 := os.IsPathSeparator(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPermission(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))

	result1 := os.IsPermission(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsTimeout(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))

	result1 := os.IsTimeout(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Lchown(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := os.Lchown(arg1, arg2, arg3)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Link(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := os.Link(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_LookupEnv(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.LookupEnv(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_Lstat(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.Lstat(arg1)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Mkdir(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (fs.FileMode)(lua.LVAsNumber(L.Get(2)))

	result1 := os.Mkdir(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_MkdirAll(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (fs.FileMode)(lua.LVAsNumber(L.Get(2)))

	result1 := os.MkdirAll(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_MkdirTemp(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := os.MkdirTemp(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewFile(L *lua.LState) int {
	var arg1 = (uintptr)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := os.NewFile(arg1, arg2)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewSyscallError(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoError(L, L.Get(2))

	result1 := os.NewSyscallError(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Open(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.Open(arg1)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_OpenFile(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (fs.FileMode)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := os.OpenFile(arg1, arg2, arg3)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_OpenInRoot(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := os.OpenInRoot(arg1, arg2)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_OpenRoot(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.OpenRoot(arg1)

	var lresult1 = RootToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Pipe(L *lua.LState) int {

	result1, result2, result3 := os.Pipe()

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = FileToLuaValue(L, result2)
	L.Push(lresult2)
	var lresult3 = converter.GoErrorToLuaValue(result3)
	L.Push(lresult3)
	return 3
}

func lua_ReadDir(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.ReadDir(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoAnyToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadFile(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.ReadFile(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Readlink(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.Readlink(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Remove(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.Remove(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_RemoveAll(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.RemoveAll(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Rename(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := os.Rename(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_SameFile(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(fs.FileInfo)
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(fs.FileInfo)

	result1 := os.SameFile(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Setenv(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := os.Setenv(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_StartProcess(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []string{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			arg2 = append(arg2, gv)
		}
	}
	var arg3 *os.ProcAttr
	if value := LuaValueToProcAttr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := os.StartProcess(arg1, arg2, arg3)

	var lresult1 = ProcessToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Stat(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := os.Stat(arg1)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Symlink(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := os.Symlink(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_TempDir(L *lua.LState) int {

	result1 := os.TempDir()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Truncate(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := os.Truncate(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Unsetenv(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := os.Unsetenv(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_UserCacheDir(L *lua.LState) int {

	result1, result2 := os.UserCacheDir()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_UserConfigDir(L *lua.LState) int {

	result1, result2 := os.UserConfigDir()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_UserHomeDir(L *lua.LState) int {

	result1, result2 := os.UserHomeDir()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_WriteFile(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))
	var arg3 = (fs.FileMode)(lua.LVAsNumber(L.Get(3)))

	result1 := os.WriteFile(arg1, arg2, arg3)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

// lua_Args_getter 获取 Args 字段值
// Lua 用法: local value = obj.Args
func lua_Args_getter(L *lua.LState) int {
	var Args = L.NewTable()
	if len(os.Args) > 0 {
		for _, gv := range os.Args {
			var Args_item = lua.LString(gv)
			Args.Append(Args_item)
		}
	}
	L.Push(Args)
	return 1
}

// lua_Args_setter 设置 Args 字段值
// Lua 用法: obj.Args = value
func lua_Args_setter(L *lua.LState, index int) int {
	var Args = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Args = append(Args, gv)
		}
	}
	os.Args = Args
	return 0
}

// lua_ErrClosed_getter 获取 ErrClosed 字段值
// Lua 用法: local value = obj.ErrClosed
func lua_ErrClosed_getter(L *lua.LState) int {
	var ErrClosed = converter.GoErrorToLuaValue(os.ErrClosed)
	L.Push(ErrClosed)
	return 1
}

// lua_ErrClosed_setter 设置 ErrClosed 字段值
// Lua 用法: obj.ErrClosed = value
func lua_ErrClosed_setter(L *lua.LState, index int) int {
	var ErrClosed = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrClosed = ErrClosed
	return 0
}

// lua_ErrDeadlineExceeded_getter 获取 ErrDeadlineExceeded 字段值
// Lua 用法: local value = obj.ErrDeadlineExceeded
func lua_ErrDeadlineExceeded_getter(L *lua.LState) int {
	var ErrDeadlineExceeded = converter.GoErrorToLuaValue(os.ErrDeadlineExceeded)
	L.Push(ErrDeadlineExceeded)
	return 1
}

// lua_ErrDeadlineExceeded_setter 设置 ErrDeadlineExceeded 字段值
// Lua 用法: obj.ErrDeadlineExceeded = value
func lua_ErrDeadlineExceeded_setter(L *lua.LState, index int) int {
	var ErrDeadlineExceeded = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrDeadlineExceeded = ErrDeadlineExceeded
	return 0
}

// lua_ErrExist_getter 获取 ErrExist 字段值
// Lua 用法: local value = obj.ErrExist
func lua_ErrExist_getter(L *lua.LState) int {
	var ErrExist = converter.GoErrorToLuaValue(os.ErrExist)
	L.Push(ErrExist)
	return 1
}

// lua_ErrExist_setter 设置 ErrExist 字段值
// Lua 用法: obj.ErrExist = value
func lua_ErrExist_setter(L *lua.LState, index int) int {
	var ErrExist = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrExist = ErrExist
	return 0
}

// lua_ErrInvalid_getter 获取 ErrInvalid 字段值
// Lua 用法: local value = obj.ErrInvalid
func lua_ErrInvalid_getter(L *lua.LState) int {
	var ErrInvalid = converter.GoErrorToLuaValue(os.ErrInvalid)
	L.Push(ErrInvalid)
	return 1
}

// lua_ErrInvalid_setter 设置 ErrInvalid 字段值
// Lua 用法: obj.ErrInvalid = value
func lua_ErrInvalid_setter(L *lua.LState, index int) int {
	var ErrInvalid = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrInvalid = ErrInvalid
	return 0
}

// lua_ErrNoDeadline_getter 获取 ErrNoDeadline 字段值
// Lua 用法: local value = obj.ErrNoDeadline
func lua_ErrNoDeadline_getter(L *lua.LState) int {
	var ErrNoDeadline = converter.GoErrorToLuaValue(os.ErrNoDeadline)
	L.Push(ErrNoDeadline)
	return 1
}

// lua_ErrNoDeadline_setter 设置 ErrNoDeadline 字段值
// Lua 用法: obj.ErrNoDeadline = value
func lua_ErrNoDeadline_setter(L *lua.LState, index int) int {
	var ErrNoDeadline = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrNoDeadline = ErrNoDeadline
	return 0
}

// lua_ErrNotExist_getter 获取 ErrNotExist 字段值
// Lua 用法: local value = obj.ErrNotExist
func lua_ErrNotExist_getter(L *lua.LState) int {
	var ErrNotExist = converter.GoErrorToLuaValue(os.ErrNotExist)
	L.Push(ErrNotExist)
	return 1
}

// lua_ErrNotExist_setter 设置 ErrNotExist 字段值
// Lua 用法: obj.ErrNotExist = value
func lua_ErrNotExist_setter(L *lua.LState, index int) int {
	var ErrNotExist = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrNotExist = ErrNotExist
	return 0
}

// lua_ErrPermission_getter 获取 ErrPermission 字段值
// Lua 用法: local value = obj.ErrPermission
func lua_ErrPermission_getter(L *lua.LState) int {
	var ErrPermission = converter.GoErrorToLuaValue(os.ErrPermission)
	L.Push(ErrPermission)
	return 1
}

// lua_ErrPermission_setter 设置 ErrPermission 字段值
// Lua 用法: obj.ErrPermission = value
func lua_ErrPermission_setter(L *lua.LState, index int) int {
	var ErrPermission = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrPermission = ErrPermission
	return 0
}

// lua_ErrProcessDone_getter 获取 ErrProcessDone 字段值
// Lua 用法: local value = obj.ErrProcessDone
func lua_ErrProcessDone_getter(L *lua.LState) int {
	var ErrProcessDone = converter.GoErrorToLuaValue(os.ErrProcessDone)
	L.Push(ErrProcessDone)
	return 1
}

// lua_ErrProcessDone_setter 设置 ErrProcessDone 字段值
// Lua 用法: obj.ErrProcessDone = value
func lua_ErrProcessDone_setter(L *lua.LState, index int) int {
	var ErrProcessDone = converter.LuaValueToGoError(L, L.Get(index))
	os.ErrProcessDone = ErrProcessDone
	return 0
}

// lua_Interrupt_getter 获取 Interrupt 字段值
// Lua 用法: local value = obj.Interrupt
func lua_Interrupt_getter(L *lua.LState) int {
	var Interrupt = SignalToLuaValue(L, os.Interrupt)
	L.Push(Interrupt)
	return 1
}

// lua_Interrupt_setter 设置 Interrupt 字段值
// Lua 用法: obj.Interrupt = value
func lua_Interrupt_setter(L *lua.LState, index int) int {
	var Interrupt os.Signal
	if value := LuaValueToSignal(L, L.Get(index)); value != nil {
		Interrupt = value
	}
	os.Interrupt = Interrupt
	return 0
}

// lua_Kill_getter 获取 Kill 字段值
// Lua 用法: local value = obj.Kill
func lua_Kill_getter(L *lua.LState) int {
	var Kill = SignalToLuaValue(L, os.Kill)
	L.Push(Kill)
	return 1
}

// lua_Kill_setter 设置 Kill 字段值
// Lua 用法: obj.Kill = value
func lua_Kill_setter(L *lua.LState, index int) int {
	var Kill os.Signal
	if value := LuaValueToSignal(L, L.Get(index)); value != nil {
		Kill = value
	}
	os.Kill = Kill
	return 0
}

// lua_Stderr_getter 获取 Stderr 字段值
// Lua 用法: local value = obj.Stderr
func lua_Stderr_getter(L *lua.LState) int {
	var Stderr = FileToLuaValue(L, os.Stderr)
	L.Push(Stderr)
	return 1
}

// lua_Stderr_setter 设置 Stderr 字段值
// Lua 用法: obj.Stderr = value
func lua_Stderr_setter(L *lua.LState, index int) int {
	var Stderr *os.File
	if value := LuaValueToFile(L, L.Get(index)); value != nil {
		Stderr = value
	}
	os.Stderr = Stderr
	return 0
}

// lua_Stdin_getter 获取 Stdin 字段值
// Lua 用法: local value = obj.Stdin
func lua_Stdin_getter(L *lua.LState) int {
	var Stdin = FileToLuaValue(L, os.Stdin)
	L.Push(Stdin)
	return 1
}

// lua_Stdin_setter 设置 Stdin 字段值
// Lua 用法: obj.Stdin = value
func lua_Stdin_setter(L *lua.LState, index int) int {
	var Stdin *os.File
	if value := LuaValueToFile(L, L.Get(index)); value != nil {
		Stdin = value
	}
	os.Stdin = Stdin
	return 0
}

// lua_Stdout_getter 获取 Stdout 字段值
// Lua 用法: local value = obj.Stdout
func lua_Stdout_getter(L *lua.LState) int {
	var Stdout = FileToLuaValue(L, os.Stdout)
	L.Push(Stdout)
	return 1
}

// lua_Stdout_setter 设置 Stdout 字段值
// Lua 用法: obj.Stdout = value
func lua_Stdout_setter(L *lua.LState, index int) int {
	var Stdout *os.File
	if value := LuaValueToFile(L, L.Get(index)); value != nil {
		Stdout = value
	}
	os.Stdout = Stdout
	return 0
}

// lua_DevNull_getter 获取常量 DevNull 的值
// Lua 用法: local value = mypkg.DevNull
// 注意: 常量只读，无 setter
func lua_DevNull_getter(L *lua.LState) int {
	var DevNull = lua.LString(os.DevNull)
	L.Push(DevNull)
	return 1
}

// lua_ModeAppend_getter 获取常量 ModeAppend 的值
// Lua 用法: local value = mypkg.ModeAppend
// 注意: 常量只读，无 setter
func lua_ModeAppend_getter(L *lua.LState) int {
	var ModeAppend = lua.LNumber(os.ModeAppend)
	L.Push(ModeAppend)
	return 1
}

// lua_ModeCharDevice_getter 获取常量 ModeCharDevice 的值
// Lua 用法: local value = mypkg.ModeCharDevice
// 注意: 常量只读，无 setter
func lua_ModeCharDevice_getter(L *lua.LState) int {
	var ModeCharDevice = lua.LNumber(os.ModeCharDevice)
	L.Push(ModeCharDevice)
	return 1
}

// lua_ModeDevice_getter 获取常量 ModeDevice 的值
// Lua 用法: local value = mypkg.ModeDevice
// 注意: 常量只读，无 setter
func lua_ModeDevice_getter(L *lua.LState) int {
	var ModeDevice = lua.LNumber(os.ModeDevice)
	L.Push(ModeDevice)
	return 1
}

// lua_ModeDir_getter 获取常量 ModeDir 的值
// Lua 用法: local value = mypkg.ModeDir
// 注意: 常量只读，无 setter
func lua_ModeDir_getter(L *lua.LState) int {
	var ModeDir = lua.LNumber(os.ModeDir)
	L.Push(ModeDir)
	return 1
}

// lua_ModeExclusive_getter 获取常量 ModeExclusive 的值
// Lua 用法: local value = mypkg.ModeExclusive
// 注意: 常量只读，无 setter
func lua_ModeExclusive_getter(L *lua.LState) int {
	var ModeExclusive = lua.LNumber(os.ModeExclusive)
	L.Push(ModeExclusive)
	return 1
}

// lua_ModeIrregular_getter 获取常量 ModeIrregular 的值
// Lua 用法: local value = mypkg.ModeIrregular
// 注意: 常量只读，无 setter
func lua_ModeIrregular_getter(L *lua.LState) int {
	var ModeIrregular = lua.LNumber(os.ModeIrregular)
	L.Push(ModeIrregular)
	return 1
}

// lua_ModeNamedPipe_getter 获取常量 ModeNamedPipe 的值
// Lua 用法: local value = mypkg.ModeNamedPipe
// 注意: 常量只读，无 setter
func lua_ModeNamedPipe_getter(L *lua.LState) int {
	var ModeNamedPipe = lua.LNumber(os.ModeNamedPipe)
	L.Push(ModeNamedPipe)
	return 1
}

// lua_ModePerm_getter 获取常量 ModePerm 的值
// Lua 用法: local value = mypkg.ModePerm
// 注意: 常量只读，无 setter
func lua_ModePerm_getter(L *lua.LState) int {
	var ModePerm = lua.LNumber(os.ModePerm)
	L.Push(ModePerm)
	return 1
}

// lua_ModeSetgid_getter 获取常量 ModeSetgid 的值
// Lua 用法: local value = mypkg.ModeSetgid
// 注意: 常量只读，无 setter
func lua_ModeSetgid_getter(L *lua.LState) int {
	var ModeSetgid = lua.LNumber(os.ModeSetgid)
	L.Push(ModeSetgid)
	return 1
}

// lua_ModeSetuid_getter 获取常量 ModeSetuid 的值
// Lua 用法: local value = mypkg.ModeSetuid
// 注意: 常量只读，无 setter
func lua_ModeSetuid_getter(L *lua.LState) int {
	var ModeSetuid = lua.LNumber(os.ModeSetuid)
	L.Push(ModeSetuid)
	return 1
}

// lua_ModeSocket_getter 获取常量 ModeSocket 的值
// Lua 用法: local value = mypkg.ModeSocket
// 注意: 常量只读，无 setter
func lua_ModeSocket_getter(L *lua.LState) int {
	var ModeSocket = lua.LNumber(os.ModeSocket)
	L.Push(ModeSocket)
	return 1
}

// lua_ModeSticky_getter 获取常量 ModeSticky 的值
// Lua 用法: local value = mypkg.ModeSticky
// 注意: 常量只读，无 setter
func lua_ModeSticky_getter(L *lua.LState) int {
	var ModeSticky = lua.LNumber(os.ModeSticky)
	L.Push(ModeSticky)
	return 1
}

// lua_ModeSymlink_getter 获取常量 ModeSymlink 的值
// Lua 用法: local value = mypkg.ModeSymlink
// 注意: 常量只读，无 setter
func lua_ModeSymlink_getter(L *lua.LState) int {
	var ModeSymlink = lua.LNumber(os.ModeSymlink)
	L.Push(ModeSymlink)
	return 1
}

// lua_ModeTemporary_getter 获取常量 ModeTemporary 的值
// Lua 用法: local value = mypkg.ModeTemporary
// 注意: 常量只读，无 setter
func lua_ModeTemporary_getter(L *lua.LState) int {
	var ModeTemporary = lua.LNumber(os.ModeTemporary)
	L.Push(ModeTemporary)
	return 1
}

// lua_ModeType_getter 获取常量 ModeType 的值
// Lua 用法: local value = mypkg.ModeType
// 注意: 常量只读，无 setter
func lua_ModeType_getter(L *lua.LState) int {
	var ModeType = lua.LNumber(os.ModeType)
	L.Push(ModeType)
	return 1
}

// lua_O_APPEND_getter 获取常量 O_APPEND 的值
// Lua 用法: local value = mypkg.O_APPEND
// 注意: 常量只读，无 setter
func lua_O_APPEND_getter(L *lua.LState) int {
	var O_APPEND = lua.LNumber(os.O_APPEND)
	L.Push(O_APPEND)
	return 1
}

// lua_O_CREATE_getter 获取常量 O_CREATE 的值
// Lua 用法: local value = mypkg.O_CREATE
// 注意: 常量只读，无 setter
func lua_O_CREATE_getter(L *lua.LState) int {
	var O_CREATE = lua.LNumber(os.O_CREATE)
	L.Push(O_CREATE)
	return 1
}

// lua_O_EXCL_getter 获取常量 O_EXCL 的值
// Lua 用法: local value = mypkg.O_EXCL
// 注意: 常量只读，无 setter
func lua_O_EXCL_getter(L *lua.LState) int {
	var O_EXCL = lua.LNumber(os.O_EXCL)
	L.Push(O_EXCL)
	return 1
}

// lua_O_RDONLY_getter 获取常量 O_RDONLY 的值
// Lua 用法: local value = mypkg.O_RDONLY
// 注意: 常量只读，无 setter
func lua_O_RDONLY_getter(L *lua.LState) int {
	var O_RDONLY = lua.LNumber(os.O_RDONLY)
	L.Push(O_RDONLY)
	return 1
}

// lua_O_RDWR_getter 获取常量 O_RDWR 的值
// Lua 用法: local value = mypkg.O_RDWR
// 注意: 常量只读，无 setter
func lua_O_RDWR_getter(L *lua.LState) int {
	var O_RDWR = lua.LNumber(os.O_RDWR)
	L.Push(O_RDWR)
	return 1
}

// lua_O_SYNC_getter 获取常量 O_SYNC 的值
// Lua 用法: local value = mypkg.O_SYNC
// 注意: 常量只读，无 setter
func lua_O_SYNC_getter(L *lua.LState) int {
	var O_SYNC = lua.LNumber(os.O_SYNC)
	L.Push(O_SYNC)
	return 1
}

// lua_O_TRUNC_getter 获取常量 O_TRUNC 的值
// Lua 用法: local value = mypkg.O_TRUNC
// 注意: 常量只读，无 setter
func lua_O_TRUNC_getter(L *lua.LState) int {
	var O_TRUNC = lua.LNumber(os.O_TRUNC)
	L.Push(O_TRUNC)
	return 1
}

// lua_O_WRONLY_getter 获取常量 O_WRONLY 的值
// Lua 用法: local value = mypkg.O_WRONLY
// 注意: 常量只读，无 setter
func lua_O_WRONLY_getter(L *lua.LState) int {
	var O_WRONLY = lua.LNumber(os.O_WRONLY)
	L.Push(O_WRONLY)
	return 1
}

// lua_PathListSeparator_getter 获取常量 PathListSeparator 的值
// Lua 用法: local value = mypkg.PathListSeparator
// 注意: 常量只读，无 setter
func lua_PathListSeparator_getter(L *lua.LState) int {
	var PathListSeparator = lua.LNumber(os.PathListSeparator)
	L.Push(PathListSeparator)
	return 1
}

// lua_PathSeparator_getter 获取常量 PathSeparator 的值
// Lua 用法: local value = mypkg.PathSeparator
// 注意: 常量只读，无 setter
func lua_PathSeparator_getter(L *lua.LState) int {
	var PathSeparator = lua.LNumber(os.PathSeparator)
	L.Push(PathSeparator)
	return 1
}

// lua_SEEK_CUR_getter 获取常量 SEEK_CUR 的值
// Lua 用法: local value = mypkg.SEEK_CUR
// 注意: 常量只读，无 setter
func lua_SEEK_CUR_getter(L *lua.LState) int {
	var SEEK_CUR = lua.LNumber(os.SEEK_CUR)
	L.Push(SEEK_CUR)
	return 1
}

// lua_SEEK_END_getter 获取常量 SEEK_END 的值
// Lua 用法: local value = mypkg.SEEK_END
// 注意: 常量只读，无 setter
func lua_SEEK_END_getter(L *lua.LState) int {
	var SEEK_END = lua.LNumber(os.SEEK_END)
	L.Push(SEEK_END)
	return 1
}

// lua_SEEK_SET_getter 获取常量 SEEK_SET 的值
// Lua 用法: local value = mypkg.SEEK_SET
// 注意: 常量只读，无 setter
func lua_SEEK_SET_getter(L *lua.LState) int {
	var SEEK_SET = lua.LNumber(os.SEEK_SET)
	L.Push(SEEK_SET)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("os") 时执行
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
			case "Args":
				return lua_Args_getter(L)
			case "ErrClosed":
				return lua_ErrClosed_getter(L)
			case "ErrDeadlineExceeded":
				return lua_ErrDeadlineExceeded_getter(L)
			case "ErrExist":
				return lua_ErrExist_getter(L)
			case "ErrInvalid":
				return lua_ErrInvalid_getter(L)
			case "ErrNoDeadline":
				return lua_ErrNoDeadline_getter(L)
			case "ErrNotExist":
				return lua_ErrNotExist_getter(L)
			case "ErrPermission":
				return lua_ErrPermission_getter(L)
			case "ErrProcessDone":
				return lua_ErrProcessDone_getter(L)
			case "Interrupt":
				return lua_Interrupt_getter(L)
			case "Kill":
				return lua_Kill_getter(L)
			case "Stderr":
				return lua_Stderr_getter(L)
			case "Stdin":
				return lua_Stdin_getter(L)
			case "Stdout":
				return lua_Stdout_getter(L)
			case "DevNull":
				return lua_DevNull_getter(L)
			case "ModeAppend":
				return lua_ModeAppend_getter(L)
			case "ModeCharDevice":
				return lua_ModeCharDevice_getter(L)
			case "ModeDevice":
				return lua_ModeDevice_getter(L)
			case "ModeDir":
				return lua_ModeDir_getter(L)
			case "ModeExclusive":
				return lua_ModeExclusive_getter(L)
			case "ModeIrregular":
				return lua_ModeIrregular_getter(L)
			case "ModeNamedPipe":
				return lua_ModeNamedPipe_getter(L)
			case "ModePerm":
				return lua_ModePerm_getter(L)
			case "ModeSetgid":
				return lua_ModeSetgid_getter(L)
			case "ModeSetuid":
				return lua_ModeSetuid_getter(L)
			case "ModeSocket":
				return lua_ModeSocket_getter(L)
			case "ModeSticky":
				return lua_ModeSticky_getter(L)
			case "ModeSymlink":
				return lua_ModeSymlink_getter(L)
			case "ModeTemporary":
				return lua_ModeTemporary_getter(L)
			case "ModeType":
				return lua_ModeType_getter(L)
			case "O_APPEND":
				return lua_O_APPEND_getter(L)
			case "O_CREATE":
				return lua_O_CREATE_getter(L)
			case "O_EXCL":
				return lua_O_EXCL_getter(L)
			case "O_RDONLY":
				return lua_O_RDONLY_getter(L)
			case "O_RDWR":
				return lua_O_RDWR_getter(L)
			case "O_SYNC":
				return lua_O_SYNC_getter(L)
			case "O_TRUNC":
				return lua_O_TRUNC_getter(L)
			case "O_WRONLY":
				return lua_O_WRONLY_getter(L)
			case "PathListSeparator":
				return lua_PathListSeparator_getter(L)
			case "PathSeparator":
				return lua_PathSeparator_getter(L)
			case "SEEK_CUR":
				return lua_SEEK_CUR_getter(L)
			case "SEEK_END":
				return lua_SEEK_END_getter(L)
			case "SEEK_SET":
				return lua_SEEK_SET_getter(L)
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
			case "Args":
				return lua_Args_setter(L, 3)
			case "ErrClosed":
				return lua_ErrClosed_setter(L, 3)
			case "ErrDeadlineExceeded":
				return lua_ErrDeadlineExceeded_setter(L, 3)
			case "ErrExist":
				return lua_ErrExist_setter(L, 3)
			case "ErrInvalid":
				return lua_ErrInvalid_setter(L, 3)
			case "ErrNoDeadline":
				return lua_ErrNoDeadline_setter(L, 3)
			case "ErrNotExist":
				return lua_ErrNotExist_setter(L, 3)
			case "ErrPermission":
				return lua_ErrPermission_setter(L, 3)
			case "ErrProcessDone":
				return lua_ErrProcessDone_setter(L, 3)
			case "Interrupt":
				return lua_Interrupt_setter(L, 3)
			case "Kill":
				return lua_Kill_setter(L, 3)
			case "Stderr":
				return lua_Stderr_setter(L, 3)
			case "Stdin":
				return lua_Stdin_setter(L, 3)
			case "Stdout":
				return lua_Stdout_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Chdir", L.NewFunction(lua_Chdir))
	tb.RawSetString("Chmod", L.NewFunction(lua_Chmod))
	tb.RawSetString("Chown", L.NewFunction(lua_Chown))
	tb.RawSetString("Chtimes", L.NewFunction(lua_Chtimes))
	tb.RawSetString("Clearenv", L.NewFunction(lua_Clearenv))
	tb.RawSetString("CopyFS", L.NewFunction(lua_CopyFS))
	tb.RawSetString("Create", L.NewFunction(lua_Create))
	tb.RawSetString("CreateTemp", L.NewFunction(lua_CreateTemp))
	tb.RawSetString("DirFS", L.NewFunction(lua_DirFS))
	tb.RawSetString("Environ", L.NewFunction(lua_Environ))
	tb.RawSetString("Executable", L.NewFunction(lua_Executable))
	tb.RawSetString("Exit", L.NewFunction(lua_Exit))
	tb.RawSetString("Expand", L.NewFunction(lua_Expand))
	tb.RawSetString("ExpandEnv", L.NewFunction(lua_ExpandEnv))
	tb.RawSetString("FindProcess", L.NewFunction(lua_FindProcess))
	tb.RawSetString("Getegid", L.NewFunction(lua_Getegid))
	tb.RawSetString("Getenv", L.NewFunction(lua_Getenv))
	tb.RawSetString("Geteuid", L.NewFunction(lua_Geteuid))
	tb.RawSetString("Getgid", L.NewFunction(lua_Getgid))
	tb.RawSetString("Getgroups", L.NewFunction(lua_Getgroups))
	tb.RawSetString("Getpagesize", L.NewFunction(lua_Getpagesize))
	tb.RawSetString("Getpid", L.NewFunction(lua_Getpid))
	tb.RawSetString("Getppid", L.NewFunction(lua_Getppid))
	tb.RawSetString("Getuid", L.NewFunction(lua_Getuid))
	tb.RawSetString("Getwd", L.NewFunction(lua_Getwd))
	tb.RawSetString("Hostname", L.NewFunction(lua_Hostname))
	tb.RawSetString("IsExist", L.NewFunction(lua_IsExist))
	tb.RawSetString("IsNotExist", L.NewFunction(lua_IsNotExist))
	tb.RawSetString("IsPathSeparator", L.NewFunction(lua_IsPathSeparator))
	tb.RawSetString("IsPermission", L.NewFunction(lua_IsPermission))
	tb.RawSetString("IsTimeout", L.NewFunction(lua_IsTimeout))
	tb.RawSetString("Lchown", L.NewFunction(lua_Lchown))
	tb.RawSetString("Link", L.NewFunction(lua_Link))
	tb.RawSetString("LookupEnv", L.NewFunction(lua_LookupEnv))
	tb.RawSetString("Lstat", L.NewFunction(lua_Lstat))
	tb.RawSetString("Mkdir", L.NewFunction(lua_Mkdir))
	tb.RawSetString("MkdirAll", L.NewFunction(lua_MkdirAll))
	tb.RawSetString("MkdirTemp", L.NewFunction(lua_MkdirTemp))
	tb.RawSetString("NewFile", L.NewFunction(lua_NewFile))
	tb.RawSetString("NewSyscallError", L.NewFunction(lua_NewSyscallError))
	tb.RawSetString("Open", L.NewFunction(lua_Open))
	tb.RawSetString("OpenFile", L.NewFunction(lua_OpenFile))
	tb.RawSetString("OpenInRoot", L.NewFunction(lua_OpenInRoot))
	tb.RawSetString("OpenRoot", L.NewFunction(lua_OpenRoot))
	tb.RawSetString("Pipe", L.NewFunction(lua_Pipe))
	tb.RawSetString("ReadDir", L.NewFunction(lua_ReadDir))
	tb.RawSetString("ReadFile", L.NewFunction(lua_ReadFile))
	tb.RawSetString("Readlink", L.NewFunction(lua_Readlink))
	tb.RawSetString("Remove", L.NewFunction(lua_Remove))
	tb.RawSetString("RemoveAll", L.NewFunction(lua_RemoveAll))
	tb.RawSetString("Rename", L.NewFunction(lua_Rename))
	tb.RawSetString("SameFile", L.NewFunction(lua_SameFile))
	tb.RawSetString("Setenv", L.NewFunction(lua_Setenv))
	tb.RawSetString("StartProcess", L.NewFunction(lua_StartProcess))
	tb.RawSetString("Stat", L.NewFunction(lua_Stat))
	tb.RawSetString("Symlink", L.NewFunction(lua_Symlink))
	tb.RawSetString("TempDir", L.NewFunction(lua_TempDir))
	tb.RawSetString("Truncate", L.NewFunction(lua_Truncate))
	tb.RawSetString("Unsetenv", L.NewFunction(lua_Unsetenv))
	tb.RawSetString("UserCacheDir", L.NewFunction(lua_UserCacheDir))
	tb.RawSetString("UserConfigDir", L.NewFunction(lua_UserConfigDir))
	tb.RawSetString("UserHomeDir", L.NewFunction(lua_UserHomeDir))
	tb.RawSetString("WriteFile", L.NewFunction(lua_WriteFile))

	// 注册所有类型
	registerDirEntry(L, tb)
	registerFile(L, tb)
	registerFileInfo(L, tb)
	registerFileMode(L, tb)
	registerLinkError(L, tb)
	registerPathError(L, tb)
	registerProcAttr(L, tb)
	registerProcess(L, tb)
	registerProcessState(L, tb)
	registerRoot(L, tb)
	registerSignal(L, tb)
	registerSyscallError(L, tb)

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
//	local mypkg = require("os")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
