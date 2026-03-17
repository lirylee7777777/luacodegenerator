package lua_parser

import (
	"go/types"
	"luacodegenerator/pkg/converter"
	"luacodegenerator/pkg/parser"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "parser"

// ============================================================
//
// # ArrayInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.ArrayInfo
// Lua 类型: ArrayInfo
// Metatable 名称: parser.ArrayInfo
// LuaValueToArrayInfo 将 Lua 值转换为 Go *parser.ArrayInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.ArrayInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToArrayInfo(L *lua.LState, lv lua.LValue) *parser.ArrayInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.ArrayInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.ArrayInfo'")
		return nil
	}
	return obj
}

// ArrayInfoToLuaValue 将 Go *parser.ArrayInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ArrayInfoToLuaValue(L *lua.LState, obj *parser.ArrayInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.ArrayInfo")
}

// lua_ArrayInfo_ItemInfo_getter 获取 ArrayInfo.ItemInfo 字段值
// Lua 用法: local value = obj.ItemInfo
func lua_ArrayInfo_ItemInfo_getter(L *lua.LState, obj *parser.ArrayInfo) int {
	var ItemInfo = VarInfoToLuaValue(L, obj.ItemInfo)
	L.Push(ItemInfo)
	return 1
}

// lua_ArrayInfo_ItemInfo_setter 设置 ArrayInfo.ItemInfo 字段值
// Lua 用法: obj.ItemInfo = value
func lua_ArrayInfo_ItemInfo_setter(L *lua.LState, obj *parser.ArrayInfo, index int) int {
	var ItemInfo *parser.VarInfo
	if value := LuaValueToVarInfo(L, L.Get(index)); value != nil {
		ItemInfo = value
	}
	obj.ItemInfo = ItemInfo
	return 0
}

// registerArrayInfo 注册 ArrayInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerArrayInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.ArrayInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToArrayInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ItemInfo":
				return lua_ArrayInfo_ItemInfo_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToArrayInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ItemInfo":
				return lua_ArrayInfo_ItemInfo_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.ArrayInfo { return new(parser.ArrayInfo) }
	convertFunc := ArrayInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ArrayInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ArrayInfo", tb)
}

// ============================================================
//
// # CommonInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.CommonInfo
// Lua 类型: CommonInfo
// Metatable 名称: parser.CommonInfo
// LuaValueToCommonInfo 将 Lua 值转换为 Go *parser.CommonInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.CommonInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCommonInfo(L *lua.LState, lv lua.LValue) *parser.CommonInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.CommonInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.CommonInfo'")
		return nil
	}
	return obj
}

// CommonInfoToLuaValue 将 Go *parser.CommonInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CommonInfoToLuaValue(L *lua.LState, obj *parser.CommonInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.CommonInfo")
}

// lua_CommonInfo_Name_getter 获取 CommonInfo.Name 字段值
// Lua 用法: local value = obj.Name
func lua_CommonInfo_Name_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_CommonInfo_Name_setter 设置 CommonInfo.Name 字段值
// Lua 用法: obj.Name = value
func lua_CommonInfo_Name_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_CommonInfo_PackageName_getter 获取 CommonInfo.PackageName 字段值
// Lua 用法: local value = obj.PackageName
func lua_CommonInfo_PackageName_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var PackageName = lua.LString(obj.PackageName)
	L.Push(PackageName)
	return 1
}

// lua_CommonInfo_PackageName_setter 设置 CommonInfo.PackageName 字段值
// Lua 用法: obj.PackageName = value
func lua_CommonInfo_PackageName_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var PackageName = (string)(lua.LVAsString(L.Get(index)))
	obj.PackageName = PackageName
	return 0
}

// lua_CommonInfo_Doc_getter 获取 CommonInfo.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_CommonInfo_Doc_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var Doc = lua.LString(obj.Doc)
	L.Push(Doc)
	return 1
}

// lua_CommonInfo_Doc_setter 设置 CommonInfo.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_CommonInfo_Doc_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var Doc = (string)(lua.LVAsString(L.Get(index)))
	obj.Doc = Doc
	return 0
}

// lua_CommonInfo_IsExported_getter 获取 CommonInfo.IsExported 字段值
// Lua 用法: local value = obj.IsExported
func lua_CommonInfo_IsExported_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var IsExported = lua.LBool(obj.IsExported)
	L.Push(IsExported)
	return 1
}

// lua_CommonInfo_IsExported_setter 设置 CommonInfo.IsExported 字段值
// Lua 用法: obj.IsExported = value
func lua_CommonInfo_IsExported_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var IsExported = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsExported = IsExported
	return 0
}

// lua_CommonInfo_Type_getter 获取 CommonInfo.Type 字段值
// Lua 用法: local value = obj.Type
func lua_CommonInfo_Type_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var Type = converter.GoAnyToLuaValue(L, obj.Type)
	L.Push(Type)
	return 1
}

// lua_CommonInfo_Type_setter 设置 CommonInfo.Type 字段值
// Lua 用法: obj.Type = value
func lua_CommonInfo_Type_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var Type = converter.LuaValueToGoAny(L, L.Get(index)).(types.Type)
	obj.Type = Type
	return 0
}

// lua_CommonInfo_TypeName_getter 获取 CommonInfo.TypeName 字段值
// Lua 用法: local value = obj.TypeName
func lua_CommonInfo_TypeName_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var TypeName = lua.LString(obj.TypeName)
	L.Push(TypeName)
	return 1
}

// lua_CommonInfo_TypeName_setter 设置 CommonInfo.TypeName 字段值
// Lua 用法: obj.TypeName = value
func lua_CommonInfo_TypeName_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var TypeName = (string)(lua.LVAsString(L.Get(index)))
	obj.TypeName = TypeName
	return 0
}

// lua_CommonInfo_BasicTypeName_getter 获取 CommonInfo.BasicTypeName 字段值
// Lua 用法: local value = obj.BasicTypeName
func lua_CommonInfo_BasicTypeName_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var BasicTypeName = lua.LString(obj.BasicTypeName)
	L.Push(BasicTypeName)
	return 1
}

// lua_CommonInfo_BasicTypeName_setter 设置 CommonInfo.BasicTypeName 字段值
// Lua 用法: obj.BasicTypeName = value
func lua_CommonInfo_BasicTypeName_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var BasicTypeName = (string)(lua.LVAsString(L.Get(index)))
	obj.BasicTypeName = BasicTypeName
	return 0
}

// lua_CommonInfo_Tags_getter 获取 CommonInfo.Tags 字段值
// Lua 用法: local value = obj.Tags
func lua_CommonInfo_Tags_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var Tags = lua.LString(obj.Tags)
	L.Push(Tags)
	return 1
}

// lua_CommonInfo_Tags_setter 设置 CommonInfo.Tags 字段值
// Lua 用法: obj.Tags = value
func lua_CommonInfo_Tags_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var Tags = (string)(lua.LVAsString(L.Get(index)))
	obj.Tags = Tags
	return 0
}

// lua_CommonInfo_GoTypeName_getter 获取 CommonInfo.GoTypeName 字段值
// Lua 用法: local value = obj.GoTypeName
func lua_CommonInfo_GoTypeName_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var GoTypeName = lua.LString(obj.GoTypeName)
	L.Push(GoTypeName)
	return 1
}

// lua_CommonInfo_GoTypeName_setter 设置 CommonInfo.GoTypeName 字段值
// Lua 用法: obj.GoTypeName = value
func lua_CommonInfo_GoTypeName_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var GoTypeName = (string)(lua.LVAsString(L.Get(index)))
	obj.GoTypeName = GoTypeName
	return 0
}

// lua_CommonInfo_LuaTypeName_getter 获取 CommonInfo.LuaTypeName 字段值
// Lua 用法: local value = obj.LuaTypeName
func lua_CommonInfo_LuaTypeName_getter(L *lua.LState, obj *parser.CommonInfo) int {
	var LuaTypeName = lua.LString(obj.LuaTypeName)
	L.Push(LuaTypeName)
	return 1
}

// lua_CommonInfo_LuaTypeName_setter 设置 CommonInfo.LuaTypeName 字段值
// Lua 用法: obj.LuaTypeName = value
func lua_CommonInfo_LuaTypeName_setter(L *lua.LState, obj *parser.CommonInfo, index int) int {
	var LuaTypeName = (string)(lua.LVAsString(L.Get(index)))
	obj.LuaTypeName = LuaTypeName
	return 0
}

// registerCommonInfo 注册 CommonInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCommonInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.CommonInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCommonInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_CommonInfo_Name_getter(L, obj)
			case "PackageName":
				return lua_CommonInfo_PackageName_getter(L, obj)
			case "Doc":
				return lua_CommonInfo_Doc_getter(L, obj)
			case "IsExported":
				return lua_CommonInfo_IsExported_getter(L, obj)
			case "Type":
				return lua_CommonInfo_Type_getter(L, obj)
			case "TypeName":
				return lua_CommonInfo_TypeName_getter(L, obj)
			case "BasicTypeName":
				return lua_CommonInfo_BasicTypeName_getter(L, obj)
			case "Tags":
				return lua_CommonInfo_Tags_getter(L, obj)
			case "GoTypeName":
				return lua_CommonInfo_GoTypeName_getter(L, obj)
			case "LuaTypeName":
				return lua_CommonInfo_LuaTypeName_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCommonInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_CommonInfo_Name_setter(L, obj, 3)
			case "PackageName":
				return lua_CommonInfo_PackageName_setter(L, obj, 3)
			case "Doc":
				return lua_CommonInfo_Doc_setter(L, obj, 3)
			case "IsExported":
				return lua_CommonInfo_IsExported_setter(L, obj, 3)
			case "Type":
				return lua_CommonInfo_Type_setter(L, obj, 3)
			case "TypeName":
				return lua_CommonInfo_TypeName_setter(L, obj, 3)
			case "BasicTypeName":
				return lua_CommonInfo_BasicTypeName_setter(L, obj, 3)
			case "Tags":
				return lua_CommonInfo_Tags_setter(L, obj, 3)
			case "GoTypeName":
				return lua_CommonInfo_GoTypeName_setter(L, obj, 3)
			case "LuaTypeName":
				return lua_CommonInfo_LuaTypeName_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.CommonInfo { return new(parser.CommonInfo) }
	convertFunc := CommonInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CommonInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CommonInfo", tb)
}

// ============================================================
//
// # FuncInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.FuncInfo
// Lua 类型: FuncInfo
// Metatable 名称: parser.FuncInfo
// LuaValueToFuncInfo 将 Lua 值转换为 Go *parser.FuncInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.FuncInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFuncInfo(L *lua.LState, lv lua.LValue) *parser.FuncInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.FuncInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.FuncInfo'")
		return nil
	}
	return obj
}

// FuncInfoToLuaValue 将 Go *parser.FuncInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncInfoToLuaValue(L *lua.LState, obj *parser.FuncInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.FuncInfo")
}

// lua_FuncInfo_ParamsInfo_getter 获取 FuncInfo.ParamsInfo 字段值
// Lua 用法: local value = obj.ParamsInfo
func lua_FuncInfo_ParamsInfo_getter(L *lua.LState, obj *parser.FuncInfo) int {
	var ParamsInfo = L.NewTable()
	if len(obj.ParamsInfo) > 0 {
		for _, gv := range obj.ParamsInfo {
			var ParamsInfo_item = VarInfoToLuaValue(L, gv)
			ParamsInfo.Append(ParamsInfo_item)
		}
	}
	L.Push(ParamsInfo)
	return 1
}

// lua_FuncInfo_ParamsInfo_setter 设置 FuncInfo.ParamsInfo 字段值
// Lua 用法: obj.ParamsInfo = value
func lua_FuncInfo_ParamsInfo_setter(L *lua.LState, obj *parser.FuncInfo, index int) int {
	var ParamsInfo = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			ParamsInfo = append(ParamsInfo, gv)
		}
	}
	obj.ParamsInfo = ParamsInfo
	return 0
}

// lua_FuncInfo_ResultsInfo_getter 获取 FuncInfo.ResultsInfo 字段值
// Lua 用法: local value = obj.ResultsInfo
func lua_FuncInfo_ResultsInfo_getter(L *lua.LState, obj *parser.FuncInfo) int {
	var ResultsInfo = L.NewTable()
	if len(obj.ResultsInfo) > 0 {
		for _, gv := range obj.ResultsInfo {
			var ResultsInfo_item = VarInfoToLuaValue(L, gv)
			ResultsInfo.Append(ResultsInfo_item)
		}
	}
	L.Push(ResultsInfo)
	return 1
}

// lua_FuncInfo_ResultsInfo_setter 设置 FuncInfo.ResultsInfo 字段值
// Lua 用法: obj.ResultsInfo = value
func lua_FuncInfo_ResultsInfo_setter(L *lua.LState, obj *parser.FuncInfo, index int) int {
	var ResultsInfo = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			ResultsInfo = append(ResultsInfo, gv)
		}
	}
	obj.ResultsInfo = ResultsInfo
	return 0
}

// lua_FuncInfo_IsVariadic_getter 获取 FuncInfo.IsVariadic 字段值
// Lua 用法: local value = obj.IsVariadic
func lua_FuncInfo_IsVariadic_getter(L *lua.LState, obj *parser.FuncInfo) int {
	var IsVariadic = lua.LBool(obj.IsVariadic)
	L.Push(IsVariadic)
	return 1
}

// lua_FuncInfo_IsVariadic_setter 设置 FuncInfo.IsVariadic 字段值
// Lua 用法: obj.IsVariadic = value
func lua_FuncInfo_IsVariadic_setter(L *lua.LState, obj *parser.FuncInfo, index int) int {
	var IsVariadic = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsVariadic = IsVariadic
	return 0
}

// registerFuncInfo 注册 FuncInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFuncInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.FuncInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFuncInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ParamsInfo":
				return lua_FuncInfo_ParamsInfo_getter(L, obj)
			case "ResultsInfo":
				return lua_FuncInfo_ResultsInfo_getter(L, obj)
			case "IsVariadic":
				return lua_FuncInfo_IsVariadic_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFuncInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ParamsInfo":
				return lua_FuncInfo_ParamsInfo_setter(L, obj, 3)
			case "ResultsInfo":
				return lua_FuncInfo_ResultsInfo_setter(L, obj, 3)
			case "IsVariadic":
				return lua_FuncInfo_IsVariadic_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.FuncInfo { return new(parser.FuncInfo) }
	convertFunc := FuncInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FuncInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FuncInfo", tb)
}

// ============================================================
//
// # InterfaceInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.InterfaceInfo
// Lua 类型: InterfaceInfo
// Metatable 名称: parser.InterfaceInfo
// LuaValueToInterfaceInfo 将 Lua 值转换为 Go *parser.InterfaceInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.InterfaceInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInterfaceInfo(L *lua.LState, lv lua.LValue) *parser.InterfaceInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.InterfaceInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.InterfaceInfo'")
		return nil
	}
	return obj
}

// InterfaceInfoToLuaValue 将 Go *parser.InterfaceInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InterfaceInfoToLuaValue(L *lua.LState, obj *parser.InterfaceInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.InterfaceInfo")
}

// lua_InterfaceInfo_Methods_getter 获取 InterfaceInfo.Methods 字段值
// Lua 用法: local value = obj.Methods
func lua_InterfaceInfo_Methods_getter(L *lua.LState, obj *parser.InterfaceInfo) int {
	var Methods = L.NewTable()
	if len(obj.Methods) > 0 {
		for _, gv := range obj.Methods {
			var Methods_item = VarInfoToLuaValue(L, gv)
			Methods.Append(Methods_item)
		}
	}
	L.Push(Methods)
	return 1
}

// lua_InterfaceInfo_Methods_setter 设置 InterfaceInfo.Methods 字段值
// Lua 用法: obj.Methods = value
func lua_InterfaceInfo_Methods_setter(L *lua.LState, obj *parser.InterfaceInfo, index int) int {
	var Methods = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Methods = append(Methods, gv)
		}
	}
	obj.Methods = Methods
	return 0
}

// registerInterfaceInfo 注册 InterfaceInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInterfaceInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.InterfaceInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInterfaceInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Methods":
				return lua_InterfaceInfo_Methods_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInterfaceInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Methods":
				return lua_InterfaceInfo_Methods_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.InterfaceInfo { return new(parser.InterfaceInfo) }
	convertFunc := InterfaceInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InterfaceInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InterfaceInfo", tb)
}

// ============================================================
//
// # PackageInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.PackageInfo
// Lua 类型: PackageInfo
// Metatable 名称: parser.PackageInfo
// LuaValueToPackageInfo 将 Lua 值转换为 Go *parser.PackageInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.PackageInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPackageInfo(L *lua.LState, lv lua.LValue) *parser.PackageInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.PackageInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.PackageInfo'")
		return nil
	}
	return obj
}

// PackageInfoToLuaValue 将 Go *parser.PackageInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PackageInfoToLuaValue(L *lua.LState, obj *parser.PackageInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.PackageInfo")
}

// lua_PackageInfo_Name_getter 获取 PackageInfo.Name 字段值
// Lua 用法: local value = obj.Name
func lua_PackageInfo_Name_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_PackageInfo_Name_setter 设置 PackageInfo.Name 字段值
// Lua 用法: obj.Name = value
func lua_PackageInfo_Name_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_PackageInfo_Path_getter 获取 PackageInfo.Path 字段值
// Lua 用法: local value = obj.Path
func lua_PackageInfo_Path_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Path = lua.LString(obj.Path)
	L.Push(Path)
	return 1
}

// lua_PackageInfo_Path_setter 设置 PackageInfo.Path 字段值
// Lua 用法: obj.Path = value
func lua_PackageInfo_Path_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_PackageInfo_Doc_getter 获取 PackageInfo.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_PackageInfo_Doc_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Doc = lua.LString(obj.Doc)
	L.Push(Doc)
	return 1
}

// lua_PackageInfo_Doc_setter 设置 PackageInfo.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_PackageInfo_Doc_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Doc = (string)(lua.LVAsString(L.Get(index)))
	obj.Doc = Doc
	return 0
}

// lua_PackageInfo_Types_getter 获取 PackageInfo.Types 字段值
// Lua 用法: local value = obj.Types
func lua_PackageInfo_Types_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Types = L.NewTable()
	if len(obj.Types) > 0 {
		for _, gv := range obj.Types {
			var Types_item = VarInfoToLuaValue(L, gv)
			Types.Append(Types_item)
		}
	}
	L.Push(Types)
	return 1
}

// lua_PackageInfo_Types_setter 设置 PackageInfo.Types 字段值
// Lua 用法: obj.Types = value
func lua_PackageInfo_Types_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Types = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Types = append(Types, gv)
		}
	}
	obj.Types = Types
	return 0
}

// lua_PackageInfo_Functions_getter 获取 PackageInfo.Functions 字段值
// Lua 用法: local value = obj.Functions
func lua_PackageInfo_Functions_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Functions = L.NewTable()
	if len(obj.Functions) > 0 {
		for _, gv := range obj.Functions {
			var Functions_item = VarInfoToLuaValue(L, gv)
			Functions.Append(Functions_item)
		}
	}
	L.Push(Functions)
	return 1
}

// lua_PackageInfo_Functions_setter 设置 PackageInfo.Functions 字段值
// Lua 用法: obj.Functions = value
func lua_PackageInfo_Functions_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Functions = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Functions = append(Functions, gv)
		}
	}
	obj.Functions = Functions
	return 0
}

// lua_PackageInfo_Variables_getter 获取 PackageInfo.Variables 字段值
// Lua 用法: local value = obj.Variables
func lua_PackageInfo_Variables_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Variables = L.NewTable()
	if len(obj.Variables) > 0 {
		for _, gv := range obj.Variables {
			var Variables_item = VarInfoToLuaValue(L, gv)
			Variables.Append(Variables_item)
		}
	}
	L.Push(Variables)
	return 1
}

// lua_PackageInfo_Variables_setter 设置 PackageInfo.Variables 字段值
// Lua 用法: obj.Variables = value
func lua_PackageInfo_Variables_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Variables = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Variables = append(Variables, gv)
		}
	}
	obj.Variables = Variables
	return 0
}

// lua_PackageInfo_Constants_getter 获取 PackageInfo.Constants 字段值
// Lua 用法: local value = obj.Constants
func lua_PackageInfo_Constants_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Constants = L.NewTable()
	if len(obj.Constants) > 0 {
		for _, gv := range obj.Constants {
			var Constants_item = VarInfoToLuaValue(L, gv)
			Constants.Append(Constants_item)
		}
	}
	L.Push(Constants)
	return 1
}

// lua_PackageInfo_Constants_setter 设置 PackageInfo.Constants 字段值
// Lua 用法: obj.Constants = value
func lua_PackageInfo_Constants_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Constants = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Constants = append(Constants, gv)
		}
	}
	obj.Constants = Constants
	return 0
}

// lua_PackageInfo_Files_getter 获取 PackageInfo.Files 字段值
// Lua 用法: local value = obj.Files
func lua_PackageInfo_Files_getter(L *lua.LState, obj *parser.PackageInfo) int {
	var Files = L.NewTable()
	if len(obj.Files) > 0 {
		for _, gv := range obj.Files {
			var Files_item = lua.LString(gv)
			Files.Append(Files_item)
		}
	}
	L.Push(Files)
	return 1
}

// lua_PackageInfo_Files_setter 设置 PackageInfo.Files 字段值
// Lua 用法: obj.Files = value
func lua_PackageInfo_Files_setter(L *lua.LState, obj *parser.PackageInfo, index int) int {
	var Files = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Files = append(Files, gv)
		}
	}
	obj.Files = Files
	return 0
}

// registerPackageInfo 注册 PackageInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPackageInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.PackageInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPackageInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_PackageInfo_Name_getter(L, obj)
			case "Path":
				return lua_PackageInfo_Path_getter(L, obj)
			case "Doc":
				return lua_PackageInfo_Doc_getter(L, obj)
			case "Types":
				return lua_PackageInfo_Types_getter(L, obj)
			case "Functions":
				return lua_PackageInfo_Functions_getter(L, obj)
			case "Variables":
				return lua_PackageInfo_Variables_getter(L, obj)
			case "Constants":
				return lua_PackageInfo_Constants_getter(L, obj)
			case "Files":
				return lua_PackageInfo_Files_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPackageInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_PackageInfo_Name_setter(L, obj, 3)
			case "Path":
				return lua_PackageInfo_Path_setter(L, obj, 3)
			case "Doc":
				return lua_PackageInfo_Doc_setter(L, obj, 3)
			case "Types":
				return lua_PackageInfo_Types_setter(L, obj, 3)
			case "Functions":
				return lua_PackageInfo_Functions_setter(L, obj, 3)
			case "Variables":
				return lua_PackageInfo_Variables_setter(L, obj, 3)
			case "Constants":
				return lua_PackageInfo_Constants_setter(L, obj, 3)
			case "Files":
				return lua_PackageInfo_Files_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.PackageInfo { return new(parser.PackageInfo) }
	convertFunc := PackageInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PackageInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PackageInfo", tb)
}

// ============================================================
//
// # ParseResult - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.ParseResult
// Lua 类型: ParseResult
// Metatable 名称: parser.ParseResult
// LuaValueToParseResult 将 Lua 值转换为 Go *parser.ParseResult 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.ParseResult: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToParseResult(L *lua.LState, lv lua.LValue) *parser.ParseResult {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.ParseResult)
	if !ok {
		L.ArgError(1, "is not '*parser.ParseResult'")
		return nil
	}
	return obj
}

// ParseResultToLuaValue 将 Go *parser.ParseResult 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ParseResultToLuaValue(L *lua.LState, obj *parser.ParseResult) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.ParseResult")
}

// lua_ParseResult_Package_getter 获取 ParseResult.Package 字段值
// Lua 用法: local value = obj.Package
func lua_ParseResult_Package_getter(L *lua.LState, obj *parser.ParseResult) int {
	var Package = PackageInfoToLuaValue(L, obj.Package)
	L.Push(Package)
	return 1
}

// lua_ParseResult_Package_setter 设置 ParseResult.Package 字段值
// Lua 用法: obj.Package = value
func lua_ParseResult_Package_setter(L *lua.LState, obj *parser.ParseResult, index int) int {
	var Package *parser.PackageInfo
	if value := LuaValueToPackageInfo(L, L.Get(index)); value != nil {
		Package = value
	}
	obj.Package = Package
	return 0
}

// lua_ParseResult_Errors_getter 获取 ParseResult.Errors 字段值
// Lua 用法: local value = obj.Errors
func lua_ParseResult_Errors_getter(L *lua.LState, obj *parser.ParseResult) int {
	var Errors = L.NewTable()
	if len(obj.Errors) > 0 {
		for _, gv := range obj.Errors {
			var Errors_item = converter.GoErrorToLuaValue(gv)
			Errors.Append(Errors_item)
		}
	}
	L.Push(Errors)
	return 1
}

// lua_ParseResult_Errors_setter 设置 ParseResult.Errors 字段值
// Lua 用法: obj.Errors = value
func lua_ParseResult_Errors_setter(L *lua.LState, obj *parser.ParseResult, index int) int {
	var Errors = []error{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoError(L, tb.RawGetInt(i))
			Errors = append(Errors, gv)
		}
	}
	obj.Errors = Errors
	return 0
}

// registerParseResult 注册 ParseResult 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerParseResult(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.ParseResult")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToParseResult(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Package":
				return lua_ParseResult_Package_getter(L, obj)
			case "Errors":
				return lua_ParseResult_Errors_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToParseResult(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Package":
				return lua_ParseResult_Package_setter(L, obj, 3)
			case "Errors":
				return lua_ParseResult_Errors_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.ParseResult { return new(parser.ParseResult) }
	convertFunc := ParseResultToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ParseResult"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ParseResult", tb)
}

// ============================================================
//
// # Parser - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.Parser
// Lua 类型: Parser
// Metatable 名称: parser.Parser
// LuaValueToParser 将 Lua 值转换为 Go *parser.Parser 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.Parser: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToParser(L *lua.LState, lv lua.LValue) *parser.Parser {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.Parser)
	if !ok {
		L.ArgError(1, "is not '*parser.Parser'")
		return nil
	}
	return obj
}

// ParserToLuaValue 将 Go *parser.Parser 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ParserToLuaValue(L *lua.LState, obj *parser.Parser) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.Parser")
}

func lua_Parser_ParsePackage(L *lua.LState) int {
	if obj := LuaValueToParser(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ParsePackage(arg1)

		var lresult1 = ParseResultToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ParsePackage'")
	return 0
}

func lua_Parser_GetGoTypeName(L *lua.LState) int {
	if obj := LuaValueToParser(L, L.Get(1)); obj != nil {
		var arg1 *parser.VarInfo
		if value := LuaValueToVarInfo(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.GetGoTypeName(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetGoTypeName'")
	return 0
}

func lua_Parser_GetLuaTypeName(L *lua.LState) int {
	if obj := LuaValueToParser(L, L.Get(1)); obj != nil {
		var arg1 *parser.VarInfo
		if value := LuaValueToVarInfo(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.GetLuaTypeName(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetLuaTypeName'")
	return 0
}

// registerParser 注册 Parser 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerParser(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.Parser")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToParser(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ParsePackage":
				L.Push(L.NewFunction(lua_Parser_ParsePackage))
				return 1
			case "GetGoTypeName":
				L.Push(L.NewFunction(lua_Parser_GetGoTypeName))
				return 1
			case "GetLuaTypeName":
				L.Push(L.NewFunction(lua_Parser_GetLuaTypeName))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToParser(L, L.Get(1))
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
	creatorFunc := func() *parser.Parser { return new(parser.Parser) }
	convertFunc := ParserToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Parser"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Parser", tb)
}

// ============================================================
//
// # PointerInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.PointerInfo
// Lua 类型: PointerInfo
// Metatable 名称: parser.PointerInfo
// LuaValueToPointerInfo 将 Lua 值转换为 Go *parser.PointerInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.PointerInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPointerInfo(L *lua.LState, lv lua.LValue) *parser.PointerInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.PointerInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.PointerInfo'")
		return nil
	}
	return obj
}

// PointerInfoToLuaValue 将 Go *parser.PointerInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PointerInfoToLuaValue(L *lua.LState, obj *parser.PointerInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.PointerInfo")
}

// lua_PointerInfo_ElemInfo_getter 获取 PointerInfo.ElemInfo 字段值
// Lua 用法: local value = obj.ElemInfo
func lua_PointerInfo_ElemInfo_getter(L *lua.LState, obj *parser.PointerInfo) int {
	var ElemInfo = VarInfoToLuaValue(L, obj.ElemInfo)
	L.Push(ElemInfo)
	return 1
}

// lua_PointerInfo_ElemInfo_setter 设置 PointerInfo.ElemInfo 字段值
// Lua 用法: obj.ElemInfo = value
func lua_PointerInfo_ElemInfo_setter(L *lua.LState, obj *parser.PointerInfo, index int) int {
	var ElemInfo *parser.VarInfo
	if value := LuaValueToVarInfo(L, L.Get(index)); value != nil {
		ElemInfo = value
	}
	obj.ElemInfo = ElemInfo
	return 0
}

// registerPointerInfo 注册 PointerInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPointerInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.PointerInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPointerInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ElemInfo":
				return lua_PointerInfo_ElemInfo_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPointerInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ElemInfo":
				return lua_PointerInfo_ElemInfo_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.PointerInfo { return new(parser.PointerInfo) }
	convertFunc := PointerInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PointerInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PointerInfo", tb)
}

// ============================================================
//
// # StructInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.StructInfo
// Lua 类型: StructInfo
// Metatable 名称: parser.StructInfo
// LuaValueToStructInfo 将 Lua 值转换为 Go *parser.StructInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.StructInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStructInfo(L *lua.LState, lv lua.LValue) *parser.StructInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.StructInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.StructInfo'")
		return nil
	}
	return obj
}

// StructInfoToLuaValue 将 Go *parser.StructInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructInfoToLuaValue(L *lua.LState, obj *parser.StructInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.StructInfo")
}

// lua_StructInfo_Fields_getter 获取 StructInfo.Fields 字段值
// Lua 用法: local value = obj.Fields
func lua_StructInfo_Fields_getter(L *lua.LState, obj *parser.StructInfo) int {
	var Fields = L.NewTable()
	if len(obj.Fields) > 0 {
		for _, gv := range obj.Fields {
			var Fields_item = VarInfoToLuaValue(L, gv)
			Fields.Append(Fields_item)
		}
	}
	L.Push(Fields)
	return 1
}

// lua_StructInfo_Fields_setter 设置 StructInfo.Fields 字段值
// Lua 用法: obj.Fields = value
func lua_StructInfo_Fields_setter(L *lua.LState, obj *parser.StructInfo, index int) int {
	var Fields = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Fields = append(Fields, gv)
		}
	}
	obj.Fields = Fields
	return 0
}

// lua_StructInfo_Methods_getter 获取 StructInfo.Methods 字段值
// Lua 用法: local value = obj.Methods
func lua_StructInfo_Methods_getter(L *lua.LState, obj *parser.StructInfo) int {
	var Methods = L.NewTable()
	if len(obj.Methods) > 0 {
		for _, gv := range obj.Methods {
			var Methods_item = VarInfoToLuaValue(L, gv)
			Methods.Append(Methods_item)
		}
	}
	L.Push(Methods)
	return 1
}

// lua_StructInfo_Methods_setter 设置 StructInfo.Methods 字段值
// Lua 用法: obj.Methods = value
func lua_StructInfo_Methods_setter(L *lua.LState, obj *parser.StructInfo, index int) int {
	var Methods = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *parser.VarInfo
			if value := LuaValueToVarInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Methods = append(Methods, gv)
		}
	}
	obj.Methods = Methods
	return 0
}

// registerStructInfo 注册 StructInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStructInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.StructInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Fields":
				return lua_StructInfo_Fields_getter(L, obj)
			case "Methods":
				return lua_StructInfo_Methods_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStructInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Fields":
				return lua_StructInfo_Fields_setter(L, obj, 3)
			case "Methods":
				return lua_StructInfo_Methods_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.StructInfo { return new(parser.StructInfo) }
	convertFunc := StructInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StructInfo", tb)
}

// ============================================================
//
// # VarInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.VarInfo
// Lua 类型: VarInfo
// Metatable 名称: parser.VarInfo
// LuaValueToVarInfo 将 Lua 值转换为 Go *parser.VarInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.VarInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToVarInfo(L *lua.LState, lv lua.LValue) *parser.VarInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.VarInfo)
	if !ok {
		L.ArgError(1, "is not '*parser.VarInfo'")
		return nil
	}
	return obj
}

// VarInfoToLuaValue 将 Go *parser.VarInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func VarInfoToLuaValue(L *lua.LState, obj *parser.VarInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.VarInfo")
}

// lua_VarInfo_VarType_getter 获取 VarInfo.VarType 字段值
// Lua 用法: local value = obj.VarType
func lua_VarInfo_VarType_getter(L *lua.LState, obj *parser.VarInfo) int {
	var VarType = lua.LString(obj.VarType)
	L.Push(VarType)
	return 1
}

// lua_VarInfo_VarType_setter 设置 VarInfo.VarType 字段值
// Lua 用法: obj.VarType = value
func lua_VarInfo_VarType_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var VarType = (parser.VarType)(lua.LVAsString(L.Get(index)))
	obj.VarType = VarType
	return 0
}

// lua_VarInfo_CommonInfo_getter 获取 VarInfo.CommonInfo 字段值
// Lua 用法: local value = obj.CommonInfo
func lua_VarInfo_CommonInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var CommonInfo = CommonInfoToLuaValue(L, obj.CommonInfo)
	L.Push(CommonInfo)
	return 1
}

// lua_VarInfo_CommonInfo_setter 设置 VarInfo.CommonInfo 字段值
// Lua 用法: obj.CommonInfo = value
func lua_VarInfo_CommonInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var CommonInfo *parser.CommonInfo
	if value := LuaValueToCommonInfo(L, L.Get(index)); value != nil {
		CommonInfo = value
	}
	obj.CommonInfo = CommonInfo
	return 0
}

// lua_VarInfo_StructInfo_getter 获取 VarInfo.StructInfo 字段值
// Lua 用法: local value = obj.StructInfo
func lua_VarInfo_StructInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var StructInfo = StructInfoToLuaValue(L, obj.StructInfo)
	L.Push(StructInfo)
	return 1
}

// lua_VarInfo_StructInfo_setter 设置 VarInfo.StructInfo 字段值
// Lua 用法: obj.StructInfo = value
func lua_VarInfo_StructInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var StructInfo *parser.StructInfo
	if value := LuaValueToStructInfo(L, L.Get(index)); value != nil {
		StructInfo = value
	}
	obj.StructInfo = StructInfo
	return 0
}

// lua_VarInfo_InterfaceInfo_getter 获取 VarInfo.InterfaceInfo 字段值
// Lua 用法: local value = obj.InterfaceInfo
func lua_VarInfo_InterfaceInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var InterfaceInfo = InterfaceInfoToLuaValue(L, obj.InterfaceInfo)
	L.Push(InterfaceInfo)
	return 1
}

// lua_VarInfo_InterfaceInfo_setter 设置 VarInfo.InterfaceInfo 字段值
// Lua 用法: obj.InterfaceInfo = value
func lua_VarInfo_InterfaceInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var InterfaceInfo *parser.InterfaceInfo
	if value := LuaValueToInterfaceInfo(L, L.Get(index)); value != nil {
		InterfaceInfo = value
	}
	obj.InterfaceInfo = InterfaceInfo
	return 0
}

// lua_VarInfo_ArrayInfo_getter 获取 VarInfo.ArrayInfo 字段值
// Lua 用法: local value = obj.ArrayInfo
func lua_VarInfo_ArrayInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var ArrayInfo = ArrayInfoToLuaValue(L, obj.ArrayInfo)
	L.Push(ArrayInfo)
	return 1
}

// lua_VarInfo_ArrayInfo_setter 设置 VarInfo.ArrayInfo 字段值
// Lua 用法: obj.ArrayInfo = value
func lua_VarInfo_ArrayInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var ArrayInfo *parser.ArrayInfo
	if value := LuaValueToArrayInfo(L, L.Get(index)); value != nil {
		ArrayInfo = value
	}
	obj.ArrayInfo = ArrayInfo
	return 0
}

// lua_VarInfo_FuncInfo_getter 获取 VarInfo.FuncInfo 字段值
// Lua 用法: local value = obj.FuncInfo
func lua_VarInfo_FuncInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var FuncInfo = FuncInfoToLuaValue(L, obj.FuncInfo)
	L.Push(FuncInfo)
	return 1
}

// lua_VarInfo_FuncInfo_setter 设置 VarInfo.FuncInfo 字段值
// Lua 用法: obj.FuncInfo = value
func lua_VarInfo_FuncInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var FuncInfo *parser.FuncInfo
	if value := LuaValueToFuncInfo(L, L.Get(index)); value != nil {
		FuncInfo = value
	}
	obj.FuncInfo = FuncInfo
	return 0
}

// lua_VarInfo_PointerInfo_getter 获取 VarInfo.PointerInfo 字段值
// Lua 用法: local value = obj.PointerInfo
func lua_VarInfo_PointerInfo_getter(L *lua.LState, obj *parser.VarInfo) int {
	var PointerInfo = PointerInfoToLuaValue(L, obj.PointerInfo)
	L.Push(PointerInfo)
	return 1
}

// lua_VarInfo_PointerInfo_setter 设置 VarInfo.PointerInfo 字段值
// Lua 用法: obj.PointerInfo = value
func lua_VarInfo_PointerInfo_setter(L *lua.LState, obj *parser.VarInfo, index int) int {
	var PointerInfo *parser.PointerInfo
	if value := LuaValueToPointerInfo(L, L.Get(index)); value != nil {
		PointerInfo = value
	}
	obj.PointerInfo = PointerInfo
	return 0
}

// registerVarInfo 注册 VarInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerVarInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.VarInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToVarInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "VarType":
				return lua_VarInfo_VarType_getter(L, obj)
			case "CommonInfo":
				return lua_VarInfo_CommonInfo_getter(L, obj)
			case "StructInfo":
				return lua_VarInfo_StructInfo_getter(L, obj)
			case "InterfaceInfo":
				return lua_VarInfo_InterfaceInfo_getter(L, obj)
			case "ArrayInfo":
				return lua_VarInfo_ArrayInfo_getter(L, obj)
			case "FuncInfo":
				return lua_VarInfo_FuncInfo_getter(L, obj)
			case "PointerInfo":
				return lua_VarInfo_PointerInfo_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToVarInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "VarType":
				return lua_VarInfo_VarType_setter(L, obj, 3)
			case "CommonInfo":
				return lua_VarInfo_CommonInfo_setter(L, obj, 3)
			case "StructInfo":
				return lua_VarInfo_StructInfo_setter(L, obj, 3)
			case "InterfaceInfo":
				return lua_VarInfo_InterfaceInfo_setter(L, obj, 3)
			case "ArrayInfo":
				return lua_VarInfo_ArrayInfo_setter(L, obj, 3)
			case "FuncInfo":
				return lua_VarInfo_FuncInfo_setter(L, obj, 3)
			case "PointerInfo":
				return lua_VarInfo_PointerInfo_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *parser.VarInfo { return new(parser.VarInfo) }
	convertFunc := VarInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("VarInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("VarInfo", tb)
}

// ============================================================
//
// # VarType - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.VarType
// Lua 类型: VarType
// Metatable 名称: parser.VarType
// LuaValueToVarType 将 Lua 值转换为 Go *parser.VarType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.VarType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToVarType(L *lua.LState, lv lua.LValue) *parser.VarType {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*parser.VarType)
	if !ok {
		L.ArgError(1, "is not '*parser.VarType'")
		return nil
	}
	return obj
}

// VarTypeToLuaValue 将 Go *parser.VarType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func VarTypeToLuaValue(L *lua.LState, obj *parser.VarType) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "parser.VarType")
} // registerVarType 注册 VarType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerVarType(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("parser.VarType")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToVarType(L, L.Get(1))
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
		obj := LuaValueToVarType(L, L.Get(1))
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
	creatorFunc := func() *parser.VarType { return new(parser.VarType) }
	convertFunc := VarTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("VarType"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("VarType", tb)
}

func lua_GoQualifier(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*types.Package)

	result1 := parser.GoQualifier(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_LuaQualifier(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*types.Package)

	result1 := parser.LuaQualifier(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewParser(L *lua.LState) int {

	result1 := parser.NewParser()

	var lresult1 = ParserToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_VarTypeArray_getter 获取常量 VarTypeArray 的值
// Lua 用法: local value = mypkg.VarTypeArray
// 注意: 常量只读，无 setter
func lua_VarTypeArray_getter(L *lua.LState) int {
	var VarTypeArray = lua.LString(parser.VarTypeArray)
	L.Push(VarTypeArray)
	return 1
}

// lua_VarTypeFunc_getter 获取常量 VarTypeFunc 的值
// Lua 用法: local value = mypkg.VarTypeFunc
// 注意: 常量只读，无 setter
func lua_VarTypeFunc_getter(L *lua.LState) int {
	var VarTypeFunc = lua.LString(parser.VarTypeFunc)
	L.Push(VarTypeFunc)
	return 1
}

// lua_VarTypeInterface_getter 获取常量 VarTypeInterface 的值
// Lua 用法: local value = mypkg.VarTypeInterface
// 注意: 常量只读，无 setter
func lua_VarTypeInterface_getter(L *lua.LState) int {
	var VarTypeInterface = lua.LString(parser.VarTypeInterface)
	L.Push(VarTypeInterface)
	return 1
}

// lua_VarTypePointer_getter 获取常量 VarTypePointer 的值
// Lua 用法: local value = mypkg.VarTypePointer
// 注意: 常量只读，无 setter
func lua_VarTypePointer_getter(L *lua.LState) int {
	var VarTypePointer = lua.LString(parser.VarTypePointer)
	L.Push(VarTypePointer)
	return 1
}

// lua_VarTypeStruct_getter 获取常量 VarTypeStruct 的值
// Lua 用法: local value = mypkg.VarTypeStruct
// 注意: 常量只读，无 setter
func lua_VarTypeStruct_getter(L *lua.LState) int {
	var VarTypeStruct = lua.LString(parser.VarTypeStruct)
	L.Push(VarTypeStruct)
	return 1
}

// lua_VarTypeVar_getter 获取常量 VarTypeVar 的值
// Lua 用法: local value = mypkg.VarTypeVar
// 注意: 常量只读，无 setter
func lua_VarTypeVar_getter(L *lua.LState) int {
	var VarTypeVar = lua.LString(parser.VarTypeVar)
	L.Push(VarTypeVar)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("parser") 时执行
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
			case "VarTypeArray":
				return lua_VarTypeArray_getter(L)
			case "VarTypeFunc":
				return lua_VarTypeFunc_getter(L)
			case "VarTypeInterface":
				return lua_VarTypeInterface_getter(L)
			case "VarTypePointer":
				return lua_VarTypePointer_getter(L)
			case "VarTypeStruct":
				return lua_VarTypeStruct_getter(L)
			case "VarTypeVar":
				return lua_VarTypeVar_getter(L)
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
	tb.RawSetString("GoQualifier", L.NewFunction(lua_GoQualifier))
	tb.RawSetString("LuaQualifier", L.NewFunction(lua_LuaQualifier))
	tb.RawSetString("NewParser", L.NewFunction(lua_NewParser))

	// 注册所有类型
	registerArrayInfo(L, tb)
	registerCommonInfo(L, tb)
	registerFuncInfo(L, tb)
	registerInterfaceInfo(L, tb)
	registerPackageInfo(L, tb)
	registerParseResult(L, tb)
	registerParser(L, tb)
	registerPointerInfo(L, tb)
	registerStructInfo(L, tb)
	registerVarInfo(L, tb)
	registerVarType(L, tb)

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
//	local mypkg = require("parser")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
