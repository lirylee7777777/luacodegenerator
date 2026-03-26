package lua_template

import (
	"io"
	"io/fs"
	"luacodegenerator/pkg/converter"
	"text/template"
	"text/template/parse"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "template"

// ============================================================
//
// # ExecError - Lua 类型绑定
//
// ============================================================

// Go 类型: *template.ExecError
// Lua 类型: ExecError
// Metatable 名称: template.ExecError
// LuaValueToExecError 将 Lua 值转换为 Go *template.ExecError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *template.ExecError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToExecError(L *lua.LState, lv lua.LValue) *template.ExecError {
	return converter.LuaValueToGoGeneric[*template.ExecError](L, lv)
}

// ExecErrorToLuaValue 将 Go *template.ExecError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ExecErrorToLuaValue(L *lua.LState, obj *template.ExecError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ExecError_Err_getter 获取 ExecError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_ExecError_Err_getter(L *lua.LState, obj *template.ExecError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_ExecError_Err_setter 设置 ExecError.Err 字段值
// Lua 用法: obj.Err = value
func lua_ExecError_Err_setter(L *lua.LState, obj *template.ExecError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_ExecError_Name_getter 获取 ExecError.Name 字段值
// Lua 用法: local value = obj.Name
func lua_ExecError_Name_getter(L *lua.LState, obj *template.ExecError) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_ExecError_Name_setter 设置 ExecError.Name 字段值
// Lua 用法: obj.Name = value
func lua_ExecError_Name_setter(L *lua.LState, obj *template.ExecError, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

func lua_ExecError_Error(L *lua.LState) int {
	if obj := LuaValueToExecError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_ExecError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToExecError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerExecError 注册 ExecError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerExecError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*template.ExecError](L)
	L.SetField(mt, "__metatable", lua.LString("template.ExecError"))
	getter := map[string]func(L *lua.LState, obj *template.ExecError) lua.LValue{
		"Err":    lua_ExecError_Err_getter,
		"Name":   lua_ExecError_Name_getter,
		"Error":  func(L *lua.LState, obj *template.ExecError) lua.LValue { return L.NewFunction(lua_ExecError_Error) },
		"Unwrap": func(L *lua.LState, obj *template.ExecError) lua.LValue { return L.NewFunction(lua_ExecError_Unwrap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToExecError)))

	setter := map[string]func(L *lua.LState, obj *template.ExecError, idx int) int{
		"Err":  lua_ExecError_Err_setter,
		"Name": lua_ExecError_Name_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToExecError)))

	// 注册构造方法
	creatorFunc := func() *template.ExecError { return new(template.ExecError) }
	convertFunc := ExecErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ExecError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*template.ExecError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ExecError", tb)
}

// ============================================================
//
// # FuncMap - Lua 类型绑定
//
// ============================================================

// Go 类型: template.FuncMap
// Lua 类型: FuncMap
// Metatable 名称: template.FuncMap
// LuaValueToFuncMap 将 Lua 值转换为 Go template.FuncMap 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - template.FuncMap: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFuncMap(L *lua.LState, lv lua.LValue) template.FuncMap {
	return converter.LuaValueToGoGeneric[template.FuncMap](L, lv)
}

// FuncMapToLuaValue 将 Go template.FuncMap 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FuncMapToLuaValue(L *lua.LState, obj template.FuncMap) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerFuncMap 注册 FuncMap 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFuncMap(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[template.FuncMap](L)
	L.SetField(mt, "__metatable", lua.LString("template.FuncMap"))
	getter := map[string]func(L *lua.LState, obj template.FuncMap) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFuncMap)))

	setter := map[string]func(L *lua.LState, obj template.FuncMap, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFuncMap)))

	// 注册构造方法
	creatorFunc := func() template.FuncMap { return nil }
	convertFunc := FuncMapToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FuncMap"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[template.FuncMap](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FuncMap", tb)
}

// ============================================================
//
// # Template - Lua 类型绑定
//
// ============================================================

// Go 类型: *template.Template
// Lua 类型: Template
// Metatable 名称: template.Template
// LuaValueToTemplate 将 Lua 值转换为 Go *template.Template 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *template.Template: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTemplate(L *lua.LState, lv lua.LValue) *template.Template {
	return converter.LuaValueToGoGeneric[*template.Template](L, lv)
}

// TemplateToLuaValue 将 Go *template.Template 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TemplateToLuaValue(L *lua.LState, obj *template.Template) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Template_Tree_getter 获取 Template.Tree 字段值
// Lua 用法: local value = obj.Tree
func lua_Template_Tree_getter(L *lua.LState, obj *template.Template) lua.LValue {
	var Tree = converter.GoGenericToLuaValue(L, obj.Tree)
	return Tree
}

// lua_Template_Tree_setter 设置 Template.Tree 字段值
// Lua 用法: obj.Tree = value
func lua_Template_Tree_setter(L *lua.LState, obj *template.Template, index int) int {
	var Tree = converter.LuaValueToGoGeneric[*parse.Tree](L, L.Get(index))
	obj.Tree = Tree
	return 0
}

func lua_Template_AddParseTree(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = converter.LuaValueToGoGeneric[*parse.Tree](L, L.Get(3))

		result1, result2 := obj.AddParseTree(arg1, arg2)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AddParseTree'")
	return 0
}

func lua_Template_Clone(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Clone()

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Clone'")
	return 0
}

func lua_Template_DefinedTemplates(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {

		result1 := obj.DefinedTemplates()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'DefinedTemplates'")
	return 0
}

func lua_Template_Delims(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.Delims(arg1, arg2)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Delims'")
	return 0
}

func lua_Template_Execute(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))

		result1 := obj.Execute(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Execute'")
	return 0
}

func lua_Template_ExecuteTemplate(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = converter.LuaValueToGoAny(L, L.Get(4))

		result1 := obj.ExecuteTemplate(arg1, arg2, arg3)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ExecuteTemplate'")
	return 0
}

func lua_Template_Funcs(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[template.FuncMap](L, L.Get(2))

		result1 := obj.Funcs(arg1)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Funcs'")
	return 0
}

func lua_Template_Lookup(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Lookup(arg1)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Lookup'")
	return 0
}

func lua_Template_Name(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_Template_New(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.New(arg1)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'New'")
	return 0
}

func lua_Template_Option(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = (string)(lua.LVAsString(L.Get(i)))
			arg1 = append(arg1, gv)
		}

		result1 := obj.Option(arg1...)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Option'")
	return 0
}

func lua_Template_Parse(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Parse(arg1)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Parse'")
	return 0
}

func lua_Template_ParseFS(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(2))
		var arg2 = []string{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = (string)(lua.LVAsString(L.Get(i)))
			arg2 = append(arg2, gv)
		}

		result1, result2 := obj.ParseFS(arg1, arg2...)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ParseFS'")
	return 0
}

func lua_Template_ParseFiles(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = (string)(lua.LVAsString(L.Get(i)))
			arg1 = append(arg1, gv)
		}

		result1, result2 := obj.ParseFiles(arg1...)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ParseFiles'")
	return 0
}

func lua_Template_ParseGlob(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ParseGlob(arg1)

		var lresult1 = TemplateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ParseGlob'")
	return 0
}

func lua_Template_Templates(L *lua.LState) int {
	if obj := LuaValueToTemplate(L, L.Get(1)); obj != nil {

		result1 := obj.Templates()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = TemplateToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Templates'")
	return 0
}

// registerTemplate 注册 Template 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTemplate(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*template.Template](L)
	L.SetField(mt, "__metatable", lua.LString("template.Template"))
	getter := map[string]func(L *lua.LState, obj *template.Template) lua.LValue{
		"Tree": lua_Template_Tree_getter,
		"AddParseTree": func(L *lua.LState, obj *template.Template) lua.LValue {
			return L.NewFunction(lua_Template_AddParseTree)
		},
		"Clone": func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Clone) },
		"DefinedTemplates": func(L *lua.LState, obj *template.Template) lua.LValue {
			return L.NewFunction(lua_Template_DefinedTemplates)
		},
		"Delims":  func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Delims) },
		"Execute": func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Execute) },
		"ExecuteTemplate": func(L *lua.LState, obj *template.Template) lua.LValue {
			return L.NewFunction(lua_Template_ExecuteTemplate)
		},
		"Funcs":      func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Funcs) },
		"Lookup":     func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Lookup) },
		"Name":       func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Name) },
		"New":        func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_New) },
		"Option":     func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Option) },
		"Parse":      func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Parse) },
		"ParseFS":    func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_ParseFS) },
		"ParseFiles": func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_ParseFiles) },
		"ParseGlob":  func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_ParseGlob) },
		"Templates":  func(L *lua.LState, obj *template.Template) lua.LValue { return L.NewFunction(lua_Template_Templates) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTemplate)))

	setter := map[string]func(L *lua.LState, obj *template.Template, idx int) int{
		"Tree": lua_Template_Tree_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTemplate)))

	// 注册构造方法
	creatorFunc := func() *template.Template { return new(template.Template) }
	convertFunc := TemplateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Template"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*template.Template](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Template", tb)
}

func lua_HTMLEscape(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	template.HTMLEscape(arg1, arg2)

	return 0
}

func lua_HTMLEscapeString(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := template.HTMLEscapeString(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_HTMLEscaper(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := template.HTMLEscaper(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsTrue(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1))

	result1, result2 := template.IsTrue(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_JSEscape(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	template.JSEscape(arg1, arg2)

	return 0
}

func lua_JSEscapeString(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := template.JSEscapeString(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_JSEscaper(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := template.JSEscaper(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Must(L *lua.LState) int {
	var arg1 *template.Template
	if value := LuaValueToTemplate(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoError(L, L.Get(2))

	result1 := template.Must(arg1, arg2)

	var lresult1 = TemplateToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_New(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := template.New(arg1)

	var lresult1 = TemplateToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ParseFS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(1))
	var arg2 = []string{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg2 = append(arg2, gv)
	}

	result1, result2 := template.ParseFS(arg1, arg2...)

	var lresult1 = TemplateToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseFiles(L *lua.LState) int {
	var arg1 = []string{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg1 = append(arg1, gv)
	}

	result1, result2 := template.ParseFiles(arg1...)

	var lresult1 = TemplateToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseGlob(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := template.ParseGlob(arg1)

	var lresult1 = TemplateToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_URLQueryEscaper(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := template.URLQueryEscaper(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("template") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("HTMLEscape", L.NewFunction(lua_HTMLEscape))
	tb.RawSetString("HTMLEscapeString", L.NewFunction(lua_HTMLEscapeString))
	tb.RawSetString("HTMLEscaper", L.NewFunction(lua_HTMLEscaper))
	tb.RawSetString("IsTrue", L.NewFunction(lua_IsTrue))
	tb.RawSetString("JSEscape", L.NewFunction(lua_JSEscape))
	tb.RawSetString("JSEscapeString", L.NewFunction(lua_JSEscapeString))
	tb.RawSetString("JSEscaper", L.NewFunction(lua_JSEscaper))
	tb.RawSetString("Must", L.NewFunction(lua_Must))
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("ParseFS", L.NewFunction(lua_ParseFS))
	tb.RawSetString("ParseFiles", L.NewFunction(lua_ParseFiles))
	tb.RawSetString("ParseGlob", L.NewFunction(lua_ParseGlob))
	tb.RawSetString("URLQueryEscaper", L.NewFunction(lua_URLQueryEscaper))

	// 注册所有类型
	registerExecError(L, tb)
	registerFuncMap(L, tb)
	registerTemplate(L, tb)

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
//	local mypkg = require("template")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
