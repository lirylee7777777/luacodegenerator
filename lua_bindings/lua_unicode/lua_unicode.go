package lua_unicode

import (
	"luacodegenerator/pkg/converter"
	"unicode"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "unicode"

// ============================================================
//
// # CaseRange - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.CaseRange
// Lua 类型: CaseRange
// Metatable 名称: unicode.CaseRange
// LuaValueToCaseRange 将 Lua 值转换为 Go *unicode.CaseRange 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.CaseRange: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCaseRange(L *lua.LState, lv lua.LValue) *unicode.CaseRange {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*unicode.CaseRange)
	if !ok {
		L.ArgError(1, "is not '*unicode.CaseRange'")
		return nil
	}
	return obj
}

// CaseRangeToLuaValue 将 Go *unicode.CaseRange 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CaseRangeToLuaValue(L *lua.LState, obj *unicode.CaseRange) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "unicode.CaseRange")
}

// lua_CaseRange_Lo_getter 获取 CaseRange.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_CaseRange_Lo_getter(L *lua.LState, obj *unicode.CaseRange) int {
	var Lo = lua.LNumber(obj.Lo)
	L.Push(Lo)
	return 1
}

// lua_CaseRange_Lo_setter 设置 CaseRange.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_CaseRange_Lo_setter(L *lua.LState, obj *unicode.CaseRange, index int) int {
	var Lo = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// lua_CaseRange_Hi_getter 获取 CaseRange.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_CaseRange_Hi_getter(L *lua.LState, obj *unicode.CaseRange) int {
	var Hi = lua.LNumber(obj.Hi)
	L.Push(Hi)
	return 1
}

// lua_CaseRange_Hi_setter 设置 CaseRange.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_CaseRange_Hi_setter(L *lua.LState, obj *unicode.CaseRange, index int) int {
	var Hi = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// registerCaseRange 注册 CaseRange 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCaseRange(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("unicode.CaseRange")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCaseRange(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_CaseRange_Lo_getter(L, obj)
			case "Hi":
				return lua_CaseRange_Hi_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCaseRange(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_CaseRange_Lo_setter(L, obj, 3)
			case "Hi":
				return lua_CaseRange_Hi_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *unicode.CaseRange { return new(unicode.CaseRange) }
	convertFunc := CaseRangeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CaseRange"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CaseRange", tb)
}

// ============================================================
//
// # Range16 - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.Range16
// Lua 类型: Range16
// Metatable 名称: unicode.Range16
// LuaValueToRange16 将 Lua 值转换为 Go *unicode.Range16 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.Range16: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRange16(L *lua.LState, lv lua.LValue) *unicode.Range16 {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*unicode.Range16)
	if !ok {
		L.ArgError(1, "is not '*unicode.Range16'")
		return nil
	}
	return obj
}

// Range16ToLuaValue 将 Go *unicode.Range16 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Range16ToLuaValue(L *lua.LState, obj *unicode.Range16) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "unicode.Range16")
}

// lua_Range16_Lo_getter 获取 Range16.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Range16_Lo_getter(L *lua.LState, obj *unicode.Range16) int {
	var Lo = lua.LNumber(obj.Lo)
	L.Push(Lo)
	return 1
}

// lua_Range16_Lo_setter 设置 Range16.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Range16_Lo_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Lo = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// lua_Range16_Hi_getter 获取 Range16.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_Range16_Hi_getter(L *lua.LState, obj *unicode.Range16) int {
	var Hi = lua.LNumber(obj.Hi)
	L.Push(Hi)
	return 1
}

// lua_Range16_Hi_setter 设置 Range16.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_Range16_Hi_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Hi = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// lua_Range16_Stride_getter 获取 Range16.Stride 字段值
// Lua 用法: local value = obj.Stride
func lua_Range16_Stride_getter(L *lua.LState, obj *unicode.Range16) int {
	var Stride = lua.LNumber(obj.Stride)
	L.Push(Stride)
	return 1
}

// lua_Range16_Stride_setter 设置 Range16.Stride 字段值
// Lua 用法: obj.Stride = value
func lua_Range16_Stride_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Stride = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Stride = Stride
	return 0
}

// registerRange16 注册 Range16 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRange16(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("unicode.Range16")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRange16(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_Range16_Lo_getter(L, obj)
			case "Hi":
				return lua_Range16_Hi_getter(L, obj)
			case "Stride":
				return lua_Range16_Stride_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRange16(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_Range16_Lo_setter(L, obj, 3)
			case "Hi":
				return lua_Range16_Hi_setter(L, obj, 3)
			case "Stride":
				return lua_Range16_Stride_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *unicode.Range16 { return new(unicode.Range16) }
	convertFunc := Range16ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Range16"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Range16", tb)
}

// ============================================================
//
// # Range32 - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.Range32
// Lua 类型: Range32
// Metatable 名称: unicode.Range32
// LuaValueToRange32 将 Lua 值转换为 Go *unicode.Range32 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.Range32: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRange32(L *lua.LState, lv lua.LValue) *unicode.Range32 {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*unicode.Range32)
	if !ok {
		L.ArgError(1, "is not '*unicode.Range32'")
		return nil
	}
	return obj
}

// Range32ToLuaValue 将 Go *unicode.Range32 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Range32ToLuaValue(L *lua.LState, obj *unicode.Range32) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "unicode.Range32")
}

// lua_Range32_Lo_getter 获取 Range32.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Range32_Lo_getter(L *lua.LState, obj *unicode.Range32) int {
	var Lo = lua.LNumber(obj.Lo)
	L.Push(Lo)
	return 1
}

// lua_Range32_Lo_setter 设置 Range32.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Range32_Lo_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Lo = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// lua_Range32_Hi_getter 获取 Range32.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_Range32_Hi_getter(L *lua.LState, obj *unicode.Range32) int {
	var Hi = lua.LNumber(obj.Hi)
	L.Push(Hi)
	return 1
}

// lua_Range32_Hi_setter 设置 Range32.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_Range32_Hi_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Hi = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// lua_Range32_Stride_getter 获取 Range32.Stride 字段值
// Lua 用法: local value = obj.Stride
func lua_Range32_Stride_getter(L *lua.LState, obj *unicode.Range32) int {
	var Stride = lua.LNumber(obj.Stride)
	L.Push(Stride)
	return 1
}

// lua_Range32_Stride_setter 设置 Range32.Stride 字段值
// Lua 用法: obj.Stride = value
func lua_Range32_Stride_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Stride = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Stride = Stride
	return 0
}

// registerRange32 注册 Range32 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRange32(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("unicode.Range32")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRange32(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_Range32_Lo_getter(L, obj)
			case "Hi":
				return lua_Range32_Hi_getter(L, obj)
			case "Stride":
				return lua_Range32_Stride_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRange32(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Lo":
				return lua_Range32_Lo_setter(L, obj, 3)
			case "Hi":
				return lua_Range32_Hi_setter(L, obj, 3)
			case "Stride":
				return lua_Range32_Stride_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *unicode.Range32 { return new(unicode.Range32) }
	convertFunc := Range32ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Range32"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Range32", tb)
}

// ============================================================
//
// # RangeTable - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.RangeTable
// Lua 类型: RangeTable
// Metatable 名称: unicode.RangeTable
// LuaValueToRangeTable 将 Lua 值转换为 Go *unicode.RangeTable 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.RangeTable: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRangeTable(L *lua.LState, lv lua.LValue) *unicode.RangeTable {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*unicode.RangeTable)
	if !ok {
		L.ArgError(1, "is not '*unicode.RangeTable'")
		return nil
	}
	return obj
}

// RangeTableToLuaValue 将 Go *unicode.RangeTable 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RangeTableToLuaValue(L *lua.LState, obj *unicode.RangeTable) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "unicode.RangeTable")
}

// lua_RangeTable_R16_getter 获取 RangeTable.R16 字段值
// Lua 用法: local value = obj.R16
func lua_RangeTable_R16_getter(L *lua.LState, obj *unicode.RangeTable) int {
	var R16 = L.NewTable()
	if len(obj.R16) > 0 {
		for _, gv := range obj.R16 {
			var R16_item = Range16ToLuaValue(L, &gv)
			R16.Append(R16_item)
		}
	}
	L.Push(R16)
	return 1
}

// lua_RangeTable_R16_setter 设置 RangeTable.R16 字段值
// Lua 用法: obj.R16 = value
func lua_RangeTable_R16_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var R16 = []unicode.Range16{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.Range16
			if value := LuaValueToRange16(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			R16 = append(R16, gv)
		}
	}
	obj.R16 = R16
	return 0
}

// lua_RangeTable_R32_getter 获取 RangeTable.R32 字段值
// Lua 用法: local value = obj.R32
func lua_RangeTable_R32_getter(L *lua.LState, obj *unicode.RangeTable) int {
	var R32 = L.NewTable()
	if len(obj.R32) > 0 {
		for _, gv := range obj.R32 {
			var R32_item = Range32ToLuaValue(L, &gv)
			R32.Append(R32_item)
		}
	}
	L.Push(R32)
	return 1
}

// lua_RangeTable_R32_setter 设置 RangeTable.R32 字段值
// Lua 用法: obj.R32 = value
func lua_RangeTable_R32_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var R32 = []unicode.Range32{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.Range32
			if value := LuaValueToRange32(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			R32 = append(R32, gv)
		}
	}
	obj.R32 = R32
	return 0
}

// lua_RangeTable_LatinOffset_getter 获取 RangeTable.LatinOffset 字段值
// Lua 用法: local value = obj.LatinOffset
func lua_RangeTable_LatinOffset_getter(L *lua.LState, obj *unicode.RangeTable) int {
	var LatinOffset = lua.LNumber(obj.LatinOffset)
	L.Push(LatinOffset)
	return 1
}

// lua_RangeTable_LatinOffset_setter 设置 RangeTable.LatinOffset 字段值
// Lua 用法: obj.LatinOffset = value
func lua_RangeTable_LatinOffset_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var LatinOffset = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LatinOffset = LatinOffset
	return 0
}

// registerRangeTable 注册 RangeTable 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRangeTable(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("unicode.RangeTable")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRangeTable(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "R16":
				return lua_RangeTable_R16_getter(L, obj)
			case "R32":
				return lua_RangeTable_R32_getter(L, obj)
			case "LatinOffset":
				return lua_RangeTable_LatinOffset_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRangeTable(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "R16":
				return lua_RangeTable_R16_setter(L, obj, 3)
			case "R32":
				return lua_RangeTable_R32_setter(L, obj, 3)
			case "LatinOffset":
				return lua_RangeTable_LatinOffset_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *unicode.RangeTable { return new(unicode.RangeTable) }
	convertFunc := RangeTableToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RangeTable"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RangeTable", tb)
}

// ============================================================
//
// # SpecialCase - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.SpecialCase
// Lua 类型: SpecialCase
// Metatable 名称: unicode.SpecialCase
// LuaValueToSpecialCase 将 Lua 值转换为 Go *unicode.SpecialCase 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.SpecialCase: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSpecialCase(L *lua.LState, lv lua.LValue) *unicode.SpecialCase {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*unicode.SpecialCase)
	if !ok {
		L.ArgError(1, "is not '*unicode.SpecialCase'")
		return nil
	}
	return obj
}

// SpecialCaseToLuaValue 将 Go *unicode.SpecialCase 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SpecialCaseToLuaValue(L *lua.LState, obj *unicode.SpecialCase) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "unicode.SpecialCase")
}

func lua_SpecialCase_ToUpper(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToUpper(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToUpper'")
	return 0
}

func lua_SpecialCase_ToTitle(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToTitle(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToTitle'")
	return 0
}

func lua_SpecialCase_ToLower(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToLower(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToLower'")
	return 0
}

// registerSpecialCase 注册 SpecialCase 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSpecialCase(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("unicode.SpecialCase")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSpecialCase(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ToUpper":
				L.Push(L.NewFunction(lua_SpecialCase_ToUpper))
				return 1
			case "ToTitle":
				L.Push(L.NewFunction(lua_SpecialCase_ToTitle))
				return 1
			case "ToLower":
				L.Push(L.NewFunction(lua_SpecialCase_ToLower))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSpecialCase(L, L.Get(1))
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
	creatorFunc := func() *unicode.SpecialCase { return new(unicode.SpecialCase) }
	convertFunc := SpecialCaseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SpecialCase"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SpecialCase", tb)
}

func lua_In(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))
	var arg2 = []*unicode.RangeTable{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv *unicode.RangeTable
		if value := LuaValueToRangeTable(L, L.Get(i)); value != nil {
			gv = value
		}
		arg2 = append(arg2, gv)
	}

	result1 := unicode.In(arg1, arg2...)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Is(L *lua.LState) int {
	var arg1 *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.Is(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsControl(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsControl(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsDigit(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsDigit(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsGraphic(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsGraphic(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsLetter(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsLetter(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsLower(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsLower(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsMark(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsMark(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsNumber(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsNumber(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsOneOf(L *lua.LState) int {
	var arg1 = []*unicode.RangeTable{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.IsOneOf(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPrint(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsPrint(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPunct(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsPunct(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsSpace(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsSpace(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsSymbol(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsSymbol(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsTitle(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsTitle(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsUpper(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsUpper(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_SimpleFold(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.SimpleFold(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_To(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.To(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLower(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToLower(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitle(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToTitle(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpper(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToUpper(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

// lua_ASCII_Hex_Digit_getter 获取 ASCII_Hex_Digit 字段值
// Lua 用法: local value = obj.ASCII_Hex_Digit
func lua_ASCII_Hex_Digit_getter(L *lua.LState) int {
	var ASCII_Hex_Digit = RangeTableToLuaValue(L, unicode.ASCII_Hex_Digit)
	L.Push(ASCII_Hex_Digit)
	return 1
}

// lua_ASCII_Hex_Digit_setter 设置 ASCII_Hex_Digit 字段值
// Lua 用法: obj.ASCII_Hex_Digit = value
func lua_ASCII_Hex_Digit_setter(L *lua.LState, index int) int {
	var ASCII_Hex_Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		ASCII_Hex_Digit = value
	}
	unicode.ASCII_Hex_Digit = ASCII_Hex_Digit
	return 0
}

// lua_Adlam_getter 获取 Adlam 字段值
// Lua 用法: local value = obj.Adlam
func lua_Adlam_getter(L *lua.LState) int {
	var Adlam = RangeTableToLuaValue(L, unicode.Adlam)
	L.Push(Adlam)
	return 1
}

// lua_Adlam_setter 设置 Adlam 字段值
// Lua 用法: obj.Adlam = value
func lua_Adlam_setter(L *lua.LState, index int) int {
	var Adlam *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Adlam = value
	}
	unicode.Adlam = Adlam
	return 0
}

// lua_Ahom_getter 获取 Ahom 字段值
// Lua 用法: local value = obj.Ahom
func lua_Ahom_getter(L *lua.LState) int {
	var Ahom = RangeTableToLuaValue(L, unicode.Ahom)
	L.Push(Ahom)
	return 1
}

// lua_Ahom_setter 设置 Ahom 字段值
// Lua 用法: obj.Ahom = value
func lua_Ahom_setter(L *lua.LState, index int) int {
	var Ahom *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ahom = value
	}
	unicode.Ahom = Ahom
	return 0
}

// lua_Anatolian_Hieroglyphs_getter 获取 Anatolian_Hieroglyphs 字段值
// Lua 用法: local value = obj.Anatolian_Hieroglyphs
func lua_Anatolian_Hieroglyphs_getter(L *lua.LState) int {
	var Anatolian_Hieroglyphs = RangeTableToLuaValue(L, unicode.Anatolian_Hieroglyphs)
	L.Push(Anatolian_Hieroglyphs)
	return 1
}

// lua_Anatolian_Hieroglyphs_setter 设置 Anatolian_Hieroglyphs 字段值
// Lua 用法: obj.Anatolian_Hieroglyphs = value
func lua_Anatolian_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Anatolian_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Anatolian_Hieroglyphs = value
	}
	unicode.Anatolian_Hieroglyphs = Anatolian_Hieroglyphs
	return 0
}

// lua_Arabic_getter 获取 Arabic 字段值
// Lua 用法: local value = obj.Arabic
func lua_Arabic_getter(L *lua.LState) int {
	var Arabic = RangeTableToLuaValue(L, unicode.Arabic)
	L.Push(Arabic)
	return 1
}

// lua_Arabic_setter 设置 Arabic 字段值
// Lua 用法: obj.Arabic = value
func lua_Arabic_setter(L *lua.LState, index int) int {
	var Arabic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Arabic = value
	}
	unicode.Arabic = Arabic
	return 0
}

// lua_Armenian_getter 获取 Armenian 字段值
// Lua 用法: local value = obj.Armenian
func lua_Armenian_getter(L *lua.LState) int {
	var Armenian = RangeTableToLuaValue(L, unicode.Armenian)
	L.Push(Armenian)
	return 1
}

// lua_Armenian_setter 设置 Armenian 字段值
// Lua 用法: obj.Armenian = value
func lua_Armenian_setter(L *lua.LState, index int) int {
	var Armenian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Armenian = value
	}
	unicode.Armenian = Armenian
	return 0
}

// lua_Avestan_getter 获取 Avestan 字段值
// Lua 用法: local value = obj.Avestan
func lua_Avestan_getter(L *lua.LState) int {
	var Avestan = RangeTableToLuaValue(L, unicode.Avestan)
	L.Push(Avestan)
	return 1
}

// lua_Avestan_setter 设置 Avestan 字段值
// Lua 用法: obj.Avestan = value
func lua_Avestan_setter(L *lua.LState, index int) int {
	var Avestan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Avestan = value
	}
	unicode.Avestan = Avestan
	return 0
}

// lua_AzeriCase_getter 获取 AzeriCase 字段值
// Lua 用法: local value = obj.AzeriCase
func lua_AzeriCase_getter(L *lua.LState) int {
	var AzeriCase = L.NewTable()
	if len(unicode.AzeriCase) > 0 {
		for _, gv := range unicode.AzeriCase {
			var AzeriCase_item = CaseRangeToLuaValue(L, &gv)
			AzeriCase.Append(AzeriCase_item)
		}
	}
	L.Push(AzeriCase)
	return 1
}

// lua_AzeriCase_setter 设置 AzeriCase 字段值
// Lua 用法: obj.AzeriCase = value
func lua_AzeriCase_setter(L *lua.LState, index int) int {
	var AzeriCase = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			AzeriCase = append(AzeriCase, gv)
		}
	}
	unicode.AzeriCase = AzeriCase
	return 0
}

// lua_Balinese_getter 获取 Balinese 字段值
// Lua 用法: local value = obj.Balinese
func lua_Balinese_getter(L *lua.LState) int {
	var Balinese = RangeTableToLuaValue(L, unicode.Balinese)
	L.Push(Balinese)
	return 1
}

// lua_Balinese_setter 设置 Balinese 字段值
// Lua 用法: obj.Balinese = value
func lua_Balinese_setter(L *lua.LState, index int) int {
	var Balinese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Balinese = value
	}
	unicode.Balinese = Balinese
	return 0
}

// lua_Bamum_getter 获取 Bamum 字段值
// Lua 用法: local value = obj.Bamum
func lua_Bamum_getter(L *lua.LState) int {
	var Bamum = RangeTableToLuaValue(L, unicode.Bamum)
	L.Push(Bamum)
	return 1
}

// lua_Bamum_setter 设置 Bamum 字段值
// Lua 用法: obj.Bamum = value
func lua_Bamum_setter(L *lua.LState, index int) int {
	var Bamum *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bamum = value
	}
	unicode.Bamum = Bamum
	return 0
}

// lua_Bassa_Vah_getter 获取 Bassa_Vah 字段值
// Lua 用法: local value = obj.Bassa_Vah
func lua_Bassa_Vah_getter(L *lua.LState) int {
	var Bassa_Vah = RangeTableToLuaValue(L, unicode.Bassa_Vah)
	L.Push(Bassa_Vah)
	return 1
}

// lua_Bassa_Vah_setter 设置 Bassa_Vah 字段值
// Lua 用法: obj.Bassa_Vah = value
func lua_Bassa_Vah_setter(L *lua.LState, index int) int {
	var Bassa_Vah *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bassa_Vah = value
	}
	unicode.Bassa_Vah = Bassa_Vah
	return 0
}

// lua_Batak_getter 获取 Batak 字段值
// Lua 用法: local value = obj.Batak
func lua_Batak_getter(L *lua.LState) int {
	var Batak = RangeTableToLuaValue(L, unicode.Batak)
	L.Push(Batak)
	return 1
}

// lua_Batak_setter 设置 Batak 字段值
// Lua 用法: obj.Batak = value
func lua_Batak_setter(L *lua.LState, index int) int {
	var Batak *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Batak = value
	}
	unicode.Batak = Batak
	return 0
}

// lua_Bengali_getter 获取 Bengali 字段值
// Lua 用法: local value = obj.Bengali
func lua_Bengali_getter(L *lua.LState) int {
	var Bengali = RangeTableToLuaValue(L, unicode.Bengali)
	L.Push(Bengali)
	return 1
}

// lua_Bengali_setter 设置 Bengali 字段值
// Lua 用法: obj.Bengali = value
func lua_Bengali_setter(L *lua.LState, index int) int {
	var Bengali *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bengali = value
	}
	unicode.Bengali = Bengali
	return 0
}

// lua_Bhaiksuki_getter 获取 Bhaiksuki 字段值
// Lua 用法: local value = obj.Bhaiksuki
func lua_Bhaiksuki_getter(L *lua.LState) int {
	var Bhaiksuki = RangeTableToLuaValue(L, unicode.Bhaiksuki)
	L.Push(Bhaiksuki)
	return 1
}

// lua_Bhaiksuki_setter 设置 Bhaiksuki 字段值
// Lua 用法: obj.Bhaiksuki = value
func lua_Bhaiksuki_setter(L *lua.LState, index int) int {
	var Bhaiksuki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bhaiksuki = value
	}
	unicode.Bhaiksuki = Bhaiksuki
	return 0
}

// lua_Bidi_Control_getter 获取 Bidi_Control 字段值
// Lua 用法: local value = obj.Bidi_Control
func lua_Bidi_Control_getter(L *lua.LState) int {
	var Bidi_Control = RangeTableToLuaValue(L, unicode.Bidi_Control)
	L.Push(Bidi_Control)
	return 1
}

// lua_Bidi_Control_setter 设置 Bidi_Control 字段值
// Lua 用法: obj.Bidi_Control = value
func lua_Bidi_Control_setter(L *lua.LState, index int) int {
	var Bidi_Control *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bidi_Control = value
	}
	unicode.Bidi_Control = Bidi_Control
	return 0
}

// lua_Bopomofo_getter 获取 Bopomofo 字段值
// Lua 用法: local value = obj.Bopomofo
func lua_Bopomofo_getter(L *lua.LState) int {
	var Bopomofo = RangeTableToLuaValue(L, unicode.Bopomofo)
	L.Push(Bopomofo)
	return 1
}

// lua_Bopomofo_setter 设置 Bopomofo 字段值
// Lua 用法: obj.Bopomofo = value
func lua_Bopomofo_setter(L *lua.LState, index int) int {
	var Bopomofo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bopomofo = value
	}
	unicode.Bopomofo = Bopomofo
	return 0
}

// lua_Brahmi_getter 获取 Brahmi 字段值
// Lua 用法: local value = obj.Brahmi
func lua_Brahmi_getter(L *lua.LState) int {
	var Brahmi = RangeTableToLuaValue(L, unicode.Brahmi)
	L.Push(Brahmi)
	return 1
}

// lua_Brahmi_setter 设置 Brahmi 字段值
// Lua 用法: obj.Brahmi = value
func lua_Brahmi_setter(L *lua.LState, index int) int {
	var Brahmi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Brahmi = value
	}
	unicode.Brahmi = Brahmi
	return 0
}

// lua_Braille_getter 获取 Braille 字段值
// Lua 用法: local value = obj.Braille
func lua_Braille_getter(L *lua.LState) int {
	var Braille = RangeTableToLuaValue(L, unicode.Braille)
	L.Push(Braille)
	return 1
}

// lua_Braille_setter 设置 Braille 字段值
// Lua 用法: obj.Braille = value
func lua_Braille_setter(L *lua.LState, index int) int {
	var Braille *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Braille = value
	}
	unicode.Braille = Braille
	return 0
}

// lua_Buginese_getter 获取 Buginese 字段值
// Lua 用法: local value = obj.Buginese
func lua_Buginese_getter(L *lua.LState) int {
	var Buginese = RangeTableToLuaValue(L, unicode.Buginese)
	L.Push(Buginese)
	return 1
}

// lua_Buginese_setter 设置 Buginese 字段值
// Lua 用法: obj.Buginese = value
func lua_Buginese_setter(L *lua.LState, index int) int {
	var Buginese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Buginese = value
	}
	unicode.Buginese = Buginese
	return 0
}

// lua_Buhid_getter 获取 Buhid 字段值
// Lua 用法: local value = obj.Buhid
func lua_Buhid_getter(L *lua.LState) int {
	var Buhid = RangeTableToLuaValue(L, unicode.Buhid)
	L.Push(Buhid)
	return 1
}

// lua_Buhid_setter 设置 Buhid 字段值
// Lua 用法: obj.Buhid = value
func lua_Buhid_setter(L *lua.LState, index int) int {
	var Buhid *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Buhid = value
	}
	unicode.Buhid = Buhid
	return 0
}

// lua_C_getter 获取 C 字段值
// Lua 用法: local value = obj.C
func lua_C_getter(L *lua.LState) int {
	var C = RangeTableToLuaValue(L, unicode.C)
	L.Push(C)
	return 1
}

// lua_C_setter 设置 C 字段值
// Lua 用法: obj.C = value
func lua_C_setter(L *lua.LState, index int) int {
	var C *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		C = value
	}
	unicode.C = C
	return 0
}

// lua_Canadian_Aboriginal_getter 获取 Canadian_Aboriginal 字段值
// Lua 用法: local value = obj.Canadian_Aboriginal
func lua_Canadian_Aboriginal_getter(L *lua.LState) int {
	var Canadian_Aboriginal = RangeTableToLuaValue(L, unicode.Canadian_Aboriginal)
	L.Push(Canadian_Aboriginal)
	return 1
}

// lua_Canadian_Aboriginal_setter 设置 Canadian_Aboriginal 字段值
// Lua 用法: obj.Canadian_Aboriginal = value
func lua_Canadian_Aboriginal_setter(L *lua.LState, index int) int {
	var Canadian_Aboriginal *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Canadian_Aboriginal = value
	}
	unicode.Canadian_Aboriginal = Canadian_Aboriginal
	return 0
}

// lua_Carian_getter 获取 Carian 字段值
// Lua 用法: local value = obj.Carian
func lua_Carian_getter(L *lua.LState) int {
	var Carian = RangeTableToLuaValue(L, unicode.Carian)
	L.Push(Carian)
	return 1
}

// lua_Carian_setter 设置 Carian 字段值
// Lua 用法: obj.Carian = value
func lua_Carian_setter(L *lua.LState, index int) int {
	var Carian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Carian = value
	}
	unicode.Carian = Carian
	return 0
}

// lua_CaseRanges_getter 获取 CaseRanges 字段值
// Lua 用法: local value = obj.CaseRanges
func lua_CaseRanges_getter(L *lua.LState) int {
	var CaseRanges = L.NewTable()
	if len(unicode.CaseRanges) > 0 {
		for _, gv := range unicode.CaseRanges {
			var CaseRanges_item = CaseRangeToLuaValue(L, &gv)
			CaseRanges.Append(CaseRanges_item)
		}
	}
	L.Push(CaseRanges)
	return 1
}

// lua_CaseRanges_setter 设置 CaseRanges 字段值
// Lua 用法: obj.CaseRanges = value
func lua_CaseRanges_setter(L *lua.LState, index int) int {
	var CaseRanges = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			CaseRanges = append(CaseRanges, gv)
		}
	}
	unicode.CaseRanges = CaseRanges
	return 0
}

// lua_Categories_getter 获取 Categories 字段值
// Lua 用法: local value = obj.Categories
func lua_Categories_getter(L *lua.LState) int {
	var Categories = converter.GoAnyToLuaValue(L, unicode.Categories)
	L.Push(Categories)
	return 1
}

// lua_Categories_setter 设置 Categories 字段值
// Lua 用法: obj.Categories = value
func lua_Categories_setter(L *lua.LState, index int) int {
	var Categories = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]*unicode.RangeTable)
	unicode.Categories = Categories
	return 0
}

// lua_Caucasian_Albanian_getter 获取 Caucasian_Albanian 字段值
// Lua 用法: local value = obj.Caucasian_Albanian
func lua_Caucasian_Albanian_getter(L *lua.LState) int {
	var Caucasian_Albanian = RangeTableToLuaValue(L, unicode.Caucasian_Albanian)
	L.Push(Caucasian_Albanian)
	return 1
}

// lua_Caucasian_Albanian_setter 设置 Caucasian_Albanian 字段值
// Lua 用法: obj.Caucasian_Albanian = value
func lua_Caucasian_Albanian_setter(L *lua.LState, index int) int {
	var Caucasian_Albanian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Caucasian_Albanian = value
	}
	unicode.Caucasian_Albanian = Caucasian_Albanian
	return 0
}

// lua_Cc_getter 获取 Cc 字段值
// Lua 用法: local value = obj.Cc
func lua_Cc_getter(L *lua.LState) int {
	var Cc = RangeTableToLuaValue(L, unicode.Cc)
	L.Push(Cc)
	return 1
}

// lua_Cc_setter 设置 Cc 字段值
// Lua 用法: obj.Cc = value
func lua_Cc_setter(L *lua.LState, index int) int {
	var Cc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cc = value
	}
	unicode.Cc = Cc
	return 0
}

// lua_Cf_getter 获取 Cf 字段值
// Lua 用法: local value = obj.Cf
func lua_Cf_getter(L *lua.LState) int {
	var Cf = RangeTableToLuaValue(L, unicode.Cf)
	L.Push(Cf)
	return 1
}

// lua_Cf_setter 设置 Cf 字段值
// Lua 用法: obj.Cf = value
func lua_Cf_setter(L *lua.LState, index int) int {
	var Cf *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cf = value
	}
	unicode.Cf = Cf
	return 0
}

// lua_Chakma_getter 获取 Chakma 字段值
// Lua 用法: local value = obj.Chakma
func lua_Chakma_getter(L *lua.LState) int {
	var Chakma = RangeTableToLuaValue(L, unicode.Chakma)
	L.Push(Chakma)
	return 1
}

// lua_Chakma_setter 设置 Chakma 字段值
// Lua 用法: obj.Chakma = value
func lua_Chakma_setter(L *lua.LState, index int) int {
	var Chakma *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Chakma = value
	}
	unicode.Chakma = Chakma
	return 0
}

// lua_Cham_getter 获取 Cham 字段值
// Lua 用法: local value = obj.Cham
func lua_Cham_getter(L *lua.LState) int {
	var Cham = RangeTableToLuaValue(L, unicode.Cham)
	L.Push(Cham)
	return 1
}

// lua_Cham_setter 设置 Cham 字段值
// Lua 用法: obj.Cham = value
func lua_Cham_setter(L *lua.LState, index int) int {
	var Cham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cham = value
	}
	unicode.Cham = Cham
	return 0
}

// lua_Cherokee_getter 获取 Cherokee 字段值
// Lua 用法: local value = obj.Cherokee
func lua_Cherokee_getter(L *lua.LState) int {
	var Cherokee = RangeTableToLuaValue(L, unicode.Cherokee)
	L.Push(Cherokee)
	return 1
}

// lua_Cherokee_setter 设置 Cherokee 字段值
// Lua 用法: obj.Cherokee = value
func lua_Cherokee_setter(L *lua.LState, index int) int {
	var Cherokee *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cherokee = value
	}
	unicode.Cherokee = Cherokee
	return 0
}

// lua_Chorasmian_getter 获取 Chorasmian 字段值
// Lua 用法: local value = obj.Chorasmian
func lua_Chorasmian_getter(L *lua.LState) int {
	var Chorasmian = RangeTableToLuaValue(L, unicode.Chorasmian)
	L.Push(Chorasmian)
	return 1
}

// lua_Chorasmian_setter 设置 Chorasmian 字段值
// Lua 用法: obj.Chorasmian = value
func lua_Chorasmian_setter(L *lua.LState, index int) int {
	var Chorasmian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Chorasmian = value
	}
	unicode.Chorasmian = Chorasmian
	return 0
}

// lua_Co_getter 获取 Co 字段值
// Lua 用法: local value = obj.Co
func lua_Co_getter(L *lua.LState) int {
	var Co = RangeTableToLuaValue(L, unicode.Co)
	L.Push(Co)
	return 1
}

// lua_Co_setter 设置 Co 字段值
// Lua 用法: obj.Co = value
func lua_Co_setter(L *lua.LState, index int) int {
	var Co *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Co = value
	}
	unicode.Co = Co
	return 0
}

// lua_Common_getter 获取 Common 字段值
// Lua 用法: local value = obj.Common
func lua_Common_getter(L *lua.LState) int {
	var Common = RangeTableToLuaValue(L, unicode.Common)
	L.Push(Common)
	return 1
}

// lua_Common_setter 设置 Common 字段值
// Lua 用法: obj.Common = value
func lua_Common_setter(L *lua.LState, index int) int {
	var Common *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Common = value
	}
	unicode.Common = Common
	return 0
}

// lua_Coptic_getter 获取 Coptic 字段值
// Lua 用法: local value = obj.Coptic
func lua_Coptic_getter(L *lua.LState) int {
	var Coptic = RangeTableToLuaValue(L, unicode.Coptic)
	L.Push(Coptic)
	return 1
}

// lua_Coptic_setter 设置 Coptic 字段值
// Lua 用法: obj.Coptic = value
func lua_Coptic_setter(L *lua.LState, index int) int {
	var Coptic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Coptic = value
	}
	unicode.Coptic = Coptic
	return 0
}

// lua_Cs_getter 获取 Cs 字段值
// Lua 用法: local value = obj.Cs
func lua_Cs_getter(L *lua.LState) int {
	var Cs = RangeTableToLuaValue(L, unicode.Cs)
	L.Push(Cs)
	return 1
}

// lua_Cs_setter 设置 Cs 字段值
// Lua 用法: obj.Cs = value
func lua_Cs_setter(L *lua.LState, index int) int {
	var Cs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cs = value
	}
	unicode.Cs = Cs
	return 0
}

// lua_Cuneiform_getter 获取 Cuneiform 字段值
// Lua 用法: local value = obj.Cuneiform
func lua_Cuneiform_getter(L *lua.LState) int {
	var Cuneiform = RangeTableToLuaValue(L, unicode.Cuneiform)
	L.Push(Cuneiform)
	return 1
}

// lua_Cuneiform_setter 设置 Cuneiform 字段值
// Lua 用法: obj.Cuneiform = value
func lua_Cuneiform_setter(L *lua.LState, index int) int {
	var Cuneiform *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cuneiform = value
	}
	unicode.Cuneiform = Cuneiform
	return 0
}

// lua_Cypriot_getter 获取 Cypriot 字段值
// Lua 用法: local value = obj.Cypriot
func lua_Cypriot_getter(L *lua.LState) int {
	var Cypriot = RangeTableToLuaValue(L, unicode.Cypriot)
	L.Push(Cypriot)
	return 1
}

// lua_Cypriot_setter 设置 Cypriot 字段值
// Lua 用法: obj.Cypriot = value
func lua_Cypriot_setter(L *lua.LState, index int) int {
	var Cypriot *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cypriot = value
	}
	unicode.Cypriot = Cypriot
	return 0
}

// lua_Cypro_Minoan_getter 获取 Cypro_Minoan 字段值
// Lua 用法: local value = obj.Cypro_Minoan
func lua_Cypro_Minoan_getter(L *lua.LState) int {
	var Cypro_Minoan = RangeTableToLuaValue(L, unicode.Cypro_Minoan)
	L.Push(Cypro_Minoan)
	return 1
}

// lua_Cypro_Minoan_setter 设置 Cypro_Minoan 字段值
// Lua 用法: obj.Cypro_Minoan = value
func lua_Cypro_Minoan_setter(L *lua.LState, index int) int {
	var Cypro_Minoan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cypro_Minoan = value
	}
	unicode.Cypro_Minoan = Cypro_Minoan
	return 0
}

// lua_Cyrillic_getter 获取 Cyrillic 字段值
// Lua 用法: local value = obj.Cyrillic
func lua_Cyrillic_getter(L *lua.LState) int {
	var Cyrillic = RangeTableToLuaValue(L, unicode.Cyrillic)
	L.Push(Cyrillic)
	return 1
}

// lua_Cyrillic_setter 设置 Cyrillic 字段值
// Lua 用法: obj.Cyrillic = value
func lua_Cyrillic_setter(L *lua.LState, index int) int {
	var Cyrillic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cyrillic = value
	}
	unicode.Cyrillic = Cyrillic
	return 0
}

// lua_Dash_getter 获取 Dash 字段值
// Lua 用法: local value = obj.Dash
func lua_Dash_getter(L *lua.LState) int {
	var Dash = RangeTableToLuaValue(L, unicode.Dash)
	L.Push(Dash)
	return 1
}

// lua_Dash_setter 设置 Dash 字段值
// Lua 用法: obj.Dash = value
func lua_Dash_setter(L *lua.LState, index int) int {
	var Dash *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dash = value
	}
	unicode.Dash = Dash
	return 0
}

// lua_Deprecated_getter 获取 Deprecated 字段值
// Lua 用法: local value = obj.Deprecated
func lua_Deprecated_getter(L *lua.LState) int {
	var Deprecated = RangeTableToLuaValue(L, unicode.Deprecated)
	L.Push(Deprecated)
	return 1
}

// lua_Deprecated_setter 设置 Deprecated 字段值
// Lua 用法: obj.Deprecated = value
func lua_Deprecated_setter(L *lua.LState, index int) int {
	var Deprecated *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Deprecated = value
	}
	unicode.Deprecated = Deprecated
	return 0
}

// lua_Deseret_getter 获取 Deseret 字段值
// Lua 用法: local value = obj.Deseret
func lua_Deseret_getter(L *lua.LState) int {
	var Deseret = RangeTableToLuaValue(L, unicode.Deseret)
	L.Push(Deseret)
	return 1
}

// lua_Deseret_setter 设置 Deseret 字段值
// Lua 用法: obj.Deseret = value
func lua_Deseret_setter(L *lua.LState, index int) int {
	var Deseret *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Deseret = value
	}
	unicode.Deseret = Deseret
	return 0
}

// lua_Devanagari_getter 获取 Devanagari 字段值
// Lua 用法: local value = obj.Devanagari
func lua_Devanagari_getter(L *lua.LState) int {
	var Devanagari = RangeTableToLuaValue(L, unicode.Devanagari)
	L.Push(Devanagari)
	return 1
}

// lua_Devanagari_setter 设置 Devanagari 字段值
// Lua 用法: obj.Devanagari = value
func lua_Devanagari_setter(L *lua.LState, index int) int {
	var Devanagari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Devanagari = value
	}
	unicode.Devanagari = Devanagari
	return 0
}

// lua_Diacritic_getter 获取 Diacritic 字段值
// Lua 用法: local value = obj.Diacritic
func lua_Diacritic_getter(L *lua.LState) int {
	var Diacritic = RangeTableToLuaValue(L, unicode.Diacritic)
	L.Push(Diacritic)
	return 1
}

// lua_Diacritic_setter 设置 Diacritic 字段值
// Lua 用法: obj.Diacritic = value
func lua_Diacritic_setter(L *lua.LState, index int) int {
	var Diacritic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Diacritic = value
	}
	unicode.Diacritic = Diacritic
	return 0
}

// lua_Digit_getter 获取 Digit 字段值
// Lua 用法: local value = obj.Digit
func lua_Digit_getter(L *lua.LState) int {
	var Digit = RangeTableToLuaValue(L, unicode.Digit)
	L.Push(Digit)
	return 1
}

// lua_Digit_setter 设置 Digit 字段值
// Lua 用法: obj.Digit = value
func lua_Digit_setter(L *lua.LState, index int) int {
	var Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Digit = value
	}
	unicode.Digit = Digit
	return 0
}

// lua_Dives_Akuru_getter 获取 Dives_Akuru 字段值
// Lua 用法: local value = obj.Dives_Akuru
func lua_Dives_Akuru_getter(L *lua.LState) int {
	var Dives_Akuru = RangeTableToLuaValue(L, unicode.Dives_Akuru)
	L.Push(Dives_Akuru)
	return 1
}

// lua_Dives_Akuru_setter 设置 Dives_Akuru 字段值
// Lua 用法: obj.Dives_Akuru = value
func lua_Dives_Akuru_setter(L *lua.LState, index int) int {
	var Dives_Akuru *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dives_Akuru = value
	}
	unicode.Dives_Akuru = Dives_Akuru
	return 0
}

// lua_Dogra_getter 获取 Dogra 字段值
// Lua 用法: local value = obj.Dogra
func lua_Dogra_getter(L *lua.LState) int {
	var Dogra = RangeTableToLuaValue(L, unicode.Dogra)
	L.Push(Dogra)
	return 1
}

// lua_Dogra_setter 设置 Dogra 字段值
// Lua 用法: obj.Dogra = value
func lua_Dogra_setter(L *lua.LState, index int) int {
	var Dogra *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dogra = value
	}
	unicode.Dogra = Dogra
	return 0
}

// lua_Duployan_getter 获取 Duployan 字段值
// Lua 用法: local value = obj.Duployan
func lua_Duployan_getter(L *lua.LState) int {
	var Duployan = RangeTableToLuaValue(L, unicode.Duployan)
	L.Push(Duployan)
	return 1
}

// lua_Duployan_setter 设置 Duployan 字段值
// Lua 用法: obj.Duployan = value
func lua_Duployan_setter(L *lua.LState, index int) int {
	var Duployan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Duployan = value
	}
	unicode.Duployan = Duployan
	return 0
}

// lua_Egyptian_Hieroglyphs_getter 获取 Egyptian_Hieroglyphs 字段值
// Lua 用法: local value = obj.Egyptian_Hieroglyphs
func lua_Egyptian_Hieroglyphs_getter(L *lua.LState) int {
	var Egyptian_Hieroglyphs = RangeTableToLuaValue(L, unicode.Egyptian_Hieroglyphs)
	L.Push(Egyptian_Hieroglyphs)
	return 1
}

// lua_Egyptian_Hieroglyphs_setter 设置 Egyptian_Hieroglyphs 字段值
// Lua 用法: obj.Egyptian_Hieroglyphs = value
func lua_Egyptian_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Egyptian_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Egyptian_Hieroglyphs = value
	}
	unicode.Egyptian_Hieroglyphs = Egyptian_Hieroglyphs
	return 0
}

// lua_Elbasan_getter 获取 Elbasan 字段值
// Lua 用法: local value = obj.Elbasan
func lua_Elbasan_getter(L *lua.LState) int {
	var Elbasan = RangeTableToLuaValue(L, unicode.Elbasan)
	L.Push(Elbasan)
	return 1
}

// lua_Elbasan_setter 设置 Elbasan 字段值
// Lua 用法: obj.Elbasan = value
func lua_Elbasan_setter(L *lua.LState, index int) int {
	var Elbasan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Elbasan = value
	}
	unicode.Elbasan = Elbasan
	return 0
}

// lua_Elymaic_getter 获取 Elymaic 字段值
// Lua 用法: local value = obj.Elymaic
func lua_Elymaic_getter(L *lua.LState) int {
	var Elymaic = RangeTableToLuaValue(L, unicode.Elymaic)
	L.Push(Elymaic)
	return 1
}

// lua_Elymaic_setter 设置 Elymaic 字段值
// Lua 用法: obj.Elymaic = value
func lua_Elymaic_setter(L *lua.LState, index int) int {
	var Elymaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Elymaic = value
	}
	unicode.Elymaic = Elymaic
	return 0
}

// lua_Ethiopic_getter 获取 Ethiopic 字段值
// Lua 用法: local value = obj.Ethiopic
func lua_Ethiopic_getter(L *lua.LState) int {
	var Ethiopic = RangeTableToLuaValue(L, unicode.Ethiopic)
	L.Push(Ethiopic)
	return 1
}

// lua_Ethiopic_setter 设置 Ethiopic 字段值
// Lua 用法: obj.Ethiopic = value
func lua_Ethiopic_setter(L *lua.LState, index int) int {
	var Ethiopic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ethiopic = value
	}
	unicode.Ethiopic = Ethiopic
	return 0
}

// lua_Extender_getter 获取 Extender 字段值
// Lua 用法: local value = obj.Extender
func lua_Extender_getter(L *lua.LState) int {
	var Extender = RangeTableToLuaValue(L, unicode.Extender)
	L.Push(Extender)
	return 1
}

// lua_Extender_setter 设置 Extender 字段值
// Lua 用法: obj.Extender = value
func lua_Extender_setter(L *lua.LState, index int) int {
	var Extender *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Extender = value
	}
	unicode.Extender = Extender
	return 0
}

// lua_FoldCategory_getter 获取 FoldCategory 字段值
// Lua 用法: local value = obj.FoldCategory
func lua_FoldCategory_getter(L *lua.LState) int {
	var FoldCategory = converter.GoAnyToLuaValue(L, unicode.FoldCategory)
	L.Push(FoldCategory)
	return 1
}

// lua_FoldCategory_setter 设置 FoldCategory 字段值
// Lua 用法: obj.FoldCategory = value
func lua_FoldCategory_setter(L *lua.LState, index int) int {
	var FoldCategory = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]*unicode.RangeTable)
	unicode.FoldCategory = FoldCategory
	return 0
}

// lua_FoldScript_getter 获取 FoldScript 字段值
// Lua 用法: local value = obj.FoldScript
func lua_FoldScript_getter(L *lua.LState) int {
	var FoldScript = converter.GoAnyToLuaValue(L, unicode.FoldScript)
	L.Push(FoldScript)
	return 1
}

// lua_FoldScript_setter 设置 FoldScript 字段值
// Lua 用法: obj.FoldScript = value
func lua_FoldScript_setter(L *lua.LState, index int) int {
	var FoldScript = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]*unicode.RangeTable)
	unicode.FoldScript = FoldScript
	return 0
}

// lua_Georgian_getter 获取 Georgian 字段值
// Lua 用法: local value = obj.Georgian
func lua_Georgian_getter(L *lua.LState) int {
	var Georgian = RangeTableToLuaValue(L, unicode.Georgian)
	L.Push(Georgian)
	return 1
}

// lua_Georgian_setter 设置 Georgian 字段值
// Lua 用法: obj.Georgian = value
func lua_Georgian_setter(L *lua.LState, index int) int {
	var Georgian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Georgian = value
	}
	unicode.Georgian = Georgian
	return 0
}

// lua_Glagolitic_getter 获取 Glagolitic 字段值
// Lua 用法: local value = obj.Glagolitic
func lua_Glagolitic_getter(L *lua.LState) int {
	var Glagolitic = RangeTableToLuaValue(L, unicode.Glagolitic)
	L.Push(Glagolitic)
	return 1
}

// lua_Glagolitic_setter 设置 Glagolitic 字段值
// Lua 用法: obj.Glagolitic = value
func lua_Glagolitic_setter(L *lua.LState, index int) int {
	var Glagolitic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Glagolitic = value
	}
	unicode.Glagolitic = Glagolitic
	return 0
}

// lua_Gothic_getter 获取 Gothic 字段值
// Lua 用法: local value = obj.Gothic
func lua_Gothic_getter(L *lua.LState) int {
	var Gothic = RangeTableToLuaValue(L, unicode.Gothic)
	L.Push(Gothic)
	return 1
}

// lua_Gothic_setter 设置 Gothic 字段值
// Lua 用法: obj.Gothic = value
func lua_Gothic_setter(L *lua.LState, index int) int {
	var Gothic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gothic = value
	}
	unicode.Gothic = Gothic
	return 0
}

// lua_Grantha_getter 获取 Grantha 字段值
// Lua 用法: local value = obj.Grantha
func lua_Grantha_getter(L *lua.LState) int {
	var Grantha = RangeTableToLuaValue(L, unicode.Grantha)
	L.Push(Grantha)
	return 1
}

// lua_Grantha_setter 设置 Grantha 字段值
// Lua 用法: obj.Grantha = value
func lua_Grantha_setter(L *lua.LState, index int) int {
	var Grantha *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Grantha = value
	}
	unicode.Grantha = Grantha
	return 0
}

// lua_GraphicRanges_getter 获取 GraphicRanges 字段值
// Lua 用法: local value = obj.GraphicRanges
func lua_GraphicRanges_getter(L *lua.LState) int {
	var GraphicRanges = L.NewTable()
	if len(unicode.GraphicRanges) > 0 {
		for _, gv := range unicode.GraphicRanges {
			var GraphicRanges_item = RangeTableToLuaValue(L, gv)
			GraphicRanges.Append(GraphicRanges_item)
		}
	}
	L.Push(GraphicRanges)
	return 1
}

// lua_GraphicRanges_setter 设置 GraphicRanges 字段值
// Lua 用法: obj.GraphicRanges = value
func lua_GraphicRanges_setter(L *lua.LState, index int) int {
	var GraphicRanges = []*unicode.RangeTable{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			GraphicRanges = append(GraphicRanges, gv)
		}
	}
	unicode.GraphicRanges = GraphicRanges
	return 0
}

// lua_Greek_getter 获取 Greek 字段值
// Lua 用法: local value = obj.Greek
func lua_Greek_getter(L *lua.LState) int {
	var Greek = RangeTableToLuaValue(L, unicode.Greek)
	L.Push(Greek)
	return 1
}

// lua_Greek_setter 设置 Greek 字段值
// Lua 用法: obj.Greek = value
func lua_Greek_setter(L *lua.LState, index int) int {
	var Greek *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Greek = value
	}
	unicode.Greek = Greek
	return 0
}

// lua_Gujarati_getter 获取 Gujarati 字段值
// Lua 用法: local value = obj.Gujarati
func lua_Gujarati_getter(L *lua.LState) int {
	var Gujarati = RangeTableToLuaValue(L, unicode.Gujarati)
	L.Push(Gujarati)
	return 1
}

// lua_Gujarati_setter 设置 Gujarati 字段值
// Lua 用法: obj.Gujarati = value
func lua_Gujarati_setter(L *lua.LState, index int) int {
	var Gujarati *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gujarati = value
	}
	unicode.Gujarati = Gujarati
	return 0
}

// lua_Gunjala_Gondi_getter 获取 Gunjala_Gondi 字段值
// Lua 用法: local value = obj.Gunjala_Gondi
func lua_Gunjala_Gondi_getter(L *lua.LState) int {
	var Gunjala_Gondi = RangeTableToLuaValue(L, unicode.Gunjala_Gondi)
	L.Push(Gunjala_Gondi)
	return 1
}

// lua_Gunjala_Gondi_setter 设置 Gunjala_Gondi 字段值
// Lua 用法: obj.Gunjala_Gondi = value
func lua_Gunjala_Gondi_setter(L *lua.LState, index int) int {
	var Gunjala_Gondi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gunjala_Gondi = value
	}
	unicode.Gunjala_Gondi = Gunjala_Gondi
	return 0
}

// lua_Gurmukhi_getter 获取 Gurmukhi 字段值
// Lua 用法: local value = obj.Gurmukhi
func lua_Gurmukhi_getter(L *lua.LState) int {
	var Gurmukhi = RangeTableToLuaValue(L, unicode.Gurmukhi)
	L.Push(Gurmukhi)
	return 1
}

// lua_Gurmukhi_setter 设置 Gurmukhi 字段值
// Lua 用法: obj.Gurmukhi = value
func lua_Gurmukhi_setter(L *lua.LState, index int) int {
	var Gurmukhi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gurmukhi = value
	}
	unicode.Gurmukhi = Gurmukhi
	return 0
}

// lua_Han_getter 获取 Han 字段值
// Lua 用法: local value = obj.Han
func lua_Han_getter(L *lua.LState) int {
	var Han = RangeTableToLuaValue(L, unicode.Han)
	L.Push(Han)
	return 1
}

// lua_Han_setter 设置 Han 字段值
// Lua 用法: obj.Han = value
func lua_Han_setter(L *lua.LState, index int) int {
	var Han *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Han = value
	}
	unicode.Han = Han
	return 0
}

// lua_Hangul_getter 获取 Hangul 字段值
// Lua 用法: local value = obj.Hangul
func lua_Hangul_getter(L *lua.LState) int {
	var Hangul = RangeTableToLuaValue(L, unicode.Hangul)
	L.Push(Hangul)
	return 1
}

// lua_Hangul_setter 设置 Hangul 字段值
// Lua 用法: obj.Hangul = value
func lua_Hangul_setter(L *lua.LState, index int) int {
	var Hangul *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hangul = value
	}
	unicode.Hangul = Hangul
	return 0
}

// lua_Hanifi_Rohingya_getter 获取 Hanifi_Rohingya 字段值
// Lua 用法: local value = obj.Hanifi_Rohingya
func lua_Hanifi_Rohingya_getter(L *lua.LState) int {
	var Hanifi_Rohingya = RangeTableToLuaValue(L, unicode.Hanifi_Rohingya)
	L.Push(Hanifi_Rohingya)
	return 1
}

// lua_Hanifi_Rohingya_setter 设置 Hanifi_Rohingya 字段值
// Lua 用法: obj.Hanifi_Rohingya = value
func lua_Hanifi_Rohingya_setter(L *lua.LState, index int) int {
	var Hanifi_Rohingya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hanifi_Rohingya = value
	}
	unicode.Hanifi_Rohingya = Hanifi_Rohingya
	return 0
}

// lua_Hanunoo_getter 获取 Hanunoo 字段值
// Lua 用法: local value = obj.Hanunoo
func lua_Hanunoo_getter(L *lua.LState) int {
	var Hanunoo = RangeTableToLuaValue(L, unicode.Hanunoo)
	L.Push(Hanunoo)
	return 1
}

// lua_Hanunoo_setter 设置 Hanunoo 字段值
// Lua 用法: obj.Hanunoo = value
func lua_Hanunoo_setter(L *lua.LState, index int) int {
	var Hanunoo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hanunoo = value
	}
	unicode.Hanunoo = Hanunoo
	return 0
}

// lua_Hatran_getter 获取 Hatran 字段值
// Lua 用法: local value = obj.Hatran
func lua_Hatran_getter(L *lua.LState) int {
	var Hatran = RangeTableToLuaValue(L, unicode.Hatran)
	L.Push(Hatran)
	return 1
}

// lua_Hatran_setter 设置 Hatran 字段值
// Lua 用法: obj.Hatran = value
func lua_Hatran_setter(L *lua.LState, index int) int {
	var Hatran *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hatran = value
	}
	unicode.Hatran = Hatran
	return 0
}

// lua_Hebrew_getter 获取 Hebrew 字段值
// Lua 用法: local value = obj.Hebrew
func lua_Hebrew_getter(L *lua.LState) int {
	var Hebrew = RangeTableToLuaValue(L, unicode.Hebrew)
	L.Push(Hebrew)
	return 1
}

// lua_Hebrew_setter 设置 Hebrew 字段值
// Lua 用法: obj.Hebrew = value
func lua_Hebrew_setter(L *lua.LState, index int) int {
	var Hebrew *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hebrew = value
	}
	unicode.Hebrew = Hebrew
	return 0
}

// lua_Hex_Digit_getter 获取 Hex_Digit 字段值
// Lua 用法: local value = obj.Hex_Digit
func lua_Hex_Digit_getter(L *lua.LState) int {
	var Hex_Digit = RangeTableToLuaValue(L, unicode.Hex_Digit)
	L.Push(Hex_Digit)
	return 1
}

// lua_Hex_Digit_setter 设置 Hex_Digit 字段值
// Lua 用法: obj.Hex_Digit = value
func lua_Hex_Digit_setter(L *lua.LState, index int) int {
	var Hex_Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hex_Digit = value
	}
	unicode.Hex_Digit = Hex_Digit
	return 0
}

// lua_Hiragana_getter 获取 Hiragana 字段值
// Lua 用法: local value = obj.Hiragana
func lua_Hiragana_getter(L *lua.LState) int {
	var Hiragana = RangeTableToLuaValue(L, unicode.Hiragana)
	L.Push(Hiragana)
	return 1
}

// lua_Hiragana_setter 设置 Hiragana 字段值
// Lua 用法: obj.Hiragana = value
func lua_Hiragana_setter(L *lua.LState, index int) int {
	var Hiragana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hiragana = value
	}
	unicode.Hiragana = Hiragana
	return 0
}

// lua_Hyphen_getter 获取 Hyphen 字段值
// Lua 用法: local value = obj.Hyphen
func lua_Hyphen_getter(L *lua.LState) int {
	var Hyphen = RangeTableToLuaValue(L, unicode.Hyphen)
	L.Push(Hyphen)
	return 1
}

// lua_Hyphen_setter 设置 Hyphen 字段值
// Lua 用法: obj.Hyphen = value
func lua_Hyphen_setter(L *lua.LState, index int) int {
	var Hyphen *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hyphen = value
	}
	unicode.Hyphen = Hyphen
	return 0
}

// lua_IDS_Binary_Operator_getter 获取 IDS_Binary_Operator 字段值
// Lua 用法: local value = obj.IDS_Binary_Operator
func lua_IDS_Binary_Operator_getter(L *lua.LState) int {
	var IDS_Binary_Operator = RangeTableToLuaValue(L, unicode.IDS_Binary_Operator)
	L.Push(IDS_Binary_Operator)
	return 1
}

// lua_IDS_Binary_Operator_setter 设置 IDS_Binary_Operator 字段值
// Lua 用法: obj.IDS_Binary_Operator = value
func lua_IDS_Binary_Operator_setter(L *lua.LState, index int) int {
	var IDS_Binary_Operator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		IDS_Binary_Operator = value
	}
	unicode.IDS_Binary_Operator = IDS_Binary_Operator
	return 0
}

// lua_IDS_Trinary_Operator_getter 获取 IDS_Trinary_Operator 字段值
// Lua 用法: local value = obj.IDS_Trinary_Operator
func lua_IDS_Trinary_Operator_getter(L *lua.LState) int {
	var IDS_Trinary_Operator = RangeTableToLuaValue(L, unicode.IDS_Trinary_Operator)
	L.Push(IDS_Trinary_Operator)
	return 1
}

// lua_IDS_Trinary_Operator_setter 设置 IDS_Trinary_Operator 字段值
// Lua 用法: obj.IDS_Trinary_Operator = value
func lua_IDS_Trinary_Operator_setter(L *lua.LState, index int) int {
	var IDS_Trinary_Operator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		IDS_Trinary_Operator = value
	}
	unicode.IDS_Trinary_Operator = IDS_Trinary_Operator
	return 0
}

// lua_Ideographic_getter 获取 Ideographic 字段值
// Lua 用法: local value = obj.Ideographic
func lua_Ideographic_getter(L *lua.LState) int {
	var Ideographic = RangeTableToLuaValue(L, unicode.Ideographic)
	L.Push(Ideographic)
	return 1
}

// lua_Ideographic_setter 设置 Ideographic 字段值
// Lua 用法: obj.Ideographic = value
func lua_Ideographic_setter(L *lua.LState, index int) int {
	var Ideographic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ideographic = value
	}
	unicode.Ideographic = Ideographic
	return 0
}

// lua_Imperial_Aramaic_getter 获取 Imperial_Aramaic 字段值
// Lua 用法: local value = obj.Imperial_Aramaic
func lua_Imperial_Aramaic_getter(L *lua.LState) int {
	var Imperial_Aramaic = RangeTableToLuaValue(L, unicode.Imperial_Aramaic)
	L.Push(Imperial_Aramaic)
	return 1
}

// lua_Imperial_Aramaic_setter 设置 Imperial_Aramaic 字段值
// Lua 用法: obj.Imperial_Aramaic = value
func lua_Imperial_Aramaic_setter(L *lua.LState, index int) int {
	var Imperial_Aramaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Imperial_Aramaic = value
	}
	unicode.Imperial_Aramaic = Imperial_Aramaic
	return 0
}

// lua_Inherited_getter 获取 Inherited 字段值
// Lua 用法: local value = obj.Inherited
func lua_Inherited_getter(L *lua.LState) int {
	var Inherited = RangeTableToLuaValue(L, unicode.Inherited)
	L.Push(Inherited)
	return 1
}

// lua_Inherited_setter 设置 Inherited 字段值
// Lua 用法: obj.Inherited = value
func lua_Inherited_setter(L *lua.LState, index int) int {
	var Inherited *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inherited = value
	}
	unicode.Inherited = Inherited
	return 0
}

// lua_Inscriptional_Pahlavi_getter 获取 Inscriptional_Pahlavi 字段值
// Lua 用法: local value = obj.Inscriptional_Pahlavi
func lua_Inscriptional_Pahlavi_getter(L *lua.LState) int {
	var Inscriptional_Pahlavi = RangeTableToLuaValue(L, unicode.Inscriptional_Pahlavi)
	L.Push(Inscriptional_Pahlavi)
	return 1
}

// lua_Inscriptional_Pahlavi_setter 设置 Inscriptional_Pahlavi 字段值
// Lua 用法: obj.Inscriptional_Pahlavi = value
func lua_Inscriptional_Pahlavi_setter(L *lua.LState, index int) int {
	var Inscriptional_Pahlavi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inscriptional_Pahlavi = value
	}
	unicode.Inscriptional_Pahlavi = Inscriptional_Pahlavi
	return 0
}

// lua_Inscriptional_Parthian_getter 获取 Inscriptional_Parthian 字段值
// Lua 用法: local value = obj.Inscriptional_Parthian
func lua_Inscriptional_Parthian_getter(L *lua.LState) int {
	var Inscriptional_Parthian = RangeTableToLuaValue(L, unicode.Inscriptional_Parthian)
	L.Push(Inscriptional_Parthian)
	return 1
}

// lua_Inscriptional_Parthian_setter 设置 Inscriptional_Parthian 字段值
// Lua 用法: obj.Inscriptional_Parthian = value
func lua_Inscriptional_Parthian_setter(L *lua.LState, index int) int {
	var Inscriptional_Parthian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inscriptional_Parthian = value
	}
	unicode.Inscriptional_Parthian = Inscriptional_Parthian
	return 0
}

// lua_Javanese_getter 获取 Javanese 字段值
// Lua 用法: local value = obj.Javanese
func lua_Javanese_getter(L *lua.LState) int {
	var Javanese = RangeTableToLuaValue(L, unicode.Javanese)
	L.Push(Javanese)
	return 1
}

// lua_Javanese_setter 设置 Javanese 字段值
// Lua 用法: obj.Javanese = value
func lua_Javanese_setter(L *lua.LState, index int) int {
	var Javanese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Javanese = value
	}
	unicode.Javanese = Javanese
	return 0
}

// lua_Join_Control_getter 获取 Join_Control 字段值
// Lua 用法: local value = obj.Join_Control
func lua_Join_Control_getter(L *lua.LState) int {
	var Join_Control = RangeTableToLuaValue(L, unicode.Join_Control)
	L.Push(Join_Control)
	return 1
}

// lua_Join_Control_setter 设置 Join_Control 字段值
// Lua 用法: obj.Join_Control = value
func lua_Join_Control_setter(L *lua.LState, index int) int {
	var Join_Control *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Join_Control = value
	}
	unicode.Join_Control = Join_Control
	return 0
}

// lua_Kaithi_getter 获取 Kaithi 字段值
// Lua 用法: local value = obj.Kaithi
func lua_Kaithi_getter(L *lua.LState) int {
	var Kaithi = RangeTableToLuaValue(L, unicode.Kaithi)
	L.Push(Kaithi)
	return 1
}

// lua_Kaithi_setter 设置 Kaithi 字段值
// Lua 用法: obj.Kaithi = value
func lua_Kaithi_setter(L *lua.LState, index int) int {
	var Kaithi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kaithi = value
	}
	unicode.Kaithi = Kaithi
	return 0
}

// lua_Kannada_getter 获取 Kannada 字段值
// Lua 用法: local value = obj.Kannada
func lua_Kannada_getter(L *lua.LState) int {
	var Kannada = RangeTableToLuaValue(L, unicode.Kannada)
	L.Push(Kannada)
	return 1
}

// lua_Kannada_setter 设置 Kannada 字段值
// Lua 用法: obj.Kannada = value
func lua_Kannada_setter(L *lua.LState, index int) int {
	var Kannada *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kannada = value
	}
	unicode.Kannada = Kannada
	return 0
}

// lua_Katakana_getter 获取 Katakana 字段值
// Lua 用法: local value = obj.Katakana
func lua_Katakana_getter(L *lua.LState) int {
	var Katakana = RangeTableToLuaValue(L, unicode.Katakana)
	L.Push(Katakana)
	return 1
}

// lua_Katakana_setter 设置 Katakana 字段值
// Lua 用法: obj.Katakana = value
func lua_Katakana_setter(L *lua.LState, index int) int {
	var Katakana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Katakana = value
	}
	unicode.Katakana = Katakana
	return 0
}

// lua_Kawi_getter 获取 Kawi 字段值
// Lua 用法: local value = obj.Kawi
func lua_Kawi_getter(L *lua.LState) int {
	var Kawi = RangeTableToLuaValue(L, unicode.Kawi)
	L.Push(Kawi)
	return 1
}

// lua_Kawi_setter 设置 Kawi 字段值
// Lua 用法: obj.Kawi = value
func lua_Kawi_setter(L *lua.LState, index int) int {
	var Kawi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kawi = value
	}
	unicode.Kawi = Kawi
	return 0
}

// lua_Kayah_Li_getter 获取 Kayah_Li 字段值
// Lua 用法: local value = obj.Kayah_Li
func lua_Kayah_Li_getter(L *lua.LState) int {
	var Kayah_Li = RangeTableToLuaValue(L, unicode.Kayah_Li)
	L.Push(Kayah_Li)
	return 1
}

// lua_Kayah_Li_setter 设置 Kayah_Li 字段值
// Lua 用法: obj.Kayah_Li = value
func lua_Kayah_Li_setter(L *lua.LState, index int) int {
	var Kayah_Li *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kayah_Li = value
	}
	unicode.Kayah_Li = Kayah_Li
	return 0
}

// lua_Kharoshthi_getter 获取 Kharoshthi 字段值
// Lua 用法: local value = obj.Kharoshthi
func lua_Kharoshthi_getter(L *lua.LState) int {
	var Kharoshthi = RangeTableToLuaValue(L, unicode.Kharoshthi)
	L.Push(Kharoshthi)
	return 1
}

// lua_Kharoshthi_setter 设置 Kharoshthi 字段值
// Lua 用法: obj.Kharoshthi = value
func lua_Kharoshthi_setter(L *lua.LState, index int) int {
	var Kharoshthi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kharoshthi = value
	}
	unicode.Kharoshthi = Kharoshthi
	return 0
}

// lua_Khitan_Small_Script_getter 获取 Khitan_Small_Script 字段值
// Lua 用法: local value = obj.Khitan_Small_Script
func lua_Khitan_Small_Script_getter(L *lua.LState) int {
	var Khitan_Small_Script = RangeTableToLuaValue(L, unicode.Khitan_Small_Script)
	L.Push(Khitan_Small_Script)
	return 1
}

// lua_Khitan_Small_Script_setter 设置 Khitan_Small_Script 字段值
// Lua 用法: obj.Khitan_Small_Script = value
func lua_Khitan_Small_Script_setter(L *lua.LState, index int) int {
	var Khitan_Small_Script *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khitan_Small_Script = value
	}
	unicode.Khitan_Small_Script = Khitan_Small_Script
	return 0
}

// lua_Khmer_getter 获取 Khmer 字段值
// Lua 用法: local value = obj.Khmer
func lua_Khmer_getter(L *lua.LState) int {
	var Khmer = RangeTableToLuaValue(L, unicode.Khmer)
	L.Push(Khmer)
	return 1
}

// lua_Khmer_setter 设置 Khmer 字段值
// Lua 用法: obj.Khmer = value
func lua_Khmer_setter(L *lua.LState, index int) int {
	var Khmer *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khmer = value
	}
	unicode.Khmer = Khmer
	return 0
}

// lua_Khojki_getter 获取 Khojki 字段值
// Lua 用法: local value = obj.Khojki
func lua_Khojki_getter(L *lua.LState) int {
	var Khojki = RangeTableToLuaValue(L, unicode.Khojki)
	L.Push(Khojki)
	return 1
}

// lua_Khojki_setter 设置 Khojki 字段值
// Lua 用法: obj.Khojki = value
func lua_Khojki_setter(L *lua.LState, index int) int {
	var Khojki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khojki = value
	}
	unicode.Khojki = Khojki
	return 0
}

// lua_Khudawadi_getter 获取 Khudawadi 字段值
// Lua 用法: local value = obj.Khudawadi
func lua_Khudawadi_getter(L *lua.LState) int {
	var Khudawadi = RangeTableToLuaValue(L, unicode.Khudawadi)
	L.Push(Khudawadi)
	return 1
}

// lua_Khudawadi_setter 设置 Khudawadi 字段值
// Lua 用法: obj.Khudawadi = value
func lua_Khudawadi_setter(L *lua.LState, index int) int {
	var Khudawadi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khudawadi = value
	}
	unicode.Khudawadi = Khudawadi
	return 0
}

// lua_L_getter 获取 L 字段值
// Lua 用法: local value = obj.L
func lua_L_getter(L *lua.LState) int {
	var _L = RangeTableToLuaValue(L, unicode.L)
	L.Push(_L)
	return 1
}

// lua_L_setter 设置 L 字段值
// Lua 用法: obj.L = value
func lua_L_setter(L *lua.LState, index int) int {
	var _L *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		_L = value
	}
	unicode.L = _L
	return 0
}

// lua_Lao_getter 获取 Lao 字段值
// Lua 用法: local value = obj.Lao
func lua_Lao_getter(L *lua.LState) int {
	var Lao = RangeTableToLuaValue(L, unicode.Lao)
	L.Push(Lao)
	return 1
}

// lua_Lao_setter 设置 Lao 字段值
// Lua 用法: obj.Lao = value
func lua_Lao_setter(L *lua.LState, index int) int {
	var Lao *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lao = value
	}
	unicode.Lao = Lao
	return 0
}

// lua_Latin_getter 获取 Latin 字段值
// Lua 用法: local value = obj.Latin
func lua_Latin_getter(L *lua.LState) int {
	var Latin = RangeTableToLuaValue(L, unicode.Latin)
	L.Push(Latin)
	return 1
}

// lua_Latin_setter 设置 Latin 字段值
// Lua 用法: obj.Latin = value
func lua_Latin_setter(L *lua.LState, index int) int {
	var Latin *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Latin = value
	}
	unicode.Latin = Latin
	return 0
}

// lua_Lepcha_getter 获取 Lepcha 字段值
// Lua 用法: local value = obj.Lepcha
func lua_Lepcha_getter(L *lua.LState) int {
	var Lepcha = RangeTableToLuaValue(L, unicode.Lepcha)
	L.Push(Lepcha)
	return 1
}

// lua_Lepcha_setter 设置 Lepcha 字段值
// Lua 用法: obj.Lepcha = value
func lua_Lepcha_setter(L *lua.LState, index int) int {
	var Lepcha *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lepcha = value
	}
	unicode.Lepcha = Lepcha
	return 0
}

// lua_Letter_getter 获取 Letter 字段值
// Lua 用法: local value = obj.Letter
func lua_Letter_getter(L *lua.LState) int {
	var Letter = RangeTableToLuaValue(L, unicode.Letter)
	L.Push(Letter)
	return 1
}

// lua_Letter_setter 设置 Letter 字段值
// Lua 用法: obj.Letter = value
func lua_Letter_setter(L *lua.LState, index int) int {
	var Letter *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Letter = value
	}
	unicode.Letter = Letter
	return 0
}

// lua_Limbu_getter 获取 Limbu 字段值
// Lua 用法: local value = obj.Limbu
func lua_Limbu_getter(L *lua.LState) int {
	var Limbu = RangeTableToLuaValue(L, unicode.Limbu)
	L.Push(Limbu)
	return 1
}

// lua_Limbu_setter 设置 Limbu 字段值
// Lua 用法: obj.Limbu = value
func lua_Limbu_setter(L *lua.LState, index int) int {
	var Limbu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Limbu = value
	}
	unicode.Limbu = Limbu
	return 0
}

// lua_Linear_A_getter 获取 Linear_A 字段值
// Lua 用法: local value = obj.Linear_A
func lua_Linear_A_getter(L *lua.LState) int {
	var Linear_A = RangeTableToLuaValue(L, unicode.Linear_A)
	L.Push(Linear_A)
	return 1
}

// lua_Linear_A_setter 设置 Linear_A 字段值
// Lua 用法: obj.Linear_A = value
func lua_Linear_A_setter(L *lua.LState, index int) int {
	var Linear_A *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Linear_A = value
	}
	unicode.Linear_A = Linear_A
	return 0
}

// lua_Linear_B_getter 获取 Linear_B 字段值
// Lua 用法: local value = obj.Linear_B
func lua_Linear_B_getter(L *lua.LState) int {
	var Linear_B = RangeTableToLuaValue(L, unicode.Linear_B)
	L.Push(Linear_B)
	return 1
}

// lua_Linear_B_setter 设置 Linear_B 字段值
// Lua 用法: obj.Linear_B = value
func lua_Linear_B_setter(L *lua.LState, index int) int {
	var Linear_B *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Linear_B = value
	}
	unicode.Linear_B = Linear_B
	return 0
}

// lua_Lisu_getter 获取 Lisu 字段值
// Lua 用法: local value = obj.Lisu
func lua_Lisu_getter(L *lua.LState) int {
	var Lisu = RangeTableToLuaValue(L, unicode.Lisu)
	L.Push(Lisu)
	return 1
}

// lua_Lisu_setter 设置 Lisu 字段值
// Lua 用法: obj.Lisu = value
func lua_Lisu_setter(L *lua.LState, index int) int {
	var Lisu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lisu = value
	}
	unicode.Lisu = Lisu
	return 0
}

// lua_Ll_getter 获取 Ll 字段值
// Lua 用法: local value = obj.Ll
func lua_Ll_getter(L *lua.LState) int {
	var Ll = RangeTableToLuaValue(L, unicode.Ll)
	L.Push(Ll)
	return 1
}

// lua_Ll_setter 设置 Ll 字段值
// Lua 用法: obj.Ll = value
func lua_Ll_setter(L *lua.LState, index int) int {
	var Ll *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ll = value
	}
	unicode.Ll = Ll
	return 0
}

// lua_Lm_getter 获取 Lm 字段值
// Lua 用法: local value = obj.Lm
func lua_Lm_getter(L *lua.LState) int {
	var Lm = RangeTableToLuaValue(L, unicode.Lm)
	L.Push(Lm)
	return 1
}

// lua_Lm_setter 设置 Lm 字段值
// Lua 用法: obj.Lm = value
func lua_Lm_setter(L *lua.LState, index int) int {
	var Lm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lm = value
	}
	unicode.Lm = Lm
	return 0
}

// lua_Lo_getter 获取 Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Lo_getter(L *lua.LState) int {
	var Lo = RangeTableToLuaValue(L, unicode.Lo)
	L.Push(Lo)
	return 1
}

// lua_Lo_setter 设置 Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Lo_setter(L *lua.LState, index int) int {
	var Lo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lo = value
	}
	unicode.Lo = Lo
	return 0
}

// lua_Logical_Order_Exception_getter 获取 Logical_Order_Exception 字段值
// Lua 用法: local value = obj.Logical_Order_Exception
func lua_Logical_Order_Exception_getter(L *lua.LState) int {
	var Logical_Order_Exception = RangeTableToLuaValue(L, unicode.Logical_Order_Exception)
	L.Push(Logical_Order_Exception)
	return 1
}

// lua_Logical_Order_Exception_setter 设置 Logical_Order_Exception 字段值
// Lua 用法: obj.Logical_Order_Exception = value
func lua_Logical_Order_Exception_setter(L *lua.LState, index int) int {
	var Logical_Order_Exception *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Logical_Order_Exception = value
	}
	unicode.Logical_Order_Exception = Logical_Order_Exception
	return 0
}

// lua_Lower_getter 获取 Lower 字段值
// Lua 用法: local value = obj.Lower
func lua_Lower_getter(L *lua.LState) int {
	var Lower = RangeTableToLuaValue(L, unicode.Lower)
	L.Push(Lower)
	return 1
}

// lua_Lower_setter 设置 Lower 字段值
// Lua 用法: obj.Lower = value
func lua_Lower_setter(L *lua.LState, index int) int {
	var Lower *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lower = value
	}
	unicode.Lower = Lower
	return 0
}

// lua_Lt_getter 获取 Lt 字段值
// Lua 用法: local value = obj.Lt
func lua_Lt_getter(L *lua.LState) int {
	var Lt = RangeTableToLuaValue(L, unicode.Lt)
	L.Push(Lt)
	return 1
}

// lua_Lt_setter 设置 Lt 字段值
// Lua 用法: obj.Lt = value
func lua_Lt_setter(L *lua.LState, index int) int {
	var Lt *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lt = value
	}
	unicode.Lt = Lt
	return 0
}

// lua_Lu_getter 获取 Lu 字段值
// Lua 用法: local value = obj.Lu
func lua_Lu_getter(L *lua.LState) int {
	var Lu = RangeTableToLuaValue(L, unicode.Lu)
	L.Push(Lu)
	return 1
}

// lua_Lu_setter 设置 Lu 字段值
// Lua 用法: obj.Lu = value
func lua_Lu_setter(L *lua.LState, index int) int {
	var Lu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lu = value
	}
	unicode.Lu = Lu
	return 0
}

// lua_Lycian_getter 获取 Lycian 字段值
// Lua 用法: local value = obj.Lycian
func lua_Lycian_getter(L *lua.LState) int {
	var Lycian = RangeTableToLuaValue(L, unicode.Lycian)
	L.Push(Lycian)
	return 1
}

// lua_Lycian_setter 设置 Lycian 字段值
// Lua 用法: obj.Lycian = value
func lua_Lycian_setter(L *lua.LState, index int) int {
	var Lycian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lycian = value
	}
	unicode.Lycian = Lycian
	return 0
}

// lua_Lydian_getter 获取 Lydian 字段值
// Lua 用法: local value = obj.Lydian
func lua_Lydian_getter(L *lua.LState) int {
	var Lydian = RangeTableToLuaValue(L, unicode.Lydian)
	L.Push(Lydian)
	return 1
}

// lua_Lydian_setter 设置 Lydian 字段值
// Lua 用法: obj.Lydian = value
func lua_Lydian_setter(L *lua.LState, index int) int {
	var Lydian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lydian = value
	}
	unicode.Lydian = Lydian
	return 0
}

// lua_M_getter 获取 M 字段值
// Lua 用法: local value = obj.M
func lua_M_getter(L *lua.LState) int {
	var M = RangeTableToLuaValue(L, unicode.M)
	L.Push(M)
	return 1
}

// lua_M_setter 设置 M 字段值
// Lua 用法: obj.M = value
func lua_M_setter(L *lua.LState, index int) int {
	var M *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		M = value
	}
	unicode.M = M
	return 0
}

// lua_Mahajani_getter 获取 Mahajani 字段值
// Lua 用法: local value = obj.Mahajani
func lua_Mahajani_getter(L *lua.LState) int {
	var Mahajani = RangeTableToLuaValue(L, unicode.Mahajani)
	L.Push(Mahajani)
	return 1
}

// lua_Mahajani_setter 设置 Mahajani 字段值
// Lua 用法: obj.Mahajani = value
func lua_Mahajani_setter(L *lua.LState, index int) int {
	var Mahajani *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mahajani = value
	}
	unicode.Mahajani = Mahajani
	return 0
}

// lua_Makasar_getter 获取 Makasar 字段值
// Lua 用法: local value = obj.Makasar
func lua_Makasar_getter(L *lua.LState) int {
	var Makasar = RangeTableToLuaValue(L, unicode.Makasar)
	L.Push(Makasar)
	return 1
}

// lua_Makasar_setter 设置 Makasar 字段值
// Lua 用法: obj.Makasar = value
func lua_Makasar_setter(L *lua.LState, index int) int {
	var Makasar *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Makasar = value
	}
	unicode.Makasar = Makasar
	return 0
}

// lua_Malayalam_getter 获取 Malayalam 字段值
// Lua 用法: local value = obj.Malayalam
func lua_Malayalam_getter(L *lua.LState) int {
	var Malayalam = RangeTableToLuaValue(L, unicode.Malayalam)
	L.Push(Malayalam)
	return 1
}

// lua_Malayalam_setter 设置 Malayalam 字段值
// Lua 用法: obj.Malayalam = value
func lua_Malayalam_setter(L *lua.LState, index int) int {
	var Malayalam *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Malayalam = value
	}
	unicode.Malayalam = Malayalam
	return 0
}

// lua_Mandaic_getter 获取 Mandaic 字段值
// Lua 用法: local value = obj.Mandaic
func lua_Mandaic_getter(L *lua.LState) int {
	var Mandaic = RangeTableToLuaValue(L, unicode.Mandaic)
	L.Push(Mandaic)
	return 1
}

// lua_Mandaic_setter 设置 Mandaic 字段值
// Lua 用法: obj.Mandaic = value
func lua_Mandaic_setter(L *lua.LState, index int) int {
	var Mandaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mandaic = value
	}
	unicode.Mandaic = Mandaic
	return 0
}

// lua_Manichaean_getter 获取 Manichaean 字段值
// Lua 用法: local value = obj.Manichaean
func lua_Manichaean_getter(L *lua.LState) int {
	var Manichaean = RangeTableToLuaValue(L, unicode.Manichaean)
	L.Push(Manichaean)
	return 1
}

// lua_Manichaean_setter 设置 Manichaean 字段值
// Lua 用法: obj.Manichaean = value
func lua_Manichaean_setter(L *lua.LState, index int) int {
	var Manichaean *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Manichaean = value
	}
	unicode.Manichaean = Manichaean
	return 0
}

// lua_Marchen_getter 获取 Marchen 字段值
// Lua 用法: local value = obj.Marchen
func lua_Marchen_getter(L *lua.LState) int {
	var Marchen = RangeTableToLuaValue(L, unicode.Marchen)
	L.Push(Marchen)
	return 1
}

// lua_Marchen_setter 设置 Marchen 字段值
// Lua 用法: obj.Marchen = value
func lua_Marchen_setter(L *lua.LState, index int) int {
	var Marchen *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Marchen = value
	}
	unicode.Marchen = Marchen
	return 0
}

// lua_Mark_getter 获取 Mark 字段值
// Lua 用法: local value = obj.Mark
func lua_Mark_getter(L *lua.LState) int {
	var Mark = RangeTableToLuaValue(L, unicode.Mark)
	L.Push(Mark)
	return 1
}

// lua_Mark_setter 设置 Mark 字段值
// Lua 用法: obj.Mark = value
func lua_Mark_setter(L *lua.LState, index int) int {
	var Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mark = value
	}
	unicode.Mark = Mark
	return 0
}

// lua_Masaram_Gondi_getter 获取 Masaram_Gondi 字段值
// Lua 用法: local value = obj.Masaram_Gondi
func lua_Masaram_Gondi_getter(L *lua.LState) int {
	var Masaram_Gondi = RangeTableToLuaValue(L, unicode.Masaram_Gondi)
	L.Push(Masaram_Gondi)
	return 1
}

// lua_Masaram_Gondi_setter 设置 Masaram_Gondi 字段值
// Lua 用法: obj.Masaram_Gondi = value
func lua_Masaram_Gondi_setter(L *lua.LState, index int) int {
	var Masaram_Gondi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Masaram_Gondi = value
	}
	unicode.Masaram_Gondi = Masaram_Gondi
	return 0
}

// lua_Mc_getter 获取 Mc 字段值
// Lua 用法: local value = obj.Mc
func lua_Mc_getter(L *lua.LState) int {
	var Mc = RangeTableToLuaValue(L, unicode.Mc)
	L.Push(Mc)
	return 1
}

// lua_Mc_setter 设置 Mc 字段值
// Lua 用法: obj.Mc = value
func lua_Mc_setter(L *lua.LState, index int) int {
	var Mc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mc = value
	}
	unicode.Mc = Mc
	return 0
}

// lua_Me_getter 获取 Me 字段值
// Lua 用法: local value = obj.Me
func lua_Me_getter(L *lua.LState) int {
	var Me = RangeTableToLuaValue(L, unicode.Me)
	L.Push(Me)
	return 1
}

// lua_Me_setter 设置 Me 字段值
// Lua 用法: obj.Me = value
func lua_Me_setter(L *lua.LState, index int) int {
	var Me *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Me = value
	}
	unicode.Me = Me
	return 0
}

// lua_Medefaidrin_getter 获取 Medefaidrin 字段值
// Lua 用法: local value = obj.Medefaidrin
func lua_Medefaidrin_getter(L *lua.LState) int {
	var Medefaidrin = RangeTableToLuaValue(L, unicode.Medefaidrin)
	L.Push(Medefaidrin)
	return 1
}

// lua_Medefaidrin_setter 设置 Medefaidrin 字段值
// Lua 用法: obj.Medefaidrin = value
func lua_Medefaidrin_setter(L *lua.LState, index int) int {
	var Medefaidrin *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Medefaidrin = value
	}
	unicode.Medefaidrin = Medefaidrin
	return 0
}

// lua_Meetei_Mayek_getter 获取 Meetei_Mayek 字段值
// Lua 用法: local value = obj.Meetei_Mayek
func lua_Meetei_Mayek_getter(L *lua.LState) int {
	var Meetei_Mayek = RangeTableToLuaValue(L, unicode.Meetei_Mayek)
	L.Push(Meetei_Mayek)
	return 1
}

// lua_Meetei_Mayek_setter 设置 Meetei_Mayek 字段值
// Lua 用法: obj.Meetei_Mayek = value
func lua_Meetei_Mayek_setter(L *lua.LState, index int) int {
	var Meetei_Mayek *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meetei_Mayek = value
	}
	unicode.Meetei_Mayek = Meetei_Mayek
	return 0
}

// lua_Mende_Kikakui_getter 获取 Mende_Kikakui 字段值
// Lua 用法: local value = obj.Mende_Kikakui
func lua_Mende_Kikakui_getter(L *lua.LState) int {
	var Mende_Kikakui = RangeTableToLuaValue(L, unicode.Mende_Kikakui)
	L.Push(Mende_Kikakui)
	return 1
}

// lua_Mende_Kikakui_setter 设置 Mende_Kikakui 字段值
// Lua 用法: obj.Mende_Kikakui = value
func lua_Mende_Kikakui_setter(L *lua.LState, index int) int {
	var Mende_Kikakui *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mende_Kikakui = value
	}
	unicode.Mende_Kikakui = Mende_Kikakui
	return 0
}

// lua_Meroitic_Cursive_getter 获取 Meroitic_Cursive 字段值
// Lua 用法: local value = obj.Meroitic_Cursive
func lua_Meroitic_Cursive_getter(L *lua.LState) int {
	var Meroitic_Cursive = RangeTableToLuaValue(L, unicode.Meroitic_Cursive)
	L.Push(Meroitic_Cursive)
	return 1
}

// lua_Meroitic_Cursive_setter 设置 Meroitic_Cursive 字段值
// Lua 用法: obj.Meroitic_Cursive = value
func lua_Meroitic_Cursive_setter(L *lua.LState, index int) int {
	var Meroitic_Cursive *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meroitic_Cursive = value
	}
	unicode.Meroitic_Cursive = Meroitic_Cursive
	return 0
}

// lua_Meroitic_Hieroglyphs_getter 获取 Meroitic_Hieroglyphs 字段值
// Lua 用法: local value = obj.Meroitic_Hieroglyphs
func lua_Meroitic_Hieroglyphs_getter(L *lua.LState) int {
	var Meroitic_Hieroglyphs = RangeTableToLuaValue(L, unicode.Meroitic_Hieroglyphs)
	L.Push(Meroitic_Hieroglyphs)
	return 1
}

// lua_Meroitic_Hieroglyphs_setter 设置 Meroitic_Hieroglyphs 字段值
// Lua 用法: obj.Meroitic_Hieroglyphs = value
func lua_Meroitic_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Meroitic_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meroitic_Hieroglyphs = value
	}
	unicode.Meroitic_Hieroglyphs = Meroitic_Hieroglyphs
	return 0
}

// lua_Miao_getter 获取 Miao 字段值
// Lua 用法: local value = obj.Miao
func lua_Miao_getter(L *lua.LState) int {
	var Miao = RangeTableToLuaValue(L, unicode.Miao)
	L.Push(Miao)
	return 1
}

// lua_Miao_setter 设置 Miao 字段值
// Lua 用法: obj.Miao = value
func lua_Miao_setter(L *lua.LState, index int) int {
	var Miao *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Miao = value
	}
	unicode.Miao = Miao
	return 0
}

// lua_Mn_getter 获取 Mn 字段值
// Lua 用法: local value = obj.Mn
func lua_Mn_getter(L *lua.LState) int {
	var Mn = RangeTableToLuaValue(L, unicode.Mn)
	L.Push(Mn)
	return 1
}

// lua_Mn_setter 设置 Mn 字段值
// Lua 用法: obj.Mn = value
func lua_Mn_setter(L *lua.LState, index int) int {
	var Mn *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mn = value
	}
	unicode.Mn = Mn
	return 0
}

// lua_Modi_getter 获取 Modi 字段值
// Lua 用法: local value = obj.Modi
func lua_Modi_getter(L *lua.LState) int {
	var Modi = RangeTableToLuaValue(L, unicode.Modi)
	L.Push(Modi)
	return 1
}

// lua_Modi_setter 设置 Modi 字段值
// Lua 用法: obj.Modi = value
func lua_Modi_setter(L *lua.LState, index int) int {
	var Modi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Modi = value
	}
	unicode.Modi = Modi
	return 0
}

// lua_Mongolian_getter 获取 Mongolian 字段值
// Lua 用法: local value = obj.Mongolian
func lua_Mongolian_getter(L *lua.LState) int {
	var Mongolian = RangeTableToLuaValue(L, unicode.Mongolian)
	L.Push(Mongolian)
	return 1
}

// lua_Mongolian_setter 设置 Mongolian 字段值
// Lua 用法: obj.Mongolian = value
func lua_Mongolian_setter(L *lua.LState, index int) int {
	var Mongolian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mongolian = value
	}
	unicode.Mongolian = Mongolian
	return 0
}

// lua_Mro_getter 获取 Mro 字段值
// Lua 用法: local value = obj.Mro
func lua_Mro_getter(L *lua.LState) int {
	var Mro = RangeTableToLuaValue(L, unicode.Mro)
	L.Push(Mro)
	return 1
}

// lua_Mro_setter 设置 Mro 字段值
// Lua 用法: obj.Mro = value
func lua_Mro_setter(L *lua.LState, index int) int {
	var Mro *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mro = value
	}
	unicode.Mro = Mro
	return 0
}

// lua_Multani_getter 获取 Multani 字段值
// Lua 用法: local value = obj.Multani
func lua_Multani_getter(L *lua.LState) int {
	var Multani = RangeTableToLuaValue(L, unicode.Multani)
	L.Push(Multani)
	return 1
}

// lua_Multani_setter 设置 Multani 字段值
// Lua 用法: obj.Multani = value
func lua_Multani_setter(L *lua.LState, index int) int {
	var Multani *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Multani = value
	}
	unicode.Multani = Multani
	return 0
}

// lua_Myanmar_getter 获取 Myanmar 字段值
// Lua 用法: local value = obj.Myanmar
func lua_Myanmar_getter(L *lua.LState) int {
	var Myanmar = RangeTableToLuaValue(L, unicode.Myanmar)
	L.Push(Myanmar)
	return 1
}

// lua_Myanmar_setter 设置 Myanmar 字段值
// Lua 用法: obj.Myanmar = value
func lua_Myanmar_setter(L *lua.LState, index int) int {
	var Myanmar *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Myanmar = value
	}
	unicode.Myanmar = Myanmar
	return 0
}

// lua_N_getter 获取 N 字段值
// Lua 用法: local value = obj.N
func lua_N_getter(L *lua.LState) int {
	var N = RangeTableToLuaValue(L, unicode.N)
	L.Push(N)
	return 1
}

// lua_N_setter 设置 N 字段值
// Lua 用法: obj.N = value
func lua_N_setter(L *lua.LState, index int) int {
	var N *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		N = value
	}
	unicode.N = N
	return 0
}

// lua_Nabataean_getter 获取 Nabataean 字段值
// Lua 用法: local value = obj.Nabataean
func lua_Nabataean_getter(L *lua.LState) int {
	var Nabataean = RangeTableToLuaValue(L, unicode.Nabataean)
	L.Push(Nabataean)
	return 1
}

// lua_Nabataean_setter 设置 Nabataean 字段值
// Lua 用法: obj.Nabataean = value
func lua_Nabataean_setter(L *lua.LState, index int) int {
	var Nabataean *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nabataean = value
	}
	unicode.Nabataean = Nabataean
	return 0
}

// lua_Nag_Mundari_getter 获取 Nag_Mundari 字段值
// Lua 用法: local value = obj.Nag_Mundari
func lua_Nag_Mundari_getter(L *lua.LState) int {
	var Nag_Mundari = RangeTableToLuaValue(L, unicode.Nag_Mundari)
	L.Push(Nag_Mundari)
	return 1
}

// lua_Nag_Mundari_setter 设置 Nag_Mundari 字段值
// Lua 用法: obj.Nag_Mundari = value
func lua_Nag_Mundari_setter(L *lua.LState, index int) int {
	var Nag_Mundari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nag_Mundari = value
	}
	unicode.Nag_Mundari = Nag_Mundari
	return 0
}

// lua_Nandinagari_getter 获取 Nandinagari 字段值
// Lua 用法: local value = obj.Nandinagari
func lua_Nandinagari_getter(L *lua.LState) int {
	var Nandinagari = RangeTableToLuaValue(L, unicode.Nandinagari)
	L.Push(Nandinagari)
	return 1
}

// lua_Nandinagari_setter 设置 Nandinagari 字段值
// Lua 用法: obj.Nandinagari = value
func lua_Nandinagari_setter(L *lua.LState, index int) int {
	var Nandinagari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nandinagari = value
	}
	unicode.Nandinagari = Nandinagari
	return 0
}

// lua_Nd_getter 获取 Nd 字段值
// Lua 用法: local value = obj.Nd
func lua_Nd_getter(L *lua.LState) int {
	var Nd = RangeTableToLuaValue(L, unicode.Nd)
	L.Push(Nd)
	return 1
}

// lua_Nd_setter 设置 Nd 字段值
// Lua 用法: obj.Nd = value
func lua_Nd_setter(L *lua.LState, index int) int {
	var Nd *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nd = value
	}
	unicode.Nd = Nd
	return 0
}

// lua_New_Tai_Lue_getter 获取 New_Tai_Lue 字段值
// Lua 用法: local value = obj.New_Tai_Lue
func lua_New_Tai_Lue_getter(L *lua.LState) int {
	var New_Tai_Lue = RangeTableToLuaValue(L, unicode.New_Tai_Lue)
	L.Push(New_Tai_Lue)
	return 1
}

// lua_New_Tai_Lue_setter 设置 New_Tai_Lue 字段值
// Lua 用法: obj.New_Tai_Lue = value
func lua_New_Tai_Lue_setter(L *lua.LState, index int) int {
	var New_Tai_Lue *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		New_Tai_Lue = value
	}
	unicode.New_Tai_Lue = New_Tai_Lue
	return 0
}

// lua_Newa_getter 获取 Newa 字段值
// Lua 用法: local value = obj.Newa
func lua_Newa_getter(L *lua.LState) int {
	var Newa = RangeTableToLuaValue(L, unicode.Newa)
	L.Push(Newa)
	return 1
}

// lua_Newa_setter 设置 Newa 字段值
// Lua 用法: obj.Newa = value
func lua_Newa_setter(L *lua.LState, index int) int {
	var Newa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Newa = value
	}
	unicode.Newa = Newa
	return 0
}

// lua_Nko_getter 获取 Nko 字段值
// Lua 用法: local value = obj.Nko
func lua_Nko_getter(L *lua.LState) int {
	var Nko = RangeTableToLuaValue(L, unicode.Nko)
	L.Push(Nko)
	return 1
}

// lua_Nko_setter 设置 Nko 字段值
// Lua 用法: obj.Nko = value
func lua_Nko_setter(L *lua.LState, index int) int {
	var Nko *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nko = value
	}
	unicode.Nko = Nko
	return 0
}

// lua_Nl_getter 获取 Nl 字段值
// Lua 用法: local value = obj.Nl
func lua_Nl_getter(L *lua.LState) int {
	var Nl = RangeTableToLuaValue(L, unicode.Nl)
	L.Push(Nl)
	return 1
}

// lua_Nl_setter 设置 Nl 字段值
// Lua 用法: obj.Nl = value
func lua_Nl_setter(L *lua.LState, index int) int {
	var Nl *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nl = value
	}
	unicode.Nl = Nl
	return 0
}

// lua_No_getter 获取 No 字段值
// Lua 用法: local value = obj.No
func lua_No_getter(L *lua.LState) int {
	var No = RangeTableToLuaValue(L, unicode.No)
	L.Push(No)
	return 1
}

// lua_No_setter 设置 No 字段值
// Lua 用法: obj.No = value
func lua_No_setter(L *lua.LState, index int) int {
	var No *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		No = value
	}
	unicode.No = No
	return 0
}

// lua_Noncharacter_Code_Point_getter 获取 Noncharacter_Code_Point 字段值
// Lua 用法: local value = obj.Noncharacter_Code_Point
func lua_Noncharacter_Code_Point_getter(L *lua.LState) int {
	var Noncharacter_Code_Point = RangeTableToLuaValue(L, unicode.Noncharacter_Code_Point)
	L.Push(Noncharacter_Code_Point)
	return 1
}

// lua_Noncharacter_Code_Point_setter 设置 Noncharacter_Code_Point 字段值
// Lua 用法: obj.Noncharacter_Code_Point = value
func lua_Noncharacter_Code_Point_setter(L *lua.LState, index int) int {
	var Noncharacter_Code_Point *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Noncharacter_Code_Point = value
	}
	unicode.Noncharacter_Code_Point = Noncharacter_Code_Point
	return 0
}

// lua_Number_getter 获取 Number 字段值
// Lua 用法: local value = obj.Number
func lua_Number_getter(L *lua.LState) int {
	var Number = RangeTableToLuaValue(L, unicode.Number)
	L.Push(Number)
	return 1
}

// lua_Number_setter 设置 Number 字段值
// Lua 用法: obj.Number = value
func lua_Number_setter(L *lua.LState, index int) int {
	var Number *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Number = value
	}
	unicode.Number = Number
	return 0
}

// lua_Nushu_getter 获取 Nushu 字段值
// Lua 用法: local value = obj.Nushu
func lua_Nushu_getter(L *lua.LState) int {
	var Nushu = RangeTableToLuaValue(L, unicode.Nushu)
	L.Push(Nushu)
	return 1
}

// lua_Nushu_setter 设置 Nushu 字段值
// Lua 用法: obj.Nushu = value
func lua_Nushu_setter(L *lua.LState, index int) int {
	var Nushu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nushu = value
	}
	unicode.Nushu = Nushu
	return 0
}

// lua_Nyiakeng_Puachue_Hmong_getter 获取 Nyiakeng_Puachue_Hmong 字段值
// Lua 用法: local value = obj.Nyiakeng_Puachue_Hmong
func lua_Nyiakeng_Puachue_Hmong_getter(L *lua.LState) int {
	var Nyiakeng_Puachue_Hmong = RangeTableToLuaValue(L, unicode.Nyiakeng_Puachue_Hmong)
	L.Push(Nyiakeng_Puachue_Hmong)
	return 1
}

// lua_Nyiakeng_Puachue_Hmong_setter 设置 Nyiakeng_Puachue_Hmong 字段值
// Lua 用法: obj.Nyiakeng_Puachue_Hmong = value
func lua_Nyiakeng_Puachue_Hmong_setter(L *lua.LState, index int) int {
	var Nyiakeng_Puachue_Hmong *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nyiakeng_Puachue_Hmong = value
	}
	unicode.Nyiakeng_Puachue_Hmong = Nyiakeng_Puachue_Hmong
	return 0
}

// lua_Ogham_getter 获取 Ogham 字段值
// Lua 用法: local value = obj.Ogham
func lua_Ogham_getter(L *lua.LState) int {
	var Ogham = RangeTableToLuaValue(L, unicode.Ogham)
	L.Push(Ogham)
	return 1
}

// lua_Ogham_setter 设置 Ogham 字段值
// Lua 用法: obj.Ogham = value
func lua_Ogham_setter(L *lua.LState, index int) int {
	var Ogham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ogham = value
	}
	unicode.Ogham = Ogham
	return 0
}

// lua_Ol_Chiki_getter 获取 Ol_Chiki 字段值
// Lua 用法: local value = obj.Ol_Chiki
func lua_Ol_Chiki_getter(L *lua.LState) int {
	var Ol_Chiki = RangeTableToLuaValue(L, unicode.Ol_Chiki)
	L.Push(Ol_Chiki)
	return 1
}

// lua_Ol_Chiki_setter 设置 Ol_Chiki 字段值
// Lua 用法: obj.Ol_Chiki = value
func lua_Ol_Chiki_setter(L *lua.LState, index int) int {
	var Ol_Chiki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ol_Chiki = value
	}
	unicode.Ol_Chiki = Ol_Chiki
	return 0
}

// lua_Old_Hungarian_getter 获取 Old_Hungarian 字段值
// Lua 用法: local value = obj.Old_Hungarian
func lua_Old_Hungarian_getter(L *lua.LState) int {
	var Old_Hungarian = RangeTableToLuaValue(L, unicode.Old_Hungarian)
	L.Push(Old_Hungarian)
	return 1
}

// lua_Old_Hungarian_setter 设置 Old_Hungarian 字段值
// Lua 用法: obj.Old_Hungarian = value
func lua_Old_Hungarian_setter(L *lua.LState, index int) int {
	var Old_Hungarian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Hungarian = value
	}
	unicode.Old_Hungarian = Old_Hungarian
	return 0
}

// lua_Old_Italic_getter 获取 Old_Italic 字段值
// Lua 用法: local value = obj.Old_Italic
func lua_Old_Italic_getter(L *lua.LState) int {
	var Old_Italic = RangeTableToLuaValue(L, unicode.Old_Italic)
	L.Push(Old_Italic)
	return 1
}

// lua_Old_Italic_setter 设置 Old_Italic 字段值
// Lua 用法: obj.Old_Italic = value
func lua_Old_Italic_setter(L *lua.LState, index int) int {
	var Old_Italic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Italic = value
	}
	unicode.Old_Italic = Old_Italic
	return 0
}

// lua_Old_North_Arabian_getter 获取 Old_North_Arabian 字段值
// Lua 用法: local value = obj.Old_North_Arabian
func lua_Old_North_Arabian_getter(L *lua.LState) int {
	var Old_North_Arabian = RangeTableToLuaValue(L, unicode.Old_North_Arabian)
	L.Push(Old_North_Arabian)
	return 1
}

// lua_Old_North_Arabian_setter 设置 Old_North_Arabian 字段值
// Lua 用法: obj.Old_North_Arabian = value
func lua_Old_North_Arabian_setter(L *lua.LState, index int) int {
	var Old_North_Arabian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_North_Arabian = value
	}
	unicode.Old_North_Arabian = Old_North_Arabian
	return 0
}

// lua_Old_Permic_getter 获取 Old_Permic 字段值
// Lua 用法: local value = obj.Old_Permic
func lua_Old_Permic_getter(L *lua.LState) int {
	var Old_Permic = RangeTableToLuaValue(L, unicode.Old_Permic)
	L.Push(Old_Permic)
	return 1
}

// lua_Old_Permic_setter 设置 Old_Permic 字段值
// Lua 用法: obj.Old_Permic = value
func lua_Old_Permic_setter(L *lua.LState, index int) int {
	var Old_Permic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Permic = value
	}
	unicode.Old_Permic = Old_Permic
	return 0
}

// lua_Old_Persian_getter 获取 Old_Persian 字段值
// Lua 用法: local value = obj.Old_Persian
func lua_Old_Persian_getter(L *lua.LState) int {
	var Old_Persian = RangeTableToLuaValue(L, unicode.Old_Persian)
	L.Push(Old_Persian)
	return 1
}

// lua_Old_Persian_setter 设置 Old_Persian 字段值
// Lua 用法: obj.Old_Persian = value
func lua_Old_Persian_setter(L *lua.LState, index int) int {
	var Old_Persian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Persian = value
	}
	unicode.Old_Persian = Old_Persian
	return 0
}

// lua_Old_Sogdian_getter 获取 Old_Sogdian 字段值
// Lua 用法: local value = obj.Old_Sogdian
func lua_Old_Sogdian_getter(L *lua.LState) int {
	var Old_Sogdian = RangeTableToLuaValue(L, unicode.Old_Sogdian)
	L.Push(Old_Sogdian)
	return 1
}

// lua_Old_Sogdian_setter 设置 Old_Sogdian 字段值
// Lua 用法: obj.Old_Sogdian = value
func lua_Old_Sogdian_setter(L *lua.LState, index int) int {
	var Old_Sogdian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Sogdian = value
	}
	unicode.Old_Sogdian = Old_Sogdian
	return 0
}

// lua_Old_South_Arabian_getter 获取 Old_South_Arabian 字段值
// Lua 用法: local value = obj.Old_South_Arabian
func lua_Old_South_Arabian_getter(L *lua.LState) int {
	var Old_South_Arabian = RangeTableToLuaValue(L, unicode.Old_South_Arabian)
	L.Push(Old_South_Arabian)
	return 1
}

// lua_Old_South_Arabian_setter 设置 Old_South_Arabian 字段值
// Lua 用法: obj.Old_South_Arabian = value
func lua_Old_South_Arabian_setter(L *lua.LState, index int) int {
	var Old_South_Arabian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_South_Arabian = value
	}
	unicode.Old_South_Arabian = Old_South_Arabian
	return 0
}

// lua_Old_Turkic_getter 获取 Old_Turkic 字段值
// Lua 用法: local value = obj.Old_Turkic
func lua_Old_Turkic_getter(L *lua.LState) int {
	var Old_Turkic = RangeTableToLuaValue(L, unicode.Old_Turkic)
	L.Push(Old_Turkic)
	return 1
}

// lua_Old_Turkic_setter 设置 Old_Turkic 字段值
// Lua 用法: obj.Old_Turkic = value
func lua_Old_Turkic_setter(L *lua.LState, index int) int {
	var Old_Turkic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Turkic = value
	}
	unicode.Old_Turkic = Old_Turkic
	return 0
}

// lua_Old_Uyghur_getter 获取 Old_Uyghur 字段值
// Lua 用法: local value = obj.Old_Uyghur
func lua_Old_Uyghur_getter(L *lua.LState) int {
	var Old_Uyghur = RangeTableToLuaValue(L, unicode.Old_Uyghur)
	L.Push(Old_Uyghur)
	return 1
}

// lua_Old_Uyghur_setter 设置 Old_Uyghur 字段值
// Lua 用法: obj.Old_Uyghur = value
func lua_Old_Uyghur_setter(L *lua.LState, index int) int {
	var Old_Uyghur *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Uyghur = value
	}
	unicode.Old_Uyghur = Old_Uyghur
	return 0
}

// lua_Oriya_getter 获取 Oriya 字段值
// Lua 用法: local value = obj.Oriya
func lua_Oriya_getter(L *lua.LState) int {
	var Oriya = RangeTableToLuaValue(L, unicode.Oriya)
	L.Push(Oriya)
	return 1
}

// lua_Oriya_setter 设置 Oriya 字段值
// Lua 用法: obj.Oriya = value
func lua_Oriya_setter(L *lua.LState, index int) int {
	var Oriya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Oriya = value
	}
	unicode.Oriya = Oriya
	return 0
}

// lua_Osage_getter 获取 Osage 字段值
// Lua 用法: local value = obj.Osage
func lua_Osage_getter(L *lua.LState) int {
	var Osage = RangeTableToLuaValue(L, unicode.Osage)
	L.Push(Osage)
	return 1
}

// lua_Osage_setter 设置 Osage 字段值
// Lua 用法: obj.Osage = value
func lua_Osage_setter(L *lua.LState, index int) int {
	var Osage *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Osage = value
	}
	unicode.Osage = Osage
	return 0
}

// lua_Osmanya_getter 获取 Osmanya 字段值
// Lua 用法: local value = obj.Osmanya
func lua_Osmanya_getter(L *lua.LState) int {
	var Osmanya = RangeTableToLuaValue(L, unicode.Osmanya)
	L.Push(Osmanya)
	return 1
}

// lua_Osmanya_setter 设置 Osmanya 字段值
// Lua 用法: obj.Osmanya = value
func lua_Osmanya_setter(L *lua.LState, index int) int {
	var Osmanya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Osmanya = value
	}
	unicode.Osmanya = Osmanya
	return 0
}

// lua_Other_getter 获取 Other 字段值
// Lua 用法: local value = obj.Other
func lua_Other_getter(L *lua.LState) int {
	var Other = RangeTableToLuaValue(L, unicode.Other)
	L.Push(Other)
	return 1
}

// lua_Other_setter 设置 Other 字段值
// Lua 用法: obj.Other = value
func lua_Other_setter(L *lua.LState, index int) int {
	var Other *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other = value
	}
	unicode.Other = Other
	return 0
}

// lua_Other_Alphabetic_getter 获取 Other_Alphabetic 字段值
// Lua 用法: local value = obj.Other_Alphabetic
func lua_Other_Alphabetic_getter(L *lua.LState) int {
	var Other_Alphabetic = RangeTableToLuaValue(L, unicode.Other_Alphabetic)
	L.Push(Other_Alphabetic)
	return 1
}

// lua_Other_Alphabetic_setter 设置 Other_Alphabetic 字段值
// Lua 用法: obj.Other_Alphabetic = value
func lua_Other_Alphabetic_setter(L *lua.LState, index int) int {
	var Other_Alphabetic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Alphabetic = value
	}
	unicode.Other_Alphabetic = Other_Alphabetic
	return 0
}

// lua_Other_Default_Ignorable_Code_Point_getter 获取 Other_Default_Ignorable_Code_Point 字段值
// Lua 用法: local value = obj.Other_Default_Ignorable_Code_Point
func lua_Other_Default_Ignorable_Code_Point_getter(L *lua.LState) int {
	var Other_Default_Ignorable_Code_Point = RangeTableToLuaValue(L, unicode.Other_Default_Ignorable_Code_Point)
	L.Push(Other_Default_Ignorable_Code_Point)
	return 1
}

// lua_Other_Default_Ignorable_Code_Point_setter 设置 Other_Default_Ignorable_Code_Point 字段值
// Lua 用法: obj.Other_Default_Ignorable_Code_Point = value
func lua_Other_Default_Ignorable_Code_Point_setter(L *lua.LState, index int) int {
	var Other_Default_Ignorable_Code_Point *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Default_Ignorable_Code_Point = value
	}
	unicode.Other_Default_Ignorable_Code_Point = Other_Default_Ignorable_Code_Point
	return 0
}

// lua_Other_Grapheme_Extend_getter 获取 Other_Grapheme_Extend 字段值
// Lua 用法: local value = obj.Other_Grapheme_Extend
func lua_Other_Grapheme_Extend_getter(L *lua.LState) int {
	var Other_Grapheme_Extend = RangeTableToLuaValue(L, unicode.Other_Grapheme_Extend)
	L.Push(Other_Grapheme_Extend)
	return 1
}

// lua_Other_Grapheme_Extend_setter 设置 Other_Grapheme_Extend 字段值
// Lua 用法: obj.Other_Grapheme_Extend = value
func lua_Other_Grapheme_Extend_setter(L *lua.LState, index int) int {
	var Other_Grapheme_Extend *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Grapheme_Extend = value
	}
	unicode.Other_Grapheme_Extend = Other_Grapheme_Extend
	return 0
}

// lua_Other_ID_Continue_getter 获取 Other_ID_Continue 字段值
// Lua 用法: local value = obj.Other_ID_Continue
func lua_Other_ID_Continue_getter(L *lua.LState) int {
	var Other_ID_Continue = RangeTableToLuaValue(L, unicode.Other_ID_Continue)
	L.Push(Other_ID_Continue)
	return 1
}

// lua_Other_ID_Continue_setter 设置 Other_ID_Continue 字段值
// Lua 用法: obj.Other_ID_Continue = value
func lua_Other_ID_Continue_setter(L *lua.LState, index int) int {
	var Other_ID_Continue *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_ID_Continue = value
	}
	unicode.Other_ID_Continue = Other_ID_Continue
	return 0
}

// lua_Other_ID_Start_getter 获取 Other_ID_Start 字段值
// Lua 用法: local value = obj.Other_ID_Start
func lua_Other_ID_Start_getter(L *lua.LState) int {
	var Other_ID_Start = RangeTableToLuaValue(L, unicode.Other_ID_Start)
	L.Push(Other_ID_Start)
	return 1
}

// lua_Other_ID_Start_setter 设置 Other_ID_Start 字段值
// Lua 用法: obj.Other_ID_Start = value
func lua_Other_ID_Start_setter(L *lua.LState, index int) int {
	var Other_ID_Start *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_ID_Start = value
	}
	unicode.Other_ID_Start = Other_ID_Start
	return 0
}

// lua_Other_Lowercase_getter 获取 Other_Lowercase 字段值
// Lua 用法: local value = obj.Other_Lowercase
func lua_Other_Lowercase_getter(L *lua.LState) int {
	var Other_Lowercase = RangeTableToLuaValue(L, unicode.Other_Lowercase)
	L.Push(Other_Lowercase)
	return 1
}

// lua_Other_Lowercase_setter 设置 Other_Lowercase 字段值
// Lua 用法: obj.Other_Lowercase = value
func lua_Other_Lowercase_setter(L *lua.LState, index int) int {
	var Other_Lowercase *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Lowercase = value
	}
	unicode.Other_Lowercase = Other_Lowercase
	return 0
}

// lua_Other_Math_getter 获取 Other_Math 字段值
// Lua 用法: local value = obj.Other_Math
func lua_Other_Math_getter(L *lua.LState) int {
	var Other_Math = RangeTableToLuaValue(L, unicode.Other_Math)
	L.Push(Other_Math)
	return 1
}

// lua_Other_Math_setter 设置 Other_Math 字段值
// Lua 用法: obj.Other_Math = value
func lua_Other_Math_setter(L *lua.LState, index int) int {
	var Other_Math *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Math = value
	}
	unicode.Other_Math = Other_Math
	return 0
}

// lua_Other_Uppercase_getter 获取 Other_Uppercase 字段值
// Lua 用法: local value = obj.Other_Uppercase
func lua_Other_Uppercase_getter(L *lua.LState) int {
	var Other_Uppercase = RangeTableToLuaValue(L, unicode.Other_Uppercase)
	L.Push(Other_Uppercase)
	return 1
}

// lua_Other_Uppercase_setter 设置 Other_Uppercase 字段值
// Lua 用法: obj.Other_Uppercase = value
func lua_Other_Uppercase_setter(L *lua.LState, index int) int {
	var Other_Uppercase *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Uppercase = value
	}
	unicode.Other_Uppercase = Other_Uppercase
	return 0
}

// lua_P_getter 获取 P 字段值
// Lua 用法: local value = obj.P
func lua_P_getter(L *lua.LState) int {
	var P = RangeTableToLuaValue(L, unicode.P)
	L.Push(P)
	return 1
}

// lua_P_setter 设置 P 字段值
// Lua 用法: obj.P = value
func lua_P_setter(L *lua.LState, index int) int {
	var P *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		P = value
	}
	unicode.P = P
	return 0
}

// lua_Pahawh_Hmong_getter 获取 Pahawh_Hmong 字段值
// Lua 用法: local value = obj.Pahawh_Hmong
func lua_Pahawh_Hmong_getter(L *lua.LState) int {
	var Pahawh_Hmong = RangeTableToLuaValue(L, unicode.Pahawh_Hmong)
	L.Push(Pahawh_Hmong)
	return 1
}

// lua_Pahawh_Hmong_setter 设置 Pahawh_Hmong 字段值
// Lua 用法: obj.Pahawh_Hmong = value
func lua_Pahawh_Hmong_setter(L *lua.LState, index int) int {
	var Pahawh_Hmong *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pahawh_Hmong = value
	}
	unicode.Pahawh_Hmong = Pahawh_Hmong
	return 0
}

// lua_Palmyrene_getter 获取 Palmyrene 字段值
// Lua 用法: local value = obj.Palmyrene
func lua_Palmyrene_getter(L *lua.LState) int {
	var Palmyrene = RangeTableToLuaValue(L, unicode.Palmyrene)
	L.Push(Palmyrene)
	return 1
}

// lua_Palmyrene_setter 设置 Palmyrene 字段值
// Lua 用法: obj.Palmyrene = value
func lua_Palmyrene_setter(L *lua.LState, index int) int {
	var Palmyrene *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Palmyrene = value
	}
	unicode.Palmyrene = Palmyrene
	return 0
}

// lua_Pattern_Syntax_getter 获取 Pattern_Syntax 字段值
// Lua 用法: local value = obj.Pattern_Syntax
func lua_Pattern_Syntax_getter(L *lua.LState) int {
	var Pattern_Syntax = RangeTableToLuaValue(L, unicode.Pattern_Syntax)
	L.Push(Pattern_Syntax)
	return 1
}

// lua_Pattern_Syntax_setter 设置 Pattern_Syntax 字段值
// Lua 用法: obj.Pattern_Syntax = value
func lua_Pattern_Syntax_setter(L *lua.LState, index int) int {
	var Pattern_Syntax *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pattern_Syntax = value
	}
	unicode.Pattern_Syntax = Pattern_Syntax
	return 0
}

// lua_Pattern_White_Space_getter 获取 Pattern_White_Space 字段值
// Lua 用法: local value = obj.Pattern_White_Space
func lua_Pattern_White_Space_getter(L *lua.LState) int {
	var Pattern_White_Space = RangeTableToLuaValue(L, unicode.Pattern_White_Space)
	L.Push(Pattern_White_Space)
	return 1
}

// lua_Pattern_White_Space_setter 设置 Pattern_White_Space 字段值
// Lua 用法: obj.Pattern_White_Space = value
func lua_Pattern_White_Space_setter(L *lua.LState, index int) int {
	var Pattern_White_Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pattern_White_Space = value
	}
	unicode.Pattern_White_Space = Pattern_White_Space
	return 0
}

// lua_Pau_Cin_Hau_getter 获取 Pau_Cin_Hau 字段值
// Lua 用法: local value = obj.Pau_Cin_Hau
func lua_Pau_Cin_Hau_getter(L *lua.LState) int {
	var Pau_Cin_Hau = RangeTableToLuaValue(L, unicode.Pau_Cin_Hau)
	L.Push(Pau_Cin_Hau)
	return 1
}

// lua_Pau_Cin_Hau_setter 设置 Pau_Cin_Hau 字段值
// Lua 用法: obj.Pau_Cin_Hau = value
func lua_Pau_Cin_Hau_setter(L *lua.LState, index int) int {
	var Pau_Cin_Hau *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pau_Cin_Hau = value
	}
	unicode.Pau_Cin_Hau = Pau_Cin_Hau
	return 0
}

// lua_Pc_getter 获取 Pc 字段值
// Lua 用法: local value = obj.Pc
func lua_Pc_getter(L *lua.LState) int {
	var Pc = RangeTableToLuaValue(L, unicode.Pc)
	L.Push(Pc)
	return 1
}

// lua_Pc_setter 设置 Pc 字段值
// Lua 用法: obj.Pc = value
func lua_Pc_setter(L *lua.LState, index int) int {
	var Pc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pc = value
	}
	unicode.Pc = Pc
	return 0
}

// lua_Pd_getter 获取 Pd 字段值
// Lua 用法: local value = obj.Pd
func lua_Pd_getter(L *lua.LState) int {
	var Pd = RangeTableToLuaValue(L, unicode.Pd)
	L.Push(Pd)
	return 1
}

// lua_Pd_setter 设置 Pd 字段值
// Lua 用法: obj.Pd = value
func lua_Pd_setter(L *lua.LState, index int) int {
	var Pd *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pd = value
	}
	unicode.Pd = Pd
	return 0
}

// lua_Pe_getter 获取 Pe 字段值
// Lua 用法: local value = obj.Pe
func lua_Pe_getter(L *lua.LState) int {
	var Pe = RangeTableToLuaValue(L, unicode.Pe)
	L.Push(Pe)
	return 1
}

// lua_Pe_setter 设置 Pe 字段值
// Lua 用法: obj.Pe = value
func lua_Pe_setter(L *lua.LState, index int) int {
	var Pe *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pe = value
	}
	unicode.Pe = Pe
	return 0
}

// lua_Pf_getter 获取 Pf 字段值
// Lua 用法: local value = obj.Pf
func lua_Pf_getter(L *lua.LState) int {
	var Pf = RangeTableToLuaValue(L, unicode.Pf)
	L.Push(Pf)
	return 1
}

// lua_Pf_setter 设置 Pf 字段值
// Lua 用法: obj.Pf = value
func lua_Pf_setter(L *lua.LState, index int) int {
	var Pf *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pf = value
	}
	unicode.Pf = Pf
	return 0
}

// lua_Phags_Pa_getter 获取 Phags_Pa 字段值
// Lua 用法: local value = obj.Phags_Pa
func lua_Phags_Pa_getter(L *lua.LState) int {
	var Phags_Pa = RangeTableToLuaValue(L, unicode.Phags_Pa)
	L.Push(Phags_Pa)
	return 1
}

// lua_Phags_Pa_setter 设置 Phags_Pa 字段值
// Lua 用法: obj.Phags_Pa = value
func lua_Phags_Pa_setter(L *lua.LState, index int) int {
	var Phags_Pa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Phags_Pa = value
	}
	unicode.Phags_Pa = Phags_Pa
	return 0
}

// lua_Phoenician_getter 获取 Phoenician 字段值
// Lua 用法: local value = obj.Phoenician
func lua_Phoenician_getter(L *lua.LState) int {
	var Phoenician = RangeTableToLuaValue(L, unicode.Phoenician)
	L.Push(Phoenician)
	return 1
}

// lua_Phoenician_setter 设置 Phoenician 字段值
// Lua 用法: obj.Phoenician = value
func lua_Phoenician_setter(L *lua.LState, index int) int {
	var Phoenician *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Phoenician = value
	}
	unicode.Phoenician = Phoenician
	return 0
}

// lua_Pi_getter 获取 Pi 字段值
// Lua 用法: local value = obj.Pi
func lua_Pi_getter(L *lua.LState) int {
	var Pi = RangeTableToLuaValue(L, unicode.Pi)
	L.Push(Pi)
	return 1
}

// lua_Pi_setter 设置 Pi 字段值
// Lua 用法: obj.Pi = value
func lua_Pi_setter(L *lua.LState, index int) int {
	var Pi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pi = value
	}
	unicode.Pi = Pi
	return 0
}

// lua_Po_getter 获取 Po 字段值
// Lua 用法: local value = obj.Po
func lua_Po_getter(L *lua.LState) int {
	var Po = RangeTableToLuaValue(L, unicode.Po)
	L.Push(Po)
	return 1
}

// lua_Po_setter 设置 Po 字段值
// Lua 用法: obj.Po = value
func lua_Po_setter(L *lua.LState, index int) int {
	var Po *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Po = value
	}
	unicode.Po = Po
	return 0
}

// lua_Prepended_Concatenation_Mark_getter 获取 Prepended_Concatenation_Mark 字段值
// Lua 用法: local value = obj.Prepended_Concatenation_Mark
func lua_Prepended_Concatenation_Mark_getter(L *lua.LState) int {
	var Prepended_Concatenation_Mark = RangeTableToLuaValue(L, unicode.Prepended_Concatenation_Mark)
	L.Push(Prepended_Concatenation_Mark)
	return 1
}

// lua_Prepended_Concatenation_Mark_setter 设置 Prepended_Concatenation_Mark 字段值
// Lua 用法: obj.Prepended_Concatenation_Mark = value
func lua_Prepended_Concatenation_Mark_setter(L *lua.LState, index int) int {
	var Prepended_Concatenation_Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Prepended_Concatenation_Mark = value
	}
	unicode.Prepended_Concatenation_Mark = Prepended_Concatenation_Mark
	return 0
}

// lua_PrintRanges_getter 获取 PrintRanges 字段值
// Lua 用法: local value = obj.PrintRanges
func lua_PrintRanges_getter(L *lua.LState) int {
	var PrintRanges = L.NewTable()
	if len(unicode.PrintRanges) > 0 {
		for _, gv := range unicode.PrintRanges {
			var PrintRanges_item = RangeTableToLuaValue(L, gv)
			PrintRanges.Append(PrintRanges_item)
		}
	}
	L.Push(PrintRanges)
	return 1
}

// lua_PrintRanges_setter 设置 PrintRanges 字段值
// Lua 用法: obj.PrintRanges = value
func lua_PrintRanges_setter(L *lua.LState, index int) int {
	var PrintRanges = []*unicode.RangeTable{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			PrintRanges = append(PrintRanges, gv)
		}
	}
	unicode.PrintRanges = PrintRanges
	return 0
}

// lua_Properties_getter 获取 Properties 字段值
// Lua 用法: local value = obj.Properties
func lua_Properties_getter(L *lua.LState) int {
	var Properties = converter.GoAnyToLuaValue(L, unicode.Properties)
	L.Push(Properties)
	return 1
}

// lua_Properties_setter 设置 Properties 字段值
// Lua 用法: obj.Properties = value
func lua_Properties_setter(L *lua.LState, index int) int {
	var Properties = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]*unicode.RangeTable)
	unicode.Properties = Properties
	return 0
}

// lua_Ps_getter 获取 Ps 字段值
// Lua 用法: local value = obj.Ps
func lua_Ps_getter(L *lua.LState) int {
	var Ps = RangeTableToLuaValue(L, unicode.Ps)
	L.Push(Ps)
	return 1
}

// lua_Ps_setter 设置 Ps 字段值
// Lua 用法: obj.Ps = value
func lua_Ps_setter(L *lua.LState, index int) int {
	var Ps *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ps = value
	}
	unicode.Ps = Ps
	return 0
}

// lua_Psalter_Pahlavi_getter 获取 Psalter_Pahlavi 字段值
// Lua 用法: local value = obj.Psalter_Pahlavi
func lua_Psalter_Pahlavi_getter(L *lua.LState) int {
	var Psalter_Pahlavi = RangeTableToLuaValue(L, unicode.Psalter_Pahlavi)
	L.Push(Psalter_Pahlavi)
	return 1
}

// lua_Psalter_Pahlavi_setter 设置 Psalter_Pahlavi 字段值
// Lua 用法: obj.Psalter_Pahlavi = value
func lua_Psalter_Pahlavi_setter(L *lua.LState, index int) int {
	var Psalter_Pahlavi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Psalter_Pahlavi = value
	}
	unicode.Psalter_Pahlavi = Psalter_Pahlavi
	return 0
}

// lua_Punct_getter 获取 Punct 字段值
// Lua 用法: local value = obj.Punct
func lua_Punct_getter(L *lua.LState) int {
	var Punct = RangeTableToLuaValue(L, unicode.Punct)
	L.Push(Punct)
	return 1
}

// lua_Punct_setter 设置 Punct 字段值
// Lua 用法: obj.Punct = value
func lua_Punct_setter(L *lua.LState, index int) int {
	var Punct *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Punct = value
	}
	unicode.Punct = Punct
	return 0
}

// lua_Quotation_Mark_getter 获取 Quotation_Mark 字段值
// Lua 用法: local value = obj.Quotation_Mark
func lua_Quotation_Mark_getter(L *lua.LState) int {
	var Quotation_Mark = RangeTableToLuaValue(L, unicode.Quotation_Mark)
	L.Push(Quotation_Mark)
	return 1
}

// lua_Quotation_Mark_setter 设置 Quotation_Mark 字段值
// Lua 用法: obj.Quotation_Mark = value
func lua_Quotation_Mark_setter(L *lua.LState, index int) int {
	var Quotation_Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Quotation_Mark = value
	}
	unicode.Quotation_Mark = Quotation_Mark
	return 0
}

// lua_Radical_getter 获取 Radical 字段值
// Lua 用法: local value = obj.Radical
func lua_Radical_getter(L *lua.LState) int {
	var Radical = RangeTableToLuaValue(L, unicode.Radical)
	L.Push(Radical)
	return 1
}

// lua_Radical_setter 设置 Radical 字段值
// Lua 用法: obj.Radical = value
func lua_Radical_setter(L *lua.LState, index int) int {
	var Radical *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Radical = value
	}
	unicode.Radical = Radical
	return 0
}

// lua_Regional_Indicator_getter 获取 Regional_Indicator 字段值
// Lua 用法: local value = obj.Regional_Indicator
func lua_Regional_Indicator_getter(L *lua.LState) int {
	var Regional_Indicator = RangeTableToLuaValue(L, unicode.Regional_Indicator)
	L.Push(Regional_Indicator)
	return 1
}

// lua_Regional_Indicator_setter 设置 Regional_Indicator 字段值
// Lua 用法: obj.Regional_Indicator = value
func lua_Regional_Indicator_setter(L *lua.LState, index int) int {
	var Regional_Indicator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Regional_Indicator = value
	}
	unicode.Regional_Indicator = Regional_Indicator
	return 0
}

// lua_Rejang_getter 获取 Rejang 字段值
// Lua 用法: local value = obj.Rejang
func lua_Rejang_getter(L *lua.LState) int {
	var Rejang = RangeTableToLuaValue(L, unicode.Rejang)
	L.Push(Rejang)
	return 1
}

// lua_Rejang_setter 设置 Rejang 字段值
// Lua 用法: obj.Rejang = value
func lua_Rejang_setter(L *lua.LState, index int) int {
	var Rejang *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Rejang = value
	}
	unicode.Rejang = Rejang
	return 0
}

// lua_Runic_getter 获取 Runic 字段值
// Lua 用法: local value = obj.Runic
func lua_Runic_getter(L *lua.LState) int {
	var Runic = RangeTableToLuaValue(L, unicode.Runic)
	L.Push(Runic)
	return 1
}

// lua_Runic_setter 设置 Runic 字段值
// Lua 用法: obj.Runic = value
func lua_Runic_setter(L *lua.LState, index int) int {
	var Runic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Runic = value
	}
	unicode.Runic = Runic
	return 0
}

// lua_S_getter 获取 S 字段值
// Lua 用法: local value = obj.S
func lua_S_getter(L *lua.LState) int {
	var S = RangeTableToLuaValue(L, unicode.S)
	L.Push(S)
	return 1
}

// lua_S_setter 设置 S 字段值
// Lua 用法: obj.S = value
func lua_S_setter(L *lua.LState, index int) int {
	var S *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		S = value
	}
	unicode.S = S
	return 0
}

// lua_STerm_getter 获取 STerm 字段值
// Lua 用法: local value = obj.STerm
func lua_STerm_getter(L *lua.LState) int {
	var STerm = RangeTableToLuaValue(L, unicode.STerm)
	L.Push(STerm)
	return 1
}

// lua_STerm_setter 设置 STerm 字段值
// Lua 用法: obj.STerm = value
func lua_STerm_setter(L *lua.LState, index int) int {
	var STerm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		STerm = value
	}
	unicode.STerm = STerm
	return 0
}

// lua_Samaritan_getter 获取 Samaritan 字段值
// Lua 用法: local value = obj.Samaritan
func lua_Samaritan_getter(L *lua.LState) int {
	var Samaritan = RangeTableToLuaValue(L, unicode.Samaritan)
	L.Push(Samaritan)
	return 1
}

// lua_Samaritan_setter 设置 Samaritan 字段值
// Lua 用法: obj.Samaritan = value
func lua_Samaritan_setter(L *lua.LState, index int) int {
	var Samaritan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Samaritan = value
	}
	unicode.Samaritan = Samaritan
	return 0
}

// lua_Saurashtra_getter 获取 Saurashtra 字段值
// Lua 用法: local value = obj.Saurashtra
func lua_Saurashtra_getter(L *lua.LState) int {
	var Saurashtra = RangeTableToLuaValue(L, unicode.Saurashtra)
	L.Push(Saurashtra)
	return 1
}

// lua_Saurashtra_setter 设置 Saurashtra 字段值
// Lua 用法: obj.Saurashtra = value
func lua_Saurashtra_setter(L *lua.LState, index int) int {
	var Saurashtra *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Saurashtra = value
	}
	unicode.Saurashtra = Saurashtra
	return 0
}

// lua_Sc_getter 获取 Sc 字段值
// Lua 用法: local value = obj.Sc
func lua_Sc_getter(L *lua.LState) int {
	var Sc = RangeTableToLuaValue(L, unicode.Sc)
	L.Push(Sc)
	return 1
}

// lua_Sc_setter 设置 Sc 字段值
// Lua 用法: obj.Sc = value
func lua_Sc_setter(L *lua.LState, index int) int {
	var Sc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sc = value
	}
	unicode.Sc = Sc
	return 0
}

// lua_Scripts_getter 获取 Scripts 字段值
// Lua 用法: local value = obj.Scripts
func lua_Scripts_getter(L *lua.LState) int {
	var Scripts = converter.GoAnyToLuaValue(L, unicode.Scripts)
	L.Push(Scripts)
	return 1
}

// lua_Scripts_setter 设置 Scripts 字段值
// Lua 用法: obj.Scripts = value
func lua_Scripts_setter(L *lua.LState, index int) int {
	var Scripts = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]*unicode.RangeTable)
	unicode.Scripts = Scripts
	return 0
}

// lua_Sentence_Terminal_getter 获取 Sentence_Terminal 字段值
// Lua 用法: local value = obj.Sentence_Terminal
func lua_Sentence_Terminal_getter(L *lua.LState) int {
	var Sentence_Terminal = RangeTableToLuaValue(L, unicode.Sentence_Terminal)
	L.Push(Sentence_Terminal)
	return 1
}

// lua_Sentence_Terminal_setter 设置 Sentence_Terminal 字段值
// Lua 用法: obj.Sentence_Terminal = value
func lua_Sentence_Terminal_setter(L *lua.LState, index int) int {
	var Sentence_Terminal *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sentence_Terminal = value
	}
	unicode.Sentence_Terminal = Sentence_Terminal
	return 0
}

// lua_Sharada_getter 获取 Sharada 字段值
// Lua 用法: local value = obj.Sharada
func lua_Sharada_getter(L *lua.LState) int {
	var Sharada = RangeTableToLuaValue(L, unicode.Sharada)
	L.Push(Sharada)
	return 1
}

// lua_Sharada_setter 设置 Sharada 字段值
// Lua 用法: obj.Sharada = value
func lua_Sharada_setter(L *lua.LState, index int) int {
	var Sharada *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sharada = value
	}
	unicode.Sharada = Sharada
	return 0
}

// lua_Shavian_getter 获取 Shavian 字段值
// Lua 用法: local value = obj.Shavian
func lua_Shavian_getter(L *lua.LState) int {
	var Shavian = RangeTableToLuaValue(L, unicode.Shavian)
	L.Push(Shavian)
	return 1
}

// lua_Shavian_setter 设置 Shavian 字段值
// Lua 用法: obj.Shavian = value
func lua_Shavian_setter(L *lua.LState, index int) int {
	var Shavian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Shavian = value
	}
	unicode.Shavian = Shavian
	return 0
}

// lua_Siddham_getter 获取 Siddham 字段值
// Lua 用法: local value = obj.Siddham
func lua_Siddham_getter(L *lua.LState) int {
	var Siddham = RangeTableToLuaValue(L, unicode.Siddham)
	L.Push(Siddham)
	return 1
}

// lua_Siddham_setter 设置 Siddham 字段值
// Lua 用法: obj.Siddham = value
func lua_Siddham_setter(L *lua.LState, index int) int {
	var Siddham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Siddham = value
	}
	unicode.Siddham = Siddham
	return 0
}

// lua_SignWriting_getter 获取 SignWriting 字段值
// Lua 用法: local value = obj.SignWriting
func lua_SignWriting_getter(L *lua.LState) int {
	var SignWriting = RangeTableToLuaValue(L, unicode.SignWriting)
	L.Push(SignWriting)
	return 1
}

// lua_SignWriting_setter 设置 SignWriting 字段值
// Lua 用法: obj.SignWriting = value
func lua_SignWriting_setter(L *lua.LState, index int) int {
	var SignWriting *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		SignWriting = value
	}
	unicode.SignWriting = SignWriting
	return 0
}

// lua_Sinhala_getter 获取 Sinhala 字段值
// Lua 用法: local value = obj.Sinhala
func lua_Sinhala_getter(L *lua.LState) int {
	var Sinhala = RangeTableToLuaValue(L, unicode.Sinhala)
	L.Push(Sinhala)
	return 1
}

// lua_Sinhala_setter 设置 Sinhala 字段值
// Lua 用法: obj.Sinhala = value
func lua_Sinhala_setter(L *lua.LState, index int) int {
	var Sinhala *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sinhala = value
	}
	unicode.Sinhala = Sinhala
	return 0
}

// lua_Sk_getter 获取 Sk 字段值
// Lua 用法: local value = obj.Sk
func lua_Sk_getter(L *lua.LState) int {
	var Sk = RangeTableToLuaValue(L, unicode.Sk)
	L.Push(Sk)
	return 1
}

// lua_Sk_setter 设置 Sk 字段值
// Lua 用法: obj.Sk = value
func lua_Sk_setter(L *lua.LState, index int) int {
	var Sk *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sk = value
	}
	unicode.Sk = Sk
	return 0
}

// lua_Sm_getter 获取 Sm 字段值
// Lua 用法: local value = obj.Sm
func lua_Sm_getter(L *lua.LState) int {
	var Sm = RangeTableToLuaValue(L, unicode.Sm)
	L.Push(Sm)
	return 1
}

// lua_Sm_setter 设置 Sm 字段值
// Lua 用法: obj.Sm = value
func lua_Sm_setter(L *lua.LState, index int) int {
	var Sm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sm = value
	}
	unicode.Sm = Sm
	return 0
}

// lua_So_getter 获取 So 字段值
// Lua 用法: local value = obj.So
func lua_So_getter(L *lua.LState) int {
	var So = RangeTableToLuaValue(L, unicode.So)
	L.Push(So)
	return 1
}

// lua_So_setter 设置 So 字段值
// Lua 用法: obj.So = value
func lua_So_setter(L *lua.LState, index int) int {
	var So *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		So = value
	}
	unicode.So = So
	return 0
}

// lua_Soft_Dotted_getter 获取 Soft_Dotted 字段值
// Lua 用法: local value = obj.Soft_Dotted
func lua_Soft_Dotted_getter(L *lua.LState) int {
	var Soft_Dotted = RangeTableToLuaValue(L, unicode.Soft_Dotted)
	L.Push(Soft_Dotted)
	return 1
}

// lua_Soft_Dotted_setter 设置 Soft_Dotted 字段值
// Lua 用法: obj.Soft_Dotted = value
func lua_Soft_Dotted_setter(L *lua.LState, index int) int {
	var Soft_Dotted *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Soft_Dotted = value
	}
	unicode.Soft_Dotted = Soft_Dotted
	return 0
}

// lua_Sogdian_getter 获取 Sogdian 字段值
// Lua 用法: local value = obj.Sogdian
func lua_Sogdian_getter(L *lua.LState) int {
	var Sogdian = RangeTableToLuaValue(L, unicode.Sogdian)
	L.Push(Sogdian)
	return 1
}

// lua_Sogdian_setter 设置 Sogdian 字段值
// Lua 用法: obj.Sogdian = value
func lua_Sogdian_setter(L *lua.LState, index int) int {
	var Sogdian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sogdian = value
	}
	unicode.Sogdian = Sogdian
	return 0
}

// lua_Sora_Sompeng_getter 获取 Sora_Sompeng 字段值
// Lua 用法: local value = obj.Sora_Sompeng
func lua_Sora_Sompeng_getter(L *lua.LState) int {
	var Sora_Sompeng = RangeTableToLuaValue(L, unicode.Sora_Sompeng)
	L.Push(Sora_Sompeng)
	return 1
}

// lua_Sora_Sompeng_setter 设置 Sora_Sompeng 字段值
// Lua 用法: obj.Sora_Sompeng = value
func lua_Sora_Sompeng_setter(L *lua.LState, index int) int {
	var Sora_Sompeng *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sora_Sompeng = value
	}
	unicode.Sora_Sompeng = Sora_Sompeng
	return 0
}

// lua_Soyombo_getter 获取 Soyombo 字段值
// Lua 用法: local value = obj.Soyombo
func lua_Soyombo_getter(L *lua.LState) int {
	var Soyombo = RangeTableToLuaValue(L, unicode.Soyombo)
	L.Push(Soyombo)
	return 1
}

// lua_Soyombo_setter 设置 Soyombo 字段值
// Lua 用法: obj.Soyombo = value
func lua_Soyombo_setter(L *lua.LState, index int) int {
	var Soyombo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Soyombo = value
	}
	unicode.Soyombo = Soyombo
	return 0
}

// lua_Space_getter 获取 Space 字段值
// Lua 用法: local value = obj.Space
func lua_Space_getter(L *lua.LState) int {
	var Space = RangeTableToLuaValue(L, unicode.Space)
	L.Push(Space)
	return 1
}

// lua_Space_setter 设置 Space 字段值
// Lua 用法: obj.Space = value
func lua_Space_setter(L *lua.LState, index int) int {
	var Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Space = value
	}
	unicode.Space = Space
	return 0
}

// lua_Sundanese_getter 获取 Sundanese 字段值
// Lua 用法: local value = obj.Sundanese
func lua_Sundanese_getter(L *lua.LState) int {
	var Sundanese = RangeTableToLuaValue(L, unicode.Sundanese)
	L.Push(Sundanese)
	return 1
}

// lua_Sundanese_setter 设置 Sundanese 字段值
// Lua 用法: obj.Sundanese = value
func lua_Sundanese_setter(L *lua.LState, index int) int {
	var Sundanese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sundanese = value
	}
	unicode.Sundanese = Sundanese
	return 0
}

// lua_Syloti_Nagri_getter 获取 Syloti_Nagri 字段值
// Lua 用法: local value = obj.Syloti_Nagri
func lua_Syloti_Nagri_getter(L *lua.LState) int {
	var Syloti_Nagri = RangeTableToLuaValue(L, unicode.Syloti_Nagri)
	L.Push(Syloti_Nagri)
	return 1
}

// lua_Syloti_Nagri_setter 设置 Syloti_Nagri 字段值
// Lua 用法: obj.Syloti_Nagri = value
func lua_Syloti_Nagri_setter(L *lua.LState, index int) int {
	var Syloti_Nagri *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Syloti_Nagri = value
	}
	unicode.Syloti_Nagri = Syloti_Nagri
	return 0
}

// lua_Symbol_getter 获取 Symbol 字段值
// Lua 用法: local value = obj.Symbol
func lua_Symbol_getter(L *lua.LState) int {
	var Symbol = RangeTableToLuaValue(L, unicode.Symbol)
	L.Push(Symbol)
	return 1
}

// lua_Symbol_setter 设置 Symbol 字段值
// Lua 用法: obj.Symbol = value
func lua_Symbol_setter(L *lua.LState, index int) int {
	var Symbol *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Symbol = value
	}
	unicode.Symbol = Symbol
	return 0
}

// lua_Syriac_getter 获取 Syriac 字段值
// Lua 用法: local value = obj.Syriac
func lua_Syriac_getter(L *lua.LState) int {
	var Syriac = RangeTableToLuaValue(L, unicode.Syriac)
	L.Push(Syriac)
	return 1
}

// lua_Syriac_setter 设置 Syriac 字段值
// Lua 用法: obj.Syriac = value
func lua_Syriac_setter(L *lua.LState, index int) int {
	var Syriac *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Syriac = value
	}
	unicode.Syriac = Syriac
	return 0
}

// lua_Tagalog_getter 获取 Tagalog 字段值
// Lua 用法: local value = obj.Tagalog
func lua_Tagalog_getter(L *lua.LState) int {
	var Tagalog = RangeTableToLuaValue(L, unicode.Tagalog)
	L.Push(Tagalog)
	return 1
}

// lua_Tagalog_setter 设置 Tagalog 字段值
// Lua 用法: obj.Tagalog = value
func lua_Tagalog_setter(L *lua.LState, index int) int {
	var Tagalog *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tagalog = value
	}
	unicode.Tagalog = Tagalog
	return 0
}

// lua_Tagbanwa_getter 获取 Tagbanwa 字段值
// Lua 用法: local value = obj.Tagbanwa
func lua_Tagbanwa_getter(L *lua.LState) int {
	var Tagbanwa = RangeTableToLuaValue(L, unicode.Tagbanwa)
	L.Push(Tagbanwa)
	return 1
}

// lua_Tagbanwa_setter 设置 Tagbanwa 字段值
// Lua 用法: obj.Tagbanwa = value
func lua_Tagbanwa_setter(L *lua.LState, index int) int {
	var Tagbanwa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tagbanwa = value
	}
	unicode.Tagbanwa = Tagbanwa
	return 0
}

// lua_Tai_Le_getter 获取 Tai_Le 字段值
// Lua 用法: local value = obj.Tai_Le
func lua_Tai_Le_getter(L *lua.LState) int {
	var Tai_Le = RangeTableToLuaValue(L, unicode.Tai_Le)
	L.Push(Tai_Le)
	return 1
}

// lua_Tai_Le_setter 设置 Tai_Le 字段值
// Lua 用法: obj.Tai_Le = value
func lua_Tai_Le_setter(L *lua.LState, index int) int {
	var Tai_Le *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Le = value
	}
	unicode.Tai_Le = Tai_Le
	return 0
}

// lua_Tai_Tham_getter 获取 Tai_Tham 字段值
// Lua 用法: local value = obj.Tai_Tham
func lua_Tai_Tham_getter(L *lua.LState) int {
	var Tai_Tham = RangeTableToLuaValue(L, unicode.Tai_Tham)
	L.Push(Tai_Tham)
	return 1
}

// lua_Tai_Tham_setter 设置 Tai_Tham 字段值
// Lua 用法: obj.Tai_Tham = value
func lua_Tai_Tham_setter(L *lua.LState, index int) int {
	var Tai_Tham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Tham = value
	}
	unicode.Tai_Tham = Tai_Tham
	return 0
}

// lua_Tai_Viet_getter 获取 Tai_Viet 字段值
// Lua 用法: local value = obj.Tai_Viet
func lua_Tai_Viet_getter(L *lua.LState) int {
	var Tai_Viet = RangeTableToLuaValue(L, unicode.Tai_Viet)
	L.Push(Tai_Viet)
	return 1
}

// lua_Tai_Viet_setter 设置 Tai_Viet 字段值
// Lua 用法: obj.Tai_Viet = value
func lua_Tai_Viet_setter(L *lua.LState, index int) int {
	var Tai_Viet *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Viet = value
	}
	unicode.Tai_Viet = Tai_Viet
	return 0
}

// lua_Takri_getter 获取 Takri 字段值
// Lua 用法: local value = obj.Takri
func lua_Takri_getter(L *lua.LState) int {
	var Takri = RangeTableToLuaValue(L, unicode.Takri)
	L.Push(Takri)
	return 1
}

// lua_Takri_setter 设置 Takri 字段值
// Lua 用法: obj.Takri = value
func lua_Takri_setter(L *lua.LState, index int) int {
	var Takri *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Takri = value
	}
	unicode.Takri = Takri
	return 0
}

// lua_Tamil_getter 获取 Tamil 字段值
// Lua 用法: local value = obj.Tamil
func lua_Tamil_getter(L *lua.LState) int {
	var Tamil = RangeTableToLuaValue(L, unicode.Tamil)
	L.Push(Tamil)
	return 1
}

// lua_Tamil_setter 设置 Tamil 字段值
// Lua 用法: obj.Tamil = value
func lua_Tamil_setter(L *lua.LState, index int) int {
	var Tamil *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tamil = value
	}
	unicode.Tamil = Tamil
	return 0
}

// lua_Tangsa_getter 获取 Tangsa 字段值
// Lua 用法: local value = obj.Tangsa
func lua_Tangsa_getter(L *lua.LState) int {
	var Tangsa = RangeTableToLuaValue(L, unicode.Tangsa)
	L.Push(Tangsa)
	return 1
}

// lua_Tangsa_setter 设置 Tangsa 字段值
// Lua 用法: obj.Tangsa = value
func lua_Tangsa_setter(L *lua.LState, index int) int {
	var Tangsa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tangsa = value
	}
	unicode.Tangsa = Tangsa
	return 0
}

// lua_Tangut_getter 获取 Tangut 字段值
// Lua 用法: local value = obj.Tangut
func lua_Tangut_getter(L *lua.LState) int {
	var Tangut = RangeTableToLuaValue(L, unicode.Tangut)
	L.Push(Tangut)
	return 1
}

// lua_Tangut_setter 设置 Tangut 字段值
// Lua 用法: obj.Tangut = value
func lua_Tangut_setter(L *lua.LState, index int) int {
	var Tangut *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tangut = value
	}
	unicode.Tangut = Tangut
	return 0
}

// lua_Telugu_getter 获取 Telugu 字段值
// Lua 用法: local value = obj.Telugu
func lua_Telugu_getter(L *lua.LState) int {
	var Telugu = RangeTableToLuaValue(L, unicode.Telugu)
	L.Push(Telugu)
	return 1
}

// lua_Telugu_setter 设置 Telugu 字段值
// Lua 用法: obj.Telugu = value
func lua_Telugu_setter(L *lua.LState, index int) int {
	var Telugu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Telugu = value
	}
	unicode.Telugu = Telugu
	return 0
}

// lua_Terminal_Punctuation_getter 获取 Terminal_Punctuation 字段值
// Lua 用法: local value = obj.Terminal_Punctuation
func lua_Terminal_Punctuation_getter(L *lua.LState) int {
	var Terminal_Punctuation = RangeTableToLuaValue(L, unicode.Terminal_Punctuation)
	L.Push(Terminal_Punctuation)
	return 1
}

// lua_Terminal_Punctuation_setter 设置 Terminal_Punctuation 字段值
// Lua 用法: obj.Terminal_Punctuation = value
func lua_Terminal_Punctuation_setter(L *lua.LState, index int) int {
	var Terminal_Punctuation *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Terminal_Punctuation = value
	}
	unicode.Terminal_Punctuation = Terminal_Punctuation
	return 0
}

// lua_Thaana_getter 获取 Thaana 字段值
// Lua 用法: local value = obj.Thaana
func lua_Thaana_getter(L *lua.LState) int {
	var Thaana = RangeTableToLuaValue(L, unicode.Thaana)
	L.Push(Thaana)
	return 1
}

// lua_Thaana_setter 设置 Thaana 字段值
// Lua 用法: obj.Thaana = value
func lua_Thaana_setter(L *lua.LState, index int) int {
	var Thaana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Thaana = value
	}
	unicode.Thaana = Thaana
	return 0
}

// lua_Thai_getter 获取 Thai 字段值
// Lua 用法: local value = obj.Thai
func lua_Thai_getter(L *lua.LState) int {
	var Thai = RangeTableToLuaValue(L, unicode.Thai)
	L.Push(Thai)
	return 1
}

// lua_Thai_setter 设置 Thai 字段值
// Lua 用法: obj.Thai = value
func lua_Thai_setter(L *lua.LState, index int) int {
	var Thai *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Thai = value
	}
	unicode.Thai = Thai
	return 0
}

// lua_Tibetan_getter 获取 Tibetan 字段值
// Lua 用法: local value = obj.Tibetan
func lua_Tibetan_getter(L *lua.LState) int {
	var Tibetan = RangeTableToLuaValue(L, unicode.Tibetan)
	L.Push(Tibetan)
	return 1
}

// lua_Tibetan_setter 设置 Tibetan 字段值
// Lua 用法: obj.Tibetan = value
func lua_Tibetan_setter(L *lua.LState, index int) int {
	var Tibetan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tibetan = value
	}
	unicode.Tibetan = Tibetan
	return 0
}

// lua_Tifinagh_getter 获取 Tifinagh 字段值
// Lua 用法: local value = obj.Tifinagh
func lua_Tifinagh_getter(L *lua.LState) int {
	var Tifinagh = RangeTableToLuaValue(L, unicode.Tifinagh)
	L.Push(Tifinagh)
	return 1
}

// lua_Tifinagh_setter 设置 Tifinagh 字段值
// Lua 用法: obj.Tifinagh = value
func lua_Tifinagh_setter(L *lua.LState, index int) int {
	var Tifinagh *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tifinagh = value
	}
	unicode.Tifinagh = Tifinagh
	return 0
}

// lua_Tirhuta_getter 获取 Tirhuta 字段值
// Lua 用法: local value = obj.Tirhuta
func lua_Tirhuta_getter(L *lua.LState) int {
	var Tirhuta = RangeTableToLuaValue(L, unicode.Tirhuta)
	L.Push(Tirhuta)
	return 1
}

// lua_Tirhuta_setter 设置 Tirhuta 字段值
// Lua 用法: obj.Tirhuta = value
func lua_Tirhuta_setter(L *lua.LState, index int) int {
	var Tirhuta *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tirhuta = value
	}
	unicode.Tirhuta = Tirhuta
	return 0
}

// lua_Title_getter 获取 Title 字段值
// Lua 用法: local value = obj.Title
func lua_Title_getter(L *lua.LState) int {
	var Title = RangeTableToLuaValue(L, unicode.Title)
	L.Push(Title)
	return 1
}

// lua_Title_setter 设置 Title 字段值
// Lua 用法: obj.Title = value
func lua_Title_setter(L *lua.LState, index int) int {
	var Title *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Title = value
	}
	unicode.Title = Title
	return 0
}

// lua_Toto_getter 获取 Toto 字段值
// Lua 用法: local value = obj.Toto
func lua_Toto_getter(L *lua.LState) int {
	var Toto = RangeTableToLuaValue(L, unicode.Toto)
	L.Push(Toto)
	return 1
}

// lua_Toto_setter 设置 Toto 字段值
// Lua 用法: obj.Toto = value
func lua_Toto_setter(L *lua.LState, index int) int {
	var Toto *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Toto = value
	}
	unicode.Toto = Toto
	return 0
}

// lua_TurkishCase_getter 获取 TurkishCase 字段值
// Lua 用法: local value = obj.TurkishCase
func lua_TurkishCase_getter(L *lua.LState) int {
	var TurkishCase = L.NewTable()
	if len(unicode.TurkishCase) > 0 {
		for _, gv := range unicode.TurkishCase {
			var TurkishCase_item = CaseRangeToLuaValue(L, &gv)
			TurkishCase.Append(TurkishCase_item)
		}
	}
	L.Push(TurkishCase)
	return 1
}

// lua_TurkishCase_setter 设置 TurkishCase 字段值
// Lua 用法: obj.TurkishCase = value
func lua_TurkishCase_setter(L *lua.LState, index int) int {
	var TurkishCase = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			TurkishCase = append(TurkishCase, gv)
		}
	}
	unicode.TurkishCase = TurkishCase
	return 0
}

// lua_Ugaritic_getter 获取 Ugaritic 字段值
// Lua 用法: local value = obj.Ugaritic
func lua_Ugaritic_getter(L *lua.LState) int {
	var Ugaritic = RangeTableToLuaValue(L, unicode.Ugaritic)
	L.Push(Ugaritic)
	return 1
}

// lua_Ugaritic_setter 设置 Ugaritic 字段值
// Lua 用法: obj.Ugaritic = value
func lua_Ugaritic_setter(L *lua.LState, index int) int {
	var Ugaritic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ugaritic = value
	}
	unicode.Ugaritic = Ugaritic
	return 0
}

// lua_Unified_Ideograph_getter 获取 Unified_Ideograph 字段值
// Lua 用法: local value = obj.Unified_Ideograph
func lua_Unified_Ideograph_getter(L *lua.LState) int {
	var Unified_Ideograph = RangeTableToLuaValue(L, unicode.Unified_Ideograph)
	L.Push(Unified_Ideograph)
	return 1
}

// lua_Unified_Ideograph_setter 设置 Unified_Ideograph 字段值
// Lua 用法: obj.Unified_Ideograph = value
func lua_Unified_Ideograph_setter(L *lua.LState, index int) int {
	var Unified_Ideograph *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Unified_Ideograph = value
	}
	unicode.Unified_Ideograph = Unified_Ideograph
	return 0
}

// lua_Upper_getter 获取 Upper 字段值
// Lua 用法: local value = obj.Upper
func lua_Upper_getter(L *lua.LState) int {
	var Upper = RangeTableToLuaValue(L, unicode.Upper)
	L.Push(Upper)
	return 1
}

// lua_Upper_setter 设置 Upper 字段值
// Lua 用法: obj.Upper = value
func lua_Upper_setter(L *lua.LState, index int) int {
	var Upper *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Upper = value
	}
	unicode.Upper = Upper
	return 0
}

// lua_Vai_getter 获取 Vai 字段值
// Lua 用法: local value = obj.Vai
func lua_Vai_getter(L *lua.LState) int {
	var Vai = RangeTableToLuaValue(L, unicode.Vai)
	L.Push(Vai)
	return 1
}

// lua_Vai_setter 设置 Vai 字段值
// Lua 用法: obj.Vai = value
func lua_Vai_setter(L *lua.LState, index int) int {
	var Vai *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Vai = value
	}
	unicode.Vai = Vai
	return 0
}

// lua_Variation_Selector_getter 获取 Variation_Selector 字段值
// Lua 用法: local value = obj.Variation_Selector
func lua_Variation_Selector_getter(L *lua.LState) int {
	var Variation_Selector = RangeTableToLuaValue(L, unicode.Variation_Selector)
	L.Push(Variation_Selector)
	return 1
}

// lua_Variation_Selector_setter 设置 Variation_Selector 字段值
// Lua 用法: obj.Variation_Selector = value
func lua_Variation_Selector_setter(L *lua.LState, index int) int {
	var Variation_Selector *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Variation_Selector = value
	}
	unicode.Variation_Selector = Variation_Selector
	return 0
}

// lua_Vithkuqi_getter 获取 Vithkuqi 字段值
// Lua 用法: local value = obj.Vithkuqi
func lua_Vithkuqi_getter(L *lua.LState) int {
	var Vithkuqi = RangeTableToLuaValue(L, unicode.Vithkuqi)
	L.Push(Vithkuqi)
	return 1
}

// lua_Vithkuqi_setter 设置 Vithkuqi 字段值
// Lua 用法: obj.Vithkuqi = value
func lua_Vithkuqi_setter(L *lua.LState, index int) int {
	var Vithkuqi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Vithkuqi = value
	}
	unicode.Vithkuqi = Vithkuqi
	return 0
}

// lua_Wancho_getter 获取 Wancho 字段值
// Lua 用法: local value = obj.Wancho
func lua_Wancho_getter(L *lua.LState) int {
	var Wancho = RangeTableToLuaValue(L, unicode.Wancho)
	L.Push(Wancho)
	return 1
}

// lua_Wancho_setter 设置 Wancho 字段值
// Lua 用法: obj.Wancho = value
func lua_Wancho_setter(L *lua.LState, index int) int {
	var Wancho *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Wancho = value
	}
	unicode.Wancho = Wancho
	return 0
}

// lua_Warang_Citi_getter 获取 Warang_Citi 字段值
// Lua 用法: local value = obj.Warang_Citi
func lua_Warang_Citi_getter(L *lua.LState) int {
	var Warang_Citi = RangeTableToLuaValue(L, unicode.Warang_Citi)
	L.Push(Warang_Citi)
	return 1
}

// lua_Warang_Citi_setter 设置 Warang_Citi 字段值
// Lua 用法: obj.Warang_Citi = value
func lua_Warang_Citi_setter(L *lua.LState, index int) int {
	var Warang_Citi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Warang_Citi = value
	}
	unicode.Warang_Citi = Warang_Citi
	return 0
}

// lua_White_Space_getter 获取 White_Space 字段值
// Lua 用法: local value = obj.White_Space
func lua_White_Space_getter(L *lua.LState) int {
	var White_Space = RangeTableToLuaValue(L, unicode.White_Space)
	L.Push(White_Space)
	return 1
}

// lua_White_Space_setter 设置 White_Space 字段值
// Lua 用法: obj.White_Space = value
func lua_White_Space_setter(L *lua.LState, index int) int {
	var White_Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		White_Space = value
	}
	unicode.White_Space = White_Space
	return 0
}

// lua_Yezidi_getter 获取 Yezidi 字段值
// Lua 用法: local value = obj.Yezidi
func lua_Yezidi_getter(L *lua.LState) int {
	var Yezidi = RangeTableToLuaValue(L, unicode.Yezidi)
	L.Push(Yezidi)
	return 1
}

// lua_Yezidi_setter 设置 Yezidi 字段值
// Lua 用法: obj.Yezidi = value
func lua_Yezidi_setter(L *lua.LState, index int) int {
	var Yezidi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Yezidi = value
	}
	unicode.Yezidi = Yezidi
	return 0
}

// lua_Yi_getter 获取 Yi 字段值
// Lua 用法: local value = obj.Yi
func lua_Yi_getter(L *lua.LState) int {
	var Yi = RangeTableToLuaValue(L, unicode.Yi)
	L.Push(Yi)
	return 1
}

// lua_Yi_setter 设置 Yi 字段值
// Lua 用法: obj.Yi = value
func lua_Yi_setter(L *lua.LState, index int) int {
	var Yi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Yi = value
	}
	unicode.Yi = Yi
	return 0
}

// lua_Z_getter 获取 Z 字段值
// Lua 用法: local value = obj.Z
func lua_Z_getter(L *lua.LState) int {
	var Z = RangeTableToLuaValue(L, unicode.Z)
	L.Push(Z)
	return 1
}

// lua_Z_setter 设置 Z 字段值
// Lua 用法: obj.Z = value
func lua_Z_setter(L *lua.LState, index int) int {
	var Z *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Z = value
	}
	unicode.Z = Z
	return 0
}

// lua_Zanabazar_Square_getter 获取 Zanabazar_Square 字段值
// Lua 用法: local value = obj.Zanabazar_Square
func lua_Zanabazar_Square_getter(L *lua.LState) int {
	var Zanabazar_Square = RangeTableToLuaValue(L, unicode.Zanabazar_Square)
	L.Push(Zanabazar_Square)
	return 1
}

// lua_Zanabazar_Square_setter 设置 Zanabazar_Square 字段值
// Lua 用法: obj.Zanabazar_Square = value
func lua_Zanabazar_Square_setter(L *lua.LState, index int) int {
	var Zanabazar_Square *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zanabazar_Square = value
	}
	unicode.Zanabazar_Square = Zanabazar_Square
	return 0
}

// lua_Zl_getter 获取 Zl 字段值
// Lua 用法: local value = obj.Zl
func lua_Zl_getter(L *lua.LState) int {
	var Zl = RangeTableToLuaValue(L, unicode.Zl)
	L.Push(Zl)
	return 1
}

// lua_Zl_setter 设置 Zl 字段值
// Lua 用法: obj.Zl = value
func lua_Zl_setter(L *lua.LState, index int) int {
	var Zl *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zl = value
	}
	unicode.Zl = Zl
	return 0
}

// lua_Zp_getter 获取 Zp 字段值
// Lua 用法: local value = obj.Zp
func lua_Zp_getter(L *lua.LState) int {
	var Zp = RangeTableToLuaValue(L, unicode.Zp)
	L.Push(Zp)
	return 1
}

// lua_Zp_setter 设置 Zp 字段值
// Lua 用法: obj.Zp = value
func lua_Zp_setter(L *lua.LState, index int) int {
	var Zp *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zp = value
	}
	unicode.Zp = Zp
	return 0
}

// lua_Zs_getter 获取 Zs 字段值
// Lua 用法: local value = obj.Zs
func lua_Zs_getter(L *lua.LState) int {
	var Zs = RangeTableToLuaValue(L, unicode.Zs)
	L.Push(Zs)
	return 1
}

// lua_Zs_setter 设置 Zs 字段值
// Lua 用法: obj.Zs = value
func lua_Zs_setter(L *lua.LState, index int) int {
	var Zs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zs = value
	}
	unicode.Zs = Zs
	return 0
}

// lua_LowerCase_getter 获取常量 LowerCase 的值
// Lua 用法: local value = mypkg.LowerCase
// 注意: 常量只读，无 setter
func lua_LowerCase_getter(L *lua.LState) int {
	var LowerCase = lua.LNumber(unicode.LowerCase)
	L.Push(LowerCase)
	return 1
}

// lua_MaxASCII_getter 获取常量 MaxASCII 的值
// Lua 用法: local value = mypkg.MaxASCII
// 注意: 常量只读，无 setter
func lua_MaxASCII_getter(L *lua.LState) int {
	var MaxASCII = lua.LNumber(unicode.MaxASCII)
	L.Push(MaxASCII)
	return 1
}

// lua_MaxCase_getter 获取常量 MaxCase 的值
// Lua 用法: local value = mypkg.MaxCase
// 注意: 常量只读，无 setter
func lua_MaxCase_getter(L *lua.LState) int {
	var MaxCase = lua.LNumber(unicode.MaxCase)
	L.Push(MaxCase)
	return 1
}

// lua_MaxLatin1_getter 获取常量 MaxLatin1 的值
// Lua 用法: local value = mypkg.MaxLatin1
// 注意: 常量只读，无 setter
func lua_MaxLatin1_getter(L *lua.LState) int {
	var MaxLatin1 = lua.LNumber(unicode.MaxLatin1)
	L.Push(MaxLatin1)
	return 1
}

// lua_MaxRune_getter 获取常量 MaxRune 的值
// Lua 用法: local value = mypkg.MaxRune
// 注意: 常量只读，无 setter
func lua_MaxRune_getter(L *lua.LState) int {
	var MaxRune = lua.LNumber(unicode.MaxRune)
	L.Push(MaxRune)
	return 1
}

// lua_ReplacementChar_getter 获取常量 ReplacementChar 的值
// Lua 用法: local value = mypkg.ReplacementChar
// 注意: 常量只读，无 setter
func lua_ReplacementChar_getter(L *lua.LState) int {
	var ReplacementChar = lua.LNumber(unicode.ReplacementChar)
	L.Push(ReplacementChar)
	return 1
}

// lua_TitleCase_getter 获取常量 TitleCase 的值
// Lua 用法: local value = mypkg.TitleCase
// 注意: 常量只读，无 setter
func lua_TitleCase_getter(L *lua.LState) int {
	var TitleCase = lua.LNumber(unicode.TitleCase)
	L.Push(TitleCase)
	return 1
}

// lua_UpperCase_getter 获取常量 UpperCase 的值
// Lua 用法: local value = mypkg.UpperCase
// 注意: 常量只读，无 setter
func lua_UpperCase_getter(L *lua.LState) int {
	var UpperCase = lua.LNumber(unicode.UpperCase)
	L.Push(UpperCase)
	return 1
}

// lua_UpperLower_getter 获取常量 UpperLower 的值
// Lua 用法: local value = mypkg.UpperLower
// 注意: 常量只读，无 setter
func lua_UpperLower_getter(L *lua.LState) int {
	var UpperLower = lua.LNumber(unicode.UpperLower)
	L.Push(UpperLower)
	return 1
}

// lua_Version_getter 获取常量 Version 的值
// Lua 用法: local value = mypkg.Version
// 注意: 常量只读，无 setter
func lua_Version_getter(L *lua.LState) int {
	var Version = lua.LString(unicode.Version)
	L.Push(Version)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("unicode") 时执行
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
			case "ASCII_Hex_Digit":
				return lua_ASCII_Hex_Digit_getter(L)
			case "Adlam":
				return lua_Adlam_getter(L)
			case "Ahom":
				return lua_Ahom_getter(L)
			case "Anatolian_Hieroglyphs":
				return lua_Anatolian_Hieroglyphs_getter(L)
			case "Arabic":
				return lua_Arabic_getter(L)
			case "Armenian":
				return lua_Armenian_getter(L)
			case "Avestan":
				return lua_Avestan_getter(L)
			case "AzeriCase":
				return lua_AzeriCase_getter(L)
			case "Balinese":
				return lua_Balinese_getter(L)
			case "Bamum":
				return lua_Bamum_getter(L)
			case "Bassa_Vah":
				return lua_Bassa_Vah_getter(L)
			case "Batak":
				return lua_Batak_getter(L)
			case "Bengali":
				return lua_Bengali_getter(L)
			case "Bhaiksuki":
				return lua_Bhaiksuki_getter(L)
			case "Bidi_Control":
				return lua_Bidi_Control_getter(L)
			case "Bopomofo":
				return lua_Bopomofo_getter(L)
			case "Brahmi":
				return lua_Brahmi_getter(L)
			case "Braille":
				return lua_Braille_getter(L)
			case "Buginese":
				return lua_Buginese_getter(L)
			case "Buhid":
				return lua_Buhid_getter(L)
			case "C":
				return lua_C_getter(L)
			case "Canadian_Aboriginal":
				return lua_Canadian_Aboriginal_getter(L)
			case "Carian":
				return lua_Carian_getter(L)
			case "CaseRanges":
				return lua_CaseRanges_getter(L)
			case "Categories":
				return lua_Categories_getter(L)
			case "Caucasian_Albanian":
				return lua_Caucasian_Albanian_getter(L)
			case "Cc":
				return lua_Cc_getter(L)
			case "Cf":
				return lua_Cf_getter(L)
			case "Chakma":
				return lua_Chakma_getter(L)
			case "Cham":
				return lua_Cham_getter(L)
			case "Cherokee":
				return lua_Cherokee_getter(L)
			case "Chorasmian":
				return lua_Chorasmian_getter(L)
			case "Co":
				return lua_Co_getter(L)
			case "Common":
				return lua_Common_getter(L)
			case "Coptic":
				return lua_Coptic_getter(L)
			case "Cs":
				return lua_Cs_getter(L)
			case "Cuneiform":
				return lua_Cuneiform_getter(L)
			case "Cypriot":
				return lua_Cypriot_getter(L)
			case "Cypro_Minoan":
				return lua_Cypro_Minoan_getter(L)
			case "Cyrillic":
				return lua_Cyrillic_getter(L)
			case "Dash":
				return lua_Dash_getter(L)
			case "Deprecated":
				return lua_Deprecated_getter(L)
			case "Deseret":
				return lua_Deseret_getter(L)
			case "Devanagari":
				return lua_Devanagari_getter(L)
			case "Diacritic":
				return lua_Diacritic_getter(L)
			case "Digit":
				return lua_Digit_getter(L)
			case "Dives_Akuru":
				return lua_Dives_Akuru_getter(L)
			case "Dogra":
				return lua_Dogra_getter(L)
			case "Duployan":
				return lua_Duployan_getter(L)
			case "Egyptian_Hieroglyphs":
				return lua_Egyptian_Hieroglyphs_getter(L)
			case "Elbasan":
				return lua_Elbasan_getter(L)
			case "Elymaic":
				return lua_Elymaic_getter(L)
			case "Ethiopic":
				return lua_Ethiopic_getter(L)
			case "Extender":
				return lua_Extender_getter(L)
			case "FoldCategory":
				return lua_FoldCategory_getter(L)
			case "FoldScript":
				return lua_FoldScript_getter(L)
			case "Georgian":
				return lua_Georgian_getter(L)
			case "Glagolitic":
				return lua_Glagolitic_getter(L)
			case "Gothic":
				return lua_Gothic_getter(L)
			case "Grantha":
				return lua_Grantha_getter(L)
			case "GraphicRanges":
				return lua_GraphicRanges_getter(L)
			case "Greek":
				return lua_Greek_getter(L)
			case "Gujarati":
				return lua_Gujarati_getter(L)
			case "Gunjala_Gondi":
				return lua_Gunjala_Gondi_getter(L)
			case "Gurmukhi":
				return lua_Gurmukhi_getter(L)
			case "Han":
				return lua_Han_getter(L)
			case "Hangul":
				return lua_Hangul_getter(L)
			case "Hanifi_Rohingya":
				return lua_Hanifi_Rohingya_getter(L)
			case "Hanunoo":
				return lua_Hanunoo_getter(L)
			case "Hatran":
				return lua_Hatran_getter(L)
			case "Hebrew":
				return lua_Hebrew_getter(L)
			case "Hex_Digit":
				return lua_Hex_Digit_getter(L)
			case "Hiragana":
				return lua_Hiragana_getter(L)
			case "Hyphen":
				return lua_Hyphen_getter(L)
			case "IDS_Binary_Operator":
				return lua_IDS_Binary_Operator_getter(L)
			case "IDS_Trinary_Operator":
				return lua_IDS_Trinary_Operator_getter(L)
			case "Ideographic":
				return lua_Ideographic_getter(L)
			case "Imperial_Aramaic":
				return lua_Imperial_Aramaic_getter(L)
			case "Inherited":
				return lua_Inherited_getter(L)
			case "Inscriptional_Pahlavi":
				return lua_Inscriptional_Pahlavi_getter(L)
			case "Inscriptional_Parthian":
				return lua_Inscriptional_Parthian_getter(L)
			case "Javanese":
				return lua_Javanese_getter(L)
			case "Join_Control":
				return lua_Join_Control_getter(L)
			case "Kaithi":
				return lua_Kaithi_getter(L)
			case "Kannada":
				return lua_Kannada_getter(L)
			case "Katakana":
				return lua_Katakana_getter(L)
			case "Kawi":
				return lua_Kawi_getter(L)
			case "Kayah_Li":
				return lua_Kayah_Li_getter(L)
			case "Kharoshthi":
				return lua_Kharoshthi_getter(L)
			case "Khitan_Small_Script":
				return lua_Khitan_Small_Script_getter(L)
			case "Khmer":
				return lua_Khmer_getter(L)
			case "Khojki":
				return lua_Khojki_getter(L)
			case "Khudawadi":
				return lua_Khudawadi_getter(L)
			case "L":
				return lua_L_getter(L)
			case "Lao":
				return lua_Lao_getter(L)
			case "Latin":
				return lua_Latin_getter(L)
			case "Lepcha":
				return lua_Lepcha_getter(L)
			case "Letter":
				return lua_Letter_getter(L)
			case "Limbu":
				return lua_Limbu_getter(L)
			case "Linear_A":
				return lua_Linear_A_getter(L)
			case "Linear_B":
				return lua_Linear_B_getter(L)
			case "Lisu":
				return lua_Lisu_getter(L)
			case "Ll":
				return lua_Ll_getter(L)
			case "Lm":
				return lua_Lm_getter(L)
			case "Lo":
				return lua_Lo_getter(L)
			case "Logical_Order_Exception":
				return lua_Logical_Order_Exception_getter(L)
			case "Lower":
				return lua_Lower_getter(L)
			case "Lt":
				return lua_Lt_getter(L)
			case "Lu":
				return lua_Lu_getter(L)
			case "Lycian":
				return lua_Lycian_getter(L)
			case "Lydian":
				return lua_Lydian_getter(L)
			case "M":
				return lua_M_getter(L)
			case "Mahajani":
				return lua_Mahajani_getter(L)
			case "Makasar":
				return lua_Makasar_getter(L)
			case "Malayalam":
				return lua_Malayalam_getter(L)
			case "Mandaic":
				return lua_Mandaic_getter(L)
			case "Manichaean":
				return lua_Manichaean_getter(L)
			case "Marchen":
				return lua_Marchen_getter(L)
			case "Mark":
				return lua_Mark_getter(L)
			case "Masaram_Gondi":
				return lua_Masaram_Gondi_getter(L)
			case "Mc":
				return lua_Mc_getter(L)
			case "Me":
				return lua_Me_getter(L)
			case "Medefaidrin":
				return lua_Medefaidrin_getter(L)
			case "Meetei_Mayek":
				return lua_Meetei_Mayek_getter(L)
			case "Mende_Kikakui":
				return lua_Mende_Kikakui_getter(L)
			case "Meroitic_Cursive":
				return lua_Meroitic_Cursive_getter(L)
			case "Meroitic_Hieroglyphs":
				return lua_Meroitic_Hieroglyphs_getter(L)
			case "Miao":
				return lua_Miao_getter(L)
			case "Mn":
				return lua_Mn_getter(L)
			case "Modi":
				return lua_Modi_getter(L)
			case "Mongolian":
				return lua_Mongolian_getter(L)
			case "Mro":
				return lua_Mro_getter(L)
			case "Multani":
				return lua_Multani_getter(L)
			case "Myanmar":
				return lua_Myanmar_getter(L)
			case "N":
				return lua_N_getter(L)
			case "Nabataean":
				return lua_Nabataean_getter(L)
			case "Nag_Mundari":
				return lua_Nag_Mundari_getter(L)
			case "Nandinagari":
				return lua_Nandinagari_getter(L)
			case "Nd":
				return lua_Nd_getter(L)
			case "New_Tai_Lue":
				return lua_New_Tai_Lue_getter(L)
			case "Newa":
				return lua_Newa_getter(L)
			case "Nko":
				return lua_Nko_getter(L)
			case "Nl":
				return lua_Nl_getter(L)
			case "No":
				return lua_No_getter(L)
			case "Noncharacter_Code_Point":
				return lua_Noncharacter_Code_Point_getter(L)
			case "Number":
				return lua_Number_getter(L)
			case "Nushu":
				return lua_Nushu_getter(L)
			case "Nyiakeng_Puachue_Hmong":
				return lua_Nyiakeng_Puachue_Hmong_getter(L)
			case "Ogham":
				return lua_Ogham_getter(L)
			case "Ol_Chiki":
				return lua_Ol_Chiki_getter(L)
			case "Old_Hungarian":
				return lua_Old_Hungarian_getter(L)
			case "Old_Italic":
				return lua_Old_Italic_getter(L)
			case "Old_North_Arabian":
				return lua_Old_North_Arabian_getter(L)
			case "Old_Permic":
				return lua_Old_Permic_getter(L)
			case "Old_Persian":
				return lua_Old_Persian_getter(L)
			case "Old_Sogdian":
				return lua_Old_Sogdian_getter(L)
			case "Old_South_Arabian":
				return lua_Old_South_Arabian_getter(L)
			case "Old_Turkic":
				return lua_Old_Turkic_getter(L)
			case "Old_Uyghur":
				return lua_Old_Uyghur_getter(L)
			case "Oriya":
				return lua_Oriya_getter(L)
			case "Osage":
				return lua_Osage_getter(L)
			case "Osmanya":
				return lua_Osmanya_getter(L)
			case "Other":
				return lua_Other_getter(L)
			case "Other_Alphabetic":
				return lua_Other_Alphabetic_getter(L)
			case "Other_Default_Ignorable_Code_Point":
				return lua_Other_Default_Ignorable_Code_Point_getter(L)
			case "Other_Grapheme_Extend":
				return lua_Other_Grapheme_Extend_getter(L)
			case "Other_ID_Continue":
				return lua_Other_ID_Continue_getter(L)
			case "Other_ID_Start":
				return lua_Other_ID_Start_getter(L)
			case "Other_Lowercase":
				return lua_Other_Lowercase_getter(L)
			case "Other_Math":
				return lua_Other_Math_getter(L)
			case "Other_Uppercase":
				return lua_Other_Uppercase_getter(L)
			case "P":
				return lua_P_getter(L)
			case "Pahawh_Hmong":
				return lua_Pahawh_Hmong_getter(L)
			case "Palmyrene":
				return lua_Palmyrene_getter(L)
			case "Pattern_Syntax":
				return lua_Pattern_Syntax_getter(L)
			case "Pattern_White_Space":
				return lua_Pattern_White_Space_getter(L)
			case "Pau_Cin_Hau":
				return lua_Pau_Cin_Hau_getter(L)
			case "Pc":
				return lua_Pc_getter(L)
			case "Pd":
				return lua_Pd_getter(L)
			case "Pe":
				return lua_Pe_getter(L)
			case "Pf":
				return lua_Pf_getter(L)
			case "Phags_Pa":
				return lua_Phags_Pa_getter(L)
			case "Phoenician":
				return lua_Phoenician_getter(L)
			case "Pi":
				return lua_Pi_getter(L)
			case "Po":
				return lua_Po_getter(L)
			case "Prepended_Concatenation_Mark":
				return lua_Prepended_Concatenation_Mark_getter(L)
			case "PrintRanges":
				return lua_PrintRanges_getter(L)
			case "Properties":
				return lua_Properties_getter(L)
			case "Ps":
				return lua_Ps_getter(L)
			case "Psalter_Pahlavi":
				return lua_Psalter_Pahlavi_getter(L)
			case "Punct":
				return lua_Punct_getter(L)
			case "Quotation_Mark":
				return lua_Quotation_Mark_getter(L)
			case "Radical":
				return lua_Radical_getter(L)
			case "Regional_Indicator":
				return lua_Regional_Indicator_getter(L)
			case "Rejang":
				return lua_Rejang_getter(L)
			case "Runic":
				return lua_Runic_getter(L)
			case "S":
				return lua_S_getter(L)
			case "STerm":
				return lua_STerm_getter(L)
			case "Samaritan":
				return lua_Samaritan_getter(L)
			case "Saurashtra":
				return lua_Saurashtra_getter(L)
			case "Sc":
				return lua_Sc_getter(L)
			case "Scripts":
				return lua_Scripts_getter(L)
			case "Sentence_Terminal":
				return lua_Sentence_Terminal_getter(L)
			case "Sharada":
				return lua_Sharada_getter(L)
			case "Shavian":
				return lua_Shavian_getter(L)
			case "Siddham":
				return lua_Siddham_getter(L)
			case "SignWriting":
				return lua_SignWriting_getter(L)
			case "Sinhala":
				return lua_Sinhala_getter(L)
			case "Sk":
				return lua_Sk_getter(L)
			case "Sm":
				return lua_Sm_getter(L)
			case "So":
				return lua_So_getter(L)
			case "Soft_Dotted":
				return lua_Soft_Dotted_getter(L)
			case "Sogdian":
				return lua_Sogdian_getter(L)
			case "Sora_Sompeng":
				return lua_Sora_Sompeng_getter(L)
			case "Soyombo":
				return lua_Soyombo_getter(L)
			case "Space":
				return lua_Space_getter(L)
			case "Sundanese":
				return lua_Sundanese_getter(L)
			case "Syloti_Nagri":
				return lua_Syloti_Nagri_getter(L)
			case "Symbol":
				return lua_Symbol_getter(L)
			case "Syriac":
				return lua_Syriac_getter(L)
			case "Tagalog":
				return lua_Tagalog_getter(L)
			case "Tagbanwa":
				return lua_Tagbanwa_getter(L)
			case "Tai_Le":
				return lua_Tai_Le_getter(L)
			case "Tai_Tham":
				return lua_Tai_Tham_getter(L)
			case "Tai_Viet":
				return lua_Tai_Viet_getter(L)
			case "Takri":
				return lua_Takri_getter(L)
			case "Tamil":
				return lua_Tamil_getter(L)
			case "Tangsa":
				return lua_Tangsa_getter(L)
			case "Tangut":
				return lua_Tangut_getter(L)
			case "Telugu":
				return lua_Telugu_getter(L)
			case "Terminal_Punctuation":
				return lua_Terminal_Punctuation_getter(L)
			case "Thaana":
				return lua_Thaana_getter(L)
			case "Thai":
				return lua_Thai_getter(L)
			case "Tibetan":
				return lua_Tibetan_getter(L)
			case "Tifinagh":
				return lua_Tifinagh_getter(L)
			case "Tirhuta":
				return lua_Tirhuta_getter(L)
			case "Title":
				return lua_Title_getter(L)
			case "Toto":
				return lua_Toto_getter(L)
			case "TurkishCase":
				return lua_TurkishCase_getter(L)
			case "Ugaritic":
				return lua_Ugaritic_getter(L)
			case "Unified_Ideograph":
				return lua_Unified_Ideograph_getter(L)
			case "Upper":
				return lua_Upper_getter(L)
			case "Vai":
				return lua_Vai_getter(L)
			case "Variation_Selector":
				return lua_Variation_Selector_getter(L)
			case "Vithkuqi":
				return lua_Vithkuqi_getter(L)
			case "Wancho":
				return lua_Wancho_getter(L)
			case "Warang_Citi":
				return lua_Warang_Citi_getter(L)
			case "White_Space":
				return lua_White_Space_getter(L)
			case "Yezidi":
				return lua_Yezidi_getter(L)
			case "Yi":
				return lua_Yi_getter(L)
			case "Z":
				return lua_Z_getter(L)
			case "Zanabazar_Square":
				return lua_Zanabazar_Square_getter(L)
			case "Zl":
				return lua_Zl_getter(L)
			case "Zp":
				return lua_Zp_getter(L)
			case "Zs":
				return lua_Zs_getter(L)
			case "LowerCase":
				return lua_LowerCase_getter(L)
			case "MaxASCII":
				return lua_MaxASCII_getter(L)
			case "MaxCase":
				return lua_MaxCase_getter(L)
			case "MaxLatin1":
				return lua_MaxLatin1_getter(L)
			case "MaxRune":
				return lua_MaxRune_getter(L)
			case "ReplacementChar":
				return lua_ReplacementChar_getter(L)
			case "TitleCase":
				return lua_TitleCase_getter(L)
			case "UpperCase":
				return lua_UpperCase_getter(L)
			case "UpperLower":
				return lua_UpperLower_getter(L)
			case "Version":
				return lua_Version_getter(L)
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
			case "ASCII_Hex_Digit":
				return lua_ASCII_Hex_Digit_setter(L, 3)
			case "Adlam":
				return lua_Adlam_setter(L, 3)
			case "Ahom":
				return lua_Ahom_setter(L, 3)
			case "Anatolian_Hieroglyphs":
				return lua_Anatolian_Hieroglyphs_setter(L, 3)
			case "Arabic":
				return lua_Arabic_setter(L, 3)
			case "Armenian":
				return lua_Armenian_setter(L, 3)
			case "Avestan":
				return lua_Avestan_setter(L, 3)
			case "AzeriCase":
				return lua_AzeriCase_setter(L, 3)
			case "Balinese":
				return lua_Balinese_setter(L, 3)
			case "Bamum":
				return lua_Bamum_setter(L, 3)
			case "Bassa_Vah":
				return lua_Bassa_Vah_setter(L, 3)
			case "Batak":
				return lua_Batak_setter(L, 3)
			case "Bengali":
				return lua_Bengali_setter(L, 3)
			case "Bhaiksuki":
				return lua_Bhaiksuki_setter(L, 3)
			case "Bidi_Control":
				return lua_Bidi_Control_setter(L, 3)
			case "Bopomofo":
				return lua_Bopomofo_setter(L, 3)
			case "Brahmi":
				return lua_Brahmi_setter(L, 3)
			case "Braille":
				return lua_Braille_setter(L, 3)
			case "Buginese":
				return lua_Buginese_setter(L, 3)
			case "Buhid":
				return lua_Buhid_setter(L, 3)
			case "C":
				return lua_C_setter(L, 3)
			case "Canadian_Aboriginal":
				return lua_Canadian_Aboriginal_setter(L, 3)
			case "Carian":
				return lua_Carian_setter(L, 3)
			case "CaseRanges":
				return lua_CaseRanges_setter(L, 3)
			case "Categories":
				return lua_Categories_setter(L, 3)
			case "Caucasian_Albanian":
				return lua_Caucasian_Albanian_setter(L, 3)
			case "Cc":
				return lua_Cc_setter(L, 3)
			case "Cf":
				return lua_Cf_setter(L, 3)
			case "Chakma":
				return lua_Chakma_setter(L, 3)
			case "Cham":
				return lua_Cham_setter(L, 3)
			case "Cherokee":
				return lua_Cherokee_setter(L, 3)
			case "Chorasmian":
				return lua_Chorasmian_setter(L, 3)
			case "Co":
				return lua_Co_setter(L, 3)
			case "Common":
				return lua_Common_setter(L, 3)
			case "Coptic":
				return lua_Coptic_setter(L, 3)
			case "Cs":
				return lua_Cs_setter(L, 3)
			case "Cuneiform":
				return lua_Cuneiform_setter(L, 3)
			case "Cypriot":
				return lua_Cypriot_setter(L, 3)
			case "Cypro_Minoan":
				return lua_Cypro_Minoan_setter(L, 3)
			case "Cyrillic":
				return lua_Cyrillic_setter(L, 3)
			case "Dash":
				return lua_Dash_setter(L, 3)
			case "Deprecated":
				return lua_Deprecated_setter(L, 3)
			case "Deseret":
				return lua_Deseret_setter(L, 3)
			case "Devanagari":
				return lua_Devanagari_setter(L, 3)
			case "Diacritic":
				return lua_Diacritic_setter(L, 3)
			case "Digit":
				return lua_Digit_setter(L, 3)
			case "Dives_Akuru":
				return lua_Dives_Akuru_setter(L, 3)
			case "Dogra":
				return lua_Dogra_setter(L, 3)
			case "Duployan":
				return lua_Duployan_setter(L, 3)
			case "Egyptian_Hieroglyphs":
				return lua_Egyptian_Hieroglyphs_setter(L, 3)
			case "Elbasan":
				return lua_Elbasan_setter(L, 3)
			case "Elymaic":
				return lua_Elymaic_setter(L, 3)
			case "Ethiopic":
				return lua_Ethiopic_setter(L, 3)
			case "Extender":
				return lua_Extender_setter(L, 3)
			case "FoldCategory":
				return lua_FoldCategory_setter(L, 3)
			case "FoldScript":
				return lua_FoldScript_setter(L, 3)
			case "Georgian":
				return lua_Georgian_setter(L, 3)
			case "Glagolitic":
				return lua_Glagolitic_setter(L, 3)
			case "Gothic":
				return lua_Gothic_setter(L, 3)
			case "Grantha":
				return lua_Grantha_setter(L, 3)
			case "GraphicRanges":
				return lua_GraphicRanges_setter(L, 3)
			case "Greek":
				return lua_Greek_setter(L, 3)
			case "Gujarati":
				return lua_Gujarati_setter(L, 3)
			case "Gunjala_Gondi":
				return lua_Gunjala_Gondi_setter(L, 3)
			case "Gurmukhi":
				return lua_Gurmukhi_setter(L, 3)
			case "Han":
				return lua_Han_setter(L, 3)
			case "Hangul":
				return lua_Hangul_setter(L, 3)
			case "Hanifi_Rohingya":
				return lua_Hanifi_Rohingya_setter(L, 3)
			case "Hanunoo":
				return lua_Hanunoo_setter(L, 3)
			case "Hatran":
				return lua_Hatran_setter(L, 3)
			case "Hebrew":
				return lua_Hebrew_setter(L, 3)
			case "Hex_Digit":
				return lua_Hex_Digit_setter(L, 3)
			case "Hiragana":
				return lua_Hiragana_setter(L, 3)
			case "Hyphen":
				return lua_Hyphen_setter(L, 3)
			case "IDS_Binary_Operator":
				return lua_IDS_Binary_Operator_setter(L, 3)
			case "IDS_Trinary_Operator":
				return lua_IDS_Trinary_Operator_setter(L, 3)
			case "Ideographic":
				return lua_Ideographic_setter(L, 3)
			case "Imperial_Aramaic":
				return lua_Imperial_Aramaic_setter(L, 3)
			case "Inherited":
				return lua_Inherited_setter(L, 3)
			case "Inscriptional_Pahlavi":
				return lua_Inscriptional_Pahlavi_setter(L, 3)
			case "Inscriptional_Parthian":
				return lua_Inscriptional_Parthian_setter(L, 3)
			case "Javanese":
				return lua_Javanese_setter(L, 3)
			case "Join_Control":
				return lua_Join_Control_setter(L, 3)
			case "Kaithi":
				return lua_Kaithi_setter(L, 3)
			case "Kannada":
				return lua_Kannada_setter(L, 3)
			case "Katakana":
				return lua_Katakana_setter(L, 3)
			case "Kawi":
				return lua_Kawi_setter(L, 3)
			case "Kayah_Li":
				return lua_Kayah_Li_setter(L, 3)
			case "Kharoshthi":
				return lua_Kharoshthi_setter(L, 3)
			case "Khitan_Small_Script":
				return lua_Khitan_Small_Script_setter(L, 3)
			case "Khmer":
				return lua_Khmer_setter(L, 3)
			case "Khojki":
				return lua_Khojki_setter(L, 3)
			case "Khudawadi":
				return lua_Khudawadi_setter(L, 3)
			case "L":
				return lua_L_setter(L, 3)
			case "Lao":
				return lua_Lao_setter(L, 3)
			case "Latin":
				return lua_Latin_setter(L, 3)
			case "Lepcha":
				return lua_Lepcha_setter(L, 3)
			case "Letter":
				return lua_Letter_setter(L, 3)
			case "Limbu":
				return lua_Limbu_setter(L, 3)
			case "Linear_A":
				return lua_Linear_A_setter(L, 3)
			case "Linear_B":
				return lua_Linear_B_setter(L, 3)
			case "Lisu":
				return lua_Lisu_setter(L, 3)
			case "Ll":
				return lua_Ll_setter(L, 3)
			case "Lm":
				return lua_Lm_setter(L, 3)
			case "Lo":
				return lua_Lo_setter(L, 3)
			case "Logical_Order_Exception":
				return lua_Logical_Order_Exception_setter(L, 3)
			case "Lower":
				return lua_Lower_setter(L, 3)
			case "Lt":
				return lua_Lt_setter(L, 3)
			case "Lu":
				return lua_Lu_setter(L, 3)
			case "Lycian":
				return lua_Lycian_setter(L, 3)
			case "Lydian":
				return lua_Lydian_setter(L, 3)
			case "M":
				return lua_M_setter(L, 3)
			case "Mahajani":
				return lua_Mahajani_setter(L, 3)
			case "Makasar":
				return lua_Makasar_setter(L, 3)
			case "Malayalam":
				return lua_Malayalam_setter(L, 3)
			case "Mandaic":
				return lua_Mandaic_setter(L, 3)
			case "Manichaean":
				return lua_Manichaean_setter(L, 3)
			case "Marchen":
				return lua_Marchen_setter(L, 3)
			case "Mark":
				return lua_Mark_setter(L, 3)
			case "Masaram_Gondi":
				return lua_Masaram_Gondi_setter(L, 3)
			case "Mc":
				return lua_Mc_setter(L, 3)
			case "Me":
				return lua_Me_setter(L, 3)
			case "Medefaidrin":
				return lua_Medefaidrin_setter(L, 3)
			case "Meetei_Mayek":
				return lua_Meetei_Mayek_setter(L, 3)
			case "Mende_Kikakui":
				return lua_Mende_Kikakui_setter(L, 3)
			case "Meroitic_Cursive":
				return lua_Meroitic_Cursive_setter(L, 3)
			case "Meroitic_Hieroglyphs":
				return lua_Meroitic_Hieroglyphs_setter(L, 3)
			case "Miao":
				return lua_Miao_setter(L, 3)
			case "Mn":
				return lua_Mn_setter(L, 3)
			case "Modi":
				return lua_Modi_setter(L, 3)
			case "Mongolian":
				return lua_Mongolian_setter(L, 3)
			case "Mro":
				return lua_Mro_setter(L, 3)
			case "Multani":
				return lua_Multani_setter(L, 3)
			case "Myanmar":
				return lua_Myanmar_setter(L, 3)
			case "N":
				return lua_N_setter(L, 3)
			case "Nabataean":
				return lua_Nabataean_setter(L, 3)
			case "Nag_Mundari":
				return lua_Nag_Mundari_setter(L, 3)
			case "Nandinagari":
				return lua_Nandinagari_setter(L, 3)
			case "Nd":
				return lua_Nd_setter(L, 3)
			case "New_Tai_Lue":
				return lua_New_Tai_Lue_setter(L, 3)
			case "Newa":
				return lua_Newa_setter(L, 3)
			case "Nko":
				return lua_Nko_setter(L, 3)
			case "Nl":
				return lua_Nl_setter(L, 3)
			case "No":
				return lua_No_setter(L, 3)
			case "Noncharacter_Code_Point":
				return lua_Noncharacter_Code_Point_setter(L, 3)
			case "Number":
				return lua_Number_setter(L, 3)
			case "Nushu":
				return lua_Nushu_setter(L, 3)
			case "Nyiakeng_Puachue_Hmong":
				return lua_Nyiakeng_Puachue_Hmong_setter(L, 3)
			case "Ogham":
				return lua_Ogham_setter(L, 3)
			case "Ol_Chiki":
				return lua_Ol_Chiki_setter(L, 3)
			case "Old_Hungarian":
				return lua_Old_Hungarian_setter(L, 3)
			case "Old_Italic":
				return lua_Old_Italic_setter(L, 3)
			case "Old_North_Arabian":
				return lua_Old_North_Arabian_setter(L, 3)
			case "Old_Permic":
				return lua_Old_Permic_setter(L, 3)
			case "Old_Persian":
				return lua_Old_Persian_setter(L, 3)
			case "Old_Sogdian":
				return lua_Old_Sogdian_setter(L, 3)
			case "Old_South_Arabian":
				return lua_Old_South_Arabian_setter(L, 3)
			case "Old_Turkic":
				return lua_Old_Turkic_setter(L, 3)
			case "Old_Uyghur":
				return lua_Old_Uyghur_setter(L, 3)
			case "Oriya":
				return lua_Oriya_setter(L, 3)
			case "Osage":
				return lua_Osage_setter(L, 3)
			case "Osmanya":
				return lua_Osmanya_setter(L, 3)
			case "Other":
				return lua_Other_setter(L, 3)
			case "Other_Alphabetic":
				return lua_Other_Alphabetic_setter(L, 3)
			case "Other_Default_Ignorable_Code_Point":
				return lua_Other_Default_Ignorable_Code_Point_setter(L, 3)
			case "Other_Grapheme_Extend":
				return lua_Other_Grapheme_Extend_setter(L, 3)
			case "Other_ID_Continue":
				return lua_Other_ID_Continue_setter(L, 3)
			case "Other_ID_Start":
				return lua_Other_ID_Start_setter(L, 3)
			case "Other_Lowercase":
				return lua_Other_Lowercase_setter(L, 3)
			case "Other_Math":
				return lua_Other_Math_setter(L, 3)
			case "Other_Uppercase":
				return lua_Other_Uppercase_setter(L, 3)
			case "P":
				return lua_P_setter(L, 3)
			case "Pahawh_Hmong":
				return lua_Pahawh_Hmong_setter(L, 3)
			case "Palmyrene":
				return lua_Palmyrene_setter(L, 3)
			case "Pattern_Syntax":
				return lua_Pattern_Syntax_setter(L, 3)
			case "Pattern_White_Space":
				return lua_Pattern_White_Space_setter(L, 3)
			case "Pau_Cin_Hau":
				return lua_Pau_Cin_Hau_setter(L, 3)
			case "Pc":
				return lua_Pc_setter(L, 3)
			case "Pd":
				return lua_Pd_setter(L, 3)
			case "Pe":
				return lua_Pe_setter(L, 3)
			case "Pf":
				return lua_Pf_setter(L, 3)
			case "Phags_Pa":
				return lua_Phags_Pa_setter(L, 3)
			case "Phoenician":
				return lua_Phoenician_setter(L, 3)
			case "Pi":
				return lua_Pi_setter(L, 3)
			case "Po":
				return lua_Po_setter(L, 3)
			case "Prepended_Concatenation_Mark":
				return lua_Prepended_Concatenation_Mark_setter(L, 3)
			case "PrintRanges":
				return lua_PrintRanges_setter(L, 3)
			case "Properties":
				return lua_Properties_setter(L, 3)
			case "Ps":
				return lua_Ps_setter(L, 3)
			case "Psalter_Pahlavi":
				return lua_Psalter_Pahlavi_setter(L, 3)
			case "Punct":
				return lua_Punct_setter(L, 3)
			case "Quotation_Mark":
				return lua_Quotation_Mark_setter(L, 3)
			case "Radical":
				return lua_Radical_setter(L, 3)
			case "Regional_Indicator":
				return lua_Regional_Indicator_setter(L, 3)
			case "Rejang":
				return lua_Rejang_setter(L, 3)
			case "Runic":
				return lua_Runic_setter(L, 3)
			case "S":
				return lua_S_setter(L, 3)
			case "STerm":
				return lua_STerm_setter(L, 3)
			case "Samaritan":
				return lua_Samaritan_setter(L, 3)
			case "Saurashtra":
				return lua_Saurashtra_setter(L, 3)
			case "Sc":
				return lua_Sc_setter(L, 3)
			case "Scripts":
				return lua_Scripts_setter(L, 3)
			case "Sentence_Terminal":
				return lua_Sentence_Terminal_setter(L, 3)
			case "Sharada":
				return lua_Sharada_setter(L, 3)
			case "Shavian":
				return lua_Shavian_setter(L, 3)
			case "Siddham":
				return lua_Siddham_setter(L, 3)
			case "SignWriting":
				return lua_SignWriting_setter(L, 3)
			case "Sinhala":
				return lua_Sinhala_setter(L, 3)
			case "Sk":
				return lua_Sk_setter(L, 3)
			case "Sm":
				return lua_Sm_setter(L, 3)
			case "So":
				return lua_So_setter(L, 3)
			case "Soft_Dotted":
				return lua_Soft_Dotted_setter(L, 3)
			case "Sogdian":
				return lua_Sogdian_setter(L, 3)
			case "Sora_Sompeng":
				return lua_Sora_Sompeng_setter(L, 3)
			case "Soyombo":
				return lua_Soyombo_setter(L, 3)
			case "Space":
				return lua_Space_setter(L, 3)
			case "Sundanese":
				return lua_Sundanese_setter(L, 3)
			case "Syloti_Nagri":
				return lua_Syloti_Nagri_setter(L, 3)
			case "Symbol":
				return lua_Symbol_setter(L, 3)
			case "Syriac":
				return lua_Syriac_setter(L, 3)
			case "Tagalog":
				return lua_Tagalog_setter(L, 3)
			case "Tagbanwa":
				return lua_Tagbanwa_setter(L, 3)
			case "Tai_Le":
				return lua_Tai_Le_setter(L, 3)
			case "Tai_Tham":
				return lua_Tai_Tham_setter(L, 3)
			case "Tai_Viet":
				return lua_Tai_Viet_setter(L, 3)
			case "Takri":
				return lua_Takri_setter(L, 3)
			case "Tamil":
				return lua_Tamil_setter(L, 3)
			case "Tangsa":
				return lua_Tangsa_setter(L, 3)
			case "Tangut":
				return lua_Tangut_setter(L, 3)
			case "Telugu":
				return lua_Telugu_setter(L, 3)
			case "Terminal_Punctuation":
				return lua_Terminal_Punctuation_setter(L, 3)
			case "Thaana":
				return lua_Thaana_setter(L, 3)
			case "Thai":
				return lua_Thai_setter(L, 3)
			case "Tibetan":
				return lua_Tibetan_setter(L, 3)
			case "Tifinagh":
				return lua_Tifinagh_setter(L, 3)
			case "Tirhuta":
				return lua_Tirhuta_setter(L, 3)
			case "Title":
				return lua_Title_setter(L, 3)
			case "Toto":
				return lua_Toto_setter(L, 3)
			case "TurkishCase":
				return lua_TurkishCase_setter(L, 3)
			case "Ugaritic":
				return lua_Ugaritic_setter(L, 3)
			case "Unified_Ideograph":
				return lua_Unified_Ideograph_setter(L, 3)
			case "Upper":
				return lua_Upper_setter(L, 3)
			case "Vai":
				return lua_Vai_setter(L, 3)
			case "Variation_Selector":
				return lua_Variation_Selector_setter(L, 3)
			case "Vithkuqi":
				return lua_Vithkuqi_setter(L, 3)
			case "Wancho":
				return lua_Wancho_setter(L, 3)
			case "Warang_Citi":
				return lua_Warang_Citi_setter(L, 3)
			case "White_Space":
				return lua_White_Space_setter(L, 3)
			case "Yezidi":
				return lua_Yezidi_setter(L, 3)
			case "Yi":
				return lua_Yi_setter(L, 3)
			case "Z":
				return lua_Z_setter(L, 3)
			case "Zanabazar_Square":
				return lua_Zanabazar_Square_setter(L, 3)
			case "Zl":
				return lua_Zl_setter(L, 3)
			case "Zp":
				return lua_Zp_setter(L, 3)
			case "Zs":
				return lua_Zs_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("In", L.NewFunction(lua_In))
	tb.RawSetString("Is", L.NewFunction(lua_Is))
	tb.RawSetString("IsControl", L.NewFunction(lua_IsControl))
	tb.RawSetString("IsDigit", L.NewFunction(lua_IsDigit))
	tb.RawSetString("IsGraphic", L.NewFunction(lua_IsGraphic))
	tb.RawSetString("IsLetter", L.NewFunction(lua_IsLetter))
	tb.RawSetString("IsLower", L.NewFunction(lua_IsLower))
	tb.RawSetString("IsMark", L.NewFunction(lua_IsMark))
	tb.RawSetString("IsNumber", L.NewFunction(lua_IsNumber))
	tb.RawSetString("IsOneOf", L.NewFunction(lua_IsOneOf))
	tb.RawSetString("IsPrint", L.NewFunction(lua_IsPrint))
	tb.RawSetString("IsPunct", L.NewFunction(lua_IsPunct))
	tb.RawSetString("IsSpace", L.NewFunction(lua_IsSpace))
	tb.RawSetString("IsSymbol", L.NewFunction(lua_IsSymbol))
	tb.RawSetString("IsTitle", L.NewFunction(lua_IsTitle))
	tb.RawSetString("IsUpper", L.NewFunction(lua_IsUpper))
	tb.RawSetString("SimpleFold", L.NewFunction(lua_SimpleFold))
	tb.RawSetString("To", L.NewFunction(lua_To))
	tb.RawSetString("ToLower", L.NewFunction(lua_ToLower))
	tb.RawSetString("ToTitle", L.NewFunction(lua_ToTitle))
	tb.RawSetString("ToUpper", L.NewFunction(lua_ToUpper))

	// 注册所有类型
	registerCaseRange(L, tb)
	registerRange16(L, tb)
	registerRange32(L, tb)
	registerRangeTable(L, tb)
	registerSpecialCase(L, tb)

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
//	local mypkg = require("unicode")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
