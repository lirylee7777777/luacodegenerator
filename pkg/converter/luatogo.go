package converter

import (
	"errors"
	"reflect"

	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
)

func LuaValueToGoError(L *lua.LState, lv lua.LValue) error {
	if lv == lua.LNil {
		return nil
	}
	return errors.New(lua.LVAsString(lv))
}

func LuaValueToGoAny(L *lua.LState, lv lua.LValue) any {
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
		fn := lv.(*lua.LFunction)
		return luaFuncToGoFunc(L, fn)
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

func luaFuncToGoFunc(L *lua.LState, fn *lua.LFunction) func(args ...any) any {
	return func(args ...any) any {
		initial_top := L.GetTop()
		luaArgs := []lua.LValue{}
		for _, v := range args {
			luaArgs = append(luaArgs, GoAnyToLuaValue(L, v))
		}
		err := L.CallByParam(lua.P{Fn: fn, NRet: lua.MultRet, Protect: true}, luaArgs...)
		if err != nil {
			L.RaiseError("CallByParam Err %s", err.Error())
		}
		resultsLen := L.GetTop() - initial_top
		switch resultsLen {
		case 0:
			return nil
		case 1:
			gv := LuaValueToGoAny(L, L.Get(-1))
			L.Pop(1)
			return gv
		default:
			results := []any{}
			for i := 0; i < resultsLen; i++ {
				results = append(results, LuaValueToGoAny(L, L.Get(-(resultsLen-i))))
			}
			L.Pop(resultsLen)
			return results
		}
	}
}

func LuaTableToGoAny(tb *lua.LTable, obj any) error {
	return gluamapper.Map(tb, obj)
}

func LuaTableToGoArray(L *lua.LState, tb *lua.LTable) any {
	var array []any = make([]any, 0)
	for i, l := 1, tb.MaxN(); i <= l; i++ {
		array = append(array, LuaValueToGoAny(L, tb.RawGetInt(i)))
	}
	return array
}

func LuaTableToGoMap(L *lua.LState, tb *lua.LTable) any {
	var mp map[string]any = make(map[string]any)
	tb.ForEach(func(l1, l2 lua.LValue) {
		mp[l1.String()] = LuaValueToGoAny(L, l2)
	})
	return mp
}

func LuaValueToGoGeneric[T any](L *lua.LState, lv lua.LValue) T {
	value := LuaValueToGoAny(L, lv)
	if v, ok := value.(T); ok {
		return v
	}

	// 使用反射进行类型转换
	var result T
	v := reflect.ValueOf(value)
	r := reflect.ValueOf(&result).Elem()

	// 检查类型是否可赋值
	if v.Type().AssignableTo(r.Type()) {
		r.Set(v)
		return result
	}

	// 尝试类型转换（对于兼容类型）
	if v.Type().ConvertibleTo(r.Type()) {
		r.Set(v.Convert(r.Type()))
		return result
	}

	L.RaiseError("LuaValueToGoGeneric fail: '%s' is not '%s'", lv.Type().String(), v.Type().String())
	return result
}
