package converter

import (
	"encoding/json"

	lua "github.com/yuin/gopher-lua"
)

type FuncCreator[T any] func() T
type FuncGoValueToLuaValue[T any] func(L *lua.LState, goValue T) lua.LValue

func GoTypeCreator[T any](L *lua.LState, creator FuncCreator[T], convert FuncGoValueToLuaValue[T]) int {
	if L.GetTop() >= 1 {
		lv := L.Get(1)
		switch lv.Type() {
		case lua.LTTable:
			value := creator()
			if err := LuaTableToGoAny(lv.(*lua.LTable), value); err == nil {
				L.Push(convert(L, value))
			} else {
				L.RaiseError("tb to go error: %s\n", err.Error())
				L.Push(nil)
			}
			return 1
		case lua.LTString:
			value := creator()
			if err := json.Unmarshal([]byte(lv.String()), value); err == nil {
				L.Push(convert(L, value))
			} else {
				L.RaiseError("json to go error: %s\n", err.Error())
				L.Push(nil)
			}
			return 1
		case lua.LTUserData:
			if value, ok := lv.(*lua.LUserData).Value.(T); ok {
				L.Push(convert(L, value))
			} else {
				L.RaiseError("ud to go error.\n")
				L.Push(nil)
			}
			return 1
		}
	}
	L.Push(convert(L, creator()))
	return 1
}
