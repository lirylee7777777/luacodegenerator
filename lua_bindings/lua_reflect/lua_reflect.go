package lua_reflect

import (
	"luacodegenerator/pkg/converter"
	"unsafe"

	"reflect"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "reflect"

// ============================================================
//
// # ChanDir - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.ChanDir
// Lua 类型: ChanDir
// Metatable 名称: reflect.ChanDir
// LuaValueToChanDir 将 Lua 值转换为 Go *reflect.ChanDir 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.ChanDir: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChanDir(L *lua.LState, lv lua.LValue) *reflect.ChanDir {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.ChanDir)
	if !ok {
		L.ArgError(1, "is not '*reflect.ChanDir'")
		return nil
	}
	return obj
}

// ChanDirToLuaValue 将 Go *reflect.ChanDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanDirToLuaValue(L *lua.LState, obj *reflect.ChanDir) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.ChanDir")
}

func lua_ChanDir_String(L *lua.LState) int {
	if obj := LuaValueToChanDir(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerChanDir 注册 ChanDir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChanDir(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.ChanDir")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToChanDir(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_ChanDir_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToChanDir(L, L.Get(1))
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
	creatorFunc := func() *reflect.ChanDir { return new(reflect.ChanDir) }
	convertFunc := ChanDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ChanDir"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ChanDir", tb)
}

// ============================================================
//
// # Kind - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.Kind
// Lua 类型: Kind
// Metatable 名称: reflect.Kind
// LuaValueToKind 将 Lua 值转换为 Go *reflect.Kind 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.Kind: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToKind(L *lua.LState, lv lua.LValue) *reflect.Kind {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.Kind)
	if !ok {
		L.ArgError(1, "is not '*reflect.Kind'")
		return nil
	}
	return obj
}

// KindToLuaValue 将 Go *reflect.Kind 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func KindToLuaValue(L *lua.LState, obj *reflect.Kind) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.Kind")
}

func lua_Kind_String(L *lua.LState) int {
	if obj := LuaValueToKind(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerKind 注册 Kind 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerKind(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.Kind")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToKind(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Kind_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToKind(L, L.Get(1))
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
	creatorFunc := func() *reflect.Kind { return new(reflect.Kind) }
	convertFunc := KindToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Kind"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Kind", tb)
}

// ============================================================
//
// # MapIter - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.MapIter
// Lua 类型: MapIter
// Metatable 名称: reflect.MapIter
// LuaValueToMapIter 将 Lua 值转换为 Go *reflect.MapIter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.MapIter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMapIter(L *lua.LState, lv lua.LValue) *reflect.MapIter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.MapIter)
	if !ok {
		L.ArgError(1, "is not '*reflect.MapIter'")
		return nil
	}
	return obj
}

// MapIterToLuaValue 将 Go *reflect.MapIter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MapIterToLuaValue(L *lua.LState, obj *reflect.MapIter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.MapIter")
}

func lua_MapIter_Key(L *lua.LState) int {
	if obj := LuaValueToMapIter(L, L.Get(1)); obj != nil {

		result1 := obj.Key()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Key'")
	return 0
}

func lua_MapIter_Value(L *lua.LState) int {
	if obj := LuaValueToMapIter(L, L.Get(1)); obj != nil {

		result1 := obj.Value()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Value'")
	return 0
}

func lua_MapIter_Next(L *lua.LState) int {
	if obj := LuaValueToMapIter(L, L.Get(1)); obj != nil {

		result1 := obj.Next()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Next'")
	return 0
}

func lua_MapIter_Reset(L *lua.LState) int {
	if obj := LuaValueToMapIter(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		obj.Reset(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

// registerMapIter 注册 MapIter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMapIter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.MapIter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMapIter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Key":
				L.Push(L.NewFunction(lua_MapIter_Key))
				return 1
			case "Value":
				L.Push(L.NewFunction(lua_MapIter_Value))
				return 1
			case "Next":
				L.Push(L.NewFunction(lua_MapIter_Next))
				return 1
			case "Reset":
				L.Push(L.NewFunction(lua_MapIter_Reset))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMapIter(L, L.Get(1))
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
	creatorFunc := func() *reflect.MapIter { return new(reflect.MapIter) }
	convertFunc := MapIterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MapIter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MapIter", tb)
}

// ============================================================
//
// # Method - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.Method
// Lua 类型: Method
// Metatable 名称: reflect.Method
// LuaValueToMethod 将 Lua 值转换为 Go *reflect.Method 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.Method: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMethod(L *lua.LState, lv lua.LValue) *reflect.Method {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.Method)
	if !ok {
		L.ArgError(1, "is not '*reflect.Method'")
		return nil
	}
	return obj
}

// MethodToLuaValue 将 Go *reflect.Method 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MethodToLuaValue(L *lua.LState, obj *reflect.Method) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.Method")
}

// lua_Method_Name_getter 获取 Method.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Method_Name_getter(L *lua.LState, obj *reflect.Method) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_Method_Name_setter 设置 Method.Name 字段值
// Lua 用法: obj.Name = value
func lua_Method_Name_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Method_PkgPath_getter 获取 Method.PkgPath 字段值
// Lua 用法: local value = obj.PkgPath
func lua_Method_PkgPath_getter(L *lua.LState, obj *reflect.Method) int {
	var PkgPath = lua.LString(obj.PkgPath)
	L.Push(PkgPath)
	return 1
}

// lua_Method_PkgPath_setter 设置 Method.PkgPath 字段值
// Lua 用法: obj.PkgPath = value
func lua_Method_PkgPath_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var PkgPath = (string)(lua.LVAsString(L.Get(index)))
	obj.PkgPath = PkgPath
	return 0
}

// lua_Method_Type_getter 获取 Method.Type 字段值
// Lua 用法: local value = obj.Type
func lua_Method_Type_getter(L *lua.LState, obj *reflect.Method) int {
	var Type = TypeToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_Method_Type_setter 设置 Method.Type 字段值
// Lua 用法: obj.Type = value
func lua_Method_Type_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var Type reflect.Type
	if value := LuaValueToType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_Method_Func_getter 获取 Method.Func 字段值
// Lua 用法: local value = obj.Func
func lua_Method_Func_getter(L *lua.LState, obj *reflect.Method) int {
	var Func = ValueToLuaValue(L, &obj.Func)
	L.Push(Func)
	return 1
}

// lua_Method_Func_setter 设置 Method.Func 字段值
// Lua 用法: obj.Func = value
func lua_Method_Func_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var Func reflect.Value
	if value := LuaValueToValue(L, L.Get(index)); value != nil {
		Func = *value
	}
	obj.Func = Func
	return 0
}

// lua_Method_Index_getter 获取 Method.Index 字段值
// Lua 用法: local value = obj.Index
func lua_Method_Index_getter(L *lua.LState, obj *reflect.Method) int {
	var Index = lua.LNumber(obj.Index)
	L.Push(Index)
	return 1
}

// lua_Method_Index_setter 设置 Method.Index 字段值
// Lua 用法: obj.Index = value
func lua_Method_Index_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var Index = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Index = Index
	return 0
}

func lua_Method_IsExported(L *lua.LState) int {
	if obj := LuaValueToMethod(L, L.Get(1)); obj != nil {

		result1 := obj.IsExported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsExported'")
	return 0
}

// registerMethod 注册 Method 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMethod(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.Method")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMethod(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "IsExported":
				L.Push(L.NewFunction(lua_Method_IsExported))
				return 1
			case "Name":
				return lua_Method_Name_getter(L, obj)
			case "PkgPath":
				return lua_Method_PkgPath_getter(L, obj)
			case "Type":
				return lua_Method_Type_getter(L, obj)
			case "Func":
				return lua_Method_Func_getter(L, obj)
			case "Index":
				return lua_Method_Index_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMethod(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Method_Name_setter(L, obj, 3)
			case "PkgPath":
				return lua_Method_PkgPath_setter(L, obj, 3)
			case "Type":
				return lua_Method_Type_setter(L, obj, 3)
			case "Func":
				return lua_Method_Func_setter(L, obj, 3)
			case "Index":
				return lua_Method_Index_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.Method { return new(reflect.Method) }
	convertFunc := MethodToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Method"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Method", tb)
}

// ============================================================
//
// # SelectCase - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.SelectCase
// Lua 类型: SelectCase
// Metatable 名称: reflect.SelectCase
// LuaValueToSelectCase 将 Lua 值转换为 Go *reflect.SelectCase 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.SelectCase: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelectCase(L *lua.LState, lv lua.LValue) *reflect.SelectCase {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.SelectCase)
	if !ok {
		L.ArgError(1, "is not '*reflect.SelectCase'")
		return nil
	}
	return obj
}

// SelectCaseToLuaValue 将 Go *reflect.SelectCase 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectCaseToLuaValue(L *lua.LState, obj *reflect.SelectCase) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.SelectCase")
}

// lua_SelectCase_Dir_getter 获取 SelectCase.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_SelectCase_Dir_getter(L *lua.LState, obj *reflect.SelectCase) int {
	var Dir = lua.LNumber(obj.Dir)
	L.Push(Dir)
	return 1
}

// lua_SelectCase_Dir_setter 设置 SelectCase.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_SelectCase_Dir_setter(L *lua.LState, obj *reflect.SelectCase, index int) int {
	var Dir = (reflect.SelectDir)(lua.LVAsNumber(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_SelectCase_Chan_getter 获取 SelectCase.Chan 字段值
// Lua 用法: local value = obj.Chan
func lua_SelectCase_Chan_getter(L *lua.LState, obj *reflect.SelectCase) int {
	var Chan = ValueToLuaValue(L, &obj.Chan)
	L.Push(Chan)
	return 1
}

// lua_SelectCase_Chan_setter 设置 SelectCase.Chan 字段值
// Lua 用法: obj.Chan = value
func lua_SelectCase_Chan_setter(L *lua.LState, obj *reflect.SelectCase, index int) int {
	var Chan reflect.Value
	if value := LuaValueToValue(L, L.Get(index)); value != nil {
		Chan = *value
	}
	obj.Chan = Chan
	return 0
}

// lua_SelectCase_Send_getter 获取 SelectCase.Send 字段值
// Lua 用法: local value = obj.Send
func lua_SelectCase_Send_getter(L *lua.LState, obj *reflect.SelectCase) int {
	var Send = ValueToLuaValue(L, &obj.Send)
	L.Push(Send)
	return 1
}

// lua_SelectCase_Send_setter 设置 SelectCase.Send 字段值
// Lua 用法: obj.Send = value
func lua_SelectCase_Send_setter(L *lua.LState, obj *reflect.SelectCase, index int) int {
	var Send reflect.Value
	if value := LuaValueToValue(L, L.Get(index)); value != nil {
		Send = *value
	}
	obj.Send = Send
	return 0
}

// registerSelectCase 注册 SelectCase 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectCase(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.SelectCase")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSelectCase(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Dir":
				return lua_SelectCase_Dir_getter(L, obj)
			case "Chan":
				return lua_SelectCase_Chan_getter(L, obj)
			case "Send":
				return lua_SelectCase_Send_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSelectCase(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Dir":
				return lua_SelectCase_Dir_setter(L, obj, 3)
			case "Chan":
				return lua_SelectCase_Chan_setter(L, obj, 3)
			case "Send":
				return lua_SelectCase_Send_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.SelectCase { return new(reflect.SelectCase) }
	convertFunc := SelectCaseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectCase"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SelectCase", tb)
}

// ============================================================
//
// # SelectDir - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.SelectDir
// Lua 类型: SelectDir
// Metatable 名称: reflect.SelectDir
// LuaValueToSelectDir 将 Lua 值转换为 Go *reflect.SelectDir 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.SelectDir: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelectDir(L *lua.LState, lv lua.LValue) *reflect.SelectDir {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.SelectDir)
	if !ok {
		L.ArgError(1, "is not '*reflect.SelectDir'")
		return nil
	}
	return obj
}

// SelectDirToLuaValue 将 Go *reflect.SelectDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectDirToLuaValue(L *lua.LState, obj *reflect.SelectDir) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.SelectDir")
} // registerSelectDir 注册 SelectDir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectDir(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.SelectDir")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSelectDir(L, L.Get(1))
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
		obj := LuaValueToSelectDir(L, L.Get(1))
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
	creatorFunc := func() *reflect.SelectDir { return new(reflect.SelectDir) }
	convertFunc := SelectDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectDir"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SelectDir", tb)
}

// ============================================================
//
// # SliceHeader - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.SliceHeader
// Lua 类型: SliceHeader
// Metatable 名称: reflect.SliceHeader
// LuaValueToSliceHeader 将 Lua 值转换为 Go *reflect.SliceHeader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.SliceHeader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSliceHeader(L *lua.LState, lv lua.LValue) *reflect.SliceHeader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.SliceHeader)
	if !ok {
		L.ArgError(1, "is not '*reflect.SliceHeader'")
		return nil
	}
	return obj
}

// SliceHeaderToLuaValue 将 Go *reflect.SliceHeader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SliceHeaderToLuaValue(L *lua.LState, obj *reflect.SliceHeader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.SliceHeader")
}

// lua_SliceHeader_Data_getter 获取 SliceHeader.Data 字段值
// Lua 用法: local value = obj.Data
func lua_SliceHeader_Data_getter(L *lua.LState, obj *reflect.SliceHeader) int {
	var Data = lua.LNumber(obj.Data)
	L.Push(Data)
	return 1
}

// lua_SliceHeader_Data_setter 设置 SliceHeader.Data 字段值
// Lua 用法: obj.Data = value
func lua_SliceHeader_Data_setter(L *lua.LState, obj *reflect.SliceHeader, index int) int {
	var Data = (uintptr)(lua.LVAsNumber(L.Get(index)))
	obj.Data = Data
	return 0
}

// lua_SliceHeader_Len_getter 获取 SliceHeader.Len 字段值
// Lua 用法: local value = obj.Len
func lua_SliceHeader_Len_getter(L *lua.LState, obj *reflect.SliceHeader) int {
	var Len = lua.LNumber(obj.Len)
	L.Push(Len)
	return 1
}

// lua_SliceHeader_Len_setter 设置 SliceHeader.Len 字段值
// Lua 用法: obj.Len = value
func lua_SliceHeader_Len_setter(L *lua.LState, obj *reflect.SliceHeader, index int) int {
	var Len = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Len = Len
	return 0
}

// lua_SliceHeader_Cap_getter 获取 SliceHeader.Cap 字段值
// Lua 用法: local value = obj.Cap
func lua_SliceHeader_Cap_getter(L *lua.LState, obj *reflect.SliceHeader) int {
	var Cap = lua.LNumber(obj.Cap)
	L.Push(Cap)
	return 1
}

// lua_SliceHeader_Cap_setter 设置 SliceHeader.Cap 字段值
// Lua 用法: obj.Cap = value
func lua_SliceHeader_Cap_setter(L *lua.LState, obj *reflect.SliceHeader, index int) int {
	var Cap = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Cap = Cap
	return 0
}

// registerSliceHeader 注册 SliceHeader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSliceHeader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.SliceHeader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSliceHeader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Data":
				return lua_SliceHeader_Data_getter(L, obj)
			case "Len":
				return lua_SliceHeader_Len_getter(L, obj)
			case "Cap":
				return lua_SliceHeader_Cap_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSliceHeader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Data":
				return lua_SliceHeader_Data_setter(L, obj, 3)
			case "Len":
				return lua_SliceHeader_Len_setter(L, obj, 3)
			case "Cap":
				return lua_SliceHeader_Cap_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.SliceHeader { return new(reflect.SliceHeader) }
	convertFunc := SliceHeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SliceHeader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SliceHeader", tb)
}

// ============================================================
//
// # StringHeader - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.StringHeader
// Lua 类型: StringHeader
// Metatable 名称: reflect.StringHeader
// LuaValueToStringHeader 将 Lua 值转换为 Go *reflect.StringHeader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.StringHeader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStringHeader(L *lua.LState, lv lua.LValue) *reflect.StringHeader {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.StringHeader)
	if !ok {
		L.ArgError(1, "is not '*reflect.StringHeader'")
		return nil
	}
	return obj
}

// StringHeaderToLuaValue 将 Go *reflect.StringHeader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StringHeaderToLuaValue(L *lua.LState, obj *reflect.StringHeader) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.StringHeader")
}

// lua_StringHeader_Data_getter 获取 StringHeader.Data 字段值
// Lua 用法: local value = obj.Data
func lua_StringHeader_Data_getter(L *lua.LState, obj *reflect.StringHeader) int {
	var Data = lua.LNumber(obj.Data)
	L.Push(Data)
	return 1
}

// lua_StringHeader_Data_setter 设置 StringHeader.Data 字段值
// Lua 用法: obj.Data = value
func lua_StringHeader_Data_setter(L *lua.LState, obj *reflect.StringHeader, index int) int {
	var Data = (uintptr)(lua.LVAsNumber(L.Get(index)))
	obj.Data = Data
	return 0
}

// lua_StringHeader_Len_getter 获取 StringHeader.Len 字段值
// Lua 用法: local value = obj.Len
func lua_StringHeader_Len_getter(L *lua.LState, obj *reflect.StringHeader) int {
	var Len = lua.LNumber(obj.Len)
	L.Push(Len)
	return 1
}

// lua_StringHeader_Len_setter 设置 StringHeader.Len 字段值
// Lua 用法: obj.Len = value
func lua_StringHeader_Len_setter(L *lua.LState, obj *reflect.StringHeader, index int) int {
	var Len = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Len = Len
	return 0
}

// registerStringHeader 注册 StringHeader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStringHeader(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.StringHeader")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringHeader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Data":
				return lua_StringHeader_Data_getter(L, obj)
			case "Len":
				return lua_StringHeader_Len_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringHeader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Data":
				return lua_StringHeader_Data_setter(L, obj, 3)
			case "Len":
				return lua_StringHeader_Len_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.StringHeader { return new(reflect.StringHeader) }
	convertFunc := StringHeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StringHeader"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StringHeader", tb)
}

// ============================================================
//
// # StructField - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.StructField
// Lua 类型: StructField
// Metatable 名称: reflect.StructField
// LuaValueToStructField 将 Lua 值转换为 Go *reflect.StructField 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.StructField: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStructField(L *lua.LState, lv lua.LValue) *reflect.StructField {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.StructField)
	if !ok {
		L.ArgError(1, "is not '*reflect.StructField'")
		return nil
	}
	return obj
}

// StructFieldToLuaValue 将 Go *reflect.StructField 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructFieldToLuaValue(L *lua.LState, obj *reflect.StructField) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.StructField")
}

// lua_StructField_Name_getter 获取 StructField.Name 字段值
// Lua 用法: local value = obj.Name
func lua_StructField_Name_getter(L *lua.LState, obj *reflect.StructField) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_StructField_Name_setter 设置 StructField.Name 字段值
// Lua 用法: obj.Name = value
func lua_StructField_Name_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_StructField_PkgPath_getter 获取 StructField.PkgPath 字段值
// Lua 用法: local value = obj.PkgPath
func lua_StructField_PkgPath_getter(L *lua.LState, obj *reflect.StructField) int {
	var PkgPath = lua.LString(obj.PkgPath)
	L.Push(PkgPath)
	return 1
}

// lua_StructField_PkgPath_setter 设置 StructField.PkgPath 字段值
// Lua 用法: obj.PkgPath = value
func lua_StructField_PkgPath_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var PkgPath = (string)(lua.LVAsString(L.Get(index)))
	obj.PkgPath = PkgPath
	return 0
}

// lua_StructField_Type_getter 获取 StructField.Type 字段值
// Lua 用法: local value = obj.Type
func lua_StructField_Type_getter(L *lua.LState, obj *reflect.StructField) int {
	var Type = TypeToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_StructField_Type_setter 设置 StructField.Type 字段值
// Lua 用法: obj.Type = value
func lua_StructField_Type_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Type reflect.Type
	if value := LuaValueToType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_StructField_Tag_getter 获取 StructField.Tag 字段值
// Lua 用法: local value = obj.Tag
func lua_StructField_Tag_getter(L *lua.LState, obj *reflect.StructField) int {
	var Tag = lua.LString(obj.Tag)
	L.Push(Tag)
	return 1
}

// lua_StructField_Tag_setter 设置 StructField.Tag 字段值
// Lua 用法: obj.Tag = value
func lua_StructField_Tag_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Tag = (reflect.StructTag)(lua.LVAsString(L.Get(index)))
	obj.Tag = Tag
	return 0
}

// lua_StructField_Offset_getter 获取 StructField.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_StructField_Offset_getter(L *lua.LState, obj *reflect.StructField) int {
	var Offset = lua.LNumber(obj.Offset)
	L.Push(Offset)
	return 1
}

// lua_StructField_Offset_setter 设置 StructField.Offset 字段值
// Lua 用法: obj.Offset = value
func lua_StructField_Offset_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Offset = (uintptr)(lua.LVAsNumber(L.Get(index)))
	obj.Offset = Offset
	return 0
}

// lua_StructField_Index_getter 获取 StructField.Index 字段值
// Lua 用法: local value = obj.Index
func lua_StructField_Index_getter(L *lua.LState, obj *reflect.StructField) int {
	var Index = L.NewTable()
	if len(obj.Index) > 0 {
		for _, gv := range obj.Index {
			var Index_item = lua.LNumber(gv)
			Index.Append(Index_item)
		}
	}
	L.Push(Index)
	return 1
}

// lua_StructField_Index_setter 设置 StructField.Index 字段值
// Lua 用法: obj.Index = value
func lua_StructField_Index_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Index = []int{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
			Index = append(Index, gv)
		}
	}
	obj.Index = Index
	return 0
}

// lua_StructField_Anonymous_getter 获取 StructField.Anonymous 字段值
// Lua 用法: local value = obj.Anonymous
func lua_StructField_Anonymous_getter(L *lua.LState, obj *reflect.StructField) int {
	var Anonymous = lua.LBool(obj.Anonymous)
	L.Push(Anonymous)
	return 1
}

// lua_StructField_Anonymous_setter 设置 StructField.Anonymous 字段值
// Lua 用法: obj.Anonymous = value
func lua_StructField_Anonymous_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Anonymous = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Anonymous = Anonymous
	return 0
}

func lua_StructField_IsExported(L *lua.LState) int {
	if obj := LuaValueToStructField(L, L.Get(1)); obj != nil {

		result1 := obj.IsExported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsExported'")
	return 0
}

// registerStructField 注册 StructField 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStructField(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.StructField")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructField(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "IsExported":
				L.Push(L.NewFunction(lua_StructField_IsExported))
				return 1
			case "Name":
				return lua_StructField_Name_getter(L, obj)
			case "PkgPath":
				return lua_StructField_PkgPath_getter(L, obj)
			case "Type":
				return lua_StructField_Type_getter(L, obj)
			case "Tag":
				return lua_StructField_Tag_getter(L, obj)
			case "Offset":
				return lua_StructField_Offset_getter(L, obj)
			case "Index":
				return lua_StructField_Index_getter(L, obj)
			case "Anonymous":
				return lua_StructField_Anonymous_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructField(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_StructField_Name_setter(L, obj, 3)
			case "PkgPath":
				return lua_StructField_PkgPath_setter(L, obj, 3)
			case "Type":
				return lua_StructField_Type_setter(L, obj, 3)
			case "Tag":
				return lua_StructField_Tag_setter(L, obj, 3)
			case "Offset":
				return lua_StructField_Offset_setter(L, obj, 3)
			case "Index":
				return lua_StructField_Index_setter(L, obj, 3)
			case "Anonymous":
				return lua_StructField_Anonymous_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.StructField { return new(reflect.StructField) }
	convertFunc := StructFieldToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructField"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StructField", tb)
}

// ============================================================
//
// # StructTag - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.StructTag
// Lua 类型: StructTag
// Metatable 名称: reflect.StructTag
// LuaValueToStructTag 将 Lua 值转换为 Go *reflect.StructTag 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.StructTag: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStructTag(L *lua.LState, lv lua.LValue) *reflect.StructTag {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.StructTag)
	if !ok {
		L.ArgError(1, "is not '*reflect.StructTag'")
		return nil
	}
	return obj
}

// StructTagToLuaValue 将 Go *reflect.StructTag 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructTagToLuaValue(L *lua.LState, obj *reflect.StructTag) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.StructTag")
}

func lua_StructTag_Get(L *lua.LState) int {
	if obj := LuaValueToStructTag(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Get(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_StructTag_Lookup(L *lua.LState) int {
	if obj := LuaValueToStructTag(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Lookup(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Lookup'")
	return 0
}

// registerStructTag 注册 StructTag 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStructTag(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.StructTag")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructTag(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Get":
				L.Push(L.NewFunction(lua_StructTag_Get))
				return 1
			case "Lookup":
				L.Push(L.NewFunction(lua_StructTag_Lookup))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructTag(L, L.Get(1))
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
	creatorFunc := func() *reflect.StructTag { return new(reflect.StructTag) }
	convertFunc := StructTagToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructTag"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StructTag", tb)
}

// ============================================================
//
// # Type - Lua 类型绑定
//
// ============================================================

// Go 类型: reflect.Type
// Lua 类型: Type
// Metatable 名称: reflect.Type
// LuaValueToType 将 Lua 值转换为 Go reflect.Type 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - reflect.Type: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToType(L *lua.LState, lv lua.LValue) reflect.Type {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(reflect.Type)
	if !ok {
		L.ArgError(1, "is not 'reflect.Type'")
		return nil
	}
	return obj
}

// TypeToLuaValue 将 Go reflect.Type 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeToLuaValue(L *lua.LState, obj reflect.Type) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.Type")
}

func lua_Type_Align(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Align()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Align'")
	return 0
}

func lua_Type_FieldAlign(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.FieldAlign()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FieldAlign'")
	return 0
}

func lua_Type_Method(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Method(arg1)

		var lresult1 = MethodToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Method'")
	return 0
}

func lua_Type_MethodByName(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.MethodByName(arg1)

		var lresult1 = MethodToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MethodByName'")
	return 0
}

func lua_Type_NumMethod(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.NumMethod()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumMethod'")
	return 0
}

func lua_Type_Name(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Type_PkgPath(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.PkgPath()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PkgPath'")
	return 0
}

func lua_Type_Size(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_Type_String(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Type_Kind(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Kind()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Kind'")
	return 0
}

func lua_Type_Implements(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 reflect.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Implements(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Implements'")
	return 0
}

func lua_Type_AssignableTo(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 reflect.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.AssignableTo(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AssignableTo'")
	return 0
}

func lua_Type_ConvertibleTo(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 reflect.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.ConvertibleTo(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ConvertibleTo'")
	return 0
}

func lua_Type_Comparable(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Comparable()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Comparable'")
	return 0
}

func lua_Type_Bits(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Bits()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bits'")
	return 0
}

func lua_Type_ChanDir(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.ChanDir()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ChanDir'")
	return 0
}

func lua_Type_IsVariadic(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.IsVariadic()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsVariadic'")
	return 0
}

func lua_Type_Elem(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Type_Field(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Field(arg1)

		var lresult1 = StructFieldToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Field'")
	return 0
}

func lua_Type_FieldByIndex(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = []int{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.FieldByIndex(arg1)

		var lresult1 = StructFieldToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FieldByIndex'")
	return 0
}

func lua_Type_FieldByName(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.FieldByName(arg1)

		var lresult1 = StructFieldToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'FieldByName'")
	return 0
}

func lua_Type_FieldByNameFunc(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 func(string) bool
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 string) bool {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LString(a1)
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

		result1, result2 := obj.FieldByNameFunc(arg1)

		var lresult1 = StructFieldToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'FieldByNameFunc'")
	return 0
}

func lua_Type_In(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.In(arg1)

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'In'")
	return 0
}

func lua_Type_Key(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Key()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Key'")
	return 0
}

func lua_Type_Len(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Type_NumField(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.NumField()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumField'")
	return 0
}

func lua_Type_NumIn(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.NumIn()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumIn'")
	return 0
}

func lua_Type_NumOut(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.NumOut()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumOut'")
	return 0
}

func lua_Type_Out(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Out(arg1)

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Out'")
	return 0
}

func lua_Type_OverflowComplex(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(complex128)

		result1 := obj.OverflowComplex(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowComplex'")
	return 0
}

func lua_Type_OverflowFloat(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (float64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowFloat(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowFloat'")
	return 0
}

func lua_Type_OverflowInt(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowInt(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowInt'")
	return 0
}

func lua_Type_OverflowUint(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {
		var arg1 = (uint64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowUint(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowUint'")
	return 0
}

func lua_Type_CanSeq(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.CanSeq()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanSeq'")
	return 0
}

func lua_Type_CanSeq2(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.CanSeq2()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanSeq2'")
	return 0
}

// registerType 注册 Type 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerType(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.Type")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToType(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Align":
				L.Push(L.NewFunction(lua_Type_Align))
				return 1
			case "FieldAlign":
				L.Push(L.NewFunction(lua_Type_FieldAlign))
				return 1
			case "Method":
				L.Push(L.NewFunction(lua_Type_Method))
				return 1
			case "MethodByName":
				L.Push(L.NewFunction(lua_Type_MethodByName))
				return 1
			case "NumMethod":
				L.Push(L.NewFunction(lua_Type_NumMethod))
				return 1
			case "Name":
				L.Push(L.NewFunction(lua_Type_Name))
				return 1
			case "PkgPath":
				L.Push(L.NewFunction(lua_Type_PkgPath))
				return 1
			case "Size":
				L.Push(L.NewFunction(lua_Type_Size))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Type_String))
				return 1
			case "Kind":
				L.Push(L.NewFunction(lua_Type_Kind))
				return 1
			case "Implements":
				L.Push(L.NewFunction(lua_Type_Implements))
				return 1
			case "AssignableTo":
				L.Push(L.NewFunction(lua_Type_AssignableTo))
				return 1
			case "ConvertibleTo":
				L.Push(L.NewFunction(lua_Type_ConvertibleTo))
				return 1
			case "Comparable":
				L.Push(L.NewFunction(lua_Type_Comparable))
				return 1
			case "Bits":
				L.Push(L.NewFunction(lua_Type_Bits))
				return 1
			case "ChanDir":
				L.Push(L.NewFunction(lua_Type_ChanDir))
				return 1
			case "IsVariadic":
				L.Push(L.NewFunction(lua_Type_IsVariadic))
				return 1
			case "Elem":
				L.Push(L.NewFunction(lua_Type_Elem))
				return 1
			case "Field":
				L.Push(L.NewFunction(lua_Type_Field))
				return 1
			case "FieldByIndex":
				L.Push(L.NewFunction(lua_Type_FieldByIndex))
				return 1
			case "FieldByName":
				L.Push(L.NewFunction(lua_Type_FieldByName))
				return 1
			case "FieldByNameFunc":
				L.Push(L.NewFunction(lua_Type_FieldByNameFunc))
				return 1
			case "In":
				L.Push(L.NewFunction(lua_Type_In))
				return 1
			case "Key":
				L.Push(L.NewFunction(lua_Type_Key))
				return 1
			case "Len":
				L.Push(L.NewFunction(lua_Type_Len))
				return 1
			case "NumField":
				L.Push(L.NewFunction(lua_Type_NumField))
				return 1
			case "NumIn":
				L.Push(L.NewFunction(lua_Type_NumIn))
				return 1
			case "NumOut":
				L.Push(L.NewFunction(lua_Type_NumOut))
				return 1
			case "Out":
				L.Push(L.NewFunction(lua_Type_Out))
				return 1
			case "OverflowComplex":
				L.Push(L.NewFunction(lua_Type_OverflowComplex))
				return 1
			case "OverflowFloat":
				L.Push(L.NewFunction(lua_Type_OverflowFloat))
				return 1
			case "OverflowInt":
				L.Push(L.NewFunction(lua_Type_OverflowInt))
				return 1
			case "OverflowUint":
				L.Push(L.NewFunction(lua_Type_OverflowUint))
				return 1
			case "CanSeq":
				L.Push(L.NewFunction(lua_Type_CanSeq))
				return 1
			case "CanSeq2":
				L.Push(L.NewFunction(lua_Type_CanSeq2))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToType(L, L.Get(1))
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
	creatorFunc := func() reflect.Type { return nil }
	convertFunc := TypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Type"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Type", tb)
}

// ============================================================
//
// # Value - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.Value
// Lua 类型: Value
// Metatable 名称: reflect.Value
// LuaValueToValue 将 Lua 值转换为 Go *reflect.Value 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.Value: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToValue(L *lua.LState, lv lua.LValue) *reflect.Value {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.Value)
	if !ok {
		L.ArgError(1, "is not '*reflect.Value'")
		return nil
	}
	return obj
}

// ValueToLuaValue 将 Go *reflect.Value 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueToLuaValue(L *lua.LState, obj *reflect.Value) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.Value")
}

// // lua_Value_flag_getter 获取 Value.flag 字段值
// // Lua 用法: local value = obj.flag
// func lua_Value_flag_getter(L *lua.LState, obj *reflect.Value) int {
// 	var flag = lua.LNumber(obj.flag)
// 	L.Push(flag)
// 	return 1
// }

// // lua_Value_flag_setter 设置 Value.flag 字段值
// // Lua 用法: obj.flag = value
// func lua_Value_flag_setter(L *lua.LState, obj *reflect.Value, index int) int {
// 	var flag = (reflect.flag)(lua.LVAsNumber(L.Get(index)))
// 	obj.flag = flag
// 	return 0
// }

func lua_Value_Addr(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_Value_Bool(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Bool()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bool'")
	return 0
}

func lua_Value_Bytes(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Bytes()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bytes'")
	return 0
}

func lua_Value_CanAddr(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanAddr()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanAddr'")
	return 0
}

func lua_Value_CanSet(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanSet()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanSet'")
	return 0
}

func lua_Value_Call(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = []reflect.Value{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv reflect.Value
				if value := LuaValueToValue(L, tb.RawGetInt(i)); value != nil {
					gv = *value
				}
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Call(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = ValueToLuaValue(L, &gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Call'")
	return 0
}

func lua_Value_CallSlice(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = []reflect.Value{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv reflect.Value
				if value := LuaValueToValue(L, tb.RawGetInt(i)); value != nil {
					gv = *value
				}
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.CallSlice(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = ValueToLuaValue(L, &gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CallSlice'")
	return 0
}

func lua_Value_Cap(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Cap()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cap'")
	return 0
}

func lua_Value_Close(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		obj.Close()

		return 0
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_Value_CanComplex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanComplex()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanComplex'")
	return 0
}

func lua_Value_Complex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Complex()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Complex'")
	return 0
}

func lua_Value_Elem(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Value_Field(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Field(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Field'")
	return 0
}

func lua_Value_FieldByIndex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = []int{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.FieldByIndex(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FieldByIndex'")
	return 0
}

func lua_Value_FieldByIndexErr(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = []int{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1, result2 := obj.FieldByIndexErr(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'FieldByIndexErr'")
	return 0
}

func lua_Value_FieldByName(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FieldByName(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FieldByName'")
	return 0
}

func lua_Value_FieldByNameFunc(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 func(string) bool
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 string) bool {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LString(a1)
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

		result1 := obj.FieldByNameFunc(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FieldByNameFunc'")
	return 0
}

func lua_Value_CanFloat(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanFloat()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanFloat'")
	return 0
}

func lua_Value_Float(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Float()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Float'")
	return 0
}

func lua_Value_Index(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Index(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Index'")
	return 0
}

func lua_Value_CanInt(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanInt()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanInt'")
	return 0
}

func lua_Value_Int(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Int()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Int'")
	return 0
}

func lua_Value_CanInterface(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanInterface()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanInterface'")
	return 0
}

func lua_Value_Interface(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Interface()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Interface'")
	return 0
}

func lua_Value_InterfaceData(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.InterfaceData()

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
	L.ArgError(1, "does not 'InterfaceData'")
	return 0
}

func lua_Value_IsNil(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsNil()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsNil'")
	return 0
}

func lua_Value_IsValid(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

func lua_Value_IsZero(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsZero()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsZero'")
	return 0
}

func lua_Value_SetZero(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		obj.SetZero()

		return 0
	}
	L.ArgError(1, "does not 'SetZero'")
	return 0
}

func lua_Value_Kind(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Kind()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Kind'")
	return 0
}

func lua_Value_Len(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Value_Method(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Method(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Method'")
	return 0
}

func lua_Value_NumMethod(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.NumMethod()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumMethod'")
	return 0
}

func lua_Value_MethodByName(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.MethodByName(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MethodByName'")
	return 0
}

func lua_Value_NumField(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.NumField()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumField'")
	return 0
}

func lua_Value_OverflowComplex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(complex128)

		result1 := obj.OverflowComplex(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowComplex'")
	return 0
}

func lua_Value_OverflowFloat(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (float64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowFloat(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowFloat'")
	return 0
}

func lua_Value_OverflowInt(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowInt(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowInt'")
	return 0
}

func lua_Value_OverflowUint(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (uint64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.OverflowUint(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OverflowUint'")
	return 0
}

func lua_Value_Pointer(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Pointer()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pointer'")
	return 0
}

func lua_Value_Recv(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Recv()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Recv'")
	return 0
}

func lua_Value_Send(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		obj.Send(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Send'")
	return 0
}

func lua_Value_Set(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		obj.Set(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Set'")
	return 0
}

func lua_Value_SetBool(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetBool(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetBool'")
	return 0
}

func lua_Value_SetBytes(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		obj.SetBytes(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetBytes'")
	return 0
}

func lua_Value_SetComplex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(complex128)

		obj.SetComplex(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetComplex'")
	return 0
}

func lua_Value_SetFloat(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (float64)(lua.LVAsNumber(L.Get(2)))

		obj.SetFloat(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetFloat'")
	return 0
}

func lua_Value_SetInt(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))

		obj.SetInt(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetInt'")
	return 0
}

func lua_Value_SetLen(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetLen(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetLen'")
	return 0
}

func lua_Value_SetCap(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetCap(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetCap'")
	return 0
}

func lua_Value_SetUint(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (uint64)(lua.LVAsNumber(L.Get(2)))

		obj.SetUint(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetUint'")
	return 0
}

func lua_Value_SetPointer(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(unsafe.Pointer)

		obj.SetPointer(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetPointer'")
	return 0
}

func lua_Value_SetString(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.SetString(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetString'")
	return 0
}

func lua_Value_Slice(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.Slice(arg1, arg2)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Slice'")
	return 0
}

func lua_Value_Slice3(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))

		result1 := obj.Slice3(arg1, arg2, arg3)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Slice3'")
	return 0
}

func lua_Value_String(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Value_TryRecv(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1, result2 := obj.TryRecv()

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'TryRecv'")
	return 0
}

func lua_Value_TrySend(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.TrySend(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TrySend'")
	return 0
}

func lua_Value_Type(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_Value_CanUint(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.CanUint()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanUint'")
	return 0
}

func lua_Value_Uint(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Uint()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Uint'")
	return 0
}

func lua_Value_UnsafeAddr(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.UnsafeAddr()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnsafeAddr'")
	return 0
}

func lua_Value_UnsafePointer(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.UnsafePointer()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnsafePointer'")
	return 0
}

func lua_Value_Grow(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Grow(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Grow'")
	return 0
}

func lua_Value_Clear(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		obj.Clear()

		return 0
	}
	L.ArgError(1, "does not 'Clear'")
	return 0
}

func lua_Value_Convert(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Convert(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Convert'")
	return 0
}

func lua_Value_CanConvert(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.CanConvert(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CanConvert'")
	return 0
}

func lua_Value_Comparable(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Comparable()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Comparable'")
	return 0
}

func lua_Value_Equal(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Equal(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Equal'")
	return 0
}

// registerValue 注册 Value 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValue(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.Value")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValue(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Addr":
				L.Push(L.NewFunction(lua_Value_Addr))
				return 1
			case "Bool":
				L.Push(L.NewFunction(lua_Value_Bool))
				return 1
			case "Bytes":
				L.Push(L.NewFunction(lua_Value_Bytes))
				return 1
			case "CanAddr":
				L.Push(L.NewFunction(lua_Value_CanAddr))
				return 1
			case "CanSet":
				L.Push(L.NewFunction(lua_Value_CanSet))
				return 1
			case "Call":
				L.Push(L.NewFunction(lua_Value_Call))
				return 1
			case "CallSlice":
				L.Push(L.NewFunction(lua_Value_CallSlice))
				return 1
			case "Cap":
				L.Push(L.NewFunction(lua_Value_Cap))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_Value_Close))
				return 1
			case "CanComplex":
				L.Push(L.NewFunction(lua_Value_CanComplex))
				return 1
			case "Complex":
				L.Push(L.NewFunction(lua_Value_Complex))
				return 1
			case "Elem":
				L.Push(L.NewFunction(lua_Value_Elem))
				return 1
			case "Field":
				L.Push(L.NewFunction(lua_Value_Field))
				return 1
			case "FieldByIndex":
				L.Push(L.NewFunction(lua_Value_FieldByIndex))
				return 1
			case "FieldByIndexErr":
				L.Push(L.NewFunction(lua_Value_FieldByIndexErr))
				return 1
			case "FieldByName":
				L.Push(L.NewFunction(lua_Value_FieldByName))
				return 1
			case "FieldByNameFunc":
				L.Push(L.NewFunction(lua_Value_FieldByNameFunc))
				return 1
			case "CanFloat":
				L.Push(L.NewFunction(lua_Value_CanFloat))
				return 1
			case "Float":
				L.Push(L.NewFunction(lua_Value_Float))
				return 1
			case "Index":
				L.Push(L.NewFunction(lua_Value_Index))
				return 1
			case "CanInt":
				L.Push(L.NewFunction(lua_Value_CanInt))
				return 1
			case "Int":
				L.Push(L.NewFunction(lua_Value_Int))
				return 1
			case "CanInterface":
				L.Push(L.NewFunction(lua_Value_CanInterface))
				return 1
			case "Interface":
				L.Push(L.NewFunction(lua_Value_Interface))
				return 1
			case "InterfaceData":
				L.Push(L.NewFunction(lua_Value_InterfaceData))
				return 1
			case "IsNil":
				L.Push(L.NewFunction(lua_Value_IsNil))
				return 1
			case "IsValid":
				L.Push(L.NewFunction(lua_Value_IsValid))
				return 1
			case "IsZero":
				L.Push(L.NewFunction(lua_Value_IsZero))
				return 1
			case "SetZero":
				L.Push(L.NewFunction(lua_Value_SetZero))
				return 1
			case "Kind":
				L.Push(L.NewFunction(lua_Value_Kind))
				return 1
			case "Len":
				L.Push(L.NewFunction(lua_Value_Len))
				return 1
			case "Method":
				L.Push(L.NewFunction(lua_Value_Method))
				return 1
			case "NumMethod":
				L.Push(L.NewFunction(lua_Value_NumMethod))
				return 1
			case "MethodByName":
				L.Push(L.NewFunction(lua_Value_MethodByName))
				return 1
			case "NumField":
				L.Push(L.NewFunction(lua_Value_NumField))
				return 1
			case "OverflowComplex":
				L.Push(L.NewFunction(lua_Value_OverflowComplex))
				return 1
			case "OverflowFloat":
				L.Push(L.NewFunction(lua_Value_OverflowFloat))
				return 1
			case "OverflowInt":
				L.Push(L.NewFunction(lua_Value_OverflowInt))
				return 1
			case "OverflowUint":
				L.Push(L.NewFunction(lua_Value_OverflowUint))
				return 1
			case "Pointer":
				L.Push(L.NewFunction(lua_Value_Pointer))
				return 1
			case "Recv":
				L.Push(L.NewFunction(lua_Value_Recv))
				return 1
			case "Send":
				L.Push(L.NewFunction(lua_Value_Send))
				return 1
			case "Set":
				L.Push(L.NewFunction(lua_Value_Set))
				return 1
			case "SetBool":
				L.Push(L.NewFunction(lua_Value_SetBool))
				return 1
			case "SetBytes":
				L.Push(L.NewFunction(lua_Value_SetBytes))
				return 1
			case "SetComplex":
				L.Push(L.NewFunction(lua_Value_SetComplex))
				return 1
			case "SetFloat":
				L.Push(L.NewFunction(lua_Value_SetFloat))
				return 1
			case "SetInt":
				L.Push(L.NewFunction(lua_Value_SetInt))
				return 1
			case "SetLen":
				L.Push(L.NewFunction(lua_Value_SetLen))
				return 1
			case "SetCap":
				L.Push(L.NewFunction(lua_Value_SetCap))
				return 1
			case "SetUint":
				L.Push(L.NewFunction(lua_Value_SetUint))
				return 1
			case "SetPointer":
				L.Push(L.NewFunction(lua_Value_SetPointer))
				return 1
			case "SetString":
				L.Push(L.NewFunction(lua_Value_SetString))
				return 1
			case "Slice":
				L.Push(L.NewFunction(lua_Value_Slice))
				return 1
			case "Slice3":
				L.Push(L.NewFunction(lua_Value_Slice3))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Value_String))
				return 1
			case "TryRecv":
				L.Push(L.NewFunction(lua_Value_TryRecv))
				return 1
			case "TrySend":
				L.Push(L.NewFunction(lua_Value_TrySend))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_Value_Type))
				return 1
			case "CanUint":
				L.Push(L.NewFunction(lua_Value_CanUint))
				return 1
			case "Uint":
				L.Push(L.NewFunction(lua_Value_Uint))
				return 1
			case "UnsafeAddr":
				L.Push(L.NewFunction(lua_Value_UnsafeAddr))
				return 1
			case "UnsafePointer":
				L.Push(L.NewFunction(lua_Value_UnsafePointer))
				return 1
			case "Grow":
				L.Push(L.NewFunction(lua_Value_Grow))
				return 1
			case "Clear":
				L.Push(L.NewFunction(lua_Value_Clear))
				return 1
			case "Convert":
				L.Push(L.NewFunction(lua_Value_Convert))
				return 1
			case "CanConvert":
				L.Push(L.NewFunction(lua_Value_CanConvert))
				return 1
			case "Comparable":
				L.Push(L.NewFunction(lua_Value_Comparable))
				return 1
			case "Equal":
				L.Push(L.NewFunction(lua_Value_Equal))
				return 1
			// case "flag":
			// 	return lua_Value_flag_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValue(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			// case "flag":
			// 	return lua_Value_flag_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.Value { return new(reflect.Value) }
	convertFunc := ValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Value"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Value", tb)
}

// ============================================================
//
// # ValueError - Lua 类型绑定
//
// ============================================================

// Go 类型: *reflect.ValueError
// Lua 类型: ValueError
// Metatable 名称: reflect.ValueError
// LuaValueToValueError 将 Lua 值转换为 Go *reflect.ValueError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *reflect.ValueError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToValueError(L *lua.LState, lv lua.LValue) *reflect.ValueError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*reflect.ValueError)
	if !ok {
		L.ArgError(1, "is not '*reflect.ValueError'")
		return nil
	}
	return obj
}

// ValueErrorToLuaValue 将 Go *reflect.ValueError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueErrorToLuaValue(L *lua.LState, obj *reflect.ValueError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "reflect.ValueError")
}

// lua_ValueError_Method_getter 获取 ValueError.Method 字段值
// Lua 用法: local value = obj.Method
func lua_ValueError_Method_getter(L *lua.LState, obj *reflect.ValueError) int {
	var Method = lua.LString(obj.Method)
	L.Push(Method)
	return 1
}

// lua_ValueError_Method_setter 设置 ValueError.Method 字段值
// Lua 用法: obj.Method = value
func lua_ValueError_Method_setter(L *lua.LState, obj *reflect.ValueError, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
	return 0
}

// lua_ValueError_Kind_getter 获取 ValueError.Kind 字段值
// Lua 用法: local value = obj.Kind
func lua_ValueError_Kind_getter(L *lua.LState, obj *reflect.ValueError) int {
	var Kind = lua.LNumber(obj.Kind)
	L.Push(Kind)
	return 1
}

// lua_ValueError_Kind_setter 设置 ValueError.Kind 字段值
// Lua 用法: obj.Kind = value
func lua_ValueError_Kind_setter(L *lua.LState, obj *reflect.ValueError, index int) int {
	var Kind = (reflect.Kind)(lua.LVAsNumber(L.Get(index)))
	obj.Kind = Kind
	return 0
}

func lua_ValueError_Error(L *lua.LState) int {
	if obj := LuaValueToValueError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerValueError 注册 ValueError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValueError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("reflect.ValueError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValueError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_ValueError_Error))
				return 1
			case "Method":
				return lua_ValueError_Method_getter(L, obj)
			case "Kind":
				return lua_ValueError_Kind_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValueError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Method":
				return lua_ValueError_Method_setter(L, obj, 3)
			case "Kind":
				return lua_ValueError_Kind_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *reflect.ValueError { return new(reflect.ValueError) }
	convertFunc := ValueErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ValueError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ValueError", tb)
}

func lua_Append(L *lua.LState) int {
	var arg1 reflect.Value
	if value := LuaValueToValue(L, L.Get(1)); value != nil {
		arg1 = *value
	}
	var arg2 = []reflect.Value{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv reflect.Value
		if value := LuaValueToValue(L, L.Get(i)); value != nil {
			gv = *value
		}
		arg2 = append(arg2, gv)
	}

	result1 := reflect.Append(arg1, arg2...)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendSlice(L *lua.LState) int {
	var arg1 reflect.Value
	if value := LuaValueToValue(L, L.Get(1)); value != nil {
		arg1 = *value
	}
	var arg2 reflect.Value
	if value := LuaValueToValue(L, L.Get(2)); value != nil {
		arg2 = *value
	}

	result1 := reflect.AppendSlice(arg1, arg2)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

// func lua_ArenaNew(L *lua.LState) int {
// 	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))
// 	var arg2 reflect.Type
// 	if value := LuaValueToType(L, L.Get(2)); value != nil {
// 		arg2 = value
// 	}

// 	result1 := reflect.ArenaNew(arg1, arg2)

// 	var lresult1 = ValueToLuaValue(L, &result1)
// 	L.Push(lresult1)
// 	return 1
// }

func lua_ArrayOf(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 reflect.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := reflect.ArrayOf(arg1, arg2)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ChanOf(L *lua.LState) int {
	var arg1 = (reflect.ChanDir)(lua.LVAsNumber(L.Get(1)))
	var arg2 reflect.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := reflect.ChanOf(arg1, arg2)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Copy(L *lua.LState) int {
	var arg1 reflect.Value
	if value := LuaValueToValue(L, L.Get(1)); value != nil {
		arg1 = *value
	}
	var arg2 reflect.Value
	if value := LuaValueToValue(L, L.Get(2)); value != nil {
		arg2 = *value
	}

	result1 := reflect.Copy(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_DeepEqual(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := reflect.DeepEqual(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_FuncOf(L *lua.LState) int {
	var arg1 = []reflect.Type{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv reflect.Type
			if value := LuaValueToType(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = []reflect.Type{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv reflect.Type
			if value := LuaValueToType(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg2 = append(arg2, gv)
		}
	}
	var arg3 = (bool)(lua.LVAsBool(L.Get(3)))

	result1 := reflect.FuncOf(arg1, arg2, arg3)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Indirect(L *lua.LState) int {
	var arg1 reflect.Value
	if value := LuaValueToValue(L, L.Get(1)); value != nil {
		arg1 = *value
	}

	result1 := reflect.Indirect(arg1)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MakeChan(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := reflect.MakeChan(arg1, arg2)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MakeFunc(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 func([]reflect.Value) []reflect.Value
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		arg2 = func(a1 []reflect.Value) []reflect.Value {
			luaArgs := []lua.LValue{}
			if len(a1) > 0 {
				for _, gv := range a1 {
					var a1item = ValueToLuaValue(L, &gv)
					luaArgs = append(luaArgs, a1item)
				}
			}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = []reflect.Value{}
			if tb, ok := (L.Get(-1)).(*lua.LTable); ok {
				for i, len := 1, tb.Len(); i <= len; i++ {
					var gv reflect.Value
					if value := LuaValueToValue(L, tb.RawGetInt(i)); value != nil {
						gv = *value
					}
					r1 = append(r1, gv)
				}
			}
			L.Pop(1)
			return r1
		}
	}

	result1 := reflect.MakeFunc(arg1, arg2)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MakeMap(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.MakeMap(arg1)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MakeMapWithSize(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := reflect.MakeMapWithSize(arg1, arg2)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MakeSlice(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := reflect.MakeSlice(arg1, arg2, arg3)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MapOf(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 reflect.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := reflect.MapOf(arg1, arg2)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_New(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.New(arg1)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_NewAt(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(unsafe.Pointer)

	result1 := reflect.NewAt(arg1, arg2)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_PointerTo(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.PointerTo(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_PtrTo(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.PtrTo(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Select(L *lua.LState) int {
	var arg1 = []reflect.SelectCase{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv reflect.SelectCase
			if value := LuaValueToSelectCase(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}

	result1, result2, result3 := reflect.Select(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = ValueToLuaValue(L, &result2)
	L.Push(lresult2)
	var lresult3 = lua.LBool(result3)
	L.Push(lresult3)
	return 3
}

func lua_SliceAt(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(unsafe.Pointer)
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := reflect.SliceAt(arg1, arg2, arg3)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_SliceOf(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.SliceOf(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_StructOf(L *lua.LState) int {
	var arg1 = []reflect.StructField{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv reflect.StructField
			if value := LuaValueToStructField(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}

	result1 := reflect.StructOf(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Swapper(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))

	result1 := reflect.Swapper(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

		result1(arg1, arg2)

		return 0
	})
	L.Push(lresult1)
	return 1
}

// func lua_TypeFor(L *lua.LState) int {

// 	result1 := reflect.TypeFor()

// 	var lresult1 = TypeToLuaValue(L, result1)
// 	L.Push(lresult1)
// 	return 1
// }

func lua_TypeOf(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))

	result1 := reflect.TypeOf(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ValueOf(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))

	result1 := reflect.ValueOf(arg1)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_VisibleFields(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.VisibleFields(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = StructFieldToLuaValue(L, &gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_Zero(L *lua.LState) int {
	var arg1 reflect.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := reflect.Zero(arg1)

	var lresult1 = ValueToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

// lua_Array_getter 获取常量 Array 的值
// Lua 用法: local value = mypkg.Array
// 注意: 常量只读，无 setter
func lua_Array_getter(L *lua.LState) int {
	var Array = lua.LNumber(reflect.Array)
	L.Push(Array)
	return 1
}

// lua_Bool_getter 获取常量 Bool 的值
// Lua 用法: local value = mypkg.Bool
// 注意: 常量只读，无 setter
func lua_Bool_getter(L *lua.LState) int {
	var Bool = lua.LNumber(reflect.Bool)
	L.Push(Bool)
	return 1
}

// lua_BothDir_getter 获取常量 BothDir 的值
// Lua 用法: local value = mypkg.BothDir
// 注意: 常量只读，无 setter
func lua_BothDir_getter(L *lua.LState) int {
	var BothDir = lua.LNumber(reflect.BothDir)
	L.Push(BothDir)
	return 1
}

// lua_Chan_getter 获取常量 Chan 的值
// Lua 用法: local value = mypkg.Chan
// 注意: 常量只读，无 setter
func lua_Chan_getter(L *lua.LState) int {
	var Chan = lua.LNumber(reflect.Chan)
	L.Push(Chan)
	return 1
}

// lua_Complex128_getter 获取常量 Complex128 的值
// Lua 用法: local value = mypkg.Complex128
// 注意: 常量只读，无 setter
func lua_Complex128_getter(L *lua.LState) int {
	var Complex128 = lua.LNumber(reflect.Complex128)
	L.Push(Complex128)
	return 1
}

// lua_Complex64_getter 获取常量 Complex64 的值
// Lua 用法: local value = mypkg.Complex64
// 注意: 常量只读，无 setter
func lua_Complex64_getter(L *lua.LState) int {
	var Complex64 = lua.LNumber(reflect.Complex64)
	L.Push(Complex64)
	return 1
}

// lua_Float32_getter 获取常量 Float32 的值
// Lua 用法: local value = mypkg.Float32
// 注意: 常量只读，无 setter
func lua_Float32_getter(L *lua.LState) int {
	var Float32 = lua.LNumber(reflect.Float32)
	L.Push(Float32)
	return 1
}

// lua_Float64_getter 获取常量 Float64 的值
// Lua 用法: local value = mypkg.Float64
// 注意: 常量只读，无 setter
func lua_Float64_getter(L *lua.LState) int {
	var Float64 = lua.LNumber(reflect.Float64)
	L.Push(Float64)
	return 1
}

// lua_Func_getter 获取常量 Func 的值
// Lua 用法: local value = mypkg.Func
// 注意: 常量只读，无 setter
func lua_Func_getter(L *lua.LState) int {
	var Func = lua.LNumber(reflect.Func)
	L.Push(Func)
	return 1
}

// lua_Int_getter 获取常量 Int 的值
// Lua 用法: local value = mypkg.Int
// 注意: 常量只读，无 setter
func lua_Int_getter(L *lua.LState) int {
	var Int = lua.LNumber(reflect.Int)
	L.Push(Int)
	return 1
}

// lua_Int16_getter 获取常量 Int16 的值
// Lua 用法: local value = mypkg.Int16
// 注意: 常量只读，无 setter
func lua_Int16_getter(L *lua.LState) int {
	var Int16 = lua.LNumber(reflect.Int16)
	L.Push(Int16)
	return 1
}

// lua_Int32_getter 获取常量 Int32 的值
// Lua 用法: local value = mypkg.Int32
// 注意: 常量只读，无 setter
func lua_Int32_getter(L *lua.LState) int {
	var Int32 = lua.LNumber(reflect.Int32)
	L.Push(Int32)
	return 1
}

// lua_Int64_getter 获取常量 Int64 的值
// Lua 用法: local value = mypkg.Int64
// 注意: 常量只读，无 setter
func lua_Int64_getter(L *lua.LState) int {
	var Int64 = lua.LNumber(reflect.Int64)
	L.Push(Int64)
	return 1
}

// lua_Int8_getter 获取常量 Int8 的值
// Lua 用法: local value = mypkg.Int8
// 注意: 常量只读，无 setter
func lua_Int8_getter(L *lua.LState) int {
	var Int8 = lua.LNumber(reflect.Int8)
	L.Push(Int8)
	return 1
}

// lua_Interface_getter 获取常量 Interface 的值
// Lua 用法: local value = mypkg.Interface
// 注意: 常量只读，无 setter
func lua_Interface_getter(L *lua.LState) int {
	var Interface = lua.LNumber(reflect.Interface)
	L.Push(Interface)
	return 1
}

// lua_Invalid_getter 获取常量 Invalid 的值
// Lua 用法: local value = mypkg.Invalid
// 注意: 常量只读，无 setter
func lua_Invalid_getter(L *lua.LState) int {
	var Invalid = lua.LNumber(reflect.Invalid)
	L.Push(Invalid)
	return 1
}

// lua_Map_getter 获取常量 Map 的值
// Lua 用法: local value = mypkg.Map
// 注意: 常量只读，无 setter
func lua_Map_getter(L *lua.LState) int {
	var Map = lua.LNumber(reflect.Map)
	L.Push(Map)
	return 1
}

// lua_Pointer_getter 获取常量 Pointer 的值
// Lua 用法: local value = mypkg.Pointer
// 注意: 常量只读，无 setter
func lua_Pointer_getter(L *lua.LState) int {
	var Pointer = lua.LNumber(reflect.Pointer)
	L.Push(Pointer)
	return 1
}

// lua_Ptr_getter 获取常量 Ptr 的值
// Lua 用法: local value = mypkg.Ptr
// 注意: 常量只读，无 setter
func lua_Ptr_getter(L *lua.LState) int {
	var Ptr = lua.LNumber(reflect.Ptr)
	L.Push(Ptr)
	return 1
}

// lua_RecvDir_getter 获取常量 RecvDir 的值
// Lua 用法: local value = mypkg.RecvDir
// 注意: 常量只读，无 setter
func lua_RecvDir_getter(L *lua.LState) int {
	var RecvDir = lua.LNumber(reflect.RecvDir)
	L.Push(RecvDir)
	return 1
}

// lua_SelectDefault_getter 获取常量 SelectDefault 的值
// Lua 用法: local value = mypkg.SelectDefault
// 注意: 常量只读，无 setter
func lua_SelectDefault_getter(L *lua.LState) int {
	var SelectDefault = lua.LNumber(reflect.SelectDefault)
	L.Push(SelectDefault)
	return 1
}

// lua_SelectRecv_getter 获取常量 SelectRecv 的值
// Lua 用法: local value = mypkg.SelectRecv
// 注意: 常量只读，无 setter
func lua_SelectRecv_getter(L *lua.LState) int {
	var SelectRecv = lua.LNumber(reflect.SelectRecv)
	L.Push(SelectRecv)
	return 1
}

// lua_SelectSend_getter 获取常量 SelectSend 的值
// Lua 用法: local value = mypkg.SelectSend
// 注意: 常量只读，无 setter
func lua_SelectSend_getter(L *lua.LState) int {
	var SelectSend = lua.LNumber(reflect.SelectSend)
	L.Push(SelectSend)
	return 1
}

// lua_SendDir_getter 获取常量 SendDir 的值
// Lua 用法: local value = mypkg.SendDir
// 注意: 常量只读，无 setter
func lua_SendDir_getter(L *lua.LState) int {
	var SendDir = lua.LNumber(reflect.SendDir)
	L.Push(SendDir)
	return 1
}

// lua_Slice_getter 获取常量 Slice 的值
// Lua 用法: local value = mypkg.Slice
// 注意: 常量只读，无 setter
func lua_Slice_getter(L *lua.LState) int {
	var Slice = lua.LNumber(reflect.Slice)
	L.Push(Slice)
	return 1
}

// lua_String_getter 获取常量 String 的值
// Lua 用法: local value = mypkg.String
// 注意: 常量只读，无 setter
func lua_String_getter(L *lua.LState) int {
	var String = lua.LNumber(reflect.String)
	L.Push(String)
	return 1
}

// lua_Struct_getter 获取常量 Struct 的值
// Lua 用法: local value = mypkg.Struct
// 注意: 常量只读，无 setter
func lua_Struct_getter(L *lua.LState) int {
	var Struct = lua.LNumber(reflect.Struct)
	L.Push(Struct)
	return 1
}

// lua_Uint_getter 获取常量 Uint 的值
// Lua 用法: local value = mypkg.Uint
// 注意: 常量只读，无 setter
func lua_Uint_getter(L *lua.LState) int {
	var Uint = lua.LNumber(reflect.Uint)
	L.Push(Uint)
	return 1
}

// lua_Uint16_getter 获取常量 Uint16 的值
// Lua 用法: local value = mypkg.Uint16
// 注意: 常量只读，无 setter
func lua_Uint16_getter(L *lua.LState) int {
	var Uint16 = lua.LNumber(reflect.Uint16)
	L.Push(Uint16)
	return 1
}

// lua_Uint32_getter 获取常量 Uint32 的值
// Lua 用法: local value = mypkg.Uint32
// 注意: 常量只读，无 setter
func lua_Uint32_getter(L *lua.LState) int {
	var Uint32 = lua.LNumber(reflect.Uint32)
	L.Push(Uint32)
	return 1
}

// lua_Uint64_getter 获取常量 Uint64 的值
// Lua 用法: local value = mypkg.Uint64
// 注意: 常量只读，无 setter
func lua_Uint64_getter(L *lua.LState) int {
	var Uint64 = lua.LNumber(reflect.Uint64)
	L.Push(Uint64)
	return 1
}

// lua_Uint8_getter 获取常量 Uint8 的值
// Lua 用法: local value = mypkg.Uint8
// 注意: 常量只读，无 setter
func lua_Uint8_getter(L *lua.LState) int {
	var Uint8 = lua.LNumber(reflect.Uint8)
	L.Push(Uint8)
	return 1
}

// lua_Uintptr_getter 获取常量 Uintptr 的值
// Lua 用法: local value = mypkg.Uintptr
// 注意: 常量只读，无 setter
func lua_Uintptr_getter(L *lua.LState) int {
	var Uintptr = lua.LNumber(reflect.Uintptr)
	L.Push(Uintptr)
	return 1
}

// lua_UnsafePointer_getter 获取常量 UnsafePointer 的值
// Lua 用法: local value = mypkg.UnsafePointer
// 注意: 常量只读，无 setter
func lua_UnsafePointer_getter(L *lua.LState) int {
	var UnsafePointer = lua.LNumber(reflect.UnsafePointer)
	L.Push(UnsafePointer)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("reflect") 时执行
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
			case "Array":
				return lua_Array_getter(L)
			case "Bool":
				return lua_Bool_getter(L)
			case "BothDir":
				return lua_BothDir_getter(L)
			case "Chan":
				return lua_Chan_getter(L)
			case "Complex128":
				return lua_Complex128_getter(L)
			case "Complex64":
				return lua_Complex64_getter(L)
			case "Float32":
				return lua_Float32_getter(L)
			case "Float64":
				return lua_Float64_getter(L)
			case "Func":
				return lua_Func_getter(L)
			case "Int":
				return lua_Int_getter(L)
			case "Int16":
				return lua_Int16_getter(L)
			case "Int32":
				return lua_Int32_getter(L)
			case "Int64":
				return lua_Int64_getter(L)
			case "Int8":
				return lua_Int8_getter(L)
			case "Interface":
				return lua_Interface_getter(L)
			case "Invalid":
				return lua_Invalid_getter(L)
			case "Map":
				return lua_Map_getter(L)
			case "Pointer":
				return lua_Pointer_getter(L)
			case "Ptr":
				return lua_Ptr_getter(L)
			case "RecvDir":
				return lua_RecvDir_getter(L)
			case "SelectDefault":
				return lua_SelectDefault_getter(L)
			case "SelectRecv":
				return lua_SelectRecv_getter(L)
			case "SelectSend":
				return lua_SelectSend_getter(L)
			case "SendDir":
				return lua_SendDir_getter(L)
			case "Slice":
				return lua_Slice_getter(L)
			case "String":
				return lua_String_getter(L)
			case "Struct":
				return lua_Struct_getter(L)
			case "Uint":
				return lua_Uint_getter(L)
			case "Uint16":
				return lua_Uint16_getter(L)
			case "Uint32":
				return lua_Uint32_getter(L)
			case "Uint64":
				return lua_Uint64_getter(L)
			case "Uint8":
				return lua_Uint8_getter(L)
			case "Uintptr":
				return lua_Uintptr_getter(L)
			case "UnsafePointer":
				return lua_UnsafePointer_getter(L)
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
	tb.RawSetString("Append", L.NewFunction(lua_Append))
	tb.RawSetString("AppendSlice", L.NewFunction(lua_AppendSlice))
	// tb.RawSetString("ArenaNew", L.NewFunction(lua_ArenaNew))
	tb.RawSetString("ArrayOf", L.NewFunction(lua_ArrayOf))
	tb.RawSetString("ChanOf", L.NewFunction(lua_ChanOf))
	tb.RawSetString("Copy", L.NewFunction(lua_Copy))
	tb.RawSetString("DeepEqual", L.NewFunction(lua_DeepEqual))
	tb.RawSetString("FuncOf", L.NewFunction(lua_FuncOf))
	tb.RawSetString("Indirect", L.NewFunction(lua_Indirect))
	tb.RawSetString("MakeChan", L.NewFunction(lua_MakeChan))
	tb.RawSetString("MakeFunc", L.NewFunction(lua_MakeFunc))
	tb.RawSetString("MakeMap", L.NewFunction(lua_MakeMap))
	tb.RawSetString("MakeMapWithSize", L.NewFunction(lua_MakeMapWithSize))
	tb.RawSetString("MakeSlice", L.NewFunction(lua_MakeSlice))
	tb.RawSetString("MapOf", L.NewFunction(lua_MapOf))
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("NewAt", L.NewFunction(lua_NewAt))
	tb.RawSetString("PointerTo", L.NewFunction(lua_PointerTo))
	tb.RawSetString("PtrTo", L.NewFunction(lua_PtrTo))
	tb.RawSetString("Select", L.NewFunction(lua_Select))
	tb.RawSetString("SliceAt", L.NewFunction(lua_SliceAt))
	tb.RawSetString("SliceOf", L.NewFunction(lua_SliceOf))
	tb.RawSetString("StructOf", L.NewFunction(lua_StructOf))
	tb.RawSetString("Swapper", L.NewFunction(lua_Swapper))
	// tb.RawSetString("TypeFor", L.NewFunction(lua_TypeFor))
	tb.RawSetString("TypeOf", L.NewFunction(lua_TypeOf))
	tb.RawSetString("ValueOf", L.NewFunction(lua_ValueOf))
	tb.RawSetString("VisibleFields", L.NewFunction(lua_VisibleFields))
	tb.RawSetString("Zero", L.NewFunction(lua_Zero))

	// 注册所有类型
	registerChanDir(L, tb)
	registerKind(L, tb)
	registerMapIter(L, tb)
	registerMethod(L, tb)
	registerSelectCase(L, tb)
	registerSelectDir(L, tb)
	registerSliceHeader(L, tb)
	registerStringHeader(L, tb)
	registerStructField(L, tb)
	registerStructTag(L, tb)
	registerType(L, tb)
	registerValue(L, tb)
	registerValueError(L, tb)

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
//	local mypkg = require("reflect")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
