package utils

import (
	"fmt"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

type LStatePool struct {
	lState *lua.LState
	pool   sync.Pool
}

func NewLStatePool(L *lua.LState) *LStatePool {
	p := &LStatePool{lState: L}
	p.pool.New = func() any {
		l := lua.NewState()
		preload := L.GetField(L.GetField(L.Get(lua.EnvironIndex), "package"), "preload")
		if tb, ok := preload.(*lua.LTable); ok {
			tb.ForEach(func(key, value lua.LValue) {
				if key.Type() == lua.LTString && value.Type() == lua.LTFunction {
					fn := value.(*lua.LFunction)
					if fn.IsG && L.GetGlobal(key.String()) != lua.LNil {
						l.PreloadModule(key.String(), fn.GFunction)
						l.DoString(fmt.Sprintf("require(\"%s\")", key.String()))
					}
				}
			})
		}
		return l
	}
	return p
}

func (slf *LStatePool) Get() *lua.LState {
	return slf.pool.Get().(*lua.LState)
}

func (slf *LStatePool) Put(L *lua.LState) {
	slf.pool.Put(L)
}
