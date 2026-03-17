package converter

import (
	"errors"

	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
)

func LuaValueToGoError(L *lua.LState, lv lua.LValue) error {
	if lv == lua.LNil {
		return nil
	}
	return errors.New(lua.LVAsString(lv))
}

func LuaValueToGoMap[T any](L *lua.LState, lv lua.LValue, gv T) (T, error) {
	if lv == lua.LNil || lv.Type() != lua.LTTable {
		return gv, errors.New("does not table")
	}
	err := gluamapper.Map(lv.(*lua.LTable), gv)
	return gv, err
}

func LuaValueToGoAny(L *lua.LState, lv lua.LValue) interface{} {
	switch lv.Type() {
	case lua.LTNil:
		return nil
	case lua.LTBool:
		return lua.LVAsBool(lv)
	case lua.LTNumber:
		return lv.(lua.LNumber)
	case lua.LTString:
		return lv.String()
	case lua.LTFunction:
		return lv.(*lua.LFunction)
	case lua.LTUserData:
		return lv.(*lua.LUserData).Value
	case lua.LTThread:
		return lv.(*lua.LState)
	case lua.LTTable:
		tb := lv.(*lua.LTable)
		maxn := tb.MaxN()
		if maxn == 0 { // table
			return LuaTableToGoMap(L, tb)
		} else { // array
			return LuaTableToGoArray(L, tb)
		}
	case lua.LTChannel:
		return lv.(lua.LChannel)
	}
	return nil
}

func LuaTableToGoAny(tb *lua.LTable, obj any) error {
	return gluamapper.Map(tb, obj)
}

func LuaTableToGoArray(L *lua.LState, tb *lua.LTable) []any {
	var array []any
	for i, l := 1, tb.MaxN(); i <= l; i++ {
		array = append(array, LuaValueToGoAny(L, tb.RawGetInt(i)))
	}
	return array
}

func LuaTableToGoMap(L *lua.LState, tb *lua.LTable) map[any]any {
	var mp map[any]any
	tb.ForEach(func(l1, l2 lua.LValue) {
		mp[LuaValueToGoAny(L, l1)] = LuaValueToGoAny(L, l2)
	})
	return mp
}

func LuaValueTo[T any](L *lua.LState, lv lua.LValue) (T, bool) {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		var zero T
		return zero, false
	}
	obj, ok := ud.Value.(T)
	if !ok {
		L.ArgError(1, "is not 'net.Addr'")
		var zero T
		return zero, false
	}
	return obj, true
}
