package main

import (
	"fmt"
	"luacodegenerator/lua_bindings/io/lua_io"
	"luacodegenerator/lua_bindings/lua_fmt"
	"luacodegenerator/lua_bindings/lua_regexp"
	"luacodegenerator/lua_bindings/lua_strings"
	"luacodegenerator/lua_bindings/lua_time"
	"luacodegenerator/lua_bindings/os/lua_os"
	"luacodegenerator/lua_bindings/path/lua_filepath"

	lua "github.com/yuin/gopher-lua"
)

func main() {

	luaFile := "./logAnalyzer.lua"

	l := lua.NewState()
	l.OpenLibs()
	lua_os.LuaPackageName = "go_os"
	lua_os.Preload(l)
	lua_io.LuaPackageName = "go_io"
	lua_io.Preload(l)
	lua_filepath.Preload(l)
	lua_strings.Preload(l)
	lua_fmt.Preload(l)
	lua_time.Preload(l)
	lua_regexp.Preload(l)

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
