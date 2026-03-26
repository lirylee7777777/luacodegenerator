package converter

import (
	"luacodegenerator/pkg/utils"
	"reflect"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

var metatableMapKey = "converter.metatable"
var metatableMapCreator = func(*lua.LState) *sync.Map { return &sync.Map{} }

// 使用 reflect.Type 作为缓存键
func getTypeName[T any](mp *sync.Map) string {
	var zero T
	rt := reflect.TypeOf(zero)

	// 处理接口类型（rt 为 nil）
	if rt == nil {
		// 获取接口类型的字符串表示
		rt = reflect.TypeOf((*T)(nil)).Elem()
	}

	// 尝试从缓存获取
	if cached, ok := mp.Load(rt); ok {
		return cached.(string)
	}

	// 缓存未命中，创建并缓存
	typeName := rt.String()
	mp.Store(rt, typeName)
	return typeName
}

func getTypeNameWithReflect(mp *sync.Map, rt reflect.Type) string {
	// 处理 nil 类型
	if rt == nil {
		return ""
	}

	// 尝试从缓存获取
	if cached, ok := mp.Load(rt); ok {
		if str, ok := cached.(string); ok {
			return str
		}
	}

	// 缓存未命中，创建并缓存
	typeName := rt.String()
	mp.Store(rt, typeName)
	return typeName
}

func SetMetatable(L *lua.LState, ud *lua.LUserData, mt lua.LValue) {
	ud.Metatable = mt
}

// 为泛型类型注册元表
func RegisterTypeMetatable[T any](L *lua.LState) *lua.LTable {
	tr := utils.GetRegistryValue(L, metatableMapKey, metatableMapCreator)
	name := getTypeName[T](tr)
	return L.NewTypeMetatable(name)
}

// 通过泛型类型获取元表名
func GetTypeMetatable[T any](L *lua.LState) lua.LValue {
	tr := utils.GetRegistryValue(L, metatableMapKey, metatableMapCreator)
	name := getTypeName[T](tr)
	return L.GetTypeMetatable(name)
}

// 通过泛型类型获取元表名
func GetTypeMetatableWithReflect(L *lua.LState, rt reflect.Type) lua.LValue {
	tr := utils.GetRegistryValue(L, metatableMapKey, metatableMapCreator)
	name := getTypeNameWithReflect(tr, rt)
	if len(name) > 0 {
		return L.GetTypeMetatable(name)
	}
	return lua.LNil
}

type LvToGv[T any] func(*lua.LState, lua.LValue) T
type TypeGetter[T any] map[string]func(*lua.LState, T) lua.LValue

func CreateTypeMetatableIndex[T any](getter TypeGetter[T], lvToGv LvToGv[T]) lua.LGFunction {
	return func(L *lua.LState) int {
		key := L.CheckString(2)
		if fn, ok := getter[key]; ok {
			ud := L.CheckUserData(1)
			obj := lvToGv(L, ud)
			lv := fn(L, obj)
			L.Push(lv)
			return 1
		}
		L.ArgError(2, "'"+key+"' does not exist.")
		return 0
	}
}

type TypeSetter[T any] map[string]func(*lua.LState, T, int) int

func CreateTypeMetatableNewIndex[T any](setter TypeSetter[T], lvToGv LvToGv[T]) lua.LGFunction {
	return func(L *lua.LState) int {
		key := L.CheckString(2)
		if fn, ok := setter[key]; ok {
			ud := L.CheckUserData(1)
			obj := lvToGv(L, ud)
			return fn(L, obj, 3)
		}
		L.ArgError(2, "'"+key+"' does not exist.")
		return 0
	}
}

type Getter map[string]func(*lua.LState) lua.LValue

func CreatePackageMetatableIndex(getter Getter) lua.LGFunction {
	return func(L *lua.LState) int {
		key := L.CheckString(2)
		if fn, ok := getter[key]; ok {
			lv := fn(L)
			L.Push(lv)
			return 1
		}
		L.ArgError(2, "'"+key+"' does not exist.")
		return 0
	}
}

type Setter map[string]func(*lua.LState, int) int

func CreatePackageMetatableNewIndex(setter Setter) lua.LGFunction {
	return func(L *lua.LState) int {
		key := L.CheckString(2)
		if fn, ok := setter[key]; ok {
			return fn(L, 3)
		}
		L.ArgError(2, "'"+key+"' does not exist.")
		return 0
	}
}
