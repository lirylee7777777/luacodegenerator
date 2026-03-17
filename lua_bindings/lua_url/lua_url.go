package lua_url

import (
	"luacodegenerator/pkg/converter"
	"net/url"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "url"

// ============================================================
//
// # Error - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.Error
// Lua 类型: Error
// Metatable 名称: url.Error
// LuaValueToError 将 Lua 值转换为 Go *url.Error 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.Error: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToError(L *lua.LState, lv lua.LValue) *url.Error {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.Error)
	if !ok {
		L.ArgError(1, "is not '*url.Error'")
		return nil
	}
	return obj
}

// ErrorToLuaValue 将 Go *url.Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorToLuaValue(L *lua.LState, obj *url.Error) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.Error")
}

// lua_Error_Op_getter 获取 Error.Op 字段值
// Lua 用法: local value = obj.Op
func lua_Error_Op_getter(L *lua.LState, obj *url.Error) int {
	var Op = lua.LString(obj.Op)
	L.Push(Op)
	return 1
}

// lua_Error_Op_setter 设置 Error.Op 字段值
// Lua 用法: obj.Op = value
func lua_Error_Op_setter(L *lua.LState, obj *url.Error, index int) int {
	var Op = (string)(lua.LVAsString(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_Error_URL_getter 获取 Error.URL 字段值
// Lua 用法: local value = obj.URL
func lua_Error_URL_getter(L *lua.LState, obj *url.Error) int {
	var URL = lua.LString(obj.URL)
	L.Push(URL)
	return 1
}

// lua_Error_URL_setter 设置 Error.URL 字段值
// Lua 用法: obj.URL = value
func lua_Error_URL_setter(L *lua.LState, obj *url.Error, index int) int {
	var URL = (string)(lua.LVAsString(L.Get(index)))
	obj.URL = URL
	return 0
}

// lua_Error_Err_getter 获取 Error.Err 字段值
// Lua 用法: local value = obj.Err
func lua_Error_Err_getter(L *lua.LState, obj *url.Error) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_Error_Err_setter 设置 Error.Err 字段值
// Lua 用法: obj.Err = value
func lua_Error_Err_setter(L *lua.LState, obj *url.Error, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

func lua_Error_Unwrap(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

func lua_Error_Error(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_Error_Timeout(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

func lua_Error_Temporary(L *lua.LState) int {
	if obj := LuaValueToError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

// registerError 注册 Error 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.Error")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Unwrap":
				L.Push(L.NewFunction(lua_Error_Unwrap))
				return 1
			case "Error":
				L.Push(L.NewFunction(lua_Error_Error))
				return 1
			case "Timeout":
				L.Push(L.NewFunction(lua_Error_Timeout))
				return 1
			case "Temporary":
				L.Push(L.NewFunction(lua_Error_Temporary))
				return 1
			case "Op":
				return lua_Error_Op_getter(L, obj)
			case "URL":
				return lua_Error_URL_getter(L, obj)
			case "Err":
				return lua_Error_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Op":
				return lua_Error_Op_setter(L, obj, 3)
			case "URL":
				return lua_Error_URL_setter(L, obj, 3)
			case "Err":
				return lua_Error_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *url.Error { return new(url.Error) }
	convertFunc := ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Error"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Error", tb)
}

// ============================================================
//
// # EscapeError - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.EscapeError
// Lua 类型: EscapeError
// Metatable 名称: url.EscapeError
// LuaValueToEscapeError 将 Lua 值转换为 Go *url.EscapeError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.EscapeError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToEscapeError(L *lua.LState, lv lua.LValue) *url.EscapeError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.EscapeError)
	if !ok {
		L.ArgError(1, "is not '*url.EscapeError'")
		return nil
	}
	return obj
}

// EscapeErrorToLuaValue 将 Go *url.EscapeError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func EscapeErrorToLuaValue(L *lua.LState, obj *url.EscapeError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.EscapeError")
}

func lua_EscapeError_Error(L *lua.LState) int {
	if obj := LuaValueToEscapeError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerEscapeError 注册 EscapeError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerEscapeError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.EscapeError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToEscapeError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_EscapeError_Error))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToEscapeError(L, L.Get(1))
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
	creatorFunc := func() *url.EscapeError { return new(url.EscapeError) }
	convertFunc := EscapeErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("EscapeError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("EscapeError", tb)
}

// ============================================================
//
// # InvalidHostError - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.InvalidHostError
// Lua 类型: InvalidHostError
// Metatable 名称: url.InvalidHostError
// LuaValueToInvalidHostError 将 Lua 值转换为 Go *url.InvalidHostError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.InvalidHostError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInvalidHostError(L *lua.LState, lv lua.LValue) *url.InvalidHostError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.InvalidHostError)
	if !ok {
		L.ArgError(1, "is not '*url.InvalidHostError'")
		return nil
	}
	return obj
}

// InvalidHostErrorToLuaValue 将 Go *url.InvalidHostError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidHostErrorToLuaValue(L *lua.LState, obj *url.InvalidHostError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.InvalidHostError")
}

func lua_InvalidHostError_Error(L *lua.LState) int {
	if obj := LuaValueToInvalidHostError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerInvalidHostError 注册 InvalidHostError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInvalidHostError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.InvalidHostError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidHostError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_InvalidHostError_Error))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToInvalidHostError(L, L.Get(1))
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
	creatorFunc := func() *url.InvalidHostError { return new(url.InvalidHostError) }
	convertFunc := InvalidHostErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidHostError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InvalidHostError", tb)
}

// ============================================================
//
// # URL - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.URL
// Lua 类型: URL
// Metatable 名称: url.URL
// LuaValueToURL 将 Lua 值转换为 Go *url.URL 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.URL: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToURL(L *lua.LState, lv lua.LValue) *url.URL {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.URL)
	if !ok {
		L.ArgError(1, "is not '*url.URL'")
		return nil
	}
	return obj
}

// URLToLuaValue 将 Go *url.URL 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func URLToLuaValue(L *lua.LState, obj *url.URL) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.URL")
}

// lua_URL_Scheme_getter 获取 URL.Scheme 字段值
// Lua 用法: local value = obj.Scheme
func lua_URL_Scheme_getter(L *lua.LState, obj *url.URL) int {
	var Scheme = lua.LString(obj.Scheme)
	L.Push(Scheme)
	return 1
}

// lua_URL_Scheme_setter 设置 URL.Scheme 字段值
// Lua 用法: obj.Scheme = value
func lua_URL_Scheme_setter(L *lua.LState, obj *url.URL, index int) int {
	var Scheme = (string)(lua.LVAsString(L.Get(index)))
	obj.Scheme = Scheme
	return 0
}

// lua_URL_Opaque_getter 获取 URL.Opaque 字段值
// Lua 用法: local value = obj.Opaque
func lua_URL_Opaque_getter(L *lua.LState, obj *url.URL) int {
	var Opaque = lua.LString(obj.Opaque)
	L.Push(Opaque)
	return 1
}

// lua_URL_Opaque_setter 设置 URL.Opaque 字段值
// Lua 用法: obj.Opaque = value
func lua_URL_Opaque_setter(L *lua.LState, obj *url.URL, index int) int {
	var Opaque = (string)(lua.LVAsString(L.Get(index)))
	obj.Opaque = Opaque
	return 0
}

// lua_URL_User_getter 获取 URL.User 字段值
// Lua 用法: local value = obj.User
func lua_URL_User_getter(L *lua.LState, obj *url.URL) int {
	var User = UserinfoToLuaValue(L, obj.User)
	L.Push(User)
	return 1
}

// lua_URL_User_setter 设置 URL.User 字段值
// Lua 用法: obj.User = value
func lua_URL_User_setter(L *lua.LState, obj *url.URL, index int) int {
	var User *url.Userinfo
	if value := LuaValueToUserinfo(L, L.Get(index)); value != nil {
		User = value
	}
	obj.User = User
	return 0
}

// lua_URL_Host_getter 获取 URL.Host 字段值
// Lua 用法: local value = obj.Host
func lua_URL_Host_getter(L *lua.LState, obj *url.URL) int {
	var Host = lua.LString(obj.Host)
	L.Push(Host)
	return 1
}

// lua_URL_Host_setter 设置 URL.Host 字段值
// Lua 用法: obj.Host = value
func lua_URL_Host_setter(L *lua.LState, obj *url.URL, index int) int {
	var Host = (string)(lua.LVAsString(L.Get(index)))
	obj.Host = Host
	return 0
}

// lua_URL_Path_getter 获取 URL.Path 字段值
// Lua 用法: local value = obj.Path
func lua_URL_Path_getter(L *lua.LState, obj *url.URL) int {
	var Path = lua.LString(obj.Path)
	L.Push(Path)
	return 1
}

// lua_URL_Path_setter 设置 URL.Path 字段值
// Lua 用法: obj.Path = value
func lua_URL_Path_setter(L *lua.LState, obj *url.URL, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_URL_RawPath_getter 获取 URL.RawPath 字段值
// Lua 用法: local value = obj.RawPath
func lua_URL_RawPath_getter(L *lua.LState, obj *url.URL) int {
	var RawPath = lua.LString(obj.RawPath)
	L.Push(RawPath)
	return 1
}

// lua_URL_RawPath_setter 设置 URL.RawPath 字段值
// Lua 用法: obj.RawPath = value
func lua_URL_RawPath_setter(L *lua.LState, obj *url.URL, index int) int {
	var RawPath = (string)(lua.LVAsString(L.Get(index)))
	obj.RawPath = RawPath
	return 0
}

// lua_URL_OmitHost_getter 获取 URL.OmitHost 字段值
// Lua 用法: local value = obj.OmitHost
func lua_URL_OmitHost_getter(L *lua.LState, obj *url.URL) int {
	var OmitHost = lua.LBool(obj.OmitHost)
	L.Push(OmitHost)
	return 1
}

// lua_URL_OmitHost_setter 设置 URL.OmitHost 字段值
// Lua 用法: obj.OmitHost = value
func lua_URL_OmitHost_setter(L *lua.LState, obj *url.URL, index int) int {
	var OmitHost = (bool)(lua.LVAsBool(L.Get(index)))
	obj.OmitHost = OmitHost
	return 0
}

// lua_URL_ForceQuery_getter 获取 URL.ForceQuery 字段值
// Lua 用法: local value = obj.ForceQuery
func lua_URL_ForceQuery_getter(L *lua.LState, obj *url.URL) int {
	var ForceQuery = lua.LBool(obj.ForceQuery)
	L.Push(ForceQuery)
	return 1
}

// lua_URL_ForceQuery_setter 设置 URL.ForceQuery 字段值
// Lua 用法: obj.ForceQuery = value
func lua_URL_ForceQuery_setter(L *lua.LState, obj *url.URL, index int) int {
	var ForceQuery = (bool)(lua.LVAsBool(L.Get(index)))
	obj.ForceQuery = ForceQuery
	return 0
}

// lua_URL_RawQuery_getter 获取 URL.RawQuery 字段值
// Lua 用法: local value = obj.RawQuery
func lua_URL_RawQuery_getter(L *lua.LState, obj *url.URL) int {
	var RawQuery = lua.LString(obj.RawQuery)
	L.Push(RawQuery)
	return 1
}

// lua_URL_RawQuery_setter 设置 URL.RawQuery 字段值
// Lua 用法: obj.RawQuery = value
func lua_URL_RawQuery_setter(L *lua.LState, obj *url.URL, index int) int {
	var RawQuery = (string)(lua.LVAsString(L.Get(index)))
	obj.RawQuery = RawQuery
	return 0
}

// lua_URL_Fragment_getter 获取 URL.Fragment 字段值
// Lua 用法: local value = obj.Fragment
func lua_URL_Fragment_getter(L *lua.LState, obj *url.URL) int {
	var Fragment = lua.LString(obj.Fragment)
	L.Push(Fragment)
	return 1
}

// lua_URL_Fragment_setter 设置 URL.Fragment 字段值
// Lua 用法: obj.Fragment = value
func lua_URL_Fragment_setter(L *lua.LState, obj *url.URL, index int) int {
	var Fragment = (string)(lua.LVAsString(L.Get(index)))
	obj.Fragment = Fragment
	return 0
}

// lua_URL_RawFragment_getter 获取 URL.RawFragment 字段值
// Lua 用法: local value = obj.RawFragment
func lua_URL_RawFragment_getter(L *lua.LState, obj *url.URL) int {
	var RawFragment = lua.LString(obj.RawFragment)
	L.Push(RawFragment)
	return 1
}

// lua_URL_RawFragment_setter 设置 URL.RawFragment 字段值
// Lua 用法: obj.RawFragment = value
func lua_URL_RawFragment_setter(L *lua.LState, obj *url.URL, index int) int {
	var RawFragment = (string)(lua.LVAsString(L.Get(index)))
	obj.RawFragment = RawFragment
	return 0
}

func lua_URL_EscapedPath(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.EscapedPath()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'EscapedPath'")
	return 0
}

func lua_URL_EscapedFragment(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.EscapedFragment()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'EscapedFragment'")
	return 0
}

func lua_URL_String(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_URL_Redacted(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.Redacted()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Redacted'")
	return 0
}

func lua_URL_IsAbs(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.IsAbs()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsAbs'")
	return 0
}

func lua_URL_Parse(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Parse(arg1)

		var lresult1 = URLToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Parse'")
	return 0
}

func lua_URL_ResolveReference(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {
		var arg1 *url.URL
		if value := LuaValueToURL(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.ResolveReference(arg1)

		var lresult1 = URLToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ResolveReference'")
	return 0
}

func lua_URL_Query(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.Query()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Query'")
	return 0
}

func lua_URL_RequestURI(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.RequestURI()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RequestURI'")
	return 0
}

func lua_URL_Hostname(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.Hostname()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Hostname'")
	return 0
}

func lua_URL_Port(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1 := obj.Port()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Port'")
	return 0
}

func lua_URL_MarshalBinary(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalBinary()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalBinary'")
	return 0
}

func lua_URL_AppendBinary(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.AppendBinary(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AppendBinary'")
	return 0
}

func lua_URL_UnmarshalBinary(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalBinary(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalBinary'")
	return 0
}

func lua_URL_JoinPath(L *lua.LState) int {
	if obj := LuaValueToURL(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = (string)(lua.LVAsString(L.Get(i)))
			arg1 = append(arg1, gv)
		}

		result1 := obj.JoinPath(arg1...)

		var lresult1 = URLToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'JoinPath'")
	return 0
}

// registerURL 注册 URL 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerURL(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.URL")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToURL(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "EscapedPath":
				L.Push(L.NewFunction(lua_URL_EscapedPath))
				return 1
			case "EscapedFragment":
				L.Push(L.NewFunction(lua_URL_EscapedFragment))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_URL_String))
				return 1
			case "Redacted":
				L.Push(L.NewFunction(lua_URL_Redacted))
				return 1
			case "IsAbs":
				L.Push(L.NewFunction(lua_URL_IsAbs))
				return 1
			case "Parse":
				L.Push(L.NewFunction(lua_URL_Parse))
				return 1
			case "ResolveReference":
				L.Push(L.NewFunction(lua_URL_ResolveReference))
				return 1
			case "Query":
				L.Push(L.NewFunction(lua_URL_Query))
				return 1
			case "RequestURI":
				L.Push(L.NewFunction(lua_URL_RequestURI))
				return 1
			case "Hostname":
				L.Push(L.NewFunction(lua_URL_Hostname))
				return 1
			case "Port":
				L.Push(L.NewFunction(lua_URL_Port))
				return 1
			case "MarshalBinary":
				L.Push(L.NewFunction(lua_URL_MarshalBinary))
				return 1
			case "AppendBinary":
				L.Push(L.NewFunction(lua_URL_AppendBinary))
				return 1
			case "UnmarshalBinary":
				L.Push(L.NewFunction(lua_URL_UnmarshalBinary))
				return 1
			case "JoinPath":
				L.Push(L.NewFunction(lua_URL_JoinPath))
				return 1
			case "Scheme":
				return lua_URL_Scheme_getter(L, obj)
			case "Opaque":
				return lua_URL_Opaque_getter(L, obj)
			case "User":
				return lua_URL_User_getter(L, obj)
			case "Host":
				return lua_URL_Host_getter(L, obj)
			case "Path":
				return lua_URL_Path_getter(L, obj)
			case "RawPath":
				return lua_URL_RawPath_getter(L, obj)
			case "OmitHost":
				return lua_URL_OmitHost_getter(L, obj)
			case "ForceQuery":
				return lua_URL_ForceQuery_getter(L, obj)
			case "RawQuery":
				return lua_URL_RawQuery_getter(L, obj)
			case "Fragment":
				return lua_URL_Fragment_getter(L, obj)
			case "RawFragment":
				return lua_URL_RawFragment_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToURL(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Scheme":
				return lua_URL_Scheme_setter(L, obj, 3)
			case "Opaque":
				return lua_URL_Opaque_setter(L, obj, 3)
			case "User":
				return lua_URL_User_setter(L, obj, 3)
			case "Host":
				return lua_URL_Host_setter(L, obj, 3)
			case "Path":
				return lua_URL_Path_setter(L, obj, 3)
			case "RawPath":
				return lua_URL_RawPath_setter(L, obj, 3)
			case "OmitHost":
				return lua_URL_OmitHost_setter(L, obj, 3)
			case "ForceQuery":
				return lua_URL_ForceQuery_setter(L, obj, 3)
			case "RawQuery":
				return lua_URL_RawQuery_setter(L, obj, 3)
			case "Fragment":
				return lua_URL_Fragment_setter(L, obj, 3)
			case "RawFragment":
				return lua_URL_RawFragment_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *url.URL { return new(url.URL) }
	convertFunc := URLToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("URL"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("URL", tb)
}

// ============================================================
//
// # Userinfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.Userinfo
// Lua 类型: Userinfo
// Metatable 名称: url.Userinfo
// LuaValueToUserinfo 将 Lua 值转换为 Go *url.Userinfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.Userinfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUserinfo(L *lua.LState, lv lua.LValue) *url.Userinfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.Userinfo)
	if !ok {
		L.ArgError(1, "is not '*url.Userinfo'")
		return nil
	}
	return obj
}

// UserinfoToLuaValue 将 Go *url.Userinfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UserinfoToLuaValue(L *lua.LState, obj *url.Userinfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.Userinfo")
}

func lua_Userinfo_Username(L *lua.LState) int {
	if obj := LuaValueToUserinfo(L, L.Get(1)); obj != nil {

		result1 := obj.Username()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Username'")
	return 0
}

func lua_Userinfo_Password(L *lua.LState) int {
	if obj := LuaValueToUserinfo(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Password()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Password'")
	return 0
}

func lua_Userinfo_String(L *lua.LState) int {
	if obj := LuaValueToUserinfo(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerUserinfo 注册 Userinfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUserinfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.Userinfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUserinfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Username":
				L.Push(L.NewFunction(lua_Userinfo_Username))
				return 1
			case "Password":
				L.Push(L.NewFunction(lua_Userinfo_Password))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Userinfo_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUserinfo(L, L.Get(1))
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
	creatorFunc := func() *url.Userinfo { return new(url.Userinfo) }
	convertFunc := UserinfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Userinfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Userinfo", tb)
}

// ============================================================
//
// # Values - Lua 类型绑定
//
// ============================================================

// Go 类型: *url.Values
// Lua 类型: Values
// Metatable 名称: url.Values
// LuaValueToValues 将 Lua 值转换为 Go *url.Values 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *url.Values: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToValues(L *lua.LState, lv lua.LValue) *url.Values {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*url.Values)
	if !ok {
		L.ArgError(1, "is not '*url.Values'")
		return nil
	}
	return obj
}

// ValuesToLuaValue 将 Go *url.Values 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValuesToLuaValue(L *lua.LState, obj *url.Values) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "url.Values")
}

func lua_Values_Get(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Get(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_Values_Set(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.Set(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Set'")
	return 0
}

func lua_Values_Add(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.Add(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Add'")
	return 0
}

func lua_Values_Del(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.Del(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Del'")
	return 0
}

func lua_Values_Has(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Has(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Has'")
	return 0
}

func lua_Values_Encode(L *lua.LState) int {
	if obj := LuaValueToValues(L, L.Get(1)); obj != nil {

		result1 := obj.Encode()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Encode'")
	return 0
}

// registerValues 注册 Values 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValues(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("url.Values")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValues(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Get":
				L.Push(L.NewFunction(lua_Values_Get))
				return 1
			case "Set":
				L.Push(L.NewFunction(lua_Values_Set))
				return 1
			case "Add":
				L.Push(L.NewFunction(lua_Values_Add))
				return 1
			case "Del":
				L.Push(L.NewFunction(lua_Values_Del))
				return 1
			case "Has":
				L.Push(L.NewFunction(lua_Values_Has))
				return 1
			case "Encode":
				L.Push(L.NewFunction(lua_Values_Encode))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValues(L, L.Get(1))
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
	creatorFunc := func() *url.Values { return new(url.Values) }
	convertFunc := ValuesToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Values"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Values", tb)
}

func lua_JoinPath(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []string{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg2 = append(arg2, gv)
	}

	result1, result2 := url.JoinPath(arg1, arg2...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Parse(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := url.Parse(arg1)

	var lresult1 = URLToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseQuery(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := url.ParseQuery(arg1)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseRequestURI(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := url.ParseRequestURI(arg1)

	var lresult1 = URLToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_PathEscape(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := url.PathEscape(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_PathUnescape(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := url.PathUnescape(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_QueryEscape(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := url.QueryEscape(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QueryUnescape(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := url.QueryUnescape(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_User(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := url.User(arg1)

	var lresult1 = UserinfoToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_UserPassword(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := url.UserPassword(arg1, arg2)

	var lresult1 = UserinfoToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("url") 时执行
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
	tb.RawSetString("JoinPath", L.NewFunction(lua_JoinPath))
	tb.RawSetString("Parse", L.NewFunction(lua_Parse))
	tb.RawSetString("ParseQuery", L.NewFunction(lua_ParseQuery))
	tb.RawSetString("ParseRequestURI", L.NewFunction(lua_ParseRequestURI))
	tb.RawSetString("PathEscape", L.NewFunction(lua_PathEscape))
	tb.RawSetString("PathUnescape", L.NewFunction(lua_PathUnescape))
	tb.RawSetString("QueryEscape", L.NewFunction(lua_QueryEscape))
	tb.RawSetString("QueryUnescape", L.NewFunction(lua_QueryUnescape))
	tb.RawSetString("User", L.NewFunction(lua_User))
	tb.RawSetString("UserPassword", L.NewFunction(lua_UserPassword))

	// 注册所有类型
	registerError(L, tb)
	registerEscapeError(L, tb)
	registerInvalidHostError(L, tb)
	registerURL(L, tb)
	registerUserinfo(L, tb)
	registerValues(L, tb)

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
//	local mypkg = require("url")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
