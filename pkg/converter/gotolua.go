package converter

import (
	"reflect"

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

func GoAnyToLuaValue(L *lua.LState, obj any) lua.LValue {
	return goAnyToLuaValue(L, obj)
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
		SetMetatable(L, ud, metatable)
		ud.Value = obj
		return ud
	}
}

func GoGenericToLuaValue[T any](L *lua.LState, obj T) lua.LValue {
	if isNil(obj) {
		return lua.LNil
	}
	metatable := GetTypeMetatable[T](L)
	if metatable == nil || metatable == lua.LNil {
		switch value := reflect.ValueOf(obj); value.Kind() {
		case reflect.Array, reflect.Slice:
			tb := L.NewTable()
			for i := 0; i < value.Len(); i++ {
				item := value.Index(i).Interface()
				tb.Append(goAnyToLuaValue(L, item))
			}
			return tb
		case reflect.Map:
			tb := L.NewTable()
			iter := value.MapRange()
			for iter.Next() {
				tb.RawSet(
					goAnyToLuaValue(L, iter.Key().Interface()),
					goAnyToLuaValue(L, iter.Value().Interface()),
				)
			}
			return tb
		}
		return luar.New(L, obj)
	} else {
		ud := L.NewUserData()
		SetMetatable(L, ud, metatable)
		ud.Value = obj
		return ud
	}
}

func goAnyToLuaValue(L *lua.LState, obj any) lua.LValue {
	ptr := getPointer(obj)
	if isNil(ptr) {
		return lua.LNil
	}
	lv, ok := obj.(lua.LValue)
	if ok {
		return lv
	}
	switch value := reflect.ValueOf(obj); value.Kind() {
	case reflect.Array, reflect.Slice:
		tb := L.NewTable()
		for i := 0; i < value.Len(); i++ {
			item := value.Index(i).Interface()
			tb.Append(goAnyToLuaValue(L, item))
		}
		return tb
	case reflect.Map:
		tb := L.NewTable()
		iter := value.MapRange()
		for iter.Next() {
			tb.RawSet(
				goAnyToLuaValue(L, iter.Key().Interface()),
				goAnyToLuaValue(L, iter.Value().Interface()),
			)
		}
		return tb
	}
	metatable := GetTypeMetatableWithReflect(L, reflect.TypeOf(ptr))
	if metatable == nil || metatable == lua.LNil {
		return luar.New(L, ptr)
	} else {
		ud := L.NewUserData()
		SetMetatable(L, ud, metatable)
		ud.Value = ptr
		return ud
	}
}

func isNil[T any](a T) bool {
	// 使用类型断言检查常见 nil 类型
	switch v := any(a).(type) {
	case interface{ IsNil() bool }:
		return v.IsNil()
	case nil:
		return true
	default:
		// 使用反射检查
		rv := reflect.ValueOf(a)
		switch rv.Kind() {
		case reflect.Ptr, reflect.Map, reflect.Slice,
			reflect.Chan, reflect.Func, reflect.Interface:
			return rv.IsNil()
		default:
			return false
		}
	}
}

func getPointer(ptr interface{}) interface{} {
	value := reflect.ValueOf(ptr)
	if value.Kind() == reflect.Struct {
		rv := reflect.ValueOf(ptr)
		elem := reflect.New(rv.Type()).Elem()
		elem.Set(rv)
		return elem.Addr().Interface()
	} else {
		return ptr
	}
}
