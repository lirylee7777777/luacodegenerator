package lua_generator

import (
	"go/types"
	"luacodegenerator/pkg/converter"
	"luacodegenerator/pkg/generator"
	"luacodegenerator/pkg/parser"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "generator"

// ============================================================
//
// # Config - Lua 类型绑定
//
// ============================================================

// Go 类型: *generator.Config
// Lua 类型: Config
// Metatable 名称: generator.Config
// LuaValueToConfig 将 Lua 值转换为 Go *generator.Config 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *generator.Config: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToConfig(L *lua.LState, lv lua.LValue) *generator.Config {
	return converter.LuaValueToGoGeneric[*generator.Config](L, lv)
}

// ConfigToLuaValue 将 Go *generator.Config 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConfigToLuaValue(L *lua.LState, obj *generator.Config) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Config_ExcludeFuncs_getter 获取 Config.ExcludeFuncs 字段值
// Lua 用法: local value = obj.ExcludeFuncs
func lua_Config_ExcludeFuncs_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var ExcludeFuncs = L.NewTable()
	if len(obj.ExcludeFuncs) > 0 {
		for _, gv := range obj.ExcludeFuncs {
			var ExcludeFuncs_item = lua.LString(gv)
			ExcludeFuncs.Append(ExcludeFuncs_item)
		}
	}
	return ExcludeFuncs
}

// lua_Config_ExcludeFuncs_setter 设置 Config.ExcludeFuncs 字段值
// Lua 用法: obj.ExcludeFuncs = value
func lua_Config_ExcludeFuncs_setter(L *lua.LState, obj *generator.Config, index int) int {
	var ExcludeFuncs = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			ExcludeFuncs = append(ExcludeFuncs, gv)
		}
	}
	obj.ExcludeFuncs = ExcludeFuncs
	return 0
}

// lua_Config_ExcludeTypes_getter 获取 Config.ExcludeTypes 字段值
// Lua 用法: local value = obj.ExcludeTypes
func lua_Config_ExcludeTypes_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var ExcludeTypes = L.NewTable()
	if len(obj.ExcludeTypes) > 0 {
		for _, gv := range obj.ExcludeTypes {
			var ExcludeTypes_item = lua.LString(gv)
			ExcludeTypes.Append(ExcludeTypes_item)
		}
	}
	return ExcludeTypes
}

// lua_Config_ExcludeTypes_setter 设置 Config.ExcludeTypes 字段值
// Lua 用法: obj.ExcludeTypes = value
func lua_Config_ExcludeTypes_setter(L *lua.LState, obj *generator.Config, index int) int {
	var ExcludeTypes = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			ExcludeTypes = append(ExcludeTypes, gv)
		}
	}
	obj.ExcludeTypes = ExcludeTypes
	return 0
}

// lua_Config_IncludeFuncs_getter 获取 Config.IncludeFuncs 字段值
// Lua 用法: local value = obj.IncludeFuncs
func lua_Config_IncludeFuncs_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var IncludeFuncs = L.NewTable()
	if len(obj.IncludeFuncs) > 0 {
		for _, gv := range obj.IncludeFuncs {
			var IncludeFuncs_item = lua.LString(gv)
			IncludeFuncs.Append(IncludeFuncs_item)
		}
	}
	return IncludeFuncs
}

// lua_Config_IncludeFuncs_setter 设置 Config.IncludeFuncs 字段值
// Lua 用法: obj.IncludeFuncs = value
func lua_Config_IncludeFuncs_setter(L *lua.LState, obj *generator.Config, index int) int {
	var IncludeFuncs = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			IncludeFuncs = append(IncludeFuncs, gv)
		}
	}
	obj.IncludeFuncs = IncludeFuncs
	return 0
}

// lua_Config_IncludeTypes_getter 获取 Config.IncludeTypes 字段值
// Lua 用法: local value = obj.IncludeTypes
func lua_Config_IncludeTypes_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var IncludeTypes = L.NewTable()
	if len(obj.IncludeTypes) > 0 {
		for _, gv := range obj.IncludeTypes {
			var IncludeTypes_item = lua.LString(gv)
			IncludeTypes.Append(IncludeTypes_item)
		}
	}
	return IncludeTypes
}

// lua_Config_IncludeTypes_setter 设置 Config.IncludeTypes 字段值
// Lua 用法: obj.IncludeTypes = value
func lua_Config_IncludeTypes_setter(L *lua.LState, obj *generator.Config, index int) int {
	var IncludeTypes = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			IncludeTypes = append(IncludeTypes, gv)
		}
	}
	obj.IncludeTypes = IncludeTypes
	return 0
}

// lua_Config_OutputDir_getter 获取 Config.OutputDir 字段值
// Lua 用法: local value = obj.OutputDir
func lua_Config_OutputDir_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var OutputDir = lua.LString(obj.OutputDir)
	return OutputDir
}

// lua_Config_OutputDir_setter 设置 Config.OutputDir 字段值
// Lua 用法: obj.OutputDir = value
func lua_Config_OutputDir_setter(L *lua.LState, obj *generator.Config, index int) int {
	var OutputDir = (string)(lua.LVAsString(L.Get(index)))
	obj.OutputDir = OutputDir
	return 0
}

// lua_Config_PackageName_getter 获取 Config.PackageName 字段值
// Lua 用法: local value = obj.PackageName
func lua_Config_PackageName_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var PackageName = lua.LString(obj.PackageName)
	return PackageName
}

// lua_Config_PackageName_setter 设置 Config.PackageName 字段值
// Lua 用法: obj.PackageName = value
func lua_Config_PackageName_setter(L *lua.LState, obj *generator.Config, index int) int {
	var PackageName = (string)(lua.LVAsString(L.Get(index)))
	obj.PackageName = PackageName
	return 0
}

// lua_Config_TemplateDir_getter 获取 Config.TemplateDir 字段值
// Lua 用法: local value = obj.TemplateDir
func lua_Config_TemplateDir_getter(L *lua.LState, obj *generator.Config) lua.LValue {
	var TemplateDir = lua.LString(obj.TemplateDir)
	return TemplateDir
}

// lua_Config_TemplateDir_setter 设置 Config.TemplateDir 字段值
// Lua 用法: obj.TemplateDir = value
func lua_Config_TemplateDir_setter(L *lua.LState, obj *generator.Config, index int) int {
	var TemplateDir = (string)(lua.LVAsString(L.Get(index)))
	obj.TemplateDir = TemplateDir
	return 0
}

// registerConfig 注册 Config 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerConfig(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*generator.Config](L)
	L.SetField(mt, "__metatable", lua.LString("generator.Config"))
	getter := map[string]func(L *lua.LState, obj *generator.Config) lua.LValue{
		"ExcludeFuncs": lua_Config_ExcludeFuncs_getter,
		"ExcludeTypes": lua_Config_ExcludeTypes_getter,
		"IncludeFuncs": lua_Config_IncludeFuncs_getter,
		"IncludeTypes": lua_Config_IncludeTypes_getter,
		"OutputDir":    lua_Config_OutputDir_getter,
		"PackageName":  lua_Config_PackageName_getter,
		"TemplateDir":  lua_Config_TemplateDir_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToConfig)))

	setter := map[string]func(L *lua.LState, obj *generator.Config, idx int) int{
		"ExcludeFuncs": lua_Config_ExcludeFuncs_setter,
		"ExcludeTypes": lua_Config_ExcludeTypes_setter,
		"IncludeFuncs": lua_Config_IncludeFuncs_setter,
		"IncludeTypes": lua_Config_IncludeTypes_setter,
		"OutputDir":    lua_Config_OutputDir_setter,
		"PackageName":  lua_Config_PackageName_setter,
		"TemplateDir":  lua_Config_TemplateDir_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToConfig)))

	// 注册构造方法
	creatorFunc := func() *generator.Config { return new(generator.Config) }
	convertFunc := ConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Config"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*generator.Config](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Config", tb)
}

// ============================================================
//
// # Generator - Lua 类型绑定
//
// ============================================================

// Go 类型: *generator.Generator
// Lua 类型: Generator
// Metatable 名称: generator.Generator
// LuaValueToGenerator 将 Lua 值转换为 Go *generator.Generator 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *generator.Generator: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGenerator(L *lua.LState, lv lua.LValue) *generator.Generator {
	return converter.LuaValueToGoGeneric[*generator.Generator](L, lv)
}

// GeneratorToLuaValue 将 Go *generator.Generator 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GeneratorToLuaValue(L *lua.LState, obj *generator.Generator) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Generator_GenerateGoBindingFile(L *lua.LState) int {
	if obj := LuaValueToGenerator(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.GenerateGoBindingFile(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GenerateGoBindingFile'")
	return 0
}

func lua_Generator_GenerateLuaBindingFile(L *lua.LState) int {
	if obj := LuaValueToGenerator(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.GenerateLuaBindingFile(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GenerateLuaBindingFile'")
	return 0
}

func lua_Generator_LoadTemplates(L *lua.LState) int {
	if obj := LuaValueToGenerator(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.LoadTemplates(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LoadTemplates'")
	return 0
}

func lua_Generator_RegistTemplateFun(L *lua.LState) int {
	if obj := LuaValueToGenerator(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 generator.TemplateFun
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg2 = func(a1 *parser.VarInfo, a2 ...string) any {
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
				if len(a2) > 0 {
					for _, gv := range a2 {
						var a2item = lua.LString(gv)
						luaArgs = append(luaArgs, a2item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = converter.LuaValueToGoAny(L, L.Get(-1))
				L.Pop(1)
				return r1
			}
		}

		obj.RegistTemplateFun(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RegistTemplateFun'")
	return 0
}

// registerGenerator 注册 Generator 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGenerator(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*generator.Generator](L)
	L.SetField(mt, "__metatable", lua.LString("generator.Generator"))
	getter := map[string]func(L *lua.LState, obj *generator.Generator) lua.LValue{
		"GenerateGoBindingFile": func(L *lua.LState, obj *generator.Generator) lua.LValue {
			return L.NewFunction(lua_Generator_GenerateGoBindingFile)
		},
		"GenerateLuaBindingFile": func(L *lua.LState, obj *generator.Generator) lua.LValue {
			return L.NewFunction(lua_Generator_GenerateLuaBindingFile)
		},
		"LoadTemplates": func(L *lua.LState, obj *generator.Generator) lua.LValue {
			return L.NewFunction(lua_Generator_LoadTemplates)
		},
		"RegistTemplateFun": func(L *lua.LState, obj *generator.Generator) lua.LValue {
			return L.NewFunction(lua_Generator_RegistTemplateFun)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToGenerator)))

	setter := map[string]func(L *lua.LState, obj *generator.Generator, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToGenerator)))

	// 注册构造方法
	creatorFunc := func() *generator.Generator { return new(generator.Generator) }
	convertFunc := GeneratorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Generator"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*generator.Generator](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Generator", tb)
}

// ============================================================
//
// # TemplateData - Lua 类型绑定
//
// ============================================================

// Go 类型: *generator.TemplateData
// Lua 类型: TemplateData
// Metatable 名称: generator.TemplateData
// LuaValueToTemplateData 将 Lua 值转换为 Go *generator.TemplateData 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *generator.TemplateData: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTemplateData(L *lua.LState, lv lua.LValue) *generator.TemplateData {
	return converter.LuaValueToGoGeneric[*generator.TemplateData](L, lv)
}

// TemplateDataToLuaValue 将 Go *generator.TemplateData 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TemplateDataToLuaValue(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TemplateData_Constants_getter 获取 TemplateData.Constants 字段值
// Lua 用法: local value = obj.Constants
func lua_TemplateData_Constants_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Constants = L.NewTable()
	if len(obj.Constants) > 0 {
		for _, gv := range obj.Constants {
			var Constants_item = converter.GoGenericToLuaValue(L, gv)
			Constants.Append(Constants_item)
		}
	}
	return Constants
}

// lua_TemplateData_Constants_setter 设置 TemplateData.Constants 字段值
// Lua 用法: obj.Constants = value
func lua_TemplateData_Constants_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Constants = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*parser.VarInfo](L, tb.RawGetInt(i))
			Constants = append(Constants, gv)
		}
	}
	obj.Constants = Constants
	return 0
}

// lua_TemplateData_Doc_getter 获取 TemplateData.Doc 字段值
// Lua 用法: local value = obj.Doc
func lua_TemplateData_Doc_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Doc = lua.LString(obj.Doc)
	return Doc
}

// lua_TemplateData_Doc_setter 设置 TemplateData.Doc 字段值
// Lua 用法: obj.Doc = value
func lua_TemplateData_Doc_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Doc = (string)(lua.LVAsString(L.Get(index)))
	obj.Doc = Doc
	return 0
}

// lua_TemplateData_Functions_getter 获取 TemplateData.Functions 字段值
// Lua 用法: local value = obj.Functions
func lua_TemplateData_Functions_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Functions = L.NewTable()
	if len(obj.Functions) > 0 {
		for _, gv := range obj.Functions {
			var Functions_item = converter.GoGenericToLuaValue(L, gv)
			Functions.Append(Functions_item)
		}
	}
	return Functions
}

// lua_TemplateData_Functions_setter 设置 TemplateData.Functions 字段值
// Lua 用法: obj.Functions = value
func lua_TemplateData_Functions_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Functions = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*parser.VarInfo](L, tb.RawGetInt(i))
			Functions = append(Functions, gv)
		}
	}
	obj.Functions = Functions
	return 0
}

// lua_TemplateData_Interfaces_getter 获取 TemplateData.Interfaces 字段值
// Lua 用法: local value = obj.Interfaces
func lua_TemplateData_Interfaces_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Interfaces = L.NewTable()
	if len(obj.Interfaces) > 0 {
		for _, gv := range obj.Interfaces {
			var Interfaces_item = converter.GoGenericToLuaValue(L, gv)
			Interfaces.Append(Interfaces_item)
		}
	}
	return Interfaces
}

// lua_TemplateData_Interfaces_setter 设置 TemplateData.Interfaces 字段值
// Lua 用法: obj.Interfaces = value
func lua_TemplateData_Interfaces_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Interfaces = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*parser.VarInfo](L, tb.RawGetInt(i))
			Interfaces = append(Interfaces, gv)
		}
	}
	obj.Interfaces = Interfaces
	return 0
}

// lua_TemplateData_PackageInfo_getter 获取 TemplateData.PackageInfo 字段值
// Lua 用法: local value = obj.PackageInfo
func lua_TemplateData_PackageInfo_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var PackageInfo = converter.GoGenericToLuaValue(L, obj.PackageInfo)
	return PackageInfo
}

// lua_TemplateData_PackageInfo_setter 设置 TemplateData.PackageInfo 字段值
// Lua 用法: obj.PackageInfo = value
func lua_TemplateData_PackageInfo_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var PackageInfo = converter.LuaValueToGoGeneric[*parser.PackageInfo](L, L.Get(index))
	obj.PackageInfo = PackageInfo
	return 0
}

// lua_TemplateData_PackageName_getter 获取 TemplateData.PackageName 字段值
// Lua 用法: local value = obj.PackageName
func lua_TemplateData_PackageName_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var PackageName = lua.LString(obj.PackageName)
	return PackageName
}

// lua_TemplateData_PackageName_setter 设置 TemplateData.PackageName 字段值
// Lua 用法: obj.PackageName = value
func lua_TemplateData_PackageName_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var PackageName = (string)(lua.LVAsString(L.Get(index)))
	obj.PackageName = PackageName
	return 0
}

// lua_TemplateData_Types_getter 获取 TemplateData.Types 字段值
// Lua 用法: local value = obj.Types
func lua_TemplateData_Types_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Types = L.NewTable()
	if len(obj.Types) > 0 {
		for _, gv := range obj.Types {
			var Types_item = converter.GoGenericToLuaValue(L, gv)
			Types.Append(Types_item)
		}
	}
	return Types
}

// lua_TemplateData_Types_setter 设置 TemplateData.Types 字段值
// Lua 用法: obj.Types = value
func lua_TemplateData_Types_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Types = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*parser.VarInfo](L, tb.RawGetInt(i))
			Types = append(Types, gv)
		}
	}
	obj.Types = Types
	return 0
}

// lua_TemplateData_Variables_getter 获取 TemplateData.Variables 字段值
// Lua 用法: local value = obj.Variables
func lua_TemplateData_Variables_getter(L *lua.LState, obj *generator.TemplateData) lua.LValue {
	var Variables = L.NewTable()
	if len(obj.Variables) > 0 {
		for _, gv := range obj.Variables {
			var Variables_item = converter.GoGenericToLuaValue(L, gv)
			Variables.Append(Variables_item)
		}
	}
	return Variables
}

// lua_TemplateData_Variables_setter 设置 TemplateData.Variables 字段值
// Lua 用法: obj.Variables = value
func lua_TemplateData_Variables_setter(L *lua.LState, obj *generator.TemplateData, index int) int {
	var Variables = []*parser.VarInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*parser.VarInfo](L, tb.RawGetInt(i))
			Variables = append(Variables, gv)
		}
	}
	obj.Variables = Variables
	return 0
}

// registerTemplateData 注册 TemplateData 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTemplateData(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*generator.TemplateData](L)
	L.SetField(mt, "__metatable", lua.LString("generator.TemplateData"))
	getter := map[string]func(L *lua.LState, obj *generator.TemplateData) lua.LValue{
		"Constants":   lua_TemplateData_Constants_getter,
		"Doc":         lua_TemplateData_Doc_getter,
		"Functions":   lua_TemplateData_Functions_getter,
		"Interfaces":  lua_TemplateData_Interfaces_getter,
		"PackageInfo": lua_TemplateData_PackageInfo_getter,
		"PackageName": lua_TemplateData_PackageName_getter,
		"Types":       lua_TemplateData_Types_getter,
		"Variables":   lua_TemplateData_Variables_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTemplateData)))

	setter := map[string]func(L *lua.LState, obj *generator.TemplateData, idx int) int{
		"Constants":   lua_TemplateData_Constants_setter,
		"Doc":         lua_TemplateData_Doc_setter,
		"Functions":   lua_TemplateData_Functions_setter,
		"Interfaces":  lua_TemplateData_Interfaces_setter,
		"PackageInfo": lua_TemplateData_PackageInfo_setter,
		"PackageName": lua_TemplateData_PackageName_setter,
		"Types":       lua_TemplateData_Types_setter,
		"Variables":   lua_TemplateData_Variables_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTemplateData)))

	// 注册构造方法
	creatorFunc := func() *generator.TemplateData { return new(generator.TemplateData) }
	convertFunc := TemplateDataToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TemplateData"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*generator.TemplateData](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TemplateData", tb)
}

func lua_At(L *lua.LState) int {
	var arg1 = []any{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoAny(L, tb.RawGetInt(i))
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := generator.At(arg1, arg2)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Contains(L *lua.LState) int {
	var arg1 = []any{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoAny(L, tb.RawGetInt(i))
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := generator.Contains(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsFirstLetterLower(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := generator.IsFirstLetterLower(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsFirstLetterUpper(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := generator.IsFirstLetterUpper(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewGenerator(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*parser.ParseResult](L, L.Get(1))
	var arg2 *generator.Config
	if value := LuaValueToConfig(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := generator.NewGenerator(arg1, arg2)

	var lresult1 = GeneratorToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseList(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := generator.ParseList(arg1)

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

func lua_Qualifier(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*types.Package](L, L.Get(1))

	result1 := generator.Qualifier(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("generator") 时执行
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
	tb.RawSetString("At", L.NewFunction(lua_At))
	tb.RawSetString("Contains", L.NewFunction(lua_Contains))
	tb.RawSetString("IsFirstLetterLower", L.NewFunction(lua_IsFirstLetterLower))
	tb.RawSetString("IsFirstLetterUpper", L.NewFunction(lua_IsFirstLetterUpper))
	tb.RawSetString("NewGenerator", L.NewFunction(lua_NewGenerator))
	tb.RawSetString("ParseList", L.NewFunction(lua_ParseList))
	tb.RawSetString("Qualifier", L.NewFunction(lua_Qualifier))

	// 注册所有类型
	registerConfig(L, tb)
	registerGenerator(L, tb)
	registerTemplateData(L, tb)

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
//	local mypkg = require("generator")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
