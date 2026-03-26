package lua_http

import (
	"bufio"
	"context"
	"crypto/tls"
	"io"
	"io/fs"
	"log"
	"luacodegenerator/pkg/converter"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "http"

// ============================================================
//
// # Client - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Client
// Lua 类型: Client
// Metatable 名称: http.Client
// LuaValueToClient 将 Lua 值转换为 Go *http.Client 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Client: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToClient(L *lua.LState, lv lua.LValue) *http.Client {
	return converter.LuaValueToGoGeneric[*http.Client](L, lv)
}

// ClientToLuaValue 将 Go *http.Client 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ClientToLuaValue(L *lua.LState, obj *http.Client) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Client_CheckRedirect_getter 获取 Client.CheckRedirect 字段值
// Lua 用法: local value = obj.CheckRedirect
func lua_Client_CheckRedirect_getter(L *lua.LState, obj *http.Client) lua.LValue {
	var CheckRedirect = L.NewFunction(func(L *lua.LState) int {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(1)); value != nil {
			arg1 = value
		}
		var arg2 = []*http.Request{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *http.Request
				if value := LuaValueToRequest(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg2 = append(arg2, gv)
			}
		}

		result1 := obj.CheckRedirect(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return CheckRedirect
}

// lua_Client_CheckRedirect_setter 设置 Client.CheckRedirect 字段值
// Lua 用法: obj.CheckRedirect = value
func lua_Client_CheckRedirect_setter(L *lua.LState, obj *http.Client, index int) int {
	var CheckRedirect func(*http.Request, []*http.Request) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		CheckRedirect = func(a1 *http.Request, a2 []*http.Request) error {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = RequestToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			if len(a2) > 0 {
				for _, gv := range a2 {
					var a2item = RequestToLuaValue(L, gv)
					luaArgs = append(luaArgs, a2item)
				}
			}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.CheckRedirect = CheckRedirect
	return 0
}

// lua_Client_Jar_getter 获取 Client.Jar 字段值
// Lua 用法: local value = obj.Jar
func lua_Client_Jar_getter(L *lua.LState, obj *http.Client) lua.LValue {
	var Jar = CookieJarToLuaValue(L, obj.Jar)
	return Jar
}

// lua_Client_Jar_setter 设置 Client.Jar 字段值
// Lua 用法: obj.Jar = value
func lua_Client_Jar_setter(L *lua.LState, obj *http.Client, index int) int {
	var Jar http.CookieJar
	if value := LuaValueToCookieJar(L, L.Get(index)); value != nil {
		Jar = value
	}
	obj.Jar = Jar
	return 0
}

// lua_Client_Timeout_getter 获取 Client.Timeout 字段值
// Lua 用法: local value = obj.Timeout
func lua_Client_Timeout_getter(L *lua.LState, obj *http.Client) lua.LValue {
	var Timeout = lua.LNumber(obj.Timeout)
	return Timeout
}

// lua_Client_Timeout_setter 设置 Client.Timeout 字段值
// Lua 用法: obj.Timeout = value
func lua_Client_Timeout_setter(L *lua.LState, obj *http.Client, index int) int {
	var Timeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.Timeout = Timeout
	return 0
}

// lua_Client_Transport_getter 获取 Client.Transport 字段值
// Lua 用法: local value = obj.Transport
func lua_Client_Transport_getter(L *lua.LState, obj *http.Client) lua.LValue {
	var Transport = RoundTripperToLuaValue(L, obj.Transport)
	return Transport
}

// lua_Client_Transport_setter 设置 Client.Transport 字段值
// Lua 用法: obj.Transport = value
func lua_Client_Transport_setter(L *lua.LState, obj *http.Client, index int) int {
	var Transport http.RoundTripper
	if value := LuaValueToRoundTripper(L, L.Get(index)); value != nil {
		Transport = value
	}
	obj.Transport = Transport
	return 0
}

func lua_Client_CloseIdleConnections(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {

		obj.CloseIdleConnections()

		return 0
	}
	L.ArgError(1, "does not 'CloseIdleConnections'")
	return 0
}

func lua_Client_Do(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.Do(arg1)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Do'")
	return 0
}

func lua_Client_Get(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Get(arg1)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_Client_Head(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Head(arg1)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Head'")
	return 0
}

func lua_Client_Post(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(4))

		result1, result2 := obj.Post(arg1, arg2, arg3)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Post'")
	return 0
}

func lua_Client_PostForm(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = converter.LuaValueToGoGeneric[url.Values](L, L.Get(3))

		result1, result2 := obj.PostForm(arg1, arg2)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'PostForm'")
	return 0
}

// registerClient 注册 Client 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerClient(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Client](L)
	L.SetField(mt, "__metatable", lua.LString("http.Client"))
	getter := map[string]func(L *lua.LState, obj *http.Client) lua.LValue{
		"CheckRedirect": lua_Client_CheckRedirect_getter,
		"Jar":           lua_Client_Jar_getter,
		"Timeout":       lua_Client_Timeout_getter,
		"Transport":     lua_Client_Transport_getter,
		"CloseIdleConnections": func(L *lua.LState, obj *http.Client) lua.LValue {
			return L.NewFunction(lua_Client_CloseIdleConnections)
		},
		"Do":       func(L *lua.LState, obj *http.Client) lua.LValue { return L.NewFunction(lua_Client_Do) },
		"Get":      func(L *lua.LState, obj *http.Client) lua.LValue { return L.NewFunction(lua_Client_Get) },
		"Head":     func(L *lua.LState, obj *http.Client) lua.LValue { return L.NewFunction(lua_Client_Head) },
		"Post":     func(L *lua.LState, obj *http.Client) lua.LValue { return L.NewFunction(lua_Client_Post) },
		"PostForm": func(L *lua.LState, obj *http.Client) lua.LValue { return L.NewFunction(lua_Client_PostForm) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToClient)))

	setter := map[string]func(L *lua.LState, obj *http.Client, idx int) int{
		"CheckRedirect": lua_Client_CheckRedirect_setter,
		"Jar":           lua_Client_Jar_setter,
		"Timeout":       lua_Client_Timeout_setter,
		"Transport":     lua_Client_Transport_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToClient)))

	// 注册构造方法
	creatorFunc := func() *http.Client { return new(http.Client) }
	convertFunc := ClientToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Client"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Client](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Client", tb)
}

// ============================================================
//
// # CloseNotifier - Lua 类型绑定
//
// ============================================================

// Go 类型: http.CloseNotifier
// Lua 类型: CloseNotifier
// Metatable 名称: http.CloseNotifier
// LuaValueToCloseNotifier 将 Lua 值转换为 Go http.CloseNotifier 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.CloseNotifier: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCloseNotifier(L *lua.LState, lv lua.LValue) http.CloseNotifier {
	return converter.LuaValueToGoGeneric[http.CloseNotifier](L, lv)
}

// CloseNotifierToLuaValue 将 Go http.CloseNotifier 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CloseNotifierToLuaValue(L *lua.LState, obj http.CloseNotifier) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_CloseNotifier_CloseNotify(L *lua.LState) int {
	if obj := LuaValueToCloseNotifier(L, L.Get(1)); obj != nil {

		result1 := obj.CloseNotify()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseNotify'")
	return 0
}

// registerCloseNotifier 注册 CloseNotifier 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCloseNotifier(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.CloseNotifier](L)
	L.SetField(mt, "__metatable", lua.LString("http.CloseNotifier"))
	getter := map[string]func(L *lua.LState, obj http.CloseNotifier) lua.LValue{
		"CloseNotify": func(L *lua.LState, obj http.CloseNotifier) lua.LValue {
			return L.NewFunction(lua_CloseNotifier_CloseNotify)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCloseNotifier)))

	setter := map[string]func(L *lua.LState, obj http.CloseNotifier, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCloseNotifier)))

	// 注册构造方法
	creatorFunc := func() http.CloseNotifier { return nil }
	convertFunc := CloseNotifierToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CloseNotifier"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.CloseNotifier](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CloseNotifier", tb)
}

// ============================================================
//
// # ConnState - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.ConnState
// Lua 类型: ConnState
// Metatable 名称: http.ConnState
// LuaValueToConnState 将 Lua 值转换为 Go *http.ConnState 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.ConnState: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToConnState(L *lua.LState, lv lua.LValue) *http.ConnState {
	return converter.LuaValueToGoGeneric[*http.ConnState](L, lv)
}

// ConnStateToLuaValue 将 Go *http.ConnState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConnStateToLuaValue(L *lua.LState, obj *http.ConnState) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ConnState_String(L *lua.LState) int {
	if obj := LuaValueToConnState(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerConnState 注册 ConnState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerConnState(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.ConnState](L)
	L.SetField(mt, "__metatable", lua.LString("http.ConnState"))
	getter := map[string]func(L *lua.LState, obj *http.ConnState) lua.LValue{
		"String": func(L *lua.LState, obj *http.ConnState) lua.LValue { return L.NewFunction(lua_ConnState_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToConnState)))

	setter := map[string]func(L *lua.LState, obj *http.ConnState, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToConnState)))

	// 注册构造方法
	creatorFunc := func() *http.ConnState { return new(http.ConnState) }
	convertFunc := ConnStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ConnState"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.ConnState](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ConnState", tb)
}

// ============================================================
//
// # Cookie - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Cookie
// Lua 类型: Cookie
// Metatable 名称: http.Cookie
// LuaValueToCookie 将 Lua 值转换为 Go *http.Cookie 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Cookie: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCookie(L *lua.LState, lv lua.LValue) *http.Cookie {
	return converter.LuaValueToGoGeneric[*http.Cookie](L, lv)
}

// CookieToLuaValue 将 Go *http.Cookie 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CookieToLuaValue(L *lua.LState, obj *http.Cookie) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Cookie_Domain_getter 获取 Cookie.Domain 字段值
// Lua 用法: local value = obj.Domain
func lua_Cookie_Domain_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Domain = lua.LString(obj.Domain)
	return Domain
}

// lua_Cookie_Domain_setter 设置 Cookie.Domain 字段值
// Lua 用法: obj.Domain = value
func lua_Cookie_Domain_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Domain = (string)(lua.LVAsString(L.Get(index)))
	obj.Domain = Domain
	return 0
}

// lua_Cookie_Expires_getter 获取 Cookie.Expires 字段值
// Lua 用法: local value = obj.Expires
func lua_Cookie_Expires_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Expires = converter.GoGenericToLuaValue(L, &obj.Expires)
	return Expires
}

// lua_Cookie_Expires_setter 设置 Cookie.Expires 字段值
// Lua 用法: obj.Expires = value
func lua_Cookie_Expires_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Expires time.Time
	if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(index)); value != nil {
		Expires = *value
	}
	obj.Expires = Expires
	return 0
}

// lua_Cookie_HttpOnly_getter 获取 Cookie.HttpOnly 字段值
// Lua 用法: local value = obj.HttpOnly
func lua_Cookie_HttpOnly_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var HttpOnly = lua.LBool(obj.HttpOnly)
	return HttpOnly
}

// lua_Cookie_HttpOnly_setter 设置 Cookie.HttpOnly 字段值
// Lua 用法: obj.HttpOnly = value
func lua_Cookie_HttpOnly_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var HttpOnly = (bool)(lua.LVAsBool(L.Get(index)))
	obj.HttpOnly = HttpOnly
	return 0
}

// lua_Cookie_MaxAge_getter 获取 Cookie.MaxAge 字段值
// Lua 用法: local value = obj.MaxAge
func lua_Cookie_MaxAge_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var MaxAge = lua.LNumber(obj.MaxAge)
	return MaxAge
}

// lua_Cookie_MaxAge_setter 设置 Cookie.MaxAge 字段值
// Lua 用法: obj.MaxAge = value
func lua_Cookie_MaxAge_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var MaxAge = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxAge = MaxAge
	return 0
}

// lua_Cookie_Name_getter 获取 Cookie.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Cookie_Name_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Cookie_Name_setter 设置 Cookie.Name 字段值
// Lua 用法: obj.Name = value
func lua_Cookie_Name_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Cookie_Partitioned_getter 获取 Cookie.Partitioned 字段值
// Lua 用法: local value = obj.Partitioned
func lua_Cookie_Partitioned_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Partitioned = lua.LBool(obj.Partitioned)
	return Partitioned
}

// lua_Cookie_Partitioned_setter 设置 Cookie.Partitioned 字段值
// Lua 用法: obj.Partitioned = value
func lua_Cookie_Partitioned_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Partitioned = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Partitioned = Partitioned
	return 0
}

// lua_Cookie_Path_getter 获取 Cookie.Path 字段值
// Lua 用法: local value = obj.Path
func lua_Cookie_Path_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Path = lua.LString(obj.Path)
	return Path
}

// lua_Cookie_Path_setter 设置 Cookie.Path 字段值
// Lua 用法: obj.Path = value
func lua_Cookie_Path_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_Cookie_Quoted_getter 获取 Cookie.Quoted 字段值
// Lua 用法: local value = obj.Quoted
func lua_Cookie_Quoted_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Quoted = lua.LBool(obj.Quoted)
	return Quoted
}

// lua_Cookie_Quoted_setter 设置 Cookie.Quoted 字段值
// Lua 用法: obj.Quoted = value
func lua_Cookie_Quoted_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Quoted = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Quoted = Quoted
	return 0
}

// lua_Cookie_Raw_getter 获取 Cookie.Raw 字段值
// Lua 用法: local value = obj.Raw
func lua_Cookie_Raw_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Raw = lua.LString(obj.Raw)
	return Raw
}

// lua_Cookie_Raw_setter 设置 Cookie.Raw 字段值
// Lua 用法: obj.Raw = value
func lua_Cookie_Raw_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Raw = (string)(lua.LVAsString(L.Get(index)))
	obj.Raw = Raw
	return 0
}

// lua_Cookie_RawExpires_getter 获取 Cookie.RawExpires 字段值
// Lua 用法: local value = obj.RawExpires
func lua_Cookie_RawExpires_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var RawExpires = lua.LString(obj.RawExpires)
	return RawExpires
}

// lua_Cookie_RawExpires_setter 设置 Cookie.RawExpires 字段值
// Lua 用法: obj.RawExpires = value
func lua_Cookie_RawExpires_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var RawExpires = (string)(lua.LVAsString(L.Get(index)))
	obj.RawExpires = RawExpires
	return 0
}

// lua_Cookie_SameSite_getter 获取 Cookie.SameSite 字段值
// Lua 用法: local value = obj.SameSite
func lua_Cookie_SameSite_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var SameSite = lua.LNumber(obj.SameSite)
	return SameSite
}

// lua_Cookie_SameSite_setter 设置 Cookie.SameSite 字段值
// Lua 用法: obj.SameSite = value
func lua_Cookie_SameSite_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var SameSite = (http.SameSite)(lua.LVAsNumber(L.Get(index)))
	obj.SameSite = SameSite
	return 0
}

// lua_Cookie_Secure_getter 获取 Cookie.Secure 字段值
// Lua 用法: local value = obj.Secure
func lua_Cookie_Secure_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Secure = lua.LBool(obj.Secure)
	return Secure
}

// lua_Cookie_Secure_setter 设置 Cookie.Secure 字段值
// Lua 用法: obj.Secure = value
func lua_Cookie_Secure_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Secure = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Secure = Secure
	return 0
}

// lua_Cookie_Unparsed_getter 获取 Cookie.Unparsed 字段值
// Lua 用法: local value = obj.Unparsed
func lua_Cookie_Unparsed_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Unparsed = L.NewTable()
	if len(obj.Unparsed) > 0 {
		for _, gv := range obj.Unparsed {
			var Unparsed_item = lua.LString(gv)
			Unparsed.Append(Unparsed_item)
		}
	}
	return Unparsed
}

// lua_Cookie_Unparsed_setter 设置 Cookie.Unparsed 字段值
// Lua 用法: obj.Unparsed = value
func lua_Cookie_Unparsed_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Unparsed = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			Unparsed = append(Unparsed, gv)
		}
	}
	obj.Unparsed = Unparsed
	return 0
}

// lua_Cookie_Value_getter 获取 Cookie.Value 字段值
// Lua 用法: local value = obj.Value
func lua_Cookie_Value_getter(L *lua.LState, obj *http.Cookie) lua.LValue {
	var Value = lua.LString(obj.Value)
	return Value
}

// lua_Cookie_Value_setter 设置 Cookie.Value 字段值
// Lua 用法: obj.Value = value
func lua_Cookie_Value_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

func lua_Cookie_String(L *lua.LState) int {
	if obj := LuaValueToCookie(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Cookie_Valid(L *lua.LState) int {
	if obj := LuaValueToCookie(L, L.Get(1)); obj != nil {

		result1 := obj.Valid()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Valid'")
	return 0
}

// registerCookie 注册 Cookie 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCookie(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Cookie](L)
	L.SetField(mt, "__metatable", lua.LString("http.Cookie"))
	getter := map[string]func(L *lua.LState, obj *http.Cookie) lua.LValue{
		"Domain":      lua_Cookie_Domain_getter,
		"Expires":     lua_Cookie_Expires_getter,
		"HttpOnly":    lua_Cookie_HttpOnly_getter,
		"MaxAge":      lua_Cookie_MaxAge_getter,
		"Name":        lua_Cookie_Name_getter,
		"Partitioned": lua_Cookie_Partitioned_getter,
		"Path":        lua_Cookie_Path_getter,
		"Quoted":      lua_Cookie_Quoted_getter,
		"Raw":         lua_Cookie_Raw_getter,
		"RawExpires":  lua_Cookie_RawExpires_getter,
		"SameSite":    lua_Cookie_SameSite_getter,
		"Secure":      lua_Cookie_Secure_getter,
		"Unparsed":    lua_Cookie_Unparsed_getter,
		"Value":       lua_Cookie_Value_getter,
		"String":      func(L *lua.LState, obj *http.Cookie) lua.LValue { return L.NewFunction(lua_Cookie_String) },
		"Valid":       func(L *lua.LState, obj *http.Cookie) lua.LValue { return L.NewFunction(lua_Cookie_Valid) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCookie)))

	setter := map[string]func(L *lua.LState, obj *http.Cookie, idx int) int{
		"Domain":      lua_Cookie_Domain_setter,
		"Expires":     lua_Cookie_Expires_setter,
		"HttpOnly":    lua_Cookie_HttpOnly_setter,
		"MaxAge":      lua_Cookie_MaxAge_setter,
		"Name":        lua_Cookie_Name_setter,
		"Partitioned": lua_Cookie_Partitioned_setter,
		"Path":        lua_Cookie_Path_setter,
		"Quoted":      lua_Cookie_Quoted_setter,
		"Raw":         lua_Cookie_Raw_setter,
		"RawExpires":  lua_Cookie_RawExpires_setter,
		"SameSite":    lua_Cookie_SameSite_setter,
		"Secure":      lua_Cookie_Secure_setter,
		"Unparsed":    lua_Cookie_Unparsed_setter,
		"Value":       lua_Cookie_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCookie)))

	// 注册构造方法
	creatorFunc := func() *http.Cookie { return new(http.Cookie) }
	convertFunc := CookieToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Cookie"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Cookie](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Cookie", tb)
}

// ============================================================
//
// # CookieJar - Lua 类型绑定
//
// ============================================================

// Go 类型: http.CookieJar
// Lua 类型: CookieJar
// Metatable 名称: http.CookieJar
// LuaValueToCookieJar 将 Lua 值转换为 Go http.CookieJar 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.CookieJar: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCookieJar(L *lua.LState, lv lua.LValue) http.CookieJar {
	return converter.LuaValueToGoGeneric[http.CookieJar](L, lv)
}

// CookieJarToLuaValue 将 Go http.CookieJar 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CookieJarToLuaValue(L *lua.LState, obj http.CookieJar) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_CookieJar_Cookies(L *lua.LState) int {
	if obj := LuaValueToCookieJar(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(2))

		result1 := obj.Cookies(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = CookieToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cookies'")
	return 0
}

func lua_CookieJar_SetCookies(L *lua.LState) int {
	if obj := LuaValueToCookieJar(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(2))
		var arg2 = []*http.Cookie{}
		if tb, ok := (L.Get(3)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv *http.Cookie
				if value := LuaValueToCookie(L, tb.RawGetInt(i)); value != nil {
					gv = value
				}
				arg2 = append(arg2, gv)
			}
		}

		obj.SetCookies(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetCookies'")
	return 0
}

// registerCookieJar 注册 CookieJar 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCookieJar(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.CookieJar](L)
	L.SetField(mt, "__metatable", lua.LString("http.CookieJar"))
	getter := map[string]func(L *lua.LState, obj http.CookieJar) lua.LValue{
		"Cookies":    func(L *lua.LState, obj http.CookieJar) lua.LValue { return L.NewFunction(lua_CookieJar_Cookies) },
		"SetCookies": func(L *lua.LState, obj http.CookieJar) lua.LValue { return L.NewFunction(lua_CookieJar_SetCookies) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCookieJar)))

	setter := map[string]func(L *lua.LState, obj http.CookieJar, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCookieJar)))

	// 注册构造方法
	creatorFunc := func() http.CookieJar { return nil }
	convertFunc := CookieJarToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CookieJar"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.CookieJar](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CookieJar", tb)
}

// ============================================================
//
// # Dir - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Dir
// Lua 类型: Dir
// Metatable 名称: http.Dir
// LuaValueToDir 将 Lua 值转换为 Go *http.Dir 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Dir: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDir(L *lua.LState, lv lua.LValue) *http.Dir {
	return converter.LuaValueToGoGeneric[*http.Dir](L, lv)
}

// DirToLuaValue 将 Go *http.Dir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DirToLuaValue(L *lua.LState, obj *http.Dir) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Dir_Open(L *lua.LState) int {
	if obj := LuaValueToDir(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Open(arg1)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Open'")
	return 0
}

// registerDir 注册 Dir 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDir(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Dir](L)
	L.SetField(mt, "__metatable", lua.LString("http.Dir"))
	getter := map[string]func(L *lua.LState, obj *http.Dir) lua.LValue{
		"Open": func(L *lua.LState, obj *http.Dir) lua.LValue { return L.NewFunction(lua_Dir_Open) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDir)))

	setter := map[string]func(L *lua.LState, obj *http.Dir, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDir)))

	// 注册构造方法
	creatorFunc := func() *http.Dir { return new(http.Dir) }
	convertFunc := DirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Dir"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Dir](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Dir", tb)
}

// ============================================================
//
// # File - Lua 类型绑定
//
// ============================================================

// Go 类型: http.File
// Lua 类型: File
// Metatable 名称: http.File
// LuaValueToFile 将 Lua 值转换为 Go http.File 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.File: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFile(L *lua.LState, lv lua.LValue) http.File {
	return converter.LuaValueToGoGeneric[http.File](L, lv)
}

// FileToLuaValue 将 Go http.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj http.File) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_File_Close(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_File_Read(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Read(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Read'")
	return 0
}

func lua_File_Readdir(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.Readdir(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Readdir'")
	return 0
}

func lua_File_Seek(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.Seek(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Seek'")
	return 0
}

func lua_File_Stat(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Stat()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Stat'")
	return 0
}

// registerFile 注册 File 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFile(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.File](L)
	L.SetField(mt, "__metatable", lua.LString("http.File"))
	getter := map[string]func(L *lua.LState, obj http.File) lua.LValue{
		"Close":   func(L *lua.LState, obj http.File) lua.LValue { return L.NewFunction(lua_File_Close) },
		"Read":    func(L *lua.LState, obj http.File) lua.LValue { return L.NewFunction(lua_File_Read) },
		"Readdir": func(L *lua.LState, obj http.File) lua.LValue { return L.NewFunction(lua_File_Readdir) },
		"Seek":    func(L *lua.LState, obj http.File) lua.LValue { return L.NewFunction(lua_File_Seek) },
		"Stat":    func(L *lua.LState, obj http.File) lua.LValue { return L.NewFunction(lua_File_Stat) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFile)))

	setter := map[string]func(L *lua.LState, obj http.File, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFile)))

	// 注册构造方法
	creatorFunc := func() http.File { return nil }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.File](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("File", tb)
}

// ============================================================
//
// # FileSystem - Lua 类型绑定
//
// ============================================================

// Go 类型: http.FileSystem
// Lua 类型: FileSystem
// Metatable 名称: http.FileSystem
// LuaValueToFileSystem 将 Lua 值转换为 Go http.FileSystem 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.FileSystem: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFileSystem(L *lua.LState, lv lua.LValue) http.FileSystem {
	return converter.LuaValueToGoGeneric[http.FileSystem](L, lv)
}

// FileSystemToLuaValue 将 Go http.FileSystem 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileSystemToLuaValue(L *lua.LState, obj http.FileSystem) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FileSystem_Open(L *lua.LState) int {
	if obj := LuaValueToFileSystem(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Open(arg1)

		var lresult1 = FileToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Open'")
	return 0
}

// registerFileSystem 注册 FileSystem 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFileSystem(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.FileSystem](L)
	L.SetField(mt, "__metatable", lua.LString("http.FileSystem"))
	getter := map[string]func(L *lua.LState, obj http.FileSystem) lua.LValue{
		"Open": func(L *lua.LState, obj http.FileSystem) lua.LValue { return L.NewFunction(lua_FileSystem_Open) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFileSystem)))

	setter := map[string]func(L *lua.LState, obj http.FileSystem, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFileSystem)))

	// 注册构造方法
	creatorFunc := func() http.FileSystem { return nil }
	convertFunc := FileSystemToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileSystem"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.FileSystem](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FileSystem", tb)
}

// ============================================================
//
// # Flusher - Lua 类型绑定
//
// ============================================================

// Go 类型: http.Flusher
// Lua 类型: Flusher
// Metatable 名称: http.Flusher
// LuaValueToFlusher 将 Lua 值转换为 Go http.Flusher 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.Flusher: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFlusher(L *lua.LState, lv lua.LValue) http.Flusher {
	return converter.LuaValueToGoGeneric[http.Flusher](L, lv)
}

// FlusherToLuaValue 将 Go http.Flusher 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FlusherToLuaValue(L *lua.LState, obj http.Flusher) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Flusher_Flush(L *lua.LState) int {
	if obj := LuaValueToFlusher(L, L.Get(1)); obj != nil {

		obj.Flush()

		return 0
	}
	L.ArgError(1, "does not 'Flush'")
	return 0
}

// registerFlusher 注册 Flusher 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFlusher(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.Flusher](L)
	L.SetField(mt, "__metatable", lua.LString("http.Flusher"))
	getter := map[string]func(L *lua.LState, obj http.Flusher) lua.LValue{
		"Flush": func(L *lua.LState, obj http.Flusher) lua.LValue { return L.NewFunction(lua_Flusher_Flush) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFlusher)))

	setter := map[string]func(L *lua.LState, obj http.Flusher, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFlusher)))

	// 注册构造方法
	creatorFunc := func() http.Flusher { return nil }
	convertFunc := FlusherToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Flusher"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.Flusher](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Flusher", tb)
}

// ============================================================
//
// # HTTP2Config - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.HTTP2Config
// Lua 类型: HTTP2Config
// Metatable 名称: http.HTTP2Config
// LuaValueToHTTP2Config 将 Lua 值转换为 Go *http.HTTP2Config 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.HTTP2Config: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHTTP2Config(L *lua.LState, lv lua.LValue) *http.HTTP2Config {
	return converter.LuaValueToGoGeneric[*http.HTTP2Config](L, lv)
}

// HTTP2ConfigToLuaValue 将 Go *http.HTTP2Config 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HTTP2ConfigToLuaValue(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_HTTP2Config_CountError_getter 获取 HTTP2Config.CountError 字段值
// Lua 用法: local value = obj.CountError
func lua_HTTP2Config_CountError_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var CountError = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))

		obj.CountError(arg1)

		return 0
	})
	return CountError
}

// lua_HTTP2Config_CountError_setter 设置 HTTP2Config.CountError 字段值
// Lua 用法: obj.CountError = value
func lua_HTTP2Config_CountError_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var CountError func(string)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		CountError = func(a1 string) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	obj.CountError = CountError
	return 0
}

// lua_HTTP2Config_MaxConcurrentStreams_getter 获取 HTTP2Config.MaxConcurrentStreams 字段值
// Lua 用法: local value = obj.MaxConcurrentStreams
func lua_HTTP2Config_MaxConcurrentStreams_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxConcurrentStreams = lua.LNumber(obj.MaxConcurrentStreams)
	return MaxConcurrentStreams
}

// lua_HTTP2Config_MaxConcurrentStreams_setter 设置 HTTP2Config.MaxConcurrentStreams 字段值
// Lua 用法: obj.MaxConcurrentStreams = value
func lua_HTTP2Config_MaxConcurrentStreams_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxConcurrentStreams = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxConcurrentStreams = MaxConcurrentStreams
	return 0
}

// lua_HTTP2Config_MaxDecoderHeaderTableSize_getter 获取 HTTP2Config.MaxDecoderHeaderTableSize 字段值
// Lua 用法: local value = obj.MaxDecoderHeaderTableSize
func lua_HTTP2Config_MaxDecoderHeaderTableSize_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxDecoderHeaderTableSize = lua.LNumber(obj.MaxDecoderHeaderTableSize)
	return MaxDecoderHeaderTableSize
}

// lua_HTTP2Config_MaxDecoderHeaderTableSize_setter 设置 HTTP2Config.MaxDecoderHeaderTableSize 字段值
// Lua 用法: obj.MaxDecoderHeaderTableSize = value
func lua_HTTP2Config_MaxDecoderHeaderTableSize_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxDecoderHeaderTableSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxDecoderHeaderTableSize = MaxDecoderHeaderTableSize
	return 0
}

// lua_HTTP2Config_MaxEncoderHeaderTableSize_getter 获取 HTTP2Config.MaxEncoderHeaderTableSize 字段值
// Lua 用法: local value = obj.MaxEncoderHeaderTableSize
func lua_HTTP2Config_MaxEncoderHeaderTableSize_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxEncoderHeaderTableSize = lua.LNumber(obj.MaxEncoderHeaderTableSize)
	return MaxEncoderHeaderTableSize
}

// lua_HTTP2Config_MaxEncoderHeaderTableSize_setter 设置 HTTP2Config.MaxEncoderHeaderTableSize 字段值
// Lua 用法: obj.MaxEncoderHeaderTableSize = value
func lua_HTTP2Config_MaxEncoderHeaderTableSize_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxEncoderHeaderTableSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxEncoderHeaderTableSize = MaxEncoderHeaderTableSize
	return 0
}

// lua_HTTP2Config_MaxReadFrameSize_getter 获取 HTTP2Config.MaxReadFrameSize 字段值
// Lua 用法: local value = obj.MaxReadFrameSize
func lua_HTTP2Config_MaxReadFrameSize_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxReadFrameSize = lua.LNumber(obj.MaxReadFrameSize)
	return MaxReadFrameSize
}

// lua_HTTP2Config_MaxReadFrameSize_setter 设置 HTTP2Config.MaxReadFrameSize 字段值
// Lua 用法: obj.MaxReadFrameSize = value
func lua_HTTP2Config_MaxReadFrameSize_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxReadFrameSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxReadFrameSize = MaxReadFrameSize
	return 0
}

// lua_HTTP2Config_MaxReceiveBufferPerConnection_getter 获取 HTTP2Config.MaxReceiveBufferPerConnection 字段值
// Lua 用法: local value = obj.MaxReceiveBufferPerConnection
func lua_HTTP2Config_MaxReceiveBufferPerConnection_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxReceiveBufferPerConnection = lua.LNumber(obj.MaxReceiveBufferPerConnection)
	return MaxReceiveBufferPerConnection
}

// lua_HTTP2Config_MaxReceiveBufferPerConnection_setter 设置 HTTP2Config.MaxReceiveBufferPerConnection 字段值
// Lua 用法: obj.MaxReceiveBufferPerConnection = value
func lua_HTTP2Config_MaxReceiveBufferPerConnection_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxReceiveBufferPerConnection = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxReceiveBufferPerConnection = MaxReceiveBufferPerConnection
	return 0
}

// lua_HTTP2Config_MaxReceiveBufferPerStream_getter 获取 HTTP2Config.MaxReceiveBufferPerStream 字段值
// Lua 用法: local value = obj.MaxReceiveBufferPerStream
func lua_HTTP2Config_MaxReceiveBufferPerStream_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var MaxReceiveBufferPerStream = lua.LNumber(obj.MaxReceiveBufferPerStream)
	return MaxReceiveBufferPerStream
}

// lua_HTTP2Config_MaxReceiveBufferPerStream_setter 设置 HTTP2Config.MaxReceiveBufferPerStream 字段值
// Lua 用法: obj.MaxReceiveBufferPerStream = value
func lua_HTTP2Config_MaxReceiveBufferPerStream_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxReceiveBufferPerStream = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxReceiveBufferPerStream = MaxReceiveBufferPerStream
	return 0
}

// lua_HTTP2Config_PermitProhibitedCipherSuites_getter 获取 HTTP2Config.PermitProhibitedCipherSuites 字段值
// Lua 用法: local value = obj.PermitProhibitedCipherSuites
func lua_HTTP2Config_PermitProhibitedCipherSuites_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var PermitProhibitedCipherSuites = lua.LBool(obj.PermitProhibitedCipherSuites)
	return PermitProhibitedCipherSuites
}

// lua_HTTP2Config_PermitProhibitedCipherSuites_setter 设置 HTTP2Config.PermitProhibitedCipherSuites 字段值
// Lua 用法: obj.PermitProhibitedCipherSuites = value
func lua_HTTP2Config_PermitProhibitedCipherSuites_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var PermitProhibitedCipherSuites = (bool)(lua.LVAsBool(L.Get(index)))
	obj.PermitProhibitedCipherSuites = PermitProhibitedCipherSuites
	return 0
}

// lua_HTTP2Config_PingTimeout_getter 获取 HTTP2Config.PingTimeout 字段值
// Lua 用法: local value = obj.PingTimeout
func lua_HTTP2Config_PingTimeout_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var PingTimeout = lua.LNumber(obj.PingTimeout)
	return PingTimeout
}

// lua_HTTP2Config_PingTimeout_setter 设置 HTTP2Config.PingTimeout 字段值
// Lua 用法: obj.PingTimeout = value
func lua_HTTP2Config_PingTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var PingTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.PingTimeout = PingTimeout
	return 0
}

// lua_HTTP2Config_SendPingTimeout_getter 获取 HTTP2Config.SendPingTimeout 字段值
// Lua 用法: local value = obj.SendPingTimeout
func lua_HTTP2Config_SendPingTimeout_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var SendPingTimeout = lua.LNumber(obj.SendPingTimeout)
	return SendPingTimeout
}

// lua_HTTP2Config_SendPingTimeout_setter 设置 HTTP2Config.SendPingTimeout 字段值
// Lua 用法: obj.SendPingTimeout = value
func lua_HTTP2Config_SendPingTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var SendPingTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.SendPingTimeout = SendPingTimeout
	return 0
}

// lua_HTTP2Config_WriteByteTimeout_getter 获取 HTTP2Config.WriteByteTimeout 字段值
// Lua 用法: local value = obj.WriteByteTimeout
func lua_HTTP2Config_WriteByteTimeout_getter(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	var WriteByteTimeout = lua.LNumber(obj.WriteByteTimeout)
	return WriteByteTimeout
}

// lua_HTTP2Config_WriteByteTimeout_setter 设置 HTTP2Config.WriteByteTimeout 字段值
// Lua 用法: obj.WriteByteTimeout = value
func lua_HTTP2Config_WriteByteTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var WriteByteTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WriteByteTimeout = WriteByteTimeout
	return 0
}

// registerHTTP2Config 注册 HTTP2Config 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHTTP2Config(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.HTTP2Config](L)
	L.SetField(mt, "__metatable", lua.LString("http.HTTP2Config"))
	getter := map[string]func(L *lua.LState, obj *http.HTTP2Config) lua.LValue{
		"CountError":                    lua_HTTP2Config_CountError_getter,
		"MaxConcurrentStreams":          lua_HTTP2Config_MaxConcurrentStreams_getter,
		"MaxDecoderHeaderTableSize":     lua_HTTP2Config_MaxDecoderHeaderTableSize_getter,
		"MaxEncoderHeaderTableSize":     lua_HTTP2Config_MaxEncoderHeaderTableSize_getter,
		"MaxReadFrameSize":              lua_HTTP2Config_MaxReadFrameSize_getter,
		"MaxReceiveBufferPerConnection": lua_HTTP2Config_MaxReceiveBufferPerConnection_getter,
		"MaxReceiveBufferPerStream":     lua_HTTP2Config_MaxReceiveBufferPerStream_getter,
		"PermitProhibitedCipherSuites":  lua_HTTP2Config_PermitProhibitedCipherSuites_getter,
		"PingTimeout":                   lua_HTTP2Config_PingTimeout_getter,
		"SendPingTimeout":               lua_HTTP2Config_SendPingTimeout_getter,
		"WriteByteTimeout":              lua_HTTP2Config_WriteByteTimeout_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToHTTP2Config)))

	setter := map[string]func(L *lua.LState, obj *http.HTTP2Config, idx int) int{
		"CountError":                    lua_HTTP2Config_CountError_setter,
		"MaxConcurrentStreams":          lua_HTTP2Config_MaxConcurrentStreams_setter,
		"MaxDecoderHeaderTableSize":     lua_HTTP2Config_MaxDecoderHeaderTableSize_setter,
		"MaxEncoderHeaderTableSize":     lua_HTTP2Config_MaxEncoderHeaderTableSize_setter,
		"MaxReadFrameSize":              lua_HTTP2Config_MaxReadFrameSize_setter,
		"MaxReceiveBufferPerConnection": lua_HTTP2Config_MaxReceiveBufferPerConnection_setter,
		"MaxReceiveBufferPerStream":     lua_HTTP2Config_MaxReceiveBufferPerStream_setter,
		"PermitProhibitedCipherSuites":  lua_HTTP2Config_PermitProhibitedCipherSuites_setter,
		"PingTimeout":                   lua_HTTP2Config_PingTimeout_setter,
		"SendPingTimeout":               lua_HTTP2Config_SendPingTimeout_setter,
		"WriteByteTimeout":              lua_HTTP2Config_WriteByteTimeout_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToHTTP2Config)))

	// 注册构造方法
	creatorFunc := func() *http.HTTP2Config { return new(http.HTTP2Config) }
	convertFunc := HTTP2ConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("HTTP2Config"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.HTTP2Config](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("HTTP2Config", tb)
}

// ============================================================
//
// # Handler - Lua 类型绑定
//
// ============================================================

// Go 类型: http.Handler
// Lua 类型: Handler
// Metatable 名称: http.Handler
// LuaValueToHandler 将 Lua 值转换为 Go http.Handler 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.Handler: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHandler(L *lua.LState, lv lua.LValue) http.Handler {
	return converter.LuaValueToGoGeneric[http.Handler](L, lv)
}

// HandlerToLuaValue 将 Go http.Handler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HandlerToLuaValue(L *lua.LState, obj http.Handler) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Handler_ServeHTTP(L *lua.LState) int {
	if obj := LuaValueToHandler(L, L.Get(1)); obj != nil {
		var arg1 http.ResponseWriter
		if value := LuaValueToResponseWriter(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 *http.Request
		if value := LuaValueToRequest(L, L.Get(3)); value != nil {
			arg2 = value
		}

		obj.ServeHTTP(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'ServeHTTP'")
	return 0
}

// registerHandler 注册 Handler 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHandler(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.Handler](L)
	L.SetField(mt, "__metatable", lua.LString("http.Handler"))
	getter := map[string]func(L *lua.LState, obj http.Handler) lua.LValue{
		"ServeHTTP": func(L *lua.LState, obj http.Handler) lua.LValue { return L.NewFunction(lua_Handler_ServeHTTP) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToHandler)))

	setter := map[string]func(L *lua.LState, obj http.Handler, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToHandler)))

	// 注册构造方法
	creatorFunc := func() http.Handler { return nil }
	convertFunc := HandlerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Handler"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.Handler](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Handler", tb)
}

// ============================================================
//
// # Header - Lua 类型绑定
//
// ============================================================

// Go 类型: http.Header
// Lua 类型: Header
// Metatable 名称: http.Header
// LuaValueToHeader 将 Lua 值转换为 Go http.Header 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.Header: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHeader(L *lua.LState, lv lua.LValue) http.Header {
	return converter.LuaValueToGoGeneric[http.Header](L, lv)
}

// HeaderToLuaValue 将 Go http.Header 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HeaderToLuaValue(L *lua.LState, obj http.Header) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Header_Add(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.Add(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Add'")
	return 0
}

func lua_Header_Clone(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {

		result1 := obj.Clone()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Clone'")
	return 0
}

func lua_Header_Del(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.Del(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Del'")
	return 0
}

func lua_Header_Get(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Get(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_Header_Set(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.Set(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Set'")
	return 0
}

func lua_Header_Values(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Values(arg1)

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
	L.ArgError(1, "does not 'Values'")
	return 0
}

func lua_Header_Write(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1 := obj.Write(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_Header_WriteSubset(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))
		var arg2 = converter.LuaValueToGoGeneric[map[string]bool](L, L.Get(3))

		result1 := obj.WriteSubset(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteSubset'")
	return 0
}

// registerHeader 注册 Header 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHeader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.Header](L)
	L.SetField(mt, "__metatable", lua.LString("http.Header"))
	getter := map[string]func(L *lua.LState, obj http.Header) lua.LValue{
		"Add":         func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Add) },
		"Clone":       func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Clone) },
		"Del":         func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Del) },
		"Get":         func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Get) },
		"Set":         func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Set) },
		"Values":      func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Values) },
		"Write":       func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_Write) },
		"WriteSubset": func(L *lua.LState, obj http.Header) lua.LValue { return L.NewFunction(lua_Header_WriteSubset) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToHeader)))

	setter := map[string]func(L *lua.LState, obj http.Header, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToHeader)))

	// 注册构造方法
	creatorFunc := func() http.Header { return nil }
	convertFunc := HeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Header"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.Header](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Header", tb)
}

// ============================================================
//
// # Hijacker - Lua 类型绑定
//
// ============================================================

// Go 类型: http.Hijacker
// Lua 类型: Hijacker
// Metatable 名称: http.Hijacker
// LuaValueToHijacker 将 Lua 值转换为 Go http.Hijacker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.Hijacker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHijacker(L *lua.LState, lv lua.LValue) http.Hijacker {
	return converter.LuaValueToGoGeneric[http.Hijacker](L, lv)
}

// HijackerToLuaValue 将 Go http.Hijacker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HijackerToLuaValue(L *lua.LState, obj http.Hijacker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Hijacker_Hijack(L *lua.LState) int {
	if obj := LuaValueToHijacker(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Hijack()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoGenericToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Hijack'")
	return 0
}

// registerHijacker 注册 Hijacker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHijacker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.Hijacker](L)
	L.SetField(mt, "__metatable", lua.LString("http.Hijacker"))
	getter := map[string]func(L *lua.LState, obj http.Hijacker) lua.LValue{
		"Hijack": func(L *lua.LState, obj http.Hijacker) lua.LValue { return L.NewFunction(lua_Hijacker_Hijack) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToHijacker)))

	setter := map[string]func(L *lua.LState, obj http.Hijacker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToHijacker)))

	// 注册构造方法
	creatorFunc := func() http.Hijacker { return nil }
	convertFunc := HijackerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Hijacker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.Hijacker](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Hijacker", tb)
}

// ============================================================
//
// # MaxBytesError - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.MaxBytesError
// Lua 类型: MaxBytesError
// Metatable 名称: http.MaxBytesError
// LuaValueToMaxBytesError 将 Lua 值转换为 Go *http.MaxBytesError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.MaxBytesError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMaxBytesError(L *lua.LState, lv lua.LValue) *http.MaxBytesError {
	return converter.LuaValueToGoGeneric[*http.MaxBytesError](L, lv)
}

// MaxBytesErrorToLuaValue 将 Go *http.MaxBytesError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MaxBytesErrorToLuaValue(L *lua.LState, obj *http.MaxBytesError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_MaxBytesError_Limit_getter 获取 MaxBytesError.Limit 字段值
// Lua 用法: local value = obj.Limit
func lua_MaxBytesError_Limit_getter(L *lua.LState, obj *http.MaxBytesError) lua.LValue {
	var Limit = lua.LNumber(obj.Limit)
	return Limit
}

// lua_MaxBytesError_Limit_setter 设置 MaxBytesError.Limit 字段值
// Lua 用法: obj.Limit = value
func lua_MaxBytesError_Limit_setter(L *lua.LState, obj *http.MaxBytesError, index int) int {
	var Limit = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.Limit = Limit
	return 0
}

func lua_MaxBytesError_Error(L *lua.LState) int {
	if obj := LuaValueToMaxBytesError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerMaxBytesError 注册 MaxBytesError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMaxBytesError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.MaxBytesError](L)
	L.SetField(mt, "__metatable", lua.LString("http.MaxBytesError"))
	getter := map[string]func(L *lua.LState, obj *http.MaxBytesError) lua.LValue{
		"Limit": lua_MaxBytesError_Limit_getter,
		"Error": func(L *lua.LState, obj *http.MaxBytesError) lua.LValue { return L.NewFunction(lua_MaxBytesError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMaxBytesError)))

	setter := map[string]func(L *lua.LState, obj *http.MaxBytesError, idx int) int{
		"Limit": lua_MaxBytesError_Limit_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMaxBytesError)))

	// 注册构造方法
	creatorFunc := func() *http.MaxBytesError { return new(http.MaxBytesError) }
	convertFunc := MaxBytesErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MaxBytesError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.MaxBytesError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MaxBytesError", tb)
}

// ============================================================
//
// # ProtocolError - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.ProtocolError
// Lua 类型: ProtocolError
// Metatable 名称: http.ProtocolError
// LuaValueToProtocolError 将 Lua 值转换为 Go *http.ProtocolError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.ProtocolError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToProtocolError(L *lua.LState, lv lua.LValue) *http.ProtocolError {
	return converter.LuaValueToGoGeneric[*http.ProtocolError](L, lv)
}

// ProtocolErrorToLuaValue 将 Go *http.ProtocolError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProtocolErrorToLuaValue(L *lua.LState, obj *http.ProtocolError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ProtocolError_ErrorString_getter 获取 ProtocolError.ErrorString 字段值
// Lua 用法: local value = obj.ErrorString
func lua_ProtocolError_ErrorString_getter(L *lua.LState, obj *http.ProtocolError) lua.LValue {
	var ErrorString = lua.LString(obj.ErrorString)
	return ErrorString
}

// lua_ProtocolError_ErrorString_setter 设置 ProtocolError.ErrorString 字段值
// Lua 用法: obj.ErrorString = value
func lua_ProtocolError_ErrorString_setter(L *lua.LState, obj *http.ProtocolError, index int) int {
	var ErrorString = (string)(lua.LVAsString(L.Get(index)))
	obj.ErrorString = ErrorString
	return 0
}

func lua_ProtocolError_Error(L *lua.LState) int {
	if obj := LuaValueToProtocolError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_ProtocolError_Is(L *lua.LState) int {
	if obj := LuaValueToProtocolError(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoError(L, L.Get(2))

		result1 := obj.Is(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Is'")
	return 0
}

// registerProtocolError 注册 ProtocolError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProtocolError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.ProtocolError](L)
	L.SetField(mt, "__metatable", lua.LString("http.ProtocolError"))
	getter := map[string]func(L *lua.LState, obj *http.ProtocolError) lua.LValue{
		"ErrorString": lua_ProtocolError_ErrorString_getter,
		"Error":       func(L *lua.LState, obj *http.ProtocolError) lua.LValue { return L.NewFunction(lua_ProtocolError_Error) },
		"Is":          func(L *lua.LState, obj *http.ProtocolError) lua.LValue { return L.NewFunction(lua_ProtocolError_Is) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToProtocolError)))

	setter := map[string]func(L *lua.LState, obj *http.ProtocolError, idx int) int{
		"ErrorString": lua_ProtocolError_ErrorString_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToProtocolError)))

	// 注册构造方法
	creatorFunc := func() *http.ProtocolError { return new(http.ProtocolError) }
	convertFunc := ProtocolErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ProtocolError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.ProtocolError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ProtocolError", tb)
}

// ============================================================
//
// # Protocols - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Protocols
// Lua 类型: Protocols
// Metatable 名称: http.Protocols
// LuaValueToProtocols 将 Lua 值转换为 Go *http.Protocols 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Protocols: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToProtocols(L *lua.LState, lv lua.LValue) *http.Protocols {
	return converter.LuaValueToGoGeneric[*http.Protocols](L, lv)
}

// ProtocolsToLuaValue 将 Go *http.Protocols 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProtocolsToLuaValue(L *lua.LState, obj *http.Protocols) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Protocols_HTTP1(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {

		result1 := obj.HTTP1()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'HTTP1'")
	return 0
}

func lua_Protocols_HTTP2(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {

		result1 := obj.HTTP2()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'HTTP2'")
	return 0
}

func lua_Protocols_SetHTTP1(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetHTTP1(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetHTTP1'")
	return 0
}

func lua_Protocols_SetHTTP2(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetHTTP2(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetHTTP2'")
	return 0
}

func lua_Protocols_SetUnencryptedHTTP2(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetUnencryptedHTTP2(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetUnencryptedHTTP2'")
	return 0
}

func lua_Protocols_String(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Protocols_UnencryptedHTTP2(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {

		result1 := obj.UnencryptedHTTP2()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnencryptedHTTP2'")
	return 0
}

// registerProtocols 注册 Protocols 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProtocols(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Protocols](L)
	L.SetField(mt, "__metatable", lua.LString("http.Protocols"))
	getter := map[string]func(L *lua.LState, obj *http.Protocols) lua.LValue{
		"HTTP1":    func(L *lua.LState, obj *http.Protocols) lua.LValue { return L.NewFunction(lua_Protocols_HTTP1) },
		"HTTP2":    func(L *lua.LState, obj *http.Protocols) lua.LValue { return L.NewFunction(lua_Protocols_HTTP2) },
		"SetHTTP1": func(L *lua.LState, obj *http.Protocols) lua.LValue { return L.NewFunction(lua_Protocols_SetHTTP1) },
		"SetHTTP2": func(L *lua.LState, obj *http.Protocols) lua.LValue { return L.NewFunction(lua_Protocols_SetHTTP2) },
		"SetUnencryptedHTTP2": func(L *lua.LState, obj *http.Protocols) lua.LValue {
			return L.NewFunction(lua_Protocols_SetUnencryptedHTTP2)
		},
		"String": func(L *lua.LState, obj *http.Protocols) lua.LValue { return L.NewFunction(lua_Protocols_String) },
		"UnencryptedHTTP2": func(L *lua.LState, obj *http.Protocols) lua.LValue {
			return L.NewFunction(lua_Protocols_UnencryptedHTTP2)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToProtocols)))

	setter := map[string]func(L *lua.LState, obj *http.Protocols, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToProtocols)))

	// 注册构造方法
	creatorFunc := func() *http.Protocols { return new(http.Protocols) }
	convertFunc := ProtocolsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Protocols"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Protocols](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Protocols", tb)
}

// ============================================================
//
// # PushOptions - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.PushOptions
// Lua 类型: PushOptions
// Metatable 名称: http.PushOptions
// LuaValueToPushOptions 将 Lua 值转换为 Go *http.PushOptions 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.PushOptions: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPushOptions(L *lua.LState, lv lua.LValue) *http.PushOptions {
	return converter.LuaValueToGoGeneric[*http.PushOptions](L, lv)
}

// PushOptionsToLuaValue 将 Go *http.PushOptions 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PushOptionsToLuaValue(L *lua.LState, obj *http.PushOptions) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_PushOptions_Header_getter 获取 PushOptions.Header 字段值
// Lua 用法: local value = obj.Header
func lua_PushOptions_Header_getter(L *lua.LState, obj *http.PushOptions) lua.LValue {
	var Header = converter.GoGenericToLuaValue(L, obj.Header)
	return Header
}

// lua_PushOptions_Header_setter 设置 PushOptions.Header 字段值
// Lua 用法: obj.Header = value
func lua_PushOptions_Header_setter(L *lua.LState, obj *http.PushOptions, index int) int {
	var Header = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.Header = Header
	return 0
}

// lua_PushOptions_Method_getter 获取 PushOptions.Method 字段值
// Lua 用法: local value = obj.Method
func lua_PushOptions_Method_getter(L *lua.LState, obj *http.PushOptions) lua.LValue {
	var Method = lua.LString(obj.Method)
	return Method
}

// lua_PushOptions_Method_setter 设置 PushOptions.Method 字段值
// Lua 用法: obj.Method = value
func lua_PushOptions_Method_setter(L *lua.LState, obj *http.PushOptions, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
	return 0
}

// registerPushOptions 注册 PushOptions 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPushOptions(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.PushOptions](L)
	L.SetField(mt, "__metatable", lua.LString("http.PushOptions"))
	getter := map[string]func(L *lua.LState, obj *http.PushOptions) lua.LValue{
		"Header": lua_PushOptions_Header_getter,
		"Method": lua_PushOptions_Method_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPushOptions)))

	setter := map[string]func(L *lua.LState, obj *http.PushOptions, idx int) int{
		"Header": lua_PushOptions_Header_setter,
		"Method": lua_PushOptions_Method_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPushOptions)))

	// 注册构造方法
	creatorFunc := func() *http.PushOptions { return new(http.PushOptions) }
	convertFunc := PushOptionsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PushOptions"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.PushOptions](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PushOptions", tb)
}

// ============================================================
//
// # Pusher - Lua 类型绑定
//
// ============================================================

// Go 类型: http.Pusher
// Lua 类型: Pusher
// Metatable 名称: http.Pusher
// LuaValueToPusher 将 Lua 值转换为 Go http.Pusher 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.Pusher: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPusher(L *lua.LState, lv lua.LValue) http.Pusher {
	return converter.LuaValueToGoGeneric[http.Pusher](L, lv)
}

// PusherToLuaValue 将 Go http.Pusher 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PusherToLuaValue(L *lua.LState, obj http.Pusher) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Pusher_Push(L *lua.LState) int {
	if obj := LuaValueToPusher(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 *http.PushOptions
		if value := LuaValueToPushOptions(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1 := obj.Push(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Push'")
	return 0
}

// registerPusher 注册 Pusher 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPusher(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.Pusher](L)
	L.SetField(mt, "__metatable", lua.LString("http.Pusher"))
	getter := map[string]func(L *lua.LState, obj http.Pusher) lua.LValue{
		"Push": func(L *lua.LState, obj http.Pusher) lua.LValue { return L.NewFunction(lua_Pusher_Push) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPusher)))

	setter := map[string]func(L *lua.LState, obj http.Pusher, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPusher)))

	// 注册构造方法
	creatorFunc := func() http.Pusher { return nil }
	convertFunc := PusherToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Pusher"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.Pusher](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Pusher", tb)
}

// ============================================================
//
// # Request - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Request
// Lua 类型: Request
// Metatable 名称: http.Request
// LuaValueToRequest 将 Lua 值转换为 Go *http.Request 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Request: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRequest(L *lua.LState, lv lua.LValue) *http.Request {
	return converter.LuaValueToGoGeneric[*http.Request](L, lv)
}

// RequestToLuaValue 将 Go *http.Request 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RequestToLuaValue(L *lua.LState, obj *http.Request) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Request_Body_getter 获取 Request.Body 字段值
// Lua 用法: local value = obj.Body
func lua_Request_Body_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Body = converter.GoGenericToLuaValue(L, obj.Body)
	return Body
}

// lua_Request_Body_setter 设置 Request.Body 字段值
// Lua 用法: obj.Body = value
func lua_Request_Body_setter(L *lua.LState, obj *http.Request, index int) int {
	var Body = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(index))
	obj.Body = Body
	return 0
}

// lua_Request_Close_getter 获取 Request.Close 字段值
// Lua 用法: local value = obj.Close
func lua_Request_Close_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Close = lua.LBool(obj.Close)
	return Close
}

// lua_Request_Close_setter 设置 Request.Close 字段值
// Lua 用法: obj.Close = value
func lua_Request_Close_setter(L *lua.LState, obj *http.Request, index int) int {
	var Close = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Close = Close
	return 0
}

// lua_Request_ContentLength_getter 获取 Request.ContentLength 字段值
// Lua 用法: local value = obj.ContentLength
func lua_Request_ContentLength_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var ContentLength = lua.LNumber(obj.ContentLength)
	return ContentLength
}

// lua_Request_ContentLength_setter 设置 Request.ContentLength 字段值
// Lua 用法: obj.ContentLength = value
func lua_Request_ContentLength_setter(L *lua.LState, obj *http.Request, index int) int {
	var ContentLength = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.ContentLength = ContentLength
	return 0
}

// lua_Request_Form_getter 获取 Request.Form 字段值
// Lua 用法: local value = obj.Form
func lua_Request_Form_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Form = converter.GoGenericToLuaValue(L, obj.Form)
	return Form
}

// lua_Request_Form_setter 设置 Request.Form 字段值
// Lua 用法: obj.Form = value
func lua_Request_Form_setter(L *lua.LState, obj *http.Request, index int) int {
	var Form = converter.LuaValueToGoGeneric[url.Values](L, L.Get(index))
	obj.Form = Form
	return 0
}

// lua_Request_GetBody_getter 获取 Request.GetBody 字段值
// Lua 用法: local value = obj.GetBody
func lua_Request_GetBody_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var GetBody = L.NewFunction(func(L *lua.LState) int {

		result1, result2 := obj.GetBody()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return GetBody
}

// lua_Request_GetBody_setter 设置 Request.GetBody 字段值
// Lua 用法: obj.GetBody = value
func lua_Request_GetBody_setter(L *lua.LState, obj *http.Request, index int) int {
	var GetBody func() (io.ReadCloser, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		GetBody = func() (io.ReadCloser, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.GetBody = GetBody
	return 0
}

// lua_Request_Header_getter 获取 Request.Header 字段值
// Lua 用法: local value = obj.Header
func lua_Request_Header_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Header = converter.GoGenericToLuaValue(L, obj.Header)
	return Header
}

// lua_Request_Header_setter 设置 Request.Header 字段值
// Lua 用法: obj.Header = value
func lua_Request_Header_setter(L *lua.LState, obj *http.Request, index int) int {
	var Header = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.Header = Header
	return 0
}

// lua_Request_Host_getter 获取 Request.Host 字段值
// Lua 用法: local value = obj.Host
func lua_Request_Host_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Host = lua.LString(obj.Host)
	return Host
}

// lua_Request_Host_setter 设置 Request.Host 字段值
// Lua 用法: obj.Host = value
func lua_Request_Host_setter(L *lua.LState, obj *http.Request, index int) int {
	var Host = (string)(lua.LVAsString(L.Get(index)))
	obj.Host = Host
	return 0
}

// lua_Request_Method_getter 获取 Request.Method 字段值
// Lua 用法: local value = obj.Method
func lua_Request_Method_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Method = lua.LString(obj.Method)
	return Method
}

// lua_Request_Method_setter 设置 Request.Method 字段值
// Lua 用法: obj.Method = value
func lua_Request_Method_setter(L *lua.LState, obj *http.Request, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
	return 0
}

// lua_Request_MultipartForm_getter 获取 Request.MultipartForm 字段值
// Lua 用法: local value = obj.MultipartForm
func lua_Request_MultipartForm_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var MultipartForm = converter.GoGenericToLuaValue(L, obj.MultipartForm)
	return MultipartForm
}

// lua_Request_MultipartForm_setter 设置 Request.MultipartForm 字段值
// Lua 用法: obj.MultipartForm = value
func lua_Request_MultipartForm_setter(L *lua.LState, obj *http.Request, index int) int {
	var MultipartForm = converter.LuaValueToGoGeneric[*multipart.Form](L, L.Get(index))
	obj.MultipartForm = MultipartForm
	return 0
}

// lua_Request_Pattern_getter 获取 Request.Pattern 字段值
// Lua 用法: local value = obj.Pattern
func lua_Request_Pattern_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Pattern = lua.LString(obj.Pattern)
	return Pattern
}

// lua_Request_Pattern_setter 设置 Request.Pattern 字段值
// Lua 用法: obj.Pattern = value
func lua_Request_Pattern_setter(L *lua.LState, obj *http.Request, index int) int {
	var Pattern = (string)(lua.LVAsString(L.Get(index)))
	obj.Pattern = Pattern
	return 0
}

// lua_Request_PostForm_getter 获取 Request.PostForm 字段值
// Lua 用法: local value = obj.PostForm
func lua_Request_PostForm_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var PostForm = converter.GoGenericToLuaValue(L, obj.PostForm)
	return PostForm
}

// lua_Request_PostForm_setter 设置 Request.PostForm 字段值
// Lua 用法: obj.PostForm = value
func lua_Request_PostForm_setter(L *lua.LState, obj *http.Request, index int) int {
	var PostForm = converter.LuaValueToGoGeneric[url.Values](L, L.Get(index))
	obj.PostForm = PostForm
	return 0
}

// lua_Request_Proto_getter 获取 Request.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_Request_Proto_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Proto = lua.LString(obj.Proto)
	return Proto
}

// lua_Request_Proto_setter 设置 Request.Proto 字段值
// Lua 用法: obj.Proto = value
func lua_Request_Proto_setter(L *lua.LState, obj *http.Request, index int) int {
	var Proto = (string)(lua.LVAsString(L.Get(index)))
	obj.Proto = Proto
	return 0
}

// lua_Request_ProtoMajor_getter 获取 Request.ProtoMajor 字段值
// Lua 用法: local value = obj.ProtoMajor
func lua_Request_ProtoMajor_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var ProtoMajor = lua.LNumber(obj.ProtoMajor)
	return ProtoMajor
}

// lua_Request_ProtoMajor_setter 设置 Request.ProtoMajor 字段值
// Lua 用法: obj.ProtoMajor = value
func lua_Request_ProtoMajor_setter(L *lua.LState, obj *http.Request, index int) int {
	var ProtoMajor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMajor = ProtoMajor
	return 0
}

// lua_Request_ProtoMinor_getter 获取 Request.ProtoMinor 字段值
// Lua 用法: local value = obj.ProtoMinor
func lua_Request_ProtoMinor_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var ProtoMinor = lua.LNumber(obj.ProtoMinor)
	return ProtoMinor
}

// lua_Request_ProtoMinor_setter 设置 Request.ProtoMinor 字段值
// Lua 用法: obj.ProtoMinor = value
func lua_Request_ProtoMinor_setter(L *lua.LState, obj *http.Request, index int) int {
	var ProtoMinor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMinor = ProtoMinor
	return 0
}

// lua_Request_RemoteAddr_getter 获取 Request.RemoteAddr 字段值
// Lua 用法: local value = obj.RemoteAddr
func lua_Request_RemoteAddr_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var RemoteAddr = lua.LString(obj.RemoteAddr)
	return RemoteAddr
}

// lua_Request_RemoteAddr_setter 设置 Request.RemoteAddr 字段值
// Lua 用法: obj.RemoteAddr = value
func lua_Request_RemoteAddr_setter(L *lua.LState, obj *http.Request, index int) int {
	var RemoteAddr = (string)(lua.LVAsString(L.Get(index)))
	obj.RemoteAddr = RemoteAddr
	return 0
}

// lua_Request_RequestURI_getter 获取 Request.RequestURI 字段值
// Lua 用法: local value = obj.RequestURI
func lua_Request_RequestURI_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var RequestURI = lua.LString(obj.RequestURI)
	return RequestURI
}

// lua_Request_RequestURI_setter 设置 Request.RequestURI 字段值
// Lua 用法: obj.RequestURI = value
func lua_Request_RequestURI_setter(L *lua.LState, obj *http.Request, index int) int {
	var RequestURI = (string)(lua.LVAsString(L.Get(index)))
	obj.RequestURI = RequestURI
	return 0
}

// lua_Request_Response_getter 获取 Request.Response 字段值
// Lua 用法: local value = obj.Response
func lua_Request_Response_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Response = ResponseToLuaValue(L, obj.Response)
	return Response
}

// lua_Request_Response_setter 设置 Request.Response 字段值
// Lua 用法: obj.Response = value
func lua_Request_Response_setter(L *lua.LState, obj *http.Request, index int) int {
	var Response *http.Response
	if value := LuaValueToResponse(L, L.Get(index)); value != nil {
		Response = value
	}
	obj.Response = Response
	return 0
}

// lua_Request_TLS_getter 获取 Request.TLS 字段值
// Lua 用法: local value = obj.TLS
func lua_Request_TLS_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var TLS = converter.GoGenericToLuaValue(L, obj.TLS)
	return TLS
}

// lua_Request_TLS_setter 设置 Request.TLS 字段值
// Lua 用法: obj.TLS = value
func lua_Request_TLS_setter(L *lua.LState, obj *http.Request, index int) int {
	var TLS = converter.LuaValueToGoGeneric[*tls.ConnectionState](L, L.Get(index))
	obj.TLS = TLS
	return 0
}

// lua_Request_Trailer_getter 获取 Request.Trailer 字段值
// Lua 用法: local value = obj.Trailer
func lua_Request_Trailer_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var Trailer = converter.GoGenericToLuaValue(L, obj.Trailer)
	return Trailer
}

// lua_Request_Trailer_setter 设置 Request.Trailer 字段值
// Lua 用法: obj.Trailer = value
func lua_Request_Trailer_setter(L *lua.LState, obj *http.Request, index int) int {
	var Trailer = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.Trailer = Trailer
	return 0
}

// lua_Request_TransferEncoding_getter 获取 Request.TransferEncoding 字段值
// Lua 用法: local value = obj.TransferEncoding
func lua_Request_TransferEncoding_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var TransferEncoding = L.NewTable()
	if len(obj.TransferEncoding) > 0 {
		for _, gv := range obj.TransferEncoding {
			var TransferEncoding_item = lua.LString(gv)
			TransferEncoding.Append(TransferEncoding_item)
		}
	}
	return TransferEncoding
}

// lua_Request_TransferEncoding_setter 设置 Request.TransferEncoding 字段值
// Lua 用法: obj.TransferEncoding = value
func lua_Request_TransferEncoding_setter(L *lua.LState, obj *http.Request, index int) int {
	var TransferEncoding = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			TransferEncoding = append(TransferEncoding, gv)
		}
	}
	obj.TransferEncoding = TransferEncoding
	return 0
}

// lua_Request_URL_getter 获取 Request.URL 字段值
// Lua 用法: local value = obj.URL
func lua_Request_URL_getter(L *lua.LState, obj *http.Request) lua.LValue {
	var URL = converter.GoGenericToLuaValue(L, obj.URL)
	return URL
}

// lua_Request_URL_setter 设置 Request.URL 字段值
// Lua 用法: obj.URL = value
func lua_Request_URL_setter(L *lua.LState, obj *http.Request, index int) int {
	var URL = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(index))
	obj.URL = URL
	return 0
}

func lua_Request_AddCookie(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 *http.Cookie
		if value := LuaValueToCookie(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.AddCookie(arg1)

		return 0
	}
	L.ArgError(1, "does not 'AddCookie'")
	return 0
}

func lua_Request_BasicAuth(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.BasicAuth()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LString(result2)
		L.Push(lresult2)
		var lresult3 = lua.LBool(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'BasicAuth'")
	return 0
}

func lua_Request_Clone(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))

		result1 := obj.Clone(arg1)

		var lresult1 = RequestToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Clone'")
	return 0
}

func lua_Request_Context(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.Context()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Context'")
	return 0
}

func lua_Request_Cookie(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Cookie(arg1)

		var lresult1 = CookieToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Cookie'")
	return 0
}

func lua_Request_Cookies(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.Cookies()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = CookieToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cookies'")
	return 0
}

func lua_Request_CookiesNamed(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.CookiesNamed(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = CookieToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CookiesNamed'")
	return 0
}

func lua_Request_FormFile(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.FormFile(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoGenericToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'FormFile'")
	return 0
}

func lua_Request_FormValue(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.FormValue(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FormValue'")
	return 0
}

func lua_Request_MultipartReader(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MultipartReader()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MultipartReader'")
	return 0
}

func lua_Request_ParseForm(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.ParseForm()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ParseForm'")
	return 0
}

func lua_Request_ParseMultipartForm(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (int64)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ParseMultipartForm(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ParseMultipartForm'")
	return 0
}

func lua_Request_PathValue(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.PathValue(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PathValue'")
	return 0
}

func lua_Request_PostFormValue(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.PostFormValue(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PostFormValue'")
	return 0
}

func lua_Request_ProtoAtLeast(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.ProtoAtLeast(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ProtoAtLeast'")
	return 0
}

func lua_Request_Referer(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.Referer()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Referer'")
	return 0
}

func lua_Request_SetBasicAuth(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.SetBasicAuth(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetBasicAuth'")
	return 0
}

func lua_Request_SetPathValue(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.SetPathValue(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetPathValue'")
	return 0
}

func lua_Request_UserAgent(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.UserAgent()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UserAgent'")
	return 0
}

func lua_Request_WithContext(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))

		result1 := obj.WithContext(arg1)

		var lresult1 = RequestToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WithContext'")
	return 0
}

func lua_Request_Write(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1 := obj.Write(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_Request_WriteProxy(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1 := obj.WriteProxy(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteProxy'")
	return 0
}

// registerRequest 注册 Request 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRequest(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Request](L)
	L.SetField(mt, "__metatable", lua.LString("http.Request"))
	getter := map[string]func(L *lua.LState, obj *http.Request) lua.LValue{
		"Body":             lua_Request_Body_getter,
		"Close":            lua_Request_Close_getter,
		"ContentLength":    lua_Request_ContentLength_getter,
		"Form":             lua_Request_Form_getter,
		"GetBody":          lua_Request_GetBody_getter,
		"Header":           lua_Request_Header_getter,
		"Host":             lua_Request_Host_getter,
		"Method":           lua_Request_Method_getter,
		"MultipartForm":    lua_Request_MultipartForm_getter,
		"Pattern":          lua_Request_Pattern_getter,
		"PostForm":         lua_Request_PostForm_getter,
		"Proto":            lua_Request_Proto_getter,
		"ProtoMajor":       lua_Request_ProtoMajor_getter,
		"ProtoMinor":       lua_Request_ProtoMinor_getter,
		"RemoteAddr":       lua_Request_RemoteAddr_getter,
		"RequestURI":       lua_Request_RequestURI_getter,
		"Response":         lua_Request_Response_getter,
		"TLS":              lua_Request_TLS_getter,
		"Trailer":          lua_Request_Trailer_getter,
		"TransferEncoding": lua_Request_TransferEncoding_getter,
		"URL":              lua_Request_URL_getter,
		"AddCookie":        func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_AddCookie) },
		"BasicAuth":        func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_BasicAuth) },
		"Clone":            func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Clone) },
		"Context":          func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Context) },
		"Cookie":           func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Cookie) },
		"Cookies":          func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Cookies) },
		"CookiesNamed":     func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_CookiesNamed) },
		"FormFile":         func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_FormFile) },
		"FormValue":        func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_FormValue) },
		"MultipartReader":  func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_MultipartReader) },
		"ParseForm":        func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_ParseForm) },
		"ParseMultipartForm": func(L *lua.LState, obj *http.Request) lua.LValue {
			return L.NewFunction(lua_Request_ParseMultipartForm)
		},
		"PathValue":     func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_PathValue) },
		"PostFormValue": func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_PostFormValue) },
		"ProtoAtLeast":  func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_ProtoAtLeast) },
		"Referer":       func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Referer) },
		"SetBasicAuth":  func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_SetBasicAuth) },
		"SetPathValue":  func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_SetPathValue) },
		"UserAgent":     func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_UserAgent) },
		"WithContext":   func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_WithContext) },
		"Write":         func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_Write) },
		"WriteProxy":    func(L *lua.LState, obj *http.Request) lua.LValue { return L.NewFunction(lua_Request_WriteProxy) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRequest)))

	setter := map[string]func(L *lua.LState, obj *http.Request, idx int) int{
		"Body":             lua_Request_Body_setter,
		"Close":            lua_Request_Close_setter,
		"ContentLength":    lua_Request_ContentLength_setter,
		"Form":             lua_Request_Form_setter,
		"GetBody":          lua_Request_GetBody_setter,
		"Header":           lua_Request_Header_setter,
		"Host":             lua_Request_Host_setter,
		"Method":           lua_Request_Method_setter,
		"MultipartForm":    lua_Request_MultipartForm_setter,
		"Pattern":          lua_Request_Pattern_setter,
		"PostForm":         lua_Request_PostForm_setter,
		"Proto":            lua_Request_Proto_setter,
		"ProtoMajor":       lua_Request_ProtoMajor_setter,
		"ProtoMinor":       lua_Request_ProtoMinor_setter,
		"RemoteAddr":       lua_Request_RemoteAddr_setter,
		"RequestURI":       lua_Request_RequestURI_setter,
		"Response":         lua_Request_Response_setter,
		"TLS":              lua_Request_TLS_setter,
		"Trailer":          lua_Request_Trailer_setter,
		"TransferEncoding": lua_Request_TransferEncoding_setter,
		"URL":              lua_Request_URL_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRequest)))

	// 注册构造方法
	creatorFunc := func() *http.Request { return new(http.Request) }
	convertFunc := RequestToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Request"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Request](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Request", tb)
}

// ============================================================
//
// # Response - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Response
// Lua 类型: Response
// Metatable 名称: http.Response
// LuaValueToResponse 将 Lua 值转换为 Go *http.Response 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Response: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToResponse(L *lua.LState, lv lua.LValue) *http.Response {
	return converter.LuaValueToGoGeneric[*http.Response](L, lv)
}

// ResponseToLuaValue 将 Go *http.Response 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseToLuaValue(L *lua.LState, obj *http.Response) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Response_Body_getter 获取 Response.Body 字段值
// Lua 用法: local value = obj.Body
func lua_Response_Body_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Body = converter.GoGenericToLuaValue(L, obj.Body)
	return Body
}

// lua_Response_Body_setter 设置 Response.Body 字段值
// Lua 用法: obj.Body = value
func lua_Response_Body_setter(L *lua.LState, obj *http.Response, index int) int {
	var Body = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(index))
	obj.Body = Body
	return 0
}

// lua_Response_Close_getter 获取 Response.Close 字段值
// Lua 用法: local value = obj.Close
func lua_Response_Close_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Close = lua.LBool(obj.Close)
	return Close
}

// lua_Response_Close_setter 设置 Response.Close 字段值
// Lua 用法: obj.Close = value
func lua_Response_Close_setter(L *lua.LState, obj *http.Response, index int) int {
	var Close = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Close = Close
	return 0
}

// lua_Response_ContentLength_getter 获取 Response.ContentLength 字段值
// Lua 用法: local value = obj.ContentLength
func lua_Response_ContentLength_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var ContentLength = lua.LNumber(obj.ContentLength)
	return ContentLength
}

// lua_Response_ContentLength_setter 设置 Response.ContentLength 字段值
// Lua 用法: obj.ContentLength = value
func lua_Response_ContentLength_setter(L *lua.LState, obj *http.Response, index int) int {
	var ContentLength = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.ContentLength = ContentLength
	return 0
}

// lua_Response_Header_getter 获取 Response.Header 字段值
// Lua 用法: local value = obj.Header
func lua_Response_Header_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Header = converter.GoGenericToLuaValue(L, obj.Header)
	return Header
}

// lua_Response_Header_setter 设置 Response.Header 字段值
// Lua 用法: obj.Header = value
func lua_Response_Header_setter(L *lua.LState, obj *http.Response, index int) int {
	var Header = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.Header = Header
	return 0
}

// lua_Response_Proto_getter 获取 Response.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_Response_Proto_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Proto = lua.LString(obj.Proto)
	return Proto
}

// lua_Response_Proto_setter 设置 Response.Proto 字段值
// Lua 用法: obj.Proto = value
func lua_Response_Proto_setter(L *lua.LState, obj *http.Response, index int) int {
	var Proto = (string)(lua.LVAsString(L.Get(index)))
	obj.Proto = Proto
	return 0
}

// lua_Response_ProtoMajor_getter 获取 Response.ProtoMajor 字段值
// Lua 用法: local value = obj.ProtoMajor
func lua_Response_ProtoMajor_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var ProtoMajor = lua.LNumber(obj.ProtoMajor)
	return ProtoMajor
}

// lua_Response_ProtoMajor_setter 设置 Response.ProtoMajor 字段值
// Lua 用法: obj.ProtoMajor = value
func lua_Response_ProtoMajor_setter(L *lua.LState, obj *http.Response, index int) int {
	var ProtoMajor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMajor = ProtoMajor
	return 0
}

// lua_Response_ProtoMinor_getter 获取 Response.ProtoMinor 字段值
// Lua 用法: local value = obj.ProtoMinor
func lua_Response_ProtoMinor_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var ProtoMinor = lua.LNumber(obj.ProtoMinor)
	return ProtoMinor
}

// lua_Response_ProtoMinor_setter 设置 Response.ProtoMinor 字段值
// Lua 用法: obj.ProtoMinor = value
func lua_Response_ProtoMinor_setter(L *lua.LState, obj *http.Response, index int) int {
	var ProtoMinor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMinor = ProtoMinor
	return 0
}

// lua_Response_Request_getter 获取 Response.Request 字段值
// Lua 用法: local value = obj.Request
func lua_Response_Request_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Request = RequestToLuaValue(L, obj.Request)
	return Request
}

// lua_Response_Request_setter 设置 Response.Request 字段值
// Lua 用法: obj.Request = value
func lua_Response_Request_setter(L *lua.LState, obj *http.Response, index int) int {
	var Request *http.Request
	if value := LuaValueToRequest(L, L.Get(index)); value != nil {
		Request = value
	}
	obj.Request = Request
	return 0
}

// lua_Response_Status_getter 获取 Response.Status 字段值
// Lua 用法: local value = obj.Status
func lua_Response_Status_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Status = lua.LString(obj.Status)
	return Status
}

// lua_Response_Status_setter 设置 Response.Status 字段值
// Lua 用法: obj.Status = value
func lua_Response_Status_setter(L *lua.LState, obj *http.Response, index int) int {
	var Status = (string)(lua.LVAsString(L.Get(index)))
	obj.Status = Status
	return 0
}

// lua_Response_StatusCode_getter 获取 Response.StatusCode 字段值
// Lua 用法: local value = obj.StatusCode
func lua_Response_StatusCode_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var StatusCode = lua.LNumber(obj.StatusCode)
	return StatusCode
}

// lua_Response_StatusCode_setter 设置 Response.StatusCode 字段值
// Lua 用法: obj.StatusCode = value
func lua_Response_StatusCode_setter(L *lua.LState, obj *http.Response, index int) int {
	var StatusCode = (int)(lua.LVAsNumber(L.Get(index)))
	obj.StatusCode = StatusCode
	return 0
}

// lua_Response_TLS_getter 获取 Response.TLS 字段值
// Lua 用法: local value = obj.TLS
func lua_Response_TLS_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var TLS = converter.GoGenericToLuaValue(L, obj.TLS)
	return TLS
}

// lua_Response_TLS_setter 设置 Response.TLS 字段值
// Lua 用法: obj.TLS = value
func lua_Response_TLS_setter(L *lua.LState, obj *http.Response, index int) int {
	var TLS = converter.LuaValueToGoGeneric[*tls.ConnectionState](L, L.Get(index))
	obj.TLS = TLS
	return 0
}

// lua_Response_Trailer_getter 获取 Response.Trailer 字段值
// Lua 用法: local value = obj.Trailer
func lua_Response_Trailer_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Trailer = converter.GoGenericToLuaValue(L, obj.Trailer)
	return Trailer
}

// lua_Response_Trailer_setter 设置 Response.Trailer 字段值
// Lua 用法: obj.Trailer = value
func lua_Response_Trailer_setter(L *lua.LState, obj *http.Response, index int) int {
	var Trailer = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.Trailer = Trailer
	return 0
}

// lua_Response_TransferEncoding_getter 获取 Response.TransferEncoding 字段值
// Lua 用法: local value = obj.TransferEncoding
func lua_Response_TransferEncoding_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var TransferEncoding = L.NewTable()
	if len(obj.TransferEncoding) > 0 {
		for _, gv := range obj.TransferEncoding {
			var TransferEncoding_item = lua.LString(gv)
			TransferEncoding.Append(TransferEncoding_item)
		}
	}
	return TransferEncoding
}

// lua_Response_TransferEncoding_setter 设置 Response.TransferEncoding 字段值
// Lua 用法: obj.TransferEncoding = value
func lua_Response_TransferEncoding_setter(L *lua.LState, obj *http.Response, index int) int {
	var TransferEncoding = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			TransferEncoding = append(TransferEncoding, gv)
		}
	}
	obj.TransferEncoding = TransferEncoding
	return 0
}

// lua_Response_Uncompressed_getter 获取 Response.Uncompressed 字段值
// Lua 用法: local value = obj.Uncompressed
func lua_Response_Uncompressed_getter(L *lua.LState, obj *http.Response) lua.LValue {
	var Uncompressed = lua.LBool(obj.Uncompressed)
	return Uncompressed
}

// lua_Response_Uncompressed_setter 设置 Response.Uncompressed 字段值
// Lua 用法: obj.Uncompressed = value
func lua_Response_Uncompressed_setter(L *lua.LState, obj *http.Response, index int) int {
	var Uncompressed = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Uncompressed = Uncompressed
	return 0
}

func lua_Response_Cookies(L *lua.LState) int {
	if obj := LuaValueToResponse(L, L.Get(1)); obj != nil {

		result1 := obj.Cookies()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = CookieToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cookies'")
	return 0
}

func lua_Response_Location(L *lua.LState) int {
	if obj := LuaValueToResponse(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Location()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Location'")
	return 0
}

func lua_Response_ProtoAtLeast(L *lua.LState) int {
	if obj := LuaValueToResponse(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.ProtoAtLeast(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ProtoAtLeast'")
	return 0
}

func lua_Response_Write(L *lua.LState) int {
	if obj := LuaValueToResponse(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1 := obj.Write(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

// registerResponse 注册 Response 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResponse(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Response](L)
	L.SetField(mt, "__metatable", lua.LString("http.Response"))
	getter := map[string]func(L *lua.LState, obj *http.Response) lua.LValue{
		"Body":             lua_Response_Body_getter,
		"Close":            lua_Response_Close_getter,
		"ContentLength":    lua_Response_ContentLength_getter,
		"Header":           lua_Response_Header_getter,
		"Proto":            lua_Response_Proto_getter,
		"ProtoMajor":       lua_Response_ProtoMajor_getter,
		"ProtoMinor":       lua_Response_ProtoMinor_getter,
		"Request":          lua_Response_Request_getter,
		"Status":           lua_Response_Status_getter,
		"StatusCode":       lua_Response_StatusCode_getter,
		"TLS":              lua_Response_TLS_getter,
		"Trailer":          lua_Response_Trailer_getter,
		"TransferEncoding": lua_Response_TransferEncoding_getter,
		"Uncompressed":     lua_Response_Uncompressed_getter,
		"Cookies":          func(L *lua.LState, obj *http.Response) lua.LValue { return L.NewFunction(lua_Response_Cookies) },
		"Location":         func(L *lua.LState, obj *http.Response) lua.LValue { return L.NewFunction(lua_Response_Location) },
		"ProtoAtLeast":     func(L *lua.LState, obj *http.Response) lua.LValue { return L.NewFunction(lua_Response_ProtoAtLeast) },
		"Write":            func(L *lua.LState, obj *http.Response) lua.LValue { return L.NewFunction(lua_Response_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToResponse)))

	setter := map[string]func(L *lua.LState, obj *http.Response, idx int) int{
		"Body":             lua_Response_Body_setter,
		"Close":            lua_Response_Close_setter,
		"ContentLength":    lua_Response_ContentLength_setter,
		"Header":           lua_Response_Header_setter,
		"Proto":            lua_Response_Proto_setter,
		"ProtoMajor":       lua_Response_ProtoMajor_setter,
		"ProtoMinor":       lua_Response_ProtoMinor_setter,
		"Request":          lua_Response_Request_setter,
		"Status":           lua_Response_Status_setter,
		"StatusCode":       lua_Response_StatusCode_setter,
		"TLS":              lua_Response_TLS_setter,
		"Trailer":          lua_Response_Trailer_setter,
		"TransferEncoding": lua_Response_TransferEncoding_setter,
		"Uncompressed":     lua_Response_Uncompressed_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToResponse)))

	// 注册构造方法
	creatorFunc := func() *http.Response { return new(http.Response) }
	convertFunc := ResponseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Response"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Response](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Response", tb)
}

// ============================================================
//
// # ResponseController - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.ResponseController
// Lua 类型: ResponseController
// Metatable 名称: http.ResponseController
// LuaValueToResponseController 将 Lua 值转换为 Go *http.ResponseController 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.ResponseController: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToResponseController(L *lua.LState, lv lua.LValue) *http.ResponseController {
	return converter.LuaValueToGoGeneric[*http.ResponseController](L, lv)
}

// ResponseControllerToLuaValue 将 Go *http.ResponseController 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseControllerToLuaValue(L *lua.LState, obj *http.ResponseController) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ResponseController_EnableFullDuplex(L *lua.LState) int {
	if obj := LuaValueToResponseController(L, L.Get(1)); obj != nil {

		result1 := obj.EnableFullDuplex()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'EnableFullDuplex'")
	return 0
}

func lua_ResponseController_Flush(L *lua.LState) int {
	if obj := LuaValueToResponseController(L, L.Get(1)); obj != nil {

		result1 := obj.Flush()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Flush'")
	return 0
}

func lua_ResponseController_Hijack(L *lua.LState) int {
	if obj := LuaValueToResponseController(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Hijack()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoGenericToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Hijack'")
	return 0
}

func lua_ResponseController_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToResponseController(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetReadDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadDeadline'")
	return 0
}

func lua_ResponseController_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToResponseController(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetWriteDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteDeadline'")
	return 0
}

// registerResponseController 注册 ResponseController 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResponseController(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.ResponseController](L)
	L.SetField(mt, "__metatable", lua.LString("http.ResponseController"))
	getter := map[string]func(L *lua.LState, obj *http.ResponseController) lua.LValue{
		"EnableFullDuplex": func(L *lua.LState, obj *http.ResponseController) lua.LValue {
			return L.NewFunction(lua_ResponseController_EnableFullDuplex)
		},
		"Flush": func(L *lua.LState, obj *http.ResponseController) lua.LValue {
			return L.NewFunction(lua_ResponseController_Flush)
		},
		"Hijack": func(L *lua.LState, obj *http.ResponseController) lua.LValue {
			return L.NewFunction(lua_ResponseController_Hijack)
		},
		"SetReadDeadline": func(L *lua.LState, obj *http.ResponseController) lua.LValue {
			return L.NewFunction(lua_ResponseController_SetReadDeadline)
		},
		"SetWriteDeadline": func(L *lua.LState, obj *http.ResponseController) lua.LValue {
			return L.NewFunction(lua_ResponseController_SetWriteDeadline)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToResponseController)))

	setter := map[string]func(L *lua.LState, obj *http.ResponseController, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToResponseController)))

	// 注册构造方法
	creatorFunc := func() *http.ResponseController { return new(http.ResponseController) }
	convertFunc := ResponseControllerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResponseController"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.ResponseController](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ResponseController", tb)
}

// ============================================================
//
// # ResponseWriter - Lua 类型绑定
//
// ============================================================

// Go 类型: http.ResponseWriter
// Lua 类型: ResponseWriter
// Metatable 名称: http.ResponseWriter
// LuaValueToResponseWriter 将 Lua 值转换为 Go http.ResponseWriter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.ResponseWriter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToResponseWriter(L *lua.LState, lv lua.LValue) http.ResponseWriter {
	return converter.LuaValueToGoGeneric[http.ResponseWriter](L, lv)
}

// ResponseWriterToLuaValue 将 Go http.ResponseWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseWriterToLuaValue(L *lua.LState, obj http.ResponseWriter) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ResponseWriter_Header(L *lua.LState) int {
	if obj := LuaValueToResponseWriter(L, L.Get(1)); obj != nil {

		result1 := obj.Header()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Header'")
	return 0
}

func lua_ResponseWriter_Write(L *lua.LState) int {
	if obj := LuaValueToResponseWriter(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Write(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_ResponseWriter_WriteHeader(L *lua.LState) int {
	if obj := LuaValueToResponseWriter(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.WriteHeader(arg1)

		return 0
	}
	L.ArgError(1, "does not 'WriteHeader'")
	return 0
}

// registerResponseWriter 注册 ResponseWriter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResponseWriter(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.ResponseWriter](L)
	L.SetField(mt, "__metatable", lua.LString("http.ResponseWriter"))
	getter := map[string]func(L *lua.LState, obj http.ResponseWriter) lua.LValue{
		"Header": func(L *lua.LState, obj http.ResponseWriter) lua.LValue {
			return L.NewFunction(lua_ResponseWriter_Header)
		},
		"Write": func(L *lua.LState, obj http.ResponseWriter) lua.LValue {
			return L.NewFunction(lua_ResponseWriter_Write)
		},
		"WriteHeader": func(L *lua.LState, obj http.ResponseWriter) lua.LValue {
			return L.NewFunction(lua_ResponseWriter_WriteHeader)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToResponseWriter)))

	setter := map[string]func(L *lua.LState, obj http.ResponseWriter, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToResponseWriter)))

	// 注册构造方法
	creatorFunc := func() http.ResponseWriter { return nil }
	convertFunc := ResponseWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResponseWriter"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.ResponseWriter](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ResponseWriter", tb)
}

// ============================================================
//
// # RoundTripper - Lua 类型绑定
//
// ============================================================

// Go 类型: http.RoundTripper
// Lua 类型: RoundTripper
// Metatable 名称: http.RoundTripper
// LuaValueToRoundTripper 将 Lua 值转换为 Go http.RoundTripper 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - http.RoundTripper: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRoundTripper(L *lua.LState, lv lua.LValue) http.RoundTripper {
	return converter.LuaValueToGoGeneric[http.RoundTripper](L, lv)
}

// RoundTripperToLuaValue 将 Go http.RoundTripper 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RoundTripperToLuaValue(L *lua.LState, obj http.RoundTripper) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_RoundTripper_RoundTrip(L *lua.LState) int {
	if obj := LuaValueToRoundTripper(L, L.Get(1)); obj != nil {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.RoundTrip(arg1)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'RoundTrip'")
	return 0
}

// registerRoundTripper 注册 RoundTripper 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRoundTripper(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[http.RoundTripper](L)
	L.SetField(mt, "__metatable", lua.LString("http.RoundTripper"))
	getter := map[string]func(L *lua.LState, obj http.RoundTripper) lua.LValue{
		"RoundTrip": func(L *lua.LState, obj http.RoundTripper) lua.LValue {
			return L.NewFunction(lua_RoundTripper_RoundTrip)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRoundTripper)))

	setter := map[string]func(L *lua.LState, obj http.RoundTripper, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRoundTripper)))

	// 注册构造方法
	creatorFunc := func() http.RoundTripper { return nil }
	convertFunc := RoundTripperToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RoundTripper"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[http.RoundTripper](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RoundTripper", tb)
}

// ============================================================
//
// # SameSite - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.SameSite
// Lua 类型: SameSite
// Metatable 名称: http.SameSite
// LuaValueToSameSite 将 Lua 值转换为 Go *http.SameSite 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.SameSite: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSameSite(L *lua.LState, lv lua.LValue) *http.SameSite {
	return converter.LuaValueToGoGeneric[*http.SameSite](L, lv)
}

// SameSiteToLuaValue 将 Go *http.SameSite 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SameSiteToLuaValue(L *lua.LState, obj *http.SameSite) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerSameSite 注册 SameSite 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSameSite(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.SameSite](L)
	L.SetField(mt, "__metatable", lua.LString("http.SameSite"))
	getter := map[string]func(L *lua.LState, obj *http.SameSite) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSameSite)))

	setter := map[string]func(L *lua.LState, obj *http.SameSite, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSameSite)))

	// 注册构造方法
	creatorFunc := func() *http.SameSite { return new(http.SameSite) }
	convertFunc := SameSiteToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SameSite"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.SameSite](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SameSite", tb)
}

// ============================================================
//
// # ServeMux - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.ServeMux
// Lua 类型: ServeMux
// Metatable 名称: http.ServeMux
// LuaValueToServeMux 将 Lua 值转换为 Go *http.ServeMux 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.ServeMux: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToServeMux(L *lua.LState, lv lua.LValue) *http.ServeMux {
	return converter.LuaValueToGoGeneric[*http.ServeMux](L, lv)
}

// ServeMuxToLuaValue 将 Go *http.ServeMux 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ServeMuxToLuaValue(L *lua.LState, obj *http.ServeMux) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_ServeMux_Handle(L *lua.LState) int {
	if obj := LuaValueToServeMux(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 http.Handler
		if value := LuaValueToHandler(L, L.Get(3)); value != nil {
			arg2 = value
		}

		obj.Handle(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Handle'")
	return 0
}

func lua_ServeMux_HandleFunc(L *lua.LState) int {
	if obj := LuaValueToServeMux(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 func(http.ResponseWriter, *http.Request)
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg2 = func(a1 http.ResponseWriter, a2 *http.Request) {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var arg1 = ResponseWriterToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var arg2 = RequestToLuaValue(L, a2)
				luaArgs = append(luaArgs, arg2)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.HandleFunc(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'HandleFunc'")
	return 0
}

func lua_ServeMux_Handler(L *lua.LState) int {
	if obj := LuaValueToServeMux(L, L.Get(1)); obj != nil {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.Handler(arg1)

		var lresult1 = HandlerToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LString(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Handler'")
	return 0
}

func lua_ServeMux_ServeHTTP(L *lua.LState) int {
	if obj := LuaValueToServeMux(L, L.Get(1)); obj != nil {
		var arg1 http.ResponseWriter
		if value := LuaValueToResponseWriter(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 *http.Request
		if value := LuaValueToRequest(L, L.Get(3)); value != nil {
			arg2 = value
		}

		obj.ServeHTTP(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'ServeHTTP'")
	return 0
}

// registerServeMux 注册 ServeMux 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerServeMux(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.ServeMux](L)
	L.SetField(mt, "__metatable", lua.LString("http.ServeMux"))
	getter := map[string]func(L *lua.LState, obj *http.ServeMux) lua.LValue{
		"Handle":     func(L *lua.LState, obj *http.ServeMux) lua.LValue { return L.NewFunction(lua_ServeMux_Handle) },
		"HandleFunc": func(L *lua.LState, obj *http.ServeMux) lua.LValue { return L.NewFunction(lua_ServeMux_HandleFunc) },
		"Handler":    func(L *lua.LState, obj *http.ServeMux) lua.LValue { return L.NewFunction(lua_ServeMux_Handler) },
		"ServeHTTP":  func(L *lua.LState, obj *http.ServeMux) lua.LValue { return L.NewFunction(lua_ServeMux_ServeHTTP) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToServeMux)))

	setter := map[string]func(L *lua.LState, obj *http.ServeMux, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToServeMux)))

	// 注册构造方法
	creatorFunc := func() *http.ServeMux { return new(http.ServeMux) }
	convertFunc := ServeMuxToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ServeMux"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.ServeMux](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ServeMux", tb)
}

// ============================================================
//
// # Server - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Server
// Lua 类型: Server
// Metatable 名称: http.Server
// LuaValueToServer 将 Lua 值转换为 Go *http.Server 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Server: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToServer(L *lua.LState, lv lua.LValue) *http.Server {
	return converter.LuaValueToGoGeneric[*http.Server](L, lv)
}

// ServerToLuaValue 将 Go *http.Server 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ServerToLuaValue(L *lua.LState, obj *http.Server) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Server_Addr_getter 获取 Server.Addr 字段值
// Lua 用法: local value = obj.Addr
func lua_Server_Addr_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var Addr = lua.LString(obj.Addr)
	return Addr
}

// lua_Server_Addr_setter 设置 Server.Addr 字段值
// Lua 用法: obj.Addr = value
func lua_Server_Addr_setter(L *lua.LState, obj *http.Server, index int) int {
	var Addr = (string)(lua.LVAsString(L.Get(index)))
	obj.Addr = Addr
	return 0
}

// lua_Server_BaseContext_getter 获取 Server.BaseContext 字段值
// Lua 用法: local value = obj.BaseContext
func lua_Server_BaseContext_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var BaseContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[net.Listener](L, L.Get(1))

		result1 := obj.BaseContext(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	return BaseContext
}

// lua_Server_BaseContext_setter 设置 Server.BaseContext 字段值
// Lua 用法: obj.BaseContext = value
func lua_Server_BaseContext_setter(L *lua.LState, obj *http.Server, index int) int {
	var BaseContext func(net.Listener) context.Context
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		BaseContext = func(a1 net.Listener) context.Context {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.BaseContext = BaseContext
	return 0
}

// lua_Server_ConnContext_getter 获取 Server.ConnContext 字段值
// Lua 用法: local value = obj.ConnContext
func lua_Server_ConnContext_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var ConnContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(2))

		result1 := obj.ConnContext(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	return ConnContext
}

// lua_Server_ConnContext_setter 设置 Server.ConnContext 字段值
// Lua 用法: obj.ConnContext = value
func lua_Server_ConnContext_setter(L *lua.LState, obj *http.Server, index int) int {
	var ConnContext func(context.Context, net.Conn) context.Context
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		ConnContext = func(a1 context.Context, a2 net.Conn) context.Context {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoGenericToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.ConnContext = ConnContext
	return 0
}

// lua_Server_ConnState_getter 获取 Server.ConnState 字段值
// Lua 用法: local value = obj.ConnState
func lua_Server_ConnState_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var ConnState = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(1))
		var arg2 = (http.ConnState)(lua.LVAsNumber(L.Get(2)))

		obj.ConnState(arg1, arg2)

		return 0
	})
	return ConnState
}

// lua_Server_ConnState_setter 设置 Server.ConnState 字段值
// Lua 用法: obj.ConnState = value
func lua_Server_ConnState_setter(L *lua.LState, obj *http.Server, index int) int {
	var ConnState func(net.Conn, http.ConnState)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		ConnState = func(a1 net.Conn, a2 http.ConnState) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LNumber(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	obj.ConnState = ConnState
	return 0
}

// lua_Server_DisableGeneralOptionsHandler_getter 获取 Server.DisableGeneralOptionsHandler 字段值
// Lua 用法: local value = obj.DisableGeneralOptionsHandler
func lua_Server_DisableGeneralOptionsHandler_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var DisableGeneralOptionsHandler = lua.LBool(obj.DisableGeneralOptionsHandler)
	return DisableGeneralOptionsHandler
}

// lua_Server_DisableGeneralOptionsHandler_setter 设置 Server.DisableGeneralOptionsHandler 字段值
// Lua 用法: obj.DisableGeneralOptionsHandler = value
func lua_Server_DisableGeneralOptionsHandler_setter(L *lua.LState, obj *http.Server, index int) int {
	var DisableGeneralOptionsHandler = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableGeneralOptionsHandler = DisableGeneralOptionsHandler
	return 0
}

// lua_Server_ErrorLog_getter 获取 Server.ErrorLog 字段值
// Lua 用法: local value = obj.ErrorLog
func lua_Server_ErrorLog_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var ErrorLog = converter.GoGenericToLuaValue(L, obj.ErrorLog)
	return ErrorLog
}

// lua_Server_ErrorLog_setter 设置 Server.ErrorLog 字段值
// Lua 用法: obj.ErrorLog = value
func lua_Server_ErrorLog_setter(L *lua.LState, obj *http.Server, index int) int {
	var ErrorLog = converter.LuaValueToGoGeneric[*log.Logger](L, L.Get(index))
	obj.ErrorLog = ErrorLog
	return 0
}

// lua_Server_HTTP2_getter 获取 Server.HTTP2 字段值
// Lua 用法: local value = obj.HTTP2
func lua_Server_HTTP2_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var HTTP2 = HTTP2ConfigToLuaValue(L, obj.HTTP2)
	return HTTP2
}

// lua_Server_HTTP2_setter 设置 Server.HTTP2 字段值
// Lua 用法: obj.HTTP2 = value
func lua_Server_HTTP2_setter(L *lua.LState, obj *http.Server, index int) int {
	var HTTP2 *http.HTTP2Config
	if value := LuaValueToHTTP2Config(L, L.Get(index)); value != nil {
		HTTP2 = value
	}
	obj.HTTP2 = HTTP2
	return 0
}

// lua_Server_Handler_getter 获取 Server.Handler 字段值
// Lua 用法: local value = obj.Handler
func lua_Server_Handler_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var Handler = HandlerToLuaValue(L, obj.Handler)
	return Handler
}

// lua_Server_Handler_setter 设置 Server.Handler 字段值
// Lua 用法: obj.Handler = value
func lua_Server_Handler_setter(L *lua.LState, obj *http.Server, index int) int {
	var Handler http.Handler
	if value := LuaValueToHandler(L, L.Get(index)); value != nil {
		Handler = value
	}
	obj.Handler = Handler
	return 0
}

// lua_Server_IdleTimeout_getter 获取 Server.IdleTimeout 字段值
// Lua 用法: local value = obj.IdleTimeout
func lua_Server_IdleTimeout_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var IdleTimeout = lua.LNumber(obj.IdleTimeout)
	return IdleTimeout
}

// lua_Server_IdleTimeout_setter 设置 Server.IdleTimeout 字段值
// Lua 用法: obj.IdleTimeout = value
func lua_Server_IdleTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var IdleTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.IdleTimeout = IdleTimeout
	return 0
}

// lua_Server_MaxHeaderBytes_getter 获取 Server.MaxHeaderBytes 字段值
// Lua 用法: local value = obj.MaxHeaderBytes
func lua_Server_MaxHeaderBytes_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var MaxHeaderBytes = lua.LNumber(obj.MaxHeaderBytes)
	return MaxHeaderBytes
}

// lua_Server_MaxHeaderBytes_setter 设置 Server.MaxHeaderBytes 字段值
// Lua 用法: obj.MaxHeaderBytes = value
func lua_Server_MaxHeaderBytes_setter(L *lua.LState, obj *http.Server, index int) int {
	var MaxHeaderBytes = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxHeaderBytes = MaxHeaderBytes
	return 0
}

// lua_Server_Protocols_getter 获取 Server.Protocols 字段值
// Lua 用法: local value = obj.Protocols
func lua_Server_Protocols_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var Protocols = ProtocolsToLuaValue(L, obj.Protocols)
	return Protocols
}

// lua_Server_Protocols_setter 设置 Server.Protocols 字段值
// Lua 用法: obj.Protocols = value
func lua_Server_Protocols_setter(L *lua.LState, obj *http.Server, index int) int {
	var Protocols *http.Protocols
	if value := LuaValueToProtocols(L, L.Get(index)); value != nil {
		Protocols = value
	}
	obj.Protocols = Protocols
	return 0
}

// lua_Server_ReadHeaderTimeout_getter 获取 Server.ReadHeaderTimeout 字段值
// Lua 用法: local value = obj.ReadHeaderTimeout
func lua_Server_ReadHeaderTimeout_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var ReadHeaderTimeout = lua.LNumber(obj.ReadHeaderTimeout)
	return ReadHeaderTimeout
}

// lua_Server_ReadHeaderTimeout_setter 设置 Server.ReadHeaderTimeout 字段值
// Lua 用法: obj.ReadHeaderTimeout = value
func lua_Server_ReadHeaderTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var ReadHeaderTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ReadHeaderTimeout = ReadHeaderTimeout
	return 0
}

// lua_Server_ReadTimeout_getter 获取 Server.ReadTimeout 字段值
// Lua 用法: local value = obj.ReadTimeout
func lua_Server_ReadTimeout_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var ReadTimeout = lua.LNumber(obj.ReadTimeout)
	return ReadTimeout
}

// lua_Server_ReadTimeout_setter 设置 Server.ReadTimeout 字段值
// Lua 用法: obj.ReadTimeout = value
func lua_Server_ReadTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var ReadTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ReadTimeout = ReadTimeout
	return 0
}

// lua_Server_TLSConfig_getter 获取 Server.TLSConfig 字段值
// Lua 用法: local value = obj.TLSConfig
func lua_Server_TLSConfig_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var TLSConfig = converter.GoGenericToLuaValue(L, obj.TLSConfig)
	return TLSConfig
}

// lua_Server_TLSConfig_setter 设置 Server.TLSConfig 字段值
// Lua 用法: obj.TLSConfig = value
func lua_Server_TLSConfig_setter(L *lua.LState, obj *http.Server, index int) int {
	var TLSConfig = converter.LuaValueToGoGeneric[*tls.Config](L, L.Get(index))
	obj.TLSConfig = TLSConfig
	return 0
}

// lua_Server_TLSNextProto_getter 获取 Server.TLSNextProto 字段值
// Lua 用法: local value = obj.TLSNextProto
func lua_Server_TLSNextProto_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var TLSNextProto = converter.GoGenericToLuaValue(L, obj.TLSNextProto)
	return TLSNextProto
}

// lua_Server_TLSNextProto_setter 设置 Server.TLSNextProto 字段值
// Lua 用法: obj.TLSNextProto = value
func lua_Server_TLSNextProto_setter(L *lua.LState, obj *http.Server, index int) int {
	var TLSNextProto = converter.LuaValueToGoGeneric[map[string]func(*http.Server, *tls.Conn, http.Handler)](L, L.Get(index))
	obj.TLSNextProto = TLSNextProto
	return 0
}

// lua_Server_WriteTimeout_getter 获取 Server.WriteTimeout 字段值
// Lua 用法: local value = obj.WriteTimeout
func lua_Server_WriteTimeout_getter(L *lua.LState, obj *http.Server) lua.LValue {
	var WriteTimeout = lua.LNumber(obj.WriteTimeout)
	return WriteTimeout
}

// lua_Server_WriteTimeout_setter 设置 Server.WriteTimeout 字段值
// Lua 用法: obj.WriteTimeout = value
func lua_Server_WriteTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var WriteTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WriteTimeout = WriteTimeout
	return 0
}

func lua_Server_Close(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_Server_ListenAndServe(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {

		result1 := obj.ListenAndServe()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ListenAndServe'")
	return 0
}

func lua_Server_ListenAndServeTLS(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.ListenAndServeTLS(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ListenAndServeTLS'")
	return 0
}

func lua_Server_RegisterOnShutdown(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 func()
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func() {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
				luaArgs := []lua.LValue{}
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.RegisterOnShutdown(arg1)

		return 0
	}
	L.ArgError(1, "does not 'RegisterOnShutdown'")
	return 0
}

func lua_Server_Serve(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[net.Listener](L, L.Get(2))

		result1 := obj.Serve(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Serve'")
	return 0
}

func lua_Server_ServeTLS(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[net.Listener](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.ServeTLS(arg1, arg2, arg3)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ServeTLS'")
	return 0
}

func lua_Server_SetKeepAlivesEnabled(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetKeepAlivesEnabled(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetKeepAlivesEnabled'")
	return 0
}

func lua_Server_Shutdown(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))

		result1 := obj.Shutdown(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Shutdown'")
	return 0
}

// registerServer 注册 Server 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerServer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Server](L)
	L.SetField(mt, "__metatable", lua.LString("http.Server"))
	getter := map[string]func(L *lua.LState, obj *http.Server) lua.LValue{
		"Addr":                         lua_Server_Addr_getter,
		"BaseContext":                  lua_Server_BaseContext_getter,
		"ConnContext":                  lua_Server_ConnContext_getter,
		"ConnState":                    lua_Server_ConnState_getter,
		"DisableGeneralOptionsHandler": lua_Server_DisableGeneralOptionsHandler_getter,
		"ErrorLog":                     lua_Server_ErrorLog_getter,
		"HTTP2":                        lua_Server_HTTP2_getter,
		"Handler":                      lua_Server_Handler_getter,
		"IdleTimeout":                  lua_Server_IdleTimeout_getter,
		"MaxHeaderBytes":               lua_Server_MaxHeaderBytes_getter,
		"Protocols":                    lua_Server_Protocols_getter,
		"ReadHeaderTimeout":            lua_Server_ReadHeaderTimeout_getter,
		"ReadTimeout":                  lua_Server_ReadTimeout_getter,
		"TLSConfig":                    lua_Server_TLSConfig_getter,
		"TLSNextProto":                 lua_Server_TLSNextProto_getter,
		"WriteTimeout":                 lua_Server_WriteTimeout_getter,
		"Close":                        func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_Close) },
		"ListenAndServe":               func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_ListenAndServe) },
		"ListenAndServeTLS":            func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_ListenAndServeTLS) },
		"RegisterOnShutdown":           func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_RegisterOnShutdown) },
		"Serve":                        func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_Serve) },
		"ServeTLS":                     func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_ServeTLS) },
		"SetKeepAlivesEnabled": func(L *lua.LState, obj *http.Server) lua.LValue {
			return L.NewFunction(lua_Server_SetKeepAlivesEnabled)
		},
		"Shutdown": func(L *lua.LState, obj *http.Server) lua.LValue { return L.NewFunction(lua_Server_Shutdown) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToServer)))

	setter := map[string]func(L *lua.LState, obj *http.Server, idx int) int{
		"Addr":                         lua_Server_Addr_setter,
		"BaseContext":                  lua_Server_BaseContext_setter,
		"ConnContext":                  lua_Server_ConnContext_setter,
		"ConnState":                    lua_Server_ConnState_setter,
		"DisableGeneralOptionsHandler": lua_Server_DisableGeneralOptionsHandler_setter,
		"ErrorLog":                     lua_Server_ErrorLog_setter,
		"HTTP2":                        lua_Server_HTTP2_setter,
		"Handler":                      lua_Server_Handler_setter,
		"IdleTimeout":                  lua_Server_IdleTimeout_setter,
		"MaxHeaderBytes":               lua_Server_MaxHeaderBytes_setter,
		"Protocols":                    lua_Server_Protocols_setter,
		"ReadHeaderTimeout":            lua_Server_ReadHeaderTimeout_setter,
		"ReadTimeout":                  lua_Server_ReadTimeout_setter,
		"TLSConfig":                    lua_Server_TLSConfig_setter,
		"TLSNextProto":                 lua_Server_TLSNextProto_setter,
		"WriteTimeout":                 lua_Server_WriteTimeout_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToServer)))

	// 注册构造方法
	creatorFunc := func() *http.Server { return new(http.Server) }
	convertFunc := ServerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Server"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Server](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Server", tb)
}

// ============================================================
//
// # Transport - Lua 类型绑定
//
// ============================================================

// Go 类型: *http.Transport
// Lua 类型: Transport
// Metatable 名称: http.Transport
// LuaValueToTransport 将 Lua 值转换为 Go *http.Transport 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Transport: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTransport(L *lua.LState, lv lua.LValue) *http.Transport {
	return converter.LuaValueToGoGeneric[*http.Transport](L, lv)
}

// TransportToLuaValue 将 Go *http.Transport 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TransportToLuaValue(L *lua.LState, obj *http.Transport) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Transport_Dial_getter 获取 Transport.Dial 字段值
// Lua 用法: local value = obj.Dial
func lua_Transport_Dial_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var Dial = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Dial(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return Dial
}

// lua_Transport_Dial_setter 设置 Transport.Dial 字段值
// Lua 用法: obj.Dial = value
func lua_Transport_Dial_setter(L *lua.LState, obj *http.Transport, index int) int {
	var Dial func(string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Dial = func(a1 string, a2 string) (net.Conn, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.Dial = Dial
	return 0
}

// lua_Transport_DialContext_getter 获取 Transport.DialContext 字段值
// Lua 用法: local value = obj.DialContext
func lua_Transport_DialContext_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var DialContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.DialContext(arg1, arg2, arg3)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return DialContext
}

// lua_Transport_DialContext_setter 设置 Transport.DialContext 字段值
// Lua 用法: obj.DialContext = value
func lua_Transport_DialContext_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialContext func(context.Context, string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		DialContext = func(a1 context.Context, a2 string, a3 string) (net.Conn, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialContext = DialContext
	return 0
}

// lua_Transport_DialTLS_getter 获取 Transport.DialTLS 字段值
// Lua 用法: local value = obj.DialTLS
func lua_Transport_DialTLS_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var DialTLS = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.DialTLS(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return DialTLS
}

// lua_Transport_DialTLS_setter 设置 Transport.DialTLS 字段值
// Lua 用法: obj.DialTLS = value
func lua_Transport_DialTLS_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialTLS func(string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		DialTLS = func(a1 string, a2 string) (net.Conn, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialTLS = DialTLS
	return 0
}

// lua_Transport_DialTLSContext_getter 获取 Transport.DialTLSContext 字段值
// Lua 用法: local value = obj.DialTLSContext
func lua_Transport_DialTLSContext_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var DialTLSContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.DialTLSContext(arg1, arg2, arg3)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return DialTLSContext
}

// lua_Transport_DialTLSContext_setter 设置 Transport.DialTLSContext 字段值
// Lua 用法: obj.DialTLSContext = value
func lua_Transport_DialTLSContext_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialTLSContext func(context.Context, string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		DialTLSContext = func(a1 context.Context, a2 string, a3 string) (net.Conn, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[net.Conn](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialTLSContext = DialTLSContext
	return 0
}

// lua_Transport_DisableCompression_getter 获取 Transport.DisableCompression 字段值
// Lua 用法: local value = obj.DisableCompression
func lua_Transport_DisableCompression_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var DisableCompression = lua.LBool(obj.DisableCompression)
	return DisableCompression
}

// lua_Transport_DisableCompression_setter 设置 Transport.DisableCompression 字段值
// Lua 用法: obj.DisableCompression = value
func lua_Transport_DisableCompression_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DisableCompression = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableCompression = DisableCompression
	return 0
}

// lua_Transport_DisableKeepAlives_getter 获取 Transport.DisableKeepAlives 字段值
// Lua 用法: local value = obj.DisableKeepAlives
func lua_Transport_DisableKeepAlives_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var DisableKeepAlives = lua.LBool(obj.DisableKeepAlives)
	return DisableKeepAlives
}

// lua_Transport_DisableKeepAlives_setter 设置 Transport.DisableKeepAlives 字段值
// Lua 用法: obj.DisableKeepAlives = value
func lua_Transport_DisableKeepAlives_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DisableKeepAlives = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableKeepAlives = DisableKeepAlives
	return 0
}

// lua_Transport_ExpectContinueTimeout_getter 获取 Transport.ExpectContinueTimeout 字段值
// Lua 用法: local value = obj.ExpectContinueTimeout
func lua_Transport_ExpectContinueTimeout_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var ExpectContinueTimeout = lua.LNumber(obj.ExpectContinueTimeout)
	return ExpectContinueTimeout
}

// lua_Transport_ExpectContinueTimeout_setter 设置 Transport.ExpectContinueTimeout 字段值
// Lua 用法: obj.ExpectContinueTimeout = value
func lua_Transport_ExpectContinueTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ExpectContinueTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ExpectContinueTimeout = ExpectContinueTimeout
	return 0
}

// lua_Transport_ForceAttemptHTTP2_getter 获取 Transport.ForceAttemptHTTP2 字段值
// Lua 用法: local value = obj.ForceAttemptHTTP2
func lua_Transport_ForceAttemptHTTP2_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var ForceAttemptHTTP2 = lua.LBool(obj.ForceAttemptHTTP2)
	return ForceAttemptHTTP2
}

// lua_Transport_ForceAttemptHTTP2_setter 设置 Transport.ForceAttemptHTTP2 字段值
// Lua 用法: obj.ForceAttemptHTTP2 = value
func lua_Transport_ForceAttemptHTTP2_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ForceAttemptHTTP2 = (bool)(lua.LVAsBool(L.Get(index)))
	obj.ForceAttemptHTTP2 = ForceAttemptHTTP2
	return 0
}

// lua_Transport_GetProxyConnectHeader_getter 获取 Transport.GetProxyConnectHeader 字段值
// Lua 用法: local value = obj.GetProxyConnectHeader
func lua_Transport_GetProxyConnectHeader_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var GetProxyConnectHeader = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(2))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.GetProxyConnectHeader(arg1, arg2, arg3)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return GetProxyConnectHeader
}

// lua_Transport_GetProxyConnectHeader_setter 设置 Transport.GetProxyConnectHeader 字段值
// Lua 用法: obj.GetProxyConnectHeader = value
func lua_Transport_GetProxyConnectHeader_setter(L *lua.LState, obj *http.Transport, index int) int {
	var GetProxyConnectHeader func(context.Context, *url.URL, string) (http.Header, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		GetProxyConnectHeader = func(a1 context.Context, a2 *url.URL, a3 string) (http.Header, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoGenericToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[http.Header](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.GetProxyConnectHeader = GetProxyConnectHeader
	return 0
}

// lua_Transport_HTTP2_getter 获取 Transport.HTTP2 字段值
// Lua 用法: local value = obj.HTTP2
func lua_Transport_HTTP2_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var HTTP2 = HTTP2ConfigToLuaValue(L, obj.HTTP2)
	return HTTP2
}

// lua_Transport_HTTP2_setter 设置 Transport.HTTP2 字段值
// Lua 用法: obj.HTTP2 = value
func lua_Transport_HTTP2_setter(L *lua.LState, obj *http.Transport, index int) int {
	var HTTP2 *http.HTTP2Config
	if value := LuaValueToHTTP2Config(L, L.Get(index)); value != nil {
		HTTP2 = value
	}
	obj.HTTP2 = HTTP2
	return 0
}

// lua_Transport_IdleConnTimeout_getter 获取 Transport.IdleConnTimeout 字段值
// Lua 用法: local value = obj.IdleConnTimeout
func lua_Transport_IdleConnTimeout_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var IdleConnTimeout = lua.LNumber(obj.IdleConnTimeout)
	return IdleConnTimeout
}

// lua_Transport_IdleConnTimeout_setter 设置 Transport.IdleConnTimeout 字段值
// Lua 用法: obj.IdleConnTimeout = value
func lua_Transport_IdleConnTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var IdleConnTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.IdleConnTimeout = IdleConnTimeout
	return 0
}

// lua_Transport_MaxConnsPerHost_getter 获取 Transport.MaxConnsPerHost 字段值
// Lua 用法: local value = obj.MaxConnsPerHost
func lua_Transport_MaxConnsPerHost_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var MaxConnsPerHost = lua.LNumber(obj.MaxConnsPerHost)
	return MaxConnsPerHost
}

// lua_Transport_MaxConnsPerHost_setter 设置 Transport.MaxConnsPerHost 字段值
// Lua 用法: obj.MaxConnsPerHost = value
func lua_Transport_MaxConnsPerHost_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxConnsPerHost = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxConnsPerHost = MaxConnsPerHost
	return 0
}

// lua_Transport_MaxIdleConns_getter 获取 Transport.MaxIdleConns 字段值
// Lua 用法: local value = obj.MaxIdleConns
func lua_Transport_MaxIdleConns_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var MaxIdleConns = lua.LNumber(obj.MaxIdleConns)
	return MaxIdleConns
}

// lua_Transport_MaxIdleConns_setter 设置 Transport.MaxIdleConns 字段值
// Lua 用法: obj.MaxIdleConns = value
func lua_Transport_MaxIdleConns_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxIdleConns = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxIdleConns = MaxIdleConns
	return 0
}

// lua_Transport_MaxIdleConnsPerHost_getter 获取 Transport.MaxIdleConnsPerHost 字段值
// Lua 用法: local value = obj.MaxIdleConnsPerHost
func lua_Transport_MaxIdleConnsPerHost_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var MaxIdleConnsPerHost = lua.LNumber(obj.MaxIdleConnsPerHost)
	return MaxIdleConnsPerHost
}

// lua_Transport_MaxIdleConnsPerHost_setter 设置 Transport.MaxIdleConnsPerHost 字段值
// Lua 用法: obj.MaxIdleConnsPerHost = value
func lua_Transport_MaxIdleConnsPerHost_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxIdleConnsPerHost = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxIdleConnsPerHost = MaxIdleConnsPerHost
	return 0
}

// lua_Transport_MaxResponseHeaderBytes_getter 获取 Transport.MaxResponseHeaderBytes 字段值
// Lua 用法: local value = obj.MaxResponseHeaderBytes
func lua_Transport_MaxResponseHeaderBytes_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var MaxResponseHeaderBytes = lua.LNumber(obj.MaxResponseHeaderBytes)
	return MaxResponseHeaderBytes
}

// lua_Transport_MaxResponseHeaderBytes_setter 设置 Transport.MaxResponseHeaderBytes 字段值
// Lua 用法: obj.MaxResponseHeaderBytes = value
func lua_Transport_MaxResponseHeaderBytes_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxResponseHeaderBytes = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.MaxResponseHeaderBytes = MaxResponseHeaderBytes
	return 0
}

// lua_Transport_OnProxyConnectResponse_getter 获取 Transport.OnProxyConnectResponse 字段值
// Lua 用法: local value = obj.OnProxyConnectResponse
func lua_Transport_OnProxyConnectResponse_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var OnProxyConnectResponse = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(2))
		var arg3 *http.Request
		if value := LuaValueToRequest(L, L.Get(3)); value != nil {
			arg3 = value
		}
		var arg4 *http.Response
		if value := LuaValueToResponse(L, L.Get(4)); value != nil {
			arg4 = value
		}

		result1 := obj.OnProxyConnectResponse(arg1, arg2, arg3, arg4)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return OnProxyConnectResponse
}

// lua_Transport_OnProxyConnectResponse_setter 设置 Transport.OnProxyConnectResponse 字段值
// Lua 用法: obj.OnProxyConnectResponse = value
func lua_Transport_OnProxyConnectResponse_setter(L *lua.LState, obj *http.Transport, index int) int {
	var OnProxyConnectResponse func(context.Context, *url.URL, *http.Request, *http.Response) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		OnProxyConnectResponse = func(a1 context.Context, a2 *url.URL, a3 *http.Request, a4 *http.Response) error {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoGenericToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = RequestToLuaValue(L, a3)
			luaArgs = append(luaArgs, arg3)
			var arg4 = ResponseToLuaValue(L, a4)
			luaArgs = append(luaArgs, arg4)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.OnProxyConnectResponse = OnProxyConnectResponse
	return 0
}

// lua_Transport_Protocols_getter 获取 Transport.Protocols 字段值
// Lua 用法: local value = obj.Protocols
func lua_Transport_Protocols_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var Protocols = ProtocolsToLuaValue(L, obj.Protocols)
	return Protocols
}

// lua_Transport_Protocols_setter 设置 Transport.Protocols 字段值
// Lua 用法: obj.Protocols = value
func lua_Transport_Protocols_setter(L *lua.LState, obj *http.Transport, index int) int {
	var Protocols *http.Protocols
	if value := LuaValueToProtocols(L, L.Get(index)); value != nil {
		Protocols = value
	}
	obj.Protocols = Protocols
	return 0
}

// lua_Transport_Proxy_getter 获取 Transport.Proxy 字段值
// Lua 用法: local value = obj.Proxy
func lua_Transport_Proxy_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var Proxy = L.NewFunction(func(L *lua.LState) int {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.Proxy(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return Proxy
}

// lua_Transport_Proxy_setter 设置 Transport.Proxy 字段值
// Lua 用法: obj.Proxy = value
func lua_Transport_Proxy_setter(L *lua.LState, obj *http.Transport, index int) int {
	var Proxy func(*http.Request) (*url.URL, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Proxy = func(a1 *http.Request) (*url.URL, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = RequestToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.Proxy = Proxy
	return 0
}

// lua_Transport_ProxyConnectHeader_getter 获取 Transport.ProxyConnectHeader 字段值
// Lua 用法: local value = obj.ProxyConnectHeader
func lua_Transport_ProxyConnectHeader_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var ProxyConnectHeader = converter.GoGenericToLuaValue(L, obj.ProxyConnectHeader)
	return ProxyConnectHeader
}

// lua_Transport_ProxyConnectHeader_setter 设置 Transport.ProxyConnectHeader 字段值
// Lua 用法: obj.ProxyConnectHeader = value
func lua_Transport_ProxyConnectHeader_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ProxyConnectHeader = converter.LuaValueToGoGeneric[http.Header](L, L.Get(index))
	obj.ProxyConnectHeader = ProxyConnectHeader
	return 0
}

// lua_Transport_ReadBufferSize_getter 获取 Transport.ReadBufferSize 字段值
// Lua 用法: local value = obj.ReadBufferSize
func lua_Transport_ReadBufferSize_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var ReadBufferSize = lua.LNumber(obj.ReadBufferSize)
	return ReadBufferSize
}

// lua_Transport_ReadBufferSize_setter 设置 Transport.ReadBufferSize 字段值
// Lua 用法: obj.ReadBufferSize = value
func lua_Transport_ReadBufferSize_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ReadBufferSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ReadBufferSize = ReadBufferSize
	return 0
}

// lua_Transport_ResponseHeaderTimeout_getter 获取 Transport.ResponseHeaderTimeout 字段值
// Lua 用法: local value = obj.ResponseHeaderTimeout
func lua_Transport_ResponseHeaderTimeout_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var ResponseHeaderTimeout = lua.LNumber(obj.ResponseHeaderTimeout)
	return ResponseHeaderTimeout
}

// lua_Transport_ResponseHeaderTimeout_setter 设置 Transport.ResponseHeaderTimeout 字段值
// Lua 用法: obj.ResponseHeaderTimeout = value
func lua_Transport_ResponseHeaderTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ResponseHeaderTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ResponseHeaderTimeout = ResponseHeaderTimeout
	return 0
}

// lua_Transport_TLSClientConfig_getter 获取 Transport.TLSClientConfig 字段值
// Lua 用法: local value = obj.TLSClientConfig
func lua_Transport_TLSClientConfig_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var TLSClientConfig = converter.GoGenericToLuaValue(L, obj.TLSClientConfig)
	return TLSClientConfig
}

// lua_Transport_TLSClientConfig_setter 设置 Transport.TLSClientConfig 字段值
// Lua 用法: obj.TLSClientConfig = value
func lua_Transport_TLSClientConfig_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSClientConfig = converter.LuaValueToGoGeneric[*tls.Config](L, L.Get(index))
	obj.TLSClientConfig = TLSClientConfig
	return 0
}

// lua_Transport_TLSHandshakeTimeout_getter 获取 Transport.TLSHandshakeTimeout 字段值
// Lua 用法: local value = obj.TLSHandshakeTimeout
func lua_Transport_TLSHandshakeTimeout_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var TLSHandshakeTimeout = lua.LNumber(obj.TLSHandshakeTimeout)
	return TLSHandshakeTimeout
}

// lua_Transport_TLSHandshakeTimeout_setter 设置 Transport.TLSHandshakeTimeout 字段值
// Lua 用法: obj.TLSHandshakeTimeout = value
func lua_Transport_TLSHandshakeTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSHandshakeTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.TLSHandshakeTimeout = TLSHandshakeTimeout
	return 0
}

// lua_Transport_TLSNextProto_getter 获取 Transport.TLSNextProto 字段值
// Lua 用法: local value = obj.TLSNextProto
func lua_Transport_TLSNextProto_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var TLSNextProto = converter.GoGenericToLuaValue(L, obj.TLSNextProto)
	return TLSNextProto
}

// lua_Transport_TLSNextProto_setter 设置 Transport.TLSNextProto 字段值
// Lua 用法: obj.TLSNextProto = value
func lua_Transport_TLSNextProto_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSNextProto = converter.LuaValueToGoGeneric[map[string]func(string, *tls.Conn) http.RoundTripper](L, L.Get(index))
	obj.TLSNextProto = TLSNextProto
	return 0
}

// lua_Transport_WriteBufferSize_getter 获取 Transport.WriteBufferSize 字段值
// Lua 用法: local value = obj.WriteBufferSize
func lua_Transport_WriteBufferSize_getter(L *lua.LState, obj *http.Transport) lua.LValue {
	var WriteBufferSize = lua.LNumber(obj.WriteBufferSize)
	return WriteBufferSize
}

// lua_Transport_WriteBufferSize_setter 设置 Transport.WriteBufferSize 字段值
// Lua 用法: obj.WriteBufferSize = value
func lua_Transport_WriteBufferSize_setter(L *lua.LState, obj *http.Transport, index int) int {
	var WriteBufferSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.WriteBufferSize = WriteBufferSize
	return 0
}

func lua_Transport_CancelRequest(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(2)); value != nil {
			arg1 = value
		}

		obj.CancelRequest(arg1)

		return 0
	}
	L.ArgError(1, "does not 'CancelRequest'")
	return 0
}

func lua_Transport_Clone(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {

		result1 := obj.Clone()

		var lresult1 = TransportToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Clone'")
	return 0
}

func lua_Transport_CloseIdleConnections(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {

		obj.CloseIdleConnections()

		return 0
	}
	L.ArgError(1, "does not 'CloseIdleConnections'")
	return 0
}

func lua_Transport_RegisterProtocol(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 http.RoundTripper
		if value := LuaValueToRoundTripper(L, L.Get(3)); value != nil {
			arg2 = value
		}

		obj.RegisterProtocol(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RegisterProtocol'")
	return 0
}

func lua_Transport_RoundTrip(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.RoundTrip(arg1)

		var lresult1 = ResponseToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'RoundTrip'")
	return 0
}

// registerTransport 注册 Transport 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTransport(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*http.Transport](L)
	L.SetField(mt, "__metatable", lua.LString("http.Transport"))
	getter := map[string]func(L *lua.LState, obj *http.Transport) lua.LValue{
		"Dial":                   lua_Transport_Dial_getter,
		"DialContext":            lua_Transport_DialContext_getter,
		"DialTLS":                lua_Transport_DialTLS_getter,
		"DialTLSContext":         lua_Transport_DialTLSContext_getter,
		"DisableCompression":     lua_Transport_DisableCompression_getter,
		"DisableKeepAlives":      lua_Transport_DisableKeepAlives_getter,
		"ExpectContinueTimeout":  lua_Transport_ExpectContinueTimeout_getter,
		"ForceAttemptHTTP2":      lua_Transport_ForceAttemptHTTP2_getter,
		"GetProxyConnectHeader":  lua_Transport_GetProxyConnectHeader_getter,
		"HTTP2":                  lua_Transport_HTTP2_getter,
		"IdleConnTimeout":        lua_Transport_IdleConnTimeout_getter,
		"MaxConnsPerHost":        lua_Transport_MaxConnsPerHost_getter,
		"MaxIdleConns":           lua_Transport_MaxIdleConns_getter,
		"MaxIdleConnsPerHost":    lua_Transport_MaxIdleConnsPerHost_getter,
		"MaxResponseHeaderBytes": lua_Transport_MaxResponseHeaderBytes_getter,
		"OnProxyConnectResponse": lua_Transport_OnProxyConnectResponse_getter,
		"Protocols":              lua_Transport_Protocols_getter,
		"Proxy":                  lua_Transport_Proxy_getter,
		"ProxyConnectHeader":     lua_Transport_ProxyConnectHeader_getter,
		"ReadBufferSize":         lua_Transport_ReadBufferSize_getter,
		"ResponseHeaderTimeout":  lua_Transport_ResponseHeaderTimeout_getter,
		"TLSClientConfig":        lua_Transport_TLSClientConfig_getter,
		"TLSHandshakeTimeout":    lua_Transport_TLSHandshakeTimeout_getter,
		"TLSNextProto":           lua_Transport_TLSNextProto_getter,
		"WriteBufferSize":        lua_Transport_WriteBufferSize_getter,
		"CancelRequest":          func(L *lua.LState, obj *http.Transport) lua.LValue { return L.NewFunction(lua_Transport_CancelRequest) },
		"Clone":                  func(L *lua.LState, obj *http.Transport) lua.LValue { return L.NewFunction(lua_Transport_Clone) },
		"CloseIdleConnections": func(L *lua.LState, obj *http.Transport) lua.LValue {
			return L.NewFunction(lua_Transport_CloseIdleConnections)
		},
		"RegisterProtocol": func(L *lua.LState, obj *http.Transport) lua.LValue {
			return L.NewFunction(lua_Transport_RegisterProtocol)
		},
		"RoundTrip": func(L *lua.LState, obj *http.Transport) lua.LValue { return L.NewFunction(lua_Transport_RoundTrip) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTransport)))

	setter := map[string]func(L *lua.LState, obj *http.Transport, idx int) int{
		"Dial":                   lua_Transport_Dial_setter,
		"DialContext":            lua_Transport_DialContext_setter,
		"DialTLS":                lua_Transport_DialTLS_setter,
		"DialTLSContext":         lua_Transport_DialTLSContext_setter,
		"DisableCompression":     lua_Transport_DisableCompression_setter,
		"DisableKeepAlives":      lua_Transport_DisableKeepAlives_setter,
		"ExpectContinueTimeout":  lua_Transport_ExpectContinueTimeout_setter,
		"ForceAttemptHTTP2":      lua_Transport_ForceAttemptHTTP2_setter,
		"GetProxyConnectHeader":  lua_Transport_GetProxyConnectHeader_setter,
		"HTTP2":                  lua_Transport_HTTP2_setter,
		"IdleConnTimeout":        lua_Transport_IdleConnTimeout_setter,
		"MaxConnsPerHost":        lua_Transport_MaxConnsPerHost_setter,
		"MaxIdleConns":           lua_Transport_MaxIdleConns_setter,
		"MaxIdleConnsPerHost":    lua_Transport_MaxIdleConnsPerHost_setter,
		"MaxResponseHeaderBytes": lua_Transport_MaxResponseHeaderBytes_setter,
		"OnProxyConnectResponse": lua_Transport_OnProxyConnectResponse_setter,
		"Protocols":              lua_Transport_Protocols_setter,
		"Proxy":                  lua_Transport_Proxy_setter,
		"ProxyConnectHeader":     lua_Transport_ProxyConnectHeader_setter,
		"ReadBufferSize":         lua_Transport_ReadBufferSize_setter,
		"ResponseHeaderTimeout":  lua_Transport_ResponseHeaderTimeout_setter,
		"TLSClientConfig":        lua_Transport_TLSClientConfig_setter,
		"TLSHandshakeTimeout":    lua_Transport_TLSHandshakeTimeout_setter,
		"TLSNextProto":           lua_Transport_TLSNextProto_setter,
		"WriteBufferSize":        lua_Transport_WriteBufferSize_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTransport)))

	// 注册构造方法
	creatorFunc := func() *http.Transport { return new(http.Transport) }
	convertFunc := TransportToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Transport"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*http.Transport](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Transport", tb)
}

func lua_AllowQuerySemicolons(L *lua.LState) int {
	var arg1 http.Handler
	if value := LuaValueToHandler(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := http.AllowQuerySemicolons(arg1)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_CanonicalHeaderKey(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := http.CanonicalHeaderKey(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_DetectContentType(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := http.DetectContentType(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Error(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	http.Error(arg1, arg2, arg3)

	return 0
}

func lua_FS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(1))

	result1 := http.FS(arg1)

	var lresult1 = FileSystemToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_FileServer(L *lua.LState) int {
	var arg1 http.FileSystem
	if value := LuaValueToFileSystem(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := http.FileServer(arg1)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_FileServerFS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(1))

	result1 := http.FileServerFS(arg1)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Get(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := http.Get(arg1)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Handle(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 http.Handler
	if value := LuaValueToHandler(L, L.Get(2)); value != nil {
		arg2 = value
	}

	http.Handle(arg1, arg2)

	return 0
}

func lua_HandleFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(http.ResponseWriter, *http.Request)
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 http.ResponseWriter, a2 *http.Request) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = ResponseWriterToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = RequestToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}

	http.HandleFunc(arg1, arg2)

	return 0
}

func lua_Head(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := http.Head(arg1)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenAndServe(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 http.Handler
	if value := LuaValueToHandler(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := http.ListenAndServe(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_ListenAndServeTLS(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 http.Handler
	if value := LuaValueToHandler(L, L.Get(4)); value != nil {
		arg4 = value
	}

	result1 := http.ListenAndServeTLS(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_MaxBytesHandler(L *lua.LState) int {
	var arg1 http.Handler
	if value := LuaValueToHandler(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := http.MaxBytesHandler(arg1, arg2)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_MaxBytesReader(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(2))
	var arg3 = (int64)(lua.LVAsNumber(L.Get(3)))

	result1 := http.MaxBytesReader(arg1, arg2, arg3)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewFileTransport(L *lua.LState) int {
	var arg1 http.FileSystem
	if value := LuaValueToFileSystem(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := http.NewFileTransport(arg1)

	var lresult1 = RoundTripperToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewFileTransportFS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(1))

	result1 := http.NewFileTransportFS(arg1)

	var lresult1 = RoundTripperToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewRequest(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(3))

	result1, result2 := http.NewRequest(arg1, arg2, arg3)

	var lresult1 = RequestToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewRequestWithContext(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(4))

	result1, result2 := http.NewRequestWithContext(arg1, arg2, arg3, arg4)

	var lresult1 = RequestToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewResponseController(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := http.NewResponseController(arg1)

	var lresult1 = ResponseControllerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewServeMux(L *lua.LState) int {

	result1 := http.NewServeMux()

	var lresult1 = ServeMuxToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NotFound(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}

	http.NotFound(arg1, arg2)

	return 0
}

func lua_NotFoundHandler(L *lua.LState) int {

	result1 := http.NotFoundHandler()

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ParseCookie(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := http.ParseCookie(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = CookieToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseHTTPVersion(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2, result3 := http.ParseHTTPVersion(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LNumber(result2)
	L.Push(lresult2)
	var lresult3 = lua.LBool(result3)
	L.Push(lresult3)
	return 3
}

func lua_ParseSetCookie(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := http.ParseSetCookie(arg1)

	var lresult1 = CookieToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseTime(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := http.ParseTime(arg1)

	var lresult1 = converter.GoGenericToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Post(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(3))

	result1, result2 := http.Post(arg1, arg2, arg3)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_PostForm(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoGeneric[url.Values](L, L.Get(2))

	result1, result2 := http.PostForm(arg1, arg2)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ProxyFromEnvironment(L *lua.LState) int {
	var arg1 *http.Request
	if value := LuaValueToRequest(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1, result2 := http.ProxyFromEnvironment(arg1)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ProxyURL(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*url.URL](L, L.Get(1))

	result1 := http.ProxyURL(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1, result2 := result1(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(lresult1)
	return 1
}

func lua_ReadRequest(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bufio.Reader](L, L.Get(1))

	result1, result2 := http.ReadRequest(arg1)

	var lresult1 = RequestToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadResponse(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*bufio.Reader](L, L.Get(1))
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := http.ReadResponse(arg1, arg2)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Redirect(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))

	http.Redirect(arg1, arg2, arg3, arg4)

	return 0
}

func lua_RedirectHandler(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := http.RedirectHandler(arg1, arg2)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Serve(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[net.Listener](L, L.Get(1))
	var arg2 http.Handler
	if value := LuaValueToHandler(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := http.Serve(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_ServeContent(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 time.Time
	if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(4)); value != nil {
		arg4 = *value
	}
	var arg5 = converter.LuaValueToGoGeneric[io.ReadSeeker](L, L.Get(5))

	http.ServeContent(arg1, arg2, arg3, arg4, arg5)

	return 0
}

func lua_ServeFile(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	http.ServeFile(arg1, arg2, arg3)

	return 0
}

func lua_ServeFileFS(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Request
	if value := LuaValueToRequest(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = converter.LuaValueToGoGeneric[fs.FS](L, L.Get(3))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	http.ServeFileFS(arg1, arg2, arg3, arg4)

	return 0
}

func lua_ServeTLS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[net.Listener](L, L.Get(1))
	var arg2 http.Handler
	if value := LuaValueToHandler(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	result1 := http.ServeTLS(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_SetCookie(L *lua.LState) int {
	var arg1 http.ResponseWriter
	if value := LuaValueToResponseWriter(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 *http.Cookie
	if value := LuaValueToCookie(L, L.Get(2)); value != nil {
		arg2 = value
	}

	http.SetCookie(arg1, arg2)

	return 0
}

func lua_StatusText(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := http.StatusText(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_StripPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 http.Handler
	if value := LuaValueToHandler(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1 := http.StripPrefix(arg1, arg2)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_TimeoutHandler(L *lua.LState) int {
	var arg1 http.Handler
	if value := LuaValueToHandler(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (time.Duration)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := http.TimeoutHandler(arg1, arg2, arg3)

	var lresult1 = HandlerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_DefaultClient_getter 获取 DefaultClient 字段值
// Lua 用法: local value = obj.DefaultClient
func lua_DefaultClient_getter(L *lua.LState) lua.LValue {
	var DefaultClient = ClientToLuaValue(L, http.DefaultClient)
	return DefaultClient
}

// lua_DefaultClient_setter 设置 DefaultClient 字段值
// Lua 用法: obj.DefaultClient = value
func lua_DefaultClient_setter(L *lua.LState, index int) int {
	var DefaultClient *http.Client
	if value := LuaValueToClient(L, L.Get(index)); value != nil {
		DefaultClient = value
	}
	http.DefaultClient = DefaultClient
	return 0
}

// lua_DefaultServeMux_getter 获取 DefaultServeMux 字段值
// Lua 用法: local value = obj.DefaultServeMux
func lua_DefaultServeMux_getter(L *lua.LState) lua.LValue {
	var DefaultServeMux = ServeMuxToLuaValue(L, http.DefaultServeMux)
	return DefaultServeMux
}

// lua_DefaultServeMux_setter 设置 DefaultServeMux 字段值
// Lua 用法: obj.DefaultServeMux = value
func lua_DefaultServeMux_setter(L *lua.LState, index int) int {
	var DefaultServeMux *http.ServeMux
	if value := LuaValueToServeMux(L, L.Get(index)); value != nil {
		DefaultServeMux = value
	}
	http.DefaultServeMux = DefaultServeMux
	return 0
}

// lua_DefaultTransport_getter 获取 DefaultTransport 字段值
// Lua 用法: local value = obj.DefaultTransport
func lua_DefaultTransport_getter(L *lua.LState) lua.LValue {
	var DefaultTransport = RoundTripperToLuaValue(L, http.DefaultTransport)
	return DefaultTransport
}

// lua_DefaultTransport_setter 设置 DefaultTransport 字段值
// Lua 用法: obj.DefaultTransport = value
func lua_DefaultTransport_setter(L *lua.LState, index int) int {
	var DefaultTransport http.RoundTripper
	if value := LuaValueToRoundTripper(L, L.Get(index)); value != nil {
		DefaultTransport = value
	}
	http.DefaultTransport = DefaultTransport
	return 0
}

// lua_ErrAbortHandler_getter 获取 ErrAbortHandler 字段值
// Lua 用法: local value = obj.ErrAbortHandler
func lua_ErrAbortHandler_getter(L *lua.LState) lua.LValue {
	var ErrAbortHandler = converter.GoErrorToLuaValue(http.ErrAbortHandler)
	return ErrAbortHandler
}

// lua_ErrAbortHandler_setter 设置 ErrAbortHandler 字段值
// Lua 用法: obj.ErrAbortHandler = value
func lua_ErrAbortHandler_setter(L *lua.LState, index int) int {
	var ErrAbortHandler = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrAbortHandler = ErrAbortHandler
	return 0
}

// lua_ErrBodyNotAllowed_getter 获取 ErrBodyNotAllowed 字段值
// Lua 用法: local value = obj.ErrBodyNotAllowed
func lua_ErrBodyNotAllowed_getter(L *lua.LState) lua.LValue {
	var ErrBodyNotAllowed = converter.GoErrorToLuaValue(http.ErrBodyNotAllowed)
	return ErrBodyNotAllowed
}

// lua_ErrBodyNotAllowed_setter 设置 ErrBodyNotAllowed 字段值
// Lua 用法: obj.ErrBodyNotAllowed = value
func lua_ErrBodyNotAllowed_setter(L *lua.LState, index int) int {
	var ErrBodyNotAllowed = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrBodyNotAllowed = ErrBodyNotAllowed
	return 0
}

// lua_ErrBodyReadAfterClose_getter 获取 ErrBodyReadAfterClose 字段值
// Lua 用法: local value = obj.ErrBodyReadAfterClose
func lua_ErrBodyReadAfterClose_getter(L *lua.LState) lua.LValue {
	var ErrBodyReadAfterClose = converter.GoErrorToLuaValue(http.ErrBodyReadAfterClose)
	return ErrBodyReadAfterClose
}

// lua_ErrBodyReadAfterClose_setter 设置 ErrBodyReadAfterClose 字段值
// Lua 用法: obj.ErrBodyReadAfterClose = value
func lua_ErrBodyReadAfterClose_setter(L *lua.LState, index int) int {
	var ErrBodyReadAfterClose = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrBodyReadAfterClose = ErrBodyReadAfterClose
	return 0
}

// lua_ErrContentLength_getter 获取 ErrContentLength 字段值
// Lua 用法: local value = obj.ErrContentLength
func lua_ErrContentLength_getter(L *lua.LState) lua.LValue {
	var ErrContentLength = converter.GoErrorToLuaValue(http.ErrContentLength)
	return ErrContentLength
}

// lua_ErrContentLength_setter 设置 ErrContentLength 字段值
// Lua 用法: obj.ErrContentLength = value
func lua_ErrContentLength_setter(L *lua.LState, index int) int {
	var ErrContentLength = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrContentLength = ErrContentLength
	return 0
}

// lua_ErrHandlerTimeout_getter 获取 ErrHandlerTimeout 字段值
// Lua 用法: local value = obj.ErrHandlerTimeout
func lua_ErrHandlerTimeout_getter(L *lua.LState) lua.LValue {
	var ErrHandlerTimeout = converter.GoErrorToLuaValue(http.ErrHandlerTimeout)
	return ErrHandlerTimeout
}

// lua_ErrHandlerTimeout_setter 设置 ErrHandlerTimeout 字段值
// Lua 用法: obj.ErrHandlerTimeout = value
func lua_ErrHandlerTimeout_setter(L *lua.LState, index int) int {
	var ErrHandlerTimeout = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrHandlerTimeout = ErrHandlerTimeout
	return 0
}

// lua_ErrHeaderTooLong_getter 获取 ErrHeaderTooLong 字段值
// Lua 用法: local value = obj.ErrHeaderTooLong
func lua_ErrHeaderTooLong_getter(L *lua.LState) lua.LValue {
	var ErrHeaderTooLong = ProtocolErrorToLuaValue(L, http.ErrHeaderTooLong)
	return ErrHeaderTooLong
}

// lua_ErrHeaderTooLong_setter 设置 ErrHeaderTooLong 字段值
// Lua 用法: obj.ErrHeaderTooLong = value
func lua_ErrHeaderTooLong_setter(L *lua.LState, index int) int {
	var ErrHeaderTooLong *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrHeaderTooLong = value
	}
	http.ErrHeaderTooLong = ErrHeaderTooLong
	return 0
}

// lua_ErrHijacked_getter 获取 ErrHijacked 字段值
// Lua 用法: local value = obj.ErrHijacked
func lua_ErrHijacked_getter(L *lua.LState) lua.LValue {
	var ErrHijacked = converter.GoErrorToLuaValue(http.ErrHijacked)
	return ErrHijacked
}

// lua_ErrHijacked_setter 设置 ErrHijacked 字段值
// Lua 用法: obj.ErrHijacked = value
func lua_ErrHijacked_setter(L *lua.LState, index int) int {
	var ErrHijacked = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrHijacked = ErrHijacked
	return 0
}

// lua_ErrLineTooLong_getter 获取 ErrLineTooLong 字段值
// Lua 用法: local value = obj.ErrLineTooLong
func lua_ErrLineTooLong_getter(L *lua.LState) lua.LValue {
	var ErrLineTooLong = converter.GoErrorToLuaValue(http.ErrLineTooLong)
	return ErrLineTooLong
}

// lua_ErrLineTooLong_setter 设置 ErrLineTooLong 字段值
// Lua 用法: obj.ErrLineTooLong = value
func lua_ErrLineTooLong_setter(L *lua.LState, index int) int {
	var ErrLineTooLong = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrLineTooLong = ErrLineTooLong
	return 0
}

// lua_ErrMissingBoundary_getter 获取 ErrMissingBoundary 字段值
// Lua 用法: local value = obj.ErrMissingBoundary
func lua_ErrMissingBoundary_getter(L *lua.LState) lua.LValue {
	var ErrMissingBoundary = ProtocolErrorToLuaValue(L, http.ErrMissingBoundary)
	return ErrMissingBoundary
}

// lua_ErrMissingBoundary_setter 设置 ErrMissingBoundary 字段值
// Lua 用法: obj.ErrMissingBoundary = value
func lua_ErrMissingBoundary_setter(L *lua.LState, index int) int {
	var ErrMissingBoundary *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrMissingBoundary = value
	}
	http.ErrMissingBoundary = ErrMissingBoundary
	return 0
}

// lua_ErrMissingContentLength_getter 获取 ErrMissingContentLength 字段值
// Lua 用法: local value = obj.ErrMissingContentLength
func lua_ErrMissingContentLength_getter(L *lua.LState) lua.LValue {
	var ErrMissingContentLength = ProtocolErrorToLuaValue(L, http.ErrMissingContentLength)
	return ErrMissingContentLength
}

// lua_ErrMissingContentLength_setter 设置 ErrMissingContentLength 字段值
// Lua 用法: obj.ErrMissingContentLength = value
func lua_ErrMissingContentLength_setter(L *lua.LState, index int) int {
	var ErrMissingContentLength *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrMissingContentLength = value
	}
	http.ErrMissingContentLength = ErrMissingContentLength
	return 0
}

// lua_ErrMissingFile_getter 获取 ErrMissingFile 字段值
// Lua 用法: local value = obj.ErrMissingFile
func lua_ErrMissingFile_getter(L *lua.LState) lua.LValue {
	var ErrMissingFile = converter.GoErrorToLuaValue(http.ErrMissingFile)
	return ErrMissingFile
}

// lua_ErrMissingFile_setter 设置 ErrMissingFile 字段值
// Lua 用法: obj.ErrMissingFile = value
func lua_ErrMissingFile_setter(L *lua.LState, index int) int {
	var ErrMissingFile = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrMissingFile = ErrMissingFile
	return 0
}

// lua_ErrNoCookie_getter 获取 ErrNoCookie 字段值
// Lua 用法: local value = obj.ErrNoCookie
func lua_ErrNoCookie_getter(L *lua.LState) lua.LValue {
	var ErrNoCookie = converter.GoErrorToLuaValue(http.ErrNoCookie)
	return ErrNoCookie
}

// lua_ErrNoCookie_setter 设置 ErrNoCookie 字段值
// Lua 用法: obj.ErrNoCookie = value
func lua_ErrNoCookie_setter(L *lua.LState, index int) int {
	var ErrNoCookie = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrNoCookie = ErrNoCookie
	return 0
}

// lua_ErrNoLocation_getter 获取 ErrNoLocation 字段值
// Lua 用法: local value = obj.ErrNoLocation
func lua_ErrNoLocation_getter(L *lua.LState) lua.LValue {
	var ErrNoLocation = converter.GoErrorToLuaValue(http.ErrNoLocation)
	return ErrNoLocation
}

// lua_ErrNoLocation_setter 设置 ErrNoLocation 字段值
// Lua 用法: obj.ErrNoLocation = value
func lua_ErrNoLocation_setter(L *lua.LState, index int) int {
	var ErrNoLocation = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrNoLocation = ErrNoLocation
	return 0
}

// lua_ErrNotMultipart_getter 获取 ErrNotMultipart 字段值
// Lua 用法: local value = obj.ErrNotMultipart
func lua_ErrNotMultipart_getter(L *lua.LState) lua.LValue {
	var ErrNotMultipart = ProtocolErrorToLuaValue(L, http.ErrNotMultipart)
	return ErrNotMultipart
}

// lua_ErrNotMultipart_setter 设置 ErrNotMultipart 字段值
// Lua 用法: obj.ErrNotMultipart = value
func lua_ErrNotMultipart_setter(L *lua.LState, index int) int {
	var ErrNotMultipart *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrNotMultipart = value
	}
	http.ErrNotMultipart = ErrNotMultipart
	return 0
}

// lua_ErrNotSupported_getter 获取 ErrNotSupported 字段值
// Lua 用法: local value = obj.ErrNotSupported
func lua_ErrNotSupported_getter(L *lua.LState) lua.LValue {
	var ErrNotSupported = ProtocolErrorToLuaValue(L, http.ErrNotSupported)
	return ErrNotSupported
}

// lua_ErrNotSupported_setter 设置 ErrNotSupported 字段值
// Lua 用法: obj.ErrNotSupported = value
func lua_ErrNotSupported_setter(L *lua.LState, index int) int {
	var ErrNotSupported *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrNotSupported = value
	}
	http.ErrNotSupported = ErrNotSupported
	return 0
}

// lua_ErrSchemeMismatch_getter 获取 ErrSchemeMismatch 字段值
// Lua 用法: local value = obj.ErrSchemeMismatch
func lua_ErrSchemeMismatch_getter(L *lua.LState) lua.LValue {
	var ErrSchemeMismatch = converter.GoErrorToLuaValue(http.ErrSchemeMismatch)
	return ErrSchemeMismatch
}

// lua_ErrSchemeMismatch_setter 设置 ErrSchemeMismatch 字段值
// Lua 用法: obj.ErrSchemeMismatch = value
func lua_ErrSchemeMismatch_setter(L *lua.LState, index int) int {
	var ErrSchemeMismatch = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrSchemeMismatch = ErrSchemeMismatch
	return 0
}

// lua_ErrServerClosed_getter 获取 ErrServerClosed 字段值
// Lua 用法: local value = obj.ErrServerClosed
func lua_ErrServerClosed_getter(L *lua.LState) lua.LValue {
	var ErrServerClosed = converter.GoErrorToLuaValue(http.ErrServerClosed)
	return ErrServerClosed
}

// lua_ErrServerClosed_setter 设置 ErrServerClosed 字段值
// Lua 用法: obj.ErrServerClosed = value
func lua_ErrServerClosed_setter(L *lua.LState, index int) int {
	var ErrServerClosed = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrServerClosed = ErrServerClosed
	return 0
}

// lua_ErrShortBody_getter 获取 ErrShortBody 字段值
// Lua 用法: local value = obj.ErrShortBody
func lua_ErrShortBody_getter(L *lua.LState) lua.LValue {
	var ErrShortBody = ProtocolErrorToLuaValue(L, http.ErrShortBody)
	return ErrShortBody
}

// lua_ErrShortBody_setter 设置 ErrShortBody 字段值
// Lua 用法: obj.ErrShortBody = value
func lua_ErrShortBody_setter(L *lua.LState, index int) int {
	var ErrShortBody *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrShortBody = value
	}
	http.ErrShortBody = ErrShortBody
	return 0
}

// lua_ErrSkipAltProtocol_getter 获取 ErrSkipAltProtocol 字段值
// Lua 用法: local value = obj.ErrSkipAltProtocol
func lua_ErrSkipAltProtocol_getter(L *lua.LState) lua.LValue {
	var ErrSkipAltProtocol = converter.GoErrorToLuaValue(http.ErrSkipAltProtocol)
	return ErrSkipAltProtocol
}

// lua_ErrSkipAltProtocol_setter 设置 ErrSkipAltProtocol 字段值
// Lua 用法: obj.ErrSkipAltProtocol = value
func lua_ErrSkipAltProtocol_setter(L *lua.LState, index int) int {
	var ErrSkipAltProtocol = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrSkipAltProtocol = ErrSkipAltProtocol
	return 0
}

// lua_ErrUnexpectedTrailer_getter 获取 ErrUnexpectedTrailer 字段值
// Lua 用法: local value = obj.ErrUnexpectedTrailer
func lua_ErrUnexpectedTrailer_getter(L *lua.LState) lua.LValue {
	var ErrUnexpectedTrailer = ProtocolErrorToLuaValue(L, http.ErrUnexpectedTrailer)
	return ErrUnexpectedTrailer
}

// lua_ErrUnexpectedTrailer_setter 设置 ErrUnexpectedTrailer 字段值
// Lua 用法: obj.ErrUnexpectedTrailer = value
func lua_ErrUnexpectedTrailer_setter(L *lua.LState, index int) int {
	var ErrUnexpectedTrailer *http.ProtocolError
	if value := LuaValueToProtocolError(L, L.Get(index)); value != nil {
		ErrUnexpectedTrailer = value
	}
	http.ErrUnexpectedTrailer = ErrUnexpectedTrailer
	return 0
}

// lua_ErrUseLastResponse_getter 获取 ErrUseLastResponse 字段值
// Lua 用法: local value = obj.ErrUseLastResponse
func lua_ErrUseLastResponse_getter(L *lua.LState) lua.LValue {
	var ErrUseLastResponse = converter.GoErrorToLuaValue(http.ErrUseLastResponse)
	return ErrUseLastResponse
}

// lua_ErrUseLastResponse_setter 设置 ErrUseLastResponse 字段值
// Lua 用法: obj.ErrUseLastResponse = value
func lua_ErrUseLastResponse_setter(L *lua.LState, index int) int {
	var ErrUseLastResponse = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrUseLastResponse = ErrUseLastResponse
	return 0
}

// lua_ErrWriteAfterFlush_getter 获取 ErrWriteAfterFlush 字段值
// Lua 用法: local value = obj.ErrWriteAfterFlush
func lua_ErrWriteAfterFlush_getter(L *lua.LState) lua.LValue {
	var ErrWriteAfterFlush = converter.GoErrorToLuaValue(http.ErrWriteAfterFlush)
	return ErrWriteAfterFlush
}

// lua_ErrWriteAfterFlush_setter 设置 ErrWriteAfterFlush 字段值
// Lua 用法: obj.ErrWriteAfterFlush = value
func lua_ErrWriteAfterFlush_setter(L *lua.LState, index int) int {
	var ErrWriteAfterFlush = converter.LuaValueToGoError(L, L.Get(index))
	http.ErrWriteAfterFlush = ErrWriteAfterFlush
	return 0
}

// lua_DefaultMaxHeaderBytes_getter 获取常量 DefaultMaxHeaderBytes 的值
// Lua 用法: local value = mypkg.DefaultMaxHeaderBytes
// 注意: 常量只读，无 setter
func lua_DefaultMaxHeaderBytes_getter(L *lua.LState) lua.LValue {
	var DefaultMaxHeaderBytes = lua.LNumber(http.DefaultMaxHeaderBytes)
	return DefaultMaxHeaderBytes
}

// lua_DefaultMaxIdleConnsPerHost_getter 获取常量 DefaultMaxIdleConnsPerHost 的值
// Lua 用法: local value = mypkg.DefaultMaxIdleConnsPerHost
// 注意: 常量只读，无 setter
func lua_DefaultMaxIdleConnsPerHost_getter(L *lua.LState) lua.LValue {
	var DefaultMaxIdleConnsPerHost = lua.LNumber(http.DefaultMaxIdleConnsPerHost)
	return DefaultMaxIdleConnsPerHost
}

// lua_MethodConnect_getter 获取常量 MethodConnect 的值
// Lua 用法: local value = mypkg.MethodConnect
// 注意: 常量只读，无 setter
func lua_MethodConnect_getter(L *lua.LState) lua.LValue {
	var MethodConnect = lua.LString(http.MethodConnect)
	return MethodConnect
}

// lua_MethodDelete_getter 获取常量 MethodDelete 的值
// Lua 用法: local value = mypkg.MethodDelete
// 注意: 常量只读，无 setter
func lua_MethodDelete_getter(L *lua.LState) lua.LValue {
	var MethodDelete = lua.LString(http.MethodDelete)
	return MethodDelete
}

// lua_MethodGet_getter 获取常量 MethodGet 的值
// Lua 用法: local value = mypkg.MethodGet
// 注意: 常量只读，无 setter
func lua_MethodGet_getter(L *lua.LState) lua.LValue {
	var MethodGet = lua.LString(http.MethodGet)
	return MethodGet
}

// lua_MethodHead_getter 获取常量 MethodHead 的值
// Lua 用法: local value = mypkg.MethodHead
// 注意: 常量只读，无 setter
func lua_MethodHead_getter(L *lua.LState) lua.LValue {
	var MethodHead = lua.LString(http.MethodHead)
	return MethodHead
}

// lua_MethodOptions_getter 获取常量 MethodOptions 的值
// Lua 用法: local value = mypkg.MethodOptions
// 注意: 常量只读，无 setter
func lua_MethodOptions_getter(L *lua.LState) lua.LValue {
	var MethodOptions = lua.LString(http.MethodOptions)
	return MethodOptions
}

// lua_MethodPatch_getter 获取常量 MethodPatch 的值
// Lua 用法: local value = mypkg.MethodPatch
// 注意: 常量只读，无 setter
func lua_MethodPatch_getter(L *lua.LState) lua.LValue {
	var MethodPatch = lua.LString(http.MethodPatch)
	return MethodPatch
}

// lua_MethodPost_getter 获取常量 MethodPost 的值
// Lua 用法: local value = mypkg.MethodPost
// 注意: 常量只读，无 setter
func lua_MethodPost_getter(L *lua.LState) lua.LValue {
	var MethodPost = lua.LString(http.MethodPost)
	return MethodPost
}

// lua_MethodPut_getter 获取常量 MethodPut 的值
// Lua 用法: local value = mypkg.MethodPut
// 注意: 常量只读，无 setter
func lua_MethodPut_getter(L *lua.LState) lua.LValue {
	var MethodPut = lua.LString(http.MethodPut)
	return MethodPut
}

// lua_MethodTrace_getter 获取常量 MethodTrace 的值
// Lua 用法: local value = mypkg.MethodTrace
// 注意: 常量只读，无 setter
func lua_MethodTrace_getter(L *lua.LState) lua.LValue {
	var MethodTrace = lua.LString(http.MethodTrace)
	return MethodTrace
}

// lua_SameSiteDefaultMode_getter 获取常量 SameSiteDefaultMode 的值
// Lua 用法: local value = mypkg.SameSiteDefaultMode
// 注意: 常量只读，无 setter
func lua_SameSiteDefaultMode_getter(L *lua.LState) lua.LValue {
	var SameSiteDefaultMode = lua.LNumber(http.SameSiteDefaultMode)
	return SameSiteDefaultMode
}

// lua_SameSiteLaxMode_getter 获取常量 SameSiteLaxMode 的值
// Lua 用法: local value = mypkg.SameSiteLaxMode
// 注意: 常量只读，无 setter
func lua_SameSiteLaxMode_getter(L *lua.LState) lua.LValue {
	var SameSiteLaxMode = lua.LNumber(http.SameSiteLaxMode)
	return SameSiteLaxMode
}

// lua_SameSiteNoneMode_getter 获取常量 SameSiteNoneMode 的值
// Lua 用法: local value = mypkg.SameSiteNoneMode
// 注意: 常量只读，无 setter
func lua_SameSiteNoneMode_getter(L *lua.LState) lua.LValue {
	var SameSiteNoneMode = lua.LNumber(http.SameSiteNoneMode)
	return SameSiteNoneMode
}

// lua_SameSiteStrictMode_getter 获取常量 SameSiteStrictMode 的值
// Lua 用法: local value = mypkg.SameSiteStrictMode
// 注意: 常量只读，无 setter
func lua_SameSiteStrictMode_getter(L *lua.LState) lua.LValue {
	var SameSiteStrictMode = lua.LNumber(http.SameSiteStrictMode)
	return SameSiteStrictMode
}

// lua_StateActive_getter 获取常量 StateActive 的值
// Lua 用法: local value = mypkg.StateActive
// 注意: 常量只读，无 setter
func lua_StateActive_getter(L *lua.LState) lua.LValue {
	var StateActive = lua.LNumber(http.StateActive)
	return StateActive
}

// lua_StateClosed_getter 获取常量 StateClosed 的值
// Lua 用法: local value = mypkg.StateClosed
// 注意: 常量只读，无 setter
func lua_StateClosed_getter(L *lua.LState) lua.LValue {
	var StateClosed = lua.LNumber(http.StateClosed)
	return StateClosed
}

// lua_StateHijacked_getter 获取常量 StateHijacked 的值
// Lua 用法: local value = mypkg.StateHijacked
// 注意: 常量只读，无 setter
func lua_StateHijacked_getter(L *lua.LState) lua.LValue {
	var StateHijacked = lua.LNumber(http.StateHijacked)
	return StateHijacked
}

// lua_StateIdle_getter 获取常量 StateIdle 的值
// Lua 用法: local value = mypkg.StateIdle
// 注意: 常量只读，无 setter
func lua_StateIdle_getter(L *lua.LState) lua.LValue {
	var StateIdle = lua.LNumber(http.StateIdle)
	return StateIdle
}

// lua_StateNew_getter 获取常量 StateNew 的值
// Lua 用法: local value = mypkg.StateNew
// 注意: 常量只读，无 setter
func lua_StateNew_getter(L *lua.LState) lua.LValue {
	var StateNew = lua.LNumber(http.StateNew)
	return StateNew
}

// lua_StatusAccepted_getter 获取常量 StatusAccepted 的值
// Lua 用法: local value = mypkg.StatusAccepted
// 注意: 常量只读，无 setter
func lua_StatusAccepted_getter(L *lua.LState) lua.LValue {
	var StatusAccepted = lua.LNumber(http.StatusAccepted)
	return StatusAccepted
}

// lua_StatusAlreadyReported_getter 获取常量 StatusAlreadyReported 的值
// Lua 用法: local value = mypkg.StatusAlreadyReported
// 注意: 常量只读，无 setter
func lua_StatusAlreadyReported_getter(L *lua.LState) lua.LValue {
	var StatusAlreadyReported = lua.LNumber(http.StatusAlreadyReported)
	return StatusAlreadyReported
}

// lua_StatusBadGateway_getter 获取常量 StatusBadGateway 的值
// Lua 用法: local value = mypkg.StatusBadGateway
// 注意: 常量只读，无 setter
func lua_StatusBadGateway_getter(L *lua.LState) lua.LValue {
	var StatusBadGateway = lua.LNumber(http.StatusBadGateway)
	return StatusBadGateway
}

// lua_StatusBadRequest_getter 获取常量 StatusBadRequest 的值
// Lua 用法: local value = mypkg.StatusBadRequest
// 注意: 常量只读，无 setter
func lua_StatusBadRequest_getter(L *lua.LState) lua.LValue {
	var StatusBadRequest = lua.LNumber(http.StatusBadRequest)
	return StatusBadRequest
}

// lua_StatusConflict_getter 获取常量 StatusConflict 的值
// Lua 用法: local value = mypkg.StatusConflict
// 注意: 常量只读，无 setter
func lua_StatusConflict_getter(L *lua.LState) lua.LValue {
	var StatusConflict = lua.LNumber(http.StatusConflict)
	return StatusConflict
}

// lua_StatusContinue_getter 获取常量 StatusContinue 的值
// Lua 用法: local value = mypkg.StatusContinue
// 注意: 常量只读，无 setter
func lua_StatusContinue_getter(L *lua.LState) lua.LValue {
	var StatusContinue = lua.LNumber(http.StatusContinue)
	return StatusContinue
}

// lua_StatusCreated_getter 获取常量 StatusCreated 的值
// Lua 用法: local value = mypkg.StatusCreated
// 注意: 常量只读，无 setter
func lua_StatusCreated_getter(L *lua.LState) lua.LValue {
	var StatusCreated = lua.LNumber(http.StatusCreated)
	return StatusCreated
}

// lua_StatusEarlyHints_getter 获取常量 StatusEarlyHints 的值
// Lua 用法: local value = mypkg.StatusEarlyHints
// 注意: 常量只读，无 setter
func lua_StatusEarlyHints_getter(L *lua.LState) lua.LValue {
	var StatusEarlyHints = lua.LNumber(http.StatusEarlyHints)
	return StatusEarlyHints
}

// lua_StatusExpectationFailed_getter 获取常量 StatusExpectationFailed 的值
// Lua 用法: local value = mypkg.StatusExpectationFailed
// 注意: 常量只读，无 setter
func lua_StatusExpectationFailed_getter(L *lua.LState) lua.LValue {
	var StatusExpectationFailed = lua.LNumber(http.StatusExpectationFailed)
	return StatusExpectationFailed
}

// lua_StatusFailedDependency_getter 获取常量 StatusFailedDependency 的值
// Lua 用法: local value = mypkg.StatusFailedDependency
// 注意: 常量只读，无 setter
func lua_StatusFailedDependency_getter(L *lua.LState) lua.LValue {
	var StatusFailedDependency = lua.LNumber(http.StatusFailedDependency)
	return StatusFailedDependency
}

// lua_StatusForbidden_getter 获取常量 StatusForbidden 的值
// Lua 用法: local value = mypkg.StatusForbidden
// 注意: 常量只读，无 setter
func lua_StatusForbidden_getter(L *lua.LState) lua.LValue {
	var StatusForbidden = lua.LNumber(http.StatusForbidden)
	return StatusForbidden
}

// lua_StatusFound_getter 获取常量 StatusFound 的值
// Lua 用法: local value = mypkg.StatusFound
// 注意: 常量只读，无 setter
func lua_StatusFound_getter(L *lua.LState) lua.LValue {
	var StatusFound = lua.LNumber(http.StatusFound)
	return StatusFound
}

// lua_StatusGatewayTimeout_getter 获取常量 StatusGatewayTimeout 的值
// Lua 用法: local value = mypkg.StatusGatewayTimeout
// 注意: 常量只读，无 setter
func lua_StatusGatewayTimeout_getter(L *lua.LState) lua.LValue {
	var StatusGatewayTimeout = lua.LNumber(http.StatusGatewayTimeout)
	return StatusGatewayTimeout
}

// lua_StatusGone_getter 获取常量 StatusGone 的值
// Lua 用法: local value = mypkg.StatusGone
// 注意: 常量只读，无 setter
func lua_StatusGone_getter(L *lua.LState) lua.LValue {
	var StatusGone = lua.LNumber(http.StatusGone)
	return StatusGone
}

// lua_StatusHTTPVersionNotSupported_getter 获取常量 StatusHTTPVersionNotSupported 的值
// Lua 用法: local value = mypkg.StatusHTTPVersionNotSupported
// 注意: 常量只读，无 setter
func lua_StatusHTTPVersionNotSupported_getter(L *lua.LState) lua.LValue {
	var StatusHTTPVersionNotSupported = lua.LNumber(http.StatusHTTPVersionNotSupported)
	return StatusHTTPVersionNotSupported
}

// lua_StatusIMUsed_getter 获取常量 StatusIMUsed 的值
// Lua 用法: local value = mypkg.StatusIMUsed
// 注意: 常量只读，无 setter
func lua_StatusIMUsed_getter(L *lua.LState) lua.LValue {
	var StatusIMUsed = lua.LNumber(http.StatusIMUsed)
	return StatusIMUsed
}

// lua_StatusInsufficientStorage_getter 获取常量 StatusInsufficientStorage 的值
// Lua 用法: local value = mypkg.StatusInsufficientStorage
// 注意: 常量只读，无 setter
func lua_StatusInsufficientStorage_getter(L *lua.LState) lua.LValue {
	var StatusInsufficientStorage = lua.LNumber(http.StatusInsufficientStorage)
	return StatusInsufficientStorage
}

// lua_StatusInternalServerError_getter 获取常量 StatusInternalServerError 的值
// Lua 用法: local value = mypkg.StatusInternalServerError
// 注意: 常量只读，无 setter
func lua_StatusInternalServerError_getter(L *lua.LState) lua.LValue {
	var StatusInternalServerError = lua.LNumber(http.StatusInternalServerError)
	return StatusInternalServerError
}

// lua_StatusLengthRequired_getter 获取常量 StatusLengthRequired 的值
// Lua 用法: local value = mypkg.StatusLengthRequired
// 注意: 常量只读，无 setter
func lua_StatusLengthRequired_getter(L *lua.LState) lua.LValue {
	var StatusLengthRequired = lua.LNumber(http.StatusLengthRequired)
	return StatusLengthRequired
}

// lua_StatusLocked_getter 获取常量 StatusLocked 的值
// Lua 用法: local value = mypkg.StatusLocked
// 注意: 常量只读，无 setter
func lua_StatusLocked_getter(L *lua.LState) lua.LValue {
	var StatusLocked = lua.LNumber(http.StatusLocked)
	return StatusLocked
}

// lua_StatusLoopDetected_getter 获取常量 StatusLoopDetected 的值
// Lua 用法: local value = mypkg.StatusLoopDetected
// 注意: 常量只读，无 setter
func lua_StatusLoopDetected_getter(L *lua.LState) lua.LValue {
	var StatusLoopDetected = lua.LNumber(http.StatusLoopDetected)
	return StatusLoopDetected
}

// lua_StatusMethodNotAllowed_getter 获取常量 StatusMethodNotAllowed 的值
// Lua 用法: local value = mypkg.StatusMethodNotAllowed
// 注意: 常量只读，无 setter
func lua_StatusMethodNotAllowed_getter(L *lua.LState) lua.LValue {
	var StatusMethodNotAllowed = lua.LNumber(http.StatusMethodNotAllowed)
	return StatusMethodNotAllowed
}

// lua_StatusMisdirectedRequest_getter 获取常量 StatusMisdirectedRequest 的值
// Lua 用法: local value = mypkg.StatusMisdirectedRequest
// 注意: 常量只读，无 setter
func lua_StatusMisdirectedRequest_getter(L *lua.LState) lua.LValue {
	var StatusMisdirectedRequest = lua.LNumber(http.StatusMisdirectedRequest)
	return StatusMisdirectedRequest
}

// lua_StatusMovedPermanently_getter 获取常量 StatusMovedPermanently 的值
// Lua 用法: local value = mypkg.StatusMovedPermanently
// 注意: 常量只读，无 setter
func lua_StatusMovedPermanently_getter(L *lua.LState) lua.LValue {
	var StatusMovedPermanently = lua.LNumber(http.StatusMovedPermanently)
	return StatusMovedPermanently
}

// lua_StatusMultiStatus_getter 获取常量 StatusMultiStatus 的值
// Lua 用法: local value = mypkg.StatusMultiStatus
// 注意: 常量只读，无 setter
func lua_StatusMultiStatus_getter(L *lua.LState) lua.LValue {
	var StatusMultiStatus = lua.LNumber(http.StatusMultiStatus)
	return StatusMultiStatus
}

// lua_StatusMultipleChoices_getter 获取常量 StatusMultipleChoices 的值
// Lua 用法: local value = mypkg.StatusMultipleChoices
// 注意: 常量只读，无 setter
func lua_StatusMultipleChoices_getter(L *lua.LState) lua.LValue {
	var StatusMultipleChoices = lua.LNumber(http.StatusMultipleChoices)
	return StatusMultipleChoices
}

// lua_StatusNetworkAuthenticationRequired_getter 获取常量 StatusNetworkAuthenticationRequired 的值
// Lua 用法: local value = mypkg.StatusNetworkAuthenticationRequired
// 注意: 常量只读，无 setter
func lua_StatusNetworkAuthenticationRequired_getter(L *lua.LState) lua.LValue {
	var StatusNetworkAuthenticationRequired = lua.LNumber(http.StatusNetworkAuthenticationRequired)
	return StatusNetworkAuthenticationRequired
}

// lua_StatusNoContent_getter 获取常量 StatusNoContent 的值
// Lua 用法: local value = mypkg.StatusNoContent
// 注意: 常量只读，无 setter
func lua_StatusNoContent_getter(L *lua.LState) lua.LValue {
	var StatusNoContent = lua.LNumber(http.StatusNoContent)
	return StatusNoContent
}

// lua_StatusNonAuthoritativeInfo_getter 获取常量 StatusNonAuthoritativeInfo 的值
// Lua 用法: local value = mypkg.StatusNonAuthoritativeInfo
// 注意: 常量只读，无 setter
func lua_StatusNonAuthoritativeInfo_getter(L *lua.LState) lua.LValue {
	var StatusNonAuthoritativeInfo = lua.LNumber(http.StatusNonAuthoritativeInfo)
	return StatusNonAuthoritativeInfo
}

// lua_StatusNotAcceptable_getter 获取常量 StatusNotAcceptable 的值
// Lua 用法: local value = mypkg.StatusNotAcceptable
// 注意: 常量只读，无 setter
func lua_StatusNotAcceptable_getter(L *lua.LState) lua.LValue {
	var StatusNotAcceptable = lua.LNumber(http.StatusNotAcceptable)
	return StatusNotAcceptable
}

// lua_StatusNotExtended_getter 获取常量 StatusNotExtended 的值
// Lua 用法: local value = mypkg.StatusNotExtended
// 注意: 常量只读，无 setter
func lua_StatusNotExtended_getter(L *lua.LState) lua.LValue {
	var StatusNotExtended = lua.LNumber(http.StatusNotExtended)
	return StatusNotExtended
}

// lua_StatusNotFound_getter 获取常量 StatusNotFound 的值
// Lua 用法: local value = mypkg.StatusNotFound
// 注意: 常量只读，无 setter
func lua_StatusNotFound_getter(L *lua.LState) lua.LValue {
	var StatusNotFound = lua.LNumber(http.StatusNotFound)
	return StatusNotFound
}

// lua_StatusNotImplemented_getter 获取常量 StatusNotImplemented 的值
// Lua 用法: local value = mypkg.StatusNotImplemented
// 注意: 常量只读，无 setter
func lua_StatusNotImplemented_getter(L *lua.LState) lua.LValue {
	var StatusNotImplemented = lua.LNumber(http.StatusNotImplemented)
	return StatusNotImplemented
}

// lua_StatusNotModified_getter 获取常量 StatusNotModified 的值
// Lua 用法: local value = mypkg.StatusNotModified
// 注意: 常量只读，无 setter
func lua_StatusNotModified_getter(L *lua.LState) lua.LValue {
	var StatusNotModified = lua.LNumber(http.StatusNotModified)
	return StatusNotModified
}

// lua_StatusOK_getter 获取常量 StatusOK 的值
// Lua 用法: local value = mypkg.StatusOK
// 注意: 常量只读，无 setter
func lua_StatusOK_getter(L *lua.LState) lua.LValue {
	var StatusOK = lua.LNumber(http.StatusOK)
	return StatusOK
}

// lua_StatusPartialContent_getter 获取常量 StatusPartialContent 的值
// Lua 用法: local value = mypkg.StatusPartialContent
// 注意: 常量只读，无 setter
func lua_StatusPartialContent_getter(L *lua.LState) lua.LValue {
	var StatusPartialContent = lua.LNumber(http.StatusPartialContent)
	return StatusPartialContent
}

// lua_StatusPaymentRequired_getter 获取常量 StatusPaymentRequired 的值
// Lua 用法: local value = mypkg.StatusPaymentRequired
// 注意: 常量只读，无 setter
func lua_StatusPaymentRequired_getter(L *lua.LState) lua.LValue {
	var StatusPaymentRequired = lua.LNumber(http.StatusPaymentRequired)
	return StatusPaymentRequired
}

// lua_StatusPermanentRedirect_getter 获取常量 StatusPermanentRedirect 的值
// Lua 用法: local value = mypkg.StatusPermanentRedirect
// 注意: 常量只读，无 setter
func lua_StatusPermanentRedirect_getter(L *lua.LState) lua.LValue {
	var StatusPermanentRedirect = lua.LNumber(http.StatusPermanentRedirect)
	return StatusPermanentRedirect
}

// lua_StatusPreconditionFailed_getter 获取常量 StatusPreconditionFailed 的值
// Lua 用法: local value = mypkg.StatusPreconditionFailed
// 注意: 常量只读，无 setter
func lua_StatusPreconditionFailed_getter(L *lua.LState) lua.LValue {
	var StatusPreconditionFailed = lua.LNumber(http.StatusPreconditionFailed)
	return StatusPreconditionFailed
}

// lua_StatusPreconditionRequired_getter 获取常量 StatusPreconditionRequired 的值
// Lua 用法: local value = mypkg.StatusPreconditionRequired
// 注意: 常量只读，无 setter
func lua_StatusPreconditionRequired_getter(L *lua.LState) lua.LValue {
	var StatusPreconditionRequired = lua.LNumber(http.StatusPreconditionRequired)
	return StatusPreconditionRequired
}

// lua_StatusProcessing_getter 获取常量 StatusProcessing 的值
// Lua 用法: local value = mypkg.StatusProcessing
// 注意: 常量只读，无 setter
func lua_StatusProcessing_getter(L *lua.LState) lua.LValue {
	var StatusProcessing = lua.LNumber(http.StatusProcessing)
	return StatusProcessing
}

// lua_StatusProxyAuthRequired_getter 获取常量 StatusProxyAuthRequired 的值
// Lua 用法: local value = mypkg.StatusProxyAuthRequired
// 注意: 常量只读，无 setter
func lua_StatusProxyAuthRequired_getter(L *lua.LState) lua.LValue {
	var StatusProxyAuthRequired = lua.LNumber(http.StatusProxyAuthRequired)
	return StatusProxyAuthRequired
}

// lua_StatusRequestEntityTooLarge_getter 获取常量 StatusRequestEntityTooLarge 的值
// Lua 用法: local value = mypkg.StatusRequestEntityTooLarge
// 注意: 常量只读，无 setter
func lua_StatusRequestEntityTooLarge_getter(L *lua.LState) lua.LValue {
	var StatusRequestEntityTooLarge = lua.LNumber(http.StatusRequestEntityTooLarge)
	return StatusRequestEntityTooLarge
}

// lua_StatusRequestHeaderFieldsTooLarge_getter 获取常量 StatusRequestHeaderFieldsTooLarge 的值
// Lua 用法: local value = mypkg.StatusRequestHeaderFieldsTooLarge
// 注意: 常量只读，无 setter
func lua_StatusRequestHeaderFieldsTooLarge_getter(L *lua.LState) lua.LValue {
	var StatusRequestHeaderFieldsTooLarge = lua.LNumber(http.StatusRequestHeaderFieldsTooLarge)
	return StatusRequestHeaderFieldsTooLarge
}

// lua_StatusRequestTimeout_getter 获取常量 StatusRequestTimeout 的值
// Lua 用法: local value = mypkg.StatusRequestTimeout
// 注意: 常量只读，无 setter
func lua_StatusRequestTimeout_getter(L *lua.LState) lua.LValue {
	var StatusRequestTimeout = lua.LNumber(http.StatusRequestTimeout)
	return StatusRequestTimeout
}

// lua_StatusRequestURITooLong_getter 获取常量 StatusRequestURITooLong 的值
// Lua 用法: local value = mypkg.StatusRequestURITooLong
// 注意: 常量只读，无 setter
func lua_StatusRequestURITooLong_getter(L *lua.LState) lua.LValue {
	var StatusRequestURITooLong = lua.LNumber(http.StatusRequestURITooLong)
	return StatusRequestURITooLong
}

// lua_StatusRequestedRangeNotSatisfiable_getter 获取常量 StatusRequestedRangeNotSatisfiable 的值
// Lua 用法: local value = mypkg.StatusRequestedRangeNotSatisfiable
// 注意: 常量只读，无 setter
func lua_StatusRequestedRangeNotSatisfiable_getter(L *lua.LState) lua.LValue {
	var StatusRequestedRangeNotSatisfiable = lua.LNumber(http.StatusRequestedRangeNotSatisfiable)
	return StatusRequestedRangeNotSatisfiable
}

// lua_StatusResetContent_getter 获取常量 StatusResetContent 的值
// Lua 用法: local value = mypkg.StatusResetContent
// 注意: 常量只读，无 setter
func lua_StatusResetContent_getter(L *lua.LState) lua.LValue {
	var StatusResetContent = lua.LNumber(http.StatusResetContent)
	return StatusResetContent
}

// lua_StatusSeeOther_getter 获取常量 StatusSeeOther 的值
// Lua 用法: local value = mypkg.StatusSeeOther
// 注意: 常量只读，无 setter
func lua_StatusSeeOther_getter(L *lua.LState) lua.LValue {
	var StatusSeeOther = lua.LNumber(http.StatusSeeOther)
	return StatusSeeOther
}

// lua_StatusServiceUnavailable_getter 获取常量 StatusServiceUnavailable 的值
// Lua 用法: local value = mypkg.StatusServiceUnavailable
// 注意: 常量只读，无 setter
func lua_StatusServiceUnavailable_getter(L *lua.LState) lua.LValue {
	var StatusServiceUnavailable = lua.LNumber(http.StatusServiceUnavailable)
	return StatusServiceUnavailable
}

// lua_StatusSwitchingProtocols_getter 获取常量 StatusSwitchingProtocols 的值
// Lua 用法: local value = mypkg.StatusSwitchingProtocols
// 注意: 常量只读，无 setter
func lua_StatusSwitchingProtocols_getter(L *lua.LState) lua.LValue {
	var StatusSwitchingProtocols = lua.LNumber(http.StatusSwitchingProtocols)
	return StatusSwitchingProtocols
}

// lua_StatusTeapot_getter 获取常量 StatusTeapot 的值
// Lua 用法: local value = mypkg.StatusTeapot
// 注意: 常量只读，无 setter
func lua_StatusTeapot_getter(L *lua.LState) lua.LValue {
	var StatusTeapot = lua.LNumber(http.StatusTeapot)
	return StatusTeapot
}

// lua_StatusTemporaryRedirect_getter 获取常量 StatusTemporaryRedirect 的值
// Lua 用法: local value = mypkg.StatusTemporaryRedirect
// 注意: 常量只读，无 setter
func lua_StatusTemporaryRedirect_getter(L *lua.LState) lua.LValue {
	var StatusTemporaryRedirect = lua.LNumber(http.StatusTemporaryRedirect)
	return StatusTemporaryRedirect
}

// lua_StatusTooEarly_getter 获取常量 StatusTooEarly 的值
// Lua 用法: local value = mypkg.StatusTooEarly
// 注意: 常量只读，无 setter
func lua_StatusTooEarly_getter(L *lua.LState) lua.LValue {
	var StatusTooEarly = lua.LNumber(http.StatusTooEarly)
	return StatusTooEarly
}

// lua_StatusTooManyRequests_getter 获取常量 StatusTooManyRequests 的值
// Lua 用法: local value = mypkg.StatusTooManyRequests
// 注意: 常量只读，无 setter
func lua_StatusTooManyRequests_getter(L *lua.LState) lua.LValue {
	var StatusTooManyRequests = lua.LNumber(http.StatusTooManyRequests)
	return StatusTooManyRequests
}

// lua_StatusUnauthorized_getter 获取常量 StatusUnauthorized 的值
// Lua 用法: local value = mypkg.StatusUnauthorized
// 注意: 常量只读，无 setter
func lua_StatusUnauthorized_getter(L *lua.LState) lua.LValue {
	var StatusUnauthorized = lua.LNumber(http.StatusUnauthorized)
	return StatusUnauthorized
}

// lua_StatusUnavailableForLegalReasons_getter 获取常量 StatusUnavailableForLegalReasons 的值
// Lua 用法: local value = mypkg.StatusUnavailableForLegalReasons
// 注意: 常量只读，无 setter
func lua_StatusUnavailableForLegalReasons_getter(L *lua.LState) lua.LValue {
	var StatusUnavailableForLegalReasons = lua.LNumber(http.StatusUnavailableForLegalReasons)
	return StatusUnavailableForLegalReasons
}

// lua_StatusUnprocessableEntity_getter 获取常量 StatusUnprocessableEntity 的值
// Lua 用法: local value = mypkg.StatusUnprocessableEntity
// 注意: 常量只读，无 setter
func lua_StatusUnprocessableEntity_getter(L *lua.LState) lua.LValue {
	var StatusUnprocessableEntity = lua.LNumber(http.StatusUnprocessableEntity)
	return StatusUnprocessableEntity
}

// lua_StatusUnsupportedMediaType_getter 获取常量 StatusUnsupportedMediaType 的值
// Lua 用法: local value = mypkg.StatusUnsupportedMediaType
// 注意: 常量只读，无 setter
func lua_StatusUnsupportedMediaType_getter(L *lua.LState) lua.LValue {
	var StatusUnsupportedMediaType = lua.LNumber(http.StatusUnsupportedMediaType)
	return StatusUnsupportedMediaType
}

// lua_StatusUpgradeRequired_getter 获取常量 StatusUpgradeRequired 的值
// Lua 用法: local value = mypkg.StatusUpgradeRequired
// 注意: 常量只读，无 setter
func lua_StatusUpgradeRequired_getter(L *lua.LState) lua.LValue {
	var StatusUpgradeRequired = lua.LNumber(http.StatusUpgradeRequired)
	return StatusUpgradeRequired
}

// lua_StatusUseProxy_getter 获取常量 StatusUseProxy 的值
// Lua 用法: local value = mypkg.StatusUseProxy
// 注意: 常量只读，无 setter
func lua_StatusUseProxy_getter(L *lua.LState) lua.LValue {
	var StatusUseProxy = lua.LNumber(http.StatusUseProxy)
	return StatusUseProxy
}

// lua_StatusVariantAlsoNegotiates_getter 获取常量 StatusVariantAlsoNegotiates 的值
// Lua 用法: local value = mypkg.StatusVariantAlsoNegotiates
// 注意: 常量只读，无 setter
func lua_StatusVariantAlsoNegotiates_getter(L *lua.LState) lua.LValue {
	var StatusVariantAlsoNegotiates = lua.LNumber(http.StatusVariantAlsoNegotiates)
	return StatusVariantAlsoNegotiates
}

// lua_TimeFormat_getter 获取常量 TimeFormat 的值
// Lua 用法: local value = mypkg.TimeFormat
// 注意: 常量只读，无 setter
func lua_TimeFormat_getter(L *lua.LState) lua.LValue {
	var TimeFormat = lua.LString(http.TimeFormat)
	return TimeFormat
}

// lua_TrailerPrefix_getter 获取常量 TrailerPrefix 的值
// Lua 用法: local value = mypkg.TrailerPrefix
// 注意: 常量只读，无 setter
func lua_TrailerPrefix_getter(L *lua.LState) lua.LValue {
	var TrailerPrefix = lua.LString(http.TrailerPrefix)
	return TrailerPrefix
}

// loader 模块加载函数
// 当 Lua 调用 require("http") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"DefaultClient":                       lua_DefaultClient_getter,
		"DefaultServeMux":                     lua_DefaultServeMux_getter,
		"DefaultTransport":                    lua_DefaultTransport_getter,
		"ErrAbortHandler":                     lua_ErrAbortHandler_getter,
		"ErrBodyNotAllowed":                   lua_ErrBodyNotAllowed_getter,
		"ErrBodyReadAfterClose":               lua_ErrBodyReadAfterClose_getter,
		"ErrContentLength":                    lua_ErrContentLength_getter,
		"ErrHandlerTimeout":                   lua_ErrHandlerTimeout_getter,
		"ErrHeaderTooLong":                    lua_ErrHeaderTooLong_getter,
		"ErrHijacked":                         lua_ErrHijacked_getter,
		"ErrLineTooLong":                      lua_ErrLineTooLong_getter,
		"ErrMissingBoundary":                  lua_ErrMissingBoundary_getter,
		"ErrMissingContentLength":             lua_ErrMissingContentLength_getter,
		"ErrMissingFile":                      lua_ErrMissingFile_getter,
		"ErrNoCookie":                         lua_ErrNoCookie_getter,
		"ErrNoLocation":                       lua_ErrNoLocation_getter,
		"ErrNotMultipart":                     lua_ErrNotMultipart_getter,
		"ErrNotSupported":                     lua_ErrNotSupported_getter,
		"ErrSchemeMismatch":                   lua_ErrSchemeMismatch_getter,
		"ErrServerClosed":                     lua_ErrServerClosed_getter,
		"ErrShortBody":                        lua_ErrShortBody_getter,
		"ErrSkipAltProtocol":                  lua_ErrSkipAltProtocol_getter,
		"ErrUnexpectedTrailer":                lua_ErrUnexpectedTrailer_getter,
		"ErrUseLastResponse":                  lua_ErrUseLastResponse_getter,
		"ErrWriteAfterFlush":                  lua_ErrWriteAfterFlush_getter,
		"DefaultMaxHeaderBytes":               lua_DefaultMaxHeaderBytes_getter,
		"DefaultMaxIdleConnsPerHost":          lua_DefaultMaxIdleConnsPerHost_getter,
		"MethodConnect":                       lua_MethodConnect_getter,
		"MethodDelete":                        lua_MethodDelete_getter,
		"MethodGet":                           lua_MethodGet_getter,
		"MethodHead":                          lua_MethodHead_getter,
		"MethodOptions":                       lua_MethodOptions_getter,
		"MethodPatch":                         lua_MethodPatch_getter,
		"MethodPost":                          lua_MethodPost_getter,
		"MethodPut":                           lua_MethodPut_getter,
		"MethodTrace":                         lua_MethodTrace_getter,
		"SameSiteDefaultMode":                 lua_SameSiteDefaultMode_getter,
		"SameSiteLaxMode":                     lua_SameSiteLaxMode_getter,
		"SameSiteNoneMode":                    lua_SameSiteNoneMode_getter,
		"SameSiteStrictMode":                  lua_SameSiteStrictMode_getter,
		"StateActive":                         lua_StateActive_getter,
		"StateClosed":                         lua_StateClosed_getter,
		"StateHijacked":                       lua_StateHijacked_getter,
		"StateIdle":                           lua_StateIdle_getter,
		"StateNew":                            lua_StateNew_getter,
		"StatusAccepted":                      lua_StatusAccepted_getter,
		"StatusAlreadyReported":               lua_StatusAlreadyReported_getter,
		"StatusBadGateway":                    lua_StatusBadGateway_getter,
		"StatusBadRequest":                    lua_StatusBadRequest_getter,
		"StatusConflict":                      lua_StatusConflict_getter,
		"StatusContinue":                      lua_StatusContinue_getter,
		"StatusCreated":                       lua_StatusCreated_getter,
		"StatusEarlyHints":                    lua_StatusEarlyHints_getter,
		"StatusExpectationFailed":             lua_StatusExpectationFailed_getter,
		"StatusFailedDependency":              lua_StatusFailedDependency_getter,
		"StatusForbidden":                     lua_StatusForbidden_getter,
		"StatusFound":                         lua_StatusFound_getter,
		"StatusGatewayTimeout":                lua_StatusGatewayTimeout_getter,
		"StatusGone":                          lua_StatusGone_getter,
		"StatusHTTPVersionNotSupported":       lua_StatusHTTPVersionNotSupported_getter,
		"StatusIMUsed":                        lua_StatusIMUsed_getter,
		"StatusInsufficientStorage":           lua_StatusInsufficientStorage_getter,
		"StatusInternalServerError":           lua_StatusInternalServerError_getter,
		"StatusLengthRequired":                lua_StatusLengthRequired_getter,
		"StatusLocked":                        lua_StatusLocked_getter,
		"StatusLoopDetected":                  lua_StatusLoopDetected_getter,
		"StatusMethodNotAllowed":              lua_StatusMethodNotAllowed_getter,
		"StatusMisdirectedRequest":            lua_StatusMisdirectedRequest_getter,
		"StatusMovedPermanently":              lua_StatusMovedPermanently_getter,
		"StatusMultiStatus":                   lua_StatusMultiStatus_getter,
		"StatusMultipleChoices":               lua_StatusMultipleChoices_getter,
		"StatusNetworkAuthenticationRequired": lua_StatusNetworkAuthenticationRequired_getter,
		"StatusNoContent":                     lua_StatusNoContent_getter,
		"StatusNonAuthoritativeInfo":          lua_StatusNonAuthoritativeInfo_getter,
		"StatusNotAcceptable":                 lua_StatusNotAcceptable_getter,
		"StatusNotExtended":                   lua_StatusNotExtended_getter,
		"StatusNotFound":                      lua_StatusNotFound_getter,
		"StatusNotImplemented":                lua_StatusNotImplemented_getter,
		"StatusNotModified":                   lua_StatusNotModified_getter,
		"StatusOK":                            lua_StatusOK_getter,
		"StatusPartialContent":                lua_StatusPartialContent_getter,
		"StatusPaymentRequired":               lua_StatusPaymentRequired_getter,
		"StatusPermanentRedirect":             lua_StatusPermanentRedirect_getter,
		"StatusPreconditionFailed":            lua_StatusPreconditionFailed_getter,
		"StatusPreconditionRequired":          lua_StatusPreconditionRequired_getter,
		"StatusProcessing":                    lua_StatusProcessing_getter,
		"StatusProxyAuthRequired":             lua_StatusProxyAuthRequired_getter,
		"StatusRequestEntityTooLarge":         lua_StatusRequestEntityTooLarge_getter,
		"StatusRequestHeaderFieldsTooLarge":   lua_StatusRequestHeaderFieldsTooLarge_getter,
		"StatusRequestTimeout":                lua_StatusRequestTimeout_getter,
		"StatusRequestURITooLong":             lua_StatusRequestURITooLong_getter,
		"StatusRequestedRangeNotSatisfiable":  lua_StatusRequestedRangeNotSatisfiable_getter,
		"StatusResetContent":                  lua_StatusResetContent_getter,
		"StatusSeeOther":                      lua_StatusSeeOther_getter,
		"StatusServiceUnavailable":            lua_StatusServiceUnavailable_getter,
		"StatusSwitchingProtocols":            lua_StatusSwitchingProtocols_getter,
		"StatusTeapot":                        lua_StatusTeapot_getter,
		"StatusTemporaryRedirect":             lua_StatusTemporaryRedirect_getter,
		"StatusTooEarly":                      lua_StatusTooEarly_getter,
		"StatusTooManyRequests":               lua_StatusTooManyRequests_getter,
		"StatusUnauthorized":                  lua_StatusUnauthorized_getter,
		"StatusUnavailableForLegalReasons":    lua_StatusUnavailableForLegalReasons_getter,
		"StatusUnprocessableEntity":           lua_StatusUnprocessableEntity_getter,
		"StatusUnsupportedMediaType":          lua_StatusUnsupportedMediaType_getter,
		"StatusUpgradeRequired":               lua_StatusUpgradeRequired_getter,
		"StatusUseProxy":                      lua_StatusUseProxy_getter,
		"StatusVariantAlsoNegotiates":         lua_StatusVariantAlsoNegotiates_getter,
		"TimeFormat":                          lua_TimeFormat_getter,
		"TrailerPrefix":                       lua_TrailerPrefix_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"DefaultClient":           lua_DefaultClient_setter,
		"DefaultServeMux":         lua_DefaultServeMux_setter,
		"DefaultTransport":        lua_DefaultTransport_setter,
		"ErrAbortHandler":         lua_ErrAbortHandler_setter,
		"ErrBodyNotAllowed":       lua_ErrBodyNotAllowed_setter,
		"ErrBodyReadAfterClose":   lua_ErrBodyReadAfterClose_setter,
		"ErrContentLength":        lua_ErrContentLength_setter,
		"ErrHandlerTimeout":       lua_ErrHandlerTimeout_setter,
		"ErrHeaderTooLong":        lua_ErrHeaderTooLong_setter,
		"ErrHijacked":             lua_ErrHijacked_setter,
		"ErrLineTooLong":          lua_ErrLineTooLong_setter,
		"ErrMissingBoundary":      lua_ErrMissingBoundary_setter,
		"ErrMissingContentLength": lua_ErrMissingContentLength_setter,
		"ErrMissingFile":          lua_ErrMissingFile_setter,
		"ErrNoCookie":             lua_ErrNoCookie_setter,
		"ErrNoLocation":           lua_ErrNoLocation_setter,
		"ErrNotMultipart":         lua_ErrNotMultipart_setter,
		"ErrNotSupported":         lua_ErrNotSupported_setter,
		"ErrSchemeMismatch":       lua_ErrSchemeMismatch_setter,
		"ErrServerClosed":         lua_ErrServerClosed_setter,
		"ErrShortBody":            lua_ErrShortBody_setter,
		"ErrSkipAltProtocol":      lua_ErrSkipAltProtocol_setter,
		"ErrUnexpectedTrailer":    lua_ErrUnexpectedTrailer_setter,
		"ErrUseLastResponse":      lua_ErrUseLastResponse_setter,
		"ErrWriteAfterFlush":      lua_ErrWriteAfterFlush_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("AllowQuerySemicolons", L.NewFunction(lua_AllowQuerySemicolons))
	tb.RawSetString("CanonicalHeaderKey", L.NewFunction(lua_CanonicalHeaderKey))
	tb.RawSetString("DetectContentType", L.NewFunction(lua_DetectContentType))
	tb.RawSetString("Error", L.NewFunction(lua_Error))
	tb.RawSetString("FS", L.NewFunction(lua_FS))
	tb.RawSetString("FileServer", L.NewFunction(lua_FileServer))
	tb.RawSetString("FileServerFS", L.NewFunction(lua_FileServerFS))
	tb.RawSetString("Get", L.NewFunction(lua_Get))
	tb.RawSetString("Handle", L.NewFunction(lua_Handle))
	tb.RawSetString("HandleFunc", L.NewFunction(lua_HandleFunc))
	tb.RawSetString("Head", L.NewFunction(lua_Head))
	tb.RawSetString("ListenAndServe", L.NewFunction(lua_ListenAndServe))
	tb.RawSetString("ListenAndServeTLS", L.NewFunction(lua_ListenAndServeTLS))
	tb.RawSetString("MaxBytesHandler", L.NewFunction(lua_MaxBytesHandler))
	tb.RawSetString("MaxBytesReader", L.NewFunction(lua_MaxBytesReader))
	tb.RawSetString("NewFileTransport", L.NewFunction(lua_NewFileTransport))
	tb.RawSetString("NewFileTransportFS", L.NewFunction(lua_NewFileTransportFS))
	tb.RawSetString("NewRequest", L.NewFunction(lua_NewRequest))
	tb.RawSetString("NewRequestWithContext", L.NewFunction(lua_NewRequestWithContext))
	tb.RawSetString("NewResponseController", L.NewFunction(lua_NewResponseController))
	tb.RawSetString("NewServeMux", L.NewFunction(lua_NewServeMux))
	tb.RawSetString("NotFound", L.NewFunction(lua_NotFound))
	tb.RawSetString("NotFoundHandler", L.NewFunction(lua_NotFoundHandler))
	tb.RawSetString("ParseCookie", L.NewFunction(lua_ParseCookie))
	tb.RawSetString("ParseHTTPVersion", L.NewFunction(lua_ParseHTTPVersion))
	tb.RawSetString("ParseSetCookie", L.NewFunction(lua_ParseSetCookie))
	tb.RawSetString("ParseTime", L.NewFunction(lua_ParseTime))
	tb.RawSetString("Post", L.NewFunction(lua_Post))
	tb.RawSetString("PostForm", L.NewFunction(lua_PostForm))
	tb.RawSetString("ProxyFromEnvironment", L.NewFunction(lua_ProxyFromEnvironment))
	tb.RawSetString("ProxyURL", L.NewFunction(lua_ProxyURL))
	tb.RawSetString("ReadRequest", L.NewFunction(lua_ReadRequest))
	tb.RawSetString("ReadResponse", L.NewFunction(lua_ReadResponse))
	tb.RawSetString("Redirect", L.NewFunction(lua_Redirect))
	tb.RawSetString("RedirectHandler", L.NewFunction(lua_RedirectHandler))
	tb.RawSetString("Serve", L.NewFunction(lua_Serve))
	tb.RawSetString("ServeContent", L.NewFunction(lua_ServeContent))
	tb.RawSetString("ServeFile", L.NewFunction(lua_ServeFile))
	tb.RawSetString("ServeFileFS", L.NewFunction(lua_ServeFileFS))
	tb.RawSetString("ServeTLS", L.NewFunction(lua_ServeTLS))
	tb.RawSetString("SetCookie", L.NewFunction(lua_SetCookie))
	tb.RawSetString("StatusText", L.NewFunction(lua_StatusText))
	tb.RawSetString("StripPrefix", L.NewFunction(lua_StripPrefix))
	tb.RawSetString("TimeoutHandler", L.NewFunction(lua_TimeoutHandler))

	// 注册所有类型
	registerClient(L, tb)
	registerCloseNotifier(L, tb)
	registerConnState(L, tb)
	registerCookie(L, tb)
	registerCookieJar(L, tb)
	registerDir(L, tb)
	registerFile(L, tb)
	registerFileSystem(L, tb)
	registerFlusher(L, tb)
	registerHTTP2Config(L, tb)
	registerHandler(L, tb)
	registerHeader(L, tb)
	registerHijacker(L, tb)
	registerMaxBytesError(L, tb)
	registerProtocolError(L, tb)
	registerProtocols(L, tb)
	registerPushOptions(L, tb)
	registerPusher(L, tb)
	registerRequest(L, tb)
	registerResponse(L, tb)
	registerResponseController(L, tb)
	registerResponseWriter(L, tb)
	registerRoundTripper(L, tb)
	registerSameSite(L, tb)
	registerServeMux(L, tb)
	registerServer(L, tb)
	registerTransport(L, tb)

	L.Push(tb)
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
//	local mypkg = require("http")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
