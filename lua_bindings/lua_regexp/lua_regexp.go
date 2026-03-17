package lua_regexp

import (
	"io"
	"luacodegenerator/pkg/converter"
	"regexp"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "regexp"

// ============================================================
//
// # Regexp - Lua 类型绑定
//
// ============================================================

// Go 类型: *regexp.Regexp
// Lua 类型: Regexp
// Metatable 名称: regexp.Regexp
// LuaValueToRegexp 将 Lua 值转换为 Go *regexp.Regexp 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *regexp.Regexp: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRegexp(L *lua.LState, lv lua.LValue) *regexp.Regexp {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*regexp.Regexp)
	if !ok {
		L.ArgError(1, "is not '*regexp.Regexp'")
		return nil
	}
	return obj
}

// RegexpToLuaValue 将 Go *regexp.Regexp 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RegexpToLuaValue(L *lua.LState, obj *regexp.Regexp) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "regexp.Regexp")
}

func lua_Regexp_String(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Regexp_Copy(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1 := obj.Copy()

		var lresult1 = RegexpToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Copy'")
	return 0
}

func lua_Regexp_Longest(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		obj.Longest()

		return 0
	}
	L.ArgError(1, "does not 'Longest'")
	return 0
}

func lua_Regexp_NumSubexp(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1 := obj.NumSubexp()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NumSubexp'")
	return 0
}

func lua_Regexp_SubexpNames(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1 := obj.SubexpNames()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SubexpNames'")
	return 0
}

func lua_Regexp_SubexpIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.SubexpIndex(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SubexpIndex'")
	return 0
}

func lua_Regexp_LiteralPrefix(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1, result2 := obj.LiteralPrefix()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LiteralPrefix'")
	return 0
}

func lua_Regexp_MatchReader(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.RuneReader)

		result1 := obj.MatchReader(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MatchReader'")
	return 0
}

func lua_Regexp_MatchString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.MatchString(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MatchString'")
	return 0
}

func lua_Regexp_Match(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.Match(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Match'")
	return 0
}

func lua_Regexp_ReplaceAllString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.ReplaceAllString(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAllString'")
	return 0
}

func lua_Regexp_ReplaceAllLiteralString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.ReplaceAllLiteralString(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAllLiteralString'")
	return 0
}

func lua_Regexp_ReplaceAllStringFunc(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 func(string) string
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 string) string {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LString(a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (string)(lua.LVAsString(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1 := obj.ReplaceAllStringFunc(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAllStringFunc'")
	return 0
}

func lua_Regexp_ReplaceAll(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1 := obj.ReplaceAll(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAll'")
	return 0
}

func lua_Regexp_ReplaceAllLiteral(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1 := obj.ReplaceAllLiteral(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAllLiteral'")
	return 0
}

func lua_Regexp_ReplaceAllFunc(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 func([]byte) []byte
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 []byte) []byte {
				luaArgs := []lua.LValue{}
				if len(a1) > 0 {
					for _, gv := range a1 {
						var a1item = converter.GoAnyToLuaValue(L, gv)
						luaArgs = append(luaArgs, a1item)
					}
				}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = ([]byte)(lua.LVAsString(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1 := obj.ReplaceAllFunc(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ReplaceAllFunc'")
	return 0
}

func lua_Regexp_Find(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.Find(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Find'")
	return 0
}

func lua_Regexp_FindIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindIndex'")
	return 0
}

func lua_Regexp_FindString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindString(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindString'")
	return 0
}

func lua_Regexp_FindStringIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindStringIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindStringIndex'")
	return 0
}

func lua_Regexp_FindReaderIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.RuneReader)

		result1 := obj.FindReaderIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindReaderIndex'")
	return 0
}

func lua_Regexp_FindSubmatch(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindSubmatch(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindSubmatch'")
	return 0
}

func lua_Regexp_Expand(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))
		var arg3 = ([]byte)(lua.LVAsString(L.Get(4)))
		var arg4 = []int{}
		if tb, ok := (L.Get(5)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg4 = append(arg4, gv)
			}
		}

		result1 := obj.Expand(arg1, arg2, arg3, arg4)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Expand'")
	return 0
}

func lua_Regexp_ExpandString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))
		var arg4 = []int{}
		if tb, ok := (L.Get(5)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
				arg4 = append(arg4, gv)
			}
		}

		result1 := obj.ExpandString(arg1, arg2, arg3, arg4)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ExpandString'")
	return 0
}

func lua_Regexp_FindSubmatchIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindSubmatchIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindSubmatchIndex'")
	return 0
}

func lua_Regexp_FindStringSubmatch(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindStringSubmatch(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindStringSubmatch'")
	return 0
}

func lua_Regexp_FindStringSubmatchIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FindStringSubmatchIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindStringSubmatchIndex'")
	return 0
}

func lua_Regexp_FindReaderSubmatchIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.RuneReader)

		result1 := obj.FindReaderSubmatchIndex(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LNumber(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindReaderSubmatchIndex'")
	return 0
}

func lua_Regexp_FindAll(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAll(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAll'")
	return 0
}

func lua_Regexp_FindAllIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllIndex(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LNumber(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllIndex'")
	return 0
}

func lua_Regexp_FindAllString(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllString(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllString'")
	return 0
}

func lua_Regexp_FindAllStringIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllStringIndex(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LNumber(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllStringIndex'")
	return 0
}

func lua_Regexp_FindAllSubmatch(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllSubmatch(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LString(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllSubmatch'")
	return 0
}

func lua_Regexp_FindAllSubmatchIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllSubmatchIndex(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LNumber(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllSubmatchIndex'")
	return 0
}

func lua_Regexp_FindAllStringSubmatch(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllStringSubmatch(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LString(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllStringSubmatch'")
	return 0
}

func lua_Regexp_FindAllStringSubmatchIndex(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.FindAllStringSubmatchIndex(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = lua.LNumber(gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindAllStringSubmatchIndex'")
	return 0
}

func lua_Regexp_Split(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.Split(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Split'")
	return 0
}

func lua_Regexp_AppendText(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.AppendText(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AppendText'")
	return 0
}

func lua_Regexp_MarshalText(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalText()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalText'")
	return 0
}

func lua_Regexp_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToRegexp(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

// registerRegexp 注册 Regexp 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRegexp(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("regexp.Regexp")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRegexp(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Regexp_String))
				return 1
			case "Copy":
				L.Push(L.NewFunction(lua_Regexp_Copy))
				return 1
			case "Longest":
				L.Push(L.NewFunction(lua_Regexp_Longest))
				return 1
			case "NumSubexp":
				L.Push(L.NewFunction(lua_Regexp_NumSubexp))
				return 1
			case "SubexpNames":
				L.Push(L.NewFunction(lua_Regexp_SubexpNames))
				return 1
			case "SubexpIndex":
				L.Push(L.NewFunction(lua_Regexp_SubexpIndex))
				return 1
			case "LiteralPrefix":
				L.Push(L.NewFunction(lua_Regexp_LiteralPrefix))
				return 1
			case "MatchReader":
				L.Push(L.NewFunction(lua_Regexp_MatchReader))
				return 1
			case "MatchString":
				L.Push(L.NewFunction(lua_Regexp_MatchString))
				return 1
			case "Match":
				L.Push(L.NewFunction(lua_Regexp_Match))
				return 1
			case "ReplaceAllString":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAllString))
				return 1
			case "ReplaceAllLiteralString":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAllLiteralString))
				return 1
			case "ReplaceAllStringFunc":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAllStringFunc))
				return 1
			case "ReplaceAll":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAll))
				return 1
			case "ReplaceAllLiteral":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAllLiteral))
				return 1
			case "ReplaceAllFunc":
				L.Push(L.NewFunction(lua_Regexp_ReplaceAllFunc))
				return 1
			case "Find":
				L.Push(L.NewFunction(lua_Regexp_Find))
				return 1
			case "FindIndex":
				L.Push(L.NewFunction(lua_Regexp_FindIndex))
				return 1
			case "FindString":
				L.Push(L.NewFunction(lua_Regexp_FindString))
				return 1
			case "FindStringIndex":
				L.Push(L.NewFunction(lua_Regexp_FindStringIndex))
				return 1
			case "FindReaderIndex":
				L.Push(L.NewFunction(lua_Regexp_FindReaderIndex))
				return 1
			case "FindSubmatch":
				L.Push(L.NewFunction(lua_Regexp_FindSubmatch))
				return 1
			case "Expand":
				L.Push(L.NewFunction(lua_Regexp_Expand))
				return 1
			case "ExpandString":
				L.Push(L.NewFunction(lua_Regexp_ExpandString))
				return 1
			case "FindSubmatchIndex":
				L.Push(L.NewFunction(lua_Regexp_FindSubmatchIndex))
				return 1
			case "FindStringSubmatch":
				L.Push(L.NewFunction(lua_Regexp_FindStringSubmatch))
				return 1
			case "FindStringSubmatchIndex":
				L.Push(L.NewFunction(lua_Regexp_FindStringSubmatchIndex))
				return 1
			case "FindReaderSubmatchIndex":
				L.Push(L.NewFunction(lua_Regexp_FindReaderSubmatchIndex))
				return 1
			case "FindAll":
				L.Push(L.NewFunction(lua_Regexp_FindAll))
				return 1
			case "FindAllIndex":
				L.Push(L.NewFunction(lua_Regexp_FindAllIndex))
				return 1
			case "FindAllString":
				L.Push(L.NewFunction(lua_Regexp_FindAllString))
				return 1
			case "FindAllStringIndex":
				L.Push(L.NewFunction(lua_Regexp_FindAllStringIndex))
				return 1
			case "FindAllSubmatch":
				L.Push(L.NewFunction(lua_Regexp_FindAllSubmatch))
				return 1
			case "FindAllSubmatchIndex":
				L.Push(L.NewFunction(lua_Regexp_FindAllSubmatchIndex))
				return 1
			case "FindAllStringSubmatch":
				L.Push(L.NewFunction(lua_Regexp_FindAllStringSubmatch))
				return 1
			case "FindAllStringSubmatchIndex":
				L.Push(L.NewFunction(lua_Regexp_FindAllStringSubmatchIndex))
				return 1
			case "Split":
				L.Push(L.NewFunction(lua_Regexp_Split))
				return 1
			case "AppendText":
				L.Push(L.NewFunction(lua_Regexp_AppendText))
				return 1
			case "MarshalText":
				L.Push(L.NewFunction(lua_Regexp_MarshalText))
				return 1
			case "UnmarshalText":
				L.Push(L.NewFunction(lua_Regexp_UnmarshalText))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRegexp(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *regexp.Regexp { return new(regexp.Regexp) }
	convertFunc := RegexpToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Regexp"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Regexp", tb)
}

func lua_Compile(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := regexp.Compile(arg1)

	var lresult1 = RegexpToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_CompilePOSIX(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := regexp.CompilePOSIX(arg1)

	var lresult1 = RegexpToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Match(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2 := regexp.Match(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_MatchReader(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(io.RuneReader)

	result1, result2 := regexp.MatchReader(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_MatchString(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := regexp.MatchString(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_MustCompile(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := regexp.MustCompile(arg1)

	var lresult1 = RegexpToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_MustCompilePOSIX(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := regexp.MustCompilePOSIX(arg1)

	var lresult1 = RegexpToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteMeta(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := regexp.QuoteMeta(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("regexp") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Compile", L.NewFunction(lua_Compile))
	tb.RawSetString("CompilePOSIX", L.NewFunction(lua_CompilePOSIX))
	tb.RawSetString("Match", L.NewFunction(lua_Match))
	tb.RawSetString("MatchReader", L.NewFunction(lua_MatchReader))
	tb.RawSetString("MatchString", L.NewFunction(lua_MatchString))
	tb.RawSetString("MustCompile", L.NewFunction(lua_MustCompile))
	tb.RawSetString("MustCompilePOSIX", L.NewFunction(lua_MustCompilePOSIX))
	tb.RawSetString("QuoteMeta", L.NewFunction(lua_QuoteMeta))

	// 注册所有类型
	registerRegexp(L, tb)

	return 1
}

// Preload 注册模块到 Lua 的 package.preload 表
// 使用方式:
//
//	L := lua.NewState()
//	defer L.Close()
//	Preload(L)
//	if err := L.DoFile("script.lua"); err != nil {
//	    panic(err)
//	}
//
// Lua 脚本中:
//
//	local mypkg = require("regexp")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
