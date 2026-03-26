package lua_fs

import (
	"io/fs"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "fs"

// ============================================================
//
// # DirEntry - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.DirEntry
// Lua 类型: DirEntry
// Metatable 名称: fs.DirEntry
// LuaValueToDirEntry 将 Lua 值转换为 Go fs.DirEntry 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.DirEntry: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDirEntry(L *lua.LState, lv lua.LValue) fs.DirEntry {
	return converter.LuaValueToGoGeneric[fs.DirEntry](L, lv)
}

// DirEntryToLuaValue 将 Go fs.DirEntry 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DirEntryToLuaValue(L *lua.LState, obj fs.DirEntry) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_DirEntry_Info(L *lua.LState) int {
	if obj := LuaValueToDirEntry(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Info()

		var lresult1 = FileInfoToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Info'")
	return 0
}

func lua_DirEntry_IsDir(L *lua.LState) int {
	if obj := LuaValueToDirEntry(L, L.Get(1)); obj != nil {

		result1 := obj.IsDir()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsDir'")
	return 0
}

func lua_DirEntry_Name(L *lua.LState) int {
	if obj := LuaValueToDirEntry(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_DirEntry_Type(L *lua.LState) int {
	if obj := LuaValueToDirEntry(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerDirEntry 注册 DirEntry 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDirEntry(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.DirEntry](L)
	L.SetField(mt, "__metatable", lua.LString("fs.DirEntry"))
	getter := map[string]func(L *lua.LState, obj fs.DirEntry) lua.LValue{
		"Info":  func(L *lua.LState, obj fs.DirEntry) lua.LValue { return L.NewFunction(lua_DirEntry_Info) },
		"IsDir": func(L *lua.LState, obj fs.DirEntry) lua.LValue { return L.NewFunction(lua_DirEntry_IsDir) },
		"Name":  func(L *lua.LState, obj fs.DirEntry) lua.LValue { return L.NewFunction(lua_DirEntry_Name) },
		"Type":  func(L *lua.LState, obj fs.DirEntry) lua.LValue { return L.NewFunction(lua_DirEntry_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDirEntry)))

	setter := map[string]func(L *lua.LState, obj fs.DirEntry, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDirEntry)))

	// 注册构造方法
	creatorFunc := func() fs.DirEntry { return nil }
	convertFunc := DirEntryToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DirEntry"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.DirEntry](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DirEntry", tb)
}

// ============================================================
//
// # FS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.FS
// Lua 类型: FS
// Metatable 名称: fs.FS
// LuaValueToFS 将 Lua 值转换为 Go fs.FS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.FS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFS(L *lua.LState, lv lua.LValue) fs.FS {
	return converter.LuaValueToGoGeneric[fs.FS](L, lv)
}

// FSToLuaValue 将 Go fs.FS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FSToLuaValue(L *lua.LState, obj fs.FS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FS_Open(L *lua.LState) int {
	if obj := LuaValueToFS(L, L.Get(1)); obj != nil {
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

// registerFS 注册 FS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.FS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.FS"))
	getter := map[string]func(L *lua.LState, obj fs.FS) lua.LValue{
		"Open": func(L *lua.LState, obj fs.FS) lua.LValue { return L.NewFunction(lua_FS_Open) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFS)))

	setter := map[string]func(L *lua.LState, obj fs.FS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFS)))

	// 注册构造方法
	creatorFunc := func() fs.FS { return nil }
	convertFunc := FSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.FS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FS", tb)
}

// ============================================================
//
// # File - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.File
// Lua 类型: File
// Metatable 名称: fs.File
// LuaValueToFile 将 Lua 值转换为 Go fs.File 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.File: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFile(L *lua.LState, lv lua.LValue) fs.File {
	return converter.LuaValueToGoGeneric[fs.File](L, lv)
}

// FileToLuaValue 将 Go fs.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj fs.File) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

func lua_File_Stat(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Stat()

		var lresult1 = FileInfoToLuaValue(L, result1)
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

	mt := converter.RegisterTypeMetatable[fs.File](L)
	L.SetField(mt, "__metatable", lua.LString("fs.File"))
	getter := map[string]func(L *lua.LState, obj fs.File) lua.LValue{
		"Close": func(L *lua.LState, obj fs.File) lua.LValue { return L.NewFunction(lua_File_Close) },
		"Read":  func(L *lua.LState, obj fs.File) lua.LValue { return L.NewFunction(lua_File_Read) },
		"Stat":  func(L *lua.LState, obj fs.File) lua.LValue { return L.NewFunction(lua_File_Stat) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFile)))

	setter := map[string]func(L *lua.LState, obj fs.File, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFile)))

	// 注册构造方法
	creatorFunc := func() fs.File { return nil }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.File](L) }))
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

// Go 类型: fs.FileInfo
// Lua 类型: FileInfo
// Metatable 名称: fs.FileInfo
// LuaValueToFileInfo 将 Lua 值转换为 Go fs.FileInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.FileInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileInfo(L *lua.LState, lv lua.LValue) fs.FileInfo {
	return converter.LuaValueToGoGeneric[fs.FileInfo](L, lv)
}

// FileInfoToLuaValue 将 Go fs.FileInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileInfoToLuaValue(L *lua.LState, obj fs.FileInfo) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FileInfo_IsDir(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.IsDir()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsDir'")
	return 0
}

func lua_FileInfo_ModTime(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.ModTime()

		var lresult1 = converter.GoGenericToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ModTime'")
	return 0
}

func lua_FileInfo_Mode(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.Mode()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Mode'")
	return 0
}

func lua_FileInfo_Name(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_FileInfo_Size(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_FileInfo_Sys(L *lua.LState) int {
	if obj := LuaValueToFileInfo(L, L.Get(1)); obj != nil {

		result1 := obj.Sys()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sys'")
	return 0
}

// registerFileInfo 注册 FileInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileInfo(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.FileInfo](L)
	L.SetField(mt, "__metatable", lua.LString("fs.FileInfo"))
	getter := map[string]func(L *lua.LState, obj fs.FileInfo) lua.LValue{
		"IsDir":   func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_IsDir) },
		"ModTime": func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_ModTime) },
		"Mode":    func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_Mode) },
		"Name":    func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_Name) },
		"Size":    func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_Size) },
		"Sys":     func(L *lua.LState, obj fs.FileInfo) lua.LValue { return L.NewFunction(lua_FileInfo_Sys) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFileInfo)))

	setter := map[string]func(L *lua.LState, obj fs.FileInfo, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFileInfo)))

	// 注册构造方法
	creatorFunc := func() fs.FileInfo { return nil }
	convertFunc := FileInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileInfo"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.FileInfo](L) }))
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

// Go 类型: *fs.FileMode
// Lua 类型: FileMode
// Metatable 名称: fs.FileMode
// LuaValueToFileMode 将 Lua 值转换为 Go *fs.FileMode 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *fs.FileMode: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileMode(L *lua.LState, lv lua.LValue) *fs.FileMode {
	return converter.LuaValueToGoGeneric[*fs.FileMode](L, lv)
}

// FileModeToLuaValue 将 Go *fs.FileMode 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileModeToLuaValue(L *lua.LState, obj *fs.FileMode) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FileMode_IsDir(L *lua.LState) int {
	if obj := LuaValueToFileMode(L, L.Get(1)); obj != nil {

		result1 := obj.IsDir()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsDir'")
	return 0
}

func lua_FileMode_IsRegular(L *lua.LState) int {
	if obj := LuaValueToFileMode(L, L.Get(1)); obj != nil {

		result1 := obj.IsRegular()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsRegular'")
	return 0
}

func lua_FileMode_Perm(L *lua.LState) int {
	if obj := LuaValueToFileMode(L, L.Get(1)); obj != nil {

		result1 := obj.Perm()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Perm'")
	return 0
}

func lua_FileMode_String(L *lua.LState) int {
	if obj := LuaValueToFileMode(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_FileMode_Type(L *lua.LState) int {
	if obj := LuaValueToFileMode(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerFileMode 注册 FileMode 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileMode(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*fs.FileMode](L)
	L.SetField(mt, "__metatable", lua.LString("fs.FileMode"))
	getter := map[string]func(L *lua.LState, obj *fs.FileMode) lua.LValue{
		"IsDir":     func(L *lua.LState, obj *fs.FileMode) lua.LValue { return L.NewFunction(lua_FileMode_IsDir) },
		"IsRegular": func(L *lua.LState, obj *fs.FileMode) lua.LValue { return L.NewFunction(lua_FileMode_IsRegular) },
		"Perm":      func(L *lua.LState, obj *fs.FileMode) lua.LValue { return L.NewFunction(lua_FileMode_Perm) },
		"String":    func(L *lua.LState, obj *fs.FileMode) lua.LValue { return L.NewFunction(lua_FileMode_String) },
		"Type":      func(L *lua.LState, obj *fs.FileMode) lua.LValue { return L.NewFunction(lua_FileMode_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFileMode)))

	setter := map[string]func(L *lua.LState, obj *fs.FileMode, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFileMode)))

	// 注册构造方法
	creatorFunc := func() *fs.FileMode { return new(fs.FileMode) }
	convertFunc := FileModeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileMode"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*fs.FileMode](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FileMode", tb)
}

// ============================================================
//
// # GlobFS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.GlobFS
// Lua 类型: GlobFS
// Metatable 名称: fs.GlobFS
// LuaValueToGlobFS 将 Lua 值转换为 Go fs.GlobFS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.GlobFS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGlobFS(L *lua.LState, lv lua.LValue) fs.GlobFS {
	return converter.LuaValueToGoGeneric[fs.GlobFS](L, lv)
}

// GlobFSToLuaValue 将 Go fs.GlobFS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GlobFSToLuaValue(L *lua.LState, obj fs.GlobFS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_GlobFS_Glob(L *lua.LState) int {
	if obj := LuaValueToGlobFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Glob(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Glob'")
	return 0
}

func lua_GlobFS_Open(L *lua.LState) int {
	if obj := LuaValueToGlobFS(L, L.Get(1)); obj != nil {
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

// registerGlobFS 注册 GlobFS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGlobFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.GlobFS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.GlobFS"))
	getter := map[string]func(L *lua.LState, obj fs.GlobFS) lua.LValue{
		"Glob": func(L *lua.LState, obj fs.GlobFS) lua.LValue { return L.NewFunction(lua_GlobFS_Glob) },
		"Open": func(L *lua.LState, obj fs.GlobFS) lua.LValue { return L.NewFunction(lua_GlobFS_Open) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToGlobFS)))

	setter := map[string]func(L *lua.LState, obj fs.GlobFS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToGlobFS)))

	// 注册构造方法
	creatorFunc := func() fs.GlobFS { return nil }
	convertFunc := GlobFSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("GlobFS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.GlobFS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("GlobFS", tb)
}

// ============================================================
//
// # PathError - Lua 类型绑定
//
// ============================================================

// Go 类型: *fs.PathError
// Lua 类型: PathError
// Metatable 名称: fs.PathError
// LuaValueToPathError 将 Lua 值转换为 Go *fs.PathError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *fs.PathError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPathError(L *lua.LState, lv lua.LValue) *fs.PathError {
	return converter.LuaValueToGoGeneric[*fs.PathError](L, lv)
}

// PathErrorToLuaValue 将 Go *fs.PathError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PathErrorToLuaValue(L *lua.LState, obj *fs.PathError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_PathError_Err_getter 获取 PathError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_PathError_Err_getter(L *lua.LState, obj *fs.PathError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_PathError_Err_setter 设置 PathError.Err 字段值
// Lua 用法: obj.Err = value
func lua_PathError_Err_setter(L *lua.LState, obj *fs.PathError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_PathError_Op_getter 获取 PathError.Op 字段值
// Lua 用法: local value = obj.Op
func lua_PathError_Op_getter(L *lua.LState, obj *fs.PathError) lua.LValue {
	var Op = lua.LString(obj.Op)
	return Op
}

// lua_PathError_Op_setter 设置 PathError.Op 字段值
// Lua 用法: obj.Op = value
func lua_PathError_Op_setter(L *lua.LState, obj *fs.PathError, index int) int {
	var Op = (string)(lua.LVAsString(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_PathError_Path_getter 获取 PathError.Path 字段值
// Lua 用法: local value = obj.Path
func lua_PathError_Path_getter(L *lua.LState, obj *fs.PathError) lua.LValue {
	var Path = lua.LString(obj.Path)
	return Path
}

// lua_PathError_Path_setter 设置 PathError.Path 字段值
// Lua 用法: obj.Path = value
func lua_PathError_Path_setter(L *lua.LState, obj *fs.PathError, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

func lua_PathError_Error(L *lua.LState) int {
	if obj := LuaValueToPathError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_PathError_Timeout(L *lua.LState) int {
	if obj := LuaValueToPathError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

func lua_PathError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToPathError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerPathError 注册 PathError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPathError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*fs.PathError](L)
	L.SetField(mt, "__metatable", lua.LString("fs.PathError"))
	getter := map[string]func(L *lua.LState, obj *fs.PathError) lua.LValue{
		"Err":     lua_PathError_Err_getter,
		"Op":      lua_PathError_Op_getter,
		"Path":    lua_PathError_Path_getter,
		"Error":   func(L *lua.LState, obj *fs.PathError) lua.LValue { return L.NewFunction(lua_PathError_Error) },
		"Timeout": func(L *lua.LState, obj *fs.PathError) lua.LValue { return L.NewFunction(lua_PathError_Timeout) },
		"Unwrap":  func(L *lua.LState, obj *fs.PathError) lua.LValue { return L.NewFunction(lua_PathError_Unwrap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPathError)))

	setter := map[string]func(L *lua.LState, obj *fs.PathError, idx int) int{
		"Err":  lua_PathError_Err_setter,
		"Op":   lua_PathError_Op_setter,
		"Path": lua_PathError_Path_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPathError)))

	// 注册构造方法
	creatorFunc := func() *fs.PathError { return new(fs.PathError) }
	convertFunc := PathErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PathError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*fs.PathError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PathError", tb)
}

// ============================================================
//
// # ReadDirFS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.ReadDirFS
// Lua 类型: ReadDirFS
// Metatable 名称: fs.ReadDirFS
// LuaValueToReadDirFS 将 Lua 值转换为 Go fs.ReadDirFS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.ReadDirFS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadDirFS(L *lua.LState, lv lua.LValue) fs.ReadDirFS {
	return converter.LuaValueToGoGeneric[fs.ReadDirFS](L, lv)
}

// ReadDirFSToLuaValue 将 Go fs.ReadDirFS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadDirFSToLuaValue(L *lua.LState, obj fs.ReadDirFS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadDirFS_Open(L *lua.LState) int {
	if obj := LuaValueToReadDirFS(L, L.Get(1)); obj != nil {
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

func lua_ReadDirFS_ReadDir(L *lua.LState) int {
	if obj := LuaValueToReadDirFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ReadDir(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = DirEntryToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadDir'")
	return 0
}

// registerReadDirFS 注册 ReadDirFS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadDirFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.ReadDirFS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.ReadDirFS"))
	getter := map[string]func(L *lua.LState, obj fs.ReadDirFS) lua.LValue{
		"Open":    func(L *lua.LState, obj fs.ReadDirFS) lua.LValue { return L.NewFunction(lua_ReadDirFS_Open) },
		"ReadDir": func(L *lua.LState, obj fs.ReadDirFS) lua.LValue { return L.NewFunction(lua_ReadDirFS_ReadDir) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadDirFS)))

	setter := map[string]func(L *lua.LState, obj fs.ReadDirFS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadDirFS)))

	// 注册构造方法
	creatorFunc := func() fs.ReadDirFS { return nil }
	convertFunc := ReadDirFSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadDirFS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.ReadDirFS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadDirFS", tb)
}

// ============================================================
//
// # ReadDirFile - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.ReadDirFile
// Lua 类型: ReadDirFile
// Metatable 名称: fs.ReadDirFile
// LuaValueToReadDirFile 将 Lua 值转换为 Go fs.ReadDirFile 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.ReadDirFile: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadDirFile(L *lua.LState, lv lua.LValue) fs.ReadDirFile {
	return converter.LuaValueToGoGeneric[fs.ReadDirFile](L, lv)
}

// ReadDirFileToLuaValue 将 Go fs.ReadDirFile 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadDirFileToLuaValue(L *lua.LState, obj fs.ReadDirFile) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadDirFile_Close(L *lua.LState) int {
	if obj := LuaValueToReadDirFile(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_ReadDirFile_Read(L *lua.LState) int {
	if obj := LuaValueToReadDirFile(L, L.Get(1)); obj != nil {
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

func lua_ReadDirFile_ReadDir(L *lua.LState) int {
	if obj := LuaValueToReadDirFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.ReadDir(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = DirEntryToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadDir'")
	return 0
}

func lua_ReadDirFile_Stat(L *lua.LState) int {
	if obj := LuaValueToReadDirFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Stat()

		var lresult1 = FileInfoToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Stat'")
	return 0
}

// registerReadDirFile 注册 ReadDirFile 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadDirFile(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.ReadDirFile](L)
	L.SetField(mt, "__metatable", lua.LString("fs.ReadDirFile"))
	getter := map[string]func(L *lua.LState, obj fs.ReadDirFile) lua.LValue{
		"Close":   func(L *lua.LState, obj fs.ReadDirFile) lua.LValue { return L.NewFunction(lua_ReadDirFile_Close) },
		"Read":    func(L *lua.LState, obj fs.ReadDirFile) lua.LValue { return L.NewFunction(lua_ReadDirFile_Read) },
		"ReadDir": func(L *lua.LState, obj fs.ReadDirFile) lua.LValue { return L.NewFunction(lua_ReadDirFile_ReadDir) },
		"Stat":    func(L *lua.LState, obj fs.ReadDirFile) lua.LValue { return L.NewFunction(lua_ReadDirFile_Stat) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadDirFile)))

	setter := map[string]func(L *lua.LState, obj fs.ReadDirFile, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadDirFile)))

	// 注册构造方法
	creatorFunc := func() fs.ReadDirFile { return nil }
	convertFunc := ReadDirFileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadDirFile"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.ReadDirFile](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadDirFile", tb)
}

// ============================================================
//
// # ReadFileFS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.ReadFileFS
// Lua 类型: ReadFileFS
// Metatable 名称: fs.ReadFileFS
// LuaValueToReadFileFS 将 Lua 值转换为 Go fs.ReadFileFS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.ReadFileFS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReadFileFS(L *lua.LState, lv lua.LValue) fs.ReadFileFS {
	return converter.LuaValueToGoGeneric[fs.ReadFileFS](L, lv)
}

// ReadFileFSToLuaValue 将 Go fs.ReadFileFS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReadFileFSToLuaValue(L *lua.LState, obj fs.ReadFileFS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ReadFileFS_Open(L *lua.LState) int {
	if obj := LuaValueToReadFileFS(L, L.Get(1)); obj != nil {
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

func lua_ReadFileFS_ReadFile(L *lua.LState) int {
	if obj := LuaValueToReadFileFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ReadFile(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadFile'")
	return 0
}

// registerReadFileFS 注册 ReadFileFS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReadFileFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.ReadFileFS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.ReadFileFS"))
	getter := map[string]func(L *lua.LState, obj fs.ReadFileFS) lua.LValue{
		"Open":     func(L *lua.LState, obj fs.ReadFileFS) lua.LValue { return L.NewFunction(lua_ReadFileFS_Open) },
		"ReadFile": func(L *lua.LState, obj fs.ReadFileFS) lua.LValue { return L.NewFunction(lua_ReadFileFS_ReadFile) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReadFileFS)))

	setter := map[string]func(L *lua.LState, obj fs.ReadFileFS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReadFileFS)))

	// 注册构造方法
	creatorFunc := func() fs.ReadFileFS { return nil }
	convertFunc := ReadFileFSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReadFileFS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.ReadFileFS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReadFileFS", tb)
}

// ============================================================
//
// # StatFS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.StatFS
// Lua 类型: StatFS
// Metatable 名称: fs.StatFS
// LuaValueToStatFS 将 Lua 值转换为 Go fs.StatFS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.StatFS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStatFS(L *lua.LState, lv lua.LValue) fs.StatFS {
	return converter.LuaValueToGoGeneric[fs.StatFS](L, lv)
}

// StatFSToLuaValue 将 Go fs.StatFS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StatFSToLuaValue(L *lua.LState, obj fs.StatFS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_StatFS_Open(L *lua.LState) int {
	if obj := LuaValueToStatFS(L, L.Get(1)); obj != nil {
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

func lua_StatFS_Stat(L *lua.LState) int {
	if obj := LuaValueToStatFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Stat(arg1)

		var lresult1 = FileInfoToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Stat'")
	return 0
}

// registerStatFS 注册 StatFS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStatFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.StatFS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.StatFS"))
	getter := map[string]func(L *lua.LState, obj fs.StatFS) lua.LValue{
		"Open": func(L *lua.LState, obj fs.StatFS) lua.LValue { return L.NewFunction(lua_StatFS_Open) },
		"Stat": func(L *lua.LState, obj fs.StatFS) lua.LValue { return L.NewFunction(lua_StatFS_Stat) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStatFS)))

	setter := map[string]func(L *lua.LState, obj fs.StatFS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStatFS)))

	// 注册构造方法
	creatorFunc := func() fs.StatFS { return nil }
	convertFunc := StatFSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StatFS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.StatFS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StatFS", tb)
}

// ============================================================
//
// # SubFS - Lua 类型绑定
//
// ============================================================

// Go 类型: fs.SubFS
// Lua 类型: SubFS
// Metatable 名称: fs.SubFS
// LuaValueToSubFS 将 Lua 值转换为 Go fs.SubFS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fs.SubFS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSubFS(L *lua.LState, lv lua.LValue) fs.SubFS {
	return converter.LuaValueToGoGeneric[fs.SubFS](L, lv)
}

// SubFSToLuaValue 将 Go fs.SubFS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SubFSToLuaValue(L *lua.LState, obj fs.SubFS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_SubFS_Open(L *lua.LState) int {
	if obj := LuaValueToSubFS(L, L.Get(1)); obj != nil {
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

func lua_SubFS_Sub(L *lua.LState) int {
	if obj := LuaValueToSubFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Sub(arg1)

		var lresult1 = FSToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Sub'")
	return 0
}

// registerSubFS 注册 SubFS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSubFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[fs.SubFS](L)
	L.SetField(mt, "__metatable", lua.LString("fs.SubFS"))
	getter := map[string]func(L *lua.LState, obj fs.SubFS) lua.LValue{
		"Open": func(L *lua.LState, obj fs.SubFS) lua.LValue { return L.NewFunction(lua_SubFS_Open) },
		"Sub":  func(L *lua.LState, obj fs.SubFS) lua.LValue { return L.NewFunction(lua_SubFS_Sub) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSubFS)))

	setter := map[string]func(L *lua.LState, obj fs.SubFS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSubFS)))

	// 注册构造方法
	creatorFunc := func() fs.SubFS { return nil }
	convertFunc := SubFSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SubFS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[fs.SubFS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SubFS", tb)
}

func lua_FileInfoToDirEntry(L *lua.LState) int {
	var arg1 fs.FileInfo
	if value := LuaValueToFileInfo(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := fs.FileInfoToDirEntry(arg1)

	var lresult1 = DirEntryToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatDirEntry(L *lua.LState) int {
	var arg1 fs.DirEntry
	if value := LuaValueToDirEntry(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := fs.FormatDirEntry(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatFileInfo(L *lua.LState) int {
	var arg1 fs.FileInfo
	if value := LuaValueToFileInfo(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := fs.FormatFileInfo(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Glob(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := fs.Glob(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadDir(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := fs.ReadDir(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = DirEntryToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadFile(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := fs.ReadFile(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Stat(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := fs.Stat(arg1, arg2)

	var lresult1 = FileInfoToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Sub(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := fs.Sub(arg1, arg2)

	var lresult1 = FSToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ValidPath(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := fs.ValidPath(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_WalkDir(L *lua.LState) int {
	var arg1 fs.FS
	if value := LuaValueToFS(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 fs.WalkDirFunc
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 string, a2 fs.DirEntry, a3 error) error {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = DirEntryToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = converter.GoErrorToLuaValue(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	result1 := fs.WalkDir(arg1, arg2, arg3)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

// lua_ErrClosed_getter 获取 ErrClosed 字段值
// Lua 用法: local value = obj.ErrClosed
func lua_ErrClosed_getter(L *lua.LState) lua.LValue {
	var ErrClosed = converter.GoErrorToLuaValue(fs.ErrClosed)
	return ErrClosed
}

// lua_ErrClosed_setter 设置 ErrClosed 字段值
// Lua 用法: obj.ErrClosed = value
func lua_ErrClosed_setter(L *lua.LState, index int) int {
	var ErrClosed = converter.LuaValueToGoError(L, L.Get(index))
	fs.ErrClosed = ErrClosed
	return 0
}

// lua_ErrExist_getter 获取 ErrExist 字段值
// Lua 用法: local value = obj.ErrExist
func lua_ErrExist_getter(L *lua.LState) lua.LValue {
	var ErrExist = converter.GoErrorToLuaValue(fs.ErrExist)
	return ErrExist
}

// lua_ErrExist_setter 设置 ErrExist 字段值
// Lua 用法: obj.ErrExist = value
func lua_ErrExist_setter(L *lua.LState, index int) int {
	var ErrExist = converter.LuaValueToGoError(L, L.Get(index))
	fs.ErrExist = ErrExist
	return 0
}

// lua_ErrInvalid_getter 获取 ErrInvalid 字段值
// Lua 用法: local value = obj.ErrInvalid
func lua_ErrInvalid_getter(L *lua.LState) lua.LValue {
	var ErrInvalid = converter.GoErrorToLuaValue(fs.ErrInvalid)
	return ErrInvalid
}

// lua_ErrInvalid_setter 设置 ErrInvalid 字段值
// Lua 用法: obj.ErrInvalid = value
func lua_ErrInvalid_setter(L *lua.LState, index int) int {
	var ErrInvalid = converter.LuaValueToGoError(L, L.Get(index))
	fs.ErrInvalid = ErrInvalid
	return 0
}

// lua_ErrNotExist_getter 获取 ErrNotExist 字段值
// Lua 用法: local value = obj.ErrNotExist
func lua_ErrNotExist_getter(L *lua.LState) lua.LValue {
	var ErrNotExist = converter.GoErrorToLuaValue(fs.ErrNotExist)
	return ErrNotExist
}

// lua_ErrNotExist_setter 设置 ErrNotExist 字段值
// Lua 用法: obj.ErrNotExist = value
func lua_ErrNotExist_setter(L *lua.LState, index int) int {
	var ErrNotExist = converter.LuaValueToGoError(L, L.Get(index))
	fs.ErrNotExist = ErrNotExist
	return 0
}

// lua_ErrPermission_getter 获取 ErrPermission 字段值
// Lua 用法: local value = obj.ErrPermission
func lua_ErrPermission_getter(L *lua.LState) lua.LValue {
	var ErrPermission = converter.GoErrorToLuaValue(fs.ErrPermission)
	return ErrPermission
}

// lua_ErrPermission_setter 设置 ErrPermission 字段值
// Lua 用法: obj.ErrPermission = value
func lua_ErrPermission_setter(L *lua.LState, index int) int {
	var ErrPermission = converter.LuaValueToGoError(L, L.Get(index))
	fs.ErrPermission = ErrPermission
	return 0
}

// lua_SkipAll_getter 获取 SkipAll 字段值
// Lua 用法: local value = obj.SkipAll
func lua_SkipAll_getter(L *lua.LState) lua.LValue {
	var SkipAll = converter.GoErrorToLuaValue(fs.SkipAll)
	return SkipAll
}

// lua_SkipAll_setter 设置 SkipAll 字段值
// Lua 用法: obj.SkipAll = value
func lua_SkipAll_setter(L *lua.LState, index int) int {
	var SkipAll = converter.LuaValueToGoError(L, L.Get(index))
	fs.SkipAll = SkipAll
	return 0
}

// lua_SkipDir_getter 获取 SkipDir 字段值
// Lua 用法: local value = obj.SkipDir
func lua_SkipDir_getter(L *lua.LState) lua.LValue {
	var SkipDir = converter.GoErrorToLuaValue(fs.SkipDir)
	return SkipDir
}

// lua_SkipDir_setter 设置 SkipDir 字段值
// Lua 用法: obj.SkipDir = value
func lua_SkipDir_setter(L *lua.LState, index int) int {
	var SkipDir = converter.LuaValueToGoError(L, L.Get(index))
	fs.SkipDir = SkipDir
	return 0
}

// lua_ModeAppend_getter 获取常量 ModeAppend 的值
// Lua 用法: local value = mypkg.ModeAppend
// 注意: 常量只读，无 setter
func lua_ModeAppend_getter(L *lua.LState) lua.LValue {
	var ModeAppend = lua.LNumber(fs.ModeAppend)
	return ModeAppend
}

// lua_ModeCharDevice_getter 获取常量 ModeCharDevice 的值
// Lua 用法: local value = mypkg.ModeCharDevice
// 注意: 常量只读，无 setter
func lua_ModeCharDevice_getter(L *lua.LState) lua.LValue {
	var ModeCharDevice = lua.LNumber(fs.ModeCharDevice)
	return ModeCharDevice
}

// lua_ModeDevice_getter 获取常量 ModeDevice 的值
// Lua 用法: local value = mypkg.ModeDevice
// 注意: 常量只读，无 setter
func lua_ModeDevice_getter(L *lua.LState) lua.LValue {
	var ModeDevice = lua.LNumber(fs.ModeDevice)
	return ModeDevice
}

// lua_ModeDir_getter 获取常量 ModeDir 的值
// Lua 用法: local value = mypkg.ModeDir
// 注意: 常量只读，无 setter
func lua_ModeDir_getter(L *lua.LState) lua.LValue {
	var ModeDir = lua.LNumber(fs.ModeDir)
	return ModeDir
}

// lua_ModeExclusive_getter 获取常量 ModeExclusive 的值
// Lua 用法: local value = mypkg.ModeExclusive
// 注意: 常量只读，无 setter
func lua_ModeExclusive_getter(L *lua.LState) lua.LValue {
	var ModeExclusive = lua.LNumber(fs.ModeExclusive)
	return ModeExclusive
}

// lua_ModeIrregular_getter 获取常量 ModeIrregular 的值
// Lua 用法: local value = mypkg.ModeIrregular
// 注意: 常量只读，无 setter
func lua_ModeIrregular_getter(L *lua.LState) lua.LValue {
	var ModeIrregular = lua.LNumber(fs.ModeIrregular)
	return ModeIrregular
}

// lua_ModeNamedPipe_getter 获取常量 ModeNamedPipe 的值
// Lua 用法: local value = mypkg.ModeNamedPipe
// 注意: 常量只读，无 setter
func lua_ModeNamedPipe_getter(L *lua.LState) lua.LValue {
	var ModeNamedPipe = lua.LNumber(fs.ModeNamedPipe)
	return ModeNamedPipe
}

// lua_ModePerm_getter 获取常量 ModePerm 的值
// Lua 用法: local value = mypkg.ModePerm
// 注意: 常量只读，无 setter
func lua_ModePerm_getter(L *lua.LState) lua.LValue {
	var ModePerm = lua.LNumber(fs.ModePerm)
	return ModePerm
}

// lua_ModeSetgid_getter 获取常量 ModeSetgid 的值
// Lua 用法: local value = mypkg.ModeSetgid
// 注意: 常量只读，无 setter
func lua_ModeSetgid_getter(L *lua.LState) lua.LValue {
	var ModeSetgid = lua.LNumber(fs.ModeSetgid)
	return ModeSetgid
}

// lua_ModeSetuid_getter 获取常量 ModeSetuid 的值
// Lua 用法: local value = mypkg.ModeSetuid
// 注意: 常量只读，无 setter
func lua_ModeSetuid_getter(L *lua.LState) lua.LValue {
	var ModeSetuid = lua.LNumber(fs.ModeSetuid)
	return ModeSetuid
}

// lua_ModeSocket_getter 获取常量 ModeSocket 的值
// Lua 用法: local value = mypkg.ModeSocket
// 注意: 常量只读，无 setter
func lua_ModeSocket_getter(L *lua.LState) lua.LValue {
	var ModeSocket = lua.LNumber(fs.ModeSocket)
	return ModeSocket
}

// lua_ModeSticky_getter 获取常量 ModeSticky 的值
// Lua 用法: local value = mypkg.ModeSticky
// 注意: 常量只读，无 setter
func lua_ModeSticky_getter(L *lua.LState) lua.LValue {
	var ModeSticky = lua.LNumber(fs.ModeSticky)
	return ModeSticky
}

// lua_ModeSymlink_getter 获取常量 ModeSymlink 的值
// Lua 用法: local value = mypkg.ModeSymlink
// 注意: 常量只读，无 setter
func lua_ModeSymlink_getter(L *lua.LState) lua.LValue {
	var ModeSymlink = lua.LNumber(fs.ModeSymlink)
	return ModeSymlink
}

// lua_ModeTemporary_getter 获取常量 ModeTemporary 的值
// Lua 用法: local value = mypkg.ModeTemporary
// 注意: 常量只读，无 setter
func lua_ModeTemporary_getter(L *lua.LState) lua.LValue {
	var ModeTemporary = lua.LNumber(fs.ModeTemporary)
	return ModeTemporary
}

// lua_ModeType_getter 获取常量 ModeType 的值
// Lua 用法: local value = mypkg.ModeType
// 注意: 常量只读，无 setter
func lua_ModeType_getter(L *lua.LState) lua.LValue {
	var ModeType = lua.LNumber(fs.ModeType)
	return ModeType
}

// loader 模块加载函数
// 当 Lua 调用 require("fs") 时执行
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
		"ErrClosed":      lua_ErrClosed_getter,
		"ErrExist":       lua_ErrExist_getter,
		"ErrInvalid":     lua_ErrInvalid_getter,
		"ErrNotExist":    lua_ErrNotExist_getter,
		"ErrPermission":  lua_ErrPermission_getter,
		"SkipAll":        lua_SkipAll_getter,
		"SkipDir":        lua_SkipDir_getter,
		"ModeAppend":     lua_ModeAppend_getter,
		"ModeCharDevice": lua_ModeCharDevice_getter,
		"ModeDevice":     lua_ModeDevice_getter,
		"ModeDir":        lua_ModeDir_getter,
		"ModeExclusive":  lua_ModeExclusive_getter,
		"ModeIrregular":  lua_ModeIrregular_getter,
		"ModeNamedPipe":  lua_ModeNamedPipe_getter,
		"ModePerm":       lua_ModePerm_getter,
		"ModeSetgid":     lua_ModeSetgid_getter,
		"ModeSetuid":     lua_ModeSetuid_getter,
		"ModeSocket":     lua_ModeSocket_getter,
		"ModeSticky":     lua_ModeSticky_getter,
		"ModeSymlink":    lua_ModeSymlink_getter,
		"ModeTemporary":  lua_ModeTemporary_getter,
		"ModeType":       lua_ModeType_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"ErrClosed":     lua_ErrClosed_setter,
		"ErrExist":      lua_ErrExist_setter,
		"ErrInvalid":    lua_ErrInvalid_setter,
		"ErrNotExist":   lua_ErrNotExist_setter,
		"ErrPermission": lua_ErrPermission_setter,
		"SkipAll":       lua_SkipAll_setter,
		"SkipDir":       lua_SkipDir_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("FileInfoToDirEntry", L.NewFunction(lua_FileInfoToDirEntry))
	tb.RawSetString("FormatDirEntry", L.NewFunction(lua_FormatDirEntry))
	tb.RawSetString("FormatFileInfo", L.NewFunction(lua_FormatFileInfo))
	tb.RawSetString("Glob", L.NewFunction(lua_Glob))
	tb.RawSetString("ReadDir", L.NewFunction(lua_ReadDir))
	tb.RawSetString("ReadFile", L.NewFunction(lua_ReadFile))
	tb.RawSetString("Stat", L.NewFunction(lua_Stat))
	tb.RawSetString("Sub", L.NewFunction(lua_Sub))
	tb.RawSetString("ValidPath", L.NewFunction(lua_ValidPath))
	tb.RawSetString("WalkDir", L.NewFunction(lua_WalkDir))

	// 注册所有类型
	registerDirEntry(L, tb)
	registerFS(L, tb)
	registerFile(L, tb)
	registerFileInfo(L, tb)
	registerFileMode(L, tb)
	registerGlobFS(L, tb)
	registerPathError(L, tb)
	registerReadDirFS(L, tb)
	registerReadDirFile(L, tb)
	registerReadFileFS(L, tb)
	registerStatFS(L, tb)
	registerSubFS(L, tb)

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
//	local mypkg = require("fs")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
