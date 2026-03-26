package converter

import (
	"luacodegenerator/pkg/utils"

	lua "github.com/yuin/gopher-lua"
)

// 异步回调函数前缀
// 含有这个闭包值回调函数，将交由vm池执行
var AsyncValue = "Async"

var lStatePoolKey = "converter.lstatepool"
var lStatePoolCreator = utils.NewLStatePool

// 判断闭包中是否有名为"Async"的上值
func IsAsyncFunction(fn *lua.LFunction) bool {
	if fn.IsG {
		return false
	}
	for _, v := range fn.Proto.DbgUpvalues {
		if v == AsyncValue {
			return true
		}
	}
	return false
}

// 创建lua函数，并拷贝闭包值
func NewFunction(L *lua.LState, fn *lua.LFunction) *lua.LFunction {
	threadFn := L.NewFunctionFromProto(fn.Proto)
	for i, v := range fn.Upvalues {
		value := v.Value()
		threadFn.Upvalues[i] = &lua.Upvalue{}
		threadFn.Upvalues[i].Close()
		switch t := value.(type) {
		case *lua.LFunction:
			threadFn.Upvalues[i].SetValue(NewFunction(L, t))
		default:
			threadFn.Upvalues[i].SetValue(value)
		}
	}
	return threadFn
}

func GetLState(L *lua.LState) *lua.LState {
	pool := utils.GetRegistryValue(L, lStatePoolKey, lStatePoolCreator)
	return pool.Get()
}

func PutLState(L *lua.LState, thread *lua.LState) {
	thread.SetTop(0)
	pool := utils.GetRegistryValue(L, lStatePoolKey, lStatePoolCreator)
	pool.Put(thread)
}
