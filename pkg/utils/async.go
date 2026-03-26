package utils

import (
	"runtime"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

var lStatePoolKey = "utils.lstatepool"
var lStatePoolCreator = NewLStatePool

// 异步执行lua方法
func AsyncRunSingle(L *lua.LState, fn *lua.LFunction, args ...lua.LValue) {
	go runSingle(L, fn, args...)
}

func runSingle(L *lua.LState, fn *lua.LFunction, args ...lua.LValue) {
	pool := GetRegistryValue(L, lStatePoolKey, lStatePoolCreator)
	thread := pool.Get()
	defer pool.Put(thread)
	proto := thread.NewFunctionFromProto(fn.Proto)
	err := thread.CallByParam(lua.P{Fn: proto, NRet: 0, Protect: true}, args...)
	if err != nil {
		thread.RaiseError("CallByParam Err: %s\n", err.Error())
	}
	thread.SetTop(0)
}

// 多线程执行lua方法
func AsyncRunMultiple(L *lua.LState, fn *lua.LFunction, args *lua.LTable) lua.LChannel {
	len := args.Len()
	count := min(runtime.NumCPU(), len)
	input := make(lua.LChannel, count)
	output := make(lua.LChannel, count)

	wg := &sync.WaitGroup{}
	wg.Add(count)

	for i := 0; i < count; i++ {
		go runMultiple(L, fn, wg, input, output)
	}

	go runWait(args, wg, input, output)

	return output
}

func runMultiple(L *lua.LState, fn *lua.LFunction, wg *sync.WaitGroup, input lua.LChannel, output lua.LChannel) {
	pool := GetRegistryValue(L, lStatePoolKey, lStatePoolCreator)
	thread := pool.Get()
	defer wg.Done()
	defer pool.Put(thread)
	proto := thread.NewFunctionFromProto(fn.Proto)
	for {
		arg, ok := <-input
		if !ok {
			break
		}
		thread.SetTop(0)
		thread.Push(proto)
		thread.Push(arg)
		err := thread.PCall(2, 1, nil)
		if err != nil {
			thread.RaiseError("PCall Err: %s\n", err.Error())
		} else {
			output <- thread.Get(-1)
			thread.Pop(1)
		}
	}
}

func runWait(args *lua.LTable, wg *sync.WaitGroup, input lua.LChannel, output lua.LChannel) {
	for i, len := 1, args.MaxN(); i <= len; i++ {
		input <- args.RawGetInt(i)
	}
	close(input)
	wg.Wait()
	close(output)
}
