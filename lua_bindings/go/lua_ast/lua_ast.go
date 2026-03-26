package lua_ast

import (
	"go/ast"
	"go/token"
	"io"
	"luacodegenerator/pkg/converter"
	"reflect"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "ast"

// ============================================================
//
// # ArrayType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ArrayType
// Lua 类型: ArrayType
// Metatable 名称: ast.ArrayType
// LuaValueToArrayType 将 Lua 值转换为 Go *ast.ArrayType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ArrayType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToArrayType(L *lua.LState, lv lua.LValue) *ast.ArrayType {
	return converter.LuaValueToGoGeneric[*ast.ArrayType](L, lv)
}

// ArrayTypeToLuaValue 将 Go *ast.ArrayType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ArrayTypeToLuaValue(L *lua.LState, obj *ast.ArrayType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ArrayType_Elt_getter 获取 ArrayType.Elt 字段值
// Lua 用法: local value = obj.Elt
func lua_ArrayType_Elt_getter(L *lua.LState, obj *ast.ArrayType) lua.LValue {
	var Elt = ExprToLuaValue(L, obj.Elt)
	return Elt
}

// lua_ArrayType_Elt_setter 设置 ArrayType.Elt 字段值
// Lua 用法: obj.Elt = value
func lua_ArrayType_Elt_setter(L *lua.LState, obj *ast.ArrayType, index int) int {
	var Elt ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Elt = value
	}
	obj.Elt = Elt
	return 0
}

// lua_ArrayType_Lbrack_getter 获取 ArrayType.Lbrack 字段值
// Lua 用法: local value = obj.Lbrack
func lua_ArrayType_Lbrack_getter(L *lua.LState, obj *ast.ArrayType) lua.LValue {
	var Lbrack = lua.LNumber(obj.Lbrack)
	return Lbrack
}

// lua_ArrayType_Lbrack_setter 设置 ArrayType.Lbrack 字段值
// Lua 用法: obj.Lbrack = value
func lua_ArrayType_Lbrack_setter(L *lua.LState, obj *ast.ArrayType, index int) int {
	var Lbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrack = Lbrack
	return 0
}

// lua_ArrayType_Len_getter 获取 ArrayType.Len 字段值
// Lua 用法: local value = obj.Len
func lua_ArrayType_Len_getter(L *lua.LState, obj *ast.ArrayType) lua.LValue {
	var Len = ExprToLuaValue(L, obj.Len)
	return Len
}

// lua_ArrayType_Len_setter 设置 ArrayType.Len 字段值
// Lua 用法: obj.Len = value
func lua_ArrayType_Len_setter(L *lua.LState, obj *ast.ArrayType, index int) int {
	var Len ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Len = value
	}
	obj.Len = Len
	return 0
}

func lua_ArrayType_End(L *lua.LState) int {
	if obj := LuaValueToArrayType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ArrayType_Pos(L *lua.LState) int {
	if obj := LuaValueToArrayType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerArrayType 注册 ArrayType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerArrayType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ArrayType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ArrayType"))
	getter := map[string]func(L *lua.LState, obj *ast.ArrayType) lua.LValue{
		"Elt":    lua_ArrayType_Elt_getter,
		"Lbrack": lua_ArrayType_Lbrack_getter,
		"Len":    lua_ArrayType_Len_getter,
		"End":    func(L *lua.LState, obj *ast.ArrayType) lua.LValue { return L.NewFunction(lua_ArrayType_End) },
		"Pos":    func(L *lua.LState, obj *ast.ArrayType) lua.LValue { return L.NewFunction(lua_ArrayType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToArrayType)))

	setter := map[string]func(L *lua.LState, obj *ast.ArrayType, idx int) int{
		"Elt":    lua_ArrayType_Elt_setter,
		"Lbrack": lua_ArrayType_Lbrack_setter,
		"Len":    lua_ArrayType_Len_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToArrayType)))

	// 注册构造方法
	creatorFunc := func() *ast.ArrayType { return new(ast.ArrayType) }
	convertFunc := ArrayTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ArrayType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ArrayType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ArrayType", tb)
}

// ============================================================
//
// # AssignStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.AssignStmt
// Lua 类型: AssignStmt
// Metatable 名称: ast.AssignStmt
// LuaValueToAssignStmt 将 Lua 值转换为 Go *ast.AssignStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.AssignStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAssignStmt(L *lua.LState, lv lua.LValue) *ast.AssignStmt {
	return converter.LuaValueToGoGeneric[*ast.AssignStmt](L, lv)
}

// AssignStmtToLuaValue 将 Go *ast.AssignStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AssignStmtToLuaValue(L *lua.LState, obj *ast.AssignStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_AssignStmt_Lhs_getter 获取 AssignStmt.Lhs 字段值
// Lua 用法: local value = obj.Lhs
func lua_AssignStmt_Lhs_getter(L *lua.LState, obj *ast.AssignStmt) lua.LValue {
	var Lhs = L.NewTable()
	if len(obj.Lhs) > 0 {
		for _, gv := range obj.Lhs {
			var Lhs_item = ExprToLuaValue(L, gv)
			Lhs.Append(Lhs_item)
		}
	}
	return Lhs
}

// lua_AssignStmt_Lhs_setter 设置 AssignStmt.Lhs 字段值
// Lua 用法: obj.Lhs = value
func lua_AssignStmt_Lhs_setter(L *lua.LState, obj *ast.AssignStmt, index int) int {
	var Lhs = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Lhs = append(Lhs, gv)
		}
	}
	obj.Lhs = Lhs
	return 0
}

// lua_AssignStmt_Rhs_getter 获取 AssignStmt.Rhs 字段值
// Lua 用法: local value = obj.Rhs
func lua_AssignStmt_Rhs_getter(L *lua.LState, obj *ast.AssignStmt) lua.LValue {
	var Rhs = L.NewTable()
	if len(obj.Rhs) > 0 {
		for _, gv := range obj.Rhs {
			var Rhs_item = ExprToLuaValue(L, gv)
			Rhs.Append(Rhs_item)
		}
	}
	return Rhs
}

// lua_AssignStmt_Rhs_setter 设置 AssignStmt.Rhs 字段值
// Lua 用法: obj.Rhs = value
func lua_AssignStmt_Rhs_setter(L *lua.LState, obj *ast.AssignStmt, index int) int {
	var Rhs = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Rhs = append(Rhs, gv)
		}
	}
	obj.Rhs = Rhs
	return 0
}

// lua_AssignStmt_Tok_getter 获取 AssignStmt.Tok 字段值
// Lua 用法: local value = obj.Tok
func lua_AssignStmt_Tok_getter(L *lua.LState, obj *ast.AssignStmt) lua.LValue {
	var Tok = lua.LNumber(obj.Tok)
	return Tok
}

// lua_AssignStmt_Tok_setter 设置 AssignStmt.Tok 字段值
// Lua 用法: obj.Tok = value
func lua_AssignStmt_Tok_setter(L *lua.LState, obj *ast.AssignStmt, index int) int {
	var Tok = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Tok = Tok
	return 0
}

// lua_AssignStmt_TokPos_getter 获取 AssignStmt.TokPos 字段值
// Lua 用法: local value = obj.TokPos
func lua_AssignStmt_TokPos_getter(L *lua.LState, obj *ast.AssignStmt) lua.LValue {
	var TokPos = lua.LNumber(obj.TokPos)
	return TokPos
}

// lua_AssignStmt_TokPos_setter 设置 AssignStmt.TokPos 字段值
// Lua 用法: obj.TokPos = value
func lua_AssignStmt_TokPos_setter(L *lua.LState, obj *ast.AssignStmt, index int) int {
	var TokPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.TokPos = TokPos
	return 0
}

func lua_AssignStmt_End(L *lua.LState) int {
	if obj := LuaValueToAssignStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_AssignStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToAssignStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerAssignStmt 注册 AssignStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAssignStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.AssignStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.AssignStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.AssignStmt) lua.LValue{
		"Lhs":    lua_AssignStmt_Lhs_getter,
		"Rhs":    lua_AssignStmt_Rhs_getter,
		"Tok":    lua_AssignStmt_Tok_getter,
		"TokPos": lua_AssignStmt_TokPos_getter,
		"End":    func(L *lua.LState, obj *ast.AssignStmt) lua.LValue { return L.NewFunction(lua_AssignStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.AssignStmt) lua.LValue { return L.NewFunction(lua_AssignStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAssignStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.AssignStmt, idx int) int{
		"Lhs":    lua_AssignStmt_Lhs_setter,
		"Rhs":    lua_AssignStmt_Rhs_setter,
		"Tok":    lua_AssignStmt_Tok_setter,
		"TokPos": lua_AssignStmt_TokPos_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAssignStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.AssignStmt { return new(ast.AssignStmt) }
	convertFunc := AssignStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("AssignStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.AssignStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("AssignStmt", tb)
}

// ============================================================
//
// # BadDecl - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BadDecl
// Lua 类型: BadDecl
// Metatable 名称: ast.BadDecl
// LuaValueToBadDecl 将 Lua 值转换为 Go *ast.BadDecl 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BadDecl: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBadDecl(L *lua.LState, lv lua.LValue) *ast.BadDecl {
	return converter.LuaValueToGoGeneric[*ast.BadDecl](L, lv)
}

// BadDeclToLuaValue 将 Go *ast.BadDecl 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BadDeclToLuaValue(L *lua.LState, obj *ast.BadDecl) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BadDecl_From_getter 获取 BadDecl.From 字段值
// Lua 用法: local value = obj.From
func lua_BadDecl_From_getter(L *lua.LState, obj *ast.BadDecl) lua.LValue {
	var From = lua.LNumber(obj.From)
	return From
}

// lua_BadDecl_From_setter 设置 BadDecl.From 字段值
// Lua 用法: obj.From = value
func lua_BadDecl_From_setter(L *lua.LState, obj *ast.BadDecl, index int) int {
	var From = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.From = From
	return 0
}

// lua_BadDecl_To_getter 获取 BadDecl.To 字段值
// Lua 用法: local value = obj.To
func lua_BadDecl_To_getter(L *lua.LState, obj *ast.BadDecl) lua.LValue {
	var To = lua.LNumber(obj.To)
	return To
}

// lua_BadDecl_To_setter 设置 BadDecl.To 字段值
// Lua 用法: obj.To = value
func lua_BadDecl_To_setter(L *lua.LState, obj *ast.BadDecl, index int) int {
	var To = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.To = To
	return 0
}

func lua_BadDecl_End(L *lua.LState) int {
	if obj := LuaValueToBadDecl(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BadDecl_Pos(L *lua.LState) int {
	if obj := LuaValueToBadDecl(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBadDecl 注册 BadDecl 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBadDecl(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BadDecl](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BadDecl"))
	getter := map[string]func(L *lua.LState, obj *ast.BadDecl) lua.LValue{
		"From": lua_BadDecl_From_getter,
		"To":   lua_BadDecl_To_getter,
		"End":  func(L *lua.LState, obj *ast.BadDecl) lua.LValue { return L.NewFunction(lua_BadDecl_End) },
		"Pos":  func(L *lua.LState, obj *ast.BadDecl) lua.LValue { return L.NewFunction(lua_BadDecl_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBadDecl)))

	setter := map[string]func(L *lua.LState, obj *ast.BadDecl, idx int) int{
		"From": lua_BadDecl_From_setter,
		"To":   lua_BadDecl_To_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBadDecl)))

	// 注册构造方法
	creatorFunc := func() *ast.BadDecl { return new(ast.BadDecl) }
	convertFunc := BadDeclToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BadDecl"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BadDecl](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BadDecl", tb)
}

// ============================================================
//
// # BadExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BadExpr
// Lua 类型: BadExpr
// Metatable 名称: ast.BadExpr
// LuaValueToBadExpr 将 Lua 值转换为 Go *ast.BadExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BadExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBadExpr(L *lua.LState, lv lua.LValue) *ast.BadExpr {
	return converter.LuaValueToGoGeneric[*ast.BadExpr](L, lv)
}

// BadExprToLuaValue 将 Go *ast.BadExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BadExprToLuaValue(L *lua.LState, obj *ast.BadExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BadExpr_From_getter 获取 BadExpr.From 字段值
// Lua 用法: local value = obj.From
func lua_BadExpr_From_getter(L *lua.LState, obj *ast.BadExpr) lua.LValue {
	var From = lua.LNumber(obj.From)
	return From
}

// lua_BadExpr_From_setter 设置 BadExpr.From 字段值
// Lua 用法: obj.From = value
func lua_BadExpr_From_setter(L *lua.LState, obj *ast.BadExpr, index int) int {
	var From = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.From = From
	return 0
}

// lua_BadExpr_To_getter 获取 BadExpr.To 字段值
// Lua 用法: local value = obj.To
func lua_BadExpr_To_getter(L *lua.LState, obj *ast.BadExpr) lua.LValue {
	var To = lua.LNumber(obj.To)
	return To
}

// lua_BadExpr_To_setter 设置 BadExpr.To 字段值
// Lua 用法: obj.To = value
func lua_BadExpr_To_setter(L *lua.LState, obj *ast.BadExpr, index int) int {
	var To = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.To = To
	return 0
}

func lua_BadExpr_End(L *lua.LState) int {
	if obj := LuaValueToBadExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BadExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToBadExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBadExpr 注册 BadExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBadExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BadExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BadExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.BadExpr) lua.LValue{
		"From": lua_BadExpr_From_getter,
		"To":   lua_BadExpr_To_getter,
		"End":  func(L *lua.LState, obj *ast.BadExpr) lua.LValue { return L.NewFunction(lua_BadExpr_End) },
		"Pos":  func(L *lua.LState, obj *ast.BadExpr) lua.LValue { return L.NewFunction(lua_BadExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBadExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.BadExpr, idx int) int{
		"From": lua_BadExpr_From_setter,
		"To":   lua_BadExpr_To_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBadExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.BadExpr { return new(ast.BadExpr) }
	convertFunc := BadExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BadExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BadExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BadExpr", tb)
}

// ============================================================
//
// # BadStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BadStmt
// Lua 类型: BadStmt
// Metatable 名称: ast.BadStmt
// LuaValueToBadStmt 将 Lua 值转换为 Go *ast.BadStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BadStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBadStmt(L *lua.LState, lv lua.LValue) *ast.BadStmt {
	return converter.LuaValueToGoGeneric[*ast.BadStmt](L, lv)
}

// BadStmtToLuaValue 将 Go *ast.BadStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BadStmtToLuaValue(L *lua.LState, obj *ast.BadStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BadStmt_From_getter 获取 BadStmt.From 字段值
// Lua 用法: local value = obj.From
func lua_BadStmt_From_getter(L *lua.LState, obj *ast.BadStmt) lua.LValue {
	var From = lua.LNumber(obj.From)
	return From
}

// lua_BadStmt_From_setter 设置 BadStmt.From 字段值
// Lua 用法: obj.From = value
func lua_BadStmt_From_setter(L *lua.LState, obj *ast.BadStmt, index int) int {
	var From = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.From = From
	return 0
}

// lua_BadStmt_To_getter 获取 BadStmt.To 字段值
// Lua 用法: local value = obj.To
func lua_BadStmt_To_getter(L *lua.LState, obj *ast.BadStmt) lua.LValue {
	var To = lua.LNumber(obj.To)
	return To
}

// lua_BadStmt_To_setter 设置 BadStmt.To 字段值
// Lua 用法: obj.To = value
func lua_BadStmt_To_setter(L *lua.LState, obj *ast.BadStmt, index int) int {
	var To = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.To = To
	return 0
}

func lua_BadStmt_End(L *lua.LState) int {
	if obj := LuaValueToBadStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BadStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToBadStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBadStmt 注册 BadStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBadStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BadStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BadStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.BadStmt) lua.LValue{
		"From": lua_BadStmt_From_getter,
		"To":   lua_BadStmt_To_getter,
		"End":  func(L *lua.LState, obj *ast.BadStmt) lua.LValue { return L.NewFunction(lua_BadStmt_End) },
		"Pos":  func(L *lua.LState, obj *ast.BadStmt) lua.LValue { return L.NewFunction(lua_BadStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBadStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.BadStmt, idx int) int{
		"From": lua_BadStmt_From_setter,
		"To":   lua_BadStmt_To_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBadStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.BadStmt { return new(ast.BadStmt) }
	convertFunc := BadStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BadStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BadStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BadStmt", tb)
}

// ============================================================
//
// # BasicLit - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BasicLit
// Lua 类型: BasicLit
// Metatable 名称: ast.BasicLit
// LuaValueToBasicLit 将 Lua 值转换为 Go *ast.BasicLit 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BasicLit: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBasicLit(L *lua.LState, lv lua.LValue) *ast.BasicLit {
	return converter.LuaValueToGoGeneric[*ast.BasicLit](L, lv)
}

// BasicLitToLuaValue 将 Go *ast.BasicLit 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BasicLitToLuaValue(L *lua.LState, obj *ast.BasicLit) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BasicLit_Kind_getter 获取 BasicLit.Kind 字段值
// Lua 用法: local value = obj.Kind
func lua_BasicLit_Kind_getter(L *lua.LState, obj *ast.BasicLit) lua.LValue {
	var Kind = lua.LNumber(obj.Kind)
	return Kind
}

// lua_BasicLit_Kind_setter 设置 BasicLit.Kind 字段值
// Lua 用法: obj.Kind = value
func lua_BasicLit_Kind_setter(L *lua.LState, obj *ast.BasicLit, index int) int {
	var Kind = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Kind = Kind
	return 0
}

// lua_BasicLit_Value_getter 获取 BasicLit.Value 字段值
// Lua 用法: local value = obj.Value
func lua_BasicLit_Value_getter(L *lua.LState, obj *ast.BasicLit) lua.LValue {
	var Value = lua.LString(obj.Value)
	return Value
}

// lua_BasicLit_Value_setter 设置 BasicLit.Value 字段值
// Lua 用法: obj.Value = value
func lua_BasicLit_Value_setter(L *lua.LState, obj *ast.BasicLit, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

// lua_BasicLit_ValuePos_getter 获取 BasicLit.ValuePos 字段值
// Lua 用法: local value = obj.ValuePos
func lua_BasicLit_ValuePos_getter(L *lua.LState, obj *ast.BasicLit) lua.LValue {
	var ValuePos = lua.LNumber(obj.ValuePos)
	return ValuePos
}

// lua_BasicLit_ValuePos_setter 设置 BasicLit.ValuePos 字段值
// Lua 用法: obj.ValuePos = value
func lua_BasicLit_ValuePos_setter(L *lua.LState, obj *ast.BasicLit, index int) int {
	var ValuePos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.ValuePos = ValuePos
	return 0
}

func lua_BasicLit_End(L *lua.LState) int {
	if obj := LuaValueToBasicLit(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BasicLit_Pos(L *lua.LState) int {
	if obj := LuaValueToBasicLit(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBasicLit 注册 BasicLit 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBasicLit(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BasicLit](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BasicLit"))
	getter := map[string]func(L *lua.LState, obj *ast.BasicLit) lua.LValue{
		"Kind":     lua_BasicLit_Kind_getter,
		"Value":    lua_BasicLit_Value_getter,
		"ValuePos": lua_BasicLit_ValuePos_getter,
		"End":      func(L *lua.LState, obj *ast.BasicLit) lua.LValue { return L.NewFunction(lua_BasicLit_End) },
		"Pos":      func(L *lua.LState, obj *ast.BasicLit) lua.LValue { return L.NewFunction(lua_BasicLit_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBasicLit)))

	setter := map[string]func(L *lua.LState, obj *ast.BasicLit, idx int) int{
		"Kind":     lua_BasicLit_Kind_setter,
		"Value":    lua_BasicLit_Value_setter,
		"ValuePos": lua_BasicLit_ValuePos_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBasicLit)))

	// 注册构造方法
	creatorFunc := func() *ast.BasicLit { return new(ast.BasicLit) }
	convertFunc := BasicLitToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BasicLit"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BasicLit](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BasicLit", tb)
}

// ============================================================
//
// # BinaryExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BinaryExpr
// Lua 类型: BinaryExpr
// Metatable 名称: ast.BinaryExpr
// LuaValueToBinaryExpr 将 Lua 值转换为 Go *ast.BinaryExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BinaryExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBinaryExpr(L *lua.LState, lv lua.LValue) *ast.BinaryExpr {
	return converter.LuaValueToGoGeneric[*ast.BinaryExpr](L, lv)
}

// BinaryExprToLuaValue 将 Go *ast.BinaryExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BinaryExprToLuaValue(L *lua.LState, obj *ast.BinaryExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BinaryExpr_Op_getter 获取 BinaryExpr.Op 字段值
// Lua 用法: local value = obj.Op
func lua_BinaryExpr_Op_getter(L *lua.LState, obj *ast.BinaryExpr) lua.LValue {
	var Op = lua.LNumber(obj.Op)
	return Op
}

// lua_BinaryExpr_Op_setter 设置 BinaryExpr.Op 字段值
// Lua 用法: obj.Op = value
func lua_BinaryExpr_Op_setter(L *lua.LState, obj *ast.BinaryExpr, index int) int {
	var Op = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_BinaryExpr_OpPos_getter 获取 BinaryExpr.OpPos 字段值
// Lua 用法: local value = obj.OpPos
func lua_BinaryExpr_OpPos_getter(L *lua.LState, obj *ast.BinaryExpr) lua.LValue {
	var OpPos = lua.LNumber(obj.OpPos)
	return OpPos
}

// lua_BinaryExpr_OpPos_setter 设置 BinaryExpr.OpPos 字段值
// Lua 用法: obj.OpPos = value
func lua_BinaryExpr_OpPos_setter(L *lua.LState, obj *ast.BinaryExpr, index int) int {
	var OpPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.OpPos = OpPos
	return 0
}

// lua_BinaryExpr_X_getter 获取 BinaryExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_BinaryExpr_X_getter(L *lua.LState, obj *ast.BinaryExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_BinaryExpr_X_setter 设置 BinaryExpr.X 字段值
// Lua 用法: obj.X = value
func lua_BinaryExpr_X_setter(L *lua.LState, obj *ast.BinaryExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

// lua_BinaryExpr_Y_getter 获取 BinaryExpr.Y 字段值
// Lua 用法: local value = obj.Y
func lua_BinaryExpr_Y_getter(L *lua.LState, obj *ast.BinaryExpr) lua.LValue {
	var Y = ExprToLuaValue(L, obj.Y)
	return Y
}

// lua_BinaryExpr_Y_setter 设置 BinaryExpr.Y 字段值
// Lua 用法: obj.Y = value
func lua_BinaryExpr_Y_setter(L *lua.LState, obj *ast.BinaryExpr, index int) int {
	var Y ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Y = value
	}
	obj.Y = Y
	return 0
}

func lua_BinaryExpr_End(L *lua.LState) int {
	if obj := LuaValueToBinaryExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BinaryExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToBinaryExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBinaryExpr 注册 BinaryExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBinaryExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BinaryExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BinaryExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.BinaryExpr) lua.LValue{
		"Op":    lua_BinaryExpr_Op_getter,
		"OpPos": lua_BinaryExpr_OpPos_getter,
		"X":     lua_BinaryExpr_X_getter,
		"Y":     lua_BinaryExpr_Y_getter,
		"End":   func(L *lua.LState, obj *ast.BinaryExpr) lua.LValue { return L.NewFunction(lua_BinaryExpr_End) },
		"Pos":   func(L *lua.LState, obj *ast.BinaryExpr) lua.LValue { return L.NewFunction(lua_BinaryExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBinaryExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.BinaryExpr, idx int) int{
		"Op":    lua_BinaryExpr_Op_setter,
		"OpPos": lua_BinaryExpr_OpPos_setter,
		"X":     lua_BinaryExpr_X_setter,
		"Y":     lua_BinaryExpr_Y_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBinaryExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.BinaryExpr { return new(ast.BinaryExpr) }
	convertFunc := BinaryExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BinaryExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BinaryExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BinaryExpr", tb)
}

// ============================================================
//
// # BlockStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BlockStmt
// Lua 类型: BlockStmt
// Metatable 名称: ast.BlockStmt
// LuaValueToBlockStmt 将 Lua 值转换为 Go *ast.BlockStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BlockStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBlockStmt(L *lua.LState, lv lua.LValue) *ast.BlockStmt {
	return converter.LuaValueToGoGeneric[*ast.BlockStmt](L, lv)
}

// BlockStmtToLuaValue 将 Go *ast.BlockStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BlockStmtToLuaValue(L *lua.LState, obj *ast.BlockStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BlockStmt_Lbrace_getter 获取 BlockStmt.Lbrace 字段值
// Lua 用法: local value = obj.Lbrace
func lua_BlockStmt_Lbrace_getter(L *lua.LState, obj *ast.BlockStmt) lua.LValue {
	var Lbrace = lua.LNumber(obj.Lbrace)
	return Lbrace
}

// lua_BlockStmt_Lbrace_setter 设置 BlockStmt.Lbrace 字段值
// Lua 用法: obj.Lbrace = value
func lua_BlockStmt_Lbrace_setter(L *lua.LState, obj *ast.BlockStmt, index int) int {
	var Lbrace = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrace = Lbrace
	return 0
}

// lua_BlockStmt_List_getter 获取 BlockStmt.List 字段值
// Lua 用法: local value = obj.List
func lua_BlockStmt_List_getter(L *lua.LState, obj *ast.BlockStmt) lua.LValue {
	var List = L.NewTable()
	if len(obj.List) > 0 {
		for _, gv := range obj.List {
			var List_item = StmtToLuaValue(L, gv)
			List.Append(List_item)
		}
	}
	return List
}

// lua_BlockStmt_List_setter 设置 BlockStmt.List 字段值
// Lua 用法: obj.List = value
func lua_BlockStmt_List_setter(L *lua.LState, obj *ast.BlockStmt, index int) int {
	var List = []ast.Stmt{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Stmt
			if value := LuaValueToStmt(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			List = append(List, gv)
		}
	}
	obj.List = List
	return 0
}

// lua_BlockStmt_Rbrace_getter 获取 BlockStmt.Rbrace 字段值
// Lua 用法: local value = obj.Rbrace
func lua_BlockStmt_Rbrace_getter(L *lua.LState, obj *ast.BlockStmt) lua.LValue {
	var Rbrace = lua.LNumber(obj.Rbrace)
	return Rbrace
}

// lua_BlockStmt_Rbrace_setter 设置 BlockStmt.Rbrace 字段值
// Lua 用法: obj.Rbrace = value
func lua_BlockStmt_Rbrace_setter(L *lua.LState, obj *ast.BlockStmt, index int) int {
	var Rbrace = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rbrace = Rbrace
	return 0
}

func lua_BlockStmt_End(L *lua.LState) int {
	if obj := LuaValueToBlockStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BlockStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToBlockStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBlockStmt 注册 BlockStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBlockStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BlockStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BlockStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.BlockStmt) lua.LValue{
		"Lbrace": lua_BlockStmt_Lbrace_getter,
		"List":   lua_BlockStmt_List_getter,
		"Rbrace": lua_BlockStmt_Rbrace_getter,
		"End":    func(L *lua.LState, obj *ast.BlockStmt) lua.LValue { return L.NewFunction(lua_BlockStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.BlockStmt) lua.LValue { return L.NewFunction(lua_BlockStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBlockStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.BlockStmt, idx int) int{
		"Lbrace": lua_BlockStmt_Lbrace_setter,
		"List":   lua_BlockStmt_List_setter,
		"Rbrace": lua_BlockStmt_Rbrace_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBlockStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.BlockStmt { return new(ast.BlockStmt) }
	convertFunc := BlockStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BlockStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BlockStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BlockStmt", tb)
}

// ============================================================
//
// # BranchStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.BranchStmt
// Lua 类型: BranchStmt
// Metatable 名称: ast.BranchStmt
// LuaValueToBranchStmt 将 Lua 值转换为 Go *ast.BranchStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.BranchStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBranchStmt(L *lua.LState, lv lua.LValue) *ast.BranchStmt {
	return converter.LuaValueToGoGeneric[*ast.BranchStmt](L, lv)
}

// BranchStmtToLuaValue 将 Go *ast.BranchStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BranchStmtToLuaValue(L *lua.LState, obj *ast.BranchStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_BranchStmt_Label_getter 获取 BranchStmt.Label 字段值
// Lua 用法: local value = obj.Label
func lua_BranchStmt_Label_getter(L *lua.LState, obj *ast.BranchStmt) lua.LValue {
	var Label = IdentToLuaValue(L, obj.Label)
	return Label
}

// lua_BranchStmt_Label_setter 设置 BranchStmt.Label 字段值
// Lua 用法: obj.Label = value
func lua_BranchStmt_Label_setter(L *lua.LState, obj *ast.BranchStmt, index int) int {
	var Label *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Label = value
	}
	obj.Label = Label
	return 0
}

// lua_BranchStmt_Tok_getter 获取 BranchStmt.Tok 字段值
// Lua 用法: local value = obj.Tok
func lua_BranchStmt_Tok_getter(L *lua.LState, obj *ast.BranchStmt) lua.LValue {
	var Tok = lua.LNumber(obj.Tok)
	return Tok
}

// lua_BranchStmt_Tok_setter 设置 BranchStmt.Tok 字段值
// Lua 用法: obj.Tok = value
func lua_BranchStmt_Tok_setter(L *lua.LState, obj *ast.BranchStmt, index int) int {
	var Tok = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Tok = Tok
	return 0
}

// lua_BranchStmt_TokPos_getter 获取 BranchStmt.TokPos 字段值
// Lua 用法: local value = obj.TokPos
func lua_BranchStmt_TokPos_getter(L *lua.LState, obj *ast.BranchStmt) lua.LValue {
	var TokPos = lua.LNumber(obj.TokPos)
	return TokPos
}

// lua_BranchStmt_TokPos_setter 设置 BranchStmt.TokPos 字段值
// Lua 用法: obj.TokPos = value
func lua_BranchStmt_TokPos_setter(L *lua.LState, obj *ast.BranchStmt, index int) int {
	var TokPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.TokPos = TokPos
	return 0
}

func lua_BranchStmt_End(L *lua.LState) int {
	if obj := LuaValueToBranchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_BranchStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToBranchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerBranchStmt 注册 BranchStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBranchStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.BranchStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.BranchStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.BranchStmt) lua.LValue{
		"Label":  lua_BranchStmt_Label_getter,
		"Tok":    lua_BranchStmt_Tok_getter,
		"TokPos": lua_BranchStmt_TokPos_getter,
		"End":    func(L *lua.LState, obj *ast.BranchStmt) lua.LValue { return L.NewFunction(lua_BranchStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.BranchStmt) lua.LValue { return L.NewFunction(lua_BranchStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBranchStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.BranchStmt, idx int) int{
		"Label":  lua_BranchStmt_Label_setter,
		"Tok":    lua_BranchStmt_Tok_setter,
		"TokPos": lua_BranchStmt_TokPos_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBranchStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.BranchStmt { return new(ast.BranchStmt) }
	convertFunc := BranchStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("BranchStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.BranchStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("BranchStmt", tb)
}

// ============================================================
//
// # CallExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.CallExpr
// Lua 类型: CallExpr
// Metatable 名称: ast.CallExpr
// LuaValueToCallExpr 将 Lua 值转换为 Go *ast.CallExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.CallExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCallExpr(L *lua.LState, lv lua.LValue) *ast.CallExpr {
	return converter.LuaValueToGoGeneric[*ast.CallExpr](L, lv)
}

// CallExprToLuaValue 将 Go *ast.CallExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CallExprToLuaValue(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CallExpr_Args_getter 获取 CallExpr.Args 字段值
// Lua 用法: local value = obj.Args
func lua_CallExpr_Args_getter(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	var Args = L.NewTable()
	if len(obj.Args) > 0 {
		for _, gv := range obj.Args {
			var Args_item = ExprToLuaValue(L, gv)
			Args.Append(Args_item)
		}
	}
	return Args
}

// lua_CallExpr_Args_setter 设置 CallExpr.Args 字段值
// Lua 用法: obj.Args = value
func lua_CallExpr_Args_setter(L *lua.LState, obj *ast.CallExpr, index int) int {
	var Args = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Args = append(Args, gv)
		}
	}
	obj.Args = Args
	return 0
}

// lua_CallExpr_Ellipsis_getter 获取 CallExpr.Ellipsis 字段值
// Lua 用法: local value = obj.Ellipsis
func lua_CallExpr_Ellipsis_getter(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	var Ellipsis = lua.LNumber(obj.Ellipsis)
	return Ellipsis
}

// lua_CallExpr_Ellipsis_setter 设置 CallExpr.Ellipsis 字段值
// Lua 用法: obj.Ellipsis = value
func lua_CallExpr_Ellipsis_setter(L *lua.LState, obj *ast.CallExpr, index int) int {
	var Ellipsis = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Ellipsis = Ellipsis
	return 0
}

// lua_CallExpr_Fun_getter 获取 CallExpr.Fun 字段值
// Lua 用法: local value = obj.Fun
func lua_CallExpr_Fun_getter(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	var Fun = ExprToLuaValue(L, obj.Fun)
	return Fun
}

// lua_CallExpr_Fun_setter 设置 CallExpr.Fun 字段值
// Lua 用法: obj.Fun = value
func lua_CallExpr_Fun_setter(L *lua.LState, obj *ast.CallExpr, index int) int {
	var Fun ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Fun = value
	}
	obj.Fun = Fun
	return 0
}

// lua_CallExpr_Lparen_getter 获取 CallExpr.Lparen 字段值
// Lua 用法: local value = obj.Lparen
func lua_CallExpr_Lparen_getter(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	var Lparen = lua.LNumber(obj.Lparen)
	return Lparen
}

// lua_CallExpr_Lparen_setter 设置 CallExpr.Lparen 字段值
// Lua 用法: obj.Lparen = value
func lua_CallExpr_Lparen_setter(L *lua.LState, obj *ast.CallExpr, index int) int {
	var Lparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lparen = Lparen
	return 0
}

// lua_CallExpr_Rparen_getter 获取 CallExpr.Rparen 字段值
// Lua 用法: local value = obj.Rparen
func lua_CallExpr_Rparen_getter(L *lua.LState, obj *ast.CallExpr) lua.LValue {
	var Rparen = lua.LNumber(obj.Rparen)
	return Rparen
}

// lua_CallExpr_Rparen_setter 设置 CallExpr.Rparen 字段值
// Lua 用法: obj.Rparen = value
func lua_CallExpr_Rparen_setter(L *lua.LState, obj *ast.CallExpr, index int) int {
	var Rparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rparen = Rparen
	return 0
}

func lua_CallExpr_End(L *lua.LState) int {
	if obj := LuaValueToCallExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_CallExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToCallExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerCallExpr 注册 CallExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCallExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.CallExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CallExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.CallExpr) lua.LValue{
		"Args":     lua_CallExpr_Args_getter,
		"Ellipsis": lua_CallExpr_Ellipsis_getter,
		"Fun":      lua_CallExpr_Fun_getter,
		"Lparen":   lua_CallExpr_Lparen_getter,
		"Rparen":   lua_CallExpr_Rparen_getter,
		"End":      func(L *lua.LState, obj *ast.CallExpr) lua.LValue { return L.NewFunction(lua_CallExpr_End) },
		"Pos":      func(L *lua.LState, obj *ast.CallExpr) lua.LValue { return L.NewFunction(lua_CallExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCallExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.CallExpr, idx int) int{
		"Args":     lua_CallExpr_Args_setter,
		"Ellipsis": lua_CallExpr_Ellipsis_setter,
		"Fun":      lua_CallExpr_Fun_setter,
		"Lparen":   lua_CallExpr_Lparen_setter,
		"Rparen":   lua_CallExpr_Rparen_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCallExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.CallExpr { return new(ast.CallExpr) }
	convertFunc := CallExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CallExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.CallExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CallExpr", tb)
}

// ============================================================
//
// # CaseClause - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.CaseClause
// Lua 类型: CaseClause
// Metatable 名称: ast.CaseClause
// LuaValueToCaseClause 将 Lua 值转换为 Go *ast.CaseClause 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.CaseClause: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCaseClause(L *lua.LState, lv lua.LValue) *ast.CaseClause {
	return converter.LuaValueToGoGeneric[*ast.CaseClause](L, lv)
}

// CaseClauseToLuaValue 将 Go *ast.CaseClause 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CaseClauseToLuaValue(L *lua.LState, obj *ast.CaseClause) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CaseClause_Body_getter 获取 CaseClause.Body 字段值
// Lua 用法: local value = obj.Body
func lua_CaseClause_Body_getter(L *lua.LState, obj *ast.CaseClause) lua.LValue {
	var Body = L.NewTable()
	if len(obj.Body) > 0 {
		for _, gv := range obj.Body {
			var Body_item = StmtToLuaValue(L, gv)
			Body.Append(Body_item)
		}
	}
	return Body
}

// lua_CaseClause_Body_setter 设置 CaseClause.Body 字段值
// Lua 用法: obj.Body = value
func lua_CaseClause_Body_setter(L *lua.LState, obj *ast.CaseClause, index int) int {
	var Body = []ast.Stmt{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Stmt
			if value := LuaValueToStmt(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Body = append(Body, gv)
		}
	}
	obj.Body = Body
	return 0
}

// lua_CaseClause_Case_getter 获取 CaseClause.Case 字段值
// Lua 用法: local value = obj.Case
func lua_CaseClause_Case_getter(L *lua.LState, obj *ast.CaseClause) lua.LValue {
	var Case = lua.LNumber(obj.Case)
	return Case
}

// lua_CaseClause_Case_setter 设置 CaseClause.Case 字段值
// Lua 用法: obj.Case = value
func lua_CaseClause_Case_setter(L *lua.LState, obj *ast.CaseClause, index int) int {
	var Case = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Case = Case
	return 0
}

// lua_CaseClause_Colon_getter 获取 CaseClause.Colon 字段值
// Lua 用法: local value = obj.Colon
func lua_CaseClause_Colon_getter(L *lua.LState, obj *ast.CaseClause) lua.LValue {
	var Colon = lua.LNumber(obj.Colon)
	return Colon
}

// lua_CaseClause_Colon_setter 设置 CaseClause.Colon 字段值
// Lua 用法: obj.Colon = value
func lua_CaseClause_Colon_setter(L *lua.LState, obj *ast.CaseClause, index int) int {
	var Colon = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Colon = Colon
	return 0
}

// lua_CaseClause_List_getter 获取 CaseClause.List 字段值
// Lua 用法: local value = obj.List
func lua_CaseClause_List_getter(L *lua.LState, obj *ast.CaseClause) lua.LValue {
	var List = L.NewTable()
	if len(obj.List) > 0 {
		for _, gv := range obj.List {
			var List_item = ExprToLuaValue(L, gv)
			List.Append(List_item)
		}
	}
	return List
}

// lua_CaseClause_List_setter 设置 CaseClause.List 字段值
// Lua 用法: obj.List = value
func lua_CaseClause_List_setter(L *lua.LState, obj *ast.CaseClause, index int) int {
	var List = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			List = append(List, gv)
		}
	}
	obj.List = List
	return 0
}

func lua_CaseClause_End(L *lua.LState) int {
	if obj := LuaValueToCaseClause(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_CaseClause_Pos(L *lua.LState) int {
	if obj := LuaValueToCaseClause(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerCaseClause 注册 CaseClause 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCaseClause(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.CaseClause](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CaseClause"))
	getter := map[string]func(L *lua.LState, obj *ast.CaseClause) lua.LValue{
		"Body":  lua_CaseClause_Body_getter,
		"Case":  lua_CaseClause_Case_getter,
		"Colon": lua_CaseClause_Colon_getter,
		"List":  lua_CaseClause_List_getter,
		"End":   func(L *lua.LState, obj *ast.CaseClause) lua.LValue { return L.NewFunction(lua_CaseClause_End) },
		"Pos":   func(L *lua.LState, obj *ast.CaseClause) lua.LValue { return L.NewFunction(lua_CaseClause_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCaseClause)))

	setter := map[string]func(L *lua.LState, obj *ast.CaseClause, idx int) int{
		"Body":  lua_CaseClause_Body_setter,
		"Case":  lua_CaseClause_Case_setter,
		"Colon": lua_CaseClause_Colon_setter,
		"List":  lua_CaseClause_List_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCaseClause)))

	// 注册构造方法
	creatorFunc := func() *ast.CaseClause { return new(ast.CaseClause) }
	convertFunc := CaseClauseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CaseClause"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.CaseClause](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CaseClause", tb)
}

// ============================================================
//
// # ChanDir - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ChanDir
// Lua 类型: ChanDir
// Metatable 名称: ast.ChanDir
// LuaValueToChanDir 将 Lua 值转换为 Go *ast.ChanDir 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ChanDir: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChanDir(L *lua.LState, lv lua.LValue) *ast.ChanDir {
	return converter.LuaValueToGoGeneric[*ast.ChanDir](L, lv)
}

// ChanDirToLuaValue 将 Go *ast.ChanDir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanDirToLuaValue(L *lua.LState, obj *ast.ChanDir) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerChanDir 注册 ChanDir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChanDir(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ChanDir](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ChanDir"))
	getter := map[string]func(L *lua.LState, obj *ast.ChanDir) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChanDir)))

	setter := map[string]func(L *lua.LState, obj *ast.ChanDir, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChanDir)))

	// 注册构造方法
	creatorFunc := func() *ast.ChanDir { return new(ast.ChanDir) }
	convertFunc := ChanDirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ChanDir"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ChanDir](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ChanDir", tb)
}

// ============================================================
//
// # ChanType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ChanType
// Lua 类型: ChanType
// Metatable 名称: ast.ChanType
// LuaValueToChanType 将 Lua 值转换为 Go *ast.ChanType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ChanType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToChanType(L *lua.LState, lv lua.LValue) *ast.ChanType {
	return converter.LuaValueToGoGeneric[*ast.ChanType](L, lv)
}

// ChanTypeToLuaValue 将 Go *ast.ChanType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ChanTypeToLuaValue(L *lua.LState, obj *ast.ChanType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ChanType_Arrow_getter 获取 ChanType.Arrow 字段值
// Lua 用法: local value = obj.Arrow
func lua_ChanType_Arrow_getter(L *lua.LState, obj *ast.ChanType) lua.LValue {
	var Arrow = lua.LNumber(obj.Arrow)
	return Arrow
}

// lua_ChanType_Arrow_setter 设置 ChanType.Arrow 字段值
// Lua 用法: obj.Arrow = value
func lua_ChanType_Arrow_setter(L *lua.LState, obj *ast.ChanType, index int) int {
	var Arrow = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Arrow = Arrow
	return 0
}

// lua_ChanType_Begin_getter 获取 ChanType.Begin 字段值
// Lua 用法: local value = obj.Begin
func lua_ChanType_Begin_getter(L *lua.LState, obj *ast.ChanType) lua.LValue {
	var Begin = lua.LNumber(obj.Begin)
	return Begin
}

// lua_ChanType_Begin_setter 设置 ChanType.Begin 字段值
// Lua 用法: obj.Begin = value
func lua_ChanType_Begin_setter(L *lua.LState, obj *ast.ChanType, index int) int {
	var Begin = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Begin = Begin
	return 0
}

// lua_ChanType_Dir_getter 获取 ChanType.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_ChanType_Dir_getter(L *lua.LState, obj *ast.ChanType) lua.LValue {
	var Dir = lua.LNumber(obj.Dir)
	return Dir
}

// lua_ChanType_Dir_setter 设置 ChanType.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_ChanType_Dir_setter(L *lua.LState, obj *ast.ChanType, index int) int {
	var Dir = (ast.ChanDir)(lua.LVAsNumber(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_ChanType_Value_getter 获取 ChanType.Value 字段值
// Lua 用法: local value = obj.Value
func lua_ChanType_Value_getter(L *lua.LState, obj *ast.ChanType) lua.LValue {
	var Value = ExprToLuaValue(L, obj.Value)
	return Value
}

// lua_ChanType_Value_setter 设置 ChanType.Value 字段值
// Lua 用法: obj.Value = value
func lua_ChanType_Value_setter(L *lua.LState, obj *ast.ChanType, index int) int {
	var Value ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

func lua_ChanType_End(L *lua.LState) int {
	if obj := LuaValueToChanType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ChanType_Pos(L *lua.LState) int {
	if obj := LuaValueToChanType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerChanType 注册 ChanType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerChanType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ChanType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ChanType"))
	getter := map[string]func(L *lua.LState, obj *ast.ChanType) lua.LValue{
		"Arrow": lua_ChanType_Arrow_getter,
		"Begin": lua_ChanType_Begin_getter,
		"Dir":   lua_ChanType_Dir_getter,
		"Value": lua_ChanType_Value_getter,
		"End":   func(L *lua.LState, obj *ast.ChanType) lua.LValue { return L.NewFunction(lua_ChanType_End) },
		"Pos":   func(L *lua.LState, obj *ast.ChanType) lua.LValue { return L.NewFunction(lua_ChanType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToChanType)))

	setter := map[string]func(L *lua.LState, obj *ast.ChanType, idx int) int{
		"Arrow": lua_ChanType_Arrow_setter,
		"Begin": lua_ChanType_Begin_setter,
		"Dir":   lua_ChanType_Dir_setter,
		"Value": lua_ChanType_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToChanType)))

	// 注册构造方法
	creatorFunc := func() *ast.ChanType { return new(ast.ChanType) }
	convertFunc := ChanTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ChanType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ChanType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ChanType", tb)
}

// ============================================================
//
// # CommClause - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.CommClause
// Lua 类型: CommClause
// Metatable 名称: ast.CommClause
// LuaValueToCommClause 将 Lua 值转换为 Go *ast.CommClause 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.CommClause: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCommClause(L *lua.LState, lv lua.LValue) *ast.CommClause {
	return converter.LuaValueToGoGeneric[*ast.CommClause](L, lv)
}

// CommClauseToLuaValue 将 Go *ast.CommClause 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CommClauseToLuaValue(L *lua.LState, obj *ast.CommClause) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CommClause_Body_getter 获取 CommClause.Body 字段值
// Lua 用法: local value = obj.Body
func lua_CommClause_Body_getter(L *lua.LState, obj *ast.CommClause) lua.LValue {
	var Body = L.NewTable()
	if len(obj.Body) > 0 {
		for _, gv := range obj.Body {
			var Body_item = StmtToLuaValue(L, gv)
			Body.Append(Body_item)
		}
	}
	return Body
}

// lua_CommClause_Body_setter 设置 CommClause.Body 字段值
// Lua 用法: obj.Body = value
func lua_CommClause_Body_setter(L *lua.LState, obj *ast.CommClause, index int) int {
	var Body = []ast.Stmt{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Stmt
			if value := LuaValueToStmt(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Body = append(Body, gv)
		}
	}
	obj.Body = Body
	return 0
}

// lua_CommClause_Case_getter 获取 CommClause.Case 字段值
// Lua 用法: local value = obj.Case
func lua_CommClause_Case_getter(L *lua.LState, obj *ast.CommClause) lua.LValue {
	var Case = lua.LNumber(obj.Case)
	return Case
}

// lua_CommClause_Case_setter 设置 CommClause.Case 字段值
// Lua 用法: obj.Case = value
func lua_CommClause_Case_setter(L *lua.LState, obj *ast.CommClause, index int) int {
	var Case = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Case = Case
	return 0
}

// lua_CommClause_Colon_getter 获取 CommClause.Colon 字段值
// Lua 用法: local value = obj.Colon
func lua_CommClause_Colon_getter(L *lua.LState, obj *ast.CommClause) lua.LValue {
	var Colon = lua.LNumber(obj.Colon)
	return Colon
}

// lua_CommClause_Colon_setter 设置 CommClause.Colon 字段值
// Lua 用法: obj.Colon = value
func lua_CommClause_Colon_setter(L *lua.LState, obj *ast.CommClause, index int) int {
	var Colon = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Colon = Colon
	return 0
}

// lua_CommClause_Comm_getter 获取 CommClause.Comm 字段值
// Lua 用法: local value = obj.Comm
func lua_CommClause_Comm_getter(L *lua.LState, obj *ast.CommClause) lua.LValue {
	var Comm = StmtToLuaValue(L, obj.Comm)
	return Comm
}

// lua_CommClause_Comm_setter 设置 CommClause.Comm 字段值
// Lua 用法: obj.Comm = value
func lua_CommClause_Comm_setter(L *lua.LState, obj *ast.CommClause, index int) int {
	var Comm ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Comm = value
	}
	obj.Comm = Comm
	return 0
}

func lua_CommClause_End(L *lua.LState) int {
	if obj := LuaValueToCommClause(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_CommClause_Pos(L *lua.LState) int {
	if obj := LuaValueToCommClause(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerCommClause 注册 CommClause 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCommClause(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.CommClause](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CommClause"))
	getter := map[string]func(L *lua.LState, obj *ast.CommClause) lua.LValue{
		"Body":  lua_CommClause_Body_getter,
		"Case":  lua_CommClause_Case_getter,
		"Colon": lua_CommClause_Colon_getter,
		"Comm":  lua_CommClause_Comm_getter,
		"End":   func(L *lua.LState, obj *ast.CommClause) lua.LValue { return L.NewFunction(lua_CommClause_End) },
		"Pos":   func(L *lua.LState, obj *ast.CommClause) lua.LValue { return L.NewFunction(lua_CommClause_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCommClause)))

	setter := map[string]func(L *lua.LState, obj *ast.CommClause, idx int) int{
		"Body":  lua_CommClause_Body_setter,
		"Case":  lua_CommClause_Case_setter,
		"Colon": lua_CommClause_Colon_setter,
		"Comm":  lua_CommClause_Comm_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCommClause)))

	// 注册构造方法
	creatorFunc := func() *ast.CommClause { return new(ast.CommClause) }
	convertFunc := CommClauseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CommClause"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.CommClause](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CommClause", tb)
}

// ============================================================
//
// # Comment - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Comment
// Lua 类型: Comment
// Metatable 名称: ast.Comment
// LuaValueToComment 将 Lua 值转换为 Go *ast.Comment 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Comment: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToComment(L *lua.LState, lv lua.LValue) *ast.Comment {
	return converter.LuaValueToGoGeneric[*ast.Comment](L, lv)
}

// CommentToLuaValue 将 Go *ast.Comment 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CommentToLuaValue(L *lua.LState, obj *ast.Comment) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Comment_Slash_getter 获取 Comment.Slash 字段值
// Lua 用法: local value = obj.Slash
func lua_Comment_Slash_getter(L *lua.LState, obj *ast.Comment) lua.LValue {
	var Slash = lua.LNumber(obj.Slash)
	return Slash
}

// lua_Comment_Slash_setter 设置 Comment.Slash 字段值
// Lua 用法: obj.Slash = value
func lua_Comment_Slash_setter(L *lua.LState, obj *ast.Comment, index int) int {
	var Slash = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Slash = Slash
	return 0
}

// lua_Comment_Text_getter 获取 Comment.Text 字段值
// Lua 用法: local value = obj.Text
func lua_Comment_Text_getter(L *lua.LState, obj *ast.Comment) lua.LValue {
	var Text = lua.LString(obj.Text)
	return Text
}

// lua_Comment_Text_setter 设置 Comment.Text 字段值
// Lua 用法: obj.Text = value
func lua_Comment_Text_setter(L *lua.LState, obj *ast.Comment, index int) int {
	var Text = (string)(lua.LVAsString(L.Get(index)))
	obj.Text = Text
	return 0
}

func lua_Comment_End(L *lua.LState) int {
	if obj := LuaValueToComment(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Comment_Pos(L *lua.LState) int {
	if obj := LuaValueToComment(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerComment 注册 Comment 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerComment(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Comment](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Comment"))
	getter := map[string]func(L *lua.LState, obj *ast.Comment) lua.LValue{
		"Slash": lua_Comment_Slash_getter,
		"Text":  lua_Comment_Text_getter,
		"End":   func(L *lua.LState, obj *ast.Comment) lua.LValue { return L.NewFunction(lua_Comment_End) },
		"Pos":   func(L *lua.LState, obj *ast.Comment) lua.LValue { return L.NewFunction(lua_Comment_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToComment)))

	setter := map[string]func(L *lua.LState, obj *ast.Comment, idx int) int{
		"Slash": lua_Comment_Slash_setter,
		"Text":  lua_Comment_Text_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToComment)))

	// 注册构造方法
	creatorFunc := func() *ast.Comment { return new(ast.Comment) }
	convertFunc := CommentToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Comment"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Comment](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Comment", tb)
}

// ============================================================
//
// # CommentGroup - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.CommentGroup
// Lua 类型: CommentGroup
// Metatable 名称: ast.CommentGroup
// LuaValueToCommentGroup 将 Lua 值转换为 Go *ast.CommentGroup 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.CommentGroup: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCommentGroup(L *lua.LState, lv lua.LValue) *ast.CommentGroup {
	return converter.LuaValueToGoGeneric[*ast.CommentGroup](L, lv)
}

// CommentGroupToLuaValue 将 Go *ast.CommentGroup 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CommentGroupToLuaValue(L *lua.LState, obj *ast.CommentGroup) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CommentGroup_List_getter 获取 CommentGroup.List 字段值
// Lua 用法: local value = obj.List
func lua_CommentGroup_List_getter(L *lua.LState, obj *ast.CommentGroup) lua.LValue {
	var List = L.NewTable()
	if len(obj.List) > 0 {
		for _, gv := range obj.List {
			var List_item = CommentToLuaValue(L, gv)
			List.Append(List_item)
		}
	}
	return List
}

// lua_CommentGroup_List_setter 设置 CommentGroup.List 字段值
// Lua 用法: obj.List = value
func lua_CommentGroup_List_setter(L *lua.LState, obj *ast.CommentGroup, index int) int {
	var List = []*ast.Comment{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.Comment
			if value := LuaValueToComment(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			List = append(List, gv)
		}
	}
	obj.List = List
	return 0
}

func lua_CommentGroup_End(L *lua.LState) int {
	if obj := LuaValueToCommentGroup(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_CommentGroup_Pos(L *lua.LState) int {
	if obj := LuaValueToCommentGroup(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_CommentGroup_Text(L *lua.LState) int {
	if obj := LuaValueToCommentGroup(L, L.Get(1)); obj != nil {

		result1 := obj.Text()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Text'")
	return 0
}

// registerCommentGroup 注册 CommentGroup 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCommentGroup(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.CommentGroup](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CommentGroup"))
	getter := map[string]func(L *lua.LState, obj *ast.CommentGroup) lua.LValue{
		"List": lua_CommentGroup_List_getter,
		"End":  func(L *lua.LState, obj *ast.CommentGroup) lua.LValue { return L.NewFunction(lua_CommentGroup_End) },
		"Pos":  func(L *lua.LState, obj *ast.CommentGroup) lua.LValue { return L.NewFunction(lua_CommentGroup_Pos) },
		"Text": func(L *lua.LState, obj *ast.CommentGroup) lua.LValue { return L.NewFunction(lua_CommentGroup_Text) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCommentGroup)))

	setter := map[string]func(L *lua.LState, obj *ast.CommentGroup, idx int) int{
		"List": lua_CommentGroup_List_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCommentGroup)))

	// 注册构造方法
	creatorFunc := func() *ast.CommentGroup { return new(ast.CommentGroup) }
	convertFunc := CommentGroupToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CommentGroup"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.CommentGroup](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CommentGroup", tb)
}

// ============================================================
//
// # CommentMap - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.CommentMap
// Lua 类型: CommentMap
// Metatable 名称: ast.CommentMap
// LuaValueToCommentMap 将 Lua 值转换为 Go ast.CommentMap 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.CommentMap: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCommentMap(L *lua.LState, lv lua.LValue) ast.CommentMap {
	return converter.LuaValueToGoGeneric[ast.CommentMap](L, lv)
}

// CommentMapToLuaValue 将 Go ast.CommentMap 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CommentMapToLuaValue(L *lua.LState, obj ast.CommentMap) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_CommentMap_Comments(L *lua.LState) int {
	if obj := LuaValueToCommentMap(L, L.Get(1)); obj != nil {

		result1 := obj.Comments()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = CommentGroupToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Comments'")
	return 0
}

func lua_CommentMap_Filter(L *lua.LState) int {
	if obj := LuaValueToCommentMap(L, L.Get(1)); obj != nil {
		var arg1 ast.Node
		if value := LuaValueToNode(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Filter(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Filter'")
	return 0
}

func lua_CommentMap_String(L *lua.LState) int {
	if obj := LuaValueToCommentMap(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_CommentMap_Update(L *lua.LState) int {
	if obj := LuaValueToCommentMap(L, L.Get(1)); obj != nil {
		var arg1 ast.Node
		if value := LuaValueToNode(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 ast.Node
		if value := LuaValueToNode(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1 := obj.Update(arg1, arg2)

		var lresult1 = NodeToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Update'")
	return 0
}

// registerCommentMap 注册 CommentMap 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCommentMap(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.CommentMap](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CommentMap"))
	getter := map[string]func(L *lua.LState, obj ast.CommentMap) lua.LValue{
		"Comments": func(L *lua.LState, obj ast.CommentMap) lua.LValue { return L.NewFunction(lua_CommentMap_Comments) },
		"Filter":   func(L *lua.LState, obj ast.CommentMap) lua.LValue { return L.NewFunction(lua_CommentMap_Filter) },
		"String":   func(L *lua.LState, obj ast.CommentMap) lua.LValue { return L.NewFunction(lua_CommentMap_String) },
		"Update":   func(L *lua.LState, obj ast.CommentMap) lua.LValue { return L.NewFunction(lua_CommentMap_Update) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCommentMap)))

	setter := map[string]func(L *lua.LState, obj ast.CommentMap, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCommentMap)))

	// 注册构造方法
	creatorFunc := func() ast.CommentMap { return nil }
	convertFunc := CommentMapToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CommentMap"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.CommentMap](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CommentMap", tb)
}

// ============================================================
//
// # CompositeLit - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.CompositeLit
// Lua 类型: CompositeLit
// Metatable 名称: ast.CompositeLit
// LuaValueToCompositeLit 将 Lua 值转换为 Go *ast.CompositeLit 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.CompositeLit: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCompositeLit(L *lua.LState, lv lua.LValue) *ast.CompositeLit {
	return converter.LuaValueToGoGeneric[*ast.CompositeLit](L, lv)
}

// CompositeLitToLuaValue 将 Go *ast.CompositeLit 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CompositeLitToLuaValue(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CompositeLit_Elts_getter 获取 CompositeLit.Elts 字段值
// Lua 用法: local value = obj.Elts
func lua_CompositeLit_Elts_getter(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	var Elts = L.NewTable()
	if len(obj.Elts) > 0 {
		for _, gv := range obj.Elts {
			var Elts_item = ExprToLuaValue(L, gv)
			Elts.Append(Elts_item)
		}
	}
	return Elts
}

// lua_CompositeLit_Elts_setter 设置 CompositeLit.Elts 字段值
// Lua 用法: obj.Elts = value
func lua_CompositeLit_Elts_setter(L *lua.LState, obj *ast.CompositeLit, index int) int {
	var Elts = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Elts = append(Elts, gv)
		}
	}
	obj.Elts = Elts
	return 0
}

// lua_CompositeLit_Incomplete_getter 获取 CompositeLit.Incomplete 字段值
// Lua 用法: local value = obj.Incomplete
func lua_CompositeLit_Incomplete_getter(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	var Incomplete = lua.LBool(obj.Incomplete)
	return Incomplete
}

// lua_CompositeLit_Incomplete_setter 设置 CompositeLit.Incomplete 字段值
// Lua 用法: obj.Incomplete = value
func lua_CompositeLit_Incomplete_setter(L *lua.LState, obj *ast.CompositeLit, index int) int {
	var Incomplete = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Incomplete = Incomplete
	return 0
}

// lua_CompositeLit_Lbrace_getter 获取 CompositeLit.Lbrace 字段值
// Lua 用法: local value = obj.Lbrace
func lua_CompositeLit_Lbrace_getter(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	var Lbrace = lua.LNumber(obj.Lbrace)
	return Lbrace
}

// lua_CompositeLit_Lbrace_setter 设置 CompositeLit.Lbrace 字段值
// Lua 用法: obj.Lbrace = value
func lua_CompositeLit_Lbrace_setter(L *lua.LState, obj *ast.CompositeLit, index int) int {
	var Lbrace = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrace = Lbrace
	return 0
}

// lua_CompositeLit_Rbrace_getter 获取 CompositeLit.Rbrace 字段值
// Lua 用法: local value = obj.Rbrace
func lua_CompositeLit_Rbrace_getter(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	var Rbrace = lua.LNumber(obj.Rbrace)
	return Rbrace
}

// lua_CompositeLit_Rbrace_setter 设置 CompositeLit.Rbrace 字段值
// Lua 用法: obj.Rbrace = value
func lua_CompositeLit_Rbrace_setter(L *lua.LState, obj *ast.CompositeLit, index int) int {
	var Rbrace = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rbrace = Rbrace
	return 0
}

// lua_CompositeLit_Type_getter 获取 CompositeLit.Type 字段值
// Lua 用法: local value = obj.Type
func lua_CompositeLit_Type_getter(L *lua.LState, obj *ast.CompositeLit) lua.LValue {
	var Type = ExprToLuaValue(L, obj.Type)
	return Type
}

// lua_CompositeLit_Type_setter 设置 CompositeLit.Type 字段值
// Lua 用法: obj.Type = value
func lua_CompositeLit_Type_setter(L *lua.LState, obj *ast.CompositeLit, index int) int {
	var Type ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

func lua_CompositeLit_End(L *lua.LState) int {
	if obj := LuaValueToCompositeLit(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_CompositeLit_Pos(L *lua.LState) int {
	if obj := LuaValueToCompositeLit(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerCompositeLit 注册 CompositeLit 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCompositeLit(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.CompositeLit](L)
	L.SetField(mt, "__metatable", lua.LString("ast.CompositeLit"))
	getter := map[string]func(L *lua.LState, obj *ast.CompositeLit) lua.LValue{
		"Elts":       lua_CompositeLit_Elts_getter,
		"Incomplete": lua_CompositeLit_Incomplete_getter,
		"Lbrace":     lua_CompositeLit_Lbrace_getter,
		"Rbrace":     lua_CompositeLit_Rbrace_getter,
		"Type":       lua_CompositeLit_Type_getter,
		"End":        func(L *lua.LState, obj *ast.CompositeLit) lua.LValue { return L.NewFunction(lua_CompositeLit_End) },
		"Pos":        func(L *lua.LState, obj *ast.CompositeLit) lua.LValue { return L.NewFunction(lua_CompositeLit_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCompositeLit)))

	setter := map[string]func(L *lua.LState, obj *ast.CompositeLit, idx int) int{
		"Elts":       lua_CompositeLit_Elts_setter,
		"Incomplete": lua_CompositeLit_Incomplete_setter,
		"Lbrace":     lua_CompositeLit_Lbrace_setter,
		"Rbrace":     lua_CompositeLit_Rbrace_setter,
		"Type":       lua_CompositeLit_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCompositeLit)))

	// 注册构造方法
	creatorFunc := func() *ast.CompositeLit { return new(ast.CompositeLit) }
	convertFunc := CompositeLitToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CompositeLit"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.CompositeLit](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CompositeLit", tb)
}

// ============================================================
//
// # Decl - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Decl
// Lua 类型: Decl
// Metatable 名称: ast.Decl
// LuaValueToDecl 将 Lua 值转换为 Go ast.Decl 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Decl: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDecl(L *lua.LState, lv lua.LValue) ast.Decl {
	return converter.LuaValueToGoGeneric[ast.Decl](L, lv)
}

// DeclToLuaValue 将 Go ast.Decl 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DeclToLuaValue(L *lua.LState, obj ast.Decl) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Decl_End(L *lua.LState) int {
	if obj := LuaValueToDecl(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Decl_Pos(L *lua.LState) int {
	if obj := LuaValueToDecl(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerDecl 注册 Decl 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDecl(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Decl](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Decl"))
	getter := map[string]func(L *lua.LState, obj ast.Decl) lua.LValue{
		"End": func(L *lua.LState, obj ast.Decl) lua.LValue { return L.NewFunction(lua_Decl_End) },
		"Pos": func(L *lua.LState, obj ast.Decl) lua.LValue { return L.NewFunction(lua_Decl_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDecl)))

	setter := map[string]func(L *lua.LState, obj ast.Decl, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDecl)))

	// 注册构造方法
	creatorFunc := func() ast.Decl { return nil }
	convertFunc := DeclToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Decl"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Decl](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Decl", tb)
}

// ============================================================
//
// # DeclStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.DeclStmt
// Lua 类型: DeclStmt
// Metatable 名称: ast.DeclStmt
// LuaValueToDeclStmt 将 Lua 值转换为 Go *ast.DeclStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.DeclStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDeclStmt(L *lua.LState, lv lua.LValue) *ast.DeclStmt {
	return converter.LuaValueToGoGeneric[*ast.DeclStmt](L, lv)
}

// DeclStmtToLuaValue 将 Go *ast.DeclStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DeclStmtToLuaValue(L *lua.LState, obj *ast.DeclStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DeclStmt_Decl_getter 获取 DeclStmt.Decl 字段值
// Lua 用法: local value = obj.Decl
func lua_DeclStmt_Decl_getter(L *lua.LState, obj *ast.DeclStmt) lua.LValue {
	var Decl = DeclToLuaValue(L, obj.Decl)
	return Decl
}

// lua_DeclStmt_Decl_setter 设置 DeclStmt.Decl 字段值
// Lua 用法: obj.Decl = value
func lua_DeclStmt_Decl_setter(L *lua.LState, obj *ast.DeclStmt, index int) int {
	var Decl ast.Decl
	if value := LuaValueToDecl(L, L.Get(index)); value != nil {
		Decl = value
	}
	obj.Decl = Decl
	return 0
}

func lua_DeclStmt_End(L *lua.LState) int {
	if obj := LuaValueToDeclStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_DeclStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToDeclStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerDeclStmt 注册 DeclStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDeclStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.DeclStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.DeclStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.DeclStmt) lua.LValue{
		"Decl": lua_DeclStmt_Decl_getter,
		"End":  func(L *lua.LState, obj *ast.DeclStmt) lua.LValue { return L.NewFunction(lua_DeclStmt_End) },
		"Pos":  func(L *lua.LState, obj *ast.DeclStmt) lua.LValue { return L.NewFunction(lua_DeclStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDeclStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.DeclStmt, idx int) int{
		"Decl": lua_DeclStmt_Decl_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDeclStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.DeclStmt { return new(ast.DeclStmt) }
	convertFunc := DeclStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DeclStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.DeclStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DeclStmt", tb)
}

// ============================================================
//
// # DeferStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.DeferStmt
// Lua 类型: DeferStmt
// Metatable 名称: ast.DeferStmt
// LuaValueToDeferStmt 将 Lua 值转换为 Go *ast.DeferStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.DeferStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDeferStmt(L *lua.LState, lv lua.LValue) *ast.DeferStmt {
	return converter.LuaValueToGoGeneric[*ast.DeferStmt](L, lv)
}

// DeferStmtToLuaValue 将 Go *ast.DeferStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DeferStmtToLuaValue(L *lua.LState, obj *ast.DeferStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DeferStmt_Call_getter 获取 DeferStmt.Call 字段值
// Lua 用法: local value = obj.Call
func lua_DeferStmt_Call_getter(L *lua.LState, obj *ast.DeferStmt) lua.LValue {
	var Call = CallExprToLuaValue(L, obj.Call)
	return Call
}

// lua_DeferStmt_Call_setter 设置 DeferStmt.Call 字段值
// Lua 用法: obj.Call = value
func lua_DeferStmt_Call_setter(L *lua.LState, obj *ast.DeferStmt, index int) int {
	var Call *ast.CallExpr
	if value := LuaValueToCallExpr(L, L.Get(index)); value != nil {
		Call = value
	}
	obj.Call = Call
	return 0
}

// lua_DeferStmt_Defer_getter 获取 DeferStmt.Defer 字段值
// Lua 用法: local value = obj.Defer
func lua_DeferStmt_Defer_getter(L *lua.LState, obj *ast.DeferStmt) lua.LValue {
	var Defer = lua.LNumber(obj.Defer)
	return Defer
}

// lua_DeferStmt_Defer_setter 设置 DeferStmt.Defer 字段值
// Lua 用法: obj.Defer = value
func lua_DeferStmt_Defer_setter(L *lua.LState, obj *ast.DeferStmt, index int) int {
	var Defer = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Defer = Defer
	return 0
}

func lua_DeferStmt_End(L *lua.LState) int {
	if obj := LuaValueToDeferStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_DeferStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToDeferStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerDeferStmt 注册 DeferStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDeferStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.DeferStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.DeferStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.DeferStmt) lua.LValue{
		"Call":  lua_DeferStmt_Call_getter,
		"Defer": lua_DeferStmt_Defer_getter,
		"End":   func(L *lua.LState, obj *ast.DeferStmt) lua.LValue { return L.NewFunction(lua_DeferStmt_End) },
		"Pos":   func(L *lua.LState, obj *ast.DeferStmt) lua.LValue { return L.NewFunction(lua_DeferStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDeferStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.DeferStmt, idx int) int{
		"Call":  lua_DeferStmt_Call_setter,
		"Defer": lua_DeferStmt_Defer_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDeferStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.DeferStmt { return new(ast.DeferStmt) }
	convertFunc := DeferStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DeferStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.DeferStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DeferStmt", tb)
}

// ============================================================
//
// # Ellipsis - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Ellipsis
// Lua 类型: Ellipsis
// Metatable 名称: ast.Ellipsis
// LuaValueToEllipsis 将 Lua 值转换为 Go *ast.Ellipsis 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Ellipsis: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToEllipsis(L *lua.LState, lv lua.LValue) *ast.Ellipsis {
	return converter.LuaValueToGoGeneric[*ast.Ellipsis](L, lv)
}

// EllipsisToLuaValue 将 Go *ast.Ellipsis 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func EllipsisToLuaValue(L *lua.LState, obj *ast.Ellipsis) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Ellipsis_Ellipsis_getter 获取 Ellipsis.Ellipsis 字段值
// Lua 用法: local value = obj.Ellipsis
func lua_Ellipsis_Ellipsis_getter(L *lua.LState, obj *ast.Ellipsis) lua.LValue {
	var Ellipsis = lua.LNumber(obj.Ellipsis)
	return Ellipsis
}

// lua_Ellipsis_Ellipsis_setter 设置 Ellipsis.Ellipsis 字段值
// Lua 用法: obj.Ellipsis = value
func lua_Ellipsis_Ellipsis_setter(L *lua.LState, obj *ast.Ellipsis, index int) int {
	var Ellipsis = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Ellipsis = Ellipsis
	return 0
}

// lua_Ellipsis_Elt_getter 获取 Ellipsis.Elt 字段值
// Lua 用法: local value = obj.Elt
func lua_Ellipsis_Elt_getter(L *lua.LState, obj *ast.Ellipsis) lua.LValue {
	var Elt = ExprToLuaValue(L, obj.Elt)
	return Elt
}

// lua_Ellipsis_Elt_setter 设置 Ellipsis.Elt 字段值
// Lua 用法: obj.Elt = value
func lua_Ellipsis_Elt_setter(L *lua.LState, obj *ast.Ellipsis, index int) int {
	var Elt ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Elt = value
	}
	obj.Elt = Elt
	return 0
}

func lua_Ellipsis_End(L *lua.LState) int {
	if obj := LuaValueToEllipsis(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Ellipsis_Pos(L *lua.LState) int {
	if obj := LuaValueToEllipsis(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerEllipsis 注册 Ellipsis 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerEllipsis(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Ellipsis](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Ellipsis"))
	getter := map[string]func(L *lua.LState, obj *ast.Ellipsis) lua.LValue{
		"Ellipsis": lua_Ellipsis_Ellipsis_getter,
		"Elt":      lua_Ellipsis_Elt_getter,
		"End":      func(L *lua.LState, obj *ast.Ellipsis) lua.LValue { return L.NewFunction(lua_Ellipsis_End) },
		"Pos":      func(L *lua.LState, obj *ast.Ellipsis) lua.LValue { return L.NewFunction(lua_Ellipsis_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToEllipsis)))

	setter := map[string]func(L *lua.LState, obj *ast.Ellipsis, idx int) int{
		"Ellipsis": lua_Ellipsis_Ellipsis_setter,
		"Elt":      lua_Ellipsis_Elt_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToEllipsis)))

	// 注册构造方法
	creatorFunc := func() *ast.Ellipsis { return new(ast.Ellipsis) }
	convertFunc := EllipsisToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Ellipsis"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Ellipsis](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Ellipsis", tb)
}

// ============================================================
//
// # EmptyStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.EmptyStmt
// Lua 类型: EmptyStmt
// Metatable 名称: ast.EmptyStmt
// LuaValueToEmptyStmt 将 Lua 值转换为 Go *ast.EmptyStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.EmptyStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToEmptyStmt(L *lua.LState, lv lua.LValue) *ast.EmptyStmt {
	return converter.LuaValueToGoGeneric[*ast.EmptyStmt](L, lv)
}

// EmptyStmtToLuaValue 将 Go *ast.EmptyStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func EmptyStmtToLuaValue(L *lua.LState, obj *ast.EmptyStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_EmptyStmt_Implicit_getter 获取 EmptyStmt.Implicit 字段值
// Lua 用法: local value = obj.Implicit
func lua_EmptyStmt_Implicit_getter(L *lua.LState, obj *ast.EmptyStmt) lua.LValue {
	var Implicit = lua.LBool(obj.Implicit)
	return Implicit
}

// lua_EmptyStmt_Implicit_setter 设置 EmptyStmt.Implicit 字段值
// Lua 用法: obj.Implicit = value
func lua_EmptyStmt_Implicit_setter(L *lua.LState, obj *ast.EmptyStmt, index int) int {
	var Implicit = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Implicit = Implicit
	return 0
}

// lua_EmptyStmt_Semicolon_getter 获取 EmptyStmt.Semicolon 字段值
// Lua 用法: local value = obj.Semicolon
func lua_EmptyStmt_Semicolon_getter(L *lua.LState, obj *ast.EmptyStmt) lua.LValue {
	var Semicolon = lua.LNumber(obj.Semicolon)
	return Semicolon
}

// lua_EmptyStmt_Semicolon_setter 设置 EmptyStmt.Semicolon 字段值
// Lua 用法: obj.Semicolon = value
func lua_EmptyStmt_Semicolon_setter(L *lua.LState, obj *ast.EmptyStmt, index int) int {
	var Semicolon = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Semicolon = Semicolon
	return 0
}

func lua_EmptyStmt_End(L *lua.LState) int {
	if obj := LuaValueToEmptyStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_EmptyStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToEmptyStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerEmptyStmt 注册 EmptyStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerEmptyStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.EmptyStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.EmptyStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.EmptyStmt) lua.LValue{
		"Implicit":  lua_EmptyStmt_Implicit_getter,
		"Semicolon": lua_EmptyStmt_Semicolon_getter,
		"End":       func(L *lua.LState, obj *ast.EmptyStmt) lua.LValue { return L.NewFunction(lua_EmptyStmt_End) },
		"Pos":       func(L *lua.LState, obj *ast.EmptyStmt) lua.LValue { return L.NewFunction(lua_EmptyStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToEmptyStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.EmptyStmt, idx int) int{
		"Implicit":  lua_EmptyStmt_Implicit_setter,
		"Semicolon": lua_EmptyStmt_Semicolon_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToEmptyStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.EmptyStmt { return new(ast.EmptyStmt) }
	convertFunc := EmptyStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("EmptyStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.EmptyStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("EmptyStmt", tb)
}

// ============================================================
//
// # Expr - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Expr
// Lua 类型: Expr
// Metatable 名称: ast.Expr
// LuaValueToExpr 将 Lua 值转换为 Go ast.Expr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Expr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToExpr(L *lua.LState, lv lua.LValue) ast.Expr {
	return converter.LuaValueToGoGeneric[ast.Expr](L, lv)
}

// ExprToLuaValue 将 Go ast.Expr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ExprToLuaValue(L *lua.LState, obj ast.Expr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Expr_End(L *lua.LState) int {
	if obj := LuaValueToExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Expr_Pos(L *lua.LState) int {
	if obj := LuaValueToExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerExpr 注册 Expr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Expr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Expr"))
	getter := map[string]func(L *lua.LState, obj ast.Expr) lua.LValue{
		"End": func(L *lua.LState, obj ast.Expr) lua.LValue { return L.NewFunction(lua_Expr_End) },
		"Pos": func(L *lua.LState, obj ast.Expr) lua.LValue { return L.NewFunction(lua_Expr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToExpr)))

	setter := map[string]func(L *lua.LState, obj ast.Expr, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToExpr)))

	// 注册构造方法
	creatorFunc := func() ast.Expr { return nil }
	convertFunc := ExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Expr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Expr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Expr", tb)
}

// ============================================================
//
// # ExprStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ExprStmt
// Lua 类型: ExprStmt
// Metatable 名称: ast.ExprStmt
// LuaValueToExprStmt 将 Lua 值转换为 Go *ast.ExprStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ExprStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToExprStmt(L *lua.LState, lv lua.LValue) *ast.ExprStmt {
	return converter.LuaValueToGoGeneric[*ast.ExprStmt](L, lv)
}

// ExprStmtToLuaValue 将 Go *ast.ExprStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ExprStmtToLuaValue(L *lua.LState, obj *ast.ExprStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ExprStmt_X_getter 获取 ExprStmt.X 字段值
// Lua 用法: local value = obj.X
func lua_ExprStmt_X_getter(L *lua.LState, obj *ast.ExprStmt) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_ExprStmt_X_setter 设置 ExprStmt.X 字段值
// Lua 用法: obj.X = value
func lua_ExprStmt_X_setter(L *lua.LState, obj *ast.ExprStmt, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_ExprStmt_End(L *lua.LState) int {
	if obj := LuaValueToExprStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ExprStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToExprStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerExprStmt 注册 ExprStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerExprStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ExprStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ExprStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.ExprStmt) lua.LValue{
		"X":   lua_ExprStmt_X_getter,
		"End": func(L *lua.LState, obj *ast.ExprStmt) lua.LValue { return L.NewFunction(lua_ExprStmt_End) },
		"Pos": func(L *lua.LState, obj *ast.ExprStmt) lua.LValue { return L.NewFunction(lua_ExprStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToExprStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.ExprStmt, idx int) int{
		"X": lua_ExprStmt_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToExprStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.ExprStmt { return new(ast.ExprStmt) }
	convertFunc := ExprStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ExprStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ExprStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ExprStmt", tb)
}

// ============================================================
//
// # Field - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Field
// Lua 类型: Field
// Metatable 名称: ast.Field
// LuaValueToField 将 Lua 值转换为 Go *ast.Field 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Field: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToField(L *lua.LState, lv lua.LValue) *ast.Field {
	return converter.LuaValueToGoGeneric[*ast.Field](L, lv)
}

// FieldToLuaValue 将 Go *ast.Field 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FieldToLuaValue(L *lua.LState, obj *ast.Field) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Field_Comment_getter 获取 Field.Comment 字段值
// Lua 用法: local value = obj.Comment
func lua_Field_Comment_getter(L *lua.LState, obj *ast.Field) lua.LValue {
	var Comment = CommentGroupToLuaValue(L, obj.Comment)
	return Comment
}

// lua_Field_Comment_setter 设置 Field.Comment 字段值
// Lua 用法: obj.Comment = value
func lua_Field_Comment_setter(L *lua.LState, obj *ast.Field, index int) int {
	var Comment *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Comment = value
	}
	obj.Comment = Comment
	return 0
}

// lua_Field_Doc_getter 获取 Field.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_Field_Doc_getter(L *lua.LState, obj *ast.Field) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_Field_Doc_setter 设置 Field.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_Field_Doc_setter(L *lua.LState, obj *ast.Field, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_Field_Names_getter 获取 Field.Names 字段值
// Lua 用法: local value = obj.Names
func lua_Field_Names_getter(L *lua.LState, obj *ast.Field) lua.LValue {
	var Names = L.NewTable()
	if len(obj.Names) > 0 {
		for _, gv := range obj.Names {
			var Names_item = IdentToLuaValue(L, gv)
			Names.Append(Names_item)
		}
	}
	return Names
}

// lua_Field_Names_setter 设置 Field.Names 字段值
// Lua 用法: obj.Names = value
func lua_Field_Names_setter(L *lua.LState, obj *ast.Field, index int) int {
	var Names = []*ast.Ident{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.Ident
			if value := LuaValueToIdent(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Names = append(Names, gv)
		}
	}
	obj.Names = Names
	return 0
}

// lua_Field_Tag_getter 获取 Field.Tag 字段值
// Lua 用法: local value = obj.Tag
func lua_Field_Tag_getter(L *lua.LState, obj *ast.Field) lua.LValue {
	var Tag = BasicLitToLuaValue(L, obj.Tag)
	return Tag
}

// lua_Field_Tag_setter 设置 Field.Tag 字段值
// Lua 用法: obj.Tag = value
func lua_Field_Tag_setter(L *lua.LState, obj *ast.Field, index int) int {
	var Tag *ast.BasicLit
	if value := LuaValueToBasicLit(L, L.Get(index)); value != nil {
		Tag = value
	}
	obj.Tag = Tag
	return 0
}

// lua_Field_Type_getter 获取 Field.Type 字段值
// Lua 用法: local value = obj.Type
func lua_Field_Type_getter(L *lua.LState, obj *ast.Field) lua.LValue {
	var Type = ExprToLuaValue(L, obj.Type)
	return Type
}

// lua_Field_Type_setter 设置 Field.Type 字段值
// Lua 用法: obj.Type = value
func lua_Field_Type_setter(L *lua.LState, obj *ast.Field, index int) int {
	var Type ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

func lua_Field_End(L *lua.LState) int {
	if obj := LuaValueToField(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Field_Pos(L *lua.LState) int {
	if obj := LuaValueToField(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerField 注册 Field 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerField(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Field](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Field"))
	getter := map[string]func(L *lua.LState, obj *ast.Field) lua.LValue{
		"Comment": lua_Field_Comment_getter,
		"Doc":     lua_Field_Doc_getter,
		"Names":   lua_Field_Names_getter,
		"Tag":     lua_Field_Tag_getter,
		"Type":    lua_Field_Type_getter,
		"End":     func(L *lua.LState, obj *ast.Field) lua.LValue { return L.NewFunction(lua_Field_End) },
		"Pos":     func(L *lua.LState, obj *ast.Field) lua.LValue { return L.NewFunction(lua_Field_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToField)))

	setter := map[string]func(L *lua.LState, obj *ast.Field, idx int) int{
		"Comment": lua_Field_Comment_setter,
		"Doc":     lua_Field_Doc_setter,
		"Names":   lua_Field_Names_setter,
		"Tag":     lua_Field_Tag_setter,
		"Type":    lua_Field_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToField)))

	// 注册构造方法
	creatorFunc := func() *ast.Field { return new(ast.Field) }
	convertFunc := FieldToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Field"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Field](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Field", tb)
}

// ============================================================
//
// # FieldList - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.FieldList
// Lua 类型: FieldList
// Metatable 名称: ast.FieldList
// LuaValueToFieldList 将 Lua 值转换为 Go *ast.FieldList 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.FieldList: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFieldList(L *lua.LState, lv lua.LValue) *ast.FieldList {
	return converter.LuaValueToGoGeneric[*ast.FieldList](L, lv)
}

// FieldListToLuaValue 将 Go *ast.FieldList 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FieldListToLuaValue(L *lua.LState, obj *ast.FieldList) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_FieldList_Closing_getter 获取 FieldList.Closing 字段值
// Lua 用法: local value = obj.Closing
func lua_FieldList_Closing_getter(L *lua.LState, obj *ast.FieldList) lua.LValue {
	var Closing = lua.LNumber(obj.Closing)
	return Closing
}

// lua_FieldList_Closing_setter 设置 FieldList.Closing 字段值
// Lua 用法: obj.Closing = value
func lua_FieldList_Closing_setter(L *lua.LState, obj *ast.FieldList, index int) int {
	var Closing = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Closing = Closing
	return 0
}

// lua_FieldList_List_getter 获取 FieldList.List 字段值
// Lua 用法: local value = obj.List
func lua_FieldList_List_getter(L *lua.LState, obj *ast.FieldList) lua.LValue {
	var List = L.NewTable()
	if len(obj.List) > 0 {
		for _, gv := range obj.List {
			var List_item = FieldToLuaValue(L, gv)
			List.Append(List_item)
		}
	}
	return List
}

// lua_FieldList_List_setter 设置 FieldList.List 字段值
// Lua 用法: obj.List = value
func lua_FieldList_List_setter(L *lua.LState, obj *ast.FieldList, index int) int {
	var List = []*ast.Field{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.Field
			if value := LuaValueToField(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			List = append(List, gv)
		}
	}
	obj.List = List
	return 0
}

// lua_FieldList_Opening_getter 获取 FieldList.Opening 字段值
// Lua 用法: local value = obj.Opening
func lua_FieldList_Opening_getter(L *lua.LState, obj *ast.FieldList) lua.LValue {
	var Opening = lua.LNumber(obj.Opening)
	return Opening
}

// lua_FieldList_Opening_setter 设置 FieldList.Opening 字段值
// Lua 用法: obj.Opening = value
func lua_FieldList_Opening_setter(L *lua.LState, obj *ast.FieldList, index int) int {
	var Opening = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Opening = Opening
	return 0
}

func lua_FieldList_End(L *lua.LState) int {
	if obj := LuaValueToFieldList(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_FieldList_NumFields(L *lua.LState) int {
	if obj := LuaValueToFieldList(L, L.Get(1)); obj != nil {

		result1 := obj.NumFields()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumFields'")
	return 0
}

func lua_FieldList_Pos(L *lua.LState) int {
	if obj := LuaValueToFieldList(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerFieldList 注册 FieldList 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFieldList(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.FieldList](L)
	L.SetField(mt, "__metatable", lua.LString("ast.FieldList"))
	getter := map[string]func(L *lua.LState, obj *ast.FieldList) lua.LValue{
		"Closing":   lua_FieldList_Closing_getter,
		"List":      lua_FieldList_List_getter,
		"Opening":   lua_FieldList_Opening_getter,
		"End":       func(L *lua.LState, obj *ast.FieldList) lua.LValue { return L.NewFunction(lua_FieldList_End) },
		"NumFields": func(L *lua.LState, obj *ast.FieldList) lua.LValue { return L.NewFunction(lua_FieldList_NumFields) },
		"Pos":       func(L *lua.LState, obj *ast.FieldList) lua.LValue { return L.NewFunction(lua_FieldList_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFieldList)))

	setter := map[string]func(L *lua.LState, obj *ast.FieldList, idx int) int{
		"Closing": lua_FieldList_Closing_setter,
		"List":    lua_FieldList_List_setter,
		"Opening": lua_FieldList_Opening_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFieldList)))

	// 注册构造方法
	creatorFunc := func() *ast.FieldList { return new(ast.FieldList) }
	convertFunc := FieldListToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FieldList"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.FieldList](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FieldList", tb)
}

// ============================================================
//
// # File - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.File
// Lua 类型: File
// Metatable 名称: ast.File
// LuaValueToFile 将 Lua 值转换为 Go *ast.File 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.File: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFile(L *lua.LState, lv lua.LValue) *ast.File {
	return converter.LuaValueToGoGeneric[*ast.File](L, lv)
}

// FileToLuaValue 将 Go *ast.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj *ast.File) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_File_Comments_getter 获取 File.Comments 字段值
// Lua 用法: local value = obj.Comments
func lua_File_Comments_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Comments = L.NewTable()
	if len(obj.Comments) > 0 {
		for _, gv := range obj.Comments {
			var Comments_item = CommentGroupToLuaValue(L, gv)
			Comments.Append(Comments_item)
		}
	}
	return Comments
}

// lua_File_Comments_setter 设置 File.Comments 字段值
// Lua 用法: obj.Comments = value
func lua_File_Comments_setter(L *lua.LState, obj *ast.File, index int) int {
	var Comments = []*ast.CommentGroup{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.CommentGroup
			if value := LuaValueToCommentGroup(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Comments = append(Comments, gv)
		}
	}
	obj.Comments = Comments
	return 0
}

// lua_File_Decls_getter 获取 File.Decls 字段值
// Lua 用法: local value = obj.Decls
func lua_File_Decls_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Decls = L.NewTable()
	if len(obj.Decls) > 0 {
		for _, gv := range obj.Decls {
			var Decls_item = DeclToLuaValue(L, gv)
			Decls.Append(Decls_item)
		}
	}
	return Decls
}

// lua_File_Decls_setter 设置 File.Decls 字段值
// Lua 用法: obj.Decls = value
func lua_File_Decls_setter(L *lua.LState, obj *ast.File, index int) int {
	var Decls = []ast.Decl{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Decl
			if value := LuaValueToDecl(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Decls = append(Decls, gv)
		}
	}
	obj.Decls = Decls
	return 0
}

// lua_File_Doc_getter 获取 File.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_File_Doc_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_File_Doc_setter 设置 File.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_File_Doc_setter(L *lua.LState, obj *ast.File, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_File_FileEnd_getter 获取 File.FileEnd 字段值
// Lua 用法: local value = obj.FileEnd
func lua_File_FileEnd_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var FileEnd = lua.LNumber(obj.FileEnd)
	return FileEnd
}

// lua_File_FileEnd_setter 设置 File.FileEnd 字段值
// Lua 用法: obj.FileEnd = value
func lua_File_FileEnd_setter(L *lua.LState, obj *ast.File, index int) int {
	var FileEnd = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.FileEnd = FileEnd
	return 0
}

// lua_File_FileStart_getter 获取 File.FileStart 字段值
// Lua 用法: local value = obj.FileStart
func lua_File_FileStart_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var FileStart = lua.LNumber(obj.FileStart)
	return FileStart
}

// lua_File_FileStart_setter 设置 File.FileStart 字段值
// Lua 用法: obj.FileStart = value
func lua_File_FileStart_setter(L *lua.LState, obj *ast.File, index int) int {
	var FileStart = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.FileStart = FileStart
	return 0
}

// lua_File_GoVersion_getter 获取 File.GoVersion 字段值
// Lua 用法: local value = obj.GoVersion
func lua_File_GoVersion_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var GoVersion = lua.LString(obj.GoVersion)
	return GoVersion
}

// lua_File_GoVersion_setter 设置 File.GoVersion 字段值
// Lua 用法: obj.GoVersion = value
func lua_File_GoVersion_setter(L *lua.LState, obj *ast.File, index int) int {
	var GoVersion = (string)(lua.LVAsString(L.Get(index)))
	obj.GoVersion = GoVersion
	return 0
}

// lua_File_Imports_getter 获取 File.Imports 字段值
// Lua 用法: local value = obj.Imports
func lua_File_Imports_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Imports = L.NewTable()
	if len(obj.Imports) > 0 {
		for _, gv := range obj.Imports {
			var Imports_item = ImportSpecToLuaValue(L, gv)
			Imports.Append(Imports_item)
		}
	}
	return Imports
}

// lua_File_Imports_setter 设置 File.Imports 字段值
// Lua 用法: obj.Imports = value
func lua_File_Imports_setter(L *lua.LState, obj *ast.File, index int) int {
	var Imports = []*ast.ImportSpec{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.ImportSpec
			if value := LuaValueToImportSpec(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Imports = append(Imports, gv)
		}
	}
	obj.Imports = Imports
	return 0
}

// lua_File_Name_getter 获取 File.Name 字段值
// Lua 用法: local value = obj.Name
func lua_File_Name_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Name = IdentToLuaValue(L, obj.Name)
	return Name
}

// lua_File_Name_setter 设置 File.Name 字段值
// Lua 用法: obj.Name = value
func lua_File_Name_setter(L *lua.LState, obj *ast.File, index int) int {
	var Name *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Name = value
	}
	obj.Name = Name
	return 0
}

// lua_File_Package_getter 获取 File.Package 字段值
// Lua 用法: local value = obj.Package
func lua_File_Package_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Package = lua.LNumber(obj.Package)
	return Package
}

// lua_File_Package_setter 设置 File.Package 字段值
// Lua 用法: obj.Package = value
func lua_File_Package_setter(L *lua.LState, obj *ast.File, index int) int {
	var Package = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Package = Package
	return 0
}

// lua_File_Scope_getter 获取 File.Scope 字段值
// Lua 用法: local value = obj.Scope
func lua_File_Scope_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Scope = ScopeToLuaValue(L, obj.Scope)
	return Scope
}

// lua_File_Scope_setter 设置 File.Scope 字段值
// Lua 用法: obj.Scope = value
func lua_File_Scope_setter(L *lua.LState, obj *ast.File, index int) int {
	var Scope *ast.Scope
	if value := LuaValueToScope(L, L.Get(index)); value != nil {
		Scope = value
	}
	obj.Scope = Scope
	return 0
}

// lua_File_Unresolved_getter 获取 File.Unresolved 字段值
// Lua 用法: local value = obj.Unresolved
func lua_File_Unresolved_getter(L *lua.LState, obj *ast.File) lua.LValue {
	var Unresolved = L.NewTable()
	if len(obj.Unresolved) > 0 {
		for _, gv := range obj.Unresolved {
			var Unresolved_item = IdentToLuaValue(L, gv)
			Unresolved.Append(Unresolved_item)
		}
	}
	return Unresolved
}

// lua_File_Unresolved_setter 设置 File.Unresolved 字段值
// Lua 用法: obj.Unresolved = value
func lua_File_Unresolved_setter(L *lua.LState, obj *ast.File, index int) int {
	var Unresolved = []*ast.Ident{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.Ident
			if value := LuaValueToIdent(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Unresolved = append(Unresolved, gv)
		}
	}
	obj.Unresolved = Unresolved
	return 0
}

func lua_File_End(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_File_Pos(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerFile 注册 File 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFile(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.File](L)
	L.SetField(mt, "__metatable", lua.LString("ast.File"))
	getter := map[string]func(L *lua.LState, obj *ast.File) lua.LValue{
		"Comments":   lua_File_Comments_getter,
		"Decls":      lua_File_Decls_getter,
		"Doc":        lua_File_Doc_getter,
		"FileEnd":    lua_File_FileEnd_getter,
		"FileStart":  lua_File_FileStart_getter,
		"GoVersion":  lua_File_GoVersion_getter,
		"Imports":    lua_File_Imports_getter,
		"Name":       lua_File_Name_getter,
		"Package":    lua_File_Package_getter,
		"Scope":      lua_File_Scope_getter,
		"Unresolved": lua_File_Unresolved_getter,
		"End":        func(L *lua.LState, obj *ast.File) lua.LValue { return L.NewFunction(lua_File_End) },
		"Pos":        func(L *lua.LState, obj *ast.File) lua.LValue { return L.NewFunction(lua_File_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFile)))

	setter := map[string]func(L *lua.LState, obj *ast.File, idx int) int{
		"Comments":   lua_File_Comments_setter,
		"Decls":      lua_File_Decls_setter,
		"Doc":        lua_File_Doc_setter,
		"FileEnd":    lua_File_FileEnd_setter,
		"FileStart":  lua_File_FileStart_setter,
		"GoVersion":  lua_File_GoVersion_setter,
		"Imports":    lua_File_Imports_setter,
		"Name":       lua_File_Name_setter,
		"Package":    lua_File_Package_setter,
		"Scope":      lua_File_Scope_setter,
		"Unresolved": lua_File_Unresolved_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFile)))

	// 注册构造方法
	creatorFunc := func() *ast.File { return new(ast.File) }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.File](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("File", tb)
}

// ============================================================
//
// # ForStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ForStmt
// Lua 类型: ForStmt
// Metatable 名称: ast.ForStmt
// LuaValueToForStmt 将 Lua 值转换为 Go *ast.ForStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ForStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToForStmt(L *lua.LState, lv lua.LValue) *ast.ForStmt {
	return converter.LuaValueToGoGeneric[*ast.ForStmt](L, lv)
}

// ForStmtToLuaValue 将 Go *ast.ForStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ForStmtToLuaValue(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ForStmt_Body_getter 获取 ForStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_ForStmt_Body_getter(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_ForStmt_Body_setter 设置 ForStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_ForStmt_Body_setter(L *lua.LState, obj *ast.ForStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_ForStmt_Cond_getter 获取 ForStmt.Cond 字段值
// Lua 用法: local value = obj.Cond
func lua_ForStmt_Cond_getter(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	var Cond = ExprToLuaValue(L, obj.Cond)
	return Cond
}

// lua_ForStmt_Cond_setter 设置 ForStmt.Cond 字段值
// Lua 用法: obj.Cond = value
func lua_ForStmt_Cond_setter(L *lua.LState, obj *ast.ForStmt, index int) int {
	var Cond ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Cond = value
	}
	obj.Cond = Cond
	return 0
}

// lua_ForStmt_For_getter 获取 ForStmt.For 字段值
// Lua 用法: local value = obj.For
func lua_ForStmt_For_getter(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	var For = lua.LNumber(obj.For)
	return For
}

// lua_ForStmt_For_setter 设置 ForStmt.For 字段值
// Lua 用法: obj.For = value
func lua_ForStmt_For_setter(L *lua.LState, obj *ast.ForStmt, index int) int {
	var For = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.For = For
	return 0
}

// lua_ForStmt_Init_getter 获取 ForStmt.Init 字段值
// Lua 用法: local value = obj.Init
func lua_ForStmt_Init_getter(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	var Init = StmtToLuaValue(L, obj.Init)
	return Init
}

// lua_ForStmt_Init_setter 设置 ForStmt.Init 字段值
// Lua 用法: obj.Init = value
func lua_ForStmt_Init_setter(L *lua.LState, obj *ast.ForStmt, index int) int {
	var Init ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Init = value
	}
	obj.Init = Init
	return 0
}

// lua_ForStmt_Post_getter 获取 ForStmt.Post 字段值
// Lua 用法: local value = obj.Post
func lua_ForStmt_Post_getter(L *lua.LState, obj *ast.ForStmt) lua.LValue {
	var Post = StmtToLuaValue(L, obj.Post)
	return Post
}

// lua_ForStmt_Post_setter 设置 ForStmt.Post 字段值
// Lua 用法: obj.Post = value
func lua_ForStmt_Post_setter(L *lua.LState, obj *ast.ForStmt, index int) int {
	var Post ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Post = value
	}
	obj.Post = Post
	return 0
}

func lua_ForStmt_End(L *lua.LState) int {
	if obj := LuaValueToForStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ForStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToForStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerForStmt 注册 ForStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerForStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ForStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ForStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.ForStmt) lua.LValue{
		"Body": lua_ForStmt_Body_getter,
		"Cond": lua_ForStmt_Cond_getter,
		"For":  lua_ForStmt_For_getter,
		"Init": lua_ForStmt_Init_getter,
		"Post": lua_ForStmt_Post_getter,
		"End":  func(L *lua.LState, obj *ast.ForStmt) lua.LValue { return L.NewFunction(lua_ForStmt_End) },
		"Pos":  func(L *lua.LState, obj *ast.ForStmt) lua.LValue { return L.NewFunction(lua_ForStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToForStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.ForStmt, idx int) int{
		"Body": lua_ForStmt_Body_setter,
		"Cond": lua_ForStmt_Cond_setter,
		"For":  lua_ForStmt_For_setter,
		"Init": lua_ForStmt_Init_setter,
		"Post": lua_ForStmt_Post_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToForStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.ForStmt { return new(ast.ForStmt) }
	convertFunc := ForStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ForStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ForStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ForStmt", tb)
}

// ============================================================
//
// # FuncDecl - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.FuncDecl
// Lua 类型: FuncDecl
// Metatable 名称: ast.FuncDecl
// LuaValueToFuncDecl 将 Lua 值转换为 Go *ast.FuncDecl 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.FuncDecl: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFuncDecl(L *lua.LState, lv lua.LValue) *ast.FuncDecl {
	return converter.LuaValueToGoGeneric[*ast.FuncDecl](L, lv)
}

// FuncDeclToLuaValue 将 Go *ast.FuncDecl 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncDeclToLuaValue(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_FuncDecl_Body_getter 获取 FuncDecl.Body 字段值
// Lua 用法: local value = obj.Body
func lua_FuncDecl_Body_getter(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_FuncDecl_Body_setter 设置 FuncDecl.Body 字段值
// Lua 用法: obj.Body = value
func lua_FuncDecl_Body_setter(L *lua.LState, obj *ast.FuncDecl, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_FuncDecl_Doc_getter 获取 FuncDecl.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_FuncDecl_Doc_getter(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_FuncDecl_Doc_setter 设置 FuncDecl.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_FuncDecl_Doc_setter(L *lua.LState, obj *ast.FuncDecl, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_FuncDecl_Name_getter 获取 FuncDecl.Name 字段值
// Lua 用法: local value = obj.Name
func lua_FuncDecl_Name_getter(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	var Name = IdentToLuaValue(L, obj.Name)
	return Name
}

// lua_FuncDecl_Name_setter 设置 FuncDecl.Name 字段值
// Lua 用法: obj.Name = value
func lua_FuncDecl_Name_setter(L *lua.LState, obj *ast.FuncDecl, index int) int {
	var Name *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Name = value
	}
	obj.Name = Name
	return 0
}

// lua_FuncDecl_Recv_getter 获取 FuncDecl.Recv 字段值
// Lua 用法: local value = obj.Recv
func lua_FuncDecl_Recv_getter(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	var Recv = FieldListToLuaValue(L, obj.Recv)
	return Recv
}

// lua_FuncDecl_Recv_setter 设置 FuncDecl.Recv 字段值
// Lua 用法: obj.Recv = value
func lua_FuncDecl_Recv_setter(L *lua.LState, obj *ast.FuncDecl, index int) int {
	var Recv *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		Recv = value
	}
	obj.Recv = Recv
	return 0
}

// lua_FuncDecl_Type_getter 获取 FuncDecl.Type 字段值
// Lua 用法: local value = obj.Type
func lua_FuncDecl_Type_getter(L *lua.LState, obj *ast.FuncDecl) lua.LValue {
	var Type = FuncTypeToLuaValue(L, obj.Type)
	return Type
}

// lua_FuncDecl_Type_setter 设置 FuncDecl.Type 字段值
// Lua 用法: obj.Type = value
func lua_FuncDecl_Type_setter(L *lua.LState, obj *ast.FuncDecl, index int) int {
	var Type *ast.FuncType
	if value := LuaValueToFuncType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

func lua_FuncDecl_End(L *lua.LState) int {
	if obj := LuaValueToFuncDecl(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_FuncDecl_Pos(L *lua.LState) int {
	if obj := LuaValueToFuncDecl(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerFuncDecl 注册 FuncDecl 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFuncDecl(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.FuncDecl](L)
	L.SetField(mt, "__metatable", lua.LString("ast.FuncDecl"))
	getter := map[string]func(L *lua.LState, obj *ast.FuncDecl) lua.LValue{
		"Body": lua_FuncDecl_Body_getter,
		"Doc":  lua_FuncDecl_Doc_getter,
		"Name": lua_FuncDecl_Name_getter,
		"Recv": lua_FuncDecl_Recv_getter,
		"Type": lua_FuncDecl_Type_getter,
		"End":  func(L *lua.LState, obj *ast.FuncDecl) lua.LValue { return L.NewFunction(lua_FuncDecl_End) },
		"Pos":  func(L *lua.LState, obj *ast.FuncDecl) lua.LValue { return L.NewFunction(lua_FuncDecl_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFuncDecl)))

	setter := map[string]func(L *lua.LState, obj *ast.FuncDecl, idx int) int{
		"Body": lua_FuncDecl_Body_setter,
		"Doc":  lua_FuncDecl_Doc_setter,
		"Name": lua_FuncDecl_Name_setter,
		"Recv": lua_FuncDecl_Recv_setter,
		"Type": lua_FuncDecl_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFuncDecl)))

	// 注册构造方法
	creatorFunc := func() *ast.FuncDecl { return new(ast.FuncDecl) }
	convertFunc := FuncDeclToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FuncDecl"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.FuncDecl](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FuncDecl", tb)
}

// ============================================================
//
// # FuncLit - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.FuncLit
// Lua 类型: FuncLit
// Metatable 名称: ast.FuncLit
// LuaValueToFuncLit 将 Lua 值转换为 Go *ast.FuncLit 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.FuncLit: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFuncLit(L *lua.LState, lv lua.LValue) *ast.FuncLit {
	return converter.LuaValueToGoGeneric[*ast.FuncLit](L, lv)
}

// FuncLitToLuaValue 将 Go *ast.FuncLit 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncLitToLuaValue(L *lua.LState, obj *ast.FuncLit) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_FuncLit_Body_getter 获取 FuncLit.Body 字段值
// Lua 用法: local value = obj.Body
func lua_FuncLit_Body_getter(L *lua.LState, obj *ast.FuncLit) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_FuncLit_Body_setter 设置 FuncLit.Body 字段值
// Lua 用法: obj.Body = value
func lua_FuncLit_Body_setter(L *lua.LState, obj *ast.FuncLit, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_FuncLit_Type_getter 获取 FuncLit.Type 字段值
// Lua 用法: local value = obj.Type
func lua_FuncLit_Type_getter(L *lua.LState, obj *ast.FuncLit) lua.LValue {
	var Type = FuncTypeToLuaValue(L, obj.Type)
	return Type
}

// lua_FuncLit_Type_setter 设置 FuncLit.Type 字段值
// Lua 用法: obj.Type = value
func lua_FuncLit_Type_setter(L *lua.LState, obj *ast.FuncLit, index int) int {
	var Type *ast.FuncType
	if value := LuaValueToFuncType(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

func lua_FuncLit_End(L *lua.LState) int {
	if obj := LuaValueToFuncLit(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_FuncLit_Pos(L *lua.LState) int {
	if obj := LuaValueToFuncLit(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerFuncLit 注册 FuncLit 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFuncLit(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.FuncLit](L)
	L.SetField(mt, "__metatable", lua.LString("ast.FuncLit"))
	getter := map[string]func(L *lua.LState, obj *ast.FuncLit) lua.LValue{
		"Body": lua_FuncLit_Body_getter,
		"Type": lua_FuncLit_Type_getter,
		"End":  func(L *lua.LState, obj *ast.FuncLit) lua.LValue { return L.NewFunction(lua_FuncLit_End) },
		"Pos":  func(L *lua.LState, obj *ast.FuncLit) lua.LValue { return L.NewFunction(lua_FuncLit_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFuncLit)))

	setter := map[string]func(L *lua.LState, obj *ast.FuncLit, idx int) int{
		"Body": lua_FuncLit_Body_setter,
		"Type": lua_FuncLit_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFuncLit)))

	// 注册构造方法
	creatorFunc := func() *ast.FuncLit { return new(ast.FuncLit) }
	convertFunc := FuncLitToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FuncLit"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.FuncLit](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FuncLit", tb)
}

// ============================================================
//
// # FuncType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.FuncType
// Lua 类型: FuncType
// Metatable 名称: ast.FuncType
// LuaValueToFuncType 将 Lua 值转换为 Go *ast.FuncType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.FuncType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFuncType(L *lua.LState, lv lua.LValue) *ast.FuncType {
	return converter.LuaValueToGoGeneric[*ast.FuncType](L, lv)
}

// FuncTypeToLuaValue 将 Go *ast.FuncType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncTypeToLuaValue(L *lua.LState, obj *ast.FuncType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_FuncType_Func_getter 获取 FuncType.Func 字段值
// Lua 用法: local value = obj.Func
func lua_FuncType_Func_getter(L *lua.LState, obj *ast.FuncType) lua.LValue {
	var Func = lua.LNumber(obj.Func)
	return Func
}

// lua_FuncType_Func_setter 设置 FuncType.Func 字段值
// Lua 用法: obj.Func = value
func lua_FuncType_Func_setter(L *lua.LState, obj *ast.FuncType, index int) int {
	var Func = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Func = Func
	return 0
}

// lua_FuncType_Params_getter 获取 FuncType.Params 字段值
// Lua 用法: local value = obj.Params
func lua_FuncType_Params_getter(L *lua.LState, obj *ast.FuncType) lua.LValue {
	var Params = FieldListToLuaValue(L, obj.Params)
	return Params
}

// lua_FuncType_Params_setter 设置 FuncType.Params 字段值
// Lua 用法: obj.Params = value
func lua_FuncType_Params_setter(L *lua.LState, obj *ast.FuncType, index int) int {
	var Params *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		Params = value
	}
	obj.Params = Params
	return 0
}

// lua_FuncType_Results_getter 获取 FuncType.Results 字段值
// Lua 用法: local value = obj.Results
func lua_FuncType_Results_getter(L *lua.LState, obj *ast.FuncType) lua.LValue {
	var Results = FieldListToLuaValue(L, obj.Results)
	return Results
}

// lua_FuncType_Results_setter 设置 FuncType.Results 字段值
// Lua 用法: obj.Results = value
func lua_FuncType_Results_setter(L *lua.LState, obj *ast.FuncType, index int) int {
	var Results *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		Results = value
	}
	obj.Results = Results
	return 0
}

// lua_FuncType_TypeParams_getter 获取 FuncType.TypeParams 字段值
// Lua 用法: local value = obj.TypeParams
func lua_FuncType_TypeParams_getter(L *lua.LState, obj *ast.FuncType) lua.LValue {
	var TypeParams = FieldListToLuaValue(L, obj.TypeParams)
	return TypeParams
}

// lua_FuncType_TypeParams_setter 设置 FuncType.TypeParams 字段值
// Lua 用法: obj.TypeParams = value
func lua_FuncType_TypeParams_setter(L *lua.LState, obj *ast.FuncType, index int) int {
	var TypeParams *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		TypeParams = value
	}
	obj.TypeParams = TypeParams
	return 0
}

func lua_FuncType_End(L *lua.LState) int {
	if obj := LuaValueToFuncType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_FuncType_Pos(L *lua.LState) int {
	if obj := LuaValueToFuncType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerFuncType 注册 FuncType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFuncType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.FuncType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.FuncType"))
	getter := map[string]func(L *lua.LState, obj *ast.FuncType) lua.LValue{
		"Func":       lua_FuncType_Func_getter,
		"Params":     lua_FuncType_Params_getter,
		"Results":    lua_FuncType_Results_getter,
		"TypeParams": lua_FuncType_TypeParams_getter,
		"End":        func(L *lua.LState, obj *ast.FuncType) lua.LValue { return L.NewFunction(lua_FuncType_End) },
		"Pos":        func(L *lua.LState, obj *ast.FuncType) lua.LValue { return L.NewFunction(lua_FuncType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFuncType)))

	setter := map[string]func(L *lua.LState, obj *ast.FuncType, idx int) int{
		"Func":       lua_FuncType_Func_setter,
		"Params":     lua_FuncType_Params_setter,
		"Results":    lua_FuncType_Results_setter,
		"TypeParams": lua_FuncType_TypeParams_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFuncType)))

	// 注册构造方法
	creatorFunc := func() *ast.FuncType { return new(ast.FuncType) }
	convertFunc := FuncTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FuncType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.FuncType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FuncType", tb)
}

// ============================================================
//
// # GenDecl - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.GenDecl
// Lua 类型: GenDecl
// Metatable 名称: ast.GenDecl
// LuaValueToGenDecl 将 Lua 值转换为 Go *ast.GenDecl 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.GenDecl: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGenDecl(L *lua.LState, lv lua.LValue) *ast.GenDecl {
	return converter.LuaValueToGoGeneric[*ast.GenDecl](L, lv)
}

// GenDeclToLuaValue 将 Go *ast.GenDecl 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GenDeclToLuaValue(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_GenDecl_Doc_getter 获取 GenDecl.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_GenDecl_Doc_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_GenDecl_Doc_setter 设置 GenDecl.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_GenDecl_Doc_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_GenDecl_Lparen_getter 获取 GenDecl.Lparen 字段值
// Lua 用法: local value = obj.Lparen
func lua_GenDecl_Lparen_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var Lparen = lua.LNumber(obj.Lparen)
	return Lparen
}

// lua_GenDecl_Lparen_setter 设置 GenDecl.Lparen 字段值
// Lua 用法: obj.Lparen = value
func lua_GenDecl_Lparen_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var Lparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lparen = Lparen
	return 0
}

// lua_GenDecl_Rparen_getter 获取 GenDecl.Rparen 字段值
// Lua 用法: local value = obj.Rparen
func lua_GenDecl_Rparen_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var Rparen = lua.LNumber(obj.Rparen)
	return Rparen
}

// lua_GenDecl_Rparen_setter 设置 GenDecl.Rparen 字段值
// Lua 用法: obj.Rparen = value
func lua_GenDecl_Rparen_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var Rparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rparen = Rparen
	return 0
}

// lua_GenDecl_Specs_getter 获取 GenDecl.Specs 字段值
// Lua 用法: local value = obj.Specs
func lua_GenDecl_Specs_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var Specs = L.NewTable()
	if len(obj.Specs) > 0 {
		for _, gv := range obj.Specs {
			var Specs_item = SpecToLuaValue(L, gv)
			Specs.Append(Specs_item)
		}
	}
	return Specs
}

// lua_GenDecl_Specs_setter 设置 GenDecl.Specs 字段值
// Lua 用法: obj.Specs = value
func lua_GenDecl_Specs_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var Specs = []ast.Spec{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Spec
			if value := LuaValueToSpec(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Specs = append(Specs, gv)
		}
	}
	obj.Specs = Specs
	return 0
}

// lua_GenDecl_Tok_getter 获取 GenDecl.Tok 字段值
// Lua 用法: local value = obj.Tok
func lua_GenDecl_Tok_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var Tok = lua.LNumber(obj.Tok)
	return Tok
}

// lua_GenDecl_Tok_setter 设置 GenDecl.Tok 字段值
// Lua 用法: obj.Tok = value
func lua_GenDecl_Tok_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var Tok = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Tok = Tok
	return 0
}

// lua_GenDecl_TokPos_getter 获取 GenDecl.TokPos 字段值
// Lua 用法: local value = obj.TokPos
func lua_GenDecl_TokPos_getter(L *lua.LState, obj *ast.GenDecl) lua.LValue {
	var TokPos = lua.LNumber(obj.TokPos)
	return TokPos
}

// lua_GenDecl_TokPos_setter 设置 GenDecl.TokPos 字段值
// Lua 用法: obj.TokPos = value
func lua_GenDecl_TokPos_setter(L *lua.LState, obj *ast.GenDecl, index int) int {
	var TokPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.TokPos = TokPos
	return 0
}

func lua_GenDecl_End(L *lua.LState) int {
	if obj := LuaValueToGenDecl(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_GenDecl_Pos(L *lua.LState) int {
	if obj := LuaValueToGenDecl(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerGenDecl 注册 GenDecl 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGenDecl(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.GenDecl](L)
	L.SetField(mt, "__metatable", lua.LString("ast.GenDecl"))
	getter := map[string]func(L *lua.LState, obj *ast.GenDecl) lua.LValue{
		"Doc":    lua_GenDecl_Doc_getter,
		"Lparen": lua_GenDecl_Lparen_getter,
		"Rparen": lua_GenDecl_Rparen_getter,
		"Specs":  lua_GenDecl_Specs_getter,
		"Tok":    lua_GenDecl_Tok_getter,
		"TokPos": lua_GenDecl_TokPos_getter,
		"End":    func(L *lua.LState, obj *ast.GenDecl) lua.LValue { return L.NewFunction(lua_GenDecl_End) },
		"Pos":    func(L *lua.LState, obj *ast.GenDecl) lua.LValue { return L.NewFunction(lua_GenDecl_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToGenDecl)))

	setter := map[string]func(L *lua.LState, obj *ast.GenDecl, idx int) int{
		"Doc":    lua_GenDecl_Doc_setter,
		"Lparen": lua_GenDecl_Lparen_setter,
		"Rparen": lua_GenDecl_Rparen_setter,
		"Specs":  lua_GenDecl_Specs_setter,
		"Tok":    lua_GenDecl_Tok_setter,
		"TokPos": lua_GenDecl_TokPos_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToGenDecl)))

	// 注册构造方法
	creatorFunc := func() *ast.GenDecl { return new(ast.GenDecl) }
	convertFunc := GenDeclToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("GenDecl"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.GenDecl](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("GenDecl", tb)
}

// ============================================================
//
// # GoStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.GoStmt
// Lua 类型: GoStmt
// Metatable 名称: ast.GoStmt
// LuaValueToGoStmt 将 Lua 值转换为 Go *ast.GoStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.GoStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGoStmt(L *lua.LState, lv lua.LValue) *ast.GoStmt {
	return converter.LuaValueToGoGeneric[*ast.GoStmt](L, lv)
}

// GoStmtToLuaValue 将 Go *ast.GoStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GoStmtToLuaValue(L *lua.LState, obj *ast.GoStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_GoStmt_Call_getter 获取 GoStmt.Call 字段值
// Lua 用法: local value = obj.Call
func lua_GoStmt_Call_getter(L *lua.LState, obj *ast.GoStmt) lua.LValue {
	var Call = CallExprToLuaValue(L, obj.Call)
	return Call
}

// lua_GoStmt_Call_setter 设置 GoStmt.Call 字段值
// Lua 用法: obj.Call = value
func lua_GoStmt_Call_setter(L *lua.LState, obj *ast.GoStmt, index int) int {
	var Call *ast.CallExpr
	if value := LuaValueToCallExpr(L, L.Get(index)); value != nil {
		Call = value
	}
	obj.Call = Call
	return 0
}

// lua_GoStmt_Go_getter 获取 GoStmt.Go 字段值
// Lua 用法: local value = obj.Go
func lua_GoStmt_Go_getter(L *lua.LState, obj *ast.GoStmt) lua.LValue {
	var Go = lua.LNumber(obj.Go)
	return Go
}

// lua_GoStmt_Go_setter 设置 GoStmt.Go 字段值
// Lua 用法: obj.Go = value
func lua_GoStmt_Go_setter(L *lua.LState, obj *ast.GoStmt, index int) int {
	var Go = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Go = Go
	return 0
}

func lua_GoStmt_End(L *lua.LState) int {
	if obj := LuaValueToGoStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_GoStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToGoStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerGoStmt 注册 GoStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGoStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.GoStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.GoStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.GoStmt) lua.LValue{
		"Call": lua_GoStmt_Call_getter,
		"Go":   lua_GoStmt_Go_getter,
		"End":  func(L *lua.LState, obj *ast.GoStmt) lua.LValue { return L.NewFunction(lua_GoStmt_End) },
		"Pos":  func(L *lua.LState, obj *ast.GoStmt) lua.LValue { return L.NewFunction(lua_GoStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToGoStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.GoStmt, idx int) int{
		"Call": lua_GoStmt_Call_setter,
		"Go":   lua_GoStmt_Go_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToGoStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.GoStmt { return new(ast.GoStmt) }
	convertFunc := GoStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("GoStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.GoStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("GoStmt", tb)
}

// ============================================================
//
// # Ident - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Ident
// Lua 类型: Ident
// Metatable 名称: ast.Ident
// LuaValueToIdent 将 Lua 值转换为 Go *ast.Ident 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Ident: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIdent(L *lua.LState, lv lua.LValue) *ast.Ident {
	return converter.LuaValueToGoGeneric[*ast.Ident](L, lv)
}

// IdentToLuaValue 将 Go *ast.Ident 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IdentToLuaValue(L *lua.LState, obj *ast.Ident) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Ident_Name_getter 获取 Ident.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Ident_Name_getter(L *lua.LState, obj *ast.Ident) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Ident_Name_setter 设置 Ident.Name 字段值
// Lua 用法: obj.Name = value
func lua_Ident_Name_setter(L *lua.LState, obj *ast.Ident, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Ident_NamePos_getter 获取 Ident.NamePos 字段值
// Lua 用法: local value = obj.NamePos
func lua_Ident_NamePos_getter(L *lua.LState, obj *ast.Ident) lua.LValue {
	var NamePos = lua.LNumber(obj.NamePos)
	return NamePos
}

// lua_Ident_NamePos_setter 设置 Ident.NamePos 字段值
// Lua 用法: obj.NamePos = value
func lua_Ident_NamePos_setter(L *lua.LState, obj *ast.Ident, index int) int {
	var NamePos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.NamePos = NamePos
	return 0
}

// lua_Ident_Obj_getter 获取 Ident.Obj 字段值
// Lua 用法: local value = obj.Obj
func lua_Ident_Obj_getter(L *lua.LState, obj *ast.Ident) lua.LValue {
	var Obj = ObjectToLuaValue(L, obj.Obj)
	return Obj
}

// lua_Ident_Obj_setter 设置 Ident.Obj 字段值
// Lua 用法: obj.Obj = value
func lua_Ident_Obj_setter(L *lua.LState, obj *ast.Ident, index int) int {
	var Obj *ast.Object
	if value := LuaValueToObject(L, L.Get(index)); value != nil {
		Obj = value
	}
	obj.Obj = Obj
	return 0
}

func lua_Ident_End(L *lua.LState) int {
	if obj := LuaValueToIdent(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Ident_IsExported(L *lua.LState) int {
	if obj := LuaValueToIdent(L, L.Get(1)); obj != nil {

		result1 := obj.IsExported()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsExported'")
	return 0
}

func lua_Ident_Pos(L *lua.LState) int {
	if obj := LuaValueToIdent(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

func lua_Ident_String(L *lua.LState) int {
	if obj := LuaValueToIdent(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerIdent 注册 Ident 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIdent(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Ident](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Ident"))
	getter := map[string]func(L *lua.LState, obj *ast.Ident) lua.LValue{
		"Name":       lua_Ident_Name_getter,
		"NamePos":    lua_Ident_NamePos_getter,
		"Obj":        lua_Ident_Obj_getter,
		"End":        func(L *lua.LState, obj *ast.Ident) lua.LValue { return L.NewFunction(lua_Ident_End) },
		"IsExported": func(L *lua.LState, obj *ast.Ident) lua.LValue { return L.NewFunction(lua_Ident_IsExported) },
		"Pos":        func(L *lua.LState, obj *ast.Ident) lua.LValue { return L.NewFunction(lua_Ident_Pos) },
		"String":     func(L *lua.LState, obj *ast.Ident) lua.LValue { return L.NewFunction(lua_Ident_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIdent)))

	setter := map[string]func(L *lua.LState, obj *ast.Ident, idx int) int{
		"Name":    lua_Ident_Name_setter,
		"NamePos": lua_Ident_NamePos_setter,
		"Obj":     lua_Ident_Obj_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIdent)))

	// 注册构造方法
	creatorFunc := func() *ast.Ident { return new(ast.Ident) }
	convertFunc := IdentToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Ident"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Ident](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Ident", tb)
}

// ============================================================
//
// # IfStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.IfStmt
// Lua 类型: IfStmt
// Metatable 名称: ast.IfStmt
// LuaValueToIfStmt 将 Lua 值转换为 Go *ast.IfStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.IfStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIfStmt(L *lua.LState, lv lua.LValue) *ast.IfStmt {
	return converter.LuaValueToGoGeneric[*ast.IfStmt](L, lv)
}

// IfStmtToLuaValue 将 Go *ast.IfStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IfStmtToLuaValue(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IfStmt_Body_getter 获取 IfStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_IfStmt_Body_getter(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_IfStmt_Body_setter 设置 IfStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_IfStmt_Body_setter(L *lua.LState, obj *ast.IfStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_IfStmt_Cond_getter 获取 IfStmt.Cond 字段值
// Lua 用法: local value = obj.Cond
func lua_IfStmt_Cond_getter(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	var Cond = ExprToLuaValue(L, obj.Cond)
	return Cond
}

// lua_IfStmt_Cond_setter 设置 IfStmt.Cond 字段值
// Lua 用法: obj.Cond = value
func lua_IfStmt_Cond_setter(L *lua.LState, obj *ast.IfStmt, index int) int {
	var Cond ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Cond = value
	}
	obj.Cond = Cond
	return 0
}

// lua_IfStmt_Else_getter 获取 IfStmt.Else 字段值
// Lua 用法: local value = obj.Else
func lua_IfStmt_Else_getter(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	var Else = StmtToLuaValue(L, obj.Else)
	return Else
}

// lua_IfStmt_Else_setter 设置 IfStmt.Else 字段值
// Lua 用法: obj.Else = value
func lua_IfStmt_Else_setter(L *lua.LState, obj *ast.IfStmt, index int) int {
	var Else ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Else = value
	}
	obj.Else = Else
	return 0
}

// lua_IfStmt_If_getter 获取 IfStmt.If 字段值
// Lua 用法: local value = obj.If
func lua_IfStmt_If_getter(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	var If = lua.LNumber(obj.If)
	return If
}

// lua_IfStmt_If_setter 设置 IfStmt.If 字段值
// Lua 用法: obj.If = value
func lua_IfStmt_If_setter(L *lua.LState, obj *ast.IfStmt, index int) int {
	var If = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.If = If
	return 0
}

// lua_IfStmt_Init_getter 获取 IfStmt.Init 字段值
// Lua 用法: local value = obj.Init
func lua_IfStmt_Init_getter(L *lua.LState, obj *ast.IfStmt) lua.LValue {
	var Init = StmtToLuaValue(L, obj.Init)
	return Init
}

// lua_IfStmt_Init_setter 设置 IfStmt.Init 字段值
// Lua 用法: obj.Init = value
func lua_IfStmt_Init_setter(L *lua.LState, obj *ast.IfStmt, index int) int {
	var Init ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Init = value
	}
	obj.Init = Init
	return 0
}

func lua_IfStmt_End(L *lua.LState) int {
	if obj := LuaValueToIfStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_IfStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToIfStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerIfStmt 注册 IfStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIfStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.IfStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.IfStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.IfStmt) lua.LValue{
		"Body": lua_IfStmt_Body_getter,
		"Cond": lua_IfStmt_Cond_getter,
		"Else": lua_IfStmt_Else_getter,
		"If":   lua_IfStmt_If_getter,
		"Init": lua_IfStmt_Init_getter,
		"End":  func(L *lua.LState, obj *ast.IfStmt) lua.LValue { return L.NewFunction(lua_IfStmt_End) },
		"Pos":  func(L *lua.LState, obj *ast.IfStmt) lua.LValue { return L.NewFunction(lua_IfStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIfStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.IfStmt, idx int) int{
		"Body": lua_IfStmt_Body_setter,
		"Cond": lua_IfStmt_Cond_setter,
		"Else": lua_IfStmt_Else_setter,
		"If":   lua_IfStmt_If_setter,
		"Init": lua_IfStmt_Init_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIfStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.IfStmt { return new(ast.IfStmt) }
	convertFunc := IfStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IfStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.IfStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IfStmt", tb)
}

// ============================================================
//
// # ImportSpec - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ImportSpec
// Lua 类型: ImportSpec
// Metatable 名称: ast.ImportSpec
// LuaValueToImportSpec 将 Lua 值转换为 Go *ast.ImportSpec 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ImportSpec: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToImportSpec(L *lua.LState, lv lua.LValue) *ast.ImportSpec {
	return converter.LuaValueToGoGeneric[*ast.ImportSpec](L, lv)
}

// ImportSpecToLuaValue 将 Go *ast.ImportSpec 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ImportSpecToLuaValue(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ImportSpec_Comment_getter 获取 ImportSpec.Comment 字段值
// Lua 用法: local value = obj.Comment
func lua_ImportSpec_Comment_getter(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	var Comment = CommentGroupToLuaValue(L, obj.Comment)
	return Comment
}

// lua_ImportSpec_Comment_setter 设置 ImportSpec.Comment 字段值
// Lua 用法: obj.Comment = value
func lua_ImportSpec_Comment_setter(L *lua.LState, obj *ast.ImportSpec, index int) int {
	var Comment *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Comment = value
	}
	obj.Comment = Comment
	return 0
}

// lua_ImportSpec_Doc_getter 获取 ImportSpec.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_ImportSpec_Doc_getter(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_ImportSpec_Doc_setter 设置 ImportSpec.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_ImportSpec_Doc_setter(L *lua.LState, obj *ast.ImportSpec, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_ImportSpec_EndPos_getter 获取 ImportSpec.EndPos 字段值
// Lua 用法: local value = obj.EndPos
func lua_ImportSpec_EndPos_getter(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	var EndPos = lua.LNumber(obj.EndPos)
	return EndPos
}

// lua_ImportSpec_EndPos_setter 设置 ImportSpec.EndPos 字段值
// Lua 用法: obj.EndPos = value
func lua_ImportSpec_EndPos_setter(L *lua.LState, obj *ast.ImportSpec, index int) int {
	var EndPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.EndPos = EndPos
	return 0
}

// lua_ImportSpec_Name_getter 获取 ImportSpec.Name 字段值
// Lua 用法: local value = obj.Name
func lua_ImportSpec_Name_getter(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	var Name = IdentToLuaValue(L, obj.Name)
	return Name
}

// lua_ImportSpec_Name_setter 设置 ImportSpec.Name 字段值
// Lua 用法: obj.Name = value
func lua_ImportSpec_Name_setter(L *lua.LState, obj *ast.ImportSpec, index int) int {
	var Name *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Name = value
	}
	obj.Name = Name
	return 0
}

// lua_ImportSpec_Path_getter 获取 ImportSpec.Path 字段值
// Lua 用法: local value = obj.Path
func lua_ImportSpec_Path_getter(L *lua.LState, obj *ast.ImportSpec) lua.LValue {
	var Path = BasicLitToLuaValue(L, obj.Path)
	return Path
}

// lua_ImportSpec_Path_setter 设置 ImportSpec.Path 字段值
// Lua 用法: obj.Path = value
func lua_ImportSpec_Path_setter(L *lua.LState, obj *ast.ImportSpec, index int) int {
	var Path *ast.BasicLit
	if value := LuaValueToBasicLit(L, L.Get(index)); value != nil {
		Path = value
	}
	obj.Path = Path
	return 0
}

func lua_ImportSpec_End(L *lua.LState) int {
	if obj := LuaValueToImportSpec(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ImportSpec_Pos(L *lua.LState) int {
	if obj := LuaValueToImportSpec(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerImportSpec 注册 ImportSpec 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerImportSpec(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ImportSpec](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ImportSpec"))
	getter := map[string]func(L *lua.LState, obj *ast.ImportSpec) lua.LValue{
		"Comment": lua_ImportSpec_Comment_getter,
		"Doc":     lua_ImportSpec_Doc_getter,
		"EndPos":  lua_ImportSpec_EndPos_getter,
		"Name":    lua_ImportSpec_Name_getter,
		"Path":    lua_ImportSpec_Path_getter,
		"End":     func(L *lua.LState, obj *ast.ImportSpec) lua.LValue { return L.NewFunction(lua_ImportSpec_End) },
		"Pos":     func(L *lua.LState, obj *ast.ImportSpec) lua.LValue { return L.NewFunction(lua_ImportSpec_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToImportSpec)))

	setter := map[string]func(L *lua.LState, obj *ast.ImportSpec, idx int) int{
		"Comment": lua_ImportSpec_Comment_setter,
		"Doc":     lua_ImportSpec_Doc_setter,
		"EndPos":  lua_ImportSpec_EndPos_setter,
		"Name":    lua_ImportSpec_Name_setter,
		"Path":    lua_ImportSpec_Path_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToImportSpec)))

	// 注册构造方法
	creatorFunc := func() *ast.ImportSpec { return new(ast.ImportSpec) }
	convertFunc := ImportSpecToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ImportSpec"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ImportSpec](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ImportSpec", tb)
}

// ============================================================
//
// # IncDecStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.IncDecStmt
// Lua 类型: IncDecStmt
// Metatable 名称: ast.IncDecStmt
// LuaValueToIncDecStmt 将 Lua 值转换为 Go *ast.IncDecStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.IncDecStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIncDecStmt(L *lua.LState, lv lua.LValue) *ast.IncDecStmt {
	return converter.LuaValueToGoGeneric[*ast.IncDecStmt](L, lv)
}

// IncDecStmtToLuaValue 将 Go *ast.IncDecStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IncDecStmtToLuaValue(L *lua.LState, obj *ast.IncDecStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IncDecStmt_Tok_getter 获取 IncDecStmt.Tok 字段值
// Lua 用法: local value = obj.Tok
func lua_IncDecStmt_Tok_getter(L *lua.LState, obj *ast.IncDecStmt) lua.LValue {
	var Tok = lua.LNumber(obj.Tok)
	return Tok
}

// lua_IncDecStmt_Tok_setter 设置 IncDecStmt.Tok 字段值
// Lua 用法: obj.Tok = value
func lua_IncDecStmt_Tok_setter(L *lua.LState, obj *ast.IncDecStmt, index int) int {
	var Tok = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Tok = Tok
	return 0
}

// lua_IncDecStmt_TokPos_getter 获取 IncDecStmt.TokPos 字段值
// Lua 用法: local value = obj.TokPos
func lua_IncDecStmt_TokPos_getter(L *lua.LState, obj *ast.IncDecStmt) lua.LValue {
	var TokPos = lua.LNumber(obj.TokPos)
	return TokPos
}

// lua_IncDecStmt_TokPos_setter 设置 IncDecStmt.TokPos 字段值
// Lua 用法: obj.TokPos = value
func lua_IncDecStmt_TokPos_setter(L *lua.LState, obj *ast.IncDecStmt, index int) int {
	var TokPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.TokPos = TokPos
	return 0
}

// lua_IncDecStmt_X_getter 获取 IncDecStmt.X 字段值
// Lua 用法: local value = obj.X
func lua_IncDecStmt_X_getter(L *lua.LState, obj *ast.IncDecStmt) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_IncDecStmt_X_setter 设置 IncDecStmt.X 字段值
// Lua 用法: obj.X = value
func lua_IncDecStmt_X_setter(L *lua.LState, obj *ast.IncDecStmt, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_IncDecStmt_End(L *lua.LState) int {
	if obj := LuaValueToIncDecStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_IncDecStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToIncDecStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerIncDecStmt 注册 IncDecStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIncDecStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.IncDecStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.IncDecStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.IncDecStmt) lua.LValue{
		"Tok":    lua_IncDecStmt_Tok_getter,
		"TokPos": lua_IncDecStmt_TokPos_getter,
		"X":      lua_IncDecStmt_X_getter,
		"End":    func(L *lua.LState, obj *ast.IncDecStmt) lua.LValue { return L.NewFunction(lua_IncDecStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.IncDecStmt) lua.LValue { return L.NewFunction(lua_IncDecStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIncDecStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.IncDecStmt, idx int) int{
		"Tok":    lua_IncDecStmt_Tok_setter,
		"TokPos": lua_IncDecStmt_TokPos_setter,
		"X":      lua_IncDecStmt_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIncDecStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.IncDecStmt { return new(ast.IncDecStmt) }
	convertFunc := IncDecStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IncDecStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.IncDecStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IncDecStmt", tb)
}

// ============================================================
//
// # IndexExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.IndexExpr
// Lua 类型: IndexExpr
// Metatable 名称: ast.IndexExpr
// LuaValueToIndexExpr 将 Lua 值转换为 Go *ast.IndexExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.IndexExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIndexExpr(L *lua.LState, lv lua.LValue) *ast.IndexExpr {
	return converter.LuaValueToGoGeneric[*ast.IndexExpr](L, lv)
}

// IndexExprToLuaValue 将 Go *ast.IndexExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IndexExprToLuaValue(L *lua.LState, obj *ast.IndexExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IndexExpr_Index_getter 获取 IndexExpr.Index 字段值
// Lua 用法: local value = obj.Index
func lua_IndexExpr_Index_getter(L *lua.LState, obj *ast.IndexExpr) lua.LValue {
	var Index = ExprToLuaValue(L, obj.Index)
	return Index
}

// lua_IndexExpr_Index_setter 设置 IndexExpr.Index 字段值
// Lua 用法: obj.Index = value
func lua_IndexExpr_Index_setter(L *lua.LState, obj *ast.IndexExpr, index int) int {
	var Index ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Index = value
	}
	obj.Index = Index
	return 0
}

// lua_IndexExpr_Lbrack_getter 获取 IndexExpr.Lbrack 字段值
// Lua 用法: local value = obj.Lbrack
func lua_IndexExpr_Lbrack_getter(L *lua.LState, obj *ast.IndexExpr) lua.LValue {
	var Lbrack = lua.LNumber(obj.Lbrack)
	return Lbrack
}

// lua_IndexExpr_Lbrack_setter 设置 IndexExpr.Lbrack 字段值
// Lua 用法: obj.Lbrack = value
func lua_IndexExpr_Lbrack_setter(L *lua.LState, obj *ast.IndexExpr, index int) int {
	var Lbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrack = Lbrack
	return 0
}

// lua_IndexExpr_Rbrack_getter 获取 IndexExpr.Rbrack 字段值
// Lua 用法: local value = obj.Rbrack
func lua_IndexExpr_Rbrack_getter(L *lua.LState, obj *ast.IndexExpr) lua.LValue {
	var Rbrack = lua.LNumber(obj.Rbrack)
	return Rbrack
}

// lua_IndexExpr_Rbrack_setter 设置 IndexExpr.Rbrack 字段值
// Lua 用法: obj.Rbrack = value
func lua_IndexExpr_Rbrack_setter(L *lua.LState, obj *ast.IndexExpr, index int) int {
	var Rbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rbrack = Rbrack
	return 0
}

// lua_IndexExpr_X_getter 获取 IndexExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_IndexExpr_X_getter(L *lua.LState, obj *ast.IndexExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_IndexExpr_X_setter 设置 IndexExpr.X 字段值
// Lua 用法: obj.X = value
func lua_IndexExpr_X_setter(L *lua.LState, obj *ast.IndexExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_IndexExpr_End(L *lua.LState) int {
	if obj := LuaValueToIndexExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_IndexExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToIndexExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerIndexExpr 注册 IndexExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIndexExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.IndexExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.IndexExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.IndexExpr) lua.LValue{
		"Index":  lua_IndexExpr_Index_getter,
		"Lbrack": lua_IndexExpr_Lbrack_getter,
		"Rbrack": lua_IndexExpr_Rbrack_getter,
		"X":      lua_IndexExpr_X_getter,
		"End":    func(L *lua.LState, obj *ast.IndexExpr) lua.LValue { return L.NewFunction(lua_IndexExpr_End) },
		"Pos":    func(L *lua.LState, obj *ast.IndexExpr) lua.LValue { return L.NewFunction(lua_IndexExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIndexExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.IndexExpr, idx int) int{
		"Index":  lua_IndexExpr_Index_setter,
		"Lbrack": lua_IndexExpr_Lbrack_setter,
		"Rbrack": lua_IndexExpr_Rbrack_setter,
		"X":      lua_IndexExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIndexExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.IndexExpr { return new(ast.IndexExpr) }
	convertFunc := IndexExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IndexExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.IndexExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IndexExpr", tb)
}

// ============================================================
//
// # IndexListExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.IndexListExpr
// Lua 类型: IndexListExpr
// Metatable 名称: ast.IndexListExpr
// LuaValueToIndexListExpr 将 Lua 值转换为 Go *ast.IndexListExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.IndexListExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIndexListExpr(L *lua.LState, lv lua.LValue) *ast.IndexListExpr {
	return converter.LuaValueToGoGeneric[*ast.IndexListExpr](L, lv)
}

// IndexListExprToLuaValue 将 Go *ast.IndexListExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IndexListExprToLuaValue(L *lua.LState, obj *ast.IndexListExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IndexListExpr_Indices_getter 获取 IndexListExpr.Indices 字段值
// Lua 用法: local value = obj.Indices
func lua_IndexListExpr_Indices_getter(L *lua.LState, obj *ast.IndexListExpr) lua.LValue {
	var Indices = L.NewTable()
	if len(obj.Indices) > 0 {
		for _, gv := range obj.Indices {
			var Indices_item = ExprToLuaValue(L, gv)
			Indices.Append(Indices_item)
		}
	}
	return Indices
}

// lua_IndexListExpr_Indices_setter 设置 IndexListExpr.Indices 字段值
// Lua 用法: obj.Indices = value
func lua_IndexListExpr_Indices_setter(L *lua.LState, obj *ast.IndexListExpr, index int) int {
	var Indices = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Indices = append(Indices, gv)
		}
	}
	obj.Indices = Indices
	return 0
}

// lua_IndexListExpr_Lbrack_getter 获取 IndexListExpr.Lbrack 字段值
// Lua 用法: local value = obj.Lbrack
func lua_IndexListExpr_Lbrack_getter(L *lua.LState, obj *ast.IndexListExpr) lua.LValue {
	var Lbrack = lua.LNumber(obj.Lbrack)
	return Lbrack
}

// lua_IndexListExpr_Lbrack_setter 设置 IndexListExpr.Lbrack 字段值
// Lua 用法: obj.Lbrack = value
func lua_IndexListExpr_Lbrack_setter(L *lua.LState, obj *ast.IndexListExpr, index int) int {
	var Lbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrack = Lbrack
	return 0
}

// lua_IndexListExpr_Rbrack_getter 获取 IndexListExpr.Rbrack 字段值
// Lua 用法: local value = obj.Rbrack
func lua_IndexListExpr_Rbrack_getter(L *lua.LState, obj *ast.IndexListExpr) lua.LValue {
	var Rbrack = lua.LNumber(obj.Rbrack)
	return Rbrack
}

// lua_IndexListExpr_Rbrack_setter 设置 IndexListExpr.Rbrack 字段值
// Lua 用法: obj.Rbrack = value
func lua_IndexListExpr_Rbrack_setter(L *lua.LState, obj *ast.IndexListExpr, index int) int {
	var Rbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rbrack = Rbrack
	return 0
}

// lua_IndexListExpr_X_getter 获取 IndexListExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_IndexListExpr_X_getter(L *lua.LState, obj *ast.IndexListExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_IndexListExpr_X_setter 设置 IndexListExpr.X 字段值
// Lua 用法: obj.X = value
func lua_IndexListExpr_X_setter(L *lua.LState, obj *ast.IndexListExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_IndexListExpr_End(L *lua.LState) int {
	if obj := LuaValueToIndexListExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_IndexListExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToIndexListExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerIndexListExpr 注册 IndexListExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIndexListExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.IndexListExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.IndexListExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.IndexListExpr) lua.LValue{
		"Indices": lua_IndexListExpr_Indices_getter,
		"Lbrack":  lua_IndexListExpr_Lbrack_getter,
		"Rbrack":  lua_IndexListExpr_Rbrack_getter,
		"X":       lua_IndexListExpr_X_getter,
		"End":     func(L *lua.LState, obj *ast.IndexListExpr) lua.LValue { return L.NewFunction(lua_IndexListExpr_End) },
		"Pos":     func(L *lua.LState, obj *ast.IndexListExpr) lua.LValue { return L.NewFunction(lua_IndexListExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIndexListExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.IndexListExpr, idx int) int{
		"Indices": lua_IndexListExpr_Indices_setter,
		"Lbrack":  lua_IndexListExpr_Lbrack_setter,
		"Rbrack":  lua_IndexListExpr_Rbrack_setter,
		"X":       lua_IndexListExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIndexListExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.IndexListExpr { return new(ast.IndexListExpr) }
	convertFunc := IndexListExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IndexListExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.IndexListExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IndexListExpr", tb)
}

// ============================================================
//
// # InterfaceType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.InterfaceType
// Lua 类型: InterfaceType
// Metatable 名称: ast.InterfaceType
// LuaValueToInterfaceType 将 Lua 值转换为 Go *ast.InterfaceType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.InterfaceType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInterfaceType(L *lua.LState, lv lua.LValue) *ast.InterfaceType {
	return converter.LuaValueToGoGeneric[*ast.InterfaceType](L, lv)
}

// InterfaceTypeToLuaValue 将 Go *ast.InterfaceType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InterfaceTypeToLuaValue(L *lua.LState, obj *ast.InterfaceType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_InterfaceType_Incomplete_getter 获取 InterfaceType.Incomplete 字段值
// Lua 用法: local value = obj.Incomplete
func lua_InterfaceType_Incomplete_getter(L *lua.LState, obj *ast.InterfaceType) lua.LValue {
	var Incomplete = lua.LBool(obj.Incomplete)
	return Incomplete
}

// lua_InterfaceType_Incomplete_setter 设置 InterfaceType.Incomplete 字段值
// Lua 用法: obj.Incomplete = value
func lua_InterfaceType_Incomplete_setter(L *lua.LState, obj *ast.InterfaceType, index int) int {
	var Incomplete = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Incomplete = Incomplete
	return 0
}

// lua_InterfaceType_Interface_getter 获取 InterfaceType.Interface 字段值
// Lua 用法: local value = obj.Interface
func lua_InterfaceType_Interface_getter(L *lua.LState, obj *ast.InterfaceType) lua.LValue {
	var Interface = lua.LNumber(obj.Interface)
	return Interface
}

// lua_InterfaceType_Interface_setter 设置 InterfaceType.Interface 字段值
// Lua 用法: obj.Interface = value
func lua_InterfaceType_Interface_setter(L *lua.LState, obj *ast.InterfaceType, index int) int {
	var Interface = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Interface = Interface
	return 0
}

// lua_InterfaceType_Methods_getter 获取 InterfaceType.Methods 字段值
// Lua 用法: local value = obj.Methods
func lua_InterfaceType_Methods_getter(L *lua.LState, obj *ast.InterfaceType) lua.LValue {
	var Methods = FieldListToLuaValue(L, obj.Methods)
	return Methods
}

// lua_InterfaceType_Methods_setter 设置 InterfaceType.Methods 字段值
// Lua 用法: obj.Methods = value
func lua_InterfaceType_Methods_setter(L *lua.LState, obj *ast.InterfaceType, index int) int {
	var Methods *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		Methods = value
	}
	obj.Methods = Methods
	return 0
}

func lua_InterfaceType_End(L *lua.LState) int {
	if obj := LuaValueToInterfaceType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_InterfaceType_Pos(L *lua.LState) int {
	if obj := LuaValueToInterfaceType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerInterfaceType 注册 InterfaceType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInterfaceType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.InterfaceType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.InterfaceType"))
	getter := map[string]func(L *lua.LState, obj *ast.InterfaceType) lua.LValue{
		"Incomplete": lua_InterfaceType_Incomplete_getter,
		"Interface":  lua_InterfaceType_Interface_getter,
		"Methods":    lua_InterfaceType_Methods_getter,
		"End":        func(L *lua.LState, obj *ast.InterfaceType) lua.LValue { return L.NewFunction(lua_InterfaceType_End) },
		"Pos":        func(L *lua.LState, obj *ast.InterfaceType) lua.LValue { return L.NewFunction(lua_InterfaceType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInterfaceType)))

	setter := map[string]func(L *lua.LState, obj *ast.InterfaceType, idx int) int{
		"Incomplete": lua_InterfaceType_Incomplete_setter,
		"Interface":  lua_InterfaceType_Interface_setter,
		"Methods":    lua_InterfaceType_Methods_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInterfaceType)))

	// 注册构造方法
	creatorFunc := func() *ast.InterfaceType { return new(ast.InterfaceType) }
	convertFunc := InterfaceTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InterfaceType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.InterfaceType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InterfaceType", tb)
}

// ============================================================
//
// # KeyValueExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.KeyValueExpr
// Lua 类型: KeyValueExpr
// Metatable 名称: ast.KeyValueExpr
// LuaValueToKeyValueExpr 将 Lua 值转换为 Go *ast.KeyValueExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.KeyValueExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToKeyValueExpr(L *lua.LState, lv lua.LValue) *ast.KeyValueExpr {
	return converter.LuaValueToGoGeneric[*ast.KeyValueExpr](L, lv)
}

// KeyValueExprToLuaValue 将 Go *ast.KeyValueExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func KeyValueExprToLuaValue(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_KeyValueExpr_Colon_getter 获取 KeyValueExpr.Colon 字段值
// Lua 用法: local value = obj.Colon
func lua_KeyValueExpr_Colon_getter(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue {
	var Colon = lua.LNumber(obj.Colon)
	return Colon
}

// lua_KeyValueExpr_Colon_setter 设置 KeyValueExpr.Colon 字段值
// Lua 用法: obj.Colon = value
func lua_KeyValueExpr_Colon_setter(L *lua.LState, obj *ast.KeyValueExpr, index int) int {
	var Colon = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Colon = Colon
	return 0
}

// lua_KeyValueExpr_Key_getter 获取 KeyValueExpr.Key 字段值
// Lua 用法: local value = obj.Key
func lua_KeyValueExpr_Key_getter(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue {
	var Key = ExprToLuaValue(L, obj.Key)
	return Key
}

// lua_KeyValueExpr_Key_setter 设置 KeyValueExpr.Key 字段值
// Lua 用法: obj.Key = value
func lua_KeyValueExpr_Key_setter(L *lua.LState, obj *ast.KeyValueExpr, index int) int {
	var Key ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Key = value
	}
	obj.Key = Key
	return 0
}

// lua_KeyValueExpr_Value_getter 获取 KeyValueExpr.Value 字段值
// Lua 用法: local value = obj.Value
func lua_KeyValueExpr_Value_getter(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue {
	var Value = ExprToLuaValue(L, obj.Value)
	return Value
}

// lua_KeyValueExpr_Value_setter 设置 KeyValueExpr.Value 字段值
// Lua 用法: obj.Value = value
func lua_KeyValueExpr_Value_setter(L *lua.LState, obj *ast.KeyValueExpr, index int) int {
	var Value ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

func lua_KeyValueExpr_End(L *lua.LState) int {
	if obj := LuaValueToKeyValueExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_KeyValueExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToKeyValueExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerKeyValueExpr 注册 KeyValueExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerKeyValueExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.KeyValueExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.KeyValueExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue{
		"Colon": lua_KeyValueExpr_Colon_getter,
		"Key":   lua_KeyValueExpr_Key_getter,
		"Value": lua_KeyValueExpr_Value_getter,
		"End":   func(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue { return L.NewFunction(lua_KeyValueExpr_End) },
		"Pos":   func(L *lua.LState, obj *ast.KeyValueExpr) lua.LValue { return L.NewFunction(lua_KeyValueExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToKeyValueExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.KeyValueExpr, idx int) int{
		"Colon": lua_KeyValueExpr_Colon_setter,
		"Key":   lua_KeyValueExpr_Key_setter,
		"Value": lua_KeyValueExpr_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToKeyValueExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.KeyValueExpr { return new(ast.KeyValueExpr) }
	convertFunc := KeyValueExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("KeyValueExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.KeyValueExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("KeyValueExpr", tb)
}

// ============================================================
//
// # LabeledStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.LabeledStmt
// Lua 类型: LabeledStmt
// Metatable 名称: ast.LabeledStmt
// LuaValueToLabeledStmt 将 Lua 值转换为 Go *ast.LabeledStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.LabeledStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLabeledStmt(L *lua.LState, lv lua.LValue) *ast.LabeledStmt {
	return converter.LuaValueToGoGeneric[*ast.LabeledStmt](L, lv)
}

// LabeledStmtToLuaValue 将 Go *ast.LabeledStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LabeledStmtToLuaValue(L *lua.LState, obj *ast.LabeledStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LabeledStmt_Colon_getter 获取 LabeledStmt.Colon 字段值
// Lua 用法: local value = obj.Colon
func lua_LabeledStmt_Colon_getter(L *lua.LState, obj *ast.LabeledStmt) lua.LValue {
	var Colon = lua.LNumber(obj.Colon)
	return Colon
}

// lua_LabeledStmt_Colon_setter 设置 LabeledStmt.Colon 字段值
// Lua 用法: obj.Colon = value
func lua_LabeledStmt_Colon_setter(L *lua.LState, obj *ast.LabeledStmt, index int) int {
	var Colon = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Colon = Colon
	return 0
}

// lua_LabeledStmt_Label_getter 获取 LabeledStmt.Label 字段值
// Lua 用法: local value = obj.Label
func lua_LabeledStmt_Label_getter(L *lua.LState, obj *ast.LabeledStmt) lua.LValue {
	var Label = IdentToLuaValue(L, obj.Label)
	return Label
}

// lua_LabeledStmt_Label_setter 设置 LabeledStmt.Label 字段值
// Lua 用法: obj.Label = value
func lua_LabeledStmt_Label_setter(L *lua.LState, obj *ast.LabeledStmt, index int) int {
	var Label *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Label = value
	}
	obj.Label = Label
	return 0
}

// lua_LabeledStmt_Stmt_getter 获取 LabeledStmt.Stmt 字段值
// Lua 用法: local value = obj.Stmt
func lua_LabeledStmt_Stmt_getter(L *lua.LState, obj *ast.LabeledStmt) lua.LValue {
	var Stmt = StmtToLuaValue(L, obj.Stmt)
	return Stmt
}

// lua_LabeledStmt_Stmt_setter 设置 LabeledStmt.Stmt 字段值
// Lua 用法: obj.Stmt = value
func lua_LabeledStmt_Stmt_setter(L *lua.LState, obj *ast.LabeledStmt, index int) int {
	var Stmt ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Stmt = value
	}
	obj.Stmt = Stmt
	return 0
}

func lua_LabeledStmt_End(L *lua.LState) int {
	if obj := LuaValueToLabeledStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_LabeledStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToLabeledStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerLabeledStmt 注册 LabeledStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLabeledStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.LabeledStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.LabeledStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.LabeledStmt) lua.LValue{
		"Colon": lua_LabeledStmt_Colon_getter,
		"Label": lua_LabeledStmt_Label_getter,
		"Stmt":  lua_LabeledStmt_Stmt_getter,
		"End":   func(L *lua.LState, obj *ast.LabeledStmt) lua.LValue { return L.NewFunction(lua_LabeledStmt_End) },
		"Pos":   func(L *lua.LState, obj *ast.LabeledStmt) lua.LValue { return L.NewFunction(lua_LabeledStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLabeledStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.LabeledStmt, idx int) int{
		"Colon": lua_LabeledStmt_Colon_setter,
		"Label": lua_LabeledStmt_Label_setter,
		"Stmt":  lua_LabeledStmt_Stmt_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLabeledStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.LabeledStmt { return new(ast.LabeledStmt) }
	convertFunc := LabeledStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LabeledStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.LabeledStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LabeledStmt", tb)
}

// ============================================================
//
// # MapType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.MapType
// Lua 类型: MapType
// Metatable 名称: ast.MapType
// LuaValueToMapType 将 Lua 值转换为 Go *ast.MapType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.MapType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMapType(L *lua.LState, lv lua.LValue) *ast.MapType {
	return converter.LuaValueToGoGeneric[*ast.MapType](L, lv)
}

// MapTypeToLuaValue 将 Go *ast.MapType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MapTypeToLuaValue(L *lua.LState, obj *ast.MapType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_MapType_Key_getter 获取 MapType.Key 字段值
// Lua 用法: local value = obj.Key
func lua_MapType_Key_getter(L *lua.LState, obj *ast.MapType) lua.LValue {
	var Key = ExprToLuaValue(L, obj.Key)
	return Key
}

// lua_MapType_Key_setter 设置 MapType.Key 字段值
// Lua 用法: obj.Key = value
func lua_MapType_Key_setter(L *lua.LState, obj *ast.MapType, index int) int {
	var Key ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Key = value
	}
	obj.Key = Key
	return 0
}

// lua_MapType_Map_getter 获取 MapType.Map 字段值
// Lua 用法: local value = obj.Map
func lua_MapType_Map_getter(L *lua.LState, obj *ast.MapType) lua.LValue {
	var Map = lua.LNumber(obj.Map)
	return Map
}

// lua_MapType_Map_setter 设置 MapType.Map 字段值
// Lua 用法: obj.Map = value
func lua_MapType_Map_setter(L *lua.LState, obj *ast.MapType, index int) int {
	var Map = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Map = Map
	return 0
}

// lua_MapType_Value_getter 获取 MapType.Value 字段值
// Lua 用法: local value = obj.Value
func lua_MapType_Value_getter(L *lua.LState, obj *ast.MapType) lua.LValue {
	var Value = ExprToLuaValue(L, obj.Value)
	return Value
}

// lua_MapType_Value_setter 设置 MapType.Value 字段值
// Lua 用法: obj.Value = value
func lua_MapType_Value_setter(L *lua.LState, obj *ast.MapType, index int) int {
	var Value ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

func lua_MapType_End(L *lua.LState) int {
	if obj := LuaValueToMapType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_MapType_Pos(L *lua.LState) int {
	if obj := LuaValueToMapType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerMapType 注册 MapType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMapType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.MapType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.MapType"))
	getter := map[string]func(L *lua.LState, obj *ast.MapType) lua.LValue{
		"Key":   lua_MapType_Key_getter,
		"Map":   lua_MapType_Map_getter,
		"Value": lua_MapType_Value_getter,
		"End":   func(L *lua.LState, obj *ast.MapType) lua.LValue { return L.NewFunction(lua_MapType_End) },
		"Pos":   func(L *lua.LState, obj *ast.MapType) lua.LValue { return L.NewFunction(lua_MapType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMapType)))

	setter := map[string]func(L *lua.LState, obj *ast.MapType, idx int) int{
		"Key":   lua_MapType_Key_setter,
		"Map":   lua_MapType_Map_setter,
		"Value": lua_MapType_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMapType)))

	// 注册构造方法
	creatorFunc := func() *ast.MapType { return new(ast.MapType) }
	convertFunc := MapTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MapType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.MapType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MapType", tb)
}

// ============================================================
//
// # MergeMode - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.MergeMode
// Lua 类型: MergeMode
// Metatable 名称: ast.MergeMode
// LuaValueToMergeMode 将 Lua 值转换为 Go *ast.MergeMode 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.MergeMode: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMergeMode(L *lua.LState, lv lua.LValue) *ast.MergeMode {
	return converter.LuaValueToGoGeneric[*ast.MergeMode](L, lv)
}

// MergeModeToLuaValue 将 Go *ast.MergeMode 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MergeModeToLuaValue(L *lua.LState, obj *ast.MergeMode) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerMergeMode 注册 MergeMode 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMergeMode(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.MergeMode](L)
	L.SetField(mt, "__metatable", lua.LString("ast.MergeMode"))
	getter := map[string]func(L *lua.LState, obj *ast.MergeMode) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMergeMode)))

	setter := map[string]func(L *lua.LState, obj *ast.MergeMode, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMergeMode)))

	// 注册构造方法
	creatorFunc := func() *ast.MergeMode { return new(ast.MergeMode) }
	convertFunc := MergeModeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MergeMode"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.MergeMode](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MergeMode", tb)
}

// ============================================================
//
// # Node - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Node
// Lua 类型: Node
// Metatable 名称: ast.Node
// LuaValueToNode 将 Lua 值转换为 Go ast.Node 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Node: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNode(L *lua.LState, lv lua.LValue) ast.Node {
	return converter.LuaValueToGoGeneric[ast.Node](L, lv)
}

// NodeToLuaValue 将 Go ast.Node 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NodeToLuaValue(L *lua.LState, obj ast.Node) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Node_End(L *lua.LState) int {
	if obj := LuaValueToNode(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Node_Pos(L *lua.LState) int {
	if obj := LuaValueToNode(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerNode 注册 Node 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNode(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Node](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Node"))
	getter := map[string]func(L *lua.LState, obj ast.Node) lua.LValue{
		"End": func(L *lua.LState, obj ast.Node) lua.LValue { return L.NewFunction(lua_Node_End) },
		"Pos": func(L *lua.LState, obj ast.Node) lua.LValue { return L.NewFunction(lua_Node_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToNode)))

	setter := map[string]func(L *lua.LState, obj ast.Node, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToNode)))

	// 注册构造方法
	creatorFunc := func() ast.Node { return nil }
	convertFunc := NodeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Node"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Node](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Node", tb)
}

// ============================================================
//
// # ObjKind - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ObjKind
// Lua 类型: ObjKind
// Metatable 名称: ast.ObjKind
// LuaValueToObjKind 将 Lua 值转换为 Go *ast.ObjKind 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ObjKind: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToObjKind(L *lua.LState, lv lua.LValue) *ast.ObjKind {
	return converter.LuaValueToGoGeneric[*ast.ObjKind](L, lv)
}

// ObjKindToLuaValue 将 Go *ast.ObjKind 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ObjKindToLuaValue(L *lua.LState, obj *ast.ObjKind) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ObjKind_String(L *lua.LState) int {
	if obj := LuaValueToObjKind(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerObjKind 注册 ObjKind 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerObjKind(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ObjKind](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ObjKind"))
	getter := map[string]func(L *lua.LState, obj *ast.ObjKind) lua.LValue{
		"String": func(L *lua.LState, obj *ast.ObjKind) lua.LValue { return L.NewFunction(lua_ObjKind_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToObjKind)))

	setter := map[string]func(L *lua.LState, obj *ast.ObjKind, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToObjKind)))

	// 注册构造方法
	creatorFunc := func() *ast.ObjKind { return new(ast.ObjKind) }
	convertFunc := ObjKindToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ObjKind"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ObjKind](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ObjKind", tb)
}

// ============================================================
//
// # Object - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Object
// Lua 类型: Object
// Metatable 名称: ast.Object
// LuaValueToObject 将 Lua 值转换为 Go *ast.Object 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Object: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToObject(L *lua.LState, lv lua.LValue) *ast.Object {
	return converter.LuaValueToGoGeneric[*ast.Object](L, lv)
}

// ObjectToLuaValue 将 Go *ast.Object 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ObjectToLuaValue(L *lua.LState, obj *ast.Object) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Object_Data_getter 获取 Object.Data 字段值
// Lua 用法: local value = obj.Data
func lua_Object_Data_getter(L *lua.LState, obj *ast.Object) lua.LValue {
	var Data = converter.GoGenericToLuaValue(L, obj.Data)
	return Data
}

// lua_Object_Data_setter 设置 Object.Data 字段值
// Lua 用法: obj.Data = value
func lua_Object_Data_setter(L *lua.LState, obj *ast.Object, index int) int {
	var Data = converter.LuaValueToGoGeneric[any](L, L.Get(index))
	obj.Data = Data
	return 0
}

// lua_Object_Decl_getter 获取 Object.Decl 字段值
// Lua 用法: local value = obj.Decl
func lua_Object_Decl_getter(L *lua.LState, obj *ast.Object) lua.LValue {
	var Decl = converter.GoGenericToLuaValue(L, obj.Decl)
	return Decl
}

// lua_Object_Decl_setter 设置 Object.Decl 字段值
// Lua 用法: obj.Decl = value
func lua_Object_Decl_setter(L *lua.LState, obj *ast.Object, index int) int {
	var Decl = converter.LuaValueToGoGeneric[any](L, L.Get(index))
	obj.Decl = Decl
	return 0
}

// lua_Object_Kind_getter 获取 Object.Kind 字段值
// Lua 用法: local value = obj.Kind
func lua_Object_Kind_getter(L *lua.LState, obj *ast.Object) lua.LValue {
	var Kind = lua.LNumber(obj.Kind)
	return Kind
}

// lua_Object_Kind_setter 设置 Object.Kind 字段值
// Lua 用法: obj.Kind = value
func lua_Object_Kind_setter(L *lua.LState, obj *ast.Object, index int) int {
	var Kind = (ast.ObjKind)(lua.LVAsNumber(L.Get(index)))
	obj.Kind = Kind
	return 0
}

// lua_Object_Name_getter 获取 Object.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Object_Name_getter(L *lua.LState, obj *ast.Object) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Object_Name_setter 设置 Object.Name 字段值
// Lua 用法: obj.Name = value
func lua_Object_Name_setter(L *lua.LState, obj *ast.Object, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Object_Type_getter 获取 Object.Type 字段值
// Lua 用法: local value = obj.Type
func lua_Object_Type_getter(L *lua.LState, obj *ast.Object) lua.LValue {
	var Type = converter.GoGenericToLuaValue(L, obj.Type)
	return Type
}

// lua_Object_Type_setter 设置 Object.Type 字段值
// Lua 用法: obj.Type = value
func lua_Object_Type_setter(L *lua.LState, obj *ast.Object, index int) int {
	var Type = converter.LuaValueToGoGeneric[any](L, L.Get(index))
	obj.Type = Type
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

// registerObject 注册 Object 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerObject(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Object](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Object"))
	getter := map[string]func(L *lua.LState, obj *ast.Object) lua.LValue{
		"Data": lua_Object_Data_getter,
		"Decl": lua_Object_Decl_getter,
		"Kind": lua_Object_Kind_getter,
		"Name": lua_Object_Name_getter,
		"Type": lua_Object_Type_getter,
		"Pos":  func(L *lua.LState, obj *ast.Object) lua.LValue { return L.NewFunction(lua_Object_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToObject)))

	setter := map[string]func(L *lua.LState, obj *ast.Object, idx int) int{
		"Data": lua_Object_Data_setter,
		"Decl": lua_Object_Decl_setter,
		"Kind": lua_Object_Kind_setter,
		"Name": lua_Object_Name_setter,
		"Type": lua_Object_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToObject)))

	// 注册构造方法
	creatorFunc := func() *ast.Object { return new(ast.Object) }
	convertFunc := ObjectToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Object"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Object](L) }))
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

// Go 类型: *ast.Package
// Lua 类型: Package
// Metatable 名称: ast.Package
// LuaValueToPackage 将 Lua 值转换为 Go *ast.Package 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Package: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPackage(L *lua.LState, lv lua.LValue) *ast.Package {
	return converter.LuaValueToGoGeneric[*ast.Package](L, lv)
}

// PackageToLuaValue 将 Go *ast.Package 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PackageToLuaValue(L *lua.LState, obj *ast.Package) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Package_Files_getter 获取 Package.Files 字段值
// Lua 用法: local value = obj.Files
func lua_Package_Files_getter(L *lua.LState, obj *ast.Package) lua.LValue {
	var Files = converter.GoGenericToLuaValue(L, obj.Files)
	return Files
}

// lua_Package_Files_setter 设置 Package.Files 字段值
// Lua 用法: obj.Files = value
func lua_Package_Files_setter(L *lua.LState, obj *ast.Package, index int) int {
	var Files = converter.LuaValueToGoGeneric[map[string]*ast.File](L, L.Get(index))
	obj.Files = Files
	return 0
}

// lua_Package_Imports_getter 获取 Package.Imports 字段值
// Lua 用法: local value = obj.Imports
func lua_Package_Imports_getter(L *lua.LState, obj *ast.Package) lua.LValue {
	var Imports = converter.GoGenericToLuaValue(L, obj.Imports)
	return Imports
}

// lua_Package_Imports_setter 设置 Package.Imports 字段值
// Lua 用法: obj.Imports = value
func lua_Package_Imports_setter(L *lua.LState, obj *ast.Package, index int) int {
	var Imports = converter.LuaValueToGoGeneric[map[string]*ast.Object](L, L.Get(index))
	obj.Imports = Imports
	return 0
}

// lua_Package_Name_getter 获取 Package.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Package_Name_getter(L *lua.LState, obj *ast.Package) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Package_Name_setter 设置 Package.Name 字段值
// Lua 用法: obj.Name = value
func lua_Package_Name_setter(L *lua.LState, obj *ast.Package, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Package_Scope_getter 获取 Package.Scope 字段值
// Lua 用法: local value = obj.Scope
func lua_Package_Scope_getter(L *lua.LState, obj *ast.Package) lua.LValue {
	var Scope = ScopeToLuaValue(L, obj.Scope)
	return Scope
}

// lua_Package_Scope_setter 设置 Package.Scope 字段值
// Lua 用法: obj.Scope = value
func lua_Package_Scope_setter(L *lua.LState, obj *ast.Package, index int) int {
	var Scope *ast.Scope
	if value := LuaValueToScope(L, L.Get(index)); value != nil {
		Scope = value
	}
	obj.Scope = Scope
	return 0
}

func lua_Package_End(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Package_Pos(L *lua.LState) int {
	if obj := LuaValueToPackage(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerPackage 注册 Package 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPackage(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Package](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Package"))
	getter := map[string]func(L *lua.LState, obj *ast.Package) lua.LValue{
		"Files":   lua_Package_Files_getter,
		"Imports": lua_Package_Imports_getter,
		"Name":    lua_Package_Name_getter,
		"Scope":   lua_Package_Scope_getter,
		"End":     func(L *lua.LState, obj *ast.Package) lua.LValue { return L.NewFunction(lua_Package_End) },
		"Pos":     func(L *lua.LState, obj *ast.Package) lua.LValue { return L.NewFunction(lua_Package_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPackage)))

	setter := map[string]func(L *lua.LState, obj *ast.Package, idx int) int{
		"Files":   lua_Package_Files_setter,
		"Imports": lua_Package_Imports_setter,
		"Name":    lua_Package_Name_setter,
		"Scope":   lua_Package_Scope_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPackage)))

	// 注册构造方法
	creatorFunc := func() *ast.Package { return new(ast.Package) }
	convertFunc := PackageToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Package"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Package](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Package", tb)
}

// ============================================================
//
// # ParenExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ParenExpr
// Lua 类型: ParenExpr
// Metatable 名称: ast.ParenExpr
// LuaValueToParenExpr 将 Lua 值转换为 Go *ast.ParenExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ParenExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToParenExpr(L *lua.LState, lv lua.LValue) *ast.ParenExpr {
	return converter.LuaValueToGoGeneric[*ast.ParenExpr](L, lv)
}

// ParenExprToLuaValue 将 Go *ast.ParenExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ParenExprToLuaValue(L *lua.LState, obj *ast.ParenExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ParenExpr_Lparen_getter 获取 ParenExpr.Lparen 字段值
// Lua 用法: local value = obj.Lparen
func lua_ParenExpr_Lparen_getter(L *lua.LState, obj *ast.ParenExpr) lua.LValue {
	var Lparen = lua.LNumber(obj.Lparen)
	return Lparen
}

// lua_ParenExpr_Lparen_setter 设置 ParenExpr.Lparen 字段值
// Lua 用法: obj.Lparen = value
func lua_ParenExpr_Lparen_setter(L *lua.LState, obj *ast.ParenExpr, index int) int {
	var Lparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lparen = Lparen
	return 0
}

// lua_ParenExpr_Rparen_getter 获取 ParenExpr.Rparen 字段值
// Lua 用法: local value = obj.Rparen
func lua_ParenExpr_Rparen_getter(L *lua.LState, obj *ast.ParenExpr) lua.LValue {
	var Rparen = lua.LNumber(obj.Rparen)
	return Rparen
}

// lua_ParenExpr_Rparen_setter 设置 ParenExpr.Rparen 字段值
// Lua 用法: obj.Rparen = value
func lua_ParenExpr_Rparen_setter(L *lua.LState, obj *ast.ParenExpr, index int) int {
	var Rparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rparen = Rparen
	return 0
}

// lua_ParenExpr_X_getter 获取 ParenExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_ParenExpr_X_getter(L *lua.LState, obj *ast.ParenExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_ParenExpr_X_setter 设置 ParenExpr.X 字段值
// Lua 用法: obj.X = value
func lua_ParenExpr_X_setter(L *lua.LState, obj *ast.ParenExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_ParenExpr_End(L *lua.LState) int {
	if obj := LuaValueToParenExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ParenExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToParenExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerParenExpr 注册 ParenExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerParenExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ParenExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ParenExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.ParenExpr) lua.LValue{
		"Lparen": lua_ParenExpr_Lparen_getter,
		"Rparen": lua_ParenExpr_Rparen_getter,
		"X":      lua_ParenExpr_X_getter,
		"End":    func(L *lua.LState, obj *ast.ParenExpr) lua.LValue { return L.NewFunction(lua_ParenExpr_End) },
		"Pos":    func(L *lua.LState, obj *ast.ParenExpr) lua.LValue { return L.NewFunction(lua_ParenExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToParenExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.ParenExpr, idx int) int{
		"Lparen": lua_ParenExpr_Lparen_setter,
		"Rparen": lua_ParenExpr_Rparen_setter,
		"X":      lua_ParenExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToParenExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.ParenExpr { return new(ast.ParenExpr) }
	convertFunc := ParenExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ParenExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ParenExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ParenExpr", tb)
}

// ============================================================
//
// # RangeStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.RangeStmt
// Lua 类型: RangeStmt
// Metatable 名称: ast.RangeStmt
// LuaValueToRangeStmt 将 Lua 值转换为 Go *ast.RangeStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.RangeStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRangeStmt(L *lua.LState, lv lua.LValue) *ast.RangeStmt {
	return converter.LuaValueToGoGeneric[*ast.RangeStmt](L, lv)
}

// RangeStmtToLuaValue 将 Go *ast.RangeStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RangeStmtToLuaValue(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_RangeStmt_Body_getter 获取 RangeStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_RangeStmt_Body_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_RangeStmt_Body_setter 设置 RangeStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_RangeStmt_Body_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_RangeStmt_For_getter 获取 RangeStmt.For 字段值
// Lua 用法: local value = obj.For
func lua_RangeStmt_For_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var For = lua.LNumber(obj.For)
	return For
}

// lua_RangeStmt_For_setter 设置 RangeStmt.For 字段值
// Lua 用法: obj.For = value
func lua_RangeStmt_For_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var For = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.For = For
	return 0
}

// lua_RangeStmt_Key_getter 获取 RangeStmt.Key 字段值
// Lua 用法: local value = obj.Key
func lua_RangeStmt_Key_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var Key = ExprToLuaValue(L, obj.Key)
	return Key
}

// lua_RangeStmt_Key_setter 设置 RangeStmt.Key 字段值
// Lua 用法: obj.Key = value
func lua_RangeStmt_Key_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var Key ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Key = value
	}
	obj.Key = Key
	return 0
}

// lua_RangeStmt_Range_getter 获取 RangeStmt.Range 字段值
// Lua 用法: local value = obj.Range
func lua_RangeStmt_Range_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var Range = lua.LNumber(obj.Range)
	return Range
}

// lua_RangeStmt_Range_setter 设置 RangeStmt.Range 字段值
// Lua 用法: obj.Range = value
func lua_RangeStmt_Range_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var Range = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Range = Range
	return 0
}

// lua_RangeStmt_Tok_getter 获取 RangeStmt.Tok 字段值
// Lua 用法: local value = obj.Tok
func lua_RangeStmt_Tok_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var Tok = lua.LNumber(obj.Tok)
	return Tok
}

// lua_RangeStmt_Tok_setter 设置 RangeStmt.Tok 字段值
// Lua 用法: obj.Tok = value
func lua_RangeStmt_Tok_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var Tok = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Tok = Tok
	return 0
}

// lua_RangeStmt_TokPos_getter 获取 RangeStmt.TokPos 字段值
// Lua 用法: local value = obj.TokPos
func lua_RangeStmt_TokPos_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var TokPos = lua.LNumber(obj.TokPos)
	return TokPos
}

// lua_RangeStmt_TokPos_setter 设置 RangeStmt.TokPos 字段值
// Lua 用法: obj.TokPos = value
func lua_RangeStmt_TokPos_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var TokPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.TokPos = TokPos
	return 0
}

// lua_RangeStmt_Value_getter 获取 RangeStmt.Value 字段值
// Lua 用法: local value = obj.Value
func lua_RangeStmt_Value_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var Value = ExprToLuaValue(L, obj.Value)
	return Value
}

// lua_RangeStmt_Value_setter 设置 RangeStmt.Value 字段值
// Lua 用法: obj.Value = value
func lua_RangeStmt_Value_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var Value ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

// lua_RangeStmt_X_getter 获取 RangeStmt.X 字段值
// Lua 用法: local value = obj.X
func lua_RangeStmt_X_getter(L *lua.LState, obj *ast.RangeStmt) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_RangeStmt_X_setter 设置 RangeStmt.X 字段值
// Lua 用法: obj.X = value
func lua_RangeStmt_X_setter(L *lua.LState, obj *ast.RangeStmt, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_RangeStmt_End(L *lua.LState) int {
	if obj := LuaValueToRangeStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_RangeStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToRangeStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerRangeStmt 注册 RangeStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRangeStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.RangeStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.RangeStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.RangeStmt) lua.LValue{
		"Body":   lua_RangeStmt_Body_getter,
		"For":    lua_RangeStmt_For_getter,
		"Key":    lua_RangeStmt_Key_getter,
		"Range":  lua_RangeStmt_Range_getter,
		"Tok":    lua_RangeStmt_Tok_getter,
		"TokPos": lua_RangeStmt_TokPos_getter,
		"Value":  lua_RangeStmt_Value_getter,
		"X":      lua_RangeStmt_X_getter,
		"End":    func(L *lua.LState, obj *ast.RangeStmt) lua.LValue { return L.NewFunction(lua_RangeStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.RangeStmt) lua.LValue { return L.NewFunction(lua_RangeStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRangeStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.RangeStmt, idx int) int{
		"Body":   lua_RangeStmt_Body_setter,
		"For":    lua_RangeStmt_For_setter,
		"Key":    lua_RangeStmt_Key_setter,
		"Range":  lua_RangeStmt_Range_setter,
		"Tok":    lua_RangeStmt_Tok_setter,
		"TokPos": lua_RangeStmt_TokPos_setter,
		"Value":  lua_RangeStmt_Value_setter,
		"X":      lua_RangeStmt_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRangeStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.RangeStmt { return new(ast.RangeStmt) }
	convertFunc := RangeStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RangeStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.RangeStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RangeStmt", tb)
}

// ============================================================
//
// # ReturnStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ReturnStmt
// Lua 类型: ReturnStmt
// Metatable 名称: ast.ReturnStmt
// LuaValueToReturnStmt 将 Lua 值转换为 Go *ast.ReturnStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ReturnStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReturnStmt(L *lua.LState, lv lua.LValue) *ast.ReturnStmt {
	return converter.LuaValueToGoGeneric[*ast.ReturnStmt](L, lv)
}

// ReturnStmtToLuaValue 将 Go *ast.ReturnStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReturnStmtToLuaValue(L *lua.LState, obj *ast.ReturnStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ReturnStmt_Results_getter 获取 ReturnStmt.Results 字段值
// Lua 用法: local value = obj.Results
func lua_ReturnStmt_Results_getter(L *lua.LState, obj *ast.ReturnStmt) lua.LValue {
	var Results = L.NewTable()
	if len(obj.Results) > 0 {
		for _, gv := range obj.Results {
			var Results_item = ExprToLuaValue(L, gv)
			Results.Append(Results_item)
		}
	}
	return Results
}

// lua_ReturnStmt_Results_setter 设置 ReturnStmt.Results 字段值
// Lua 用法: obj.Results = value
func lua_ReturnStmt_Results_setter(L *lua.LState, obj *ast.ReturnStmt, index int) int {
	var Results = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Results = append(Results, gv)
		}
	}
	obj.Results = Results
	return 0
}

// lua_ReturnStmt_Return_getter 获取 ReturnStmt.Return 字段值
// Lua 用法: local value = obj.Return
func lua_ReturnStmt_Return_getter(L *lua.LState, obj *ast.ReturnStmt) lua.LValue {
	var Return = lua.LNumber(obj.Return)
	return Return
}

// lua_ReturnStmt_Return_setter 设置 ReturnStmt.Return 字段值
// Lua 用法: obj.Return = value
func lua_ReturnStmt_Return_setter(L *lua.LState, obj *ast.ReturnStmt, index int) int {
	var Return = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Return = Return
	return 0
}

func lua_ReturnStmt_End(L *lua.LState) int {
	if obj := LuaValueToReturnStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ReturnStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToReturnStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerReturnStmt 注册 ReturnStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReturnStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ReturnStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ReturnStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.ReturnStmt) lua.LValue{
		"Results": lua_ReturnStmt_Results_getter,
		"Return":  lua_ReturnStmt_Return_getter,
		"End":     func(L *lua.LState, obj *ast.ReturnStmt) lua.LValue { return L.NewFunction(lua_ReturnStmt_End) },
		"Pos":     func(L *lua.LState, obj *ast.ReturnStmt) lua.LValue { return L.NewFunction(lua_ReturnStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReturnStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.ReturnStmt, idx int) int{
		"Results": lua_ReturnStmt_Results_setter,
		"Return":  lua_ReturnStmt_Return_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReturnStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.ReturnStmt { return new(ast.ReturnStmt) }
	convertFunc := ReturnStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ReturnStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ReturnStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ReturnStmt", tb)
}

// ============================================================
//
// # Scope - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.Scope
// Lua 类型: Scope
// Metatable 名称: ast.Scope
// LuaValueToScope 将 Lua 值转换为 Go *ast.Scope 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.Scope: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToScope(L *lua.LState, lv lua.LValue) *ast.Scope {
	return converter.LuaValueToGoGeneric[*ast.Scope](L, lv)
}

// ScopeToLuaValue 将 Go *ast.Scope 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ScopeToLuaValue(L *lua.LState, obj *ast.Scope) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Scope_Objects_getter 获取 Scope.Objects 字段值
// Lua 用法: local value = obj.Objects
func lua_Scope_Objects_getter(L *lua.LState, obj *ast.Scope) lua.LValue {
	var Objects = converter.GoGenericToLuaValue(L, obj.Objects)
	return Objects
}

// lua_Scope_Objects_setter 设置 Scope.Objects 字段值
// Lua 用法: obj.Objects = value
func lua_Scope_Objects_setter(L *lua.LState, obj *ast.Scope, index int) int {
	var Objects = converter.LuaValueToGoGeneric[map[string]*ast.Object](L, L.Get(index))
	obj.Objects = Objects
	return 0
}

// lua_Scope_Outer_getter 获取 Scope.Outer 字段值
// Lua 用法: local value = obj.Outer
func lua_Scope_Outer_getter(L *lua.LState, obj *ast.Scope) lua.LValue {
	var Outer = ScopeToLuaValue(L, obj.Outer)
	return Outer
}

// lua_Scope_Outer_setter 设置 Scope.Outer 字段值
// Lua 用法: obj.Outer = value
func lua_Scope_Outer_setter(L *lua.LState, obj *ast.Scope, index int) int {
	var Outer *ast.Scope
	if value := LuaValueToScope(L, L.Get(index)); value != nil {
		Outer = value
	}
	obj.Outer = Outer
	return 0
}

func lua_Scope_Insert(L *lua.LState) int {
	if obj := LuaValueToScope(L, L.Get(1)); obj != nil {
		var arg1 *ast.Object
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

// registerScope 注册 Scope 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerScope(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.Scope](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Scope"))
	getter := map[string]func(L *lua.LState, obj *ast.Scope) lua.LValue{
		"Objects": lua_Scope_Objects_getter,
		"Outer":   lua_Scope_Outer_getter,
		"Insert":  func(L *lua.LState, obj *ast.Scope) lua.LValue { return L.NewFunction(lua_Scope_Insert) },
		"Lookup":  func(L *lua.LState, obj *ast.Scope) lua.LValue { return L.NewFunction(lua_Scope_Lookup) },
		"String":  func(L *lua.LState, obj *ast.Scope) lua.LValue { return L.NewFunction(lua_Scope_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToScope)))

	setter := map[string]func(L *lua.LState, obj *ast.Scope, idx int) int{
		"Objects": lua_Scope_Objects_setter,
		"Outer":   lua_Scope_Outer_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToScope)))

	// 注册构造方法
	creatorFunc := func() *ast.Scope { return new(ast.Scope) }
	convertFunc := ScopeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Scope"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.Scope](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Scope", tb)
}

// ============================================================
//
// # SelectStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.SelectStmt
// Lua 类型: SelectStmt
// Metatable 名称: ast.SelectStmt
// LuaValueToSelectStmt 将 Lua 值转换为 Go *ast.SelectStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.SelectStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelectStmt(L *lua.LState, lv lua.LValue) *ast.SelectStmt {
	return converter.LuaValueToGoGeneric[*ast.SelectStmt](L, lv)
}

// SelectStmtToLuaValue 将 Go *ast.SelectStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectStmtToLuaValue(L *lua.LState, obj *ast.SelectStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SelectStmt_Body_getter 获取 SelectStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_SelectStmt_Body_getter(L *lua.LState, obj *ast.SelectStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_SelectStmt_Body_setter 设置 SelectStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_SelectStmt_Body_setter(L *lua.LState, obj *ast.SelectStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_SelectStmt_Select_getter 获取 SelectStmt.Select 字段值
// Lua 用法: local value = obj.Select
func lua_SelectStmt_Select_getter(L *lua.LState, obj *ast.SelectStmt) lua.LValue {
	var Select = lua.LNumber(obj.Select)
	return Select
}

// lua_SelectStmt_Select_setter 设置 SelectStmt.Select 字段值
// Lua 用法: obj.Select = value
func lua_SelectStmt_Select_setter(L *lua.LState, obj *ast.SelectStmt, index int) int {
	var Select = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Select = Select
	return 0
}

func lua_SelectStmt_End(L *lua.LState) int {
	if obj := LuaValueToSelectStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_SelectStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToSelectStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSelectStmt 注册 SelectStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.SelectStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.SelectStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.SelectStmt) lua.LValue{
		"Body":   lua_SelectStmt_Body_getter,
		"Select": lua_SelectStmt_Select_getter,
		"End":    func(L *lua.LState, obj *ast.SelectStmt) lua.LValue { return L.NewFunction(lua_SelectStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.SelectStmt) lua.LValue { return L.NewFunction(lua_SelectStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelectStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.SelectStmt, idx int) int{
		"Body":   lua_SelectStmt_Body_setter,
		"Select": lua_SelectStmt_Select_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelectStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.SelectStmt { return new(ast.SelectStmt) }
	convertFunc := SelectStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.SelectStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SelectStmt", tb)
}

// ============================================================
//
// # SelectorExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.SelectorExpr
// Lua 类型: SelectorExpr
// Metatable 名称: ast.SelectorExpr
// LuaValueToSelectorExpr 将 Lua 值转换为 Go *ast.SelectorExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.SelectorExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSelectorExpr(L *lua.LState, lv lua.LValue) *ast.SelectorExpr {
	return converter.LuaValueToGoGeneric[*ast.SelectorExpr](L, lv)
}

// SelectorExprToLuaValue 将 Go *ast.SelectorExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SelectorExprToLuaValue(L *lua.LState, obj *ast.SelectorExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SelectorExpr_Sel_getter 获取 SelectorExpr.Sel 字段值
// Lua 用法: local value = obj.Sel
func lua_SelectorExpr_Sel_getter(L *lua.LState, obj *ast.SelectorExpr) lua.LValue {
	var Sel = IdentToLuaValue(L, obj.Sel)
	return Sel
}

// lua_SelectorExpr_Sel_setter 设置 SelectorExpr.Sel 字段值
// Lua 用法: obj.Sel = value
func lua_SelectorExpr_Sel_setter(L *lua.LState, obj *ast.SelectorExpr, index int) int {
	var Sel *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Sel = value
	}
	obj.Sel = Sel
	return 0
}

// lua_SelectorExpr_X_getter 获取 SelectorExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_SelectorExpr_X_getter(L *lua.LState, obj *ast.SelectorExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_SelectorExpr_X_setter 设置 SelectorExpr.X 字段值
// Lua 用法: obj.X = value
func lua_SelectorExpr_X_setter(L *lua.LState, obj *ast.SelectorExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_SelectorExpr_End(L *lua.LState) int {
	if obj := LuaValueToSelectorExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_SelectorExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToSelectorExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSelectorExpr 注册 SelectorExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSelectorExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.SelectorExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.SelectorExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.SelectorExpr) lua.LValue{
		"Sel": lua_SelectorExpr_Sel_getter,
		"X":   lua_SelectorExpr_X_getter,
		"End": func(L *lua.LState, obj *ast.SelectorExpr) lua.LValue { return L.NewFunction(lua_SelectorExpr_End) },
		"Pos": func(L *lua.LState, obj *ast.SelectorExpr) lua.LValue { return L.NewFunction(lua_SelectorExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSelectorExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.SelectorExpr, idx int) int{
		"Sel": lua_SelectorExpr_Sel_setter,
		"X":   lua_SelectorExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSelectorExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.SelectorExpr { return new(ast.SelectorExpr) }
	convertFunc := SelectorExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SelectorExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.SelectorExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SelectorExpr", tb)
}

// ============================================================
//
// # SendStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.SendStmt
// Lua 类型: SendStmt
// Metatable 名称: ast.SendStmt
// LuaValueToSendStmt 将 Lua 值转换为 Go *ast.SendStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.SendStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSendStmt(L *lua.LState, lv lua.LValue) *ast.SendStmt {
	return converter.LuaValueToGoGeneric[*ast.SendStmt](L, lv)
}

// SendStmtToLuaValue 将 Go *ast.SendStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SendStmtToLuaValue(L *lua.LState, obj *ast.SendStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SendStmt_Arrow_getter 获取 SendStmt.Arrow 字段值
// Lua 用法: local value = obj.Arrow
func lua_SendStmt_Arrow_getter(L *lua.LState, obj *ast.SendStmt) lua.LValue {
	var Arrow = lua.LNumber(obj.Arrow)
	return Arrow
}

// lua_SendStmt_Arrow_setter 设置 SendStmt.Arrow 字段值
// Lua 用法: obj.Arrow = value
func lua_SendStmt_Arrow_setter(L *lua.LState, obj *ast.SendStmt, index int) int {
	var Arrow = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Arrow = Arrow
	return 0
}

// lua_SendStmt_Chan_getter 获取 SendStmt.Chan 字段值
// Lua 用法: local value = obj.Chan
func lua_SendStmt_Chan_getter(L *lua.LState, obj *ast.SendStmt) lua.LValue {
	var Chan = ExprToLuaValue(L, obj.Chan)
	return Chan
}

// lua_SendStmt_Chan_setter 设置 SendStmt.Chan 字段值
// Lua 用法: obj.Chan = value
func lua_SendStmt_Chan_setter(L *lua.LState, obj *ast.SendStmt, index int) int {
	var Chan ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Chan = value
	}
	obj.Chan = Chan
	return 0
}

// lua_SendStmt_Value_getter 获取 SendStmt.Value 字段值
// Lua 用法: local value = obj.Value
func lua_SendStmt_Value_getter(L *lua.LState, obj *ast.SendStmt) lua.LValue {
	var Value = ExprToLuaValue(L, obj.Value)
	return Value
}

// lua_SendStmt_Value_setter 设置 SendStmt.Value 字段值
// Lua 用法: obj.Value = value
func lua_SendStmt_Value_setter(L *lua.LState, obj *ast.SendStmt, index int) int {
	var Value ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

func lua_SendStmt_End(L *lua.LState) int {
	if obj := LuaValueToSendStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_SendStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToSendStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSendStmt 注册 SendStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSendStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.SendStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.SendStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.SendStmt) lua.LValue{
		"Arrow": lua_SendStmt_Arrow_getter,
		"Chan":  lua_SendStmt_Chan_getter,
		"Value": lua_SendStmt_Value_getter,
		"End":   func(L *lua.LState, obj *ast.SendStmt) lua.LValue { return L.NewFunction(lua_SendStmt_End) },
		"Pos":   func(L *lua.LState, obj *ast.SendStmt) lua.LValue { return L.NewFunction(lua_SendStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSendStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.SendStmt, idx int) int{
		"Arrow": lua_SendStmt_Arrow_setter,
		"Chan":  lua_SendStmt_Chan_setter,
		"Value": lua_SendStmt_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSendStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.SendStmt { return new(ast.SendStmt) }
	convertFunc := SendStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SendStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.SendStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SendStmt", tb)
}

// ============================================================
//
// # SliceExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.SliceExpr
// Lua 类型: SliceExpr
// Metatable 名称: ast.SliceExpr
// LuaValueToSliceExpr 将 Lua 值转换为 Go *ast.SliceExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.SliceExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSliceExpr(L *lua.LState, lv lua.LValue) *ast.SliceExpr {
	return converter.LuaValueToGoGeneric[*ast.SliceExpr](L, lv)
}

// SliceExprToLuaValue 将 Go *ast.SliceExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SliceExprToLuaValue(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SliceExpr_High_getter 获取 SliceExpr.High 字段值
// Lua 用法: local value = obj.High
func lua_SliceExpr_High_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var High = ExprToLuaValue(L, obj.High)
	return High
}

// lua_SliceExpr_High_setter 设置 SliceExpr.High 字段值
// Lua 用法: obj.High = value
func lua_SliceExpr_High_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var High ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		High = value
	}
	obj.High = High
	return 0
}

// lua_SliceExpr_Lbrack_getter 获取 SliceExpr.Lbrack 字段值
// Lua 用法: local value = obj.Lbrack
func lua_SliceExpr_Lbrack_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var Lbrack = lua.LNumber(obj.Lbrack)
	return Lbrack
}

// lua_SliceExpr_Lbrack_setter 设置 SliceExpr.Lbrack 字段值
// Lua 用法: obj.Lbrack = value
func lua_SliceExpr_Lbrack_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var Lbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lbrack = Lbrack
	return 0
}

// lua_SliceExpr_Low_getter 获取 SliceExpr.Low 字段值
// Lua 用法: local value = obj.Low
func lua_SliceExpr_Low_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var Low = ExprToLuaValue(L, obj.Low)
	return Low
}

// lua_SliceExpr_Low_setter 设置 SliceExpr.Low 字段值
// Lua 用法: obj.Low = value
func lua_SliceExpr_Low_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var Low ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Low = value
	}
	obj.Low = Low
	return 0
}

// lua_SliceExpr_Max_getter 获取 SliceExpr.Max 字段值
// Lua 用法: local value = obj.Max
func lua_SliceExpr_Max_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var Max = ExprToLuaValue(L, obj.Max)
	return Max
}

// lua_SliceExpr_Max_setter 设置 SliceExpr.Max 字段值
// Lua 用法: obj.Max = value
func lua_SliceExpr_Max_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var Max ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Max = value
	}
	obj.Max = Max
	return 0
}

// lua_SliceExpr_Rbrack_getter 获取 SliceExpr.Rbrack 字段值
// Lua 用法: local value = obj.Rbrack
func lua_SliceExpr_Rbrack_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var Rbrack = lua.LNumber(obj.Rbrack)
	return Rbrack
}

// lua_SliceExpr_Rbrack_setter 设置 SliceExpr.Rbrack 字段值
// Lua 用法: obj.Rbrack = value
func lua_SliceExpr_Rbrack_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var Rbrack = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rbrack = Rbrack
	return 0
}

// lua_SliceExpr_Slice3_getter 获取 SliceExpr.Slice3 字段值
// Lua 用法: local value = obj.Slice3
func lua_SliceExpr_Slice3_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var Slice3 = lua.LBool(obj.Slice3)
	return Slice3
}

// lua_SliceExpr_Slice3_setter 设置 SliceExpr.Slice3 字段值
// Lua 用法: obj.Slice3 = value
func lua_SliceExpr_Slice3_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var Slice3 = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Slice3 = Slice3
	return 0
}

// lua_SliceExpr_X_getter 获取 SliceExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_SliceExpr_X_getter(L *lua.LState, obj *ast.SliceExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_SliceExpr_X_setter 设置 SliceExpr.X 字段值
// Lua 用法: obj.X = value
func lua_SliceExpr_X_setter(L *lua.LState, obj *ast.SliceExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_SliceExpr_End(L *lua.LState) int {
	if obj := LuaValueToSliceExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_SliceExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToSliceExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSliceExpr 注册 SliceExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSliceExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.SliceExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.SliceExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.SliceExpr) lua.LValue{
		"High":   lua_SliceExpr_High_getter,
		"Lbrack": lua_SliceExpr_Lbrack_getter,
		"Low":    lua_SliceExpr_Low_getter,
		"Max":    lua_SliceExpr_Max_getter,
		"Rbrack": lua_SliceExpr_Rbrack_getter,
		"Slice3": lua_SliceExpr_Slice3_getter,
		"X":      lua_SliceExpr_X_getter,
		"End":    func(L *lua.LState, obj *ast.SliceExpr) lua.LValue { return L.NewFunction(lua_SliceExpr_End) },
		"Pos":    func(L *lua.LState, obj *ast.SliceExpr) lua.LValue { return L.NewFunction(lua_SliceExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSliceExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.SliceExpr, idx int) int{
		"High":   lua_SliceExpr_High_setter,
		"Lbrack": lua_SliceExpr_Lbrack_setter,
		"Low":    lua_SliceExpr_Low_setter,
		"Max":    lua_SliceExpr_Max_setter,
		"Rbrack": lua_SliceExpr_Rbrack_setter,
		"Slice3": lua_SliceExpr_Slice3_setter,
		"X":      lua_SliceExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSliceExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.SliceExpr { return new(ast.SliceExpr) }
	convertFunc := SliceExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SliceExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.SliceExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SliceExpr", tb)
}

// ============================================================
//
// # Spec - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Spec
// Lua 类型: Spec
// Metatable 名称: ast.Spec
// LuaValueToSpec 将 Lua 值转换为 Go ast.Spec 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Spec: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSpec(L *lua.LState, lv lua.LValue) ast.Spec {
	return converter.LuaValueToGoGeneric[ast.Spec](L, lv)
}

// SpecToLuaValue 将 Go ast.Spec 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SpecToLuaValue(L *lua.LState, obj ast.Spec) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Spec_End(L *lua.LState) int {
	if obj := LuaValueToSpec(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Spec_Pos(L *lua.LState) int {
	if obj := LuaValueToSpec(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSpec 注册 Spec 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSpec(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Spec](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Spec"))
	getter := map[string]func(L *lua.LState, obj ast.Spec) lua.LValue{
		"End": func(L *lua.LState, obj ast.Spec) lua.LValue { return L.NewFunction(lua_Spec_End) },
		"Pos": func(L *lua.LState, obj ast.Spec) lua.LValue { return L.NewFunction(lua_Spec_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSpec)))

	setter := map[string]func(L *lua.LState, obj ast.Spec, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSpec)))

	// 注册构造方法
	creatorFunc := func() ast.Spec { return nil }
	convertFunc := SpecToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Spec"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Spec](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Spec", tb)
}

// ============================================================
//
// # StarExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.StarExpr
// Lua 类型: StarExpr
// Metatable 名称: ast.StarExpr
// LuaValueToStarExpr 将 Lua 值转换为 Go *ast.StarExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.StarExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStarExpr(L *lua.LState, lv lua.LValue) *ast.StarExpr {
	return converter.LuaValueToGoGeneric[*ast.StarExpr](L, lv)
}

// StarExprToLuaValue 将 Go *ast.StarExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StarExprToLuaValue(L *lua.LState, obj *ast.StarExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_StarExpr_Star_getter 获取 StarExpr.Star 字段值
// Lua 用法: local value = obj.Star
func lua_StarExpr_Star_getter(L *lua.LState, obj *ast.StarExpr) lua.LValue {
	var Star = lua.LNumber(obj.Star)
	return Star
}

// lua_StarExpr_Star_setter 设置 StarExpr.Star 字段值
// Lua 用法: obj.Star = value
func lua_StarExpr_Star_setter(L *lua.LState, obj *ast.StarExpr, index int) int {
	var Star = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Star = Star
	return 0
}

// lua_StarExpr_X_getter 获取 StarExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_StarExpr_X_getter(L *lua.LState, obj *ast.StarExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_StarExpr_X_setter 设置 StarExpr.X 字段值
// Lua 用法: obj.X = value
func lua_StarExpr_X_setter(L *lua.LState, obj *ast.StarExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_StarExpr_End(L *lua.LState) int {
	if obj := LuaValueToStarExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_StarExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToStarExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerStarExpr 注册 StarExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStarExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.StarExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.StarExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.StarExpr) lua.LValue{
		"Star": lua_StarExpr_Star_getter,
		"X":    lua_StarExpr_X_getter,
		"End":  func(L *lua.LState, obj *ast.StarExpr) lua.LValue { return L.NewFunction(lua_StarExpr_End) },
		"Pos":  func(L *lua.LState, obj *ast.StarExpr) lua.LValue { return L.NewFunction(lua_StarExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStarExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.StarExpr, idx int) int{
		"Star": lua_StarExpr_Star_setter,
		"X":    lua_StarExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStarExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.StarExpr { return new(ast.StarExpr) }
	convertFunc := StarExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StarExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.StarExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StarExpr", tb)
}

// ============================================================
//
// # Stmt - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Stmt
// Lua 类型: Stmt
// Metatable 名称: ast.Stmt
// LuaValueToStmt 将 Lua 值转换为 Go ast.Stmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Stmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStmt(L *lua.LState, lv lua.LValue) ast.Stmt {
	return converter.LuaValueToGoGeneric[ast.Stmt](L, lv)
}

// StmtToLuaValue 将 Go ast.Stmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StmtToLuaValue(L *lua.LState, obj ast.Stmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Stmt_End(L *lua.LState) int {
	if obj := LuaValueToStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_Stmt_Pos(L *lua.LState) int {
	if obj := LuaValueToStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerStmt 注册 Stmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Stmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Stmt"))
	getter := map[string]func(L *lua.LState, obj ast.Stmt) lua.LValue{
		"End": func(L *lua.LState, obj ast.Stmt) lua.LValue { return L.NewFunction(lua_Stmt_End) },
		"Pos": func(L *lua.LState, obj ast.Stmt) lua.LValue { return L.NewFunction(lua_Stmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStmt)))

	setter := map[string]func(L *lua.LState, obj ast.Stmt, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStmt)))

	// 注册构造方法
	creatorFunc := func() ast.Stmt { return nil }
	convertFunc := StmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Stmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Stmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Stmt", tb)
}

// ============================================================
//
// # StructType - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.StructType
// Lua 类型: StructType
// Metatable 名称: ast.StructType
// LuaValueToStructType 将 Lua 值转换为 Go *ast.StructType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.StructType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStructType(L *lua.LState, lv lua.LValue) *ast.StructType {
	return converter.LuaValueToGoGeneric[*ast.StructType](L, lv)
}

// StructTypeToLuaValue 将 Go *ast.StructType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StructTypeToLuaValue(L *lua.LState, obj *ast.StructType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_StructType_Fields_getter 获取 StructType.Fields 字段值
// Lua 用法: local value = obj.Fields
func lua_StructType_Fields_getter(L *lua.LState, obj *ast.StructType) lua.LValue {
	var Fields = FieldListToLuaValue(L, obj.Fields)
	return Fields
}

// lua_StructType_Fields_setter 设置 StructType.Fields 字段值
// Lua 用法: obj.Fields = value
func lua_StructType_Fields_setter(L *lua.LState, obj *ast.StructType, index int) int {
	var Fields *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		Fields = value
	}
	obj.Fields = Fields
	return 0
}

// lua_StructType_Incomplete_getter 获取 StructType.Incomplete 字段值
// Lua 用法: local value = obj.Incomplete
func lua_StructType_Incomplete_getter(L *lua.LState, obj *ast.StructType) lua.LValue {
	var Incomplete = lua.LBool(obj.Incomplete)
	return Incomplete
}

// lua_StructType_Incomplete_setter 设置 StructType.Incomplete 字段值
// Lua 用法: obj.Incomplete = value
func lua_StructType_Incomplete_setter(L *lua.LState, obj *ast.StructType, index int) int {
	var Incomplete = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Incomplete = Incomplete
	return 0
}

// lua_StructType_Struct_getter 获取 StructType.Struct 字段值
// Lua 用法: local value = obj.Struct
func lua_StructType_Struct_getter(L *lua.LState, obj *ast.StructType) lua.LValue {
	var Struct = lua.LNumber(obj.Struct)
	return Struct
}

// lua_StructType_Struct_setter 设置 StructType.Struct 字段值
// Lua 用法: obj.Struct = value
func lua_StructType_Struct_setter(L *lua.LState, obj *ast.StructType, index int) int {
	var Struct = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Struct = Struct
	return 0
}

func lua_StructType_End(L *lua.LState) int {
	if obj := LuaValueToStructType(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_StructType_Pos(L *lua.LState) int {
	if obj := LuaValueToStructType(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerStructType 注册 StructType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStructType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.StructType](L)
	L.SetField(mt, "__metatable", lua.LString("ast.StructType"))
	getter := map[string]func(L *lua.LState, obj *ast.StructType) lua.LValue{
		"Fields":     lua_StructType_Fields_getter,
		"Incomplete": lua_StructType_Incomplete_getter,
		"Struct":     lua_StructType_Struct_getter,
		"End":        func(L *lua.LState, obj *ast.StructType) lua.LValue { return L.NewFunction(lua_StructType_End) },
		"Pos":        func(L *lua.LState, obj *ast.StructType) lua.LValue { return L.NewFunction(lua_StructType_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToStructType)))

	setter := map[string]func(L *lua.LState, obj *ast.StructType, idx int) int{
		"Fields":     lua_StructType_Fields_setter,
		"Incomplete": lua_StructType_Incomplete_setter,
		"Struct":     lua_StructType_Struct_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToStructType)))

	// 注册构造方法
	creatorFunc := func() *ast.StructType { return new(ast.StructType) }
	convertFunc := StructTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("StructType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.StructType](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("StructType", tb)
}

// ============================================================
//
// # SwitchStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.SwitchStmt
// Lua 类型: SwitchStmt
// Metatable 名称: ast.SwitchStmt
// LuaValueToSwitchStmt 将 Lua 值转换为 Go *ast.SwitchStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.SwitchStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSwitchStmt(L *lua.LState, lv lua.LValue) *ast.SwitchStmt {
	return converter.LuaValueToGoGeneric[*ast.SwitchStmt](L, lv)
}

// SwitchStmtToLuaValue 将 Go *ast.SwitchStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SwitchStmtToLuaValue(L *lua.LState, obj *ast.SwitchStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SwitchStmt_Body_getter 获取 SwitchStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_SwitchStmt_Body_getter(L *lua.LState, obj *ast.SwitchStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_SwitchStmt_Body_setter 设置 SwitchStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_SwitchStmt_Body_setter(L *lua.LState, obj *ast.SwitchStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_SwitchStmt_Init_getter 获取 SwitchStmt.Init 字段值
// Lua 用法: local value = obj.Init
func lua_SwitchStmt_Init_getter(L *lua.LState, obj *ast.SwitchStmt) lua.LValue {
	var Init = StmtToLuaValue(L, obj.Init)
	return Init
}

// lua_SwitchStmt_Init_setter 设置 SwitchStmt.Init 字段值
// Lua 用法: obj.Init = value
func lua_SwitchStmt_Init_setter(L *lua.LState, obj *ast.SwitchStmt, index int) int {
	var Init ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Init = value
	}
	obj.Init = Init
	return 0
}

// lua_SwitchStmt_Switch_getter 获取 SwitchStmt.Switch 字段值
// Lua 用法: local value = obj.Switch
func lua_SwitchStmt_Switch_getter(L *lua.LState, obj *ast.SwitchStmt) lua.LValue {
	var Switch = lua.LNumber(obj.Switch)
	return Switch
}

// lua_SwitchStmt_Switch_setter 设置 SwitchStmt.Switch 字段值
// Lua 用法: obj.Switch = value
func lua_SwitchStmt_Switch_setter(L *lua.LState, obj *ast.SwitchStmt, index int) int {
	var Switch = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Switch = Switch
	return 0
}

// lua_SwitchStmt_Tag_getter 获取 SwitchStmt.Tag 字段值
// Lua 用法: local value = obj.Tag
func lua_SwitchStmt_Tag_getter(L *lua.LState, obj *ast.SwitchStmt) lua.LValue {
	var Tag = ExprToLuaValue(L, obj.Tag)
	return Tag
}

// lua_SwitchStmt_Tag_setter 设置 SwitchStmt.Tag 字段值
// Lua 用法: obj.Tag = value
func lua_SwitchStmt_Tag_setter(L *lua.LState, obj *ast.SwitchStmt, index int) int {
	var Tag ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Tag = value
	}
	obj.Tag = Tag
	return 0
}

func lua_SwitchStmt_End(L *lua.LState) int {
	if obj := LuaValueToSwitchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_SwitchStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToSwitchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerSwitchStmt 注册 SwitchStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSwitchStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.SwitchStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.SwitchStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.SwitchStmt) lua.LValue{
		"Body":   lua_SwitchStmt_Body_getter,
		"Init":   lua_SwitchStmt_Init_getter,
		"Switch": lua_SwitchStmt_Switch_getter,
		"Tag":    lua_SwitchStmt_Tag_getter,
		"End":    func(L *lua.LState, obj *ast.SwitchStmt) lua.LValue { return L.NewFunction(lua_SwitchStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.SwitchStmt) lua.LValue { return L.NewFunction(lua_SwitchStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSwitchStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.SwitchStmt, idx int) int{
		"Body":   lua_SwitchStmt_Body_setter,
		"Init":   lua_SwitchStmt_Init_setter,
		"Switch": lua_SwitchStmt_Switch_setter,
		"Tag":    lua_SwitchStmt_Tag_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSwitchStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.SwitchStmt { return new(ast.SwitchStmt) }
	convertFunc := SwitchStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SwitchStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.SwitchStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SwitchStmt", tb)
}

// ============================================================
//
// # TypeAssertExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.TypeAssertExpr
// Lua 类型: TypeAssertExpr
// Metatable 名称: ast.TypeAssertExpr
// LuaValueToTypeAssertExpr 将 Lua 值转换为 Go *ast.TypeAssertExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.TypeAssertExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeAssertExpr(L *lua.LState, lv lua.LValue) *ast.TypeAssertExpr {
	return converter.LuaValueToGoGeneric[*ast.TypeAssertExpr](L, lv)
}

// TypeAssertExprToLuaValue 将 Go *ast.TypeAssertExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeAssertExprToLuaValue(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TypeAssertExpr_Lparen_getter 获取 TypeAssertExpr.Lparen 字段值
// Lua 用法: local value = obj.Lparen
func lua_TypeAssertExpr_Lparen_getter(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue {
	var Lparen = lua.LNumber(obj.Lparen)
	return Lparen
}

// lua_TypeAssertExpr_Lparen_setter 设置 TypeAssertExpr.Lparen 字段值
// Lua 用法: obj.Lparen = value
func lua_TypeAssertExpr_Lparen_setter(L *lua.LState, obj *ast.TypeAssertExpr, index int) int {
	var Lparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Lparen = Lparen
	return 0
}

// lua_TypeAssertExpr_Rparen_getter 获取 TypeAssertExpr.Rparen 字段值
// Lua 用法: local value = obj.Rparen
func lua_TypeAssertExpr_Rparen_getter(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue {
	var Rparen = lua.LNumber(obj.Rparen)
	return Rparen
}

// lua_TypeAssertExpr_Rparen_setter 设置 TypeAssertExpr.Rparen 字段值
// Lua 用法: obj.Rparen = value
func lua_TypeAssertExpr_Rparen_setter(L *lua.LState, obj *ast.TypeAssertExpr, index int) int {
	var Rparen = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Rparen = Rparen
	return 0
}

// lua_TypeAssertExpr_Type_getter 获取 TypeAssertExpr.Type 字段值
// Lua 用法: local value = obj.Type
func lua_TypeAssertExpr_Type_getter(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue {
	var Type = ExprToLuaValue(L, obj.Type)
	return Type
}

// lua_TypeAssertExpr_Type_setter 设置 TypeAssertExpr.Type 字段值
// Lua 用法: obj.Type = value
func lua_TypeAssertExpr_Type_setter(L *lua.LState, obj *ast.TypeAssertExpr, index int) int {
	var Type ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_TypeAssertExpr_X_getter 获取 TypeAssertExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_TypeAssertExpr_X_getter(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_TypeAssertExpr_X_setter 设置 TypeAssertExpr.X 字段值
// Lua 用法: obj.X = value
func lua_TypeAssertExpr_X_setter(L *lua.LState, obj *ast.TypeAssertExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_TypeAssertExpr_End(L *lua.LState) int {
	if obj := LuaValueToTypeAssertExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_TypeAssertExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToTypeAssertExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerTypeAssertExpr 注册 TypeAssertExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeAssertExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.TypeAssertExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.TypeAssertExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue{
		"Lparen": lua_TypeAssertExpr_Lparen_getter,
		"Rparen": lua_TypeAssertExpr_Rparen_getter,
		"Type":   lua_TypeAssertExpr_Type_getter,
		"X":      lua_TypeAssertExpr_X_getter,
		"End":    func(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue { return L.NewFunction(lua_TypeAssertExpr_End) },
		"Pos":    func(L *lua.LState, obj *ast.TypeAssertExpr) lua.LValue { return L.NewFunction(lua_TypeAssertExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeAssertExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.TypeAssertExpr, idx int) int{
		"Lparen": lua_TypeAssertExpr_Lparen_setter,
		"Rparen": lua_TypeAssertExpr_Rparen_setter,
		"Type":   lua_TypeAssertExpr_Type_setter,
		"X":      lua_TypeAssertExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeAssertExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.TypeAssertExpr { return new(ast.TypeAssertExpr) }
	convertFunc := TypeAssertExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeAssertExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.TypeAssertExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeAssertExpr", tb)
}

// ============================================================
//
// # TypeSpec - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.TypeSpec
// Lua 类型: TypeSpec
// Metatable 名称: ast.TypeSpec
// LuaValueToTypeSpec 将 Lua 值转换为 Go *ast.TypeSpec 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.TypeSpec: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeSpec(L *lua.LState, lv lua.LValue) *ast.TypeSpec {
	return converter.LuaValueToGoGeneric[*ast.TypeSpec](L, lv)
}

// TypeSpecToLuaValue 将 Go *ast.TypeSpec 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeSpecToLuaValue(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TypeSpec_Assign_getter 获取 TypeSpec.Assign 字段值
// Lua 用法: local value = obj.Assign
func lua_TypeSpec_Assign_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var Assign = lua.LNumber(obj.Assign)
	return Assign
}

// lua_TypeSpec_Assign_setter 设置 TypeSpec.Assign 字段值
// Lua 用法: obj.Assign = value
func lua_TypeSpec_Assign_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var Assign = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Assign = Assign
	return 0
}

// lua_TypeSpec_Comment_getter 获取 TypeSpec.Comment 字段值
// Lua 用法: local value = obj.Comment
func lua_TypeSpec_Comment_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var Comment = CommentGroupToLuaValue(L, obj.Comment)
	return Comment
}

// lua_TypeSpec_Comment_setter 设置 TypeSpec.Comment 字段值
// Lua 用法: obj.Comment = value
func lua_TypeSpec_Comment_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var Comment *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Comment = value
	}
	obj.Comment = Comment
	return 0
}

// lua_TypeSpec_Doc_getter 获取 TypeSpec.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_TypeSpec_Doc_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_TypeSpec_Doc_setter 设置 TypeSpec.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_TypeSpec_Doc_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_TypeSpec_Name_getter 获取 TypeSpec.Name 字段值
// Lua 用法: local value = obj.Name
func lua_TypeSpec_Name_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var Name = IdentToLuaValue(L, obj.Name)
	return Name
}

// lua_TypeSpec_Name_setter 设置 TypeSpec.Name 字段值
// Lua 用法: obj.Name = value
func lua_TypeSpec_Name_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var Name *ast.Ident
	if value := LuaValueToIdent(L, L.Get(index)); value != nil {
		Name = value
	}
	obj.Name = Name
	return 0
}

// lua_TypeSpec_Type_getter 获取 TypeSpec.Type 字段值
// Lua 用法: local value = obj.Type
func lua_TypeSpec_Type_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var Type = ExprToLuaValue(L, obj.Type)
	return Type
}

// lua_TypeSpec_Type_setter 设置 TypeSpec.Type 字段值
// Lua 用法: obj.Type = value
func lua_TypeSpec_Type_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var Type ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_TypeSpec_TypeParams_getter 获取 TypeSpec.TypeParams 字段值
// Lua 用法: local value = obj.TypeParams
func lua_TypeSpec_TypeParams_getter(L *lua.LState, obj *ast.TypeSpec) lua.LValue {
	var TypeParams = FieldListToLuaValue(L, obj.TypeParams)
	return TypeParams
}

// lua_TypeSpec_TypeParams_setter 设置 TypeSpec.TypeParams 字段值
// Lua 用法: obj.TypeParams = value
func lua_TypeSpec_TypeParams_setter(L *lua.LState, obj *ast.TypeSpec, index int) int {
	var TypeParams *ast.FieldList
	if value := LuaValueToFieldList(L, L.Get(index)); value != nil {
		TypeParams = value
	}
	obj.TypeParams = TypeParams
	return 0
}

func lua_TypeSpec_End(L *lua.LState) int {
	if obj := LuaValueToTypeSpec(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_TypeSpec_Pos(L *lua.LState) int {
	if obj := LuaValueToTypeSpec(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerTypeSpec 注册 TypeSpec 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeSpec(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.TypeSpec](L)
	L.SetField(mt, "__metatable", lua.LString("ast.TypeSpec"))
	getter := map[string]func(L *lua.LState, obj *ast.TypeSpec) lua.LValue{
		"Assign":     lua_TypeSpec_Assign_getter,
		"Comment":    lua_TypeSpec_Comment_getter,
		"Doc":        lua_TypeSpec_Doc_getter,
		"Name":       lua_TypeSpec_Name_getter,
		"Type":       lua_TypeSpec_Type_getter,
		"TypeParams": lua_TypeSpec_TypeParams_getter,
		"End":        func(L *lua.LState, obj *ast.TypeSpec) lua.LValue { return L.NewFunction(lua_TypeSpec_End) },
		"Pos":        func(L *lua.LState, obj *ast.TypeSpec) lua.LValue { return L.NewFunction(lua_TypeSpec_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeSpec)))

	setter := map[string]func(L *lua.LState, obj *ast.TypeSpec, idx int) int{
		"Assign":     lua_TypeSpec_Assign_setter,
		"Comment":    lua_TypeSpec_Comment_setter,
		"Doc":        lua_TypeSpec_Doc_setter,
		"Name":       lua_TypeSpec_Name_setter,
		"Type":       lua_TypeSpec_Type_setter,
		"TypeParams": lua_TypeSpec_TypeParams_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeSpec)))

	// 注册构造方法
	creatorFunc := func() *ast.TypeSpec { return new(ast.TypeSpec) }
	convertFunc := TypeSpecToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeSpec"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.TypeSpec](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeSpec", tb)
}

// ============================================================
//
// # TypeSwitchStmt - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.TypeSwitchStmt
// Lua 类型: TypeSwitchStmt
// Metatable 名称: ast.TypeSwitchStmt
// LuaValueToTypeSwitchStmt 将 Lua 值转换为 Go *ast.TypeSwitchStmt 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.TypeSwitchStmt: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTypeSwitchStmt(L *lua.LState, lv lua.LValue) *ast.TypeSwitchStmt {
	return converter.LuaValueToGoGeneric[*ast.TypeSwitchStmt](L, lv)
}

// TypeSwitchStmtToLuaValue 将 Go *ast.TypeSwitchStmt 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TypeSwitchStmtToLuaValue(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TypeSwitchStmt_Assign_getter 获取 TypeSwitchStmt.Assign 字段值
// Lua 用法: local value = obj.Assign
func lua_TypeSwitchStmt_Assign_getter(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue {
	var Assign = StmtToLuaValue(L, obj.Assign)
	return Assign
}

// lua_TypeSwitchStmt_Assign_setter 设置 TypeSwitchStmt.Assign 字段值
// Lua 用法: obj.Assign = value
func lua_TypeSwitchStmt_Assign_setter(L *lua.LState, obj *ast.TypeSwitchStmt, index int) int {
	var Assign ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Assign = value
	}
	obj.Assign = Assign
	return 0
}

// lua_TypeSwitchStmt_Body_getter 获取 TypeSwitchStmt.Body 字段值
// Lua 用法: local value = obj.Body
func lua_TypeSwitchStmt_Body_getter(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue {
	var Body = BlockStmtToLuaValue(L, obj.Body)
	return Body
}

// lua_TypeSwitchStmt_Body_setter 设置 TypeSwitchStmt.Body 字段值
// Lua 用法: obj.Body = value
func lua_TypeSwitchStmt_Body_setter(L *lua.LState, obj *ast.TypeSwitchStmt, index int) int {
	var Body *ast.BlockStmt
	if value := LuaValueToBlockStmt(L, L.Get(index)); value != nil {
		Body = value
	}
	obj.Body = Body
	return 0
}

// lua_TypeSwitchStmt_Init_getter 获取 TypeSwitchStmt.Init 字段值
// Lua 用法: local value = obj.Init
func lua_TypeSwitchStmt_Init_getter(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue {
	var Init = StmtToLuaValue(L, obj.Init)
	return Init
}

// lua_TypeSwitchStmt_Init_setter 设置 TypeSwitchStmt.Init 字段值
// Lua 用法: obj.Init = value
func lua_TypeSwitchStmt_Init_setter(L *lua.LState, obj *ast.TypeSwitchStmt, index int) int {
	var Init ast.Stmt
	if value := LuaValueToStmt(L, L.Get(index)); value != nil {
		Init = value
	}
	obj.Init = Init
	return 0
}

// lua_TypeSwitchStmt_Switch_getter 获取 TypeSwitchStmt.Switch 字段值
// Lua 用法: local value = obj.Switch
func lua_TypeSwitchStmt_Switch_getter(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue {
	var Switch = lua.LNumber(obj.Switch)
	return Switch
}

// lua_TypeSwitchStmt_Switch_setter 设置 TypeSwitchStmt.Switch 字段值
// Lua 用法: obj.Switch = value
func lua_TypeSwitchStmt_Switch_setter(L *lua.LState, obj *ast.TypeSwitchStmt, index int) int {
	var Switch = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.Switch = Switch
	return 0
}

func lua_TypeSwitchStmt_End(L *lua.LState) int {
	if obj := LuaValueToTypeSwitchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_TypeSwitchStmt_Pos(L *lua.LState) int {
	if obj := LuaValueToTypeSwitchStmt(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerTypeSwitchStmt 注册 TypeSwitchStmt 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTypeSwitchStmt(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.TypeSwitchStmt](L)
	L.SetField(mt, "__metatable", lua.LString("ast.TypeSwitchStmt"))
	getter := map[string]func(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue{
		"Assign": lua_TypeSwitchStmt_Assign_getter,
		"Body":   lua_TypeSwitchStmt_Body_getter,
		"Init":   lua_TypeSwitchStmt_Init_getter,
		"Switch": lua_TypeSwitchStmt_Switch_getter,
		"End":    func(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue { return L.NewFunction(lua_TypeSwitchStmt_End) },
		"Pos":    func(L *lua.LState, obj *ast.TypeSwitchStmt) lua.LValue { return L.NewFunction(lua_TypeSwitchStmt_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTypeSwitchStmt)))

	setter := map[string]func(L *lua.LState, obj *ast.TypeSwitchStmt, idx int) int{
		"Assign": lua_TypeSwitchStmt_Assign_setter,
		"Body":   lua_TypeSwitchStmt_Body_setter,
		"Init":   lua_TypeSwitchStmt_Init_setter,
		"Switch": lua_TypeSwitchStmt_Switch_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTypeSwitchStmt)))

	// 注册构造方法
	creatorFunc := func() *ast.TypeSwitchStmt { return new(ast.TypeSwitchStmt) }
	convertFunc := TypeSwitchStmtToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TypeSwitchStmt"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.TypeSwitchStmt](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TypeSwitchStmt", tb)
}

// ============================================================
//
// # UnaryExpr - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.UnaryExpr
// Lua 类型: UnaryExpr
// Metatable 名称: ast.UnaryExpr
// LuaValueToUnaryExpr 将 Lua 值转换为 Go *ast.UnaryExpr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.UnaryExpr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnaryExpr(L *lua.LState, lv lua.LValue) *ast.UnaryExpr {
	return converter.LuaValueToGoGeneric[*ast.UnaryExpr](L, lv)
}

// UnaryExprToLuaValue 将 Go *ast.UnaryExpr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnaryExprToLuaValue(L *lua.LState, obj *ast.UnaryExpr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnaryExpr_Op_getter 获取 UnaryExpr.Op 字段值
// Lua 用法: local value = obj.Op
func lua_UnaryExpr_Op_getter(L *lua.LState, obj *ast.UnaryExpr) lua.LValue {
	var Op = lua.LNumber(obj.Op)
	return Op
}

// lua_UnaryExpr_Op_setter 设置 UnaryExpr.Op 字段值
// Lua 用法: obj.Op = value
func lua_UnaryExpr_Op_setter(L *lua.LState, obj *ast.UnaryExpr, index int) int {
	var Op = (token.Token)(lua.LVAsNumber(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_UnaryExpr_OpPos_getter 获取 UnaryExpr.OpPos 字段值
// Lua 用法: local value = obj.OpPos
func lua_UnaryExpr_OpPos_getter(L *lua.LState, obj *ast.UnaryExpr) lua.LValue {
	var OpPos = lua.LNumber(obj.OpPos)
	return OpPos
}

// lua_UnaryExpr_OpPos_setter 设置 UnaryExpr.OpPos 字段值
// Lua 用法: obj.OpPos = value
func lua_UnaryExpr_OpPos_setter(L *lua.LState, obj *ast.UnaryExpr, index int) int {
	var OpPos = (token.Pos)(lua.LVAsNumber(L.Get(index)))
	obj.OpPos = OpPos
	return 0
}

// lua_UnaryExpr_X_getter 获取 UnaryExpr.X 字段值
// Lua 用法: local value = obj.X
func lua_UnaryExpr_X_getter(L *lua.LState, obj *ast.UnaryExpr) lua.LValue {
	var X = ExprToLuaValue(L, obj.X)
	return X
}

// lua_UnaryExpr_X_setter 设置 UnaryExpr.X 字段值
// Lua 用法: obj.X = value
func lua_UnaryExpr_X_setter(L *lua.LState, obj *ast.UnaryExpr, index int) int {
	var X ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		X = value
	}
	obj.X = X
	return 0
}

func lua_UnaryExpr_End(L *lua.LState) int {
	if obj := LuaValueToUnaryExpr(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_UnaryExpr_Pos(L *lua.LState) int {
	if obj := LuaValueToUnaryExpr(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerUnaryExpr 注册 UnaryExpr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnaryExpr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.UnaryExpr](L)
	L.SetField(mt, "__metatable", lua.LString("ast.UnaryExpr"))
	getter := map[string]func(L *lua.LState, obj *ast.UnaryExpr) lua.LValue{
		"Op":    lua_UnaryExpr_Op_getter,
		"OpPos": lua_UnaryExpr_OpPos_getter,
		"X":     lua_UnaryExpr_X_getter,
		"End":   func(L *lua.LState, obj *ast.UnaryExpr) lua.LValue { return L.NewFunction(lua_UnaryExpr_End) },
		"Pos":   func(L *lua.LState, obj *ast.UnaryExpr) lua.LValue { return L.NewFunction(lua_UnaryExpr_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnaryExpr)))

	setter := map[string]func(L *lua.LState, obj *ast.UnaryExpr, idx int) int{
		"Op":    lua_UnaryExpr_Op_setter,
		"OpPos": lua_UnaryExpr_OpPos_setter,
		"X":     lua_UnaryExpr_X_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnaryExpr)))

	// 注册构造方法
	creatorFunc := func() *ast.UnaryExpr { return new(ast.UnaryExpr) }
	convertFunc := UnaryExprToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnaryExpr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.UnaryExpr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnaryExpr", tb)
}

// ============================================================
//
// # ValueSpec - Lua 类型绑定
//
// ============================================================

// Go 类型: *ast.ValueSpec
// Lua 类型: ValueSpec
// Metatable 名称: ast.ValueSpec
// LuaValueToValueSpec 将 Lua 值转换为 Go *ast.ValueSpec 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *ast.ValueSpec: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToValueSpec(L *lua.LState, lv lua.LValue) *ast.ValueSpec {
	return converter.LuaValueToGoGeneric[*ast.ValueSpec](L, lv)
}

// ValueSpecToLuaValue 将 Go *ast.ValueSpec 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueSpecToLuaValue(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ValueSpec_Comment_getter 获取 ValueSpec.Comment 字段值
// Lua 用法: local value = obj.Comment
func lua_ValueSpec_Comment_getter(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	var Comment = CommentGroupToLuaValue(L, obj.Comment)
	return Comment
}

// lua_ValueSpec_Comment_setter 设置 ValueSpec.Comment 字段值
// Lua 用法: obj.Comment = value
func lua_ValueSpec_Comment_setter(L *lua.LState, obj *ast.ValueSpec, index int) int {
	var Comment *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Comment = value
	}
	obj.Comment = Comment
	return 0
}

// lua_ValueSpec_Doc_getter 获取 ValueSpec.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_ValueSpec_Doc_getter(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	var Doc = CommentGroupToLuaValue(L, obj.Doc)
	return Doc
}

// lua_ValueSpec_Doc_setter 设置 ValueSpec.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_ValueSpec_Doc_setter(L *lua.LState, obj *ast.ValueSpec, index int) int {
	var Doc *ast.CommentGroup
	if value := LuaValueToCommentGroup(L, L.Get(index)); value != nil {
		Doc = value
	}
	obj.Doc = Doc
	return 0
}

// lua_ValueSpec_Names_getter 获取 ValueSpec.Names 字段值
// Lua 用法: local value = obj.Names
func lua_ValueSpec_Names_getter(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	var Names = L.NewTable()
	if len(obj.Names) > 0 {
		for _, gv := range obj.Names {
			var Names_item = IdentToLuaValue(L, gv)
			Names.Append(Names_item)
		}
	}
	return Names
}

// lua_ValueSpec_Names_setter 设置 ValueSpec.Names 字段值
// Lua 用法: obj.Names = value
func lua_ValueSpec_Names_setter(L *lua.LState, obj *ast.ValueSpec, index int) int {
	var Names = []*ast.Ident{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.Ident
			if value := LuaValueToIdent(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Names = append(Names, gv)
		}
	}
	obj.Names = Names
	return 0
}

// lua_ValueSpec_Type_getter 获取 ValueSpec.Type 字段值
// Lua 用法: local value = obj.Type
func lua_ValueSpec_Type_getter(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	var Type = ExprToLuaValue(L, obj.Type)
	return Type
}

// lua_ValueSpec_Type_setter 设置 ValueSpec.Type 字段值
// Lua 用法: obj.Type = value
func lua_ValueSpec_Type_setter(L *lua.LState, obj *ast.ValueSpec, index int) int {
	var Type ast.Expr
	if value := LuaValueToExpr(L, L.Get(index)); value != nil {
		Type = value
	}
	obj.Type = Type
	return 0
}

// lua_ValueSpec_Values_getter 获取 ValueSpec.Values 字段值
// Lua 用法: local value = obj.Values
func lua_ValueSpec_Values_getter(L *lua.LState, obj *ast.ValueSpec) lua.LValue {
	var Values = L.NewTable()
	if len(obj.Values) > 0 {
		for _, gv := range obj.Values {
			var Values_item = ExprToLuaValue(L, gv)
			Values.Append(Values_item)
		}
	}
	return Values
}

// lua_ValueSpec_Values_setter 设置 ValueSpec.Values 字段值
// Lua 用法: obj.Values = value
func lua_ValueSpec_Values_setter(L *lua.LState, obj *ast.ValueSpec, index int) int {
	var Values = []ast.Expr{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv ast.Expr
			if value := LuaValueToExpr(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Values = append(Values, gv)
		}
	}
	obj.Values = Values
	return 0
}

func lua_ValueSpec_End(L *lua.LState) int {
	if obj := LuaValueToValueSpec(L, L.Get(1)); obj != nil {

		result1 := obj.End()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'End'")
	return 0
}

func lua_ValueSpec_Pos(L *lua.LState) int {
	if obj := LuaValueToValueSpec(L, L.Get(1)); obj != nil {

		result1 := obj.Pos()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Pos'")
	return 0
}

// registerValueSpec 注册 ValueSpec 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValueSpec(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*ast.ValueSpec](L)
	L.SetField(mt, "__metatable", lua.LString("ast.ValueSpec"))
	getter := map[string]func(L *lua.LState, obj *ast.ValueSpec) lua.LValue{
		"Comment": lua_ValueSpec_Comment_getter,
		"Doc":     lua_ValueSpec_Doc_getter,
		"Names":   lua_ValueSpec_Names_getter,
		"Type":    lua_ValueSpec_Type_getter,
		"Values":  lua_ValueSpec_Values_getter,
		"End":     func(L *lua.LState, obj *ast.ValueSpec) lua.LValue { return L.NewFunction(lua_ValueSpec_End) },
		"Pos":     func(L *lua.LState, obj *ast.ValueSpec) lua.LValue { return L.NewFunction(lua_ValueSpec_Pos) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToValueSpec)))

	setter := map[string]func(L *lua.LState, obj *ast.ValueSpec, idx int) int{
		"Comment": lua_ValueSpec_Comment_setter,
		"Doc":     lua_ValueSpec_Doc_setter,
		"Names":   lua_ValueSpec_Names_setter,
		"Type":    lua_ValueSpec_Type_setter,
		"Values":  lua_ValueSpec_Values_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToValueSpec)))

	// 注册构造方法
	creatorFunc := func() *ast.ValueSpec { return new(ast.ValueSpec) }
	convertFunc := ValueSpecToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ValueSpec"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*ast.ValueSpec](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ValueSpec", tb)
}

// ============================================================
//
// # Visitor - Lua 类型绑定
//
// ============================================================

// Go 类型: ast.Visitor
// Lua 类型: Visitor
// Metatable 名称: ast.Visitor
// LuaValueToVisitor 将 Lua 值转换为 Go ast.Visitor 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - ast.Visitor: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToVisitor(L *lua.LState, lv lua.LValue) ast.Visitor {
	return converter.LuaValueToGoGeneric[ast.Visitor](L, lv)
}

// VisitorToLuaValue 将 Go ast.Visitor 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func VisitorToLuaValue(L *lua.LState, obj ast.Visitor) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Visitor_Visit(L *lua.LState) int {
	if obj := LuaValueToVisitor(L, L.Get(1)); obj != nil {
		var arg1 ast.Node
		if value := LuaValueToNode(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Visit(arg1)

		var lresult1 = VisitorToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Visit'")
	return 0
}

// registerVisitor 注册 Visitor 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerVisitor(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[ast.Visitor](L)
	L.SetField(mt, "__metatable", lua.LString("ast.Visitor"))
	getter := map[string]func(L *lua.LState, obj ast.Visitor) lua.LValue{
		"Visit": func(L *lua.LState, obj ast.Visitor) lua.LValue { return L.NewFunction(lua_Visitor_Visit) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToVisitor)))

	setter := map[string]func(L *lua.LState, obj ast.Visitor, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToVisitor)))

	// 注册构造方法
	creatorFunc := func() ast.Visitor { return nil }
	convertFunc := VisitorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Visitor"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[ast.Visitor](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Visitor", tb)
}

func lua_FileExports(L *lua.LState) int {
	var arg1 *ast.File
	if value := LuaValueToFile(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.FileExports(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_FilterDecl(L *lua.LState) int {
	var arg1 ast.Decl
	if value := LuaValueToDecl(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 ast.Filter
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string) bool {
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

	result1 := ast.FilterDecl(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_FilterFile(L *lua.LState) int {
	var arg1 *ast.File
	if value := LuaValueToFile(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 ast.Filter
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string) bool {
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

	result1 := ast.FilterFile(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_FilterPackage(L *lua.LState) int {
	var arg1 *ast.Package
	if value := LuaValueToPackage(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 ast.Filter
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string) bool {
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

	result1 := ast.FilterPackage(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Fprint(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))
	var arg2 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(2))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3))
	var arg4 ast.FieldFilter
	if value, ok := (L.Get(4)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg4 = func(a1 string, a2 reflect.Value) bool {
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
			var arg2 = converter.GoGenericToLuaValue(L, &a2)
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

	result1 := ast.Fprint(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Inspect(L *lua.LState) int {
	var arg1 ast.Node
	if value := LuaValueToNode(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 func(ast.Node) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 ast.Node) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = NodeToLuaValue(L, a1)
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

	ast.Inspect(arg1, arg2)

	return 0
}

func lua_IsExported(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := ast.IsExported(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsGenerated(L *lua.LState) int {
	var arg1 *ast.File
	if value := LuaValueToFile(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.IsGenerated(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_MergePackageFiles(L *lua.LState) int {
	var arg1 *ast.Package
	if value := LuaValueToPackage(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (ast.MergeMode)(lua.LVAsNumber(L.Get(2)))

	result1 := ast.MergePackageFiles(arg1, arg2)

	var lresult1 = FileToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewCommentMap(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 ast.Node
	if value := LuaValueToNode(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = []*ast.CommentGroup{}
	if tb, ok := (L.Get(3)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *ast.CommentGroup
			if value := LuaValueToCommentGroup(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg3 = append(arg3, gv)
		}
	}

	result1 := ast.NewCommentMap(arg1, arg2, arg3)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewIdent(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := ast.NewIdent(arg1)

	var lresult1 = IdentToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewObj(L *lua.LState) int {
	var arg1 = (ast.ObjKind)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := ast.NewObj(arg1, arg2)

	var lresult1 = ObjectToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewPackage(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = converter.LuaValueToGoGeneric[map[string]*ast.File](L, L.Get(2))
	var arg3 ast.Importer
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 map[string]*ast.Object, a2 string) (*ast.Object, error) {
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
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 *ast.Object
			if value := LuaValueToObject(L, L.Get(-2)); value != nil {
				r1 = value
			}
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	var arg4 *ast.Scope
	if value := LuaValueToScope(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1, result2 := ast.NewPackage(arg1, arg2, arg3, arg4)

	var lresult1 = PackageToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewScope(L *lua.LState) int {
	var arg1 *ast.Scope
	if value := LuaValueToScope(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.NewScope(arg1)

	var lresult1 = ScopeToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NotNilFilter(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 reflect.Value
	if value := converter.LuaValueToGoGeneric[*reflect.Value](L, L.Get(2)); value != nil {
		arg2 = *value
	}

	result1 := ast.NotNilFilter(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_PackageExports(L *lua.LState) int {
	var arg1 *ast.Package
	if value := LuaValueToPackage(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.PackageExports(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Preorder(L *lua.LState) int {
	var arg1 ast.Node
	if value := LuaValueToNode(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.Preorder(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(ast.Node) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 ast.Node) bool {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var arg1 = NodeToLuaValue(L, a1)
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

func lua_Print(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := ast.Print(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_SortImports(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 *ast.File
	if value := LuaValueToFile(L, L.Get(2)); value != nil {
		arg2 = value
	}

	ast.SortImports(arg1, arg2)

	return 0
}

func lua_Unparen(L *lua.LState) int {
	var arg1 ast.Expr
	if value := LuaValueToExpr(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := ast.Unparen(arg1)

	var lresult1 = ExprToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Walk(L *lua.LState) int {
	var arg1 ast.Visitor
	if value := LuaValueToVisitor(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 ast.Node
	if value := LuaValueToNode(L, L.Get(2)); value != nil {
		arg2 = value
	}

	ast.Walk(arg1, arg2)

	return 0
}

// lua_Bad_getter 获取常量 Bad 的值
// Lua 用法: local value = mypkg.Bad
// 注意: 常量只读，无 setter
func lua_Bad_getter(L *lua.LState) lua.LValue {
	var Bad = lua.LNumber(ast.Bad)
	return Bad
}

// lua_Con_getter 获取常量 Con 的值
// Lua 用法: local value = mypkg.Con
// 注意: 常量只读，无 setter
func lua_Con_getter(L *lua.LState) lua.LValue {
	var Con = lua.LNumber(ast.Con)
	return Con
}

// lua_FilterFuncDuplicates_getter 获取常量 FilterFuncDuplicates 的值
// Lua 用法: local value = mypkg.FilterFuncDuplicates
// 注意: 常量只读，无 setter
func lua_FilterFuncDuplicates_getter(L *lua.LState) lua.LValue {
	var FilterFuncDuplicates = lua.LNumber(ast.FilterFuncDuplicates)
	return FilterFuncDuplicates
}

// lua_FilterImportDuplicates_getter 获取常量 FilterImportDuplicates 的值
// Lua 用法: local value = mypkg.FilterImportDuplicates
// 注意: 常量只读，无 setter
func lua_FilterImportDuplicates_getter(L *lua.LState) lua.LValue {
	var FilterImportDuplicates = lua.LNumber(ast.FilterImportDuplicates)
	return FilterImportDuplicates
}

// lua_FilterUnassociatedComments_getter 获取常量 FilterUnassociatedComments 的值
// Lua 用法: local value = mypkg.FilterUnassociatedComments
// 注意: 常量只读，无 setter
func lua_FilterUnassociatedComments_getter(L *lua.LState) lua.LValue {
	var FilterUnassociatedComments = lua.LNumber(ast.FilterUnassociatedComments)
	return FilterUnassociatedComments
}

// lua_Fun_getter 获取常量 Fun 的值
// Lua 用法: local value = mypkg.Fun
// 注意: 常量只读，无 setter
func lua_Fun_getter(L *lua.LState) lua.LValue {
	var Fun = lua.LNumber(ast.Fun)
	return Fun
}

// lua_Lbl_getter 获取常量 Lbl 的值
// Lua 用法: local value = mypkg.Lbl
// 注意: 常量只读，无 setter
func lua_Lbl_getter(L *lua.LState) lua.LValue {
	var Lbl = lua.LNumber(ast.Lbl)
	return Lbl
}

// lua_Pkg_getter 获取常量 Pkg 的值
// Lua 用法: local value = mypkg.Pkg
// 注意: 常量只读，无 setter
func lua_Pkg_getter(L *lua.LState) lua.LValue {
	var Pkg = lua.LNumber(ast.Pkg)
	return Pkg
}

// lua_RECV_getter 获取常量 RECV 的值
// Lua 用法: local value = mypkg.RECV
// 注意: 常量只读，无 setter
func lua_RECV_getter(L *lua.LState) lua.LValue {
	var RECV = lua.LNumber(ast.RECV)
	return RECV
}

// lua_SEND_getter 获取常量 SEND 的值
// Lua 用法: local value = mypkg.SEND
// 注意: 常量只读，无 setter
func lua_SEND_getter(L *lua.LState) lua.LValue {
	var SEND = lua.LNumber(ast.SEND)
	return SEND
}

// lua_Typ_getter 获取常量 Typ 的值
// Lua 用法: local value = mypkg.Typ
// 注意: 常量只读，无 setter
func lua_Typ_getter(L *lua.LState) lua.LValue {
	var Typ = lua.LNumber(ast.Typ)
	return Typ
}

// lua_Var_getter 获取常量 Var 的值
// Lua 用法: local value = mypkg.Var
// 注意: 常量只读，无 setter
func lua_Var_getter(L *lua.LState) lua.LValue {
	var Var = lua.LNumber(ast.Var)
	return Var
}

// loader 模块加载函数
// 当 Lua 调用 require("ast") 时执行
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
		"Bad":                        lua_Bad_getter,
		"Con":                        lua_Con_getter,
		"FilterFuncDuplicates":       lua_FilterFuncDuplicates_getter,
		"FilterImportDuplicates":     lua_FilterImportDuplicates_getter,
		"FilterUnassociatedComments": lua_FilterUnassociatedComments_getter,
		"Fun":                        lua_Fun_getter,
		"Lbl":                        lua_Lbl_getter,
		"Pkg":                        lua_Pkg_getter,
		"RECV":                       lua_RECV_getter,
		"SEND":                       lua_SEND_getter,
		"Typ":                        lua_Typ_getter,
		"Var":                        lua_Var_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("FileExports", L.NewFunction(lua_FileExports))
	tb.RawSetString("FilterDecl", L.NewFunction(lua_FilterDecl))
	tb.RawSetString("FilterFile", L.NewFunction(lua_FilterFile))
	tb.RawSetString("FilterPackage", L.NewFunction(lua_FilterPackage))
	tb.RawSetString("Fprint", L.NewFunction(lua_Fprint))
	tb.RawSetString("Inspect", L.NewFunction(lua_Inspect))
	tb.RawSetString("IsExported", L.NewFunction(lua_IsExported))
	tb.RawSetString("IsGenerated", L.NewFunction(lua_IsGenerated))
	tb.RawSetString("MergePackageFiles", L.NewFunction(lua_MergePackageFiles))
	tb.RawSetString("NewCommentMap", L.NewFunction(lua_NewCommentMap))
	tb.RawSetString("NewIdent", L.NewFunction(lua_NewIdent))
	tb.RawSetString("NewObj", L.NewFunction(lua_NewObj))
	tb.RawSetString("NewPackage", L.NewFunction(lua_NewPackage))
	tb.RawSetString("NewScope", L.NewFunction(lua_NewScope))
	tb.RawSetString("NotNilFilter", L.NewFunction(lua_NotNilFilter))
	tb.RawSetString("PackageExports", L.NewFunction(lua_PackageExports))
	tb.RawSetString("Preorder", L.NewFunction(lua_Preorder))
	tb.RawSetString("Print", L.NewFunction(lua_Print))
	tb.RawSetString("SortImports", L.NewFunction(lua_SortImports))
	tb.RawSetString("Unparen", L.NewFunction(lua_Unparen))
	tb.RawSetString("Walk", L.NewFunction(lua_Walk))

	// 注册所有类型
	registerArrayType(L, tb)
	registerAssignStmt(L, tb)
	registerBadDecl(L, tb)
	registerBadExpr(L, tb)
	registerBadStmt(L, tb)
	registerBasicLit(L, tb)
	registerBinaryExpr(L, tb)
	registerBlockStmt(L, tb)
	registerBranchStmt(L, tb)
	registerCallExpr(L, tb)
	registerCaseClause(L, tb)
	registerChanDir(L, tb)
	registerChanType(L, tb)
	registerCommClause(L, tb)
	registerComment(L, tb)
	registerCommentGroup(L, tb)
	registerCommentMap(L, tb)
	registerCompositeLit(L, tb)
	registerDecl(L, tb)
	registerDeclStmt(L, tb)
	registerDeferStmt(L, tb)
	registerEllipsis(L, tb)
	registerEmptyStmt(L, tb)
	registerExpr(L, tb)
	registerExprStmt(L, tb)
	registerField(L, tb)
	registerFieldList(L, tb)
	registerFile(L, tb)
	registerForStmt(L, tb)
	registerFuncDecl(L, tb)
	registerFuncLit(L, tb)
	registerFuncType(L, tb)
	registerGenDecl(L, tb)
	registerGoStmt(L, tb)
	registerIdent(L, tb)
	registerIfStmt(L, tb)
	registerImportSpec(L, tb)
	registerIncDecStmt(L, tb)
	registerIndexExpr(L, tb)
	registerIndexListExpr(L, tb)
	registerInterfaceType(L, tb)
	registerKeyValueExpr(L, tb)
	registerLabeledStmt(L, tb)
	registerMapType(L, tb)
	registerMergeMode(L, tb)
	registerNode(L, tb)
	registerObjKind(L, tb)
	registerObject(L, tb)
	registerPackage(L, tb)
	registerParenExpr(L, tb)
	registerRangeStmt(L, tb)
	registerReturnStmt(L, tb)
	registerScope(L, tb)
	registerSelectStmt(L, tb)
	registerSelectorExpr(L, tb)
	registerSendStmt(L, tb)
	registerSliceExpr(L, tb)
	registerSpec(L, tb)
	registerStarExpr(L, tb)
	registerStmt(L, tb)
	registerStructType(L, tb)
	registerSwitchStmt(L, tb)
	registerTypeAssertExpr(L, tb)
	registerTypeSpec(L, tb)
	registerTypeSwitchStmt(L, tb)
	registerUnaryExpr(L, tb)
	registerValueSpec(L, tb)
	registerVisitor(L, tb)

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
//	local mypkg = require("ast")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
