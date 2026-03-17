package lua_log

import (
	"io"
	"log"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*log.Logger)
	if !ok {
		L.ArgError(1, "is not '*log.Logger'")
		return nil
	}
	return obj
}

// LoggerToLuaValue 将 Go *log.Logger 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LoggerToLuaValue(L *lua.LState, obj *log.Logger) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "log.Logger")
}

func lua_Logger_SetOutput(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

		obj.SetOutput(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetOutput'")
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

func lua_Logger_SetFlags(L *lua.LState) int {
	if obj := LuaValueToLogger(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetFlags(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetFlags'")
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

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Writer'")
	return 0
}

// registerLogger 注册 Logger 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLogger(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("log.Logger")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLogger(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "SetOutput":
				L.Push(L.NewFunction(lua_Logger_SetOutput))
				return 1
			case "Output":
				L.Push(L.NewFunction(lua_Logger_Output))
				return 1
			case "Print":
				L.Push(L.NewFunction(lua_Logger_Print))
				return 1
			case "Printf":
				L.Push(L.NewFunction(lua_Logger_Printf))
				return 1
			case "Println":
				L.Push(L.NewFunction(lua_Logger_Println))
				return 1
			case "Fatal":
				L.Push(L.NewFunction(lua_Logger_Fatal))
				return 1
			case "Fatalf":
				L.Push(L.NewFunction(lua_Logger_Fatalf))
				return 1
			case "Fatalln":
				L.Push(L.NewFunction(lua_Logger_Fatalln))
				return 1
			case "Panic":
				L.Push(L.NewFunction(lua_Logger_Panic))
				return 1
			case "Panicf":
				L.Push(L.NewFunction(lua_Logger_Panicf))
				return 1
			case "Panicln":
				L.Push(L.NewFunction(lua_Logger_Panicln))
				return 1
			case "Flags":
				L.Push(L.NewFunction(lua_Logger_Flags))
				return 1
			case "SetFlags":
				L.Push(L.NewFunction(lua_Logger_SetFlags))
				return 1
			case "Prefix":
				L.Push(L.NewFunction(lua_Logger_Prefix))
				return 1
			case "SetPrefix":
				L.Push(L.NewFunction(lua_Logger_SetPrefix))
				return 1
			case "Writer":
				L.Push(L.NewFunction(lua_Logger_Writer))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLogger(L, L.Get(1))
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
	creatorFunc := func() *log.Logger { return new(log.Logger) }
	convertFunc := LoggerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Logger"))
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)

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

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_LUTC_getter 获取常量 LUTC 的值
// Lua 用法: local value = mypkg.LUTC
// 注意: 常量只读，无 setter
func lua_LUTC_getter(L *lua.LState) int {
	var LUTC = lua.LNumber(log.LUTC)
	L.Push(LUTC)
	return 1
}

// lua_Ldate_getter 获取常量 Ldate 的值
// Lua 用法: local value = mypkg.Ldate
// 注意: 常量只读，无 setter
func lua_Ldate_getter(L *lua.LState) int {
	var Ldate = lua.LNumber(log.Ldate)
	L.Push(Ldate)
	return 1
}

// lua_Llongfile_getter 获取常量 Llongfile 的值
// Lua 用法: local value = mypkg.Llongfile
// 注意: 常量只读，无 setter
func lua_Llongfile_getter(L *lua.LState) int {
	var Llongfile = lua.LNumber(log.Llongfile)
	L.Push(Llongfile)
	return 1
}

// lua_Lmicroseconds_getter 获取常量 Lmicroseconds 的值
// Lua 用法: local value = mypkg.Lmicroseconds
// 注意: 常量只读，无 setter
func lua_Lmicroseconds_getter(L *lua.LState) int {
	var Lmicroseconds = lua.LNumber(log.Lmicroseconds)
	L.Push(Lmicroseconds)
	return 1
}

// lua_Lmsgprefix_getter 获取常量 Lmsgprefix 的值
// Lua 用法: local value = mypkg.Lmsgprefix
// 注意: 常量只读，无 setter
func lua_Lmsgprefix_getter(L *lua.LState) int {
	var Lmsgprefix = lua.LNumber(log.Lmsgprefix)
	L.Push(Lmsgprefix)
	return 1
}

// lua_Lshortfile_getter 获取常量 Lshortfile 的值
// Lua 用法: local value = mypkg.Lshortfile
// 注意: 常量只读，无 setter
func lua_Lshortfile_getter(L *lua.LState) int {
	var Lshortfile = lua.LNumber(log.Lshortfile)
	L.Push(Lshortfile)
	return 1
}

// lua_LstdFlags_getter 获取常量 LstdFlags 的值
// Lua 用法: local value = mypkg.LstdFlags
// 注意: 常量只读，无 setter
func lua_LstdFlags_getter(L *lua.LState) int {
	var LstdFlags = lua.LNumber(log.LstdFlags)
	L.Push(LstdFlags)
	return 1
}

// lua_Ltime_getter 获取常量 Ltime 的值
// Lua 用法: local value = mypkg.Ltime
// 注意: 常量只读，无 setter
func lua_Ltime_getter(L *lua.LState) int {
	var Ltime = lua.LNumber(log.Ltime)
	L.Push(Ltime)
	return 1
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
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			case "LUTC":
				return lua_LUTC_getter(L)
			case "Ldate":
				return lua_Ldate_getter(L)
			case "Llongfile":
				return lua_Llongfile_getter(L)
			case "Lmicroseconds":
				return lua_Lmicroseconds_getter(L)
			case "Lmsgprefix":
				return lua_Lmsgprefix_getter(L)
			case "Lshortfile":
				return lua_Lshortfile_getter(L)
			case "LstdFlags":
				return lua_LstdFlags_getter(L)
			case "Ltime":
				return lua_Ltime_getter(L)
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
