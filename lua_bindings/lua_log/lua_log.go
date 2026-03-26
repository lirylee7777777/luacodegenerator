package lua_log

import (
	"io"
	"log"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "log"

// ============================================================
//
// # Logger - Lua 类型绑定
//
// ============================================================

// Go 类型: *log.Logger
// Lua 类型: Logger
// Metatable 名称: log.Logger
// LuaValueToLogger 将 Lua 值转换为 Go *log.Logger 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *log.Logger: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLogger(L *lua.LState, lv lua.LValue) *log.Logger {
	return converter.LuaValueToGoGeneric[*log.Logger](L, lv)
}

// LoggerToLuaValue 将 Go *log.Logger 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LoggerToLuaValue(L *lua.LState, obj *log.Logger) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Logger_Fatal(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Fatal(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Fatal'")
	return 0
}

func lua_Logger_Fatalf(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = []any{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg2 = append(arg2, gv)
		}

		obj.Fatalf(arg1, arg2...)

		return 0
	}
	L.ArgError(1, "does not 'Fatalf'")
	return 0
}

func lua_Logger_Fatalln(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Fatalln(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Fatalln'")
	return 0
}

func lua_Logger_Flags(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {

		result1 := obj.Flags()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Flags'")
	return 0
}

func lua_Logger_Output(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.Output(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Output'")
	return 0
}

func lua_Logger_Panic(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Panic(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Panic'")
	return 0
}

func lua_Logger_Panicf(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = []any{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg2 = append(arg2, gv)
		}

		obj.Panicf(arg1, arg2...)

		return 0
	}
	L.ArgError(1, "does not 'Panicf'")
	return 0
}

func lua_Logger_Panicln(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Panicln(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Panicln'")
	return 0
}

func lua_Logger_Prefix(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {

		result1 := obj.Prefix()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Prefix'")
	return 0
}

func lua_Logger_Print(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Print(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Print'")
	return 0
}

func lua_Logger_Printf(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = []any{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg2 = append(arg2, gv)
		}

		obj.Printf(arg1, arg2...)

		return 0
	}
	L.ArgError(1, "does not 'Printf'")
	return 0
}

func lua_Logger_Println(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = []any{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg1 = append(arg1, gv)
		}

		obj.Println(arg1...)

		return 0
	}
	L.ArgError(1, "does not 'Println'")
	return 0
}

func lua_Logger_SetFlags(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetFlags(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetFlags'")
	return 0
}

func lua_Logger_SetOutput(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		obj.SetOutput(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetOutput'")
	return 0
}

func lua_Logger_SetPrefix(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.SetPrefix(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetPrefix'")
	return 0
}

func lua_Logger_Writer(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {

		result1 := obj.Writer()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Writer'")
	return 0
}

// registerLogger 注册 Logger 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLogger(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*log.Logger](L)
	L.SetField(mt, "__metatable", lua.LString("log.Logger"))
	getter := map[string]func(L *lua.LState, obj *log.Logger) lua.LValue{
		"Fatal":     func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Fatal) },
		"Fatalf":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Fatalf) },
		"Fatalln":   func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Fatalln) },
		"Flags":     func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Flags) },
		"Output":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Output) },
		"Panic":     func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Panic) },
		"Panicf":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Panicf) },
		"Panicln":   func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Panicln) },
		"Prefix":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Prefix) },
		"Print":     func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Print) },
		"Printf":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Printf) },
		"Println":   func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Println) },
		"SetFlags":  func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_SetFlags) },
		"SetOutput": func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_SetOutput) },
		"SetPrefix": func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_SetPrefix) },
		"Writer":    func(L *lua.LState, obj *log.Logger) lua.LValue { return L.NewFunction(lua_Logger_Writer) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLogger)))

	setter := map[string]func(L *lua.LState, obj *log.Logger, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLogger)))

	// 注册构造方法
	creatorFunc := func() *log.Logger { return new(log.Logger) }
	convertFunc := LoggerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Logger"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*log.Logger](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Logger", tb)
}

func lua_Default(L *lua.LState) int {

	result1 := log.Default()

	var lresult1 = LoggerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Fatal(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Fatal(arg1...)

	return 0
}

func lua_Fatalf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	log.Fatalf(arg1, arg2...)

	return 0
}

func lua_Fatalln(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Fatalln(arg1...)

	return 0
}

func lua_Flags(L *lua.LState) int {

	result1 := log.Flags()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_New(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := log.New(arg1, arg2, arg3)

	var lresult1 = LoggerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Output(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := log.Output(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Panic(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Panic(arg1...)

	return 0
}

func lua_Panicf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	log.Panicf(arg1, arg2...)

	return 0
}

func lua_Panicln(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Panicln(arg1...)

	return 0
}

func lua_Prefix(L *lua.LState) int {

	result1 := log.Prefix()

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Print(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Print(arg1...)

	return 0
}

func lua_Printf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	log.Printf(arg1, arg2...)

	return 0
}

func lua_Println(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	log.Println(arg1...)

	return 0
}

func lua_SetFlags(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	log.SetFlags(arg1)

	return 0
}

func lua_SetOutput(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(1))

	log.SetOutput(arg1)

	return 0
}

func lua_SetPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	log.SetPrefix(arg1)

	return 0
}

func lua_Writer(L *lua.LState) int {

	result1 := log.Writer()

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_LUTC_getter 获取常量 LUTC 的值
// Lua 用法: local value = mypkg.LUTC
// 注意: 常量只读，无 setter
func lua_LUTC_getter(L *lua.LState) lua.LValue {
	var LUTC = lua.LNumber(log.LUTC)
	return LUTC
}

// lua_Ldate_getter 获取常量 Ldate 的值
// Lua 用法: local value = mypkg.Ldate
// 注意: 常量只读，无 setter
func lua_Ldate_getter(L *lua.LState) lua.LValue {
	var Ldate = lua.LNumber(log.Ldate)
	return Ldate
}

// lua_Llongfile_getter 获取常量 Llongfile 的值
// Lua 用法: local value = mypkg.Llongfile
// 注意: 常量只读，无 setter
func lua_Llongfile_getter(L *lua.LState) lua.LValue {
	var Llongfile = lua.LNumber(log.Llongfile)
	return Llongfile
}

// lua_Lmicroseconds_getter 获取常量 Lmicroseconds 的值
// Lua 用法: local value = mypkg.Lmicroseconds
// 注意: 常量只读，无 setter
func lua_Lmicroseconds_getter(L *lua.LState) lua.LValue {
	var Lmicroseconds = lua.LNumber(log.Lmicroseconds)
	return Lmicroseconds
}

// lua_Lmsgprefix_getter 获取常量 Lmsgprefix 的值
// Lua 用法: local value = mypkg.Lmsgprefix
// 注意: 常量只读，无 setter
func lua_Lmsgprefix_getter(L *lua.LState) lua.LValue {
	var Lmsgprefix = lua.LNumber(log.Lmsgprefix)
	return Lmsgprefix
}

// lua_Lshortfile_getter 获取常量 Lshortfile 的值
// Lua 用法: local value = mypkg.Lshortfile
// 注意: 常量只读，无 setter
func lua_Lshortfile_getter(L *lua.LState) lua.LValue {
	var Lshortfile = lua.LNumber(log.Lshortfile)
	return Lshortfile
}

// lua_LstdFlags_getter 获取常量 LstdFlags 的值
// Lua 用法: local value = mypkg.LstdFlags
// 注意: 常量只读，无 setter
func lua_LstdFlags_getter(L *lua.LState) lua.LValue {
	var LstdFlags = lua.LNumber(log.LstdFlags)
	return LstdFlags
}

// lua_Ltime_getter 获取常量 Ltime 的值
// Lua 用法: local value = mypkg.Ltime
// 注意: 常量只读，无 setter
func lua_Ltime_getter(L *lua.LState) lua.LValue {
	var Ltime = lua.LNumber(log.Ltime)
	return Ltime
}

// loader 模块加载函数
// 当 Lua 调用 require("log") 时执行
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
		"LUTC":          lua_LUTC_getter,
		"Ldate":         lua_Ldate_getter,
		"Llongfile":     lua_Llongfile_getter,
		"Lmicroseconds": lua_Lmicroseconds_getter,
		"Lmsgprefix":    lua_Lmsgprefix_getter,
		"Lshortfile":    lua_Lshortfile_getter,
		"LstdFlags":     lua_LstdFlags_getter,
		"Ltime":         lua_Ltime_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Default", L.NewFunction(lua_Default))
	tb.RawSetString("Fatal", L.NewFunction(lua_Fatal))
	tb.RawSetString("Fatalf", L.NewFunction(lua_Fatalf))
	tb.RawSetString("Fatalln", L.NewFunction(lua_Fatalln))
	tb.RawSetString("Flags", L.NewFunction(lua_Flags))
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("Output", L.NewFunction(lua_Output))
	tb.RawSetString("Panic", L.NewFunction(lua_Panic))
	tb.RawSetString("Panicf", L.NewFunction(lua_Panicf))
	tb.RawSetString("Panicln", L.NewFunction(lua_Panicln))
	tb.RawSetString("Prefix", L.NewFunction(lua_Prefix))
	tb.RawSetString("Print", L.NewFunction(lua_Print))
	tb.RawSetString("Printf", L.NewFunction(lua_Printf))
	tb.RawSetString("Println", L.NewFunction(lua_Println))
	tb.RawSetString("SetFlags", L.NewFunction(lua_SetFlags))
	tb.RawSetString("SetOutput", L.NewFunction(lua_SetOutput))
	tb.RawSetString("SetPrefix", L.NewFunction(lua_SetPrefix))
	tb.RawSetString("Writer", L.NewFunction(lua_Writer))

	// 注册所有类型
	registerLogger(L, tb)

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
//	local mypkg = require("log")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
