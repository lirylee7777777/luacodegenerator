package main

import (
	"fmt"
	"path/filepath"

	"luacodegenerator/lua_bindings/encoding/lua_json"
	"luacodegenerator/lua_bindings/go/lua_ast"
	"luacodegenerator/lua_bindings/go/lua_importer"
	"luacodegenerator/lua_bindings/go/lua_parser"
	"luacodegenerator/lua_bindings/go/lua_token"
	"luacodegenerator/lua_bindings/go/lua_types"
	"luacodegenerator/lua_bindings/io/lua_fs"
	"luacodegenerator/lua_bindings/lua_bytes"
	"luacodegenerator/lua_bindings/lua_embed"
	"luacodegenerator/lua_bindings/lua_flag"
	"luacodegenerator/lua_bindings/lua_fmt"
	"luacodegenerator/lua_bindings/lua_regexp"
	"luacodegenerator/lua_bindings/lua_strings"
	"luacodegenerator/lua_bindings/lua_time"
	"luacodegenerator/lua_bindings/os/lua_os"
	"luacodegenerator/lua_bindings/path/lua_filepath"
	"luacodegenerator/lua_bindings/text/lua_template"
	my_lua_generator "luacodegenerator/pkg/lua_generator"
	my_lua_parser "luacodegenerator/pkg/lua_parser"
	my_lua_utils "luacodegenerator/pkg/lua_utils"
	"luacodegenerator/pkg/templates"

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
	lua_types.Preload(l)
	lua_parser.Preload(l)
	lua_token.Preload(l)
	lua_importer.Preload(l)
	lua_ast.Preload(l)
	lua_template.Preload(l)
	lua_embed.Preload(l)
	lua_fs.Preload(l)
	lua_bytes.Preload(l)
	lua_filepath.Preload(l)
	lua_time.Preload(l)

	my_lua_utils.LuaPackageName = "myUtils"
	my_lua_utils.Preload(l)
	my_lua_parser.LuaPackageName = "myParser"
	my_lua_parser.Preload(l)
	my_lua_generator.LuaPackageName = "myGenerator"
	my_lua_generator.Preload(l)

	fn, err := l.LoadFile(luaFile)
	if err != nil {
		fmt.Printf("load file error: %v\n", err)
		return
	}
	l.Push(fn)
	tb := l.NewTable()
	tb.RawSetString("LuaDir", lua.LString(filepath.Dir(luaFile)))
	tb.RawSetString("LuaFile", lua.LString(filepath.Base(luaFile)))
	tb.RawSetString("GetTemplateFS", l.NewFunction(func(l *lua.LState) int {
		l.Push(lua_embed.FSToLuaValue(l, &templates.TemplateFS))
		return 1
	}))
	l.Push(tb)

	err = l.PCall(l.GetTop()-1, 0, nil)
	if err != nil {
		fmt.Printf("call error: %v\n", err)
		return
	}
}
