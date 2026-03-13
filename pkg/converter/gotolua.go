package converter

import (
	lua "github.com/yuin/gopher-lua"
	luar "layeh.com/gopher-luar"
)

func GoErrorToLuaValue(err error) lua.LValue {
	if err == nil {
		return lua.LNil
	} else {
		return lua.LString(err.Error())
	}
}

func GoMapToLuaValue[T any](L *lua.LState, v T) lua.LValue {
	return luar.New(L, v)
}

func GoAnyToLuaValue(L *lua.LState, obj any) lua.LValue {
	return luar.New(L, obj)
}

func GoAnyToLuaValueWithMetatable(L *lua.LState, obj any, metatableName string) lua.LValue {
	if obj == nil {
		return lua.LNil
	}
	metatable := L.GetTypeMetatable(metatableName)
	if metatable == nil || metatable == lua.LNil {
		return luar.New(L, obj)
	} else {
		ud := L.NewUserData()
		ud.Metatable = metatable
		ud.Value = obj
		return ud
	}
}
