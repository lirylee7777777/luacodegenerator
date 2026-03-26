package lua_exec

import (
	"context"
	"io"
	"luacodegenerator/pkg/converter"
	"os"
	"os/exec"
	"syscall"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "exec"

// ============================================================
//
// # Cmd - Lua 类型绑定
//
// ============================================================

// Go 类型: *exec.Cmd
// Lua 类型: Cmd
// Metatable 名称: exec.Cmd
// LuaValueToCmd 将 Lua 值转换为 Go *exec.Cmd 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *exec.Cmd: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCmd(L *lua.LState, lv lua.LValue) *exec.Cmd {
	return converter.LuaValueToGoGeneric[*exec.Cmd](L, lv)
}

// CmdToLuaValue 将 Go *exec.Cmd 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CmdToLuaValue(L *lua.LState, obj *exec.Cmd) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Cmd_Args_getter 获取 Cmd.Args 字段值
// Lua 用法: local value = obj.Args
func lua_Cmd_Args_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Args = L.NewTable()
	if len(obj.Args) > 0 {
		for _, gv := range obj.Args {
			var Args_item = lua.LString(gv)
			Args.Append(Args_item)
		}
	}
	return Args
}

// lua_Cmd_Args_setter 设置 Cmd.Args 字段值
// Lua 用法: obj.Args = value
func lua_Cmd_Args_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Args = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Args = append(Args, gv)
		}
	}
	obj.Args = Args
	return 0
}

// lua_Cmd_Cancel_getter 获取 Cmd.Cancel 字段值
// Lua 用法: local value = obj.Cancel
func lua_Cmd_Cancel_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Cancel = L.NewFunction(func(L *lua.LState) int {

		result1 := obj.Cancel()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return Cancel
}

// lua_Cmd_Cancel_setter 设置 Cmd.Cancel 字段值
// Lua 用法: obj.Cancel = value
func lua_Cmd_Cancel_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Cancel func() error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Cancel = func() error {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.Cancel = Cancel
	return 0
}

// lua_Cmd_Dir_getter 获取 Cmd.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_Cmd_Dir_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Dir = lua.LString(obj.Dir)
	return Dir
}

// lua_Cmd_Dir_setter 设置 Cmd.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_Cmd_Dir_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Dir = (string)(lua.LVAsString(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_Cmd_Env_getter 获取 Cmd.Env 字段值
// Lua 用法: local value = obj.Env
func lua_Cmd_Env_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Env = L.NewTable()
	if len(obj.Env) > 0 {
		for _, gv := range obj.Env {
			var Env_item = lua.LString(gv)
			Env.Append(Env_item)
		}
	}
	return Env
}

// lua_Cmd_Env_setter 设置 Cmd.Env 字段值
// Lua 用法: obj.Env = value
func lua_Cmd_Env_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Env = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Env = append(Env, gv)
		}
	}
	obj.Env = Env
	return 0
}

// lua_Cmd_Err_getter 获取 Cmd.Err 字段值
// Lua 用法: local value = obj.Err
func lua_Cmd_Err_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_Cmd_Err_setter 设置 Cmd.Err 字段值
// Lua 用法: obj.Err = value
func lua_Cmd_Err_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_Cmd_ExtraFiles_getter 获取 Cmd.ExtraFiles 字段值
// Lua 用法: local value = obj.ExtraFiles
func lua_Cmd_ExtraFiles_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var ExtraFiles = L.NewTable()
	if len(obj.ExtraFiles) > 0 {
		for _, gv := range obj.ExtraFiles {
			var ExtraFiles_item = converter.GoGenericToLuaValue(L, gv)
			ExtraFiles.Append(ExtraFiles_item)
		}
	}
	return ExtraFiles
}

// lua_Cmd_ExtraFiles_setter 设置 Cmd.ExtraFiles 字段值
// Lua 用法: obj.ExtraFiles = value
func lua_Cmd_ExtraFiles_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var ExtraFiles = []*os.File{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[*os.File](L, tb.RawGetInt(i))
			ExtraFiles = append(ExtraFiles, gv)
		}
	}
	obj.ExtraFiles = ExtraFiles
	return 0
}

// lua_Cmd_Path_getter 获取 Cmd.Path 字段值
// Lua 用法: local value = obj.Path
func lua_Cmd_Path_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Path = lua.LString(obj.Path)
	return Path
}

// lua_Cmd_Path_setter 设置 Cmd.Path 字段值
// Lua 用法: obj.Path = value
func lua_Cmd_Path_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_Cmd_Process_getter 获取 Cmd.Process 字段值
// Lua 用法: local value = obj.Process
func lua_Cmd_Process_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Process = converter.GoGenericToLuaValue(L, obj.Process)
	return Process
}

// lua_Cmd_Process_setter 设置 Cmd.Process 字段值
// Lua 用法: obj.Process = value
func lua_Cmd_Process_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Process = converter.LuaValueToGoGeneric[*os.Process](L, L.Get(index))
	obj.Process = Process
	return 0
}

// lua_Cmd_ProcessState_getter 获取 Cmd.ProcessState 字段值
// Lua 用法: local value = obj.ProcessState
func lua_Cmd_ProcessState_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var ProcessState = converter.GoGenericToLuaValue(L, obj.ProcessState)
	return ProcessState
}

// lua_Cmd_ProcessState_setter 设置 Cmd.ProcessState 字段值
// Lua 用法: obj.ProcessState = value
func lua_Cmd_ProcessState_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var ProcessState = converter.LuaValueToGoGeneric[*os.ProcessState](L, L.Get(index))
	obj.ProcessState = ProcessState
	return 0
}

// lua_Cmd_Stderr_getter 获取 Cmd.Stderr 字段值
// Lua 用法: local value = obj.Stderr
func lua_Cmd_Stderr_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Stderr = converter.GoGenericToLuaValue(L, obj.Stderr)
	return Stderr
}

// lua_Cmd_Stderr_setter 设置 Cmd.Stderr 字段值
// Lua 用法: obj.Stderr = value
func lua_Cmd_Stderr_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stderr = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(index))
	obj.Stderr = Stderr
	return 0
}

// lua_Cmd_Stdin_getter 获取 Cmd.Stdin 字段值
// Lua 用法: local value = obj.Stdin
func lua_Cmd_Stdin_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Stdin = converter.GoGenericToLuaValue(L, obj.Stdin)
	return Stdin
}

// lua_Cmd_Stdin_setter 设置 Cmd.Stdin 字段值
// Lua 用法: obj.Stdin = value
func lua_Cmd_Stdin_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stdin = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(index))
	obj.Stdin = Stdin
	return 0
}

// lua_Cmd_Stdout_getter 获取 Cmd.Stdout 字段值
// Lua 用法: local value = obj.Stdout
func lua_Cmd_Stdout_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var Stdout = converter.GoGenericToLuaValue(L, obj.Stdout)
	return Stdout
}

// lua_Cmd_Stdout_setter 设置 Cmd.Stdout 字段值
// Lua 用法: obj.Stdout = value
func lua_Cmd_Stdout_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stdout = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(index))
	obj.Stdout = Stdout
	return 0
}

// lua_Cmd_SysProcAttr_getter 获取 Cmd.SysProcAttr 字段值
// Lua 用法: local value = obj.SysProcAttr
func lua_Cmd_SysProcAttr_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var SysProcAttr = converter.GoGenericToLuaValue(L, obj.SysProcAttr)
	return SysProcAttr
}

// lua_Cmd_SysProcAttr_setter 设置 Cmd.SysProcAttr 字段值
// Lua 用法: obj.SysProcAttr = value
func lua_Cmd_SysProcAttr_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var SysProcAttr = converter.LuaValueToGoGeneric[*syscall.SysProcAttr](L, L.Get(index))
	obj.SysProcAttr = SysProcAttr
	return 0
}

// lua_Cmd_WaitDelay_getter 获取 Cmd.WaitDelay 字段值
// Lua 用法: local value = obj.WaitDelay
func lua_Cmd_WaitDelay_getter(L *lua.LState, obj *exec.Cmd) lua.LValue {
	var WaitDelay = lua.LNumber(obj.WaitDelay)
	return WaitDelay
}

// lua_Cmd_WaitDelay_setter 设置 Cmd.WaitDelay 字段值
// Lua 用法: obj.WaitDelay = value
func lua_Cmd_WaitDelay_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var WaitDelay = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WaitDelay = WaitDelay
	return 0
}

func lua_Cmd_CombinedOutput(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.CombinedOutput()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'CombinedOutput'")
	return 0
}

func lua_Cmd_Environ(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1 := obj.Environ()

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
	L.ArgError(1, "does not 'Environ'")
	return 0
}

func lua_Cmd_Output(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Output()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Output'")
	return 0
}

func lua_Cmd_Run(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1 := obj.Run()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Run'")
	return 0
}

func lua_Cmd_Start(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1 := obj.Start()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Start'")
	return 0
}

func lua_Cmd_StderrPipe(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.StderrPipe()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'StderrPipe'")
	return 0
}

func lua_Cmd_StdinPipe(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.StdinPipe()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'StdinPipe'")
	return 0
}

func lua_Cmd_StdoutPipe(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.StdoutPipe()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'StdoutPipe'")
	return 0
}

func lua_Cmd_String(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Cmd_Wait(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1 := obj.Wait()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Wait'")
	return 0
}

// registerCmd 注册 Cmd 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCmd(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*exec.Cmd](L)
	L.SetField(mt, "__metatable", lua.LString("exec.Cmd"))
	getter := map[string]func(L *lua.LState, obj *exec.Cmd) lua.LValue{
		"Args":           lua_Cmd_Args_getter,
		"Cancel":         lua_Cmd_Cancel_getter,
		"Dir":            lua_Cmd_Dir_getter,
		"Env":            lua_Cmd_Env_getter,
		"Err":            lua_Cmd_Err_getter,
		"ExtraFiles":     lua_Cmd_ExtraFiles_getter,
		"Path":           lua_Cmd_Path_getter,
		"Process":        lua_Cmd_Process_getter,
		"ProcessState":   lua_Cmd_ProcessState_getter,
		"Stderr":         lua_Cmd_Stderr_getter,
		"Stdin":          lua_Cmd_Stdin_getter,
		"Stdout":         lua_Cmd_Stdout_getter,
		"SysProcAttr":    lua_Cmd_SysProcAttr_getter,
		"WaitDelay":      lua_Cmd_WaitDelay_getter,
		"CombinedOutput": func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_CombinedOutput) },
		"Environ":        func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_Environ) },
		"Output":         func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_Output) },
		"Run":            func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_Run) },
		"Start":          func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_Start) },
		"StderrPipe":     func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_StderrPipe) },
		"StdinPipe":      func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_StdinPipe) },
		"StdoutPipe":     func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_StdoutPipe) },
		"String":         func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_String) },
		"Wait":           func(L *lua.LState, obj *exec.Cmd) lua.LValue { return L.NewFunction(lua_Cmd_Wait) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCmd)))

	setter := map[string]func(L *lua.LState, obj *exec.Cmd, idx int) int{
		"Args":         lua_Cmd_Args_setter,
		"Cancel":       lua_Cmd_Cancel_setter,
		"Dir":          lua_Cmd_Dir_setter,
		"Env":          lua_Cmd_Env_setter,
		"Err":          lua_Cmd_Err_setter,
		"ExtraFiles":   lua_Cmd_ExtraFiles_setter,
		"Path":         lua_Cmd_Path_setter,
		"Process":      lua_Cmd_Process_setter,
		"ProcessState": lua_Cmd_ProcessState_setter,
		"Stderr":       lua_Cmd_Stderr_setter,
		"Stdin":        lua_Cmd_Stdin_setter,
		"Stdout":       lua_Cmd_Stdout_setter,
		"SysProcAttr":  lua_Cmd_SysProcAttr_setter,
		"WaitDelay":    lua_Cmd_WaitDelay_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCmd)))

	// 注册构造方法
	creatorFunc := func() *exec.Cmd { return new(exec.Cmd) }
	convertFunc := CmdToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Cmd"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*exec.Cmd](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Cmd", tb)
}

// ============================================================
//
// # Error - Lua 类型绑定
//
// ============================================================

// Go 类型: *exec.Error
// Lua 类型: Error
// Metatable 名称: exec.Error
// LuaValueToError 将 Lua 值转换为 Go *exec.Error 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *exec.Error: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToError(L *lua.LState, lv lua.LValue) *exec.Error {
	return converter.LuaValueToGoGeneric[*exec.Error](L, lv)
}

// ErrorToLuaValue 将 Go *exec.Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorToLuaValue(L *lua.LState, obj *exec.Error) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Error_Err_getter 获取 Error.Err 字段值
// Lua 用法: local value = obj.Err
func lua_Error_Err_getter(L *lua.LState, obj *exec.Error) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_Error_Err_setter 设置 Error.Err 字段值
// Lua 用法: obj.Err = value
func lua_Error_Err_setter(L *lua.LState, obj *exec.Error, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_Error_Name_getter 获取 Error.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Error_Name_getter(L *lua.LState, obj *exec.Error) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Error_Name_setter 设置 Error.Name 字段值
// Lua 用法: obj.Name = value
func lua_Error_Name_setter(L *lua.LState, obj *exec.Error, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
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

func lua_Error_Unwrap(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerError 注册 Error 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*exec.Error](L)
	L.SetField(mt, "__metatable", lua.LString("exec.Error"))
	getter := map[string]func(L *lua.LState, obj *exec.Error) lua.LValue{
		"Err":    lua_Error_Err_getter,
		"Name":   lua_Error_Name_getter,
		"Error":  func(L *lua.LState, obj *exec.Error) lua.LValue { return L.NewFunction(lua_Error_Error) },
		"Unwrap": func(L *lua.LState, obj *exec.Error) lua.LValue { return L.NewFunction(lua_Error_Unwrap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToError)))

	setter := map[string]func(L *lua.LState, obj *exec.Error, idx int) int{
		"Err":  lua_Error_Err_setter,
		"Name": lua_Error_Name_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToError)))

	// 注册构造方法
	creatorFunc := func() *exec.Error { return new(exec.Error) }
	convertFunc := ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Error"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*exec.Error](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Error", tb)
}

// ============================================================
//
// # ExitError - Lua 类型绑定
//
// ============================================================

// Go 类型: *exec.ExitError
// Lua 类型: ExitError
// Metatable 名称: exec.ExitError
// LuaValueToExitError 将 Lua 值转换为 Go *exec.ExitError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *exec.ExitError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToExitError(L *lua.LState, lv lua.LValue) *exec.ExitError {
	return converter.LuaValueToGoGeneric[*exec.ExitError](L, lv)
}

// ExitErrorToLuaValue 将 Go *exec.ExitError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ExitErrorToLuaValue(L *lua.LState, obj *exec.ExitError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ExitError_ProcessState_getter 获取 ExitError.ProcessState 字段值
// Lua 用法: local value = obj.ProcessState
func lua_ExitError_ProcessState_getter(L *lua.LState, obj *exec.ExitError) lua.LValue {
	var ProcessState = converter.GoGenericToLuaValue(L, obj.ProcessState)
	return ProcessState
}

// lua_ExitError_ProcessState_setter 设置 ExitError.ProcessState 字段值
// Lua 用法: obj.ProcessState = value
func lua_ExitError_ProcessState_setter(L *lua.LState, obj *exec.ExitError, index int) int {
	var ProcessState = converter.LuaValueToGoGeneric[*os.ProcessState](L, L.Get(index))
	obj.ProcessState = ProcessState
	return 0
}

// lua_ExitError_Stderr_getter 获取 ExitError.Stderr 字段值
// Lua 用法: local value = obj.Stderr
func lua_ExitError_Stderr_getter(L *lua.LState, obj *exec.ExitError) lua.LValue {
	var Stderr = lua.LString(obj.Stderr)
	return Stderr
}

// lua_ExitError_Stderr_setter 设置 ExitError.Stderr 字段值
// Lua 用法: obj.Stderr = value
func lua_ExitError_Stderr_setter(L *lua.LState, obj *exec.ExitError, index int) int {
	var Stderr = ([]byte)(lua.LVAsString(L.Get(index)))
	obj.Stderr = Stderr
	return 0
}

func lua_ExitError_Error(L *lua.LState) int {
	if obj := LuaValueToExitError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerExitError 注册 ExitError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerExitError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*exec.ExitError](L)
	L.SetField(mt, "__metatable", lua.LString("exec.ExitError"))
	getter := map[string]func(L *lua.LState, obj *exec.ExitError) lua.LValue{
		"ProcessState": lua_ExitError_ProcessState_getter,
		"Stderr":       lua_ExitError_Stderr_getter,
		"Error":        func(L *lua.LState, obj *exec.ExitError) lua.LValue { return L.NewFunction(lua_ExitError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToExitError)))

	setter := map[string]func(L *lua.LState, obj *exec.ExitError, idx int) int{
		"ProcessState": lua_ExitError_ProcessState_setter,
		"Stderr":       lua_ExitError_Stderr_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToExitError)))

	// 注册构造方法
	creatorFunc := func() *exec.ExitError { return new(exec.ExitError) }
	convertFunc := ExitErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ExitError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*exec.ExitError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ExitError", tb)
}

func lua_Command(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []string{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg2 = append(arg2, gv)
	}

	result1 := exec.Command(arg1, arg2...)

	var lresult1 = CmdToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_CommandContext(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = []string{}
	for i, top := 3, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg3 = append(arg3, gv)
	}

	result1 := exec.CommandContext(arg1, arg2, arg3...)

	var lresult1 = CmdToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_LookPath(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := exec.LookPath(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

// lua_ErrDot_getter 获取 ErrDot 字段值
// Lua 用法: local value = obj.ErrDot
func lua_ErrDot_getter(L *lua.LState) lua.LValue {
	var ErrDot = converter.GoErrorToLuaValue(exec.ErrDot)
	return ErrDot
}

// lua_ErrDot_setter 设置 ErrDot 字段值
// Lua 用法: obj.ErrDot = value
func lua_ErrDot_setter(L *lua.LState, index int) int {
	var ErrDot = converter.LuaValueToGoError(L, L.Get(index))
	exec.ErrDot = ErrDot
	return 0
}

// lua_ErrNotFound_getter 获取 ErrNotFound 字段值
// Lua 用法: local value = obj.ErrNotFound
func lua_ErrNotFound_getter(L *lua.LState) lua.LValue {
	var ErrNotFound = converter.GoErrorToLuaValue(exec.ErrNotFound)
	return ErrNotFound
}

// lua_ErrNotFound_setter 设置 ErrNotFound 字段值
// Lua 用法: obj.ErrNotFound = value
func lua_ErrNotFound_setter(L *lua.LState, index int) int {
	var ErrNotFound = converter.LuaValueToGoError(L, L.Get(index))
	exec.ErrNotFound = ErrNotFound
	return 0
}

// lua_ErrWaitDelay_getter 获取 ErrWaitDelay 字段值
// Lua 用法: local value = obj.ErrWaitDelay
func lua_ErrWaitDelay_getter(L *lua.LState) lua.LValue {
	var ErrWaitDelay = converter.GoErrorToLuaValue(exec.ErrWaitDelay)
	return ErrWaitDelay
}

// lua_ErrWaitDelay_setter 设置 ErrWaitDelay 字段值
// Lua 用法: obj.ErrWaitDelay = value
func lua_ErrWaitDelay_setter(L *lua.LState, index int) int {
	var ErrWaitDelay = converter.LuaValueToGoError(L, L.Get(index))
	exec.ErrWaitDelay = ErrWaitDelay
	return 0
}

// loader 模块加载函数
// 当 Lua 调用 require("exec") 时执行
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
		"ErrDot":       lua_ErrDot_getter,
		"ErrNotFound":  lua_ErrNotFound_getter,
		"ErrWaitDelay": lua_ErrWaitDelay_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"ErrDot":       lua_ErrDot_setter,
		"ErrNotFound":  lua_ErrNotFound_setter,
		"ErrWaitDelay": lua_ErrWaitDelay_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Command", L.NewFunction(lua_Command))
	tb.RawSetString("CommandContext", L.NewFunction(lua_CommandContext))
	tb.RawSetString("LookPath", L.NewFunction(lua_LookPath))

	// 注册所有类型
	registerCmd(L, tb)
	registerError(L, tb)
	registerExitError(L, tb)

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
//	local mypkg = require("exec")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
