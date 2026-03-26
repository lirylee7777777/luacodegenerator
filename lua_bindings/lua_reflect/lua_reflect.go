package lua_reflect

import (
	"luacodegenerator/pkg/converter"
	"reflect"
	"unsafe"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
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
	return converter.LuaValueToGoGeneric[*reflect.ChanDir](L, lv)
}

// ChanDirToLuaValue 将 Go *reflect.ChanDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanDirToLuaValue(L *lua.LState, obj *reflect.ChanDir) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*reflect.ChanDir](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.ChanDir"))
	getter := map[string]func(L *lua.LState, obj *reflect.ChanDir) lua.LValue{
		"String": func(L *lua.LState, obj *reflect.ChanDir) lua.LValue { return L.NewFunction(lua_ChanDir_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChanDir)))

	setter := map[string]func(L *lua.LState, obj *reflect.ChanDir, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChanDir)))

	// 注册构造方法
	creatorFunc := func() *reflect.ChanDir { return new(reflect.ChanDir) }
	convertFunc := ChanDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ChanDir"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.ChanDir](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.Kind](L, lv)
}

// KindToLuaValue 将 Go *reflect.Kind 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func KindToLuaValue(L *lua.LState, obj *reflect.Kind) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*reflect.Kind](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.Kind"))
	getter := map[string]func(L *lua.LState, obj *reflect.Kind) lua.LValue{
		"String": func(L *lua.LState, obj *reflect.Kind) lua.LValue { return L.NewFunction(lua_Kind_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToKind)))

	setter := map[string]func(L *lua.LState, obj *reflect.Kind, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToKind)))

	// 注册构造方法
	creatorFunc := func() *reflect.Kind { return new(reflect.Kind) }
	convertFunc := KindToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Kind"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.Kind](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.MapIter](L, lv)
}

// MapIterToLuaValue 将 Go *reflect.MapIter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MapIterToLuaValue(L *lua.LState, obj *reflect.MapIter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerMapIter 注册 MapIter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMapIter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*reflect.MapIter](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.MapIter"))
	getter := map[string]func(L *lua.LState, obj *reflect.MapIter) lua.LValue{
		"Key":   func(L *lua.LState, obj *reflect.MapIter) lua.LValue { return L.NewFunction(lua_MapIter_Key) },
		"Next":  func(L *lua.LState, obj *reflect.MapIter) lua.LValue { return L.NewFunction(lua_MapIter_Next) },
		"Reset": func(L *lua.LState, obj *reflect.MapIter) lua.LValue { return L.NewFunction(lua_MapIter_Reset) },
		"Value": func(L *lua.LState, obj *reflect.MapIter) lua.LValue { return L.NewFunction(lua_MapIter_Value) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMapIter)))

	setter := map[string]func(L *lua.LState, obj *reflect.MapIter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMapIter)))

	// 注册构造方法
	creatorFunc := func() *reflect.MapIter { return new(reflect.MapIter) }
	convertFunc := MapIterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MapIter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.MapIter](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.Method](L, lv)
}

// MethodToLuaValue 将 Go *reflect.Method 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MethodToLuaValue(L *lua.LState, obj *reflect.Method) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Method_Func_getter 获取 Method.Func 字段值
// Lua 用法: local value = obj.Func
func lua_Method_Func_getter(L *lua.LState, obj *reflect.Method) lua.LValue {
	var Func = ValueToLuaValue(L, &obj.Func)
	return Func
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
func lua_Method_Index_getter(L *lua.LState, obj *reflect.Method) lua.LValue {
	var Index = lua.LNumber(obj.Index)
	return Index
}

// lua_Method_Index_setter 设置 Method.Index 字段值
// Lua 用法: obj.Index = value
func lua_Method_Index_setter(L *lua.LState, obj *reflect.Method, index int) int {
	var Index = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Index = Index
	return 0
}

// lua_Method_Name_getter 获取 Method.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Method_Name_getter(L *lua.LState, obj *reflect.Method) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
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
func lua_Method_PkgPath_getter(L *lua.LState, obj *reflect.Method) lua.LValue {
	var PkgPath = lua.LString(obj.PkgPath)
	return PkgPath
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
func lua_Method_Type_getter(L *lua.LState, obj *reflect.Method) lua.LValue {
	var Type = TypeToLuaValue(L, obj.Type)
	return Type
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

	mt := converter.RegisterTypeMetatable[*reflect.Method](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.Method"))
	getter := map[string]func(L *lua.LState, obj *reflect.Method) lua.LValue{
		"Func":       lua_Method_Func_getter,
		"Index":      lua_Method_Index_getter,
		"Name":       lua_Method_Name_getter,
		"PkgPath":    lua_Method_PkgPath_getter,
		"Type":       lua_Method_Type_getter,
		"IsExported": func(L *lua.LState, obj *reflect.Method) lua.LValue { return L.NewFunction(lua_Method_IsExported) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMethod)))

	setter := map[string]func(L *lua.LState, obj *reflect.Method, idx int) int{
		"Func":    lua_Method_Func_setter,
		"Index":   lua_Method_Index_setter,
		"Name":    lua_Method_Name_setter,
		"PkgPath": lua_Method_PkgPath_setter,
		"Type":    lua_Method_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMethod)))

	// 注册构造方法
	creatorFunc := func() *reflect.Method { return new(reflect.Method) }
	convertFunc := MethodToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Method"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.Method](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.SelectCase](L, lv)
}

// SelectCaseToLuaValue 将 Go *reflect.SelectCase 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectCaseToLuaValue(L *lua.LState, obj *reflect.SelectCase) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SelectCase_Chan_getter 获取 SelectCase.Chan 字段值
// Lua 用法: local value = obj.Chan
func lua_SelectCase_Chan_getter(L *lua.LState, obj *reflect.SelectCase) lua.LValue {
	var Chan = ValueToLuaValue(L, &obj.Chan)
	return Chan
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

// lua_SelectCase_Dir_getter 获取 SelectCase.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_SelectCase_Dir_getter(L *lua.LState, obj *reflect.SelectCase) lua.LValue {
	var Dir = lua.LNumber(obj.Dir)
	return Dir
}

// lua_SelectCase_Dir_setter 设置 SelectCase.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_SelectCase_Dir_setter(L *lua.LState, obj *reflect.SelectCase, index int) int {
	var Dir = (reflect.SelectDir)(lua.LVAsNumber(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_SelectCase_Send_getter 获取 SelectCase.Send 字段值
// Lua 用法: local value = obj.Send
func lua_SelectCase_Send_getter(L *lua.LState, obj *reflect.SelectCase) lua.LValue {
	var Send = ValueToLuaValue(L, &obj.Send)
	return Send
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

	mt := converter.RegisterTypeMetatable[*reflect.SelectCase](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.SelectCase"))
	getter := map[string]func(L *lua.LState, obj *reflect.SelectCase) lua.LValue{
		"Chan": lua_SelectCase_Chan_getter,
		"Dir":  lua_SelectCase_Dir_getter,
		"Send": lua_SelectCase_Send_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelectCase)))

	setter := map[string]func(L *lua.LState, obj *reflect.SelectCase, idx int) int{
		"Chan": lua_SelectCase_Chan_setter,
		"Dir":  lua_SelectCase_Dir_setter,
		"Send": lua_SelectCase_Send_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelectCase)))

	// 注册构造方法
	creatorFunc := func() *reflect.SelectCase { return new(reflect.SelectCase) }
	convertFunc := SelectCaseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectCase"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.SelectCase](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.SelectDir](L, lv)
}

// SelectDirToLuaValue 将 Go *reflect.SelectDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectDirToLuaValue(L *lua.LState, obj *reflect.SelectDir) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerSelectDir 注册 SelectDir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectDir(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*reflect.SelectDir](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.SelectDir"))
	getter := map[string]func(L *lua.LState, obj *reflect.SelectDir) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelectDir)))

	setter := map[string]func(L *lua.LState, obj *reflect.SelectDir, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelectDir)))

	// 注册构造方法
	creatorFunc := func() *reflect.SelectDir { return new(reflect.SelectDir) }
	convertFunc := SelectDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectDir"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.SelectDir](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.SliceHeader](L, lv)
}

// SliceHeaderToLuaValue 将 Go *reflect.SliceHeader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SliceHeaderToLuaValue(L *lua.LState, obj *reflect.SliceHeader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SliceHeader_Cap_getter 获取 SliceHeader.Cap 字段值
// Lua 用法: local value = obj.Cap
func lua_SliceHeader_Cap_getter(L *lua.LState, obj *reflect.SliceHeader) lua.LValue {
	var Cap = lua.LNumber(obj.Cap)
	return Cap
}

// lua_SliceHeader_Cap_setter 设置 SliceHeader.Cap 字段值
// Lua 用法: obj.Cap = value
func lua_SliceHeader_Cap_setter(L *lua.LState, obj *reflect.SliceHeader, index int) int {
	var Cap = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Cap = Cap
	return 0
}

// lua_SliceHeader_Data_getter 获取 SliceHeader.Data 字段值
// Lua 用法: local value = obj.Data
func lua_SliceHeader_Data_getter(L *lua.LState, obj *reflect.SliceHeader) lua.LValue {
	var Data = lua.LNumber(obj.Data)
	return Data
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
func lua_SliceHeader_Len_getter(L *lua.LState, obj *reflect.SliceHeader) lua.LValue {
	var Len = lua.LNumber(obj.Len)
	return Len
}

// lua_SliceHeader_Len_setter 设置 SliceHeader.Len 字段值
// Lua 用法: obj.Len = value
func lua_SliceHeader_Len_setter(L *lua.LState, obj *reflect.SliceHeader, index int) int {
	var Len = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Len = Len
	return 0
}

// registerSliceHeader 注册 SliceHeader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSliceHeader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*reflect.SliceHeader](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.SliceHeader"))
	getter := map[string]func(L *lua.LState, obj *reflect.SliceHeader) lua.LValue{
		"Cap":  lua_SliceHeader_Cap_getter,
		"Data": lua_SliceHeader_Data_getter,
		"Len":  lua_SliceHeader_Len_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSliceHeader)))

	setter := map[string]func(L *lua.LState, obj *reflect.SliceHeader, idx int) int{
		"Cap":  lua_SliceHeader_Cap_setter,
		"Data": lua_SliceHeader_Data_setter,
		"Len":  lua_SliceHeader_Len_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSliceHeader)))

	// 注册构造方法
	creatorFunc := func() *reflect.SliceHeader { return new(reflect.SliceHeader) }
	convertFunc := SliceHeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SliceHeader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.SliceHeader](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.StringHeader](L, lv)
}

// StringHeaderToLuaValue 将 Go *reflect.StringHeader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StringHeaderToLuaValue(L *lua.LState, obj *reflect.StringHeader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_StringHeader_Data_getter 获取 StringHeader.Data 字段值
// Lua 用法: local value = obj.Data
func lua_StringHeader_Data_getter(L *lua.LState, obj *reflect.StringHeader) lua.LValue {
	var Data = lua.LNumber(obj.Data)
	return Data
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
func lua_StringHeader_Len_getter(L *lua.LState, obj *reflect.StringHeader) lua.LValue {
	var Len = lua.LNumber(obj.Len)
	return Len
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

	mt := converter.RegisterTypeMetatable[*reflect.StringHeader](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.StringHeader"))
	getter := map[string]func(L *lua.LState, obj *reflect.StringHeader) lua.LValue{
		"Data": lua_StringHeader_Data_getter,
		"Len":  lua_StringHeader_Len_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStringHeader)))

	setter := map[string]func(L *lua.LState, obj *reflect.StringHeader, idx int) int{
		"Data": lua_StringHeader_Data_setter,
		"Len":  lua_StringHeader_Len_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStringHeader)))

	// 注册构造方法
	creatorFunc := func() *reflect.StringHeader { return new(reflect.StringHeader) }
	convertFunc := StringHeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StringHeader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.StringHeader](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.StructField](L, lv)
}

// StructFieldToLuaValue 将 Go *reflect.StructField 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructFieldToLuaValue(L *lua.LState, obj *reflect.StructField) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_StructField_Anonymous_getter 获取 StructField.Anonymous 字段值
// Lua 用法: local value = obj.Anonymous
func lua_StructField_Anonymous_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Anonymous = lua.LBool(obj.Anonymous)
	return Anonymous
}

// lua_StructField_Anonymous_setter 设置 StructField.Anonymous 字段值
// Lua 用法: obj.Anonymous = value
func lua_StructField_Anonymous_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Anonymous = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Anonymous = Anonymous
	return 0
}

// lua_StructField_Index_getter 获取 StructField.Index 字段值
// Lua 用法: local value = obj.Index
func lua_StructField_Index_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Index = L.NewTable()
	if len(obj.Index) > 0 {
		for _, gv := range obj.Index {
			var Index_item = lua.LNumber(gv)
			Index.Append(Index_item)
		}
	}
	return Index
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

// lua_StructField_Name_getter 获取 StructField.Name 字段值
// Lua 用法: local value = obj.Name
func lua_StructField_Name_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_StructField_Name_setter 设置 StructField.Name 字段值
// Lua 用法: obj.Name = value
func lua_StructField_Name_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_StructField_Offset_getter 获取 StructField.Offset 字段值
// Lua 用法: local value = obj.Offset
func lua_StructField_Offset_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Offset = lua.LNumber(obj.Offset)
	return Offset
}

// lua_StructField_Offset_setter 设置 StructField.Offset 字段值
// Lua 用法: obj.Offset = value
func lua_StructField_Offset_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Offset = (uintptr)(lua.LVAsNumber(L.Get(index)))
	obj.Offset = Offset
	return 0
}

// lua_StructField_PkgPath_getter 获取 StructField.PkgPath 字段值
// Lua 用法: local value = obj.PkgPath
func lua_StructField_PkgPath_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var PkgPath = lua.LString(obj.PkgPath)
	return PkgPath
}

// lua_StructField_PkgPath_setter 设置 StructField.PkgPath 字段值
// Lua 用法: obj.PkgPath = value
func lua_StructField_PkgPath_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var PkgPath = (string)(lua.LVAsString(L.Get(index)))
	obj.PkgPath = PkgPath
	return 0
}

// lua_StructField_Tag_getter 获取 StructField.Tag 字段值
// Lua 用法: local value = obj.Tag
func lua_StructField_Tag_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Tag = lua.LString(obj.Tag)
	return Tag
}

// lua_StructField_Tag_setter 设置 StructField.Tag 字段值
// Lua 用法: obj.Tag = value
func lua_StructField_Tag_setter(L *lua.LState, obj *reflect.StructField, index int) int {
	var Tag = (reflect.StructTag)(lua.LVAsString(L.Get(index)))
	obj.Tag = Tag
	return 0
}

// lua_StructField_Type_getter 获取 StructField.Type 字段值
// Lua 用法: local value = obj.Type
func lua_StructField_Type_getter(L *lua.LState, obj *reflect.StructField) lua.LValue {
	var Type = TypeToLuaValue(L, obj.Type)
	return Type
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

	mt := converter.RegisterTypeMetatable[*reflect.StructField](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.StructField"))
	getter := map[string]func(L *lua.LState, obj *reflect.StructField) lua.LValue{
		"Anonymous": lua_StructField_Anonymous_getter,
		"Index":     lua_StructField_Index_getter,
		"Name":      lua_StructField_Name_getter,
		"Offset":    lua_StructField_Offset_getter,
		"PkgPath":   lua_StructField_PkgPath_getter,
		"Tag":       lua_StructField_Tag_getter,
		"Type":      lua_StructField_Type_getter,
		"IsExported": func(L *lua.LState, obj *reflect.StructField) lua.LValue {
			return L.NewFunction(lua_StructField_IsExported)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStructField)))

	setter := map[string]func(L *lua.LState, obj *reflect.StructField, idx int) int{
		"Anonymous": lua_StructField_Anonymous_setter,
		"Index":     lua_StructField_Index_setter,
		"Name":      lua_StructField_Name_setter,
		"Offset":    lua_StructField_Offset_setter,
		"PkgPath":   lua_StructField_PkgPath_setter,
		"Tag":       lua_StructField_Tag_setter,
		"Type":      lua_StructField_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStructField)))

	// 注册构造方法
	creatorFunc := func() *reflect.StructField { return new(reflect.StructField) }
	convertFunc := StructFieldToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructField"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.StructField](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.StructTag](L, lv)
}

// StructTagToLuaValue 将 Go *reflect.StructTag 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructTagToLuaValue(L *lua.LState, obj *reflect.StructTag) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*reflect.StructTag](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.StructTag"))
	getter := map[string]func(L *lua.LState, obj *reflect.StructTag) lua.LValue{
		"Get":    func(L *lua.LState, obj *reflect.StructTag) lua.LValue { return L.NewFunction(lua_StructTag_Get) },
		"Lookup": func(L *lua.LState, obj *reflect.StructTag) lua.LValue { return L.NewFunction(lua_StructTag_Lookup) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStructTag)))

	setter := map[string]func(L *lua.LState, obj *reflect.StructTag, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStructTag)))

	// 注册构造方法
	creatorFunc := func() *reflect.StructTag { return new(reflect.StructTag) }
	convertFunc := StructTagToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructTag"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.StructTag](L) }))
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
	return converter.LuaValueToGoGeneric[reflect.Type](L, lv)
}

// TypeToLuaValue 将 Go reflect.Type 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeToLuaValue(L *lua.LState, obj reflect.Type) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
		var arg1 = converter.LuaValueToGoGeneric[complex128](L, L.Get(2))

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

// registerType 注册 Type 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[reflect.Type](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.Type"))
	getter := map[string]func(L *lua.LState, obj reflect.Type) lua.LValue{
		"Align":           func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Align) },
		"AssignableTo":    func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_AssignableTo) },
		"Bits":            func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Bits) },
		"CanSeq":          func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_CanSeq) },
		"CanSeq2":         func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_CanSeq2) },
		"ChanDir":         func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_ChanDir) },
		"Comparable":      func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Comparable) },
		"ConvertibleTo":   func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_ConvertibleTo) },
		"Elem":            func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Elem) },
		"Field":           func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Field) },
		"FieldAlign":      func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_FieldAlign) },
		"FieldByIndex":    func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_FieldByIndex) },
		"FieldByName":     func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_FieldByName) },
		"FieldByNameFunc": func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_FieldByNameFunc) },
		"Implements":      func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Implements) },
		"In":              func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_In) },
		"IsVariadic":      func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_IsVariadic) },
		"Key":             func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Key) },
		"Kind":            func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Kind) },
		"Len":             func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Len) },
		"Method":          func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Method) },
		"MethodByName":    func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_MethodByName) },
		"Name":            func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Name) },
		"NumField":        func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_NumField) },
		"NumIn":           func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_NumIn) },
		"NumMethod":       func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_NumMethod) },
		"NumOut":          func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_NumOut) },
		"Out":             func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Out) },
		"OverflowComplex": func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_OverflowComplex) },
		"OverflowFloat":   func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_OverflowFloat) },
		"OverflowInt":     func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_OverflowInt) },
		"OverflowUint":    func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_OverflowUint) },
		"PkgPath":         func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_PkgPath) },
		"Size":            func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_Size) },
		"String":          func(L *lua.LState, obj reflect.Type) lua.LValue { return L.NewFunction(lua_Type_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToType)))

	setter := map[string]func(L *lua.LState, obj reflect.Type, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToType)))

	// 注册构造方法
	creatorFunc := func() reflect.Type { return nil }
	convertFunc := TypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Type"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[reflect.Type](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.Value](L, lv)
}

// ValueToLuaValue 将 Go *reflect.Value 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueToLuaValue(L *lua.LState, obj *reflect.Value) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// // lua_Value_flag_getter 获取 Value.flag 字段值
// // Lua 用法: local value = obj.flag
// func lua_Value_flag_getter(L *lua.LState, obj *reflect.Value) lua.LValue {
// 	var flag = lua.LNumber(obj.flag)
// 	return flag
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

func lua_Value_Clear(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		obj.Clear()

		return 0
	}
	L.ArgError(1, "does not 'Clear'")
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

func lua_Value_Complex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Complex()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Complex'")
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
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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

func lua_Value_Grow(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Grow(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Grow'")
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

func lua_Value_Interface(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Interface()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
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

func lua_Value_MapIndex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.MapIndex(arg1)

		var lresult1 = ValueToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MapIndex'")
	return 0
}

func lua_Value_MapKeys(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.MapKeys()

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
	L.ArgError(1, "does not 'MapKeys'")
	return 0
}

func lua_Value_MapRange(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.MapRange()

		var lresult1 = MapIterToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MapRange'")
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

func lua_Value_OverflowComplex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[complex128](L, L.Get(2))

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

func lua_Value_Seq(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Seq()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(reflect.Value) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 reflect.Value) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = ValueToLuaValue(L, &a1)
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

			result1(arg1)

			return 0
		})
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Seq'")
	return 0
}

func lua_Value_Seq2(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.Seq2()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(reflect.Value, reflect.Value) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 reflect.Value, a2 reflect.Value) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = ValueToLuaValue(L, &a1)
					luaArgs = append(luaArgs, arg1)
					var arg2 = ValueToLuaValue(L, &a2)
					luaArgs = append(luaArgs, arg2)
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
	L.ArgError(1, "does not 'Seq2'")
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

func lua_Value_SetCap(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetCap(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetCap'")
	return 0
}

func lua_Value_SetComplex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[complex128](L, L.Get(2))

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

func lua_Value_SetIterKey(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 *reflect.MapIter
		if value := LuaValueToMapIter(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.SetIterKey(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetIterKey'")
	return 0
}

func lua_Value_SetIterValue(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 *reflect.MapIter
		if value := LuaValueToMapIter(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.SetIterValue(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetIterValue'")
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

func lua_Value_SetMapIndex(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 reflect.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = *value
		}
		var arg2 reflect.Value
		if value := LuaValueToValue(L, L.Get(3)); value != nil {
			arg2 = *value
		}

		obj.SetMapIndex(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetMapIndex'")
	return 0
}

func lua_Value_SetPointer(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[unsafe.Pointer](L, L.Get(2))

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

func lua_Value_SetUint(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (uint64)(lua.LVAsNumber(L.Get(2)))

		obj.SetUint(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetUint'")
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

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnsafePointer'")
	return 0
}

// registerValue 注册 Value 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValue(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*reflect.Value](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.Value"))
	getter := map[string]func(L *lua.LState, obj *reflect.Value) lua.LValue{
		// "flag":            lua_Value_flag_getter,
		"Addr":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Addr) },
		"Bool":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Bool) },
		"Bytes":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Bytes) },
		"Call":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Call) },
		"CallSlice":       func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CallSlice) },
		"CanAddr":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanAddr) },
		"CanComplex":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanComplex) },
		"CanConvert":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanConvert) },
		"CanFloat":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanFloat) },
		"CanInt":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanInt) },
		"CanInterface":    func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanInterface) },
		"CanSet":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanSet) },
		"CanUint":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_CanUint) },
		"Cap":             func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Cap) },
		"Clear":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Clear) },
		"Close":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Close) },
		"Comparable":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Comparable) },
		"Complex":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Complex) },
		"Convert":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Convert) },
		"Elem":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Elem) },
		"Equal":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Equal) },
		"Field":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Field) },
		"FieldByIndex":    func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_FieldByIndex) },
		"FieldByIndexErr": func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_FieldByIndexErr) },
		"FieldByName":     func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_FieldByName) },
		"FieldByNameFunc": func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_FieldByNameFunc) },
		"Float":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Float) },
		"Grow":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Grow) },
		"Index":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Index) },
		"Int":             func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Int) },
		"Interface":       func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Interface) },
		"InterfaceData":   func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_InterfaceData) },
		"IsNil":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_IsNil) },
		"IsValid":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_IsValid) },
		"IsZero":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_IsZero) },
		"Kind":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Kind) },
		"Len":             func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Len) },
		"MapIndex":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_MapIndex) },
		"MapKeys":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_MapKeys) },
		"MapRange":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_MapRange) },
		"Method":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Method) },
		"MethodByName":    func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_MethodByName) },
		"NumField":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_NumField) },
		"NumMethod":       func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_NumMethod) },
		"OverflowComplex": func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_OverflowComplex) },
		"OverflowFloat":   func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_OverflowFloat) },
		"OverflowInt":     func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_OverflowInt) },
		"OverflowUint":    func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_OverflowUint) },
		"Pointer":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Pointer) },
		"Recv":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Recv) },
		"Send":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Send) },
		"Seq":             func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Seq) },
		"Seq2":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Seq2) },
		"Set":             func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Set) },
		"SetBool":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetBool) },
		"SetBytes":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetBytes) },
		"SetCap":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetCap) },
		"SetComplex":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetComplex) },
		"SetFloat":        func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetFloat) },
		"SetInt":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetInt) },
		"SetIterKey":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetIterKey) },
		"SetIterValue":    func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetIterValue) },
		"SetLen":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetLen) },
		"SetMapIndex":     func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetMapIndex) },
		"SetPointer":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetPointer) },
		"SetString":       func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetString) },
		"SetUint":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetUint) },
		"SetZero":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_SetZero) },
		"Slice":           func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Slice) },
		"Slice3":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Slice3) },
		"String":          func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_String) },
		"TryRecv":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_TryRecv) },
		"TrySend":         func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_TrySend) },
		"Type":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Type) },
		"Uint":            func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_Uint) },
		"UnsafeAddr":      func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_UnsafeAddr) },
		"UnsafePointer":   func(L *lua.LState, obj *reflect.Value) lua.LValue { return L.NewFunction(lua_Value_UnsafePointer) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToValue)))

	setter := map[string]func(L *lua.LState, obj *reflect.Value, idx int) int{
		// "flag": lua_Value_flag_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToValue)))

	// 注册构造方法
	creatorFunc := func() *reflect.Value { return new(reflect.Value) }
	convertFunc := ValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Value"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.Value](L) }))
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
	return converter.LuaValueToGoGeneric[*reflect.ValueError](L, lv)
}

// ValueErrorToLuaValue 将 Go *reflect.ValueError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueErrorToLuaValue(L *lua.LState, obj *reflect.ValueError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ValueError_Kind_getter 获取 ValueError.Kind 字段值
// Lua 用法: local value = obj.Kind
func lua_ValueError_Kind_getter(L *lua.LState, obj *reflect.ValueError) lua.LValue {
	var Kind = lua.LNumber(obj.Kind)
	return Kind
}

// lua_ValueError_Kind_setter 设置 ValueError.Kind 字段值
// Lua 用法: obj.Kind = value
func lua_ValueError_Kind_setter(L *lua.LState, obj *reflect.ValueError, index int) int {
	var Kind = (reflect.Kind)(lua.LVAsNumber(L.Get(index)))
	obj.Kind = Kind
	return 0
}

// lua_ValueError_Method_getter 获取 ValueError.Method 字段值
// Lua 用法: local value = obj.Method
func lua_ValueError_Method_getter(L *lua.LState, obj *reflect.ValueError) lua.LValue {
	var Method = lua.LString(obj.Method)
	return Method
}

// lua_ValueError_Method_setter 设置 ValueError.Method 字段值
// Lua 用法: obj.Method = value
func lua_ValueError_Method_setter(L *lua.LState, obj *reflect.ValueError, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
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

	mt := converter.RegisterTypeMetatable[*reflect.ValueError](L)
	L.SetField(mt, "__metatable", lua.LString("reflect.ValueError"))
	getter := map[string]func(L *lua.LState, obj *reflect.ValueError) lua.LValue{
		"Kind":   lua_ValueError_Kind_getter,
		"Method": lua_ValueError_Method_getter,
		"Error":  func(L *lua.LState, obj *reflect.ValueError) lua.LValue { return L.NewFunction(lua_ValueError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToValueError)))

	setter := map[string]func(L *lua.LState, obj *reflect.ValueError, idx int) int{
		"Kind":   lua_ValueError_Kind_setter,
		"Method": lua_ValueError_Method_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToValueError)))

	// 注册构造方法
	creatorFunc := func() *reflect.ValueError { return new(reflect.ValueError) }
	convertFunc := ValueErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ValueError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*reflect.ValueError](L) }))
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
// 	var arg1 = converter.LuaValueToGoGeneric[any](L, L.Get(1))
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
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 []reflect.Value) []reflect.Value {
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
	var arg2 = converter.LuaValueToGoGeneric[unsafe.Pointer](L, L.Get(2))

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
	var arg2 = converter.LuaValueToGoGeneric[unsafe.Pointer](L, L.Get(2))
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
func lua_Array_getter(L *lua.LState) lua.LValue {
	var Array = lua.LNumber(reflect.Array)
	return Array
}

// lua_Bool_getter 获取常量 Bool 的值
// Lua 用法: local value = mypkg.Bool
// 注意: 常量只读，无 setter
func lua_Bool_getter(L *lua.LState) lua.LValue {
	var Bool = lua.LNumber(reflect.Bool)
	return Bool
}

// lua_BothDir_getter 获取常量 BothDir 的值
// Lua 用法: local value = mypkg.BothDir
// 注意: 常量只读，无 setter
func lua_BothDir_getter(L *lua.LState) lua.LValue {
	var BothDir = lua.LNumber(reflect.BothDir)
	return BothDir
}

// lua_Chan_getter 获取常量 Chan 的值
// Lua 用法: local value = mypkg.Chan
// 注意: 常量只读，无 setter
func lua_Chan_getter(L *lua.LState) lua.LValue {
	var Chan = lua.LNumber(reflect.Chan)
	return Chan
}

// lua_Complex128_getter 获取常量 Complex128 的值
// Lua 用法: local value = mypkg.Complex128
// 注意: 常量只读，无 setter
func lua_Complex128_getter(L *lua.LState) lua.LValue {
	var Complex128 = lua.LNumber(reflect.Complex128)
	return Complex128
}

// lua_Complex64_getter 获取常量 Complex64 的值
// Lua 用法: local value = mypkg.Complex64
// 注意: 常量只读，无 setter
func lua_Complex64_getter(L *lua.LState) lua.LValue {
	var Complex64 = lua.LNumber(reflect.Complex64)
	return Complex64
}

// lua_Float32_getter 获取常量 Float32 的值
// Lua 用法: local value = mypkg.Float32
// 注意: 常量只读，无 setter
func lua_Float32_getter(L *lua.LState) lua.LValue {
	var Float32 = lua.LNumber(reflect.Float32)
	return Float32
}

// lua_Float64_getter 获取常量 Float64 的值
// Lua 用法: local value = mypkg.Float64
// 注意: 常量只读，无 setter
func lua_Float64_getter(L *lua.LState) lua.LValue {
	var Float64 = lua.LNumber(reflect.Float64)
	return Float64
}

// lua_Func_getter 获取常量 Func 的值
// Lua 用法: local value = mypkg.Func
// 注意: 常量只读，无 setter
func lua_Func_getter(L *lua.LState) lua.LValue {
	var Func = lua.LNumber(reflect.Func)
	return Func
}

// lua_Int_getter 获取常量 Int 的值
// Lua 用法: local value = mypkg.Int
// 注意: 常量只读，无 setter
func lua_Int_getter(L *lua.LState) lua.LValue {
	var Int = lua.LNumber(reflect.Int)
	return Int
}

// lua_Int16_getter 获取常量 Int16 的值
// Lua 用法: local value = mypkg.Int16
// 注意: 常量只读，无 setter
func lua_Int16_getter(L *lua.LState) lua.LValue {
	var Int16 = lua.LNumber(reflect.Int16)
	return Int16
}

// lua_Int32_getter 获取常量 Int32 的值
// Lua 用法: local value = mypkg.Int32
// 注意: 常量只读，无 setter
func lua_Int32_getter(L *lua.LState) lua.LValue {
	var Int32 = lua.LNumber(reflect.Int32)
	return Int32
}

// lua_Int64_getter 获取常量 Int64 的值
// Lua 用法: local value = mypkg.Int64
// 注意: 常量只读，无 setter
func lua_Int64_getter(L *lua.LState) lua.LValue {
	var Int64 = lua.LNumber(reflect.Int64)
	return Int64
}

// lua_Int8_getter 获取常量 Int8 的值
// Lua 用法: local value = mypkg.Int8
// 注意: 常量只读，无 setter
func lua_Int8_getter(L *lua.LState) lua.LValue {
	var Int8 = lua.LNumber(reflect.Int8)
	return Int8
}

// lua_Interface_getter 获取常量 Interface 的值
// Lua 用法: local value = mypkg.Interface
// 注意: 常量只读，无 setter
func lua_Interface_getter(L *lua.LState) lua.LValue {
	var Interface = lua.LNumber(reflect.Interface)
	return Interface
}

// lua_Invalid_getter 获取常量 Invalid 的值
// Lua 用法: local value = mypkg.Invalid
// 注意: 常量只读，无 setter
func lua_Invalid_getter(L *lua.LState) lua.LValue {
	var Invalid = lua.LNumber(reflect.Invalid)
	return Invalid
}

// lua_Map_getter 获取常量 Map 的值
// Lua 用法: local value = mypkg.Map
// 注意: 常量只读，无 setter
func lua_Map_getter(L *lua.LState) lua.LValue {
	var Map = lua.LNumber(reflect.Map)
	return Map
}

// lua_Pointer_getter 获取常量 Pointer 的值
// Lua 用法: local value = mypkg.Pointer
// 注意: 常量只读，无 setter
func lua_Pointer_getter(L *lua.LState) lua.LValue {
	var Pointer = lua.LNumber(reflect.Pointer)
	return Pointer
}

// lua_Ptr_getter 获取常量 Ptr 的值
// Lua 用法: local value = mypkg.Ptr
// 注意: 常量只读，无 setter
func lua_Ptr_getter(L *lua.LState) lua.LValue {
	var Ptr = lua.LNumber(reflect.Ptr)
	return Ptr
}

// lua_RecvDir_getter 获取常量 RecvDir 的值
// Lua 用法: local value = mypkg.RecvDir
// 注意: 常量只读，无 setter
func lua_RecvDir_getter(L *lua.LState) lua.LValue {
	var RecvDir = lua.LNumber(reflect.RecvDir)
	return RecvDir
}

// lua_SelectDefault_getter 获取常量 SelectDefault 的值
// Lua 用法: local value = mypkg.SelectDefault
// 注意: 常量只读，无 setter
func lua_SelectDefault_getter(L *lua.LState) lua.LValue {
	var SelectDefault = lua.LNumber(reflect.SelectDefault)
	return SelectDefault
}

// lua_SelectRecv_getter 获取常量 SelectRecv 的值
// Lua 用法: local value = mypkg.SelectRecv
// 注意: 常量只读，无 setter
func lua_SelectRecv_getter(L *lua.LState) lua.LValue {
	var SelectRecv = lua.LNumber(reflect.SelectRecv)
	return SelectRecv
}

// lua_SelectSend_getter 获取常量 SelectSend 的值
// Lua 用法: local value = mypkg.SelectSend
// 注意: 常量只读，无 setter
func lua_SelectSend_getter(L *lua.LState) lua.LValue {
	var SelectSend = lua.LNumber(reflect.SelectSend)
	return SelectSend
}

// lua_SendDir_getter 获取常量 SendDir 的值
// Lua 用法: local value = mypkg.SendDir
// 注意: 常量只读，无 setter
func lua_SendDir_getter(L *lua.LState) lua.LValue {
	var SendDir = lua.LNumber(reflect.SendDir)
	return SendDir
}

// lua_Slice_getter 获取常量 Slice 的值
// Lua 用法: local value = mypkg.Slice
// 注意: 常量只读，无 setter
func lua_Slice_getter(L *lua.LState) lua.LValue {
	var Slice = lua.LNumber(reflect.Slice)
	return Slice
}

// lua_String_getter 获取常量 String 的值
// Lua 用法: local value = mypkg.String
// 注意: 常量只读，无 setter
func lua_String_getter(L *lua.LState) lua.LValue {
	var String = lua.LNumber(reflect.String)
	return String
}

// lua_Struct_getter 获取常量 Struct 的值
// Lua 用法: local value = mypkg.Struct
// 注意: 常量只读，无 setter
func lua_Struct_getter(L *lua.LState) lua.LValue {
	var Struct = lua.LNumber(reflect.Struct)
	return Struct
}

// lua_Uint_getter 获取常量 Uint 的值
// Lua 用法: local value = mypkg.Uint
// 注意: 常量只读，无 setter
func lua_Uint_getter(L *lua.LState) lua.LValue {
	var Uint = lua.LNumber(reflect.Uint)
	return Uint
}

// lua_Uint16_getter 获取常量 Uint16 的值
// Lua 用法: local value = mypkg.Uint16
// 注意: 常量只读，无 setter
func lua_Uint16_getter(L *lua.LState) lua.LValue {
	var Uint16 = lua.LNumber(reflect.Uint16)
	return Uint16
}

// lua_Uint32_getter 获取常量 Uint32 的值
// Lua 用法: local value = mypkg.Uint32
// 注意: 常量只读，无 setter
func lua_Uint32_getter(L *lua.LState) lua.LValue {
	var Uint32 = lua.LNumber(reflect.Uint32)
	return Uint32
}

// lua_Uint64_getter 获取常量 Uint64 的值
// Lua 用法: local value = mypkg.Uint64
// 注意: 常量只读，无 setter
func lua_Uint64_getter(L *lua.LState) lua.LValue {
	var Uint64 = lua.LNumber(reflect.Uint64)
	return Uint64
}

// lua_Uint8_getter 获取常量 Uint8 的值
// Lua 用法: local value = mypkg.Uint8
// 注意: 常量只读，无 setter
func lua_Uint8_getter(L *lua.LState) lua.LValue {
	var Uint8 = lua.LNumber(reflect.Uint8)
	return Uint8
}

// lua_Uintptr_getter 获取常量 Uintptr 的值
// Lua 用法: local value = mypkg.Uintptr
// 注意: 常量只读，无 setter
func lua_Uintptr_getter(L *lua.LState) lua.LValue {
	var Uintptr = lua.LNumber(reflect.Uintptr)
	return Uintptr
}

// lua_UnsafePointer_getter 获取常量 UnsafePointer 的值
// Lua 用法: local value = mypkg.UnsafePointer
// 注意: 常量只读，无 setter
func lua_UnsafePointer_getter(L *lua.LState) lua.LValue {
	var UnsafePointer = lua.LNumber(reflect.UnsafePointer)
	return UnsafePointer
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
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"Array":         lua_Array_getter,
		"Bool":          lua_Bool_getter,
		"BothDir":       lua_BothDir_getter,
		"Chan":          lua_Chan_getter,
		"Complex128":    lua_Complex128_getter,
		"Complex64":     lua_Complex64_getter,
		"Float32":       lua_Float32_getter,
		"Float64":       lua_Float64_getter,
		"Func":          lua_Func_getter,
		"Int":           lua_Int_getter,
		"Int16":         lua_Int16_getter,
		"Int32":         lua_Int32_getter,
		"Int64":         lua_Int64_getter,
		"Int8":          lua_Int8_getter,
		"Interface":     lua_Interface_getter,
		"Invalid":       lua_Invalid_getter,
		"Map":           lua_Map_getter,
		"Pointer":       lua_Pointer_getter,
		"Ptr":           lua_Ptr_getter,
		"RecvDir":       lua_RecvDir_getter,
		"SelectDefault": lua_SelectDefault_getter,
		"SelectRecv":    lua_SelectRecv_getter,
		"SelectSend":    lua_SelectSend_getter,
		"SendDir":       lua_SendDir_getter,
		"Slice":         lua_Slice_getter,
		"String":        lua_String_getter,
		"Struct":        lua_Struct_getter,
		"Uint":          lua_Uint_getter,
		"Uint16":        lua_Uint16_getter,
		"Uint32":        lua_Uint32_getter,
		"Uint64":        lua_Uint64_getter,
		"Uint8":         lua_Uint8_getter,
		"Uintptr":       lua_Uintptr_getter,
		"UnsafePointer": lua_UnsafePointer_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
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
//	local mypkg = require("reflect")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
