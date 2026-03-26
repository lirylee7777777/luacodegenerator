package utils

import (
	"sync"

	lua "github.com/yuin/gopher-lua"
)

type RegistryValueCreator[T any] func(*lua.LState) T

var registryMutex sync.Mutex

func SetRegistryValue[T any](L *lua.LState, key string, value T) T {
	ud := L.NewUserData()
	ud.Value = value
	L.SetField(L.Get(lua.RegistryIndex), key, ud)
	return value
}

func GetRegistryValue[T any](L *lua.LState, key string, creator RegistryValueCreator[T]) T {
	registryMutex.Lock()
	defer registryMutex.Unlock()
	lv := L.GetField(L.Get(lua.RegistryIndex), key)
	if lv.Type() == lua.LTUserData {
		ud, _ := lv.(*lua.LUserData)
		if value, ok := ud.Value.(T); ok {
			return value
		}
	}
	return SetRegistryValue(L, key, creator(L))
}
