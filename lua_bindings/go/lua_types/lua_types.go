package lua_types

import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "types"

// ============================================================
//
// # Alias - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Alias
// Lua 类型: Alias
// Metatable 名称: types.Alias
// LuaValueToAlias 将 Lua 值转换为 Go *types.Alias 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Alias: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAlias(L *lua.LState, lv lua.LValue) *types.Alias {
	return converter.LuaValueToGoGeneric[*types.Alias](L, lv)
}

// AliasToLuaValue 将 Go *types.Alias 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AliasToLuaValue(L *lua.LState, obj *types.Alias) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Alias_Obj(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.Obj()

		var lresult1 = TypeNameToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Obj'")
	return 0
}

func lua_Alias_Origin(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.Origin()

		var lresult1 = AliasToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Origin'")
	return 0
}

func lua_Alias_Rhs(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.Rhs()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Rhs'")
	return 0
}

func lua_Alias_SetTypeParams(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {
		var arg1 = []*types.TypeParam{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *types.TypeParam
				if value := LuaValueToTypeParam(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg1 = append(arg1, gv)
			}
		}

		obj.SetTypeParams(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetTypeParams'")
	return 0
}

func lua_Alias_String(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Alias_TypeArgs(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.TypeArgs()

		var lresult1 = TypeListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeArgs'")
	return 0
}

func lua_Alias_TypeParams(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.TypeParams()

		var lresult1 = TypeParamListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeParams'")
	return 0
}

func lua_Alias_Underlying(L *lua.LState) int {
	if obj := LuaValueToAlias(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerAlias 注册 Alias 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAlias(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Alias](L)
	L.SetField(mt, "__metatable", lua.LString("types.Alias"))
	getter := map[string]func(L *lua.LState, obj *types.Alias) lua.LValue{
		"Obj":           func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_Obj) },
		"Origin":        func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_Origin) },
		"Rhs":           func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_Rhs) },
		"SetTypeParams": func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_SetTypeParams) },
		"String":        func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_String) },
		"TypeArgs":      func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_TypeArgs) },
		"TypeParams":    func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_TypeParams) },
		"Underlying":    func(L *lua.LState, obj *types.Alias) lua.LValue { return L.NewFunction(lua_Alias_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAlias)))

	setter := map[string]func(L *lua.LState, obj *types.Alias, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAlias)))

	// 注册构造方法
	creatorFunc := func() *types.Alias { return new(types.Alias) }
	convertFunc := AliasToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Alias"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Alias](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Alias", tb)
}

// ============================================================
//
// # ArgumentError - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.ArgumentError
// Lua 类型: ArgumentError
// Metatable 名称: types.ArgumentError
// LuaValueToArgumentError 将 Lua 值转换为 Go *types.ArgumentError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.ArgumentError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToArgumentError(L *lua.LState, lv lua.LValue) *types.ArgumentError {
	return converter.LuaValueToGoGeneric[*types.ArgumentError](L, lv)
}

// ArgumentErrorToLuaValue 将 Go *types.ArgumentError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ArgumentErrorToLuaValue(L *lua.LState, obj *types.ArgumentError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ArgumentError_Err_getter 获取 ArgumentError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_ArgumentError_Err_getter(L *lua.LState, obj *types.ArgumentError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_ArgumentError_Err_setter 设置 ArgumentError.Err 字段值
// Lua 用法: obj.Err = value
func lua_ArgumentError_Err_setter(L *lua.LState, obj *types.ArgumentError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_ArgumentError_Index_getter 获取 ArgumentError.Index 字段值
// Lua 用法: local value = obj.Index
func lua_ArgumentError_Index_getter(L *lua.LState, obj *types.ArgumentError) lua.LValue {
	var Index = lua.LNumber(obj.Index)
	return Index
}

// lua_ArgumentError_Index_setter 设置 ArgumentError.Index 字段值
// Lua 用法: obj.Index = value
func lua_ArgumentError_Index_setter(L *lua.LState, obj *types.ArgumentError, index int) int {
	var Index = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Index = Index
	return 0
}

func lua_ArgumentError_Error(L *lua.LState) int {
	if obj := LuaValueToArgumentError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_ArgumentError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToArgumentError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerArgumentError 注册 ArgumentError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerArgumentError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.ArgumentError](L)
	L.SetField(mt, "__metatable", lua.LString("types.ArgumentError"))
	getter := map[string]func(L *lua.LState, obj *types.ArgumentError) lua.LValue{
		"Err":   lua_ArgumentError_Err_getter,
		"Index": lua_ArgumentError_Index_getter,
		"Error": func(L *lua.LState, obj *types.ArgumentError) lua.LValue {
			return L.NewFunction(lua_ArgumentError_Error)
		},
		"Unwrap": func(L *lua.LState, obj *types.ArgumentError) lua.LValue {
			return L.NewFunction(lua_ArgumentError_Unwrap)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToArgumentError)))

	setter := map[string]func(L *lua.LState, obj *types.ArgumentError, idx int) int{
		"Err":   lua_ArgumentError_Err_setter,
		"Index": lua_ArgumentError_Index_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToArgumentError)))

	// 注册构造方法
	creatorFunc := func() *types.ArgumentError { return new(types.ArgumentError) }
	convertFunc := ArgumentErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ArgumentError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.ArgumentError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ArgumentError", tb)
}

// ============================================================
//
// # Array - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Array
// Lua 类型: Array
// Metatable 名称: types.Array
// LuaValueToArray 将 Lua 值转换为 Go *types.Array 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Array: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToArray(L *lua.LState, lv lua.LValue) *types.Array {
	return converter.LuaValueToGoGeneric[*types.Array](L, lv)
}

// ArrayToLuaValue 将 Go *types.Array 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ArrayToLuaValue(L *lua.LState, obj *types.Array) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Array_Elem(L *lua.LState) int {
	if obj := LuaValueToArray(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Array_Len(L *lua.LState) int {
	if obj := LuaValueToArray(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Array_String(L *lua.LState) int {
	if obj := LuaValueToArray(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Array_Underlying(L *lua.LState) int {
	if obj := LuaValueToArray(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerArray 注册 Array 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerArray(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Array](L)
	L.SetField(mt, "__metatable", lua.LString("types.Array"))
	getter := map[string]func(L *lua.LState, obj *types.Array) lua.LValue{
		"Elem":       func(L *lua.LState, obj *types.Array) lua.LValue { return L.NewFunction(lua_Array_Elem) },
		"Len":        func(L *lua.LState, obj *types.Array) lua.LValue { return L.NewFunction(lua_Array_Len) },
		"String":     func(L *lua.LState, obj *types.Array) lua.LValue { return L.NewFunction(lua_Array_String) },
		"Underlying": func(L *lua.LState, obj *types.Array) lua.LValue { return L.NewFunction(lua_Array_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToArray)))

	setter := map[string]func(L *lua.LState, obj *types.Array, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToArray)))

	// 注册构造方法
	creatorFunc := func() *types.Array { return new(types.Array) }
	convertFunc := ArrayToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Array"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Array](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Array", tb)
}

// ============================================================
//
// # Basic - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Basic
// Lua 类型: Basic
// Metatable 名称: types.Basic
// LuaValueToBasic 将 Lua 值转换为 Go *types.Basic 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Basic: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBasic(L *lua.LState, lv lua.LValue) *types.Basic {
	return converter.LuaValueToGoGeneric[*types.Basic](L, lv)
}

// BasicToLuaValue 将 Go *types.Basic 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BasicToLuaValue(L *lua.LState, obj *types.Basic) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Basic_Info(L *lua.LState) int {
	if obj := LuaValueToBasic(L, L.Get(1)); obj != nil {

		result1 := obj.Info()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Info'")
	return 0
}

func lua_Basic_Kind(L *lua.LState) int {
	if obj := LuaValueToBasic(L, L.Get(1)); obj != nil {

		result1 := obj.Kind()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Kind'")
	return 0
}

func lua_Basic_Name(L *lua.LState) int {
	if obj := LuaValueToBasic(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Basic_String(L *lua.LState) int {
	if obj := LuaValueToBasic(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Basic_Underlying(L *lua.LState) int {
	if obj := LuaValueToBasic(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerBasic 注册 Basic 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBasic(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Basic](L)
	L.SetField(mt, "__metatable", lua.LString("types.Basic"))
	getter := map[string]func(L *lua.LState, obj *types.Basic) lua.LValue{
		"Info":       func(L *lua.LState, obj *types.Basic) lua.LValue { return L.NewFunction(lua_Basic_Info) },
		"Kind":       func(L *lua.LState, obj *types.Basic) lua.LValue { return L.NewFunction(lua_Basic_Kind) },
		"Name":       func(L *lua.LState, obj *types.Basic) lua.LValue { return L.NewFunction(lua_Basic_Name) },
		"String":     func(L *lua.LState, obj *types.Basic) lua.LValue { return L.NewFunction(lua_Basic_String) },
		"Underlying": func(L *lua.LState, obj *types.Basic) lua.LValue { return L.NewFunction(lua_Basic_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBasic)))

	setter := map[string]func(L *lua.LState, obj *types.Basic, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBasic)))

	// 注册构造方法
	creatorFunc := func() *types.Basic { return new(types.Basic) }
	convertFunc := BasicToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Basic"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Basic](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Basic", tb)
}

// ============================================================
//
// # BasicInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.BasicInfo
// Lua 类型: BasicInfo
// Metatable 名称: types.BasicInfo
// LuaValueToBasicInfo 将 Lua 值转换为 Go *types.BasicInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.BasicInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBasicInfo(L *lua.LState, lv lua.LValue) *types.BasicInfo {
	return converter.LuaValueToGoGeneric[*types.BasicInfo](L, lv)
}

// BasicInfoToLuaValue 将 Go *types.BasicInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BasicInfoToLuaValue(L *lua.LState, obj *types.BasicInfo) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerBasicInfo 注册 BasicInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBasicInfo(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.BasicInfo](L)
	L.SetField(mt, "__metatable", lua.LString("types.BasicInfo"))
	getter := map[string]func(L *lua.LState, obj *types.BasicInfo) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBasicInfo)))

	setter := map[string]func(L *lua.LState, obj *types.BasicInfo, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBasicInfo)))

	// 注册构造方法
	creatorFunc := func() *types.BasicInfo { return new(types.BasicInfo) }
	convertFunc := BasicInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BasicInfo"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.BasicInfo](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BasicInfo", tb)
}

// ============================================================
//
// # BasicKind - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.BasicKind
// Lua 类型: BasicKind
// Metatable 名称: types.BasicKind
// LuaValueToBasicKind 将 Lua 值转换为 Go *types.BasicKind 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.BasicKind: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBasicKind(L *lua.LState, lv lua.LValue) *types.BasicKind {
	return converter.LuaValueToGoGeneric[*types.BasicKind](L, lv)
}

// BasicKindToLuaValue 将 Go *types.BasicKind 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BasicKindToLuaValue(L *lua.LState, obj *types.BasicKind) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerBasicKind 注册 BasicKind 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBasicKind(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.BasicKind](L)
	L.SetField(mt, "__metatable", lua.LString("types.BasicKind"))
	getter := map[string]func(L *lua.LState, obj *types.BasicKind) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBasicKind)))

	setter := map[string]func(L *lua.LState, obj *types.BasicKind, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBasicKind)))

	// 注册构造方法
	creatorFunc := func() *types.BasicKind { return new(types.BasicKind) }
	convertFunc := BasicKindToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BasicKind"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.BasicKind](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BasicKind", tb)
}

// ============================================================
//
// # Builtin - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Builtin
// Lua 类型: Builtin
// Metatable 名称: types.Builtin
// LuaValueToBuiltin 将 Lua 值转换为 Go *types.Builtin 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Builtin: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBuiltin(L *lua.LState, lv lua.LValue) *types.Builtin {
	return converter.LuaValueToGoGeneric[*types.Builtin](L, lv)
}

// BuiltinToLuaValue 将 Go *types.Builtin 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BuiltinToLuaValue(L *lua.LState, obj *types.Builtin) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Builtin_Exported(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Builtin_Id(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Builtin_Name(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Builtin_Parent(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Builtin_Pkg(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Builtin_Pos(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Builtin_String(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Builtin_Type(L *lua.LState) int {
	if obj := LuaValueToBuiltin(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerBuiltin 注册 Builtin 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBuiltin(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Builtin](L)
	L.SetField(mt, "__metatable", lua.LString("types.Builtin"))
	getter := map[string]func(L *lua.LState, obj *types.Builtin) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Exported) },
		"Id":       func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Id) },
		"Name":     func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Name) },
		"Parent":   func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Pos) },
		"String":   func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_String) },
		"Type":     func(L *lua.LState, obj *types.Builtin) lua.LValue { return L.NewFunction(lua_Builtin_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBuiltin)))

	setter := map[string]func(L *lua.LState, obj *types.Builtin, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBuiltin)))

	// 注册构造方法
	creatorFunc := func() *types.Builtin { return new(types.Builtin) }
	convertFunc := BuiltinToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Builtin"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Builtin](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Builtin", tb)
}

// ============================================================
//
// # Chan - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Chan
// Lua 类型: Chan
// Metatable 名称: types.Chan
// LuaValueToChan 将 Lua 值转换为 Go *types.Chan 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Chan: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChan(L *lua.LState, lv lua.LValue) *types.Chan {
	return converter.LuaValueToGoGeneric[*types.Chan](L, lv)
}

// ChanToLuaValue 将 Go *types.Chan 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanToLuaValue(L *lua.LState, obj *types.Chan) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Chan_Dir(L *lua.LState) int {
	if obj := LuaValueToChan(L, L.Get(1)); obj != nil {

		result1 := obj.Dir()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Dir'")
	return 0
}

func lua_Chan_Elem(L *lua.LState) int {
	if obj := LuaValueToChan(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Chan_String(L *lua.LState) int {
	if obj := LuaValueToChan(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Chan_Underlying(L *lua.LState) int {
	if obj := LuaValueToChan(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerChan 注册 Chan 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChan(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Chan](L)
	L.SetField(mt, "__metatable", lua.LString("types.Chan"))
	getter := map[string]func(L *lua.LState, obj *types.Chan) lua.LValue{
		"Dir":        func(L *lua.LState, obj *types.Chan) lua.LValue { return L.NewFunction(lua_Chan_Dir) },
		"Elem":       func(L *lua.LState, obj *types.Chan) lua.LValue { return L.NewFunction(lua_Chan_Elem) },
		"String":     func(L *lua.LState, obj *types.Chan) lua.LValue { return L.NewFunction(lua_Chan_String) },
		"Underlying": func(L *lua.LState, obj *types.Chan) lua.LValue { return L.NewFunction(lua_Chan_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChan)))

	setter := map[string]func(L *lua.LState, obj *types.Chan, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChan)))

	// 注册构造方法
	creatorFunc := func() *types.Chan { return new(types.Chan) }
	convertFunc := ChanToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Chan"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Chan](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Chan", tb)
}

// ============================================================
//
// # ChanDir - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.ChanDir
// Lua 类型: ChanDir
// Metatable 名称: types.ChanDir
// LuaValueToChanDir 将 Lua 值转换为 Go *types.ChanDir 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.ChanDir: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChanDir(L *lua.LState, lv lua.LValue) *types.ChanDir {
	return converter.LuaValueToGoGeneric[*types.ChanDir](L, lv)
}

// ChanDirToLuaValue 将 Go *types.ChanDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanDirToLuaValue(L *lua.LState, obj *types.ChanDir) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerChanDir 注册 ChanDir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChanDir(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.ChanDir](L)
	L.SetField(mt, "__metatable", lua.LString("types.ChanDir"))
	getter := map[string]func(L *lua.LState, obj *types.ChanDir) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChanDir)))

	setter := map[string]func(L *lua.LState, obj *types.ChanDir, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChanDir)))

	// 注册构造方法
	creatorFunc := func() *types.ChanDir { return new(types.ChanDir) }
	convertFunc := ChanDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ChanDir"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.ChanDir](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ChanDir", tb)
}

// ============================================================
//
// # Checker - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Checker
// Lua 类型: Checker
// Metatable 名称: types.Checker
// LuaValueToChecker 将 Lua 值转换为 Go *types.Checker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Checker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChecker(L *lua.LState, lv lua.LValue) *types.Checker {
	return converter.LuaValueToGoGeneric[*types.Checker](L, lv)
}

// CheckerToLuaValue 将 Go *types.Checker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CheckerToLuaValue(L *lua.LState, obj *types.Checker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Checker_Info_getter 获取 Checker.Info 字段值
// Lua 用法: local value = obj.Info
func lua_Checker_Info_getter(L *lua.LState, obj *types.Checker) lua.LValue {
	var Info = InfoToLuaValue(L, obj.Info)
	return Info
}

// lua_Checker_Info_setter 设置 Checker.Info 字段值
// Lua 用法: obj.Info = value
func lua_Checker_Info_setter(L *lua.LState, obj *types.Checker, index int) int {
	var Info *types.Info
	if value := LuaValueToInfo(L, L.Get(index)); value != nil {
		Info = value
	}
	obj.Info = Info
	return 0
}

func lua_Checker_Files(L *lua.LState) int {
	if obj := LuaValueToChecker(L, L.Get(1)); obj != nil {
		var arg1 = []*ast.File{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = converter.LuaValueToGoGeneric[*ast.File](L, tb.RawGetInt(i))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Files(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Files'")
	return 0
}

// registerChecker 注册 Checker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChecker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Checker](L)
	L.SetField(mt, "__metatable", lua.LString("types.Checker"))
	getter := map[string]func(L *lua.LState, obj *types.Checker) lua.LValue{
		"Info":  lua_Checker_Info_getter,
		"Files": func(L *lua.LState, obj *types.Checker) lua.LValue { return L.NewFunction(lua_Checker_Files) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChecker)))

	setter := map[string]func(L *lua.LState, obj *types.Checker, idx int) int{
		"Info": lua_Checker_Info_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChecker)))

	// 注册构造方法
	creatorFunc := func() *types.Checker { return new(types.Checker) }
	convertFunc := CheckerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Checker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Checker](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Checker", tb)
}

// ============================================================
//
// # Config - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Config
// Lua 类型: Config
// Metatable 名称: types.Config
// LuaValueToConfig 将 Lua 值转换为 Go *types.Config 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Config: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToConfig(L *lua.LState, lv lua.LValue) *types.Config {
	return converter.LuaValueToGoGeneric[*types.Config](L, lv)
}

// ConfigToLuaValue 将 Go *types.Config 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConfigToLuaValue(L *lua.LState, obj *types.Config) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Config_Context_getter 获取 Config.Context 字段值
// Lua 用法: local value = obj.Context
func lua_Config_Context_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var Context = ContextToLuaValue(L, obj.Context)
	return Context
}

// lua_Config_Context_setter 设置 Config.Context 字段值
// Lua 用法: obj.Context = value
func lua_Config_Context_setter(L *lua.LState, obj *types.Config, index int) int {
	var Context *types.Context
	if value := LuaValueToContext(L, L.Get(index)); value != nil {
		Context = value
	}
	obj.Context = Context
	return 0
}

// lua_Config_DisableUnusedImportCheck_getter 获取 Config.DisableUnusedImportCheck 字段值
// Lua 用法: local value = obj.DisableUnusedImportCheck
func lua_Config_DisableUnusedImportCheck_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var DisableUnusedImportCheck = lua.LBool(obj.DisableUnusedImportCheck)
	return DisableUnusedImportCheck
}

// lua_Config_DisableUnusedImportCheck_setter 设置 Config.DisableUnusedImportCheck 字段值
// Lua 用法: obj.DisableUnusedImportCheck = value
func lua_Config_DisableUnusedImportCheck_setter(L *lua.LState, obj *types.Config, index int) int {
	var DisableUnusedImportCheck = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableUnusedImportCheck = DisableUnusedImportCheck
	return 0
}

// lua_Config_Error_getter 获取 Config.Error 字段值
// Lua 用法: local value = obj.Error
func lua_Config_Error_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var Error = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoError(L, L.Get(1))

		obj.Error(arg1)

		return 0
	})
	return Error
}

// lua_Config_Error_setter 设置 Config.Error 字段值
// Lua 用法: obj.Error = value
func lua_Config_Error_setter(L *lua.LState, obj *types.Config, index int) int {
	var Error func(error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Error = func(a1 error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoErrorToLuaValue(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	obj.Error = Error
	return 0
}

// lua_Config_FakeImportC_getter 获取 Config.FakeImportC 字段值
// Lua 用法: local value = obj.FakeImportC
func lua_Config_FakeImportC_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var FakeImportC = lua.LBool(obj.FakeImportC)
	return FakeImportC
}

// lua_Config_FakeImportC_setter 设置 Config.FakeImportC 字段值
// Lua 用法: obj.FakeImportC = value
func lua_Config_FakeImportC_setter(L *lua.LState, obj *types.Config, index int) int {
	var FakeImportC = (bool)(lua.LVAsBool(L.Get(index)))
	obj.FakeImportC = FakeImportC
	return 0
}

// lua_Config_GoVersion_getter 获取 Config.GoVersion 字段值
// Lua 用法: local value = obj.GoVersion
func lua_Config_GoVersion_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var GoVersion = lua.LString(obj.GoVersion)
	return GoVersion
}

// lua_Config_GoVersion_setter 设置 Config.GoVersion 字段值
// Lua 用法: obj.GoVersion = value
func lua_Config_GoVersion_setter(L *lua.LState, obj *types.Config, index int) int {
	var GoVersion = (string)(lua.LVAsString(L.Get(index)))
	obj.GoVersion = GoVersion
	return 0
}

// lua_Config_IgnoreFuncBodies_getter 获取 Config.IgnoreFuncBodies 字段值
// Lua 用法: local value = obj.IgnoreFuncBodies
func lua_Config_IgnoreFuncBodies_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var IgnoreFuncBodies = lua.LBool(obj.IgnoreFuncBodies)
	return IgnoreFuncBodies
}

// lua_Config_IgnoreFuncBodies_setter 设置 Config.IgnoreFuncBodies 字段值
// Lua 用法: obj.IgnoreFuncBodies = value
func lua_Config_IgnoreFuncBodies_setter(L *lua.LState, obj *types.Config, index int) int {
	var IgnoreFuncBodies = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IgnoreFuncBodies = IgnoreFuncBodies
	return 0
}

// lua_Config_Importer_getter 获取 Config.Importer 字段值
// Lua 用法: local value = obj.Importer
func lua_Config_Importer_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var Importer = ImporterToLuaValue(L, obj.Importer)
	return Importer
}

// lua_Config_Importer_setter 设置 Config.Importer 字段值
// Lua 用法: obj.Importer = value
func lua_Config_Importer_setter(L *lua.LState, obj *types.Config, index int) int {
	var Importer types.Importer
	if value := LuaValueToImporter(L, L.Get(index)); value != nil {
		Importer = value
	}
	obj.Importer = Importer
	return 0
}

// lua_Config_Sizes_getter 获取 Config.Sizes 字段值
// Lua 用法: local value = obj.Sizes
func lua_Config_Sizes_getter(L *lua.LState, obj *types.Config) lua.LValue {
	var Sizes = SizesToLuaValue(L, obj.Sizes)
	return Sizes
}

// lua_Config_Sizes_setter 设置 Config.Sizes 字段值
// Lua 用法: obj.Sizes = value
func lua_Config_Sizes_setter(L *lua.LState, obj *types.Config, index int) int {
	var Sizes types.Sizes
	if value := LuaValueToSizes(L, L.Get(index)); value != nil {
		Sizes = value
	}
	obj.Sizes = Sizes
	return 0
}

func lua_Config_Check(L *lua.LState) int {
	if obj := LuaValueToConfig(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(3))
		var arg3 = []*ast.File{}
		if tb, ok := (L.Get(4)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = converter.LuaValueToGoGeneric[*ast.File](L, tb.RawGetInt(i))
				arg3 = append(arg3, gv)
			}
		}
		var arg4 *types.Info
		if value := LuaValueToInfo(L, L.Get(5)); value != nil {
			arg4 = value
		}

		result1, result2 := obj.Check(arg1, arg2, arg3, arg4)

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Check'")
	return 0
}

// registerConfig 注册 Config 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerConfig(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Config](L)
	L.SetField(mt, "__metatable", lua.LString("types.Config"))
	getter := map[string]func(L *lua.LState, obj *types.Config) lua.LValue{
		"Context":                  lua_Config_Context_getter,
		"DisableUnusedImportCheck": lua_Config_DisableUnusedImportCheck_getter,
		"Error":                    lua_Config_Error_getter,
		"FakeImportC":              lua_Config_FakeImportC_getter,
		"GoVersion":                lua_Config_GoVersion_getter,
		"IgnoreFuncBodies":         lua_Config_IgnoreFuncBodies_getter,
		"Importer":                 lua_Config_Importer_getter,
		"Sizes":                    lua_Config_Sizes_getter,
		"Check":                    func(L *lua.LState, obj *types.Config) lua.LValue { return L.NewFunction(lua_Config_Check) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToConfig)))

	setter := map[string]func(L *lua.LState, obj *types.Config, idx int) int{
		"Context":                  lua_Config_Context_setter,
		"DisableUnusedImportCheck": lua_Config_DisableUnusedImportCheck_setter,
		"Error":                    lua_Config_Error_setter,
		"FakeImportC":              lua_Config_FakeImportC_setter,
		"GoVersion":                lua_Config_GoVersion_setter,
		"IgnoreFuncBodies":         lua_Config_IgnoreFuncBodies_setter,
		"Importer":                 lua_Config_Importer_setter,
		"Sizes":                    lua_Config_Sizes_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToConfig)))

	// 注册构造方法
	creatorFunc := func() *types.Config { return new(types.Config) }
	convertFunc := ConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Config"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Config](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Config", tb)
}

// ============================================================
//
// # Const - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Const
// Lua 类型: Const
// Metatable 名称: types.Const
// LuaValueToConst 将 Lua 值转换为 Go *types.Const 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Const: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToConst(L *lua.LState, lv lua.LValue) *types.Const {
	return converter.LuaValueToGoGeneric[*types.Const](L, lv)
}

// ConstToLuaValue 将 Go *types.Const 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConstToLuaValue(L *lua.LState, obj *types.Const) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Const_Exported(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Const_Id(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Const_Name(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Const_Parent(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Const_Pkg(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Const_Pos(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Const_String(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Const_Type(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_Const_Val(L *lua.LState) int {
	if obj := LuaValueToConst(L, L.Get(1)); obj != nil {

		result1 := obj.Val()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Val'")
	return 0
}

// registerConst 注册 Const 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerConst(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Const](L)
	L.SetField(mt, "__metatable", lua.LString("types.Const"))
	getter := map[string]func(L *lua.LState, obj *types.Const) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Exported) },
		"Id":       func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Id) },
		"Name":     func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Name) },
		"Parent":   func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Pos) },
		"String":   func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_String) },
		"Type":     func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Type) },
		"Val":      func(L *lua.LState, obj *types.Const) lua.LValue { return L.NewFunction(lua_Const_Val) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToConst)))

	setter := map[string]func(L *lua.LState, obj *types.Const, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToConst)))

	// 注册构造方法
	creatorFunc := func() *types.Const { return new(types.Const) }
	convertFunc := ConstToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Const"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Const](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Const", tb)
}

// ============================================================
//
// # Context - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Context
// Lua 类型: Context
// Metatable 名称: types.Context
// LuaValueToContext 将 Lua 值转换为 Go *types.Context 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Context: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToContext(L *lua.LState, lv lua.LValue) *types.Context {
	return converter.LuaValueToGoGeneric[*types.Context](L, lv)
}

// ContextToLuaValue 将 Go *types.Context 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ContextToLuaValue(L *lua.LState, obj *types.Context) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerContext 注册 Context 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerContext(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Context](L)
	L.SetField(mt, "__metatable", lua.LString("types.Context"))
	getter := map[string]func(L *lua.LState, obj *types.Context) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToContext)))

	setter := map[string]func(L *lua.LState, obj *types.Context, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToContext)))

	// 注册构造方法
	creatorFunc := func() *types.Context { return new(types.Context) }
	convertFunc := ContextToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Context"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Context](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Context", tb)
}

// ============================================================
//
// # Error - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Error
// Lua 类型: Error
// Metatable 名称: types.Error
// LuaValueToError 将 Lua 值转换为 Go *types.Error 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Error: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToError(L *lua.LState, lv lua.LValue) *types.Error {
	return converter.LuaValueToGoGeneric[*types.Error](L, lv)
}

// ErrorToLuaValue 将 Go *types.Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorToLuaValue(L *lua.LState, obj *types.Error) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Error_Fset_getter 获取 Error.Fset 字段值
// Lua 用法: local value = obj.Fset
func lua_Error_Fset_getter(L *lua.LState, obj *types.Error) lua.LValue {
	var Fset = converter.GoGenericToLuaValue(L, obj.Fset)
	return Fset
}

// lua_Error_Fset_setter 设置 Error.Fset 字段值
// Lua 用法: obj.Fset = value
func lua_Error_Fset_setter(L *lua.LState, obj *types.Error, index int) int {
	var Fset = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(index))
	obj.Fset = Fset
	return 0
}

// lua_Error_Msg_getter 获取 Error.Msg 字段值
// Lua 用法: local value = obj.Msg
func lua_Error_Msg_getter(L *lua.LState, obj *types.Error) lua.LValue {
	var Msg = lua.LString(obj.Msg)
	return Msg
}

// lua_Error_Msg_setter 设置 Error.Msg 字段值
// Lua 用法: obj.Msg = value
func lua_Error_Msg_setter(L *lua.LState, obj *types.Error, index int) int {
	var Msg = (string)(lua.LVAsString(L.Get(index)))
	obj.Msg = Msg
	return 0
}

// lua_Error_Pos_getter 获取 Error.Pos 字段值
// Lua 用法: local value = obj.Pos
func lua_Error_Pos_getter(L *lua.LState, obj *types.Error) lua.LValue {
	var Pos = lua.LNumber(obj.Pos)
	return Pos
}

// lua_Error_Pos_setter 设置 Error.Pos 字段值
// Lua 用法: obj.Pos = value
func lua_Error_Pos_setter(L *lua.LState, obj *types.Error, index int) int {
	var Pos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Pos = Pos
	return 0
}

// lua_Error_Soft_getter 获取 Error.Soft 字段值
// Lua 用法: local value = obj.Soft
func lua_Error_Soft_getter(L *lua.LState, obj *types.Error) lua.LValue {
	var Soft = lua.LBool(obj.Soft)
	return Soft
}

// lua_Error_Soft_setter 设置 Error.Soft 字段值
// Lua 用法: obj.Soft = value
func lua_Error_Soft_setter(L *lua.LState, obj *types.Error, index int) int {
	var Soft = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Soft = Soft
	return 0
}

func lua_Error_Error(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerError 注册 Error 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Error](L)
	L.SetField(mt, "__metatable", lua.LString("types.Error"))
	getter := map[string]func(L *lua.LState, obj *types.Error) lua.LValue{
		"Fset":  lua_Error_Fset_getter,
		"Msg":   lua_Error_Msg_getter,
		"Pos":   lua_Error_Pos_getter,
		"Soft":  lua_Error_Soft_getter,
		"Error": func(L *lua.LState, obj *types.Error) lua.LValue { return L.NewFunction(lua_Error_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToError)))

	setter := map[string]func(L *lua.LState, obj *types.Error, idx int) int{
		"Fset": lua_Error_Fset_setter,
		"Msg":  lua_Error_Msg_setter,
		"Pos":  lua_Error_Pos_setter,
		"Soft": lua_Error_Soft_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToError)))

	// 注册构造方法
	creatorFunc := func() *types.Error { return new(types.Error) }
	convertFunc := ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Error"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Error](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Error", tb)
}

// ============================================================
//
// # Func - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Func
// Lua 类型: Func
// Metatable 名称: types.Func
// LuaValueToFunc 将 Lua 值转换为 Go *types.Func 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Func: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFunc(L *lua.LState, lv lua.LValue) *types.Func {
	return converter.LuaValueToGoGeneric[*types.Func](L, lv)
}

// FuncToLuaValue 将 Go *types.Func 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncToLuaValue(L *lua.LState, obj *types.Func) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Func_Exported(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Func_FullName(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.FullName()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FullName'")
	return 0
}

func lua_Func_Id(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Func_Name(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Func_Origin(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Origin()

		var lresult1 = FuncToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Origin'")
	return 0
}

func lua_Func_Parent(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Func_Pkg(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Func_Pos(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Func_Scope(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Scope()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Scope'")
	return 0
}

func lua_Func_Signature(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Signature()

		var lresult1 = SignatureToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Signature'")
	return 0
}

func lua_Func_String(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Func_Type(L *lua.LState) int {
	if obj := LuaValueToFunc(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerFunc 注册 Func 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFunc(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Func](L)
	L.SetField(mt, "__metatable", lua.LString("types.Func"))
	getter := map[string]func(L *lua.LState, obj *types.Func) lua.LValue{
		"Exported":  func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Exported) },
		"FullName":  func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_FullName) },
		"Id":        func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Id) },
		"Name":      func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Name) },
		"Origin":    func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Origin) },
		"Parent":    func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Parent) },
		"Pkg":       func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Pkg) },
		"Pos":       func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Pos) },
		"Scope":     func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Scope) },
		"Signature": func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Signature) },
		"String":    func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_String) },
		"Type":      func(L *lua.LState, obj *types.Func) lua.LValue { return L.NewFunction(lua_Func_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFunc)))

	setter := map[string]func(L *lua.LState, obj *types.Func, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFunc)))

	// 注册构造方法
	creatorFunc := func() *types.Func { return new(types.Func) }
	convertFunc := FuncToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Func"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Func](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Func", tb)
}

// ============================================================
//
// # ImportMode - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.ImportMode
// Lua 类型: ImportMode
// Metatable 名称: types.ImportMode
// LuaValueToImportMode 将 Lua 值转换为 Go *types.ImportMode 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.ImportMode: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToImportMode(L *lua.LState, lv lua.LValue) *types.ImportMode {
	return converter.LuaValueToGoGeneric[*types.ImportMode](L, lv)
}

// ImportModeToLuaValue 将 Go *types.ImportMode 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ImportModeToLuaValue(L *lua.LState, obj *types.ImportMode) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerImportMode 注册 ImportMode 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerImportMode(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.ImportMode](L)
	L.SetField(mt, "__metatable", lua.LString("types.ImportMode"))
	getter := map[string]func(L *lua.LState, obj *types.ImportMode) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToImportMode)))

	setter := map[string]func(L *lua.LState, obj *types.ImportMode, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToImportMode)))

	// 注册构造方法
	creatorFunc := func() *types.ImportMode { return new(types.ImportMode) }
	convertFunc := ImportModeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ImportMode"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.ImportMode](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ImportMode", tb)
}

// ============================================================
//
// # Importer - Lua 类型绑定
//
// ============================================================

// Go 类型: types.Importer
// Lua 类型: Importer
// Metatable 名称: types.Importer
// LuaValueToImporter 将 Lua 值转换为 Go types.Importer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - types.Importer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToImporter(L *lua.LState, lv lua.LValue) types.Importer {
	return converter.LuaValueToGoGeneric[types.Importer](L, lv)
}

// ImporterToLuaValue 将 Go types.Importer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ImporterToLuaValue(L *lua.LState, obj types.Importer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Importer_Import(L *lua.LState) int {
	if obj := LuaValueToImporter(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Import(arg1)

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Import'")
	return 0
}

// registerImporter 注册 Importer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerImporter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[types.Importer](L)
	L.SetField(mt, "__metatable", lua.LString("types.Importer"))
	getter := map[string]func(L *lua.LState, obj types.Importer) lua.LValue{
		"Import": func(L *lua.LState, obj types.Importer) lua.LValue { return L.NewFunction(lua_Importer_Import) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToImporter)))

	setter := map[string]func(L *lua.LState, obj types.Importer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToImporter)))

	// 注册构造方法
	creatorFunc := func() types.Importer { return nil }
	convertFunc := ImporterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Importer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[types.Importer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Importer", tb)
}

// ============================================================
//
// # ImporterFrom - Lua 类型绑定
//
// ============================================================

// Go 类型: types.ImporterFrom
// Lua 类型: ImporterFrom
// Metatable 名称: types.ImporterFrom
// LuaValueToImporterFrom 将 Lua 值转换为 Go types.ImporterFrom 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - types.ImporterFrom: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToImporterFrom(L *lua.LState, lv lua.LValue) types.ImporterFrom {
	return converter.LuaValueToGoGeneric[types.ImporterFrom](L, lv)
}

// ImporterFromToLuaValue 将 Go types.ImporterFrom 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ImporterFromToLuaValue(L *lua.LState, obj types.ImporterFrom) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ImporterFrom_Import(L *lua.LState) int {
	if obj := LuaValueToImporterFrom(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Import(arg1)

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Import'")
	return 0
}

func lua_ImporterFrom_ImportFrom(L *lua.LState) int {
	if obj := LuaValueToImporterFrom(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (types.ImportMode)(lua.LVAsNumber(L.Get(4)))

		result1, result2 := obj.ImportFrom(arg1, arg2, arg3)

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ImportFrom'")
	return 0
}

// registerImporterFrom 注册 ImporterFrom 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerImporterFrom(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[types.ImporterFrom](L)
	L.SetField(mt, "__metatable", lua.LString("types.ImporterFrom"))
	getter := map[string]func(L *lua.LState, obj types.ImporterFrom) lua.LValue{
		"Import": func(L *lua.LState, obj types.ImporterFrom) lua.LValue { return L.NewFunction(lua_ImporterFrom_Import) },
		"ImportFrom": func(L *lua.LState, obj types.ImporterFrom) lua.LValue {
			return L.NewFunction(lua_ImporterFrom_ImportFrom)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToImporterFrom)))

	setter := map[string]func(L *lua.LState, obj types.ImporterFrom, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToImporterFrom)))

	// 注册构造方法
	creatorFunc := func() types.ImporterFrom { return nil }
	convertFunc := ImporterFromToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ImporterFrom"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[types.ImporterFrom](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ImporterFrom", tb)
}

// ============================================================
//
// # Info - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Info
// Lua 类型: Info
// Metatable 名称: types.Info
// LuaValueToInfo 将 Lua 值转换为 Go *types.Info 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Info: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInfo(L *lua.LState, lv lua.LValue) *types.Info {
	return converter.LuaValueToGoGeneric[*types.Info](L, lv)
}

// InfoToLuaValue 将 Go *types.Info 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InfoToLuaValue(L *lua.LState, obj *types.Info) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Info_Defs_getter 获取 Info.Defs 字段值
// Lua 用法: local value = obj.Defs
func lua_Info_Defs_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Defs = converter.GoGenericToLuaValue(L, obj.Defs)
	return Defs
}

// lua_Info_Defs_setter 设置 Info.Defs 字段值
// Lua 用法: obj.Defs = value
func lua_Info_Defs_setter(L *lua.LState, obj *types.Info, index int) int {
	var Defs = converter.LuaValueToGoGeneric[map[*ast.Ident]types.Object](L, L.Get(index))
	obj.Defs = Defs
	return 0
}

// lua_Info_FileVersions_getter 获取 Info.FileVersions 字段值
// Lua 用法: local value = obj.FileVersions
func lua_Info_FileVersions_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var FileVersions = converter.GoGenericToLuaValue(L, obj.FileVersions)
	return FileVersions
}

// lua_Info_FileVersions_setter 设置 Info.FileVersions 字段值
// Lua 用法: obj.FileVersions = value
func lua_Info_FileVersions_setter(L *lua.LState, obj *types.Info, index int) int {
	var FileVersions = converter.LuaValueToGoGeneric[map[*ast.File]string](L, L.Get(index))
	obj.FileVersions = FileVersions
	return 0
}

// lua_Info_Implicits_getter 获取 Info.Implicits 字段值
// Lua 用法: local value = obj.Implicits
func lua_Info_Implicits_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Implicits = converter.GoGenericToLuaValue(L, obj.Implicits)
	return Implicits
}

// lua_Info_Implicits_setter 设置 Info.Implicits 字段值
// Lua 用法: obj.Implicits = value
func lua_Info_Implicits_setter(L *lua.LState, obj *types.Info, index int) int {
	var Implicits = converter.LuaValueToGoGeneric[map[ast.Node]types.Object](L, L.Get(index))
	obj.Implicits = Implicits
	return 0
}

// lua_Info_InitOrder_getter 获取 Info.InitOrder 字段值
// Lua 用法: local value = obj.InitOrder
func lua_Info_InitOrder_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var InitOrder = L.NewTable()
	if len(obj.InitOrder) > 0 {
		for _, gv := range obj.InitOrder {
			var InitOrder_item = InitializerToLuaValue(L, gv)
			InitOrder.Append(InitOrder_item)
		}
	}
	return InitOrder
}

// lua_Info_InitOrder_setter 设置 Info.InitOrder 字段值
// Lua 用法: obj.InitOrder = value
func lua_Info_InitOrder_setter(L *lua.LState, obj *types.Info, index int) int {
	var InitOrder = []*types.Initializer{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Initializer
			if value := LuaValueToInitializer(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			InitOrder = append(InitOrder, gv)
		}
	}
	obj.InitOrder = InitOrder
	return 0
}

// lua_Info_Instances_getter 获取 Info.Instances 字段值
// Lua 用法: local value = obj.Instances
func lua_Info_Instances_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Instances = converter.GoGenericToLuaValue(L, obj.Instances)
	return Instances
}

// lua_Info_Instances_setter 设置 Info.Instances 字段值
// Lua 用法: obj.Instances = value
func lua_Info_Instances_setter(L *lua.LState, obj *types.Info, index int) int {
	var Instances = converter.LuaValueToGoGeneric[map[*ast.Ident]types.Instance](L, L.Get(index))
	obj.Instances = Instances
	return 0
}

// lua_Info_Scopes_getter 获取 Info.Scopes 字段值
// Lua 用法: local value = obj.Scopes
func lua_Info_Scopes_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Scopes = converter.GoGenericToLuaValue(L, obj.Scopes)
	return Scopes
}

// lua_Info_Scopes_setter 设置 Info.Scopes 字段值
// Lua 用法: obj.Scopes = value
func lua_Info_Scopes_setter(L *lua.LState, obj *types.Info, index int) int {
	var Scopes = converter.LuaValueToGoGeneric[map[ast.Node]*types.Scope](L, L.Get(index))
	obj.Scopes = Scopes
	return 0
}

// lua_Info_Selections_getter 获取 Info.Selections 字段值
// Lua 用法: local value = obj.Selections
func lua_Info_Selections_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Selections = converter.GoGenericToLuaValue(L, obj.Selections)
	return Selections
}

// lua_Info_Selections_setter 设置 Info.Selections 字段值
// Lua 用法: obj.Selections = value
func lua_Info_Selections_setter(L *lua.LState, obj *types.Info, index int) int {
	var Selections = converter.LuaValueToGoGeneric[map[*ast.SelectorExpr]*types.Selection](L, L.Get(index))
	obj.Selections = Selections
	return 0
}

// lua_Info_Types_getter 获取 Info.Types 字段值
// Lua 用法: local value = obj.Types
func lua_Info_Types_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Types = converter.GoGenericToLuaValue(L, obj.Types)
	return Types
}

// lua_Info_Types_setter 设置 Info.Types 字段值
// Lua 用法: obj.Types = value
func lua_Info_Types_setter(L *lua.LState, obj *types.Info, index int) int {
	var Types = converter.LuaValueToGoGeneric[map[ast.Expr]types.TypeAndValue](L, L.Get(index))
	obj.Types = Types
	return 0
}

// lua_Info_Uses_getter 获取 Info.Uses 字段值
// Lua 用法: local value = obj.Uses
func lua_Info_Uses_getter(L *lua.LState, obj *types.Info) lua.LValue {
	var Uses = converter.GoGenericToLuaValue(L, obj.Uses)
	return Uses
}

// lua_Info_Uses_setter 设置 Info.Uses 字段值
// Lua 用法: obj.Uses = value
func lua_Info_Uses_setter(L *lua.LState, obj *types.Info, index int) int {
	var Uses = converter.LuaValueToGoGeneric[map[*ast.Ident]types.Object](L, L.Get(index))
	obj.Uses = Uses
	return 0
}

func lua_Info_ObjectOf(L *lua.LState) int {
	if obj := LuaValueToInfo(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[*ast.Ident](L, L.Get(2))

		result1 := obj.ObjectOf(arg1)

		var lresult1 = ObjectToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ObjectOf'")
	return 0
}

func lua_Info_PkgNameOf(L *lua.LState) int {
	if obj := LuaValueToInfo(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[*ast.ImportSpec](L, L.Get(2))

		result1 := obj.PkgNameOf(arg1)

		var lresult1 = PkgNameToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PkgNameOf'")
	return 0
}

func lua_Info_TypeOf(L *lua.LState) int {
	if obj := LuaValueToInfo(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[ast.Expr](L, L.Get(2))

		result1 := obj.TypeOf(arg1)

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeOf'")
	return 0
}

// registerInfo 注册 Info 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInfo(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Info](L)
	L.SetField(mt, "__metatable", lua.LString("types.Info"))
	getter := map[string]func(L *lua.LState, obj *types.Info) lua.LValue{
		"Defs":         lua_Info_Defs_getter,
		"FileVersions": lua_Info_FileVersions_getter,
		"Implicits":    lua_Info_Implicits_getter,
		"InitOrder":    lua_Info_InitOrder_getter,
		"Instances":    lua_Info_Instances_getter,
		"Scopes":       lua_Info_Scopes_getter,
		"Selections":   lua_Info_Selections_getter,
		"Types":        lua_Info_Types_getter,
		"Uses":         lua_Info_Uses_getter,
		"ObjectOf":     func(L *lua.LState, obj *types.Info) lua.LValue { return L.NewFunction(lua_Info_ObjectOf) },
		"PkgNameOf":    func(L *lua.LState, obj *types.Info) lua.LValue { return L.NewFunction(lua_Info_PkgNameOf) },
		"TypeOf":       func(L *lua.LState, obj *types.Info) lua.LValue { return L.NewFunction(lua_Info_TypeOf) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInfo)))

	setter := map[string]func(L *lua.LState, obj *types.Info, idx int) int{
		"Defs":         lua_Info_Defs_setter,
		"FileVersions": lua_Info_FileVersions_setter,
		"Implicits":    lua_Info_Implicits_setter,
		"InitOrder":    lua_Info_InitOrder_setter,
		"Instances":    lua_Info_Instances_setter,
		"Scopes":       lua_Info_Scopes_setter,
		"Selections":   lua_Info_Selections_setter,
		"Types":        lua_Info_Types_setter,
		"Uses":         lua_Info_Uses_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInfo)))

	// 注册构造方法
	creatorFunc := func() *types.Info { return new(types.Info) }
	convertFunc := InfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Info"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Info](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Info", tb)
}

// ============================================================
//
// # Initializer - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Initializer
// Lua 类型: Initializer
// Metatable 名称: types.Initializer
// LuaValueToInitializer 将 Lua 值转换为 Go *types.Initializer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Initializer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInitializer(L *lua.LState, lv lua.LValue) *types.Initializer {
	return converter.LuaValueToGoGeneric[*types.Initializer](L, lv)
}

// InitializerToLuaValue 将 Go *types.Initializer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InitializerToLuaValue(L *lua.LState, obj *types.Initializer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Initializer_Lhs_getter 获取 Initializer.Lhs 字段值
// Lua 用法: local value = obj.Lhs
func lua_Initializer_Lhs_getter(L *lua.LState, obj *types.Initializer) lua.LValue {
	var Lhs = L.NewTable()
	if len(obj.Lhs) > 0 {
		for _, gv := range obj.Lhs {
			var Lhs_item = VarToLuaValue(L, gv)
			Lhs.Append(Lhs_item)
		}
	}
	return Lhs
}

// lua_Initializer_Lhs_setter 设置 Initializer.Lhs 字段值
// Lua 用法: obj.Lhs = value
func lua_Initializer_Lhs_setter(L *lua.LState, obj *types.Initializer, index int) int {
	var Lhs = []*types.Var{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Var
			if value := LuaValueToVar(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Lhs = append(Lhs, gv)
		}
	}
	obj.Lhs = Lhs
	return 0
}

// lua_Initializer_Rhs_getter 获取 Initializer.Rhs 字段值
// Lua 用法: local value = obj.Rhs
func lua_Initializer_Rhs_getter(L *lua.LState, obj *types.Initializer) lua.LValue {
	var Rhs = converter.GoGenericToLuaValue(L, obj.Rhs)
	return Rhs
}

// lua_Initializer_Rhs_setter 设置 Initializer.Rhs 字段值
// Lua 用法: obj.Rhs = value
func lua_Initializer_Rhs_setter(L *lua.LState, obj *types.Initializer, index int) int {
	var Rhs = converter.LuaValueToGoGeneric[ast.Expr](L, L.Get(index))
	obj.Rhs = Rhs
	return 0
}

func lua_Initializer_String(L *lua.LState) int {
	if obj := LuaValueToInitializer(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerInitializer 注册 Initializer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInitializer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Initializer](L)
	L.SetField(mt, "__metatable", lua.LString("types.Initializer"))
	getter := map[string]func(L *lua.LState, obj *types.Initializer) lua.LValue{
		"Lhs":    lua_Initializer_Lhs_getter,
		"Rhs":    lua_Initializer_Rhs_getter,
		"String": func(L *lua.LState, obj *types.Initializer) lua.LValue { return L.NewFunction(lua_Initializer_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInitializer)))

	setter := map[string]func(L *lua.LState, obj *types.Initializer, idx int) int{
		"Lhs": lua_Initializer_Lhs_setter,
		"Rhs": lua_Initializer_Rhs_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInitializer)))

	// 注册构造方法
	creatorFunc := func() *types.Initializer { return new(types.Initializer) }
	convertFunc := InitializerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Initializer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Initializer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Initializer", tb)
}

// ============================================================
//
// # Instance - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Instance
// Lua 类型: Instance
// Metatable 名称: types.Instance
// LuaValueToInstance 将 Lua 值转换为 Go *types.Instance 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Instance: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInstance(L *lua.LState, lv lua.LValue) *types.Instance {
	return converter.LuaValueToGoGeneric[*types.Instance](L, lv)
}

// InstanceToLuaValue 将 Go *types.Instance 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InstanceToLuaValue(L *lua.LState, obj *types.Instance) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Instance_Type_getter 获取 Instance.Type 字段值
// Lua 用法: local value = obj.Type
func lua_Instance_Type_getter(L *lua.LState, obj *types.Instance) lua.LValue {
	var Type = TypeToLuaValue(L, obj.Type)
	return Type
}

// lua_Instance_Type_setter 设置 Instance.Type 字段值
// Lua 用法: obj.Type = value
func lua_Instance_Type_setter(L *lua.LState, obj *types.Instance, index int) int {
	var Type types.Type
	if value := LuaValueToType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_Instance_TypeArgs_getter 获取 Instance.TypeArgs 字段值
// Lua 用法: local value = obj.TypeArgs
func lua_Instance_TypeArgs_getter(L *lua.LState, obj *types.Instance) lua.LValue {
	var TypeArgs = TypeListToLuaValue(L, obj.TypeArgs)
	return TypeArgs
}

// lua_Instance_TypeArgs_setter 设置 Instance.TypeArgs 字段值
// Lua 用法: obj.TypeArgs = value
func lua_Instance_TypeArgs_setter(L *lua.LState, obj *types.Instance, index int) int {
	var TypeArgs *types.TypeList
	if value := LuaValueToTypeList(L, L.Get(index)); value != nil {
		TypeArgs = value
	}
	obj.TypeArgs = TypeArgs
	return 0
}

// registerInstance 注册 Instance 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInstance(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Instance](L)
	L.SetField(mt, "__metatable", lua.LString("types.Instance"))
	getter := map[string]func(L *lua.LState, obj *types.Instance) lua.LValue{
		"Type":     lua_Instance_Type_getter,
		"TypeArgs": lua_Instance_TypeArgs_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInstance)))

	setter := map[string]func(L *lua.LState, obj *types.Instance, idx int) int{
		"Type":     lua_Instance_Type_setter,
		"TypeArgs": lua_Instance_TypeArgs_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInstance)))

	// 注册构造方法
	creatorFunc := func() *types.Instance { return new(types.Instance) }
	convertFunc := InstanceToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Instance"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Instance](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Instance", tb)
}

// ============================================================
//
// # Interface - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Interface
// Lua 类型: Interface
// Metatable 名称: types.Interface
// LuaValueToInterface 将 Lua 值转换为 Go *types.Interface 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Interface: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInterface(L *lua.LState, lv lua.LValue) *types.Interface {
	return converter.LuaValueToGoGeneric[*types.Interface](L, lv)
}

// InterfaceToLuaValue 将 Go *types.Interface 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InterfaceToLuaValue(L *lua.LState, obj *types.Interface) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Interface_Complete(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.Complete()

		var lresult1 = InterfaceToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Complete'")
	return 0
}

func lua_Interface_Embedded(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Embedded(arg1)

		var lresult1 = NamedToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Embedded'")
	return 0
}

func lua_Interface_EmbeddedType(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.EmbeddedType(arg1)

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'EmbeddedType'")
	return 0
}

func lua_Interface_EmbeddedTypes(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.EmbeddedTypes()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(types.Type) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 types.Type) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = TypeToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'EmbeddedTypes'")
	return 0
}

func lua_Interface_Empty(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.Empty()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Empty'")
	return 0
}

func lua_Interface_ExplicitMethod(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ExplicitMethod(arg1)

		var lresult1 = FuncToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ExplicitMethod'")
	return 0
}

func lua_Interface_ExplicitMethods(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.ExplicitMethods()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Func) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Func) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = FuncToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'ExplicitMethods'")
	return 0
}

func lua_Interface_IsComparable(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.IsComparable()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsComparable'")
	return 0
}

func lua_Interface_IsImplicit(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.IsImplicit()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsImplicit'")
	return 0
}

func lua_Interface_IsMethodSet(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.IsMethodSet()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsMethodSet'")
	return 0
}

func lua_Interface_MarkImplicit(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		obj.MarkImplicit()

		return 0
	}
	L.ArgError(1, "does not 'MarkImplicit'")
	return 0
}

func lua_Interface_Method(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Method(arg1)

		var lresult1 = FuncToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Method'")
	return 0
}

func lua_Interface_Methods(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.Methods()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Func) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Func) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = FuncToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Methods'")
	return 0
}

func lua_Interface_NumEmbeddeds(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.NumEmbeddeds()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumEmbeddeds'")
	return 0
}

func lua_Interface_NumExplicitMethods(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.NumExplicitMethods()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumExplicitMethods'")
	return 0
}

func lua_Interface_NumMethods(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.NumMethods()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumMethods'")
	return 0
}

func lua_Interface_String(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Interface_Underlying(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerInterface 注册 Interface 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInterface(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Interface](L)
	L.SetField(mt, "__metatable", lua.LString("types.Interface"))
	getter := map[string]func(L *lua.LState, obj *types.Interface) lua.LValue{
		"Complete":     func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Complete) },
		"Embedded":     func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Embedded) },
		"EmbeddedType": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_EmbeddedType) },
		"EmbeddedTypes": func(L *lua.LState, obj *types.Interface) lua.LValue {
			return L.NewFunction(lua_Interface_EmbeddedTypes)
		},
		"Empty": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Empty) },
		"ExplicitMethod": func(L *lua.LState, obj *types.Interface) lua.LValue {
			return L.NewFunction(lua_Interface_ExplicitMethod)
		},
		"ExplicitMethods": func(L *lua.LState, obj *types.Interface) lua.LValue {
			return L.NewFunction(lua_Interface_ExplicitMethods)
		},
		"IsComparable": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_IsComparable) },
		"IsImplicit":   func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_IsImplicit) },
		"IsMethodSet":  func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_IsMethodSet) },
		"MarkImplicit": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_MarkImplicit) },
		"Method":       func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Method) },
		"Methods":      func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Methods) },
		"NumEmbeddeds": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_NumEmbeddeds) },
		"NumExplicitMethods": func(L *lua.LState, obj *types.Interface) lua.LValue {
			return L.NewFunction(lua_Interface_NumExplicitMethods)
		},
		"NumMethods": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_NumMethods) },
		"String":     func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_String) },
		"Underlying": func(L *lua.LState, obj *types.Interface) lua.LValue { return L.NewFunction(lua_Interface_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInterface)))

	setter := map[string]func(L *lua.LState, obj *types.Interface, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInterface)))

	// 注册构造方法
	creatorFunc := func() *types.Interface { return new(types.Interface) }
	convertFunc := InterfaceToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Interface"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Interface](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Interface", tb)
}

// ============================================================
//
// # Label - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Label
// Lua 类型: Label
// Metatable 名称: types.Label
// LuaValueToLabel 将 Lua 值转换为 Go *types.Label 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Label: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLabel(L *lua.LState, lv lua.LValue) *types.Label {
	return converter.LuaValueToGoGeneric[*types.Label](L, lv)
}

// LabelToLuaValue 将 Go *types.Label 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LabelToLuaValue(L *lua.LState, obj *types.Label) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Label_Exported(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Label_Id(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Label_Name(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Label_Parent(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Label_Pkg(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Label_Pos(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Label_String(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Label_Type(L *lua.LState) int {
	if obj := LuaValueToLabel(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLabel 注册 Label 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLabel(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Label](L)
	L.SetField(mt, "__metatable", lua.LString("types.Label"))
	getter := map[string]func(L *lua.LState, obj *types.Label) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Exported) },
		"Id":       func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Id) },
		"Name":     func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Name) },
		"Parent":   func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Pos) },
		"String":   func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_String) },
		"Type":     func(L *lua.LState, obj *types.Label) lua.LValue { return L.NewFunction(lua_Label_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLabel)))

	setter := map[string]func(L *lua.LState, obj *types.Label, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLabel)))

	// 注册构造方法
	creatorFunc := func() *types.Label { return new(types.Label) }
	convertFunc := LabelToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Label"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Label](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Label", tb)
}

// ============================================================
//
// # Map - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Map
// Lua 类型: Map
// Metatable 名称: types.Map
// LuaValueToMap 将 Lua 值转换为 Go *types.Map 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Map: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMap(L *lua.LState, lv lua.LValue) *types.Map {
	return converter.LuaValueToGoGeneric[*types.Map](L, lv)
}

// MapToLuaValue 将 Go *types.Map 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MapToLuaValue(L *lua.LState, obj *types.Map) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Map_Elem(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Map_Key(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {

		result1 := obj.Key()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Key'")
	return 0
}

func lua_Map_String(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Map_Underlying(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerMap 注册 Map 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMap(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Map](L)
	L.SetField(mt, "__metatable", lua.LString("types.Map"))
	getter := map[string]func(L *lua.LState, obj *types.Map) lua.LValue{
		"Elem":       func(L *lua.LState, obj *types.Map) lua.LValue { return L.NewFunction(lua_Map_Elem) },
		"Key":        func(L *lua.LState, obj *types.Map) lua.LValue { return L.NewFunction(lua_Map_Key) },
		"String":     func(L *lua.LState, obj *types.Map) lua.LValue { return L.NewFunction(lua_Map_String) },
		"Underlying": func(L *lua.LState, obj *types.Map) lua.LValue { return L.NewFunction(lua_Map_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMap)))

	setter := map[string]func(L *lua.LState, obj *types.Map, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMap)))

	// 注册构造方法
	creatorFunc := func() *types.Map { return new(types.Map) }
	convertFunc := MapToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Map"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Map](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Map", tb)
}

// ============================================================
//
// # MethodSet - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.MethodSet
// Lua 类型: MethodSet
// Metatable 名称: types.MethodSet
// LuaValueToMethodSet 将 Lua 值转换为 Go *types.MethodSet 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.MethodSet: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMethodSet(L *lua.LState, lv lua.LValue) *types.MethodSet {
	return converter.LuaValueToGoGeneric[*types.MethodSet](L, lv)
}

// MethodSetToLuaValue 将 Go *types.MethodSet 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MethodSetToLuaValue(L *lua.LState, obj *types.MethodSet) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_MethodSet_At(L *lua.LState) int {
	if obj := LuaValueToMethodSet(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.At(arg1)

		var lresult1 = SelectionToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'At'")
	return 0
}

func lua_MethodSet_Len(L *lua.LState) int {
	if obj := LuaValueToMethodSet(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_MethodSet_Lookup(L *lua.LState) int {
	if obj := LuaValueToMethodSet(L, L.Get(1)); obj != nil {
		var arg1 *types.Package
		if value := LuaValueToPackage(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.Lookup(arg1, arg2)

		var lresult1 = SelectionToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Lookup'")
	return 0
}

func lua_MethodSet_Methods(L *lua.LState) int {
	if obj := LuaValueToMethodSet(L, L.Get(1)); obj != nil {

		result1 := obj.Methods()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Selection) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Selection) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = SelectionToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Methods'")
	return 0
}

func lua_MethodSet_String(L *lua.LState) int {
	if obj := LuaValueToMethodSet(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerMethodSet 注册 MethodSet 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMethodSet(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.MethodSet](L)
	L.SetField(mt, "__metatable", lua.LString("types.MethodSet"))
	getter := map[string]func(L *lua.LState, obj *types.MethodSet) lua.LValue{
		"At":      func(L *lua.LState, obj *types.MethodSet) lua.LValue { return L.NewFunction(lua_MethodSet_At) },
		"Len":     func(L *lua.LState, obj *types.MethodSet) lua.LValue { return L.NewFunction(lua_MethodSet_Len) },
		"Lookup":  func(L *lua.LState, obj *types.MethodSet) lua.LValue { return L.NewFunction(lua_MethodSet_Lookup) },
		"Methods": func(L *lua.LState, obj *types.MethodSet) lua.LValue { return L.NewFunction(lua_MethodSet_Methods) },
		"String":  func(L *lua.LState, obj *types.MethodSet) lua.LValue { return L.NewFunction(lua_MethodSet_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMethodSet)))

	setter := map[string]func(L *lua.LState, obj *types.MethodSet, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMethodSet)))

	// 注册构造方法
	creatorFunc := func() *types.MethodSet { return new(types.MethodSet) }
	convertFunc := MethodSetToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MethodSet"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.MethodSet](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MethodSet", tb)
}

// ============================================================
//
// # Named - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Named
// Lua 类型: Named
// Metatable 名称: types.Named
// LuaValueToNamed 将 Lua 值转换为 Go *types.Named 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Named: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNamed(L *lua.LState, lv lua.LValue) *types.Named {
	return converter.LuaValueToGoGeneric[*types.Named](L, lv)
}

// NamedToLuaValue 将 Go *types.Named 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NamedToLuaValue(L *lua.LState, obj *types.Named) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Named_AddMethod(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {
		var arg1 *types.Func
		if value := LuaValueToFunc(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.AddMethod(arg1)

		return 0
	}
	L.ArgError(1, "does not 'AddMethod'")
	return 0
}

func lua_Named_Method(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Method(arg1)

		var lresult1 = FuncToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Method'")
	return 0
}

func lua_Named_Methods(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.Methods()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Func) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Func) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = FuncToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Methods'")
	return 0
}

func lua_Named_NumMethods(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.NumMethods()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumMethods'")
	return 0
}

func lua_Named_Obj(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.Obj()

		var lresult1 = TypeNameToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Obj'")
	return 0
}

func lua_Named_Origin(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.Origin()

		var lresult1 = NamedToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Origin'")
	return 0
}

func lua_Named_SetTypeParams(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {
		var arg1 = []*types.TypeParam{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *types.TypeParam
				if value := LuaValueToTypeParam(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg1 = append(arg1, gv)
			}
		}

		obj.SetTypeParams(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetTypeParams'")
	return 0
}

func lua_Named_SetUnderlying(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.SetUnderlying(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetUnderlying'")
	return 0
}

func lua_Named_String(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Named_TypeArgs(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.TypeArgs()

		var lresult1 = TypeListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeArgs'")
	return 0
}

func lua_Named_TypeParams(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.TypeParams()

		var lresult1 = TypeParamListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeParams'")
	return 0
}

func lua_Named_Underlying(L *lua.LState) int {
	if obj := LuaValueToNamed(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerNamed 注册 Named 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNamed(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Named](L)
	L.SetField(mt, "__metatable", lua.LString("types.Named"))
	getter := map[string]func(L *lua.LState, obj *types.Named) lua.LValue{
		"AddMethod":     func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_AddMethod) },
		"Method":        func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_Method) },
		"Methods":       func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_Methods) },
		"NumMethods":    func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_NumMethods) },
		"Obj":           func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_Obj) },
		"Origin":        func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_Origin) },
		"SetTypeParams": func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_SetTypeParams) },
		"SetUnderlying": func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_SetUnderlying) },
		"String":        func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_String) },
		"TypeArgs":      func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_TypeArgs) },
		"TypeParams":    func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_TypeParams) },
		"Underlying":    func(L *lua.LState, obj *types.Named) lua.LValue { return L.NewFunction(lua_Named_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToNamed)))

	setter := map[string]func(L *lua.LState, obj *types.Named, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToNamed)))

	// 注册构造方法
	creatorFunc := func() *types.Named { return new(types.Named) }
	convertFunc := NamedToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Named"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Named](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Named", tb)
}

// ============================================================
//
// # Nil - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Nil
// Lua 类型: Nil
// Metatable 名称: types.Nil
// LuaValueToNil 将 Lua 值转换为 Go *types.Nil 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Nil: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNil(L *lua.LState, lv lua.LValue) *types.Nil {
	return converter.LuaValueToGoGeneric[*types.Nil](L, lv)
}

// NilToLuaValue 将 Go *types.Nil 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NilToLuaValue(L *lua.LState, obj *types.Nil) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Nil_Exported(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Nil_Id(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Nil_Name(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Nil_Parent(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Nil_Pkg(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Nil_Pos(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Nil_String(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Nil_Type(L *lua.LState) int {
	if obj := LuaValueToNil(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerNil 注册 Nil 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNil(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Nil](L)
	L.SetField(mt, "__metatable", lua.LString("types.Nil"))
	getter := map[string]func(L *lua.LState, obj *types.Nil) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Exported) },
		"Id":       func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Id) },
		"Name":     func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Name) },
		"Parent":   func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Pos) },
		"String":   func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_String) },
		"Type":     func(L *lua.LState, obj *types.Nil) lua.LValue { return L.NewFunction(lua_Nil_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToNil)))

	setter := map[string]func(L *lua.LState, obj *types.Nil, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToNil)))

	// 注册构造方法
	creatorFunc := func() *types.Nil { return new(types.Nil) }
	convertFunc := NilToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Nil"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Nil](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Nil", tb)
}

// ============================================================
//
// # Object - Lua 类型绑定
//
// ============================================================

// Go 类型: types.Object
// Lua 类型: Object
// Metatable 名称: types.Object
// LuaValueToObject 将 Lua 值转换为 Go types.Object 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - types.Object: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToObject(L *lua.LState, lv lua.LValue) types.Object {
	return converter.LuaValueToGoGeneric[types.Object](L, lv)
}

// ObjectToLuaValue 将 Go types.Object 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ObjectToLuaValue(L *lua.LState, obj types.Object) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Object_Exported(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Object_Id(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Object_Name(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Object_Parent(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Object_Pkg(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Object_Pos(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Object_String(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Object_Type(L *lua.LState) int {
	if obj := LuaValueToObject(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerObject 注册 Object 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerObject(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[types.Object](L)
	L.SetField(mt, "__metatable", lua.LString("types.Object"))
	getter := map[string]func(L *lua.LState, obj types.Object) lua.LValue{
		"Exported": func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Exported) },
		"Id":       func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Id) },
		"Name":     func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Name) },
		"Parent":   func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Parent) },
		"Pkg":      func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Pkg) },
		"Pos":      func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Pos) },
		"String":   func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_String) },
		"Type":     func(L *lua.LState, obj types.Object) lua.LValue { return L.NewFunction(lua_Object_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToObject)))

	setter := map[string]func(L *lua.LState, obj types.Object, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToObject)))

	// 注册构造方法
	creatorFunc := func() types.Object { return nil }
	convertFunc := ObjectToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Object"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[types.Object](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Object", tb)
}

// ============================================================
//
// # Package - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Package
// Lua 类型: Package
// Metatable 名称: types.Package
// LuaValueToPackage 将 Lua 值转换为 Go *types.Package 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Package: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPackage(L *lua.LState, lv lua.LValue) *types.Package {
	return converter.LuaValueToGoGeneric[*types.Package](L, lv)
}

// PackageToLuaValue 将 Go *types.Package 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PackageToLuaValue(L *lua.LState, obj *types.Package) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Package_Complete(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Complete()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Complete'")
	return 0
}

func lua_Package_GoVersion(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.GoVersion()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GoVersion'")
	return 0
}

func lua_Package_Imports(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Imports()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = PackageToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Imports'")
	return 0
}

func lua_Package_MarkComplete(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		obj.MarkComplete()

		return 0
	}
	L.ArgError(1, "does not 'MarkComplete'")
	return 0
}

func lua_Package_Name(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Package_Path(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Path()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Path'")
	return 0
}

func lua_Package_Scope(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Scope()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Scope'")
	return 0
}

func lua_Package_SetImports(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {
		var arg1 = []*types.Package{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *types.Package
				if value := LuaValueToPackage(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg1 = append(arg1, gv)
			}
		}

		obj.SetImports(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetImports'")
	return 0
}

func lua_Package_SetName(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.SetName(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetName'")
	return 0
}

func lua_Package_String(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerPackage 注册 Package 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPackage(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Package](L)
	L.SetField(mt, "__metatable", lua.LString("types.Package"))
	getter := map[string]func(L *lua.LState, obj *types.Package) lua.LValue{
		"Complete":     func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_Complete) },
		"GoVersion":    func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_GoVersion) },
		"Imports":      func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_Imports) },
		"MarkComplete": func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_MarkComplete) },
		"Name":         func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_Name) },
		"Path":         func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_Path) },
		"Scope":        func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_Scope) },
		"SetImports":   func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_SetImports) },
		"SetName":      func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_SetName) },
		"String":       func(L *lua.LState, obj *types.Package) lua.LValue { return L.NewFunction(lua_Package_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPackage)))

	setter := map[string]func(L *lua.LState, obj *types.Package, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPackage)))

	// 注册构造方法
	creatorFunc := func() *types.Package { return new(types.Package) }
	convertFunc := PackageToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Package"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Package](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Package", tb)
}

// ============================================================
//
// # PkgName - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.PkgName
// Lua 类型: PkgName
// Metatable 名称: types.PkgName
// LuaValueToPkgName 将 Lua 值转换为 Go *types.PkgName 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.PkgName: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPkgName(L *lua.LState, lv lua.LValue) *types.PkgName {
	return converter.LuaValueToGoGeneric[*types.PkgName](L, lv)
}

// PkgNameToLuaValue 将 Go *types.PkgName 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PkgNameToLuaValue(L *lua.LState, obj *types.PkgName) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_PkgName_Exported(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_PkgName_Id(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_PkgName_Imported(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Imported()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Imported'")
	return 0
}

func lua_PkgName_Name(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_PkgName_Parent(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_PkgName_Pkg(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_PkgName_Pos(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_PkgName_String(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_PkgName_Type(L *lua.LState) int {
	if obj := LuaValueToPkgName(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerPkgName 注册 PkgName 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPkgName(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.PkgName](L)
	L.SetField(mt, "__metatable", lua.LString("types.PkgName"))
	getter := map[string]func(L *lua.LState, obj *types.PkgName) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Exported) },
		"Id":       func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Id) },
		"Imported": func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Imported) },
		"Name":     func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Name) },
		"Parent":   func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Pos) },
		"String":   func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_String) },
		"Type":     func(L *lua.LState, obj *types.PkgName) lua.LValue { return L.NewFunction(lua_PkgName_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPkgName)))

	setter := map[string]func(L *lua.LState, obj *types.PkgName, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPkgName)))

	// 注册构造方法
	creatorFunc := func() *types.PkgName { return new(types.PkgName) }
	convertFunc := PkgNameToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PkgName"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.PkgName](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PkgName", tb)
}

// ============================================================
//
// # Pointer - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Pointer
// Lua 类型: Pointer
// Metatable 名称: types.Pointer
// LuaValueToPointer 将 Lua 值转换为 Go *types.Pointer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Pointer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPointer(L *lua.LState, lv lua.LValue) *types.Pointer {
	return converter.LuaValueToGoGeneric[*types.Pointer](L, lv)
}

// PointerToLuaValue 将 Go *types.Pointer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PointerToLuaValue(L *lua.LState, obj *types.Pointer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Pointer_Elem(L *lua.LState) int {
	if obj := LuaValueToPointer(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Pointer_String(L *lua.LState) int {
	if obj := LuaValueToPointer(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Pointer_Underlying(L *lua.LState) int {
	if obj := LuaValueToPointer(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerPointer 注册 Pointer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPointer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Pointer](L)
	L.SetField(mt, "__metatable", lua.LString("types.Pointer"))
	getter := map[string]func(L *lua.LState, obj *types.Pointer) lua.LValue{
		"Elem":       func(L *lua.LState, obj *types.Pointer) lua.LValue { return L.NewFunction(lua_Pointer_Elem) },
		"String":     func(L *lua.LState, obj *types.Pointer) lua.LValue { return L.NewFunction(lua_Pointer_String) },
		"Underlying": func(L *lua.LState, obj *types.Pointer) lua.LValue { return L.NewFunction(lua_Pointer_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPointer)))

	setter := map[string]func(L *lua.LState, obj *types.Pointer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPointer)))

	// 注册构造方法
	creatorFunc := func() *types.Pointer { return new(types.Pointer) }
	convertFunc := PointerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Pointer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Pointer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Pointer", tb)
}

// ============================================================
//
// # Scope - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Scope
// Lua 类型: Scope
// Metatable 名称: types.Scope
// LuaValueToScope 将 Lua 值转换为 Go *types.Scope 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Scope: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToScope(L *lua.LState, lv lua.LValue) *types.Scope {
	return converter.LuaValueToGoGeneric[*types.Scope](L, lv)
}

// ScopeToLuaValue 将 Go *types.Scope 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ScopeToLuaValue(L *lua.LState, obj *types.Scope) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Scope_Child(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Child(arg1)

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Child'")
	return 0
}

func lua_Scope_Children(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.Children()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Scope) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Scope) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = ScopeToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Children'")
	return 0
}

func lua_Scope_Contains(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Contains(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Contains'")
	return 0
}

func lua_Scope_End(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Scope_Innermost(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Innermost(arg1)

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Innermost'")
	return 0
}

func lua_Scope_Insert(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 types.Object
		if value := LuaValueToObject(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Insert(arg1)

		var lresult1 = ObjectToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Insert'")
	return 0
}

func lua_Scope_Len(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Scope_Lookup(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Lookup(arg1)

		var lresult1 = ObjectToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Lookup'")
	return 0
}

func lua_Scope_LookupParent(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (token.Pos)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.LookupParent(arg1, arg2)

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = ObjectToLuaValue(L, result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupParent'")
	return 0
}

func lua_Scope_Names(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.Names()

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
	L.ArgError(1, "does not 'Names'")
	return 0
}

func lua_Scope_NumChildren(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.NumChildren()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumChildren'")
	return 0
}

func lua_Scope_Parent(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Scope_Pos(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Scope_String(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Scope_WriteTo(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (bool)(lua.LVAsBool(L.Get(4)))

		obj.WriteTo(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerScope 注册 Scope 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerScope(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Scope](L)
	L.SetField(mt, "__metatable", lua.LString("types.Scope"))
	getter := map[string]func(L *lua.LState, obj *types.Scope) lua.LValue{
		"Child":        func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Child) },
		"Children":     func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Children) },
		"Contains":     func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Contains) },
		"End":          func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_End) },
		"Innermost":    func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Innermost) },
		"Insert":       func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Insert) },
		"Len":          func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Len) },
		"Lookup":       func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Lookup) },
		"LookupParent": func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_LookupParent) },
		"Names":        func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Names) },
		"NumChildren":  func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_NumChildren) },
		"Parent":       func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Parent) },
		"Pos":          func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_Pos) },
		"String":       func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_String) },
		"WriteTo":      func(L *lua.LState, obj *types.Scope) lua.LValue { return L.NewFunction(lua_Scope_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToScope)))

	setter := map[string]func(L *lua.LState, obj *types.Scope, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToScope)))

	// 注册构造方法
	creatorFunc := func() *types.Scope { return new(types.Scope) }
	convertFunc := ScopeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Scope"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Scope](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Scope", tb)
}

// ============================================================
//
// # Selection - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Selection
// Lua 类型: Selection
// Metatable 名称: types.Selection
// LuaValueToSelection 将 Lua 值转换为 Go *types.Selection 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Selection: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelection(L *lua.LState, lv lua.LValue) *types.Selection {
	return converter.LuaValueToGoGeneric[*types.Selection](L, lv)
}

// SelectionToLuaValue 将 Go *types.Selection 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectionToLuaValue(L *lua.LState, obj *types.Selection) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Selection_Index(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Index()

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
	L.ArgError(1, "does not 'Index'")
	return 0
}

func lua_Selection_Indirect(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Indirect()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Indirect'")
	return 0
}

func lua_Selection_Kind(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Kind()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Kind'")
	return 0
}

func lua_Selection_Obj(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Obj()

		var lresult1 = ObjectToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Obj'")
	return 0
}

func lua_Selection_Recv(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Recv()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Recv'")
	return 0
}

func lua_Selection_String(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Selection_Type(L *lua.LState) int {
	if obj := LuaValueToSelection(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerSelection 注册 Selection 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelection(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Selection](L)
	L.SetField(mt, "__metatable", lua.LString("types.Selection"))
	getter := map[string]func(L *lua.LState, obj *types.Selection) lua.LValue{
		"Index":    func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Index) },
		"Indirect": func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Indirect) },
		"Kind":     func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Kind) },
		"Obj":      func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Obj) },
		"Recv":     func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Recv) },
		"String":   func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_String) },
		"Type":     func(L *lua.LState, obj *types.Selection) lua.LValue { return L.NewFunction(lua_Selection_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelection)))

	setter := map[string]func(L *lua.LState, obj *types.Selection, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelection)))

	// 注册构造方法
	creatorFunc := func() *types.Selection { return new(types.Selection) }
	convertFunc := SelectionToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Selection"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Selection](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Selection", tb)
}

// ============================================================
//
// # SelectionKind - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.SelectionKind
// Lua 类型: SelectionKind
// Metatable 名称: types.SelectionKind
// LuaValueToSelectionKind 将 Lua 值转换为 Go *types.SelectionKind 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.SelectionKind: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelectionKind(L *lua.LState, lv lua.LValue) *types.SelectionKind {
	return converter.LuaValueToGoGeneric[*types.SelectionKind](L, lv)
}

// SelectionKindToLuaValue 将 Go *types.SelectionKind 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectionKindToLuaValue(L *lua.LState, obj *types.SelectionKind) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerSelectionKind 注册 SelectionKind 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectionKind(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.SelectionKind](L)
	L.SetField(mt, "__metatable", lua.LString("types.SelectionKind"))
	getter := map[string]func(L *lua.LState, obj *types.SelectionKind) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelectionKind)))

	setter := map[string]func(L *lua.LState, obj *types.SelectionKind, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelectionKind)))

	// 注册构造方法
	creatorFunc := func() *types.SelectionKind { return new(types.SelectionKind) }
	convertFunc := SelectionKindToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectionKind"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.SelectionKind](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SelectionKind", tb)
}

// ============================================================
//
// # Signature - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Signature
// Lua 类型: Signature
// Metatable 名称: types.Signature
// LuaValueToSignature 将 Lua 值转换为 Go *types.Signature 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Signature: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSignature(L *lua.LState, lv lua.LValue) *types.Signature {
	return converter.LuaValueToGoGeneric[*types.Signature](L, lv)
}

// SignatureToLuaValue 将 Go *types.Signature 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SignatureToLuaValue(L *lua.LState, obj *types.Signature) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Signature_Params(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.Params()

		var lresult1 = TupleToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Params'")
	return 0
}

func lua_Signature_Recv(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.Recv()

		var lresult1 = VarToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Recv'")
	return 0
}

func lua_Signature_RecvTypeParams(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.RecvTypeParams()

		var lresult1 = TypeParamListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RecvTypeParams'")
	return 0
}

func lua_Signature_Results(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.Results()

		var lresult1 = TupleToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Results'")
	return 0
}

func lua_Signature_String(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Signature_TypeParams(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.TypeParams()

		var lresult1 = TypeParamListToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TypeParams'")
	return 0
}

func lua_Signature_Underlying(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

func lua_Signature_Variadic(L *lua.LState) int {
	if obj := LuaValueToSignature(L, L.Get(1)); obj != nil {

		result1 := obj.Variadic()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Variadic'")
	return 0
}

// registerSignature 注册 Signature 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSignature(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Signature](L)
	L.SetField(mt, "__metatable", lua.LString("types.Signature"))
	getter := map[string]func(L *lua.LState, obj *types.Signature) lua.LValue{
		"Params": func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_Params) },
		"Recv":   func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_Recv) },
		"RecvTypeParams": func(L *lua.LState, obj *types.Signature) lua.LValue {
			return L.NewFunction(lua_Signature_RecvTypeParams)
		},
		"Results":    func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_Results) },
		"String":     func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_String) },
		"TypeParams": func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_TypeParams) },
		"Underlying": func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_Underlying) },
		"Variadic":   func(L *lua.LState, obj *types.Signature) lua.LValue { return L.NewFunction(lua_Signature_Variadic) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSignature)))

	setter := map[string]func(L *lua.LState, obj *types.Signature, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSignature)))

	// 注册构造方法
	creatorFunc := func() *types.Signature { return new(types.Signature) }
	convertFunc := SignatureToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Signature"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Signature](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Signature", tb)
}

// ============================================================
//
// # Sizes - Lua 类型绑定
//
// ============================================================

// Go 类型: types.Sizes
// Lua 类型: Sizes
// Metatable 名称: types.Sizes
// LuaValueToSizes 将 Lua 值转换为 Go types.Sizes 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - types.Sizes: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSizes(L *lua.LState, lv lua.LValue) types.Sizes {
	return converter.LuaValueToGoGeneric[types.Sizes](L, lv)
}

// SizesToLuaValue 将 Go types.Sizes 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SizesToLuaValue(L *lua.LState, obj types.Sizes) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Sizes_Alignof(L *lua.LState) int {
	if obj := LuaValueToSizes(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Alignof(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Alignof'")
	return 0
}

func lua_Sizes_Offsetsof(L *lua.LState) int {
	if obj := LuaValueToSizes(L, L.Get(1)); obj != nil {
		var arg1 = []*types.Var{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *types.Var
				if value := LuaValueToVar(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Offsetsof(arg1)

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
	L.ArgError(1, "does not 'Offsetsof'")
	return 0
}

func lua_Sizes_Sizeof(L *lua.LState) int {
	if obj := LuaValueToSizes(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Sizeof(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sizeof'")
	return 0
}

// registerSizes 注册 Sizes 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSizes(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[types.Sizes](L)
	L.SetField(mt, "__metatable", lua.LString("types.Sizes"))
	getter := map[string]func(L *lua.LState, obj types.Sizes) lua.LValue{
		"Alignof":   func(L *lua.LState, obj types.Sizes) lua.LValue { return L.NewFunction(lua_Sizes_Alignof) },
		"Offsetsof": func(L *lua.LState, obj types.Sizes) lua.LValue { return L.NewFunction(lua_Sizes_Offsetsof) },
		"Sizeof":    func(L *lua.LState, obj types.Sizes) lua.LValue { return L.NewFunction(lua_Sizes_Sizeof) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSizes)))

	setter := map[string]func(L *lua.LState, obj types.Sizes, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSizes)))

	// 注册构造方法
	creatorFunc := func() types.Sizes { return nil }
	convertFunc := SizesToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Sizes"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[types.Sizes](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Sizes", tb)
}

// ============================================================
//
// # Slice - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Slice
// Lua 类型: Slice
// Metatable 名称: types.Slice
// LuaValueToSlice 将 Lua 值转换为 Go *types.Slice 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Slice: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSlice(L *lua.LState, lv lua.LValue) *types.Slice {
	return converter.LuaValueToGoGeneric[*types.Slice](L, lv)
}

// SliceToLuaValue 将 Go *types.Slice 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SliceToLuaValue(L *lua.LState, obj *types.Slice) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Slice_Elem(L *lua.LState) int {
	if obj := LuaValueToSlice(L, L.Get(1)); obj != nil {

		result1 := obj.Elem()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Elem'")
	return 0
}

func lua_Slice_String(L *lua.LState) int {
	if obj := LuaValueToSlice(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Slice_Underlying(L *lua.LState) int {
	if obj := LuaValueToSlice(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerSlice 注册 Slice 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSlice(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Slice](L)
	L.SetField(mt, "__metatable", lua.LString("types.Slice"))
	getter := map[string]func(L *lua.LState, obj *types.Slice) lua.LValue{
		"Elem":       func(L *lua.LState, obj *types.Slice) lua.LValue { return L.NewFunction(lua_Slice_Elem) },
		"String":     func(L *lua.LState, obj *types.Slice) lua.LValue { return L.NewFunction(lua_Slice_String) },
		"Underlying": func(L *lua.LState, obj *types.Slice) lua.LValue { return L.NewFunction(lua_Slice_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSlice)))

	setter := map[string]func(L *lua.LState, obj *types.Slice, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSlice)))

	// 注册构造方法
	creatorFunc := func() *types.Slice { return new(types.Slice) }
	convertFunc := SliceToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Slice"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Slice](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Slice", tb)
}

// ============================================================
//
// # StdSizes - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.StdSizes
// Lua 类型: StdSizes
// Metatable 名称: types.StdSizes
// LuaValueToStdSizes 将 Lua 值转换为 Go *types.StdSizes 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.StdSizes: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStdSizes(L *lua.LState, lv lua.LValue) *types.StdSizes {
	return converter.LuaValueToGoGeneric[*types.StdSizes](L, lv)
}

// StdSizesToLuaValue 将 Go *types.StdSizes 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StdSizesToLuaValue(L *lua.LState, obj *types.StdSizes) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_StdSizes_MaxAlign_getter 获取 StdSizes.MaxAlign 字段值
// Lua 用法: local value = obj.MaxAlign
func lua_StdSizes_MaxAlign_getter(L *lua.LState, obj *types.StdSizes) lua.LValue {
	var MaxAlign = lua.LNumber(obj.MaxAlign)
	return MaxAlign
}

// lua_StdSizes_MaxAlign_setter 设置 StdSizes.MaxAlign 字段值
// Lua 用法: obj.MaxAlign = value
func lua_StdSizes_MaxAlign_setter(L *lua.LState, obj *types.StdSizes, index int) int {
	var MaxAlign = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.MaxAlign = MaxAlign
	return 0
}

// lua_StdSizes_WordSize_getter 获取 StdSizes.WordSize 字段值
// Lua 用法: local value = obj.WordSize
func lua_StdSizes_WordSize_getter(L *lua.LState, obj *types.StdSizes) lua.LValue {
	var WordSize = lua.LNumber(obj.WordSize)
	return WordSize
}

// lua_StdSizes_WordSize_setter 设置 StdSizes.WordSize 字段值
// Lua 用法: obj.WordSize = value
func lua_StdSizes_WordSize_setter(L *lua.LState, obj *types.StdSizes, index int) int {
	var WordSize = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.WordSize = WordSize
	return 0
}

func lua_StdSizes_Alignof(L *lua.LState) int {
	if obj := LuaValueToStdSizes(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Alignof(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Alignof'")
	return 0
}

func lua_StdSizes_Offsetsof(L *lua.LState) int {
	if obj := LuaValueToStdSizes(L, L.Get(1)); obj != nil {
		var arg1 = []*types.Var{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *types.Var
				if value := LuaValueToVar(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Offsetsof(arg1)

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
	L.ArgError(1, "does not 'Offsetsof'")
	return 0
}

func lua_StdSizes_Sizeof(L *lua.LState) int {
	if obj := LuaValueToStdSizes(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Sizeof(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sizeof'")
	return 0
}

// registerStdSizes 注册 StdSizes 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStdSizes(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.StdSizes](L)
	L.SetField(mt, "__metatable", lua.LString("types.StdSizes"))
	getter := map[string]func(L *lua.LState, obj *types.StdSizes) lua.LValue{
		"MaxAlign":  lua_StdSizes_MaxAlign_getter,
		"WordSize":  lua_StdSizes_WordSize_getter,
		"Alignof":   func(L *lua.LState, obj *types.StdSizes) lua.LValue { return L.NewFunction(lua_StdSizes_Alignof) },
		"Offsetsof": func(L *lua.LState, obj *types.StdSizes) lua.LValue { return L.NewFunction(lua_StdSizes_Offsetsof) },
		"Sizeof":    func(L *lua.LState, obj *types.StdSizes) lua.LValue { return L.NewFunction(lua_StdSizes_Sizeof) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStdSizes)))

	setter := map[string]func(L *lua.LState, obj *types.StdSizes, idx int) int{
		"MaxAlign": lua_StdSizes_MaxAlign_setter,
		"WordSize": lua_StdSizes_WordSize_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStdSizes)))

	// 注册构造方法
	creatorFunc := func() *types.StdSizes { return new(types.StdSizes) }
	convertFunc := StdSizesToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StdSizes"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.StdSizes](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StdSizes", tb)
}

// ============================================================
//
// # Struct - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Struct
// Lua 类型: Struct
// Metatable 名称: types.Struct
// LuaValueToStruct 将 Lua 值转换为 Go *types.Struct 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Struct: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStruct(L *lua.LState, lv lua.LValue) *types.Struct {
	return converter.LuaValueToGoGeneric[*types.Struct](L, lv)
}

// StructToLuaValue 将 Go *types.Struct 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructToLuaValue(L *lua.LState, obj *types.Struct) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Struct_Field(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Field(arg1)

		var lresult1 = VarToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Field'")
	return 0
}

func lua_Struct_Fields(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {

		result1 := obj.Fields()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Var) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Var) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = VarToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Fields'")
	return 0
}

func lua_Struct_NumFields(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {

		result1 := obj.NumFields()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumFields'")
	return 0
}

func lua_Struct_String(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Struct_Tag(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Tag(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Tag'")
	return 0
}

func lua_Struct_Underlying(L *lua.LState) int {
	if obj := LuaValueToStruct(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerStruct 注册 Struct 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStruct(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Struct](L)
	L.SetField(mt, "__metatable", lua.LString("types.Struct"))
	getter := map[string]func(L *lua.LState, obj *types.Struct) lua.LValue{
		"Field":      func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_Field) },
		"Fields":     func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_Fields) },
		"NumFields":  func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_NumFields) },
		"String":     func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_String) },
		"Tag":        func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_Tag) },
		"Underlying": func(L *lua.LState, obj *types.Struct) lua.LValue { return L.NewFunction(lua_Struct_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStruct)))

	setter := map[string]func(L *lua.LState, obj *types.Struct, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStruct)))

	// 注册构造方法
	creatorFunc := func() *types.Struct { return new(types.Struct) }
	convertFunc := StructToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Struct"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Struct](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Struct", tb)
}

// ============================================================
//
// # Term - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Term
// Lua 类型: Term
// Metatable 名称: types.Term
// LuaValueToTerm 将 Lua 值转换为 Go *types.Term 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Term: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTerm(L *lua.LState, lv lua.LValue) *types.Term {
	return converter.LuaValueToGoGeneric[*types.Term](L, lv)
}

// TermToLuaValue 将 Go *types.Term 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TermToLuaValue(L *lua.LState, obj *types.Term) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Term_String(L *lua.LState) int {
	if obj := LuaValueToTerm(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Term_Tilde(L *lua.LState) int {
	if obj := LuaValueToTerm(L, L.Get(1)); obj != nil {

		result1 := obj.Tilde()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Tilde'")
	return 0
}

func lua_Term_Type(L *lua.LState) int {
	if obj := LuaValueToTerm(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerTerm 注册 Term 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTerm(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Term](L)
	L.SetField(mt, "__metatable", lua.LString("types.Term"))
	getter := map[string]func(L *lua.LState, obj *types.Term) lua.LValue{
		"String": func(L *lua.LState, obj *types.Term) lua.LValue { return L.NewFunction(lua_Term_String) },
		"Tilde":  func(L *lua.LState, obj *types.Term) lua.LValue { return L.NewFunction(lua_Term_Tilde) },
		"Type":   func(L *lua.LState, obj *types.Term) lua.LValue { return L.NewFunction(lua_Term_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTerm)))

	setter := map[string]func(L *lua.LState, obj *types.Term, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTerm)))

	// 注册构造方法
	creatorFunc := func() *types.Term { return new(types.Term) }
	convertFunc := TermToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Term"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Term](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Term", tb)
}

// ============================================================
//
// # Tuple - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Tuple
// Lua 类型: Tuple
// Metatable 名称: types.Tuple
// LuaValueToTuple 将 Lua 值转换为 Go *types.Tuple 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Tuple: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTuple(L *lua.LState, lv lua.LValue) *types.Tuple {
	return converter.LuaValueToGoGeneric[*types.Tuple](L, lv)
}

// TupleToLuaValue 将 Go *types.Tuple 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TupleToLuaValue(L *lua.LState, obj *types.Tuple) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Tuple_At(L *lua.LState) int {
	if obj := LuaValueToTuple(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.At(arg1)

		var lresult1 = VarToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'At'")
	return 0
}

func lua_Tuple_Len(L *lua.LState) int {
	if obj := LuaValueToTuple(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Tuple_String(L *lua.LState) int {
	if obj := LuaValueToTuple(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Tuple_Underlying(L *lua.LState) int {
	if obj := LuaValueToTuple(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

func lua_Tuple_Variables(L *lua.LState) int {
	if obj := LuaValueToTuple(L, L.Get(1)); obj != nil {

		result1 := obj.Variables()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Var) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Var) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = VarToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Variables'")
	return 0
}

// registerTuple 注册 Tuple 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTuple(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Tuple](L)
	L.SetField(mt, "__metatable", lua.LString("types.Tuple"))
	getter := map[string]func(L *lua.LState, obj *types.Tuple) lua.LValue{
		"At":         func(L *lua.LState, obj *types.Tuple) lua.LValue { return L.NewFunction(lua_Tuple_At) },
		"Len":        func(L *lua.LState, obj *types.Tuple) lua.LValue { return L.NewFunction(lua_Tuple_Len) },
		"String":     func(L *lua.LState, obj *types.Tuple) lua.LValue { return L.NewFunction(lua_Tuple_String) },
		"Underlying": func(L *lua.LState, obj *types.Tuple) lua.LValue { return L.NewFunction(lua_Tuple_Underlying) },
		"Variables":  func(L *lua.LState, obj *types.Tuple) lua.LValue { return L.NewFunction(lua_Tuple_Variables) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTuple)))

	setter := map[string]func(L *lua.LState, obj *types.Tuple, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTuple)))

	// 注册构造方法
	creatorFunc := func() *types.Tuple { return new(types.Tuple) }
	convertFunc := TupleToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Tuple"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Tuple](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Tuple", tb)
}

// ============================================================
//
// # Type - Lua 类型绑定
//
// ============================================================

// Go 类型: types.Type
// Lua 类型: Type
// Metatable 名称: types.Type
// LuaValueToType 将 Lua 值转换为 Go types.Type 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - types.Type: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToType(L *lua.LState, lv lua.LValue) types.Type {
	return converter.LuaValueToGoGeneric[types.Type](L, lv)
}

// TypeToLuaValue 将 Go types.Type 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeToLuaValue(L *lua.LState, obj types.Type) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

func lua_Type_Underlying(L *lua.LState) int {
	if obj := LuaValueToType(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerType 注册 Type 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[types.Type](L)
	L.SetField(mt, "__metatable", lua.LString("types.Type"))
	getter := map[string]func(L *lua.LState, obj types.Type) lua.LValue{
		"String":     func(L *lua.LState, obj types.Type) lua.LValue { return L.NewFunction(lua_Type_String) },
		"Underlying": func(L *lua.LState, obj types.Type) lua.LValue { return L.NewFunction(lua_Type_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToType)))

	setter := map[string]func(L *lua.LState, obj types.Type, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToType)))

	// 注册构造方法
	creatorFunc := func() types.Type { return nil }
	convertFunc := TypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Type"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[types.Type](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Type", tb)
}

// ============================================================
//
// # TypeAndValue - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.TypeAndValue
// Lua 类型: TypeAndValue
// Metatable 名称: types.TypeAndValue
// LuaValueToTypeAndValue 将 Lua 值转换为 Go *types.TypeAndValue 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.TypeAndValue: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeAndValue(L *lua.LState, lv lua.LValue) *types.TypeAndValue {
	return converter.LuaValueToGoGeneric[*types.TypeAndValue](L, lv)
}

// TypeAndValueToLuaValue 将 Go *types.TypeAndValue 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeAndValueToLuaValue(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TypeAndValue_Type_getter 获取 TypeAndValue.Type 字段值
// Lua 用法: local value = obj.Type
func lua_TypeAndValue_Type_getter(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
	var Type = TypeToLuaValue(L, obj.Type)
	return Type
}

// lua_TypeAndValue_Type_setter 设置 TypeAndValue.Type 字段值
// Lua 用法: obj.Type = value
func lua_TypeAndValue_Type_setter(L *lua.LState, obj *types.TypeAndValue, index int) int {
	var Type types.Type
	if value := LuaValueToType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_TypeAndValue_Value_getter 获取 TypeAndValue.Value 字段值
// Lua 用法: local value = obj.Value
func lua_TypeAndValue_Value_getter(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
	var Value = converter.GoGenericToLuaValue(L, obj.Value)
	return Value
}

// lua_TypeAndValue_Value_setter 设置 TypeAndValue.Value 字段值
// Lua 用法: obj.Value = value
func lua_TypeAndValue_Value_setter(L *lua.LState, obj *types.TypeAndValue, index int) int {
	var Value = converter.LuaValueToGoGeneric[constant.Value](L, L.Get(index))
	obj.Value = Value
	return 0
}

func lua_TypeAndValue_Addressable(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.Addressable()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addressable'")
	return 0
}

func lua_TypeAndValue_Assignable(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.Assignable()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Assignable'")
	return 0
}

func lua_TypeAndValue_HasOk(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.HasOk()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'HasOk'")
	return 0
}

func lua_TypeAndValue_IsBuiltin(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsBuiltin()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsBuiltin'")
	return 0
}

func lua_TypeAndValue_IsNil(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsNil()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsNil'")
	return 0
}

func lua_TypeAndValue_IsType(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsType()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsType'")
	return 0
}

func lua_TypeAndValue_IsValue(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsValue()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValue'")
	return 0
}

func lua_TypeAndValue_IsVoid(L *lua.LState) int {
	if obj := LuaValueToTypeAndValue(L, L.Get(1)); obj != nil {

		result1 := obj.IsVoid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsVoid'")
	return 0
}

// registerTypeAndValue 注册 TypeAndValue 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeAndValue(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.TypeAndValue](L)
	L.SetField(mt, "__metatable", lua.LString("types.TypeAndValue"))
	getter := map[string]func(L *lua.LState, obj *types.TypeAndValue) lua.LValue{
		"Type":  lua_TypeAndValue_Type_getter,
		"Value": lua_TypeAndValue_Value_getter,
		"Addressable": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
			return L.NewFunction(lua_TypeAndValue_Addressable)
		},
		"Assignable": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
			return L.NewFunction(lua_TypeAndValue_Assignable)
		},
		"HasOk": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue { return L.NewFunction(lua_TypeAndValue_HasOk) },
		"IsBuiltin": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
			return L.NewFunction(lua_TypeAndValue_IsBuiltin)
		},
		"IsNil":  func(L *lua.LState, obj *types.TypeAndValue) lua.LValue { return L.NewFunction(lua_TypeAndValue_IsNil) },
		"IsType": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue { return L.NewFunction(lua_TypeAndValue_IsType) },
		"IsValue": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue {
			return L.NewFunction(lua_TypeAndValue_IsValue)
		},
		"IsVoid": func(L *lua.LState, obj *types.TypeAndValue) lua.LValue { return L.NewFunction(lua_TypeAndValue_IsVoid) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeAndValue)))

	setter := map[string]func(L *lua.LState, obj *types.TypeAndValue, idx int) int{
		"Type":  lua_TypeAndValue_Type_setter,
		"Value": lua_TypeAndValue_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeAndValue)))

	// 注册构造方法
	creatorFunc := func() *types.TypeAndValue { return new(types.TypeAndValue) }
	convertFunc := TypeAndValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeAndValue"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.TypeAndValue](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeAndValue", tb)
}

// ============================================================
//
// # TypeList - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.TypeList
// Lua 类型: TypeList
// Metatable 名称: types.TypeList
// LuaValueToTypeList 将 Lua 值转换为 Go *types.TypeList 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.TypeList: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeList(L *lua.LState, lv lua.LValue) *types.TypeList {
	return converter.LuaValueToGoGeneric[*types.TypeList](L, lv)
}

// TypeListToLuaValue 将 Go *types.TypeList 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeListToLuaValue(L *lua.LState, obj *types.TypeList) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TypeList_At(L *lua.LState) int {
	if obj := LuaValueToTypeList(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.At(arg1)

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'At'")
	return 0
}

func lua_TypeList_Len(L *lua.LState) int {
	if obj := LuaValueToTypeList(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_TypeList_Types(L *lua.LState) int {
	if obj := LuaValueToTypeList(L, L.Get(1)); obj != nil {

		result1 := obj.Types()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(types.Type) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 types.Type) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = TypeToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Types'")
	return 0
}

// registerTypeList 注册 TypeList 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeList(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.TypeList](L)
	L.SetField(mt, "__metatable", lua.LString("types.TypeList"))
	getter := map[string]func(L *lua.LState, obj *types.TypeList) lua.LValue{
		"At":    func(L *lua.LState, obj *types.TypeList) lua.LValue { return L.NewFunction(lua_TypeList_At) },
		"Len":   func(L *lua.LState, obj *types.TypeList) lua.LValue { return L.NewFunction(lua_TypeList_Len) },
		"Types": func(L *lua.LState, obj *types.TypeList) lua.LValue { return L.NewFunction(lua_TypeList_Types) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeList)))

	setter := map[string]func(L *lua.LState, obj *types.TypeList, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeList)))

	// 注册构造方法
	creatorFunc := func() *types.TypeList { return new(types.TypeList) }
	convertFunc := TypeListToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeList"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.TypeList](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeList", tb)
}

// ============================================================
//
// # TypeName - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.TypeName
// Lua 类型: TypeName
// Metatable 名称: types.TypeName
// LuaValueToTypeName 将 Lua 值转换为 Go *types.TypeName 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.TypeName: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeName(L *lua.LState, lv lua.LValue) *types.TypeName {
	return converter.LuaValueToGoGeneric[*types.TypeName](L, lv)
}

// TypeNameToLuaValue 将 Go *types.TypeName 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeNameToLuaValue(L *lua.LState, obj *types.TypeName) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TypeName_Exported(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_TypeName_Id(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_TypeName_IsAlias(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.IsAlias()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsAlias'")
	return 0
}

func lua_TypeName_Name(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_TypeName_Parent(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_TypeName_Pkg(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_TypeName_Pos(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_TypeName_String(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_TypeName_Type(L *lua.LState) int {
	if obj := LuaValueToTypeName(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerTypeName 注册 TypeName 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeName(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.TypeName](L)
	L.SetField(mt, "__metatable", lua.LString("types.TypeName"))
	getter := map[string]func(L *lua.LState, obj *types.TypeName) lua.LValue{
		"Exported": func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Exported) },
		"Id":       func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Id) },
		"IsAlias":  func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_IsAlias) },
		"Name":     func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Name) },
		"Parent":   func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Parent) },
		"Pkg":      func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Pkg) },
		"Pos":      func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Pos) },
		"String":   func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_String) },
		"Type":     func(L *lua.LState, obj *types.TypeName) lua.LValue { return L.NewFunction(lua_TypeName_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeName)))

	setter := map[string]func(L *lua.LState, obj *types.TypeName, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeName)))

	// 注册构造方法
	creatorFunc := func() *types.TypeName { return new(types.TypeName) }
	convertFunc := TypeNameToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeName"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.TypeName](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeName", tb)
}

// ============================================================
//
// # TypeParam - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.TypeParam
// Lua 类型: TypeParam
// Metatable 名称: types.TypeParam
// LuaValueToTypeParam 将 Lua 值转换为 Go *types.TypeParam 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.TypeParam: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeParam(L *lua.LState, lv lua.LValue) *types.TypeParam {
	return converter.LuaValueToGoGeneric[*types.TypeParam](L, lv)
}

// TypeParamToLuaValue 将 Go *types.TypeParam 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeParamToLuaValue(L *lua.LState, obj *types.TypeParam) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TypeParam_Constraint(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {

		result1 := obj.Constraint()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Constraint'")
	return 0
}

func lua_TypeParam_Index(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {

		result1 := obj.Index()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Index'")
	return 0
}

func lua_TypeParam_Obj(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {

		result1 := obj.Obj()

		var lresult1 = TypeNameToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Obj'")
	return 0
}

func lua_TypeParam_SetConstraint(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {
		var arg1 types.Type
		if value := LuaValueToType(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.SetConstraint(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetConstraint'")
	return 0
}

func lua_TypeParam_String(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_TypeParam_Underlying(L *lua.LState) int {
	if obj := LuaValueToTypeParam(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerTypeParam 注册 TypeParam 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeParam(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.TypeParam](L)
	L.SetField(mt, "__metatable", lua.LString("types.TypeParam"))
	getter := map[string]func(L *lua.LState, obj *types.TypeParam) lua.LValue{
		"Constraint": func(L *lua.LState, obj *types.TypeParam) lua.LValue { return L.NewFunction(lua_TypeParam_Constraint) },
		"Index":      func(L *lua.LState, obj *types.TypeParam) lua.LValue { return L.NewFunction(lua_TypeParam_Index) },
		"Obj":        func(L *lua.LState, obj *types.TypeParam) lua.LValue { return L.NewFunction(lua_TypeParam_Obj) },
		"SetConstraint": func(L *lua.LState, obj *types.TypeParam) lua.LValue {
			return L.NewFunction(lua_TypeParam_SetConstraint)
		},
		"String":     func(L *lua.LState, obj *types.TypeParam) lua.LValue { return L.NewFunction(lua_TypeParam_String) },
		"Underlying": func(L *lua.LState, obj *types.TypeParam) lua.LValue { return L.NewFunction(lua_TypeParam_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeParam)))

	setter := map[string]func(L *lua.LState, obj *types.TypeParam, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeParam)))

	// 注册构造方法
	creatorFunc := func() *types.TypeParam { return new(types.TypeParam) }
	convertFunc := TypeParamToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeParam"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.TypeParam](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeParam", tb)
}

// ============================================================
//
// # TypeParamList - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.TypeParamList
// Lua 类型: TypeParamList
// Metatable 名称: types.TypeParamList
// LuaValueToTypeParamList 将 Lua 值转换为 Go *types.TypeParamList 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.TypeParamList: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeParamList(L *lua.LState, lv lua.LValue) *types.TypeParamList {
	return converter.LuaValueToGoGeneric[*types.TypeParamList](L, lv)
}

// TypeParamListToLuaValue 将 Go *types.TypeParamList 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeParamListToLuaValue(L *lua.LState, obj *types.TypeParamList) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TypeParamList_At(L *lua.LState) int {
	if obj := LuaValueToTypeParamList(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.At(arg1)

		var lresult1 = TypeParamToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'At'")
	return 0
}

func lua_TypeParamList_Len(L *lua.LState) int {
	if obj := LuaValueToTypeParamList(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_TypeParamList_TypeParams(L *lua.LState) int {
	if obj := LuaValueToTypeParamList(L, L.Get(1)); obj != nil {

		result1 := obj.TypeParams()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.TypeParam) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.TypeParam) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = TypeParamToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'TypeParams'")
	return 0
}

// registerTypeParamList 注册 TypeParamList 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeParamList(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.TypeParamList](L)
	L.SetField(mt, "__metatable", lua.LString("types.TypeParamList"))
	getter := map[string]func(L *lua.LState, obj *types.TypeParamList) lua.LValue{
		"At":  func(L *lua.LState, obj *types.TypeParamList) lua.LValue { return L.NewFunction(lua_TypeParamList_At) },
		"Len": func(L *lua.LState, obj *types.TypeParamList) lua.LValue { return L.NewFunction(lua_TypeParamList_Len) },
		"TypeParams": func(L *lua.LState, obj *types.TypeParamList) lua.LValue {
			return L.NewFunction(lua_TypeParamList_TypeParams)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeParamList)))

	setter := map[string]func(L *lua.LState, obj *types.TypeParamList, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeParamList)))

	// 注册构造方法
	creatorFunc := func() *types.TypeParamList { return new(types.TypeParamList) }
	convertFunc := TypeParamListToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeParamList"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.TypeParamList](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeParamList", tb)
}

// ============================================================
//
// # Union - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Union
// Lua 类型: Union
// Metatable 名称: types.Union
// LuaValueToUnion 将 Lua 值转换为 Go *types.Union 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Union: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnion(L *lua.LState, lv lua.LValue) *types.Union {
	return converter.LuaValueToGoGeneric[*types.Union](L, lv)
}

// UnionToLuaValue 将 Go *types.Union 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnionToLuaValue(L *lua.LState, obj *types.Union) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Union_Len(L *lua.LState) int {
	if obj := LuaValueToUnion(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Union_String(L *lua.LState) int {
	if obj := LuaValueToUnion(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Union_Term(L *lua.LState) int {
	if obj := LuaValueToUnion(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Term(arg1)

		var lresult1 = TermToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Term'")
	return 0
}

func lua_Union_Terms(L *lua.LState) int {
	if obj := LuaValueToUnion(L, L.Get(1)); obj != nil {

		result1 := obj.Terms()

		var lresult1 = L.NewFunction(func(L *lua.LState) int {
			var arg1 func(*types.Term) bool
			if value, ok := (L.Get(1)).(*lua.LFunction); ok {
				isAsync := converter.IsAsyncFunction(value)
				arg1 = func(a1 *types.Term) bool {
					L, value := L, value
					if isAsync {
						main, thread := L, converter.GetLState(L)
						threadFn := converter.NewFunction(L, value)
						defer converter.PutLState(main, thread)
						L, value = thread, threadFn
					}
					luaArgs := []lua.LValue{}
					var arg1 = TermToLuaValue(L, a1)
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
	L.ArgError(1, "does not 'Terms'")
	return 0
}

func lua_Union_Underlying(L *lua.LState) int {
	if obj := LuaValueToUnion(L, L.Get(1)); obj != nil {

		result1 := obj.Underlying()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Underlying'")
	return 0
}

// registerUnion 注册 Union 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnion(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Union](L)
	L.SetField(mt, "__metatable", lua.LString("types.Union"))
	getter := map[string]func(L *lua.LState, obj *types.Union) lua.LValue{
		"Len":        func(L *lua.LState, obj *types.Union) lua.LValue { return L.NewFunction(lua_Union_Len) },
		"String":     func(L *lua.LState, obj *types.Union) lua.LValue { return L.NewFunction(lua_Union_String) },
		"Term":       func(L *lua.LState, obj *types.Union) lua.LValue { return L.NewFunction(lua_Union_Term) },
		"Terms":      func(L *lua.LState, obj *types.Union) lua.LValue { return L.NewFunction(lua_Union_Terms) },
		"Underlying": func(L *lua.LState, obj *types.Union) lua.LValue { return L.NewFunction(lua_Union_Underlying) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnion)))

	setter := map[string]func(L *lua.LState, obj *types.Union, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnion)))

	// 注册构造方法
	creatorFunc := func() *types.Union { return new(types.Union) }
	convertFunc := UnionToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Union"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Union](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Union", tb)
}

// ============================================================
//
// # Var - Lua 类型绑定
//
// ============================================================

// Go 类型: *types.Var
// Lua 类型: Var
// Metatable 名称: types.Var
// LuaValueToVar 将 Lua 值转换为 Go *types.Var 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *types.Var: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToVar(L *lua.LState, lv lua.LValue) *types.Var {
	return converter.LuaValueToGoGeneric[*types.Var](L, lv)
}

// VarToLuaValue 将 Go *types.Var 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func VarToLuaValue(L *lua.LState, obj *types.Var) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Var_Anonymous(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Anonymous()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Anonymous'")
	return 0
}

func lua_Var_Embedded(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Embedded()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Embedded'")
	return 0
}

func lua_Var_Exported(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Exported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Exported'")
	return 0
}

func lua_Var_Id(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Id()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Id'")
	return 0
}

func lua_Var_IsField(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.IsField()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsField'")
	return 0
}

func lua_Var_Name(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Var_Origin(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Origin()

		var lresult1 = VarToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Origin'")
	return 0
}

func lua_Var_Parent(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Parent()

		var lresult1 = ScopeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parent'")
	return 0
}

func lua_Var_Pkg(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Pkg()

		var lresult1 = PackageToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pkg'")
	return 0
}

func lua_Var_Pos(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Var_String(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Var_Type(L *lua.LState) int {
	if obj := LuaValueToVar(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = TypeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerVar 注册 Var 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerVar(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*types.Var](L)
	L.SetField(mt, "__metatable", lua.LString("types.Var"))
	getter := map[string]func(L *lua.LState, obj *types.Var) lua.LValue{
		"Anonymous": func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Anonymous) },
		"Embedded":  func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Embedded) },
		"Exported":  func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Exported) },
		"Id":        func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Id) },
		"IsField":   func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_IsField) },
		"Name":      func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Name) },
		"Origin":    func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Origin) },
		"Parent":    func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Parent) },
		"Pkg":       func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Pkg) },
		"Pos":       func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Pos) },
		"String":    func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_String) },
		"Type":      func(L *lua.LState, obj *types.Var) lua.LValue { return L.NewFunction(lua_Var_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToVar)))

	setter := map[string]func(L *lua.LState, obj *types.Var, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToVar)))

	// 注册构造方法
	creatorFunc := func() *types.Var { return new(types.Var) }
	convertFunc := VarToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Var"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*types.Var](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Var", tb)
}

func lua_AssertableTo(L *lua.LState) int {
	var arg1 *types.Interface
	if value := LuaValueToInterface(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.AssertableTo(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_AssignableTo(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.AssignableTo(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_CheckExpr(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (token.Pos)(lua.LVAsNumber(L.Get(3)))
	var arg4 = converter.LuaValueToGoGeneric[ast.Expr](L, L.Get(4))
	var arg5 *types.Info
	if value := LuaValueToInfo(L, L.Get(5)); value != nil {
		arg5 = value
	}

	result1 := types.CheckExpr(arg1, arg2, arg3, arg4, arg5)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Comparable(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.Comparable(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ConvertibleTo(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.ConvertibleTo(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_DefPredeclaredTestFuncs(L *lua.LState) int {

	types.DefPredeclaredTestFuncs()

	return 0
}

func lua_Default(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.Default(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Eval(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (token.Pos)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	result1, result2 := types.Eval(arg1, arg2, arg3, arg4)

	var lresult1 = TypeAndValueToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ExprString(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[ast.Expr](L, L.Get(1))

	result1 := types.ExprString(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Id(L *lua.LState) int {
	var arg1 *types.Package
	if value := LuaValueToPackage(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := types.Id(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Identical(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.Identical(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IdenticalIgnoreTags(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.IdenticalIgnoreTags(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Implements(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *types.Interface
	if value := LuaValueToInterface(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.Implements(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Instantiate(L *lua.LState) int {
	var arg1 *types.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = []types.Type{}
	if tb, ok := (L.Get(3)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv types.Type
			if value := LuaValueToType(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg3 = append(arg3, gv)
		}
	}
	var arg4 = (bool)(lua.LVAsBool(L.Get(4)))

	result1, result2 := types.Instantiate(arg1, arg2, arg3, arg4)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_IsInterface(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.IsInterface(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_LookupFieldOrMethod(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (bool)(lua.LVAsBool(L.Get(2)))
	var arg3 *types.Package
	if value := LuaValueToPackage(L, L.Get(3)); value != nil {
		arg3 = value
	}
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	result1, result2, result3 := types.LookupFieldOrMethod(arg1, arg2, arg3, arg4)

	var lresult1 = ObjectToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewTable()
	if len(result2) > 0 {
		for _, gv := range result2 {
			var lresult2_item = lua.LNumber(gv)
			lresult2.Append(lresult2_item)
		}
	}
	L.Push(lresult2)
	var lresult3 = lua.LBool(result3)
	L.Push(lresult3)
	return 3
}

func lua_MissingMethod(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *types.Interface
	if value := LuaValueToInterface(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (bool)(lua.LVAsBool(L.Get(3)))

	result1, result2 := types.MissingMethod(arg1, arg2, arg3)

	var lresult1 = FuncToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewAlias(L *lua.LState) int {
	var arg1 *types.TypeName
	if value := LuaValueToTypeName(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.NewAlias(arg1, arg2)

	var lresult1 = AliasToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewArray(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := types.NewArray(arg1, arg2)

	var lresult1 = ArrayToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewChan(L *lua.LState) int {
	var arg1 = (types.ChanDir)(lua.LVAsNumber(L.Get(1)))
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.NewChan(arg1, arg2)

	var lresult1 = ChanToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewChecker(L *lua.LState) int {
	var arg1 *types.Config
	if value := LuaValueToConfig(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(2))
	var arg3 *types.Package
	if value := LuaValueToPackage(L, L.Get(3)); value != nil {
		arg3 = value
	}
	var arg4 *types.Info
	if value := LuaValueToInfo(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewChecker(arg1, arg2, arg3, arg4)

	var lresult1 = CheckerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewConst(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 types.Type
	if value := LuaValueToType(L, L.Get(4)); value != nil {
		arg4 = value
	}
	var arg5 = converter.LuaValueToGoGeneric[constant.Value](L, L.Get(5))

	result1 := types.NewConst(arg1, arg2, arg3, arg4, arg5)

	var lresult1 = ConstToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewContext(L *lua.LState) int {

	result1 := types.NewContext()

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewField(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 types.Type
	if value := LuaValueToType(L, L.Get(4)); value != nil {
		arg4 = value
	}
	var arg5 = (bool)(lua.LVAsBool(L.Get(5)))

	result1 := types.NewField(arg1, arg2, arg3, arg4, arg5)

	var lresult1 = VarToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewFunc(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 *types.Signature
	if value := LuaValueToSignature(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewFunc(arg1, arg2, arg3, arg4)

	var lresult1 = FuncToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewInterface(L *lua.LState) int {
	var arg1 = []*types.Func{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Func
			if value := LuaValueToFunc(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = []*types.Named{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Named
			if value := LuaValueToNamed(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg2 = append(arg2, gv)
		}
	}

	result1 := types.NewInterface(arg1, arg2)

	var lresult1 = InterfaceToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewInterfaceType(L *lua.LState) int {
	var arg1 = []*types.Func{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Func
			if value := LuaValueToFunc(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = []types.Type{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv types.Type
			if value := LuaValueToType(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg2 = append(arg2, gv)
		}
	}

	result1 := types.NewInterfaceType(arg1, arg2)

	var lresult1 = InterfaceToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewLabel(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := types.NewLabel(arg1, arg2, arg3)

	var lresult1 = LabelToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewMap(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.NewMap(arg1, arg2)

	var lresult1 = MapToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewMethodSet(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.NewMethodSet(arg1)

	var lresult1 = MethodSetToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewNamed(L *lua.LState) int {
	var arg1 *types.TypeName
	if value := LuaValueToTypeName(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = []*types.Func{}
	if tb, ok := (L.Get(3)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Func
			if value := LuaValueToFunc(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg3 = append(arg3, gv)
		}
	}

	result1 := types.NewNamed(arg1, arg2, arg3)

	var lresult1 = NamedToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewPackage(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := types.NewPackage(arg1, arg2)

	var lresult1 = PackageToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewParam(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 types.Type
	if value := LuaValueToType(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewParam(arg1, arg2, arg3, arg4)

	var lresult1 = VarToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewPkgName(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 *types.Package
	if value := LuaValueToPackage(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewPkgName(arg1, arg2, arg3, arg4)

	var lresult1 = PkgNameToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewPointer(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.NewPointer(arg1)

	var lresult1 = PointerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewScope(L *lua.LState) int {
	var arg1 *types.Scope
	if value := LuaValueToScope(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (token.Pos)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (token.Pos)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	result1 := types.NewScope(arg1, arg2, arg3, arg4)

	var lresult1 = ScopeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewSignature(L *lua.LState) int {
	var arg1 *types.Var
	if value := LuaValueToVar(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *types.Tuple
	if value := LuaValueToTuple(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *types.Tuple
	if value := LuaValueToTuple(L, L.Get(3)); value != nil {
		arg3 = value
	}
	var arg4 = (bool)(lua.LVAsBool(L.Get(4)))

	result1 := types.NewSignature(arg1, arg2, arg3, arg4)

	var lresult1 = SignatureToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewSignatureType(L *lua.LState) int {
	var arg1 *types.Var
	if value := LuaValueToVar(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = []*types.TypeParam{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.TypeParam
			if value := LuaValueToTypeParam(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg2 = append(arg2, gv)
		}
	}
	var arg3 = []*types.TypeParam{}
	if tb, ok := (L.Get(3)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.TypeParam
			if value := LuaValueToTypeParam(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg3 = append(arg3, gv)
		}
	}
	var arg4 *types.Tuple
	if value := LuaValueToTuple(L, L.Get(4)); value != nil {
		arg4 = value
	}
	var arg5 *types.Tuple
	if value := LuaValueToTuple(L, L.Get(5)); value != nil {
		arg5 = value
	}
	var arg6 = (bool)(lua.LVAsBool(L.Get(6)))

	result1 := types.NewSignatureType(arg1, arg2, arg3, arg4, arg5, arg6)

	var lresult1 = SignatureToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewSlice(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.NewSlice(arg1)

	var lresult1 = SliceToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewStruct(L *lua.LState) int {
	var arg1 = []*types.Var{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Var
			if value := LuaValueToVar(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = []string{}
	if tb, ok := (L.Get(2)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			arg2 = append(arg2, gv)
		}
	}

	result1 := types.NewStruct(arg1, arg2)

	var lresult1 = StructToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewTerm(L *lua.LState) int {
	var arg1 = (bool)(lua.LVAsBool(L.Get(1)))
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.NewTerm(arg1, arg2)

	var lresult1 = TermToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewTuple(L *lua.LState) int {
	var arg1 = []*types.Var{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv *types.Var
		if value := LuaValueToVar(L, L.Get(i)); value != nil {
			gv = value
		}
		arg1 = append(arg1, gv)
	}

	result1 := types.NewTuple(arg1...)

	var lresult1 = TupleToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewTypeName(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 types.Type
	if value := LuaValueToType(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewTypeName(arg1, arg2, arg3, arg4)

	var lresult1 = TypeNameToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewTypeParam(L *lua.LState) int {
	var arg1 *types.TypeName
	if value := LuaValueToTypeName(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.NewTypeParam(arg1, arg2)

	var lresult1 = TypeParamToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewUnion(L *lua.LState) int {
	var arg1 = []*types.Term{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Term
			if value := LuaValueToTerm(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}

	result1 := types.NewUnion(arg1)

	var lresult1 = UnionToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewVar(L *lua.LState) int {
	var arg1 = (token.Pos)(lua.LVAsNumber(L.Get(1)))
	var arg2 *types.Package
	if value := LuaValueToPackage(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 types.Type
	if value := LuaValueToType(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := types.NewVar(arg1, arg2, arg3, arg4)

	var lresult1 = VarToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ObjectString(L *lua.LState) int {
	var arg1 types.Object
	if value := LuaValueToObject(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Qualifier
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 *types.Package) string {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = PackageToLuaValue(L, a1)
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

	result1 := types.ObjectString(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_RelativeTo(L *lua.LState) int {
	var arg1 *types.Package
	if value := LuaValueToPackage(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.RelativeTo(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 *types.Package
		if value := LuaValueToPackage(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1 := result1(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(lresult1)
	return 1
}

func lua_Satisfies(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *types.Interface
	if value := LuaValueToInterface(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := types.Satisfies(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_SelectionString(L *lua.LState) int {
	var arg1 *types.Selection
	if value := LuaValueToSelection(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Qualifier
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 *types.Package) string {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = PackageToLuaValue(L, a1)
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

	result1 := types.SelectionString(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_SizesFor(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := types.SizesFor(arg1, arg2)

	var lresult1 = SizesToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_TypeString(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 types.Qualifier
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 *types.Package) string {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = PackageToLuaValue(L, a1)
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

	result1 := types.TypeString(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Unalias(L *lua.LState) int {
	var arg1 types.Type
	if value := LuaValueToType(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := types.Unalias(arg1)

	var lresult1 = TypeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_WriteExpr(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 = converter.LuaValueToGoGeneric[ast.Expr](L, L.Get(2))

	types.WriteExpr(arg1, arg2)

	return 0
}

func lua_WriteSignature(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 *types.Signature
	if value := LuaValueToSignature(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 types.Qualifier
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 *types.Package) string {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = PackageToLuaValue(L, a1)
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

	types.WriteSignature(arg1, arg2, arg3)

	return 0
}

func lua_WriteType(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bytes.Buffer](L, L.Get(1))
	var arg2 types.Type
	if value := LuaValueToType(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 types.Qualifier
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 *types.Package) string {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = PackageToLuaValue(L, a1)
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

	types.WriteType(arg1, arg2, arg3)

	return 0
}

// lua_Typ_getter 获取 Typ 字段值
// Lua 用法: local value = obj.Typ
func lua_Typ_getter(L *lua.LState) lua.LValue {
	var Typ = L.NewTable()
	if len(types.Typ) > 0 {
		for _, gv := range types.Typ {
			var Typ_item = BasicToLuaValue(L, gv)
			Typ.Append(Typ_item)
		}
	}
	return Typ
}

// lua_Typ_setter 设置 Typ 字段值
// Lua 用法: obj.Typ = value
func lua_Typ_setter(L *lua.LState, index int) int {
	var Typ = []*types.Basic{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *types.Basic
			if value := LuaValueToBasic(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Typ = append(Typ, gv)
		}
	}
	types.Typ = Typ
	return 0
}

// lua_Universe_getter 获取 Universe 字段值
// Lua 用法: local value = obj.Universe
func lua_Universe_getter(L *lua.LState) lua.LValue {
	var Universe = ScopeToLuaValue(L, types.Universe)
	return Universe
}

// lua_Universe_setter 设置 Universe 字段值
// Lua 用法: obj.Universe = value
func lua_Universe_setter(L *lua.LState, index int) int {
	var Universe *types.Scope
	if value := LuaValueToScope(L, L.Get(index)); value != nil {
		Universe = value
	}
	types.Universe = Universe
	return 0
}

// lua_Unsafe_getter 获取 Unsafe 字段值
// Lua 用法: local value = obj.Unsafe
func lua_Unsafe_getter(L *lua.LState) lua.LValue {
	var Unsafe = PackageToLuaValue(L, types.Unsafe)
	return Unsafe
}

// lua_Unsafe_setter 设置 Unsafe 字段值
// Lua 用法: obj.Unsafe = value
func lua_Unsafe_setter(L *lua.LState, index int) int {
	var Unsafe *types.Package
	if value := LuaValueToPackage(L, L.Get(index)); value != nil {
		Unsafe = value
	}
	types.Unsafe = Unsafe
	return 0
}

// lua_Bool_getter 获取常量 Bool 的值
// Lua 用法: local value = mypkg.Bool
// 注意: 常量只读，无 setter
func lua_Bool_getter(L *lua.LState) lua.LValue {
	var Bool = lua.LNumber(types.Bool)
	return Bool
}

// lua_Byte_getter 获取常量 Byte 的值
// Lua 用法: local value = mypkg.Byte
// 注意: 常量只读，无 setter
func lua_Byte_getter(L *lua.LState) lua.LValue {
	var Byte = lua.LNumber(types.Byte)
	return Byte
}

// lua_Complex128_getter 获取常量 Complex128 的值
// Lua 用法: local value = mypkg.Complex128
// 注意: 常量只读，无 setter
func lua_Complex128_getter(L *lua.LState) lua.LValue {
	var Complex128 = lua.LNumber(types.Complex128)
	return Complex128
}

// lua_Complex64_getter 获取常量 Complex64 的值
// Lua 用法: local value = mypkg.Complex64
// 注意: 常量只读，无 setter
func lua_Complex64_getter(L *lua.LState) lua.LValue {
	var Complex64 = lua.LNumber(types.Complex64)
	return Complex64
}

// lua_FieldVal_getter 获取常量 FieldVal 的值
// Lua 用法: local value = mypkg.FieldVal
// 注意: 常量只读，无 setter
func lua_FieldVal_getter(L *lua.LState) lua.LValue {
	var FieldVal = lua.LNumber(types.FieldVal)
	return FieldVal
}

// lua_Float32_getter 获取常量 Float32 的值
// Lua 用法: local value = mypkg.Float32
// 注意: 常量只读，无 setter
func lua_Float32_getter(L *lua.LState) lua.LValue {
	var Float32 = lua.LNumber(types.Float32)
	return Float32
}

// lua_Float64_getter 获取常量 Float64 的值
// Lua 用法: local value = mypkg.Float64
// 注意: 常量只读，无 setter
func lua_Float64_getter(L *lua.LState) lua.LValue {
	var Float64 = lua.LNumber(types.Float64)
	return Float64
}

// lua_Int_getter 获取常量 Int 的值
// Lua 用法: local value = mypkg.Int
// 注意: 常量只读，无 setter
func lua_Int_getter(L *lua.LState) lua.LValue {
	var Int = lua.LNumber(types.Int)
	return Int
}

// lua_Int16_getter 获取常量 Int16 的值
// Lua 用法: local value = mypkg.Int16
// 注意: 常量只读，无 setter
func lua_Int16_getter(L *lua.LState) lua.LValue {
	var Int16 = lua.LNumber(types.Int16)
	return Int16
}

// lua_Int32_getter 获取常量 Int32 的值
// Lua 用法: local value = mypkg.Int32
// 注意: 常量只读，无 setter
func lua_Int32_getter(L *lua.LState) lua.LValue {
	var Int32 = lua.LNumber(types.Int32)
	return Int32
}

// lua_Int64_getter 获取常量 Int64 的值
// Lua 用法: local value = mypkg.Int64
// 注意: 常量只读，无 setter
func lua_Int64_getter(L *lua.LState) lua.LValue {
	var Int64 = lua.LNumber(types.Int64)
	return Int64
}

// lua_Int8_getter 获取常量 Int8 的值
// Lua 用法: local value = mypkg.Int8
// 注意: 常量只读，无 setter
func lua_Int8_getter(L *lua.LState) lua.LValue {
	var Int8 = lua.LNumber(types.Int8)
	return Int8
}

// lua_Invalid_getter 获取常量 Invalid 的值
// Lua 用法: local value = mypkg.Invalid
// 注意: 常量只读，无 setter
func lua_Invalid_getter(L *lua.LState) lua.LValue {
	var Invalid = lua.LNumber(types.Invalid)
	return Invalid
}

// lua_IsBoolean_getter 获取常量 IsBoolean 的值
// Lua 用法: local value = mypkg.IsBoolean
// 注意: 常量只读，无 setter
func lua_IsBoolean_getter(L *lua.LState) lua.LValue {
	var IsBoolean = lua.LNumber(types.IsBoolean)
	return IsBoolean
}

// lua_IsComplex_getter 获取常量 IsComplex 的值
// Lua 用法: local value = mypkg.IsComplex
// 注意: 常量只读，无 setter
func lua_IsComplex_getter(L *lua.LState) lua.LValue {
	var IsComplex = lua.LNumber(types.IsComplex)
	return IsComplex
}

// lua_IsConstType_getter 获取常量 IsConstType 的值
// Lua 用法: local value = mypkg.IsConstType
// 注意: 常量只读，无 setter
func lua_IsConstType_getter(L *lua.LState) lua.LValue {
	var IsConstType = lua.LNumber(types.IsConstType)
	return IsConstType
}

// lua_IsFloat_getter 获取常量 IsFloat 的值
// Lua 用法: local value = mypkg.IsFloat
// 注意: 常量只读，无 setter
func lua_IsFloat_getter(L *lua.LState) lua.LValue {
	var IsFloat = lua.LNumber(types.IsFloat)
	return IsFloat
}

// lua_IsInteger_getter 获取常量 IsInteger 的值
// Lua 用法: local value = mypkg.IsInteger
// 注意: 常量只读，无 setter
func lua_IsInteger_getter(L *lua.LState) lua.LValue {
	var IsInteger = lua.LNumber(types.IsInteger)
	return IsInteger
}

// lua_IsNumeric_getter 获取常量 IsNumeric 的值
// Lua 用法: local value = mypkg.IsNumeric
// 注意: 常量只读，无 setter
func lua_IsNumeric_getter(L *lua.LState) lua.LValue {
	var IsNumeric = lua.LNumber(types.IsNumeric)
	return IsNumeric
}

// lua_IsOrdered_getter 获取常量 IsOrdered 的值
// Lua 用法: local value = mypkg.IsOrdered
// 注意: 常量只读，无 setter
func lua_IsOrdered_getter(L *lua.LState) lua.LValue {
	var IsOrdered = lua.LNumber(types.IsOrdered)
	return IsOrdered
}

// lua_IsString_getter 获取常量 IsString 的值
// Lua 用法: local value = mypkg.IsString
// 注意: 常量只读，无 setter
func lua_IsString_getter(L *lua.LState) lua.LValue {
	var IsString = lua.LNumber(types.IsString)
	return IsString
}

// lua_IsUnsigned_getter 获取常量 IsUnsigned 的值
// Lua 用法: local value = mypkg.IsUnsigned
// 注意: 常量只读，无 setter
func lua_IsUnsigned_getter(L *lua.LState) lua.LValue {
	var IsUnsigned = lua.LNumber(types.IsUnsigned)
	return IsUnsigned
}

// lua_IsUntyped_getter 获取常量 IsUntyped 的值
// Lua 用法: local value = mypkg.IsUntyped
// 注意: 常量只读，无 setter
func lua_IsUntyped_getter(L *lua.LState) lua.LValue {
	var IsUntyped = lua.LNumber(types.IsUntyped)
	return IsUntyped
}

// lua_MethodExpr_getter 获取常量 MethodExpr 的值
// Lua 用法: local value = mypkg.MethodExpr
// 注意: 常量只读，无 setter
func lua_MethodExpr_getter(L *lua.LState) lua.LValue {
	var MethodExpr = lua.LNumber(types.MethodExpr)
	return MethodExpr
}

// lua_MethodVal_getter 获取常量 MethodVal 的值
// Lua 用法: local value = mypkg.MethodVal
// 注意: 常量只读，无 setter
func lua_MethodVal_getter(L *lua.LState) lua.LValue {
	var MethodVal = lua.LNumber(types.MethodVal)
	return MethodVal
}

// lua_RecvOnly_getter 获取常量 RecvOnly 的值
// Lua 用法: local value = mypkg.RecvOnly
// 注意: 常量只读，无 setter
func lua_RecvOnly_getter(L *lua.LState) lua.LValue {
	var RecvOnly = lua.LNumber(types.RecvOnly)
	return RecvOnly
}

// lua_Rune_getter 获取常量 Rune 的值
// Lua 用法: local value = mypkg.Rune
// 注意: 常量只读，无 setter
func lua_Rune_getter(L *lua.LState) lua.LValue {
	var Rune = lua.LNumber(types.Rune)
	return Rune
}

// lua_SendOnly_getter 获取常量 SendOnly 的值
// Lua 用法: local value = mypkg.SendOnly
// 注意: 常量只读，无 setter
func lua_SendOnly_getter(L *lua.LState) lua.LValue {
	var SendOnly = lua.LNumber(types.SendOnly)
	return SendOnly
}

// lua_SendRecv_getter 获取常量 SendRecv 的值
// Lua 用法: local value = mypkg.SendRecv
// 注意: 常量只读，无 setter
func lua_SendRecv_getter(L *lua.LState) lua.LValue {
	var SendRecv = lua.LNumber(types.SendRecv)
	return SendRecv
}

// lua_String_getter 获取常量 String 的值
// Lua 用法: local value = mypkg.String
// 注意: 常量只读，无 setter
func lua_String_getter(L *lua.LState) lua.LValue {
	var String = lua.LNumber(types.String)
	return String
}

// lua_Uint_getter 获取常量 Uint 的值
// Lua 用法: local value = mypkg.Uint
// 注意: 常量只读，无 setter
func lua_Uint_getter(L *lua.LState) lua.LValue {
	var Uint = lua.LNumber(types.Uint)
	return Uint
}

// lua_Uint16_getter 获取常量 Uint16 的值
// Lua 用法: local value = mypkg.Uint16
// 注意: 常量只读，无 setter
func lua_Uint16_getter(L *lua.LState) lua.LValue {
	var Uint16 = lua.LNumber(types.Uint16)
	return Uint16
}

// lua_Uint32_getter 获取常量 Uint32 的值
// Lua 用法: local value = mypkg.Uint32
// 注意: 常量只读，无 setter
func lua_Uint32_getter(L *lua.LState) lua.LValue {
	var Uint32 = lua.LNumber(types.Uint32)
	return Uint32
}

// lua_Uint64_getter 获取常量 Uint64 的值
// Lua 用法: local value = mypkg.Uint64
// 注意: 常量只读，无 setter
func lua_Uint64_getter(L *lua.LState) lua.LValue {
	var Uint64 = lua.LNumber(types.Uint64)
	return Uint64
}

// lua_Uint8_getter 获取常量 Uint8 的值
// Lua 用法: local value = mypkg.Uint8
// 注意: 常量只读，无 setter
func lua_Uint8_getter(L *lua.LState) lua.LValue {
	var Uint8 = lua.LNumber(types.Uint8)
	return Uint8
}

// lua_Uintptr_getter 获取常量 Uintptr 的值
// Lua 用法: local value = mypkg.Uintptr
// 注意: 常量只读，无 setter
func lua_Uintptr_getter(L *lua.LState) lua.LValue {
	var Uintptr = lua.LNumber(types.Uintptr)
	return Uintptr
}

// lua_UnsafePointer_getter 获取常量 UnsafePointer 的值
// Lua 用法: local value = mypkg.UnsafePointer
// 注意: 常量只读，无 setter
func lua_UnsafePointer_getter(L *lua.LState) lua.LValue {
	var UnsafePointer = lua.LNumber(types.UnsafePointer)
	return UnsafePointer
}

// lua_UntypedBool_getter 获取常量 UntypedBool 的值
// Lua 用法: local value = mypkg.UntypedBool
// 注意: 常量只读，无 setter
func lua_UntypedBool_getter(L *lua.LState) lua.LValue {
	var UntypedBool = lua.LNumber(types.UntypedBool)
	return UntypedBool
}

// lua_UntypedComplex_getter 获取常量 UntypedComplex 的值
// Lua 用法: local value = mypkg.UntypedComplex
// 注意: 常量只读，无 setter
func lua_UntypedComplex_getter(L *lua.LState) lua.LValue {
	var UntypedComplex = lua.LNumber(types.UntypedComplex)
	return UntypedComplex
}

// lua_UntypedFloat_getter 获取常量 UntypedFloat 的值
// Lua 用法: local value = mypkg.UntypedFloat
// 注意: 常量只读，无 setter
func lua_UntypedFloat_getter(L *lua.LState) lua.LValue {
	var UntypedFloat = lua.LNumber(types.UntypedFloat)
	return UntypedFloat
}

// lua_UntypedInt_getter 获取常量 UntypedInt 的值
// Lua 用法: local value = mypkg.UntypedInt
// 注意: 常量只读，无 setter
func lua_UntypedInt_getter(L *lua.LState) lua.LValue {
	var UntypedInt = lua.LNumber(types.UntypedInt)
	return UntypedInt
}

// lua_UntypedNil_getter 获取常量 UntypedNil 的值
// Lua 用法: local value = mypkg.UntypedNil
// 注意: 常量只读，无 setter
func lua_UntypedNil_getter(L *lua.LState) lua.LValue {
	var UntypedNil = lua.LNumber(types.UntypedNil)
	return UntypedNil
}

// lua_UntypedRune_getter 获取常量 UntypedRune 的值
// Lua 用法: local value = mypkg.UntypedRune
// 注意: 常量只读，无 setter
func lua_UntypedRune_getter(L *lua.LState) lua.LValue {
	var UntypedRune = lua.LNumber(types.UntypedRune)
	return UntypedRune
}

// lua_UntypedString_getter 获取常量 UntypedString 的值
// Lua 用法: local value = mypkg.UntypedString
// 注意: 常量只读，无 setter
func lua_UntypedString_getter(L *lua.LState) lua.LValue {
	var UntypedString = lua.LNumber(types.UntypedString)
	return UntypedString
}

// loader 模块加载函数
// 当 Lua 调用 require("types") 时执行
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
		"Typ":            lua_Typ_getter,
		"Universe":       lua_Universe_getter,
		"Unsafe":         lua_Unsafe_getter,
		"Bool":           lua_Bool_getter,
		"Byte":           lua_Byte_getter,
		"Complex128":     lua_Complex128_getter,
		"Complex64":      lua_Complex64_getter,
		"FieldVal":       lua_FieldVal_getter,
		"Float32":        lua_Float32_getter,
		"Float64":        lua_Float64_getter,
		"Int":            lua_Int_getter,
		"Int16":          lua_Int16_getter,
		"Int32":          lua_Int32_getter,
		"Int64":          lua_Int64_getter,
		"Int8":           lua_Int8_getter,
		"Invalid":        lua_Invalid_getter,
		"IsBoolean":      lua_IsBoolean_getter,
		"IsComplex":      lua_IsComplex_getter,
		"IsConstType":    lua_IsConstType_getter,
		"IsFloat":        lua_IsFloat_getter,
		"IsInteger":      lua_IsInteger_getter,
		"IsNumeric":      lua_IsNumeric_getter,
		"IsOrdered":      lua_IsOrdered_getter,
		"IsString":       lua_IsString_getter,
		"IsUnsigned":     lua_IsUnsigned_getter,
		"IsUntyped":      lua_IsUntyped_getter,
		"MethodExpr":     lua_MethodExpr_getter,
		"MethodVal":      lua_MethodVal_getter,
		"RecvOnly":       lua_RecvOnly_getter,
		"Rune":           lua_Rune_getter,
		"SendOnly":       lua_SendOnly_getter,
		"SendRecv":       lua_SendRecv_getter,
		"String":         lua_String_getter,
		"Uint":           lua_Uint_getter,
		"Uint16":         lua_Uint16_getter,
		"Uint32":         lua_Uint32_getter,
		"Uint64":         lua_Uint64_getter,
		"Uint8":          lua_Uint8_getter,
		"Uintptr":        lua_Uintptr_getter,
		"UnsafePointer":  lua_UnsafePointer_getter,
		"UntypedBool":    lua_UntypedBool_getter,
		"UntypedComplex": lua_UntypedComplex_getter,
		"UntypedFloat":   lua_UntypedFloat_getter,
		"UntypedInt":     lua_UntypedInt_getter,
		"UntypedNil":     lua_UntypedNil_getter,
		"UntypedRune":    lua_UntypedRune_getter,
		"UntypedString":  lua_UntypedString_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"Typ":      lua_Typ_setter,
		"Universe": lua_Universe_setter,
		"Unsafe":   lua_Unsafe_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("AssertableTo", L.NewFunction(lua_AssertableTo))
	tb.RawSetString("AssignableTo", L.NewFunction(lua_AssignableTo))
	tb.RawSetString("CheckExpr", L.NewFunction(lua_CheckExpr))
	tb.RawSetString("Comparable", L.NewFunction(lua_Comparable))
	tb.RawSetString("ConvertibleTo", L.NewFunction(lua_ConvertibleTo))
	tb.RawSetString("DefPredeclaredTestFuncs", L.NewFunction(lua_DefPredeclaredTestFuncs))
	tb.RawSetString("Default", L.NewFunction(lua_Default))
	tb.RawSetString("Eval", L.NewFunction(lua_Eval))
	tb.RawSetString("ExprString", L.NewFunction(lua_ExprString))
	tb.RawSetString("Id", L.NewFunction(lua_Id))
	tb.RawSetString("Identical", L.NewFunction(lua_Identical))
	tb.RawSetString("IdenticalIgnoreTags", L.NewFunction(lua_IdenticalIgnoreTags))
	tb.RawSetString("Implements", L.NewFunction(lua_Implements))
	tb.RawSetString("Instantiate", L.NewFunction(lua_Instantiate))
	tb.RawSetString("IsInterface", L.NewFunction(lua_IsInterface))
	tb.RawSetString("LookupFieldOrMethod", L.NewFunction(lua_LookupFieldOrMethod))
	tb.RawSetString("MissingMethod", L.NewFunction(lua_MissingMethod))
	tb.RawSetString("NewAlias", L.NewFunction(lua_NewAlias))
	tb.RawSetString("NewArray", L.NewFunction(lua_NewArray))
	tb.RawSetString("NewChan", L.NewFunction(lua_NewChan))
	tb.RawSetString("NewChecker", L.NewFunction(lua_NewChecker))
	tb.RawSetString("NewConst", L.NewFunction(lua_NewConst))
	tb.RawSetString("NewContext", L.NewFunction(lua_NewContext))
	tb.RawSetString("NewField", L.NewFunction(lua_NewField))
	tb.RawSetString("NewFunc", L.NewFunction(lua_NewFunc))
	tb.RawSetString("NewInterface", L.NewFunction(lua_NewInterface))
	tb.RawSetString("NewInterfaceType", L.NewFunction(lua_NewInterfaceType))
	tb.RawSetString("NewLabel", L.NewFunction(lua_NewLabel))
	tb.RawSetString("NewMap", L.NewFunction(lua_NewMap))
	tb.RawSetString("NewMethodSet", L.NewFunction(lua_NewMethodSet))
	tb.RawSetString("NewNamed", L.NewFunction(lua_NewNamed))
	tb.RawSetString("NewPackage", L.NewFunction(lua_NewPackage))
	tb.RawSetString("NewParam", L.NewFunction(lua_NewParam))
	tb.RawSetString("NewPkgName", L.NewFunction(lua_NewPkgName))
	tb.RawSetString("NewPointer", L.NewFunction(lua_NewPointer))
	tb.RawSetString("NewScope", L.NewFunction(lua_NewScope))
	tb.RawSetString("NewSignature", L.NewFunction(lua_NewSignature))
	tb.RawSetString("NewSignatureType", L.NewFunction(lua_NewSignatureType))
	tb.RawSetString("NewSlice", L.NewFunction(lua_NewSlice))
	tb.RawSetString("NewStruct", L.NewFunction(lua_NewStruct))
	tb.RawSetString("NewTerm", L.NewFunction(lua_NewTerm))
	tb.RawSetString("NewTuple", L.NewFunction(lua_NewTuple))
	tb.RawSetString("NewTypeName", L.NewFunction(lua_NewTypeName))
	tb.RawSetString("NewTypeParam", L.NewFunction(lua_NewTypeParam))
	tb.RawSetString("NewUnion", L.NewFunction(lua_NewUnion))
	tb.RawSetString("NewVar", L.NewFunction(lua_NewVar))
	tb.RawSetString("ObjectString", L.NewFunction(lua_ObjectString))
	tb.RawSetString("RelativeTo", L.NewFunction(lua_RelativeTo))
	tb.RawSetString("Satisfies", L.NewFunction(lua_Satisfies))
	tb.RawSetString("SelectionString", L.NewFunction(lua_SelectionString))
	tb.RawSetString("SizesFor", L.NewFunction(lua_SizesFor))
	tb.RawSetString("TypeString", L.NewFunction(lua_TypeString))
	tb.RawSetString("Unalias", L.NewFunction(lua_Unalias))
	tb.RawSetString("WriteExpr", L.NewFunction(lua_WriteExpr))
	tb.RawSetString("WriteSignature", L.NewFunction(lua_WriteSignature))
	tb.RawSetString("WriteType", L.NewFunction(lua_WriteType))

	// 注册所有类型
	registerAlias(L, tb)
	registerArgumentError(L, tb)
	registerArray(L, tb)
	registerBasic(L, tb)
	registerBasicInfo(L, tb)
	registerBasicKind(L, tb)
	registerBuiltin(L, tb)
	registerChan(L, tb)
	registerChanDir(L, tb)
	registerChecker(L, tb)
	registerConfig(L, tb)
	registerConst(L, tb)
	registerContext(L, tb)
	registerError(L, tb)
	registerFunc(L, tb)
	registerImportMode(L, tb)
	registerImporter(L, tb)
	registerImporterFrom(L, tb)
	registerInfo(L, tb)
	registerInitializer(L, tb)
	registerInstance(L, tb)
	registerInterface(L, tb)
	registerLabel(L, tb)
	registerMap(L, tb)
	registerMethodSet(L, tb)
	registerNamed(L, tb)
	registerNil(L, tb)
	registerObject(L, tb)
	registerPackage(L, tb)
	registerPkgName(L, tb)
	registerPointer(L, tb)
	registerScope(L, tb)
	registerSelection(L, tb)
	registerSelectionKind(L, tb)
	registerSignature(L, tb)
	registerSizes(L, tb)
	registerSlice(L, tb)
	registerStdSizes(L, tb)
	registerStruct(L, tb)
	registerTerm(L, tb)
	registerTuple(L, tb)
	registerType(L, tb)
	registerTypeAndValue(L, tb)
	registerTypeList(L, tb)
	registerTypeName(L, tb)
	registerTypeParam(L, tb)
	registerTypeParamList(L, tb)
	registerUnion(L, tb)
	registerVar(L, tb)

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
//	local mypkg = require("types")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
