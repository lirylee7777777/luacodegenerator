package main

import (
	"fmt"
	"path/filepath"

	"luacodegenerator/lua_bindings/lua_flag"
	"luacodegenerator/lua_bindings/lua_fmt"
	"luacodegenerator/lua_bindings/lua_json"

	"luacodegenerator/lua_bindings/lua_os"
	"luacodegenerator/lua_bindings/lua_regexp"
	"luacodegenerator/lua_bindings/lua_strings"
	"luacodegenerator/pkg/lua_generator"
	"luacodegenerator/pkg/lua_parser"

	lua "github.com/yuin/gopher-lua"
)

func main() {

	luaFile := "./lua/main.lua"

	l := lua.NewState()
	l.OpenLibs()

	lua_flag.Preload(l)
	lua_fmt.Preload(l)
	lua_os.LuaPackageName = "go_os" // 换个名字防止和lua原生的os冲突
	lua_os.Preload(l)
	lua_json.Preload(l)
	lua_strings.Preload(l)
	lua_regexp.Preload(l)
	lua_parser.Preload(l)
	lua_generator.Preload(l)

	fn, err := l.LoadFile(luaFile)
	if err != nil {
		fmt.Printf("load file error: %v\n", err)
		return
	}
	l.Push(fn)

	tb := l.NewTable()
	tb.RawSetString("LuaDir", lua.LString(filepath.Dir(luaFile)))
	tb.RawSetString("LuaFile", lua.LString(filepath.Base(luaFile)))
	l.Push(tb)

	err = l.PCall(l.GetTop()-1, 0, nil)
	if err != nil {
		fmt.Printf("call error: %v\n", err)
		return
	}
}
