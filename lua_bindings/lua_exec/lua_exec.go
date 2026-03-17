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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*exec.Cmd)
	if !ok {
		L.ArgError(1, "is not '*exec.Cmd'")
		return nil
	}
	return obj
}

// CmdToLuaValue 将 Go *exec.Cmd 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CmdToLuaValue(L *lua.LState, obj *exec.Cmd) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "exec.Cmd")
}

// lua_Cmd_Path_getter 获取 Cmd.Path 字段值
// Lua 用法: local value = obj.Path
func lua_Cmd_Path_getter(L *lua.LState, obj *exec.Cmd) int {
	var Path = lua.LString(obj.Path)
	L.Push(Path)
	return 1
}

// lua_Cmd_Path_setter 设置 Cmd.Path 字段值
// Lua 用法: obj.Path = value
func lua_Cmd_Path_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_Cmd_Args_getter 获取 Cmd.Args 字段值
// Lua 用法: local value = obj.Args
func lua_Cmd_Args_getter(L *lua.LState, obj *exec.Cmd) int {
	var Args = L.NewTable()
	if len(obj.Args) > 0 {
		for _, gv := range obj.Args {
			var Args_item = lua.LString(gv)
			Args.Append(Args_item)
		}
	}
	L.Push(Args)
	return 1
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

// lua_Cmd_Env_getter 获取 Cmd.Env 字段值
// Lua 用法: local value = obj.Env
func lua_Cmd_Env_getter(L *lua.LState, obj *exec.Cmd) int {
	var Env = L.NewTable()
	if len(obj.Env) > 0 {
		for _, gv := range obj.Env {
			var Env_item = lua.LString(gv)
			Env.Append(Env_item)
		}
	}
	L.Push(Env)
	return 1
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

// lua_Cmd_Dir_getter 获取 Cmd.Dir 字段值
// Lua 用法: local value = obj.Dir
func lua_Cmd_Dir_getter(L *lua.LState, obj *exec.Cmd) int {
	var Dir = lua.LString(obj.Dir)
	L.Push(Dir)
	return 1
}

// lua_Cmd_Dir_setter 设置 Cmd.Dir 字段值
// Lua 用法: obj.Dir = value
func lua_Cmd_Dir_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Dir = (string)(lua.LVAsString(L.Get(index)))
	obj.Dir = Dir
	return 0
}

// lua_Cmd_Stdin_getter 获取 Cmd.Stdin 字段值
// Lua 用法: local value = obj.Stdin
func lua_Cmd_Stdin_getter(L *lua.LState, obj *exec.Cmd) int {
	var Stdin = converter.GoAnyToLuaValue(L, obj.Stdin)
	L.Push(Stdin)
	return 1
}

// lua_Cmd_Stdin_setter 设置 Cmd.Stdin 字段值
// Lua 用法: obj.Stdin = value
func lua_Cmd_Stdin_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stdin = converter.LuaValueToGoAny(L, L.Get(index)).(io.Reader)
	obj.Stdin = Stdin
	return 0
}

// lua_Cmd_Stdout_getter 获取 Cmd.Stdout 字段值
// Lua 用法: local value = obj.Stdout
func lua_Cmd_Stdout_getter(L *lua.LState, obj *exec.Cmd) int {
	var Stdout = converter.GoAnyToLuaValue(L, obj.Stdout)
	L.Push(Stdout)
	return 1
}

// lua_Cmd_Stdout_setter 设置 Cmd.Stdout 字段值
// Lua 用法: obj.Stdout = value
func lua_Cmd_Stdout_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stdout = converter.LuaValueToGoAny(L, L.Get(index)).(io.Writer)
	obj.Stdout = Stdout
	return 0
}

// lua_Cmd_Stderr_getter 获取 Cmd.Stderr 字段值
// Lua 用法: local value = obj.Stderr
func lua_Cmd_Stderr_getter(L *lua.LState, obj *exec.Cmd) int {
	var Stderr = converter.GoAnyToLuaValue(L, obj.Stderr)
	L.Push(Stderr)
	return 1
}

// lua_Cmd_Stderr_setter 设置 Cmd.Stderr 字段值
// Lua 用法: obj.Stderr = value
func lua_Cmd_Stderr_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Stderr = converter.LuaValueToGoAny(L, L.Get(index)).(io.Writer)
	obj.Stderr = Stderr
	return 0
}

// lua_Cmd_ExtraFiles_getter 获取 Cmd.ExtraFiles 字段值
// Lua 用法: local value = obj.ExtraFiles
func lua_Cmd_ExtraFiles_getter(L *lua.LState, obj *exec.Cmd) int {
	var ExtraFiles = L.NewTable()
	if len(obj.ExtraFiles) > 0 {
		for _, gv := range obj.ExtraFiles {
			var ExtraFiles_item = converter.GoAnyToLuaValue(L, gv)
			ExtraFiles.Append(ExtraFiles_item)
		}
	}
	L.Push(ExtraFiles)
	return 1
}

// lua_Cmd_ExtraFiles_setter 设置 Cmd.ExtraFiles 字段值
// Lua 用法: obj.ExtraFiles = value
func lua_Cmd_ExtraFiles_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var ExtraFiles = []*os.File{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoAny(L, tb.RawGetInt(i)).(*os.File)
			ExtraFiles = append(ExtraFiles, gv)
		}
	}
	obj.ExtraFiles = ExtraFiles
	return 0
}

// lua_Cmd_SysProcAttr_getter 获取 Cmd.SysProcAttr 字段值
// Lua 用法: local value = obj.SysProcAttr
func lua_Cmd_SysProcAttr_getter(L *lua.LState, obj *exec.Cmd) int {
	var SysProcAttr = converter.GoAnyToLuaValue(L, obj.SysProcAttr)
	L.Push(SysProcAttr)
	return 1
}

// lua_Cmd_SysProcAttr_setter 设置 Cmd.SysProcAttr 字段值
// Lua 用法: obj.SysProcAttr = value
func lua_Cmd_SysProcAttr_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var SysProcAttr = converter.LuaValueToGoAny(L, L.Get(index)).(*syscall.SysProcAttr)
	obj.SysProcAttr = SysProcAttr
	return 0
}

// lua_Cmd_Process_getter 获取 Cmd.Process 字段值
// Lua 用法: local value = obj.Process
func lua_Cmd_Process_getter(L *lua.LState, obj *exec.Cmd) int {
	var Process = converter.GoAnyToLuaValue(L, obj.Process)
	L.Push(Process)
	return 1
}

// lua_Cmd_Process_setter 设置 Cmd.Process 字段值
// Lua 用法: obj.Process = value
func lua_Cmd_Process_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Process = converter.LuaValueToGoAny(L, L.Get(index)).(*os.Process)
	obj.Process = Process
	return 0
}

// lua_Cmd_ProcessState_getter 获取 Cmd.ProcessState 字段值
// Lua 用法: local value = obj.ProcessState
func lua_Cmd_ProcessState_getter(L *lua.LState, obj *exec.Cmd) int {
	var ProcessState = converter.GoAnyToLuaValue(L, obj.ProcessState)
	L.Push(ProcessState)
	return 1
}

// lua_Cmd_ProcessState_setter 设置 Cmd.ProcessState 字段值
// Lua 用法: obj.ProcessState = value
func lua_Cmd_ProcessState_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var ProcessState = converter.LuaValueToGoAny(L, L.Get(index)).(*os.ProcessState)
	obj.ProcessState = ProcessState
	return 0
}

// lua_Cmd_Err_getter 获取 Cmd.Err 字段值
// Lua 用法: local value = obj.Err
func lua_Cmd_Err_getter(L *lua.LState, obj *exec.Cmd) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_Cmd_Err_setter 设置 Cmd.Err 字段值
// Lua 用法: obj.Err = value
func lua_Cmd_Err_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_Cmd_Cancel_getter 获取 Cmd.Cancel 字段值
// Lua 用法: local value = obj.Cancel
func lua_Cmd_Cancel_getter(L *lua.LState, obj *exec.Cmd) int {
	var Cancel = L.NewFunction(func(L *lua.LState) int {

		result1 := obj.Cancel()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(Cancel)
	return 1
}

// lua_Cmd_Cancel_setter 设置 Cmd.Cancel 字段值
// Lua 用法: obj.Cancel = value
func lua_Cmd_Cancel_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var Cancel func() error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Cancel = func() error {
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

// lua_Cmd_WaitDelay_getter 获取 Cmd.WaitDelay 字段值
// Lua 用法: local value = obj.WaitDelay
func lua_Cmd_WaitDelay_getter(L *lua.LState, obj *exec.Cmd) int {
	var WaitDelay = lua.LNumber(obj.WaitDelay)
	L.Push(WaitDelay)
	return 1
}

// lua_Cmd_WaitDelay_setter 设置 Cmd.WaitDelay 字段值
// Lua 用法: obj.WaitDelay = value
func lua_Cmd_WaitDelay_setter(L *lua.LState, obj *exec.Cmd, index int) int {
	var WaitDelay = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WaitDelay = WaitDelay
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

func lua_Cmd_StdinPipe(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.StdinPipe()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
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

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'StdoutPipe'")
	return 0
}

func lua_Cmd_StderrPipe(L *lua.LState) int {
	if obj := LuaValueToCmd(L, L.Get(1)); obj != nil {

		result1, result2 := obj.StderrPipe()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'StderrPipe'")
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

// registerCmd 注册 Cmd 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCmd(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("exec.Cmd")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCmd(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Cmd_String))
				return 1
			case "Run":
				L.Push(L.NewFunction(lua_Cmd_Run))
				return 1
			case "Start":
				L.Push(L.NewFunction(lua_Cmd_Start))
				return 1
			case "Wait":
				L.Push(L.NewFunction(lua_Cmd_Wait))
				return 1
			case "Output":
				L.Push(L.NewFunction(lua_Cmd_Output))
				return 1
			case "CombinedOutput":
				L.Push(L.NewFunction(lua_Cmd_CombinedOutput))
				return 1
			case "StdinPipe":
				L.Push(L.NewFunction(lua_Cmd_StdinPipe))
				return 1
			case "StdoutPipe":
				L.Push(L.NewFunction(lua_Cmd_StdoutPipe))
				return 1
			case "StderrPipe":
				L.Push(L.NewFunction(lua_Cmd_StderrPipe))
				return 1
			case "Environ":
				L.Push(L.NewFunction(lua_Cmd_Environ))
				return 1
			case "Path":
				return lua_Cmd_Path_getter(L, obj)
			case "Args":
				return lua_Cmd_Args_getter(L, obj)
			case "Env":
				return lua_Cmd_Env_getter(L, obj)
			case "Dir":
				return lua_Cmd_Dir_getter(L, obj)
			case "Stdin":
				return lua_Cmd_Stdin_getter(L, obj)
			case "Stdout":
				return lua_Cmd_Stdout_getter(L, obj)
			case "Stderr":
				return lua_Cmd_Stderr_getter(L, obj)
			case "ExtraFiles":
				return lua_Cmd_ExtraFiles_getter(L, obj)
			case "SysProcAttr":
				return lua_Cmd_SysProcAttr_getter(L, obj)
			case "Process":
				return lua_Cmd_Process_getter(L, obj)
			case "ProcessState":
				return lua_Cmd_ProcessState_getter(L, obj)
			case "Err":
				return lua_Cmd_Err_getter(L, obj)
			case "Cancel":
				return lua_Cmd_Cancel_getter(L, obj)
			case "WaitDelay":
				return lua_Cmd_WaitDelay_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCmd(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Path":
				return lua_Cmd_Path_setter(L, obj, 3)
			case "Args":
				return lua_Cmd_Args_setter(L, obj, 3)
			case "Env":
				return lua_Cmd_Env_setter(L, obj, 3)
			case "Dir":
				return lua_Cmd_Dir_setter(L, obj, 3)
			case "Stdin":
				return lua_Cmd_Stdin_setter(L, obj, 3)
			case "Stdout":
				return lua_Cmd_Stdout_setter(L, obj, 3)
			case "Stderr":
				return lua_Cmd_Stderr_setter(L, obj, 3)
			case "ExtraFiles":
				return lua_Cmd_ExtraFiles_setter(L, obj, 3)
			case "SysProcAttr":
				return lua_Cmd_SysProcAttr_setter(L, obj, 3)
			case "Process":
				return lua_Cmd_Process_setter(L, obj, 3)
			case "ProcessState":
				return lua_Cmd_ProcessState_setter(L, obj, 3)
			case "Err":
				return lua_Cmd_Err_setter(L, obj, 3)
			case "Cancel":
				return lua_Cmd_Cancel_setter(L, obj, 3)
			case "WaitDelay":
				return lua_Cmd_WaitDelay_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *exec.Cmd { return new(exec.Cmd) }
	convertFunc := CmdToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Cmd"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*exec.Error)
	if !ok {
		L.ArgError(1, "is not '*exec.Error'")
		return nil
	}
	return obj
}

// ErrorToLuaValue 将 Go *exec.Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorToLuaValue(L *lua.LState, obj *exec.Error) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "exec.Error")
}

// lua_Error_Name_getter 获取 Error.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Error_Name_getter(L *lua.LState, obj *exec.Error) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_Error_Name_setter 设置 Error.Name 字段值
// Lua 用法: obj.Name = value
func lua_Error_Name_setter(L *lua.LState, obj *exec.Error, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Error_Err_getter 获取 Error.Err 字段值
// Lua 用法: local value = obj.Err
func lua_Error_Err_getter(L *lua.LState, obj *exec.Error) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_Error_Err_setter 设置 Error.Err 字段值
// Lua 用法: obj.Err = value
func lua_Error_Err_setter(L *lua.LState, obj *exec.Error, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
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
	mt := L.NewTypeMetatable("exec.Error")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_Error_Error))
				return 1
			case "Unwrap":
				L.Push(L.NewFunction(lua_Error_Unwrap))
				return 1
			case "Name":
				return lua_Error_Name_getter(L, obj)
			case "Err":
				return lua_Error_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Error_Name_setter(L, obj, 3)
			case "Err":
				return lua_Error_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *exec.Error { return new(exec.Error) }
	convertFunc := ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Error"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*exec.ExitError)
	if !ok {
		L.ArgError(1, "is not '*exec.ExitError'")
		return nil
	}
	return obj
}

// ExitErrorToLuaValue 将 Go *exec.ExitError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ExitErrorToLuaValue(L *lua.LState, obj *exec.ExitError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "exec.ExitError")
}

// lua_ExitError_ProcessState_getter 获取 ExitError.ProcessState 字段值
// Lua 用法: local value = obj.ProcessState
func lua_ExitError_ProcessState_getter(L *lua.LState, obj *exec.ExitError) int {
	var ProcessState = converter.GoAnyToLuaValue(L, obj.ProcessState)
	L.Push(ProcessState)
	return 1
}

// lua_ExitError_ProcessState_setter 设置 ExitError.ProcessState 字段值
// Lua 用法: obj.ProcessState = value
func lua_ExitError_ProcessState_setter(L *lua.LState, obj *exec.ExitError, index int) int {
	var ProcessState = converter.LuaValueToGoAny(L, L.Get(index)).(*os.ProcessState)
	obj.ProcessState = ProcessState
	return 0
}

// lua_ExitError_Stderr_getter 获取 ExitError.Stderr 字段值
// Lua 用法: local value = obj.Stderr
func lua_ExitError_Stderr_getter(L *lua.LState, obj *exec.ExitError) int {
	var Stderr = lua.LString(obj.Stderr)
	L.Push(Stderr)
	return 1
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
	mt := L.NewTypeMetatable("exec.ExitError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToExitError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_ExitError_Error))
				return 1
			case "ProcessState":
				return lua_ExitError_ProcessState_getter(L, obj)
			case "Stderr":
				return lua_ExitError_Stderr_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToExitError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ProcessState":
				return lua_ExitError_ProcessState_setter(L, obj, 3)
			case "Stderr":
				return lua_ExitError_Stderr_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *exec.ExitError { return new(exec.ExitError) }
	convertFunc := ExitErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ExitError"))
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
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
func lua_ErrDot_getter(L *lua.LState) int {
	var ErrDot = converter.GoErrorToLuaValue(exec.ErrDot)
	L.Push(ErrDot)
	return 1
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
func lua_ErrNotFound_getter(L *lua.LState) int {
	var ErrNotFound = converter.GoErrorToLuaValue(exec.ErrNotFound)
	L.Push(ErrNotFound)
	return 1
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
func lua_ErrWaitDelay_getter(L *lua.LState) int {
	var ErrWaitDelay = converter.GoErrorToLuaValue(exec.ErrWaitDelay)
	L.Push(ErrWaitDelay)
	return 1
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
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			case "ErrDot":
				return lua_ErrDot_getter(L)
			case "ErrNotFound":
				return lua_ErrNotFound_getter(L)
			case "ErrWaitDelay":
				return lua_ErrWaitDelay_getter(L)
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
			case "ErrDot":
				return lua_ErrDot_setter(L, 3)
			case "ErrNotFound":
				return lua_ErrNotFound_setter(L, 3)
			case "ErrWaitDelay":
				return lua_ErrWaitDelay_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Command", L.NewFunction(lua_Command))
	tb.RawSetString("CommandContext", L.NewFunction(lua_CommandContext))
	tb.RawSetString("LookPath", L.NewFunction(lua_LookPath))

	// 注册所有类型
	registerCmd(L, tb)
	registerError(L, tb)
	registerExitError(L, tb)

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
