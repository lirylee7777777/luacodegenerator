package main

import (
	"fmt"
	"luacodegenerator/lua_bindings/lua_fmt"
	"luacodegenerator/lua_bindings/lua_http"
	"luacodegenerator/lua_bindings/lua_time"
	"luacodegenerator/lua_bindings/lua_url"

	lua "github.com/yuin/gopher-lua"
)

func main() {

	luaFile := "./httpServer.lua"

	l := lua.NewState()
	l.OpenLibs()
	lua_http.Preload(l)
	lua_fmt.Preload(l)
	lua_time.Preload(l)
	lua_url.Preload(l)

	fn, err := l.LoadFile(luaFile)
	if err != nil {
		fmt.Printf("load file error: %v\n", err)
		return
	}
	l.Push(fn)

	err = l.PCall(l.GetTop()-1, 0, nil)
	if err != nil {
		fmt.Printf("call error: %v\n", err)
		return
	}

}
