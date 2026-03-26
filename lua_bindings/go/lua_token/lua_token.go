package lua_token

import (
	"go/token"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "token"

// ============================================================
//
// # File - Lua 类型绑定
//
// ============================================================

// Go 类型: *token.File
// Lua 类型: File
// Metatable 名称: token.File
// LuaValueToFile 将 Lua 值转换为 Go *token.File 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *token.File: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFile(L *lua.LState, lv lua.LValue) *token.File {
	return converter.LuaValueToGoGeneric[*token.File](L, lv)
}

// FileToLuaValue 将 Go *token.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj *token.File) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_File_AddLine(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.AddLine(arg1)

		return 0
	}
	L.ArgError(1, "does not 'AddLine'")
	return 0
}

func lua_File_AddLineColumnInfo(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (int)(lua.LVAsNumber(L.Get(5)))

		obj.AddLineColumnInfo(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'AddLineColumnInfo'")
	return 0
}

func lua_File_AddLineInfo(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))

		obj.AddLineInfo(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'AddLineInfo'")
	return 0
}

func lua_File_Base(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Base()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Base'")
	return 0
}

func lua_File_Line(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Line(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Line'")
	return 0
}

func lua_File_LineCount(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.LineCount()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LineCount'")
	return 0
}

func lua_File_LineStart(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.LineStart(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LineStart'")
	return 0
}

func lua_File_Lines(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Lines()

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
	L.ArgError(1, "does not 'Lines'")
	return 0
}

func lua_File_MergeLine(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.MergeLine(arg1)

		return 0
	}
	L.ArgError(1, "does not 'MergeLine'")
	return 0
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

func lua_File_Offset(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Offset(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Offset'")
	return 0
}

func lua_File_Pos(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Pos(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_File_Position(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Position(arg1)

		var lresult1 = PositionToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Position'")
	return 0
}

func lua_File_PositionFor(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (bool)(lua.LVAsBool(L.Get(3)))

		result1 := obj.PositionFor(arg1, arg2)

		var lresult1 = PositionToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PositionFor'")
	return 0
}

func lua_File_SetLines(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = []int{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.SetLines(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetLines'")
	return 0
}

func lua_File_SetLinesForContent(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		obj.SetLinesForContent(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetLinesForContent'")
	return 0
}

func lua_File_Size(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

// registerFile 注册 File 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFile(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*token.File](L)
	L.SetField(mt, "__metatable", lua.LString("token.File"))
	getter := map[string]func(L *lua.LState, obj *token.File) lua.LValue{
		"AddLine":            func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_AddLine) },
		"AddLineColumnInfo":  func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_AddLineColumnInfo) },
		"AddLineInfo":        func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_AddLineInfo) },
		"Base":               func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Base) },
		"Line":               func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Line) },
		"LineCount":          func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_LineCount) },
		"LineStart":          func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_LineStart) },
		"Lines":              func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Lines) },
		"MergeLine":          func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_MergeLine) },
		"Name":               func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Name) },
		"Offset":             func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Offset) },
		"Pos":                func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Pos) },
		"Position":           func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Position) },
		"PositionFor":        func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_PositionFor) },
		"SetLines":           func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_SetLines) },
		"SetLinesForContent": func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_SetLinesForContent) },
		"Size":               func(L *lua.LState, obj *token.File) lua.LValue { return L.NewFunction(lua_File_Size) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFile)))

	setter := map[string]func(L *lua.LState, obj *token.File, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFile)))

	// 注册构造方法
	creatorFunc := func() *token.File { return new(token.File) }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*token.File](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("File", tb)
}

// ============================================================
//
// # FileSet - Lua 类型绑定
//
// ============================================================

// Go 类型: *token.FileSet
// Lua 类型: FileSet
// Metatable 名称: token.FileSet
// LuaValueToFileSet 将 Lua 值转换为 Go *token.FileSet 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *token.FileSet: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileSet(L *lua.LState, lv lua.LValue) *token.FileSet {
	return converter.LuaValueToGoGeneric[*token.FileSet](L, lv)
}

// FileSetToLuaValue 将 Go *token.FileSet 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileSetToLuaValue(L *lua.LState, obj *token.FileSet) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FileSet_AddFile(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))

		result1 := obj.AddFile(arg1, arg2, arg3)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AddFile'")
	return 0
}

func lua_FileSet_Base(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {

		result1 := obj.Base()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Base'")
	return 0
}

func lua_FileSet_File(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.File(arg1)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_FileSet_Iterate(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 func(*token.File) bool
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 *token.File) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var arg1 = FileToLuaValue(L, a1)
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

		obj.Iterate(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Iterate'")
	return 0
}

func lua_FileSet_Position(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Position(arg1)

		var lresult1 = PositionToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Position'")
	return 0
}

func lua_FileSet_PositionFor(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (bool)(lua.LVAsBool(L.Get(3)))

		result1 := obj.PositionFor(arg1, arg2)

		var lresult1 = PositionToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PositionFor'")
	return 0
}

func lua_FileSet_Read(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 func(any) error
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 any) error {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var arg1 = converter.GoGenericToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = converter.LuaValueToGoError(L, L.Get(-1))
				L.Pop(1)
				return r1
			}
		}

		result1 := obj.Read(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Read'")
	return 0
}

func lua_FileSet_RemoveFile(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 *token.File
		if value := LuaValueToFile(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.RemoveFile(arg1)

		return 0
	}
	L.ArgError(1, "does not 'RemoveFile'")
	return 0
}

func lua_FileSet_Write(L *lua.LState) int {
	if obj := LuaValueToFileSet(L, L.Get(1)); obj != nil {
		var arg1 func(any) error
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 any) error {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var arg1 = converter.GoGenericToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = converter.LuaValueToGoError(L, L.Get(-1))
				L.Pop(1)
				return r1
			}
		}

		result1 := obj.Write(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

// registerFileSet 注册 FileSet 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileSet(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*token.FileSet](L)
	L.SetField(mt, "__metatable", lua.LString("token.FileSet"))
	getter := map[string]func(L *lua.LState, obj *token.FileSet) lua.LValue{
		"AddFile":     func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_AddFile) },
		"Base":        func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_Base) },
		"File":        func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_File) },
		"Iterate":     func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_Iterate) },
		"Position":    func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_Position) },
		"PositionFor": func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_PositionFor) },
		"Read":        func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_Read) },
		"RemoveFile":  func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_RemoveFile) },
		"Write":       func(L *lua.LState, obj *token.FileSet) lua.LValue { return L.NewFunction(lua_FileSet_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFileSet)))

	setter := map[string]func(L *lua.LState, obj *token.FileSet, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFileSet)))

	// 注册构造方法
	creatorFunc := func() *token.FileSet { return new(token.FileSet) }
	convertFunc := FileSetToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileSet"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*token.FileSet](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FileSet", tb)
}

// ============================================================
//
// # Pos - Lua 类型绑定
//
// ============================================================

// Go 类型: *token.Pos
// Lua 类型: Pos
// Metatable 名称: token.Pos
// LuaValueToPos 将 Lua 值转换为 Go *token.Pos 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *token.Pos: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPos(L *lua.LState, lv lua.LValue) *token.Pos {
	return converter.LuaValueToGoGeneric[*token.Pos](L, lv)
}

// PosToLuaValue 将 Go *token.Pos 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PosToLuaValue(L *lua.LState, obj *token.Pos) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Pos_IsValid(L *lua.LState) int {
	if obj := LuaValueToPos(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

// registerPos 注册 Pos 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPos(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*token.Pos](L)
	L.SetField(mt, "__metatable", lua.LString("token.Pos"))
	getter := map[string]func(L *lua.LState, obj *token.Pos) lua.LValue{
		"IsValid": func(L *lua.LState, obj *token.Pos) lua.LValue { return L.NewFunction(lua_Pos_IsValid) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPos)))

	setter := map[string]func(L *lua.LState, obj *token.Pos, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPos)))

	// 注册构造方法
	creatorFunc := func() *token.Pos { return new(token.Pos) }
	convertFunc := PosToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Pos"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*token.Pos](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Pos", tb)
}

// ============================================================
//
// # Position - Lua 类型绑定
//
// ============================================================

// Go 类型: *token.Position
// Lua 类型: Position
// Metatable 名称: token.Position
// LuaValueToPosition 将 Lua 值转换为 Go *token.Position 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *token.Position: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPosition(L *lua.LState, lv lua.LValue) *token.Position {
	return converter.LuaValueToGoGeneric[*token.Position](L, lv)
}

// PositionToLuaValue 将 Go *token.Position 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PositionToLuaValue(L *lua.LState, obj *token.Position) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Position_Column_getter 获取 Position.Column 字段值
// Lua 用法: local value = obj.Column
func lua_Position_Column_getter(L *lua.LState, obj *token.Position) lua.LValue {
	var Column = lua.LNumber(obj.Column)
	return Column
}

// lua_Position_Column_setter 设置 Position.Column 字段值
// Lua 用法: obj.Column = value
func lua_Position_Column_setter(L *lua.LState, obj *token.Position, index int) int {
	var Column = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Column = Column
	return 0
}

// lua_Position_Filename_getter 获取 Position.Filename 字段值
// Lua 用法: local value = obj.Filename
func lua_Position_Filename_getter(L *lua.LState, obj *token.Position) lua.LValue {
	var Filename = lua.LString(obj.Filename)
	return Filename
}

// lua_Position_Filename_setter 设置 Position.Filename 字段值
// Lua 用法: obj.Filename = value
func lua_Position_Filename_setter(L *lua.LState, obj *token.Position, index int) int {
	var Filename = (string)(lua.LVAsString(L.Get(index)))
	obj.Filename = Filename
	return 0
}

// lua_Position_Line_getter 获取 Position.Line 字段值
// Lua 用法: local value = obj.Line
func lua_Position_Line_getter(L *lua.LState, obj *token.Position) lua.LValue {
	var Line = lua.LNumber(obj.Line)
	return Line
}

// lua_Position_Line_setter 设置 Position.Line 字段值
// Lua 用法: obj.Line = value
func lua_Position_Line_setter(L *lua.LState, obj *token.Position, index int) int {
	var Line = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Line = Line
	return 0
}

// lua_Position_Offset_getter 获取 Position.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_Position_Offset_getter(L *lua.LState, obj *token.Position) lua.LValue {
	var Offset = lua.LNumber(obj.Offset)
	return Offset
}

// lua_Position_Offset_setter 设置 Position.Offset 字段值
// Lua 用法: obj.Offset = value
func lua_Position_Offset_setter(L *lua.LState, obj *token.Position, index int) int {
	var Offset = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Offset = Offset
	return 0
}

func lua_Position_IsValid(L *lua.LState) int {
	if obj := LuaValueToPosition(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

func lua_Position_String(L *lua.LState) int {
	if obj := LuaValueToPosition(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerPosition 注册 Position 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPosition(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*token.Position](L)
	L.SetField(mt, "__metatable", lua.LString("token.Position"))
	getter := map[string]func(L *lua.LState, obj *token.Position) lua.LValue{
		"Column":   lua_Position_Column_getter,
		"Filename": lua_Position_Filename_getter,
		"Line":     lua_Position_Line_getter,
		"Offset":   lua_Position_Offset_getter,
		"IsValid":  func(L *lua.LState, obj *token.Position) lua.LValue { return L.NewFunction(lua_Position_IsValid) },
		"String":   func(L *lua.LState, obj *token.Position) lua.LValue { return L.NewFunction(lua_Position_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPosition)))

	setter := map[string]func(L *lua.LState, obj *token.Position, idx int) int{
		"Column":   lua_Position_Column_setter,
		"Filename": lua_Position_Filename_setter,
		"Line":     lua_Position_Line_setter,
		"Offset":   lua_Position_Offset_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPosition)))

	// 注册构造方法
	creatorFunc := func() *token.Position { return new(token.Position) }
	convertFunc := PositionToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Position"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*token.Position](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Position", tb)
}

// ============================================================
//
// # Token - Lua 类型绑定
//
// ============================================================

// Go 类型: *token.Token
// Lua 类型: Token
// Metatable 名称: token.Token
// LuaValueToToken 将 Lua 值转换为 Go *token.Token 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *token.Token: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToToken(L *lua.LState, lv lua.LValue) *token.Token {
	return converter.LuaValueToGoGeneric[*token.Token](L, lv)
}

// TokenToLuaValue 将 Go *token.Token 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TokenToLuaValue(L *lua.LState, obj *token.Token) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Token_IsKeyword(L *lua.LState) int {
	if obj := LuaValueToToken(L, L.Get(1)); obj != nil {

		result1 := obj.IsKeyword()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsKeyword'")
	return 0
}

func lua_Token_IsLiteral(L *lua.LState) int {
	if obj := LuaValueToToken(L, L.Get(1)); obj != nil {

		result1 := obj.IsLiteral()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLiteral'")
	return 0
}

func lua_Token_IsOperator(L *lua.LState) int {
	if obj := LuaValueToToken(L, L.Get(1)); obj != nil {

		result1 := obj.IsOperator()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsOperator'")
	return 0
}

func lua_Token_Precedence(L *lua.LState) int {
	if obj := LuaValueToToken(L, L.Get(1)); obj != nil {

		result1 := obj.Precedence()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Precedence'")
	return 0
}

func lua_Token_String(L *lua.LState) int {
	if obj := LuaValueToToken(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerToken 注册 Token 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerToken(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*token.Token](L)
	L.SetField(mt, "__metatable", lua.LString("token.Token"))
	getter := map[string]func(L *lua.LState, obj *token.Token) lua.LValue{
		"IsKeyword":  func(L *lua.LState, obj *token.Token) lua.LValue { return L.NewFunction(lua_Token_IsKeyword) },
		"IsLiteral":  func(L *lua.LState, obj *token.Token) lua.LValue { return L.NewFunction(lua_Token_IsLiteral) },
		"IsOperator": func(L *lua.LState, obj *token.Token) lua.LValue { return L.NewFunction(lua_Token_IsOperator) },
		"Precedence": func(L *lua.LState, obj *token.Token) lua.LValue { return L.NewFunction(lua_Token_Precedence) },
		"String":     func(L *lua.LState, obj *token.Token) lua.LValue { return L.NewFunction(lua_Token_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToToken)))

	setter := map[string]func(L *lua.LState, obj *token.Token, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToToken)))

	// 注册构造方法
	creatorFunc := func() *token.Token { return new(token.Token) }
	convertFunc := TokenToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Token"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*token.Token](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Token", tb)
}

func lua_IsExported(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := token.IsExported(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsIdentifier(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := token.IsIdentifier(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsKeyword(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := token.IsKeyword(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Lookup(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := token.Lookup(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewFileSet(L *lua.LState) int {

	result1 := token.NewFileSet()

	var lresult1 = FileSetToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_ADD_getter 获取常量 ADD 的值
// Lua 用法: local value = mypkg.ADD
// 注意: 常量只读，无 setter
func lua_ADD_getter(L *lua.LState) lua.LValue {
	var ADD = lua.LNumber(token.ADD)
	return ADD
}

// lua_ADD_ASSIGN_getter 获取常量 ADD_ASSIGN 的值
// Lua 用法: local value = mypkg.ADD_ASSIGN
// 注意: 常量只读，无 setter
func lua_ADD_ASSIGN_getter(L *lua.LState) lua.LValue {
	var ADD_ASSIGN = lua.LNumber(token.ADD_ASSIGN)
	return ADD_ASSIGN
}

// lua_AND_getter 获取常量 AND 的值
// Lua 用法: local value = mypkg.AND
// 注意: 常量只读，无 setter
func lua_AND_getter(L *lua.LState) lua.LValue {
	var AND = lua.LNumber(token.AND)
	return AND
}

// lua_AND_ASSIGN_getter 获取常量 AND_ASSIGN 的值
// Lua 用法: local value = mypkg.AND_ASSIGN
// 注意: 常量只读，无 setter
func lua_AND_ASSIGN_getter(L *lua.LState) lua.LValue {
	var AND_ASSIGN = lua.LNumber(token.AND_ASSIGN)
	return AND_ASSIGN
}

// lua_AND_NOT_getter 获取常量 AND_NOT 的值
// Lua 用法: local value = mypkg.AND_NOT
// 注意: 常量只读，无 setter
func lua_AND_NOT_getter(L *lua.LState) lua.LValue {
	var AND_NOT = lua.LNumber(token.AND_NOT)
	return AND_NOT
}

// lua_AND_NOT_ASSIGN_getter 获取常量 AND_NOT_ASSIGN 的值
// Lua 用法: local value = mypkg.AND_NOT_ASSIGN
// 注意: 常量只读，无 setter
func lua_AND_NOT_ASSIGN_getter(L *lua.LState) lua.LValue {
	var AND_NOT_ASSIGN = lua.LNumber(token.AND_NOT_ASSIGN)
	return AND_NOT_ASSIGN
}

// lua_ARROW_getter 获取常量 ARROW 的值
// Lua 用法: local value = mypkg.ARROW
// 注意: 常量只读，无 setter
func lua_ARROW_getter(L *lua.LState) lua.LValue {
	var ARROW = lua.LNumber(token.ARROW)
	return ARROW
}

// lua_ASSIGN_getter 获取常量 ASSIGN 的值
// Lua 用法: local value = mypkg.ASSIGN
// 注意: 常量只读，无 setter
func lua_ASSIGN_getter(L *lua.LState) lua.LValue {
	var ASSIGN = lua.LNumber(token.ASSIGN)
	return ASSIGN
}

// lua_BREAK_getter 获取常量 BREAK 的值
// Lua 用法: local value = mypkg.BREAK
// 注意: 常量只读，无 setter
func lua_BREAK_getter(L *lua.LState) lua.LValue {
	var BREAK = lua.LNumber(token.BREAK)
	return BREAK
}

// lua_CASE_getter 获取常量 CASE 的值
// Lua 用法: local value = mypkg.CASE
// 注意: 常量只读，无 setter
func lua_CASE_getter(L *lua.LState) lua.LValue {
	var CASE = lua.LNumber(token.CASE)
	return CASE
}

// lua_CHAN_getter 获取常量 CHAN 的值
// Lua 用法: local value = mypkg.CHAN
// 注意: 常量只读，无 setter
func lua_CHAN_getter(L *lua.LState) lua.LValue {
	var CHAN = lua.LNumber(token.CHAN)
	return CHAN
}

// lua_CHAR_getter 获取常量 CHAR 的值
// Lua 用法: local value = mypkg.CHAR
// 注意: 常量只读，无 setter
func lua_CHAR_getter(L *lua.LState) lua.LValue {
	var CHAR = lua.LNumber(token.CHAR)
	return CHAR
}

// lua_COLON_getter 获取常量 COLON 的值
// Lua 用法: local value = mypkg.COLON
// 注意: 常量只读，无 setter
func lua_COLON_getter(L *lua.LState) lua.LValue {
	var COLON = lua.LNumber(token.COLON)
	return COLON
}

// lua_COMMA_getter 获取常量 COMMA 的值
// Lua 用法: local value = mypkg.COMMA
// 注意: 常量只读，无 setter
func lua_COMMA_getter(L *lua.LState) lua.LValue {
	var COMMA = lua.LNumber(token.COMMA)
	return COMMA
}

// lua_COMMENT_getter 获取常量 COMMENT 的值
// Lua 用法: local value = mypkg.COMMENT
// 注意: 常量只读，无 setter
func lua_COMMENT_getter(L *lua.LState) lua.LValue {
	var COMMENT = lua.LNumber(token.COMMENT)
	return COMMENT
}

// lua_CONST_getter 获取常量 CONST 的值
// Lua 用法: local value = mypkg.CONST
// 注意: 常量只读，无 setter
func lua_CONST_getter(L *lua.LState) lua.LValue {
	var CONST = lua.LNumber(token.CONST)
	return CONST
}

// lua_CONTINUE_getter 获取常量 CONTINUE 的值
// Lua 用法: local value = mypkg.CONTINUE
// 注意: 常量只读，无 setter
func lua_CONTINUE_getter(L *lua.LState) lua.LValue {
	var CONTINUE = lua.LNumber(token.CONTINUE)
	return CONTINUE
}

// lua_DEC_getter 获取常量 DEC 的值
// Lua 用法: local value = mypkg.DEC
// 注意: 常量只读，无 setter
func lua_DEC_getter(L *lua.LState) lua.LValue {
	var DEC = lua.LNumber(token.DEC)
	return DEC
}

// lua_DEFAULT_getter 获取常量 DEFAULT 的值
// Lua 用法: local value = mypkg.DEFAULT
// 注意: 常量只读，无 setter
func lua_DEFAULT_getter(L *lua.LState) lua.LValue {
	var DEFAULT = lua.LNumber(token.DEFAULT)
	return DEFAULT
}

// lua_DEFER_getter 获取常量 DEFER 的值
// Lua 用法: local value = mypkg.DEFER
// 注意: 常量只读，无 setter
func lua_DEFER_getter(L *lua.LState) lua.LValue {
	var DEFER = lua.LNumber(token.DEFER)
	return DEFER
}

// lua_DEFINE_getter 获取常量 DEFINE 的值
// Lua 用法: local value = mypkg.DEFINE
// 注意: 常量只读，无 setter
func lua_DEFINE_getter(L *lua.LState) lua.LValue {
	var DEFINE = lua.LNumber(token.DEFINE)
	return DEFINE
}

// lua_ELLIPSIS_getter 获取常量 ELLIPSIS 的值
// Lua 用法: local value = mypkg.ELLIPSIS
// 注意: 常量只读，无 setter
func lua_ELLIPSIS_getter(L *lua.LState) lua.LValue {
	var ELLIPSIS = lua.LNumber(token.ELLIPSIS)
	return ELLIPSIS
}

// lua_ELSE_getter 获取常量 ELSE 的值
// Lua 用法: local value = mypkg.ELSE
// 注意: 常量只读，无 setter
func lua_ELSE_getter(L *lua.LState) lua.LValue {
	var ELSE = lua.LNumber(token.ELSE)
	return ELSE
}

// lua_EOF_getter 获取常量 EOF 的值
// Lua 用法: local value = mypkg.EOF
// 注意: 常量只读，无 setter
func lua_EOF_getter(L *lua.LState) lua.LValue {
	var EOF = lua.LNumber(token.EOF)
	return EOF
}

// lua_EQL_getter 获取常量 EQL 的值
// Lua 用法: local value = mypkg.EQL
// 注意: 常量只读，无 setter
func lua_EQL_getter(L *lua.LState) lua.LValue {
	var EQL = lua.LNumber(token.EQL)
	return EQL
}

// lua_FALLTHROUGH_getter 获取常量 FALLTHROUGH 的值
// Lua 用法: local value = mypkg.FALLTHROUGH
// 注意: 常量只读，无 setter
func lua_FALLTHROUGH_getter(L *lua.LState) lua.LValue {
	var FALLTHROUGH = lua.LNumber(token.FALLTHROUGH)
	return FALLTHROUGH
}

// lua_FLOAT_getter 获取常量 FLOAT 的值
// Lua 用法: local value = mypkg.FLOAT
// 注意: 常量只读，无 setter
func lua_FLOAT_getter(L *lua.LState) lua.LValue {
	var FLOAT = lua.LNumber(token.FLOAT)
	return FLOAT
}

// lua_FOR_getter 获取常量 FOR 的值
// Lua 用法: local value = mypkg.FOR
// 注意: 常量只读，无 setter
func lua_FOR_getter(L *lua.LState) lua.LValue {
	var FOR = lua.LNumber(token.FOR)
	return FOR
}

// lua_FUNC_getter 获取常量 FUNC 的值
// Lua 用法: local value = mypkg.FUNC
// 注意: 常量只读，无 setter
func lua_FUNC_getter(L *lua.LState) lua.LValue {
	var FUNC = lua.LNumber(token.FUNC)
	return FUNC
}

// lua_GEQ_getter 获取常量 GEQ 的值
// Lua 用法: local value = mypkg.GEQ
// 注意: 常量只读，无 setter
func lua_GEQ_getter(L *lua.LState) lua.LValue {
	var GEQ = lua.LNumber(token.GEQ)
	return GEQ
}

// lua_GO_getter 获取常量 GO 的值
// Lua 用法: local value = mypkg.GO
// 注意: 常量只读，无 setter
func lua_GO_getter(L *lua.LState) lua.LValue {
	var GO = lua.LNumber(token.GO)
	return GO
}

// lua_GOTO_getter 获取常量 GOTO 的值
// Lua 用法: local value = mypkg.GOTO
// 注意: 常量只读，无 setter
func lua_GOTO_getter(L *lua.LState) lua.LValue {
	var GOTO = lua.LNumber(token.GOTO)
	return GOTO
}

// lua_GTR_getter 获取常量 GTR 的值
// Lua 用法: local value = mypkg.GTR
// 注意: 常量只读，无 setter
func lua_GTR_getter(L *lua.LState) lua.LValue {
	var GTR = lua.LNumber(token.GTR)
	return GTR
}

// lua_HighestPrec_getter 获取常量 HighestPrec 的值
// Lua 用法: local value = mypkg.HighestPrec
// 注意: 常量只读，无 setter
func lua_HighestPrec_getter(L *lua.LState) lua.LValue {
	var HighestPrec = lua.LNumber(token.HighestPrec)
	return HighestPrec
}

// lua_IDENT_getter 获取常量 IDENT 的值
// Lua 用法: local value = mypkg.IDENT
// 注意: 常量只读，无 setter
func lua_IDENT_getter(L *lua.LState) lua.LValue {
	var IDENT = lua.LNumber(token.IDENT)
	return IDENT
}

// lua_IF_getter 获取常量 IF 的值
// Lua 用法: local value = mypkg.IF
// 注意: 常量只读，无 setter
func lua_IF_getter(L *lua.LState) lua.LValue {
	var IF = lua.LNumber(token.IF)
	return IF
}

// lua_ILLEGAL_getter 获取常量 ILLEGAL 的值
// Lua 用法: local value = mypkg.ILLEGAL
// 注意: 常量只读，无 setter
func lua_ILLEGAL_getter(L *lua.LState) lua.LValue {
	var ILLEGAL = lua.LNumber(token.ILLEGAL)
	return ILLEGAL
}

// lua_IMAG_getter 获取常量 IMAG 的值
// Lua 用法: local value = mypkg.IMAG
// 注意: 常量只读，无 setter
func lua_IMAG_getter(L *lua.LState) lua.LValue {
	var IMAG = lua.LNumber(token.IMAG)
	return IMAG
}

// lua_IMPORT_getter 获取常量 IMPORT 的值
// Lua 用法: local value = mypkg.IMPORT
// 注意: 常量只读，无 setter
func lua_IMPORT_getter(L *lua.LState) lua.LValue {
	var IMPORT = lua.LNumber(token.IMPORT)
	return IMPORT
}

// lua_INC_getter 获取常量 INC 的值
// Lua 用法: local value = mypkg.INC
// 注意: 常量只读，无 setter
func lua_INC_getter(L *lua.LState) lua.LValue {
	var INC = lua.LNumber(token.INC)
	return INC
}

// lua_INT_getter 获取常量 INT 的值
// Lua 用法: local value = mypkg.INT
// 注意: 常量只读，无 setter
func lua_INT_getter(L *lua.LState) lua.LValue {
	var INT = lua.LNumber(token.INT)
	return INT
}

// lua_INTERFACE_getter 获取常量 INTERFACE 的值
// Lua 用法: local value = mypkg.INTERFACE
// 注意: 常量只读，无 setter
func lua_INTERFACE_getter(L *lua.LState) lua.LValue {
	var INTERFACE = lua.LNumber(token.INTERFACE)
	return INTERFACE
}

// lua_LAND_getter 获取常量 LAND 的值
// Lua 用法: local value = mypkg.LAND
// 注意: 常量只读，无 setter
func lua_LAND_getter(L *lua.LState) lua.LValue {
	var LAND = lua.LNumber(token.LAND)
	return LAND
}

// lua_LBRACE_getter 获取常量 LBRACE 的值
// Lua 用法: local value = mypkg.LBRACE
// 注意: 常量只读，无 setter
func lua_LBRACE_getter(L *lua.LState) lua.LValue {
	var LBRACE = lua.LNumber(token.LBRACE)
	return LBRACE
}

// lua_LBRACK_getter 获取常量 LBRACK 的值
// Lua 用法: local value = mypkg.LBRACK
// 注意: 常量只读，无 setter
func lua_LBRACK_getter(L *lua.LState) lua.LValue {
	var LBRACK = lua.LNumber(token.LBRACK)
	return LBRACK
}

// lua_LEQ_getter 获取常量 LEQ 的值
// Lua 用法: local value = mypkg.LEQ
// 注意: 常量只读，无 setter
func lua_LEQ_getter(L *lua.LState) lua.LValue {
	var LEQ = lua.LNumber(token.LEQ)
	return LEQ
}

// lua_LOR_getter 获取常量 LOR 的值
// Lua 用法: local value = mypkg.LOR
// 注意: 常量只读，无 setter
func lua_LOR_getter(L *lua.LState) lua.LValue {
	var LOR = lua.LNumber(token.LOR)
	return LOR
}

// lua_LPAREN_getter 获取常量 LPAREN 的值
// Lua 用法: local value = mypkg.LPAREN
// 注意: 常量只读，无 setter
func lua_LPAREN_getter(L *lua.LState) lua.LValue {
	var LPAREN = lua.LNumber(token.LPAREN)
	return LPAREN
}

// lua_LSS_getter 获取常量 LSS 的值
// Lua 用法: local value = mypkg.LSS
// 注意: 常量只读，无 setter
func lua_LSS_getter(L *lua.LState) lua.LValue {
	var LSS = lua.LNumber(token.LSS)
	return LSS
}

// lua_LowestPrec_getter 获取常量 LowestPrec 的值
// Lua 用法: local value = mypkg.LowestPrec
// 注意: 常量只读，无 setter
func lua_LowestPrec_getter(L *lua.LState) lua.LValue {
	var LowestPrec = lua.LNumber(token.LowestPrec)
	return LowestPrec
}

// lua_MAP_getter 获取常量 MAP 的值
// Lua 用法: local value = mypkg.MAP
// 注意: 常量只读，无 setter
func lua_MAP_getter(L *lua.LState) lua.LValue {
	var MAP = lua.LNumber(token.MAP)
	return MAP
}

// lua_MUL_getter 获取常量 MUL 的值
// Lua 用法: local value = mypkg.MUL
// 注意: 常量只读，无 setter
func lua_MUL_getter(L *lua.LState) lua.LValue {
	var MUL = lua.LNumber(token.MUL)
	return MUL
}

// lua_MUL_ASSIGN_getter 获取常量 MUL_ASSIGN 的值
// Lua 用法: local value = mypkg.MUL_ASSIGN
// 注意: 常量只读，无 setter
func lua_MUL_ASSIGN_getter(L *lua.LState) lua.LValue {
	var MUL_ASSIGN = lua.LNumber(token.MUL_ASSIGN)
	return MUL_ASSIGN
}

// lua_NEQ_getter 获取常量 NEQ 的值
// Lua 用法: local value = mypkg.NEQ
// 注意: 常量只读，无 setter
func lua_NEQ_getter(L *lua.LState) lua.LValue {
	var NEQ = lua.LNumber(token.NEQ)
	return NEQ
}

// lua_NOT_getter 获取常量 NOT 的值
// Lua 用法: local value = mypkg.NOT
// 注意: 常量只读，无 setter
func lua_NOT_getter(L *lua.LState) lua.LValue {
	var NOT = lua.LNumber(token.NOT)
	return NOT
}

// lua_NoPos_getter 获取常量 NoPos 的值
// Lua 用法: local value = mypkg.NoPos
// 注意: 常量只读，无 setter
func lua_NoPos_getter(L *lua.LState) lua.LValue {
	var NoPos = lua.LNumber(token.NoPos)
	return NoPos
}

// lua_OR_getter 获取常量 OR 的值
// Lua 用法: local value = mypkg.OR
// 注意: 常量只读，无 setter
func lua_OR_getter(L *lua.LState) lua.LValue {
	var OR = lua.LNumber(token.OR)
	return OR
}

// lua_OR_ASSIGN_getter 获取常量 OR_ASSIGN 的值
// Lua 用法: local value = mypkg.OR_ASSIGN
// 注意: 常量只读，无 setter
func lua_OR_ASSIGN_getter(L *lua.LState) lua.LValue {
	var OR_ASSIGN = lua.LNumber(token.OR_ASSIGN)
	return OR_ASSIGN
}

// lua_PACKAGE_getter 获取常量 PACKAGE 的值
// Lua 用法: local value = mypkg.PACKAGE
// 注意: 常量只读，无 setter
func lua_PACKAGE_getter(L *lua.LState) lua.LValue {
	var PACKAGE = lua.LNumber(token.PACKAGE)
	return PACKAGE
}

// lua_PERIOD_getter 获取常量 PERIOD 的值
// Lua 用法: local value = mypkg.PERIOD
// 注意: 常量只读，无 setter
func lua_PERIOD_getter(L *lua.LState) lua.LValue {
	var PERIOD = lua.LNumber(token.PERIOD)
	return PERIOD
}

// lua_QUO_getter 获取常量 QUO 的值
// Lua 用法: local value = mypkg.QUO
// 注意: 常量只读，无 setter
func lua_QUO_getter(L *lua.LState) lua.LValue {
	var QUO = lua.LNumber(token.QUO)
	return QUO
}

// lua_QUO_ASSIGN_getter 获取常量 QUO_ASSIGN 的值
// Lua 用法: local value = mypkg.QUO_ASSIGN
// 注意: 常量只读，无 setter
func lua_QUO_ASSIGN_getter(L *lua.LState) lua.LValue {
	var QUO_ASSIGN = lua.LNumber(token.QUO_ASSIGN)
	return QUO_ASSIGN
}

// lua_RANGE_getter 获取常量 RANGE 的值
// Lua 用法: local value = mypkg.RANGE
// 注意: 常量只读，无 setter
func lua_RANGE_getter(L *lua.LState) lua.LValue {
	var RANGE = lua.LNumber(token.RANGE)
	return RANGE
}

// lua_RBRACE_getter 获取常量 RBRACE 的值
// Lua 用法: local value = mypkg.RBRACE
// 注意: 常量只读，无 setter
func lua_RBRACE_getter(L *lua.LState) lua.LValue {
	var RBRACE = lua.LNumber(token.RBRACE)
	return RBRACE
}

// lua_RBRACK_getter 获取常量 RBRACK 的值
// Lua 用法: local value = mypkg.RBRACK
// 注意: 常量只读，无 setter
func lua_RBRACK_getter(L *lua.LState) lua.LValue {
	var RBRACK = lua.LNumber(token.RBRACK)
	return RBRACK
}

// lua_REM_getter 获取常量 REM 的值
// Lua 用法: local value = mypkg.REM
// 注意: 常量只读，无 setter
func lua_REM_getter(L *lua.LState) lua.LValue {
	var REM = lua.LNumber(token.REM)
	return REM
}

// lua_REM_ASSIGN_getter 获取常量 REM_ASSIGN 的值
// Lua 用法: local value = mypkg.REM_ASSIGN
// 注意: 常量只读，无 setter
func lua_REM_ASSIGN_getter(L *lua.LState) lua.LValue {
	var REM_ASSIGN = lua.LNumber(token.REM_ASSIGN)
	return REM_ASSIGN
}

// lua_RETURN_getter 获取常量 RETURN 的值
// Lua 用法: local value = mypkg.RETURN
// 注意: 常量只读，无 setter
func lua_RETURN_getter(L *lua.LState) lua.LValue {
	var RETURN = lua.LNumber(token.RETURN)
	return RETURN
}

// lua_RPAREN_getter 获取常量 RPAREN 的值
// Lua 用法: local value = mypkg.RPAREN
// 注意: 常量只读，无 setter
func lua_RPAREN_getter(L *lua.LState) lua.LValue {
	var RPAREN = lua.LNumber(token.RPAREN)
	return RPAREN
}

// lua_SELECT_getter 获取常量 SELECT 的值
// Lua 用法: local value = mypkg.SELECT
// 注意: 常量只读，无 setter
func lua_SELECT_getter(L *lua.LState) lua.LValue {
	var SELECT = lua.LNumber(token.SELECT)
	return SELECT
}

// lua_SEMICOLON_getter 获取常量 SEMICOLON 的值
// Lua 用法: local value = mypkg.SEMICOLON
// 注意: 常量只读，无 setter
func lua_SEMICOLON_getter(L *lua.LState) lua.LValue {
	var SEMICOLON = lua.LNumber(token.SEMICOLON)
	return SEMICOLON
}

// lua_SHL_getter 获取常量 SHL 的值
// Lua 用法: local value = mypkg.SHL
// 注意: 常量只读，无 setter
func lua_SHL_getter(L *lua.LState) lua.LValue {
	var SHL = lua.LNumber(token.SHL)
	return SHL
}

// lua_SHL_ASSIGN_getter 获取常量 SHL_ASSIGN 的值
// Lua 用法: local value = mypkg.SHL_ASSIGN
// 注意: 常量只读，无 setter
func lua_SHL_ASSIGN_getter(L *lua.LState) lua.LValue {
	var SHL_ASSIGN = lua.LNumber(token.SHL_ASSIGN)
	return SHL_ASSIGN
}

// lua_SHR_getter 获取常量 SHR 的值
// Lua 用法: local value = mypkg.SHR
// 注意: 常量只读，无 setter
func lua_SHR_getter(L *lua.LState) lua.LValue {
	var SHR = lua.LNumber(token.SHR)
	return SHR
}

// lua_SHR_ASSIGN_getter 获取常量 SHR_ASSIGN 的值
// Lua 用法: local value = mypkg.SHR_ASSIGN
// 注意: 常量只读，无 setter
func lua_SHR_ASSIGN_getter(L *lua.LState) lua.LValue {
	var SHR_ASSIGN = lua.LNumber(token.SHR_ASSIGN)
	return SHR_ASSIGN
}

// lua_STRING_getter 获取常量 STRING 的值
// Lua 用法: local value = mypkg.STRING
// 注意: 常量只读，无 setter
func lua_STRING_getter(L *lua.LState) lua.LValue {
	var STRING = lua.LNumber(token.STRING)
	return STRING
}

// lua_STRUCT_getter 获取常量 STRUCT 的值
// Lua 用法: local value = mypkg.STRUCT
// 注意: 常量只读，无 setter
func lua_STRUCT_getter(L *lua.LState) lua.LValue {
	var STRUCT = lua.LNumber(token.STRUCT)
	return STRUCT
}

// lua_SUB_getter 获取常量 SUB 的值
// Lua 用法: local value = mypkg.SUB
// 注意: 常量只读，无 setter
func lua_SUB_getter(L *lua.LState) lua.LValue {
	var SUB = lua.LNumber(token.SUB)
	return SUB
}

// lua_SUB_ASSIGN_getter 获取常量 SUB_ASSIGN 的值
// Lua 用法: local value = mypkg.SUB_ASSIGN
// 注意: 常量只读，无 setter
func lua_SUB_ASSIGN_getter(L *lua.LState) lua.LValue {
	var SUB_ASSIGN = lua.LNumber(token.SUB_ASSIGN)
	return SUB_ASSIGN
}

// lua_SWITCH_getter 获取常量 SWITCH 的值
// Lua 用法: local value = mypkg.SWITCH
// 注意: 常量只读，无 setter
func lua_SWITCH_getter(L *lua.LState) lua.LValue {
	var SWITCH = lua.LNumber(token.SWITCH)
	return SWITCH
}

// lua_TILDE_getter 获取常量 TILDE 的值
// Lua 用法: local value = mypkg.TILDE
// 注意: 常量只读，无 setter
func lua_TILDE_getter(L *lua.LState) lua.LValue {
	var TILDE = lua.LNumber(token.TILDE)
	return TILDE
}

// lua_TYPE_getter 获取常量 TYPE 的值
// Lua 用法: local value = mypkg.TYPE
// 注意: 常量只读，无 setter
func lua_TYPE_getter(L *lua.LState) lua.LValue {
	var TYPE = lua.LNumber(token.TYPE)
	return TYPE
}

// lua_UnaryPrec_getter 获取常量 UnaryPrec 的值
// Lua 用法: local value = mypkg.UnaryPrec
// 注意: 常量只读，无 setter
func lua_UnaryPrec_getter(L *lua.LState) lua.LValue {
	var UnaryPrec = lua.LNumber(token.UnaryPrec)
	return UnaryPrec
}

// lua_VAR_getter 获取常量 VAR 的值
// Lua 用法: local value = mypkg.VAR
// 注意: 常量只读，无 setter
func lua_VAR_getter(L *lua.LState) lua.LValue {
	var VAR = lua.LNumber(token.VAR)
	return VAR
}

// lua_XOR_getter 获取常量 XOR 的值
// Lua 用法: local value = mypkg.XOR
// 注意: 常量只读，无 setter
func lua_XOR_getter(L *lua.LState) lua.LValue {
	var XOR = lua.LNumber(token.XOR)
	return XOR
}

// lua_XOR_ASSIGN_getter 获取常量 XOR_ASSIGN 的值
// Lua 用法: local value = mypkg.XOR_ASSIGN
// 注意: 常量只读，无 setter
func lua_XOR_ASSIGN_getter(L *lua.LState) lua.LValue {
	var XOR_ASSIGN = lua.LNumber(token.XOR_ASSIGN)
	return XOR_ASSIGN
}

// loader 模块加载函数
// 当 Lua 调用 require("token") 时执行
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
		"ADD":            lua_ADD_getter,
		"ADD_ASSIGN":     lua_ADD_ASSIGN_getter,
		"AND":            lua_AND_getter,
		"AND_ASSIGN":     lua_AND_ASSIGN_getter,
		"AND_NOT":        lua_AND_NOT_getter,
		"AND_NOT_ASSIGN": lua_AND_NOT_ASSIGN_getter,
		"ARROW":          lua_ARROW_getter,
		"ASSIGN":         lua_ASSIGN_getter,
		"BREAK":          lua_BREAK_getter,
		"CASE":           lua_CASE_getter,
		"CHAN":           lua_CHAN_getter,
		"CHAR":           lua_CHAR_getter,
		"COLON":          lua_COLON_getter,
		"COMMA":          lua_COMMA_getter,
		"COMMENT":        lua_COMMENT_getter,
		"CONST":          lua_CONST_getter,
		"CONTINUE":       lua_CONTINUE_getter,
		"DEC":            lua_DEC_getter,
		"DEFAULT":        lua_DEFAULT_getter,
		"DEFER":          lua_DEFER_getter,
		"DEFINE":         lua_DEFINE_getter,
		"ELLIPSIS":       lua_ELLIPSIS_getter,
		"ELSE":           lua_ELSE_getter,
		"EOF":            lua_EOF_getter,
		"EQL":            lua_EQL_getter,
		"FALLTHROUGH":    lua_FALLTHROUGH_getter,
		"FLOAT":          lua_FLOAT_getter,
		"FOR":            lua_FOR_getter,
		"FUNC":           lua_FUNC_getter,
		"GEQ":            lua_GEQ_getter,
		"GO":             lua_GO_getter,
		"GOTO":           lua_GOTO_getter,
		"GTR":            lua_GTR_getter,
		"HighestPrec":    lua_HighestPrec_getter,
		"IDENT":          lua_IDENT_getter,
		"IF":             lua_IF_getter,
		"ILLEGAL":        lua_ILLEGAL_getter,
		"IMAG":           lua_IMAG_getter,
		"IMPORT":         lua_IMPORT_getter,
		"INC":            lua_INC_getter,
		"INT":            lua_INT_getter,
		"INTERFACE":      lua_INTERFACE_getter,
		"LAND":           lua_LAND_getter,
		"LBRACE":         lua_LBRACE_getter,
		"LBRACK":         lua_LBRACK_getter,
		"LEQ":            lua_LEQ_getter,
		"LOR":            lua_LOR_getter,
		"LPAREN":         lua_LPAREN_getter,
		"LSS":            lua_LSS_getter,
		"LowestPrec":     lua_LowestPrec_getter,
		"MAP":            lua_MAP_getter,
		"MUL":            lua_MUL_getter,
		"MUL_ASSIGN":     lua_MUL_ASSIGN_getter,
		"NEQ":            lua_NEQ_getter,
		"NOT":            lua_NOT_getter,
		"NoPos":          lua_NoPos_getter,
		"OR":             lua_OR_getter,
		"OR_ASSIGN":      lua_OR_ASSIGN_getter,
		"PACKAGE":        lua_PACKAGE_getter,
		"PERIOD":         lua_PERIOD_getter,
		"QUO":            lua_QUO_getter,
		"QUO_ASSIGN":     lua_QUO_ASSIGN_getter,
		"RANGE":          lua_RANGE_getter,
		"RBRACE":         lua_RBRACE_getter,
		"RBRACK":         lua_RBRACK_getter,
		"REM":            lua_REM_getter,
		"REM_ASSIGN":     lua_REM_ASSIGN_getter,
		"RETURN":         lua_RETURN_getter,
		"RPAREN":         lua_RPAREN_getter,
		"SELECT":         lua_SELECT_getter,
		"SEMICOLON":      lua_SEMICOLON_getter,
		"SHL":            lua_SHL_getter,
		"SHL_ASSIGN":     lua_SHL_ASSIGN_getter,
		"SHR":            lua_SHR_getter,
		"SHR_ASSIGN":     lua_SHR_ASSIGN_getter,
		"STRING":         lua_STRING_getter,
		"STRUCT":         lua_STRUCT_getter,
		"SUB":            lua_SUB_getter,
		"SUB_ASSIGN":     lua_SUB_ASSIGN_getter,
		"SWITCH":         lua_SWITCH_getter,
		"TILDE":          lua_TILDE_getter,
		"TYPE":           lua_TYPE_getter,
		"UnaryPrec":      lua_UnaryPrec_getter,
		"VAR":            lua_VAR_getter,
		"XOR":            lua_XOR_getter,
		"XOR_ASSIGN":     lua_XOR_ASSIGN_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("IsExported", L.NewFunction(lua_IsExported))
	tb.RawSetString("IsIdentifier", L.NewFunction(lua_IsIdentifier))
	tb.RawSetString("IsKeyword", L.NewFunction(lua_IsKeyword))
	tb.RawSetString("Lookup", L.NewFunction(lua_Lookup))
	tb.RawSetString("NewFileSet", L.NewFunction(lua_NewFileSet))

	// 注册所有类型
	registerFile(L, tb)
	registerFileSet(L, tb)
	registerPos(L, tb)
	registerPosition(L, tb)
	registerToken(L, tb)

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
//	local mypkg = require("token")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
