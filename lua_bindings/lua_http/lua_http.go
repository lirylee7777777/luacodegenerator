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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Client)
	if !ok {
		L.ArgError(1, "is not '*http.Client'")
		return nil
	}
	return obj
}

// ClientToLuaValue 将 Go *http.Client 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ClientToLuaValue(L *lua.LState, obj *http.Client) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Client")
}

// lua_Client_Transport_getter 获取 Client.Transport 字段值
// Lua 用法: local value = obj.Transport
func lua_Client_Transport_getter(L *lua.LState, obj *http.Client) int {
	var Transport = RoundTripperToLuaValue(L, obj.Transport)
	L.Push(Transport)
	return 1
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

// lua_Client_CheckRedirect_getter 获取 Client.CheckRedirect 字段值
// Lua 用法: local value = obj.CheckRedirect
func lua_Client_CheckRedirect_getter(L *lua.LState, obj *http.Client) int {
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
	L.Push(CheckRedirect)
	return 1
}

// lua_Client_CheckRedirect_setter 设置 Client.CheckRedirect 字段值
// Lua 用法: obj.CheckRedirect = value
func lua_Client_CheckRedirect_setter(L *lua.LState, obj *http.Client, index int) int {
	var CheckRedirect func(*http.Request, []*http.Request) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		CheckRedirect = func(a1 *http.Request, a2 []*http.Request) error {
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
func lua_Client_Jar_getter(L *lua.LState, obj *http.Client) int {
	var Jar = CookieJarToLuaValue(L, obj.Jar)
	L.Push(Jar)
	return 1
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
func lua_Client_Timeout_getter(L *lua.LState, obj *http.Client) int {
	var Timeout = lua.LNumber(obj.Timeout)
	L.Push(Timeout)
	return 1
}

// lua_Client_Timeout_setter 设置 Client.Timeout 字段值
// Lua 用法: obj.Timeout = value
func lua_Client_Timeout_setter(L *lua.LState, obj *http.Client, index int) int {
	var Timeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.Timeout = Timeout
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

func lua_Client_Post(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = converter.LuaValueToGoAny(L, L.Get(4)).(io.Reader)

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
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3)).(url.Values)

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

func lua_Client_CloseIdleConnections(L *lua.LState) int {
	if obj := LuaValueToClient(L, L.Get(1)); obj != nil {

		obj.CloseIdleConnections()

		return 0
	}
	L.ArgError(1, "does not 'CloseIdleConnections'")
	return 0
}

// registerClient 注册 Client 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerClient(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.Client")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToClient(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Get":
				L.Push(L.NewFunction(lua_Client_Get))
				return 1
			case "Do":
				L.Push(L.NewFunction(lua_Client_Do))
				return 1
			case "Post":
				L.Push(L.NewFunction(lua_Client_Post))
				return 1
			case "PostForm":
				L.Push(L.NewFunction(lua_Client_PostForm))
				return 1
			case "Head":
				L.Push(L.NewFunction(lua_Client_Head))
				return 1
			case "CloseIdleConnections":
				L.Push(L.NewFunction(lua_Client_CloseIdleConnections))
				return 1
			case "Transport":
				return lua_Client_Transport_getter(L, obj)
			case "CheckRedirect":
				return lua_Client_CheckRedirect_getter(L, obj)
			case "Jar":
				return lua_Client_Jar_getter(L, obj)
			case "Timeout":
				return lua_Client_Timeout_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToClient(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Transport":
				return lua_Client_Transport_setter(L, obj, 3)
			case "CheckRedirect":
				return lua_Client_CheckRedirect_setter(L, obj, 3)
			case "Jar":
				return lua_Client_Jar_setter(L, obj, 3)
			case "Timeout":
				return lua_Client_Timeout_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Client { return new(http.Client) }
	convertFunc := ClientToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Client"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.CloseNotifier)
	if !ok {
		L.ArgError(1, "is not 'http.CloseNotifier'")
		return nil
	}
	return obj
}

// CloseNotifierToLuaValue 将 Go http.CloseNotifier 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CloseNotifierToLuaValue(L *lua.LState, obj http.CloseNotifier) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.CloseNotifier")
}

func lua_CloseNotifier_CloseNotify(L *lua.LState) int {
	if obj := LuaValueToCloseNotifier(L, L.Get(1)); obj != nil {

		result1 := obj.CloseNotify()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseNotify'")
	return 0
}

// registerCloseNotifier 注册 CloseNotifier 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCloseNotifier(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.CloseNotifier")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCloseNotifier(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "CloseNotify":
				L.Push(L.NewFunction(lua_CloseNotifier_CloseNotify))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCloseNotifier(L, L.Get(1))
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
	creatorFunc := func() http.CloseNotifier { return nil }
	convertFunc := CloseNotifierToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CloseNotifier"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.ConnState)
	if !ok {
		L.ArgError(1, "is not '*http.ConnState'")
		return nil
	}
	return obj
}

// ConnStateToLuaValue 将 Go *http.ConnState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConnStateToLuaValue(L *lua.LState, obj *http.ConnState) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.ConnState")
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
	mt := L.NewTypeMetatable("http.ConnState")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToConnState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_ConnState_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToConnState(L, L.Get(1))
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
	creatorFunc := func() *http.ConnState { return new(http.ConnState) }
	convertFunc := ConnStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ConnState"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Cookie)
	if !ok {
		L.ArgError(1, "is not '*http.Cookie'")
		return nil
	}
	return obj
}

// CookieToLuaValue 将 Go *http.Cookie 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CookieToLuaValue(L *lua.LState, obj *http.Cookie) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Cookie")
}

// lua_Cookie_Name_getter 获取 Cookie.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Cookie_Name_getter(L *lua.LState, obj *http.Cookie) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_Cookie_Name_setter 设置 Cookie.Name 字段值
// Lua 用法: obj.Name = value
func lua_Cookie_Name_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Cookie_Value_getter 获取 Cookie.Value 字段值
// Lua 用法: local value = obj.Value
func lua_Cookie_Value_getter(L *lua.LState, obj *http.Cookie) int {
	var Value = lua.LString(obj.Value)
	L.Push(Value)
	return 1
}

// lua_Cookie_Value_setter 设置 Cookie.Value 字段值
// Lua 用法: obj.Value = value
func lua_Cookie_Value_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

// lua_Cookie_Quoted_getter 获取 Cookie.Quoted 字段值
// Lua 用法: local value = obj.Quoted
func lua_Cookie_Quoted_getter(L *lua.LState, obj *http.Cookie) int {
	var Quoted = lua.LBool(obj.Quoted)
	L.Push(Quoted)
	return 1
}

// lua_Cookie_Quoted_setter 设置 Cookie.Quoted 字段值
// Lua 用法: obj.Quoted = value
func lua_Cookie_Quoted_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Quoted = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Quoted = Quoted
	return 0
}

// lua_Cookie_Path_getter 获取 Cookie.Path 字段值
// Lua 用法: local value = obj.Path
func lua_Cookie_Path_getter(L *lua.LState, obj *http.Cookie) int {
	var Path = lua.LString(obj.Path)
	L.Push(Path)
	return 1
}

// lua_Cookie_Path_setter 设置 Cookie.Path 字段值
// Lua 用法: obj.Path = value
func lua_Cookie_Path_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Path = (string)(lua.LVAsString(L.Get(index)))
	obj.Path = Path
	return 0
}

// lua_Cookie_Domain_getter 获取 Cookie.Domain 字段值
// Lua 用法: local value = obj.Domain
func lua_Cookie_Domain_getter(L *lua.LState, obj *http.Cookie) int {
	var Domain = lua.LString(obj.Domain)
	L.Push(Domain)
	return 1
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
func lua_Cookie_Expires_getter(L *lua.LState, obj *http.Cookie) int {
	var Expires = converter.GoAnyToLuaValue(L, &obj.Expires)
	L.Push(Expires)
	return 1
}

// lua_Cookie_Expires_setter 设置 Cookie.Expires 字段值
// Lua 用法: obj.Expires = value
func lua_Cookie_Expires_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Expires time.Time
	if value := converter.LuaValueToGoAny(L, L.Get(index)).(*time.Time); value != nil {
		Expires = *value
	}
	obj.Expires = Expires
	return 0
}

// lua_Cookie_RawExpires_getter 获取 Cookie.RawExpires 字段值
// Lua 用法: local value = obj.RawExpires
func lua_Cookie_RawExpires_getter(L *lua.LState, obj *http.Cookie) int {
	var RawExpires = lua.LString(obj.RawExpires)
	L.Push(RawExpires)
	return 1
}

// lua_Cookie_RawExpires_setter 设置 Cookie.RawExpires 字段值
// Lua 用法: obj.RawExpires = value
func lua_Cookie_RawExpires_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var RawExpires = (string)(lua.LVAsString(L.Get(index)))
	obj.RawExpires = RawExpires
	return 0
}

// lua_Cookie_MaxAge_getter 获取 Cookie.MaxAge 字段值
// Lua 用法: local value = obj.MaxAge
func lua_Cookie_MaxAge_getter(L *lua.LState, obj *http.Cookie) int {
	var MaxAge = lua.LNumber(obj.MaxAge)
	L.Push(MaxAge)
	return 1
}

// lua_Cookie_MaxAge_setter 设置 Cookie.MaxAge 字段值
// Lua 用法: obj.MaxAge = value
func lua_Cookie_MaxAge_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var MaxAge = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxAge = MaxAge
	return 0
}

// lua_Cookie_Secure_getter 获取 Cookie.Secure 字段值
// Lua 用法: local value = obj.Secure
func lua_Cookie_Secure_getter(L *lua.LState, obj *http.Cookie) int {
	var Secure = lua.LBool(obj.Secure)
	L.Push(Secure)
	return 1
}

// lua_Cookie_Secure_setter 设置 Cookie.Secure 字段值
// Lua 用法: obj.Secure = value
func lua_Cookie_Secure_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Secure = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Secure = Secure
	return 0
}

// lua_Cookie_HttpOnly_getter 获取 Cookie.HttpOnly 字段值
// Lua 用法: local value = obj.HttpOnly
func lua_Cookie_HttpOnly_getter(L *lua.LState, obj *http.Cookie) int {
	var HttpOnly = lua.LBool(obj.HttpOnly)
	L.Push(HttpOnly)
	return 1
}

// lua_Cookie_HttpOnly_setter 设置 Cookie.HttpOnly 字段值
// Lua 用法: obj.HttpOnly = value
func lua_Cookie_HttpOnly_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var HttpOnly = (bool)(lua.LVAsBool(L.Get(index)))
	obj.HttpOnly = HttpOnly
	return 0
}

// lua_Cookie_SameSite_getter 获取 Cookie.SameSite 字段值
// Lua 用法: local value = obj.SameSite
func lua_Cookie_SameSite_getter(L *lua.LState, obj *http.Cookie) int {
	var SameSite = lua.LNumber(obj.SameSite)
	L.Push(SameSite)
	return 1
}

// lua_Cookie_SameSite_setter 设置 Cookie.SameSite 字段值
// Lua 用法: obj.SameSite = value
func lua_Cookie_SameSite_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var SameSite = (http.SameSite)(lua.LVAsNumber(L.Get(index)))
	obj.SameSite = SameSite
	return 0
}

// lua_Cookie_Partitioned_getter 获取 Cookie.Partitioned 字段值
// Lua 用法: local value = obj.Partitioned
func lua_Cookie_Partitioned_getter(L *lua.LState, obj *http.Cookie) int {
	var Partitioned = lua.LBool(obj.Partitioned)
	L.Push(Partitioned)
	return 1
}

// lua_Cookie_Partitioned_setter 设置 Cookie.Partitioned 字段值
// Lua 用法: obj.Partitioned = value
func lua_Cookie_Partitioned_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Partitioned = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Partitioned = Partitioned
	return 0
}

// lua_Cookie_Raw_getter 获取 Cookie.Raw 字段值
// Lua 用法: local value = obj.Raw
func lua_Cookie_Raw_getter(L *lua.LState, obj *http.Cookie) int {
	var Raw = lua.LString(obj.Raw)
	L.Push(Raw)
	return 1
}

// lua_Cookie_Raw_setter 设置 Cookie.Raw 字段值
// Lua 用法: obj.Raw = value
func lua_Cookie_Raw_setter(L *lua.LState, obj *http.Cookie, index int) int {
	var Raw = (string)(lua.LVAsString(L.Get(index)))
	obj.Raw = Raw
	return 0
}

// lua_Cookie_Unparsed_getter 获取 Cookie.Unparsed 字段值
// Lua 用法: local value = obj.Unparsed
func lua_Cookie_Unparsed_getter(L *lua.LState, obj *http.Cookie) int {
	var Unparsed = L.NewTable()
	if len(obj.Unparsed) > 0 {
		for _, gv := range obj.Unparsed {
			var Unparsed_item = lua.LString(gv)
			Unparsed.Append(Unparsed_item)
		}
	}
	L.Push(Unparsed)
	return 1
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
	mt := L.NewTypeMetatable("http.Cookie")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCookie(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Cookie_String))
				return 1
			case "Valid":
				L.Push(L.NewFunction(lua_Cookie_Valid))
				return 1
			case "Name":
				return lua_Cookie_Name_getter(L, obj)
			case "Value":
				return lua_Cookie_Value_getter(L, obj)
			case "Quoted":
				return lua_Cookie_Quoted_getter(L, obj)
			case "Path":
				return lua_Cookie_Path_getter(L, obj)
			case "Domain":
				return lua_Cookie_Domain_getter(L, obj)
			case "Expires":
				return lua_Cookie_Expires_getter(L, obj)
			case "RawExpires":
				return lua_Cookie_RawExpires_getter(L, obj)
			case "MaxAge":
				return lua_Cookie_MaxAge_getter(L, obj)
			case "Secure":
				return lua_Cookie_Secure_getter(L, obj)
			case "HttpOnly":
				return lua_Cookie_HttpOnly_getter(L, obj)
			case "SameSite":
				return lua_Cookie_SameSite_getter(L, obj)
			case "Partitioned":
				return lua_Cookie_Partitioned_getter(L, obj)
			case "Raw":
				return lua_Cookie_Raw_getter(L, obj)
			case "Unparsed":
				return lua_Cookie_Unparsed_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCookie(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Cookie_Name_setter(L, obj, 3)
			case "Value":
				return lua_Cookie_Value_setter(L, obj, 3)
			case "Quoted":
				return lua_Cookie_Quoted_setter(L, obj, 3)
			case "Path":
				return lua_Cookie_Path_setter(L, obj, 3)
			case "Domain":
				return lua_Cookie_Domain_setter(L, obj, 3)
			case "Expires":
				return lua_Cookie_Expires_setter(L, obj, 3)
			case "RawExpires":
				return lua_Cookie_RawExpires_setter(L, obj, 3)
			case "MaxAge":
				return lua_Cookie_MaxAge_setter(L, obj, 3)
			case "Secure":
				return lua_Cookie_Secure_setter(L, obj, 3)
			case "HttpOnly":
				return lua_Cookie_HttpOnly_setter(L, obj, 3)
			case "SameSite":
				return lua_Cookie_SameSite_setter(L, obj, 3)
			case "Partitioned":
				return lua_Cookie_Partitioned_setter(L, obj, 3)
			case "Raw":
				return lua_Cookie_Raw_setter(L, obj, 3)
			case "Unparsed":
				return lua_Cookie_Unparsed_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Cookie { return new(http.Cookie) }
	convertFunc := CookieToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Cookie"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.CookieJar)
	if !ok {
		L.ArgError(1, "is not 'http.CookieJar'")
		return nil
	}
	return obj
}

// CookieJarToLuaValue 将 Go http.CookieJar 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CookieJarToLuaValue(L *lua.LState, obj http.CookieJar) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.CookieJar")
}

func lua_CookieJar_SetCookies(L *lua.LState) int {
	if obj := LuaValueToCookieJar(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*url.URL)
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

func lua_CookieJar_Cookies(L *lua.LState) int {
	if obj := LuaValueToCookieJar(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*url.URL)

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

// registerCookieJar 注册 CookieJar 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCookieJar(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.CookieJar")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCookieJar(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "SetCookies":
				L.Push(L.NewFunction(lua_CookieJar_SetCookies))
				return 1
			case "Cookies":
				L.Push(L.NewFunction(lua_CookieJar_Cookies))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCookieJar(L, L.Get(1))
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
	creatorFunc := func() http.CookieJar { return nil }
	convertFunc := CookieJarToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CookieJar"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Dir)
	if !ok {
		L.ArgError(1, "is not '*http.Dir'")
		return nil
	}
	return obj
}

// DirToLuaValue 将 Go *http.Dir 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DirToLuaValue(L *lua.LState, obj *http.Dir) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Dir")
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
	mt := L.NewTypeMetatable("http.Dir")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDir(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Open":
				L.Push(L.NewFunction(lua_Dir_Open))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDir(L, L.Get(1))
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
	creatorFunc := func() *http.Dir { return new(http.Dir) }
	convertFunc := DirToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Dir"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.File)
	if !ok {
		L.ArgError(1, "is not 'http.File'")
		return nil
	}
	return obj
}

// FileToLuaValue 将 Go http.File 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileToLuaValue(L *lua.LState, obj http.File) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.File")
}

func lua_File_Readdir(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.Readdir(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoAnyToLuaValue(L, gv)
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

func lua_File_Stat(L *lua.LState) int {
	if obj := LuaValueToFile(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Stat()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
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
	mt := L.NewTypeMetatable("http.File")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFile(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Readdir":
				L.Push(L.NewFunction(lua_File_Readdir))
				return 1
			case "Stat":
				L.Push(L.NewFunction(lua_File_Stat))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFile(L, L.Get(1))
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
	creatorFunc := func() http.File { return nil }
	convertFunc := FileToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("File"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.FileSystem)
	if !ok {
		L.ArgError(1, "is not 'http.FileSystem'")
		return nil
	}
	return obj
}

// FileSystemToLuaValue 将 Go http.FileSystem 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FileSystemToLuaValue(L *lua.LState, obj http.FileSystem) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.FileSystem")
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
	mt := L.NewTypeMetatable("http.FileSystem")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFileSystem(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Open":
				L.Push(L.NewFunction(lua_FileSystem_Open))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFileSystem(L, L.Get(1))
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
	creatorFunc := func() http.FileSystem { return nil }
	convertFunc := FileSystemToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FileSystem"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.Flusher)
	if !ok {
		L.ArgError(1, "is not 'http.Flusher'")
		return nil
	}
	return obj
}

// FlusherToLuaValue 将 Go http.Flusher 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FlusherToLuaValue(L *lua.LState, obj http.Flusher) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Flusher")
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
	mt := L.NewTypeMetatable("http.Flusher")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlusher(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Flush":
				L.Push(L.NewFunction(lua_Flusher_Flush))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlusher(L, L.Get(1))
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
	creatorFunc := func() http.Flusher { return nil }
	convertFunc := FlusherToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Flusher"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.HTTP2Config)
	if !ok {
		L.ArgError(1, "is not '*http.HTTP2Config'")
		return nil
	}
	return obj
}

// HTTP2ConfigToLuaValue 将 Go *http.HTTP2Config 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HTTP2ConfigToLuaValue(L *lua.LState, obj *http.HTTP2Config) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.HTTP2Config")
}

// lua_HTTP2Config_MaxConcurrentStreams_getter 获取 HTTP2Config.MaxConcurrentStreams 字段值
// Lua 用法: local value = obj.MaxConcurrentStreams
func lua_HTTP2Config_MaxConcurrentStreams_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxConcurrentStreams = lua.LNumber(obj.MaxConcurrentStreams)
	L.Push(MaxConcurrentStreams)
	return 1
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
func lua_HTTP2Config_MaxDecoderHeaderTableSize_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxDecoderHeaderTableSize = lua.LNumber(obj.MaxDecoderHeaderTableSize)
	L.Push(MaxDecoderHeaderTableSize)
	return 1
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
func lua_HTTP2Config_MaxEncoderHeaderTableSize_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxEncoderHeaderTableSize = lua.LNumber(obj.MaxEncoderHeaderTableSize)
	L.Push(MaxEncoderHeaderTableSize)
	return 1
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
func lua_HTTP2Config_MaxReadFrameSize_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxReadFrameSize = lua.LNumber(obj.MaxReadFrameSize)
	L.Push(MaxReadFrameSize)
	return 1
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
func lua_HTTP2Config_MaxReceiveBufferPerConnection_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxReceiveBufferPerConnection = lua.LNumber(obj.MaxReceiveBufferPerConnection)
	L.Push(MaxReceiveBufferPerConnection)
	return 1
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
func lua_HTTP2Config_MaxReceiveBufferPerStream_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var MaxReceiveBufferPerStream = lua.LNumber(obj.MaxReceiveBufferPerStream)
	L.Push(MaxReceiveBufferPerStream)
	return 1
}

// lua_HTTP2Config_MaxReceiveBufferPerStream_setter 设置 HTTP2Config.MaxReceiveBufferPerStream 字段值
// Lua 用法: obj.MaxReceiveBufferPerStream = value
func lua_HTTP2Config_MaxReceiveBufferPerStream_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var MaxReceiveBufferPerStream = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxReceiveBufferPerStream = MaxReceiveBufferPerStream
	return 0
}

// lua_HTTP2Config_SendPingTimeout_getter 获取 HTTP2Config.SendPingTimeout 字段值
// Lua 用法: local value = obj.SendPingTimeout
func lua_HTTP2Config_SendPingTimeout_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var SendPingTimeout = lua.LNumber(obj.SendPingTimeout)
	L.Push(SendPingTimeout)
	return 1
}

// lua_HTTP2Config_SendPingTimeout_setter 设置 HTTP2Config.SendPingTimeout 字段值
// Lua 用法: obj.SendPingTimeout = value
func lua_HTTP2Config_SendPingTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var SendPingTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.SendPingTimeout = SendPingTimeout
	return 0
}

// lua_HTTP2Config_PingTimeout_getter 获取 HTTP2Config.PingTimeout 字段值
// Lua 用法: local value = obj.PingTimeout
func lua_HTTP2Config_PingTimeout_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var PingTimeout = lua.LNumber(obj.PingTimeout)
	L.Push(PingTimeout)
	return 1
}

// lua_HTTP2Config_PingTimeout_setter 设置 HTTP2Config.PingTimeout 字段值
// Lua 用法: obj.PingTimeout = value
func lua_HTTP2Config_PingTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var PingTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.PingTimeout = PingTimeout
	return 0
}

// lua_HTTP2Config_WriteByteTimeout_getter 获取 HTTP2Config.WriteByteTimeout 字段值
// Lua 用法: local value = obj.WriteByteTimeout
func lua_HTTP2Config_WriteByteTimeout_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var WriteByteTimeout = lua.LNumber(obj.WriteByteTimeout)
	L.Push(WriteByteTimeout)
	return 1
}

// lua_HTTP2Config_WriteByteTimeout_setter 设置 HTTP2Config.WriteByteTimeout 字段值
// Lua 用法: obj.WriteByteTimeout = value
func lua_HTTP2Config_WriteByteTimeout_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var WriteByteTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WriteByteTimeout = WriteByteTimeout
	return 0
}

// lua_HTTP2Config_PermitProhibitedCipherSuites_getter 获取 HTTP2Config.PermitProhibitedCipherSuites 字段值
// Lua 用法: local value = obj.PermitProhibitedCipherSuites
func lua_HTTP2Config_PermitProhibitedCipherSuites_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var PermitProhibitedCipherSuites = lua.LBool(obj.PermitProhibitedCipherSuites)
	L.Push(PermitProhibitedCipherSuites)
	return 1
}

// lua_HTTP2Config_PermitProhibitedCipherSuites_setter 设置 HTTP2Config.PermitProhibitedCipherSuites 字段值
// Lua 用法: obj.PermitProhibitedCipherSuites = value
func lua_HTTP2Config_PermitProhibitedCipherSuites_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var PermitProhibitedCipherSuites = (bool)(lua.LVAsBool(L.Get(index)))
	obj.PermitProhibitedCipherSuites = PermitProhibitedCipherSuites
	return 0
}

// lua_HTTP2Config_CountError_getter 获取 HTTP2Config.CountError 字段值
// Lua 用法: local value = obj.CountError
func lua_HTTP2Config_CountError_getter(L *lua.LState, obj *http.HTTP2Config) int {
	var CountError = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))

		obj.CountError(arg1)

		return 0
	})
	L.Push(CountError)
	return 1
}

// lua_HTTP2Config_CountError_setter 设置 HTTP2Config.CountError 字段值
// Lua 用法: obj.CountError = value
func lua_HTTP2Config_CountError_setter(L *lua.LState, obj *http.HTTP2Config, index int) int {
	var CountError func(string)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		CountError = func(a1 string) {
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

// registerHTTP2Config 注册 HTTP2Config 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHTTP2Config(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.HTTP2Config")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHTTP2Config(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MaxConcurrentStreams":
				return lua_HTTP2Config_MaxConcurrentStreams_getter(L, obj)
			case "MaxDecoderHeaderTableSize":
				return lua_HTTP2Config_MaxDecoderHeaderTableSize_getter(L, obj)
			case "MaxEncoderHeaderTableSize":
				return lua_HTTP2Config_MaxEncoderHeaderTableSize_getter(L, obj)
			case "MaxReadFrameSize":
				return lua_HTTP2Config_MaxReadFrameSize_getter(L, obj)
			case "MaxReceiveBufferPerConnection":
				return lua_HTTP2Config_MaxReceiveBufferPerConnection_getter(L, obj)
			case "MaxReceiveBufferPerStream":
				return lua_HTTP2Config_MaxReceiveBufferPerStream_getter(L, obj)
			case "SendPingTimeout":
				return lua_HTTP2Config_SendPingTimeout_getter(L, obj)
			case "PingTimeout":
				return lua_HTTP2Config_PingTimeout_getter(L, obj)
			case "WriteByteTimeout":
				return lua_HTTP2Config_WriteByteTimeout_getter(L, obj)
			case "PermitProhibitedCipherSuites":
				return lua_HTTP2Config_PermitProhibitedCipherSuites_getter(L, obj)
			case "CountError":
				return lua_HTTP2Config_CountError_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHTTP2Config(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MaxConcurrentStreams":
				return lua_HTTP2Config_MaxConcurrentStreams_setter(L, obj, 3)
			case "MaxDecoderHeaderTableSize":
				return lua_HTTP2Config_MaxDecoderHeaderTableSize_setter(L, obj, 3)
			case "MaxEncoderHeaderTableSize":
				return lua_HTTP2Config_MaxEncoderHeaderTableSize_setter(L, obj, 3)
			case "MaxReadFrameSize":
				return lua_HTTP2Config_MaxReadFrameSize_setter(L, obj, 3)
			case "MaxReceiveBufferPerConnection":
				return lua_HTTP2Config_MaxReceiveBufferPerConnection_setter(L, obj, 3)
			case "MaxReceiveBufferPerStream":
				return lua_HTTP2Config_MaxReceiveBufferPerStream_setter(L, obj, 3)
			case "SendPingTimeout":
				return lua_HTTP2Config_SendPingTimeout_setter(L, obj, 3)
			case "PingTimeout":
				return lua_HTTP2Config_PingTimeout_setter(L, obj, 3)
			case "WriteByteTimeout":
				return lua_HTTP2Config_WriteByteTimeout_setter(L, obj, 3)
			case "PermitProhibitedCipherSuites":
				return lua_HTTP2Config_PermitProhibitedCipherSuites_setter(L, obj, 3)
			case "CountError":
				return lua_HTTP2Config_CountError_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.HTTP2Config { return new(http.HTTP2Config) }
	convertFunc := HTTP2ConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("HTTP2Config"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.Handler)
	if !ok {
		L.ArgError(1, "is not 'http.Handler'")
		return nil
	}
	return obj
}

// HandlerToLuaValue 将 Go http.Handler 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HandlerToLuaValue(L *lua.LState, obj http.Handler) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Handler")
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
	mt := L.NewTypeMetatable("http.Handler")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHandler(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ServeHTTP":
				L.Push(L.NewFunction(lua_Handler_ServeHTTP))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHandler(L, L.Get(1))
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
	creatorFunc := func() http.Handler { return nil }
	convertFunc := HandlerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Handler"))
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

// Go 类型: *http.Header
// Lua 类型: Header
// Metatable 名称: http.Header
// LuaValueToHeader 将 Lua 值转换为 Go *http.Header 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *http.Header: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHeader(L *lua.LState, lv lua.LValue) *http.Header {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Header)
	if !ok {
		L.ArgError(1, "is not '*http.Header'")
		return nil
	}
	return obj
}

// HeaderToLuaValue 将 Go *http.Header 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HeaderToLuaValue(L *lua.LState, obj *http.Header) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Header")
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

func lua_Header_Del(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.Del(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Del'")
	return 0
}

func lua_Header_Write(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

		result1 := obj.Write(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_Header_Clone(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {

		result1 := obj.Clone()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Clone'")
	return 0
}

func lua_Header_WriteSubset(L *lua.LState) int {
	if obj := LuaValueToHeader(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3)).(map[string]bool)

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
	mt := L.NewTypeMetatable("http.Header")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHeader(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Add":
				L.Push(L.NewFunction(lua_Header_Add))
				return 1
			case "Set":
				L.Push(L.NewFunction(lua_Header_Set))
				return 1
			case "Get":
				L.Push(L.NewFunction(lua_Header_Get))
				return 1
			case "Values":
				L.Push(L.NewFunction(lua_Header_Values))
				return 1
			case "Del":
				L.Push(L.NewFunction(lua_Header_Del))
				return 1
			case "Write":
				L.Push(L.NewFunction(lua_Header_Write))
				return 1
			case "Clone":
				L.Push(L.NewFunction(lua_Header_Clone))
				return 1
			case "WriteSubset":
				L.Push(L.NewFunction(lua_Header_WriteSubset))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHeader(L, L.Get(1))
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
	creatorFunc := func() *http.Header { return new(http.Header) }
	convertFunc := HeaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Header"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.Hijacker)
	if !ok {
		L.ArgError(1, "is not 'http.Hijacker'")
		return nil
	}
	return obj
}

// HijackerToLuaValue 将 Go http.Hijacker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HijackerToLuaValue(L *lua.LState, obj http.Hijacker) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Hijacker")
}

func lua_Hijacker_Hijack(L *lua.LState) int {
	if obj := LuaValueToHijacker(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Hijack()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoAnyToLuaValue(L, result2)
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
	mt := L.NewTypeMetatable("http.Hijacker")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHijacker(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Hijack":
				L.Push(L.NewFunction(lua_Hijacker_Hijack))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHijacker(L, L.Get(1))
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
	creatorFunc := func() http.Hijacker { return nil }
	convertFunc := HijackerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Hijacker"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.MaxBytesError)
	if !ok {
		L.ArgError(1, "is not '*http.MaxBytesError'")
		return nil
	}
	return obj
}

// MaxBytesErrorToLuaValue 将 Go *http.MaxBytesError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MaxBytesErrorToLuaValue(L *lua.LState, obj *http.MaxBytesError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.MaxBytesError")
}

// lua_MaxBytesError_Limit_getter 获取 MaxBytesError.Limit 字段值
// Lua 用法: local value = obj.Limit
func lua_MaxBytesError_Limit_getter(L *lua.LState, obj *http.MaxBytesError) int {
	var Limit = lua.LNumber(obj.Limit)
	L.Push(Limit)
	return 1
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
	mt := L.NewTypeMetatable("http.MaxBytesError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMaxBytesError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_MaxBytesError_Error))
				return 1
			case "Limit":
				return lua_MaxBytesError_Limit_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToMaxBytesError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Limit":
				return lua_MaxBytesError_Limit_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.MaxBytesError { return new(http.MaxBytesError) }
	convertFunc := MaxBytesErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MaxBytesError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.ProtocolError)
	if !ok {
		L.ArgError(1, "is not '*http.ProtocolError'")
		return nil
	}
	return obj
}

// ProtocolErrorToLuaValue 将 Go *http.ProtocolError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProtocolErrorToLuaValue(L *lua.LState, obj *http.ProtocolError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.ProtocolError")
}

// lua_ProtocolError_ErrorString_getter 获取 ProtocolError.ErrorString 字段值
// Lua 用法: local value = obj.ErrorString
func lua_ProtocolError_ErrorString_getter(L *lua.LState, obj *http.ProtocolError) int {
	var ErrorString = lua.LString(obj.ErrorString)
	L.Push(ErrorString)
	return 1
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
	mt := L.NewTypeMetatable("http.ProtocolError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProtocolError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_ProtocolError_Error))
				return 1
			case "Is":
				L.Push(L.NewFunction(lua_ProtocolError_Is))
				return 1
			case "ErrorString":
				return lua_ProtocolError_ErrorString_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProtocolError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ErrorString":
				return lua_ProtocolError_ErrorString_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.ProtocolError { return new(http.ProtocolError) }
	convertFunc := ProtocolErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ProtocolError"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Protocols)
	if !ok {
		L.ArgError(1, "is not '*http.Protocols'")
		return nil
	}
	return obj
}

// ProtocolsToLuaValue 将 Go *http.Protocols 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ProtocolsToLuaValue(L *lua.LState, obj *http.Protocols) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Protocols")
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

func lua_Protocols_SetHTTP1(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetHTTP1(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetHTTP1'")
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

func lua_Protocols_SetHTTP2(L *lua.LState) int {
	if obj := LuaValueToProtocols(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetHTTP2(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetHTTP2'")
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

// registerProtocols 注册 Protocols 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerProtocols(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.Protocols")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProtocols(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "HTTP1":
				L.Push(L.NewFunction(lua_Protocols_HTTP1))
				return 1
			case "SetHTTP1":
				L.Push(L.NewFunction(lua_Protocols_SetHTTP1))
				return 1
			case "HTTP2":
				L.Push(L.NewFunction(lua_Protocols_HTTP2))
				return 1
			case "SetHTTP2":
				L.Push(L.NewFunction(lua_Protocols_SetHTTP2))
				return 1
			case "UnencryptedHTTP2":
				L.Push(L.NewFunction(lua_Protocols_UnencryptedHTTP2))
				return 1
			case "SetUnencryptedHTTP2":
				L.Push(L.NewFunction(lua_Protocols_SetUnencryptedHTTP2))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Protocols_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToProtocols(L, L.Get(1))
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
	creatorFunc := func() *http.Protocols { return new(http.Protocols) }
	convertFunc := ProtocolsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Protocols"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.PushOptions)
	if !ok {
		L.ArgError(1, "is not '*http.PushOptions'")
		return nil
	}
	return obj
}

// PushOptionsToLuaValue 将 Go *http.PushOptions 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PushOptionsToLuaValue(L *lua.LState, obj *http.PushOptions) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.PushOptions")
}

// lua_PushOptions_Method_getter 获取 PushOptions.Method 字段值
// Lua 用法: local value = obj.Method
func lua_PushOptions_Method_getter(L *lua.LState, obj *http.PushOptions) int {
	var Method = lua.LString(obj.Method)
	L.Push(Method)
	return 1
}

// lua_PushOptions_Method_setter 设置 PushOptions.Method 字段值
// Lua 用法: obj.Method = value
func lua_PushOptions_Method_setter(L *lua.LState, obj *http.PushOptions, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
	return 0
}

// lua_PushOptions_Header_getter 获取 PushOptions.Header 字段值
// Lua 用法: local value = obj.Header
func lua_PushOptions_Header_getter(L *lua.LState, obj *http.PushOptions) int {
	var Header = converter.GoAnyToLuaValue(L, obj.Header)
	L.Push(Header)
	return 1
}

// lua_PushOptions_Header_setter 设置 PushOptions.Header 字段值
// Lua 用法: obj.Header = value
func lua_PushOptions_Header_setter(L *lua.LState, obj *http.PushOptions, index int) int {
	var Header = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.Header = Header
	return 0
}

// registerPushOptions 注册 PushOptions 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPushOptions(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.PushOptions")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPushOptions(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Method":
				return lua_PushOptions_Method_getter(L, obj)
			case "Header":
				return lua_PushOptions_Header_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPushOptions(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Method":
				return lua_PushOptions_Method_setter(L, obj, 3)
			case "Header":
				return lua_PushOptions_Header_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.PushOptions { return new(http.PushOptions) }
	convertFunc := PushOptionsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PushOptions"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.Pusher)
	if !ok {
		L.ArgError(1, "is not 'http.Pusher'")
		return nil
	}
	return obj
}

// PusherToLuaValue 将 Go http.Pusher 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PusherToLuaValue(L *lua.LState, obj http.Pusher) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Pusher")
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
	mt := L.NewTypeMetatable("http.Pusher")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPusher(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Push":
				L.Push(L.NewFunction(lua_Pusher_Push))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPusher(L, L.Get(1))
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
	creatorFunc := func() http.Pusher { return nil }
	convertFunc := PusherToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Pusher"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Request)
	if !ok {
		L.ArgError(1, "is not '*http.Request'")
		return nil
	}
	return obj
}

// RequestToLuaValue 将 Go *http.Request 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RequestToLuaValue(L *lua.LState, obj *http.Request) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Request")
}

// lua_Request_Method_getter 获取 Request.Method 字段值
// Lua 用法: local value = obj.Method
func lua_Request_Method_getter(L *lua.LState, obj *http.Request) int {
	var Method = lua.LString(obj.Method)
	L.Push(Method)
	return 1
}

// lua_Request_Method_setter 设置 Request.Method 字段值
// Lua 用法: obj.Method = value
func lua_Request_Method_setter(L *lua.LState, obj *http.Request, index int) int {
	var Method = (string)(lua.LVAsString(L.Get(index)))
	obj.Method = Method
	return 0
}

// lua_Request_URL_getter 获取 Request.URL 字段值
// Lua 用法: local value = obj.URL
func lua_Request_URL_getter(L *lua.LState, obj *http.Request) int {
	var URL = converter.GoAnyToLuaValue(L, obj.URL)
	L.Push(URL)
	return 1
}

// lua_Request_URL_setter 设置 Request.URL 字段值
// Lua 用法: obj.URL = value
func lua_Request_URL_setter(L *lua.LState, obj *http.Request, index int) int {
	var URL = converter.LuaValueToGoAny(L, L.Get(index)).(*url.URL)
	obj.URL = URL
	return 0
}

// lua_Request_Proto_getter 获取 Request.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_Request_Proto_getter(L *lua.LState, obj *http.Request) int {
	var Proto = lua.LString(obj.Proto)
	L.Push(Proto)
	return 1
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
func lua_Request_ProtoMajor_getter(L *lua.LState, obj *http.Request) int {
	var ProtoMajor = lua.LNumber(obj.ProtoMajor)
	L.Push(ProtoMajor)
	return 1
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
func lua_Request_ProtoMinor_getter(L *lua.LState, obj *http.Request) int {
	var ProtoMinor = lua.LNumber(obj.ProtoMinor)
	L.Push(ProtoMinor)
	return 1
}

// lua_Request_ProtoMinor_setter 设置 Request.ProtoMinor 字段值
// Lua 用法: obj.ProtoMinor = value
func lua_Request_ProtoMinor_setter(L *lua.LState, obj *http.Request, index int) int {
	var ProtoMinor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMinor = ProtoMinor
	return 0
}

// lua_Request_Header_getter 获取 Request.Header 字段值
// Lua 用法: local value = obj.Header
func lua_Request_Header_getter(L *lua.LState, obj *http.Request) int {
	var Header = converter.GoAnyToLuaValue(L, obj.Header)
	L.Push(Header)
	return 1
}

// lua_Request_Header_setter 设置 Request.Header 字段值
// Lua 用法: obj.Header = value
func lua_Request_Header_setter(L *lua.LState, obj *http.Request, index int) int {
	var Header = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.Header = Header
	return 0
}

// lua_Request_Body_getter 获取 Request.Body 字段值
// Lua 用法: local value = obj.Body
func lua_Request_Body_getter(L *lua.LState, obj *http.Request) int {
	var Body = converter.GoAnyToLuaValue(L, obj.Body)
	L.Push(Body)
	return 1
}

// lua_Request_Body_setter 设置 Request.Body 字段值
// Lua 用法: obj.Body = value
func lua_Request_Body_setter(L *lua.LState, obj *http.Request, index int) int {
	var Body = converter.LuaValueToGoAny(L, L.Get(index)).(io.ReadCloser)
	obj.Body = Body
	return 0
}

// lua_Request_GetBody_getter 获取 Request.GetBody 字段值
// Lua 用法: local value = obj.GetBody
func lua_Request_GetBody_getter(L *lua.LState, obj *http.Request) int {
	var GetBody = L.NewFunction(func(L *lua.LState) int {

		result1, result2 := obj.GetBody()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(GetBody)
	return 1
}

// lua_Request_GetBody_setter 设置 Request.GetBody 字段值
// Lua 用法: obj.GetBody = value
func lua_Request_GetBody_setter(L *lua.LState, obj *http.Request, index int) int {
	var GetBody func() (io.ReadCloser, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		GetBody = func() (io.ReadCloser, error) {
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(io.ReadCloser)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.GetBody = GetBody
	return 0
}

// lua_Request_ContentLength_getter 获取 Request.ContentLength 字段值
// Lua 用法: local value = obj.ContentLength
func lua_Request_ContentLength_getter(L *lua.LState, obj *http.Request) int {
	var ContentLength = lua.LNumber(obj.ContentLength)
	L.Push(ContentLength)
	return 1
}

// lua_Request_ContentLength_setter 设置 Request.ContentLength 字段值
// Lua 用法: obj.ContentLength = value
func lua_Request_ContentLength_setter(L *lua.LState, obj *http.Request, index int) int {
	var ContentLength = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.ContentLength = ContentLength
	return 0
}

// lua_Request_TransferEncoding_getter 获取 Request.TransferEncoding 字段值
// Lua 用法: local value = obj.TransferEncoding
func lua_Request_TransferEncoding_getter(L *lua.LState, obj *http.Request) int {
	var TransferEncoding = L.NewTable()
	if len(obj.TransferEncoding) > 0 {
		for _, gv := range obj.TransferEncoding {
			var TransferEncoding_item = lua.LString(gv)
			TransferEncoding.Append(TransferEncoding_item)
		}
	}
	L.Push(TransferEncoding)
	return 1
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

// lua_Request_Close_getter 获取 Request.Close 字段值
// Lua 用法: local value = obj.Close
func lua_Request_Close_getter(L *lua.LState, obj *http.Request) int {
	var Close = lua.LBool(obj.Close)
	L.Push(Close)
	return 1
}

// lua_Request_Close_setter 设置 Request.Close 字段值
// Lua 用法: obj.Close = value
func lua_Request_Close_setter(L *lua.LState, obj *http.Request, index int) int {
	var Close = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Close = Close
	return 0
}

// lua_Request_Host_getter 获取 Request.Host 字段值
// Lua 用法: local value = obj.Host
func lua_Request_Host_getter(L *lua.LState, obj *http.Request) int {
	var Host = lua.LString(obj.Host)
	L.Push(Host)
	return 1
}

// lua_Request_Host_setter 设置 Request.Host 字段值
// Lua 用法: obj.Host = value
func lua_Request_Host_setter(L *lua.LState, obj *http.Request, index int) int {
	var Host = (string)(lua.LVAsString(L.Get(index)))
	obj.Host = Host
	return 0
}

// lua_Request_Form_getter 获取 Request.Form 字段值
// Lua 用法: local value = obj.Form
func lua_Request_Form_getter(L *lua.LState, obj *http.Request) int {
	var Form = converter.GoAnyToLuaValue(L, obj.Form)
	L.Push(Form)
	return 1
}

// lua_Request_Form_setter 设置 Request.Form 字段值
// Lua 用法: obj.Form = value
func lua_Request_Form_setter(L *lua.LState, obj *http.Request, index int) int {
	var Form = converter.LuaValueToGoAny(L, L.Get(index)).(url.Values)
	obj.Form = Form
	return 0
}

// lua_Request_PostForm_getter 获取 Request.PostForm 字段值
// Lua 用法: local value = obj.PostForm
func lua_Request_PostForm_getter(L *lua.LState, obj *http.Request) int {
	var PostForm = converter.GoAnyToLuaValue(L, obj.PostForm)
	L.Push(PostForm)
	return 1
}

// lua_Request_PostForm_setter 设置 Request.PostForm 字段值
// Lua 用法: obj.PostForm = value
func lua_Request_PostForm_setter(L *lua.LState, obj *http.Request, index int) int {
	var PostForm = converter.LuaValueToGoAny(L, L.Get(index)).(url.Values)
	obj.PostForm = PostForm
	return 0
}

// lua_Request_MultipartForm_getter 获取 Request.MultipartForm 字段值
// Lua 用法: local value = obj.MultipartForm
func lua_Request_MultipartForm_getter(L *lua.LState, obj *http.Request) int {
	var MultipartForm = converter.GoAnyToLuaValue(L, obj.MultipartForm)
	L.Push(MultipartForm)
	return 1
}

// lua_Request_MultipartForm_setter 设置 Request.MultipartForm 字段值
// Lua 用法: obj.MultipartForm = value
func lua_Request_MultipartForm_setter(L *lua.LState, obj *http.Request, index int) int {
	var MultipartForm = converter.LuaValueToGoAny(L, L.Get(index)).(*multipart.Form)
	obj.MultipartForm = MultipartForm
	return 0
}

// lua_Request_Trailer_getter 获取 Request.Trailer 字段值
// Lua 用法: local value = obj.Trailer
func lua_Request_Trailer_getter(L *lua.LState, obj *http.Request) int {
	var Trailer = converter.GoAnyToLuaValue(L, obj.Trailer)
	L.Push(Trailer)
	return 1
}

// lua_Request_Trailer_setter 设置 Request.Trailer 字段值
// Lua 用法: obj.Trailer = value
func lua_Request_Trailer_setter(L *lua.LState, obj *http.Request, index int) int {
	var Trailer = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.Trailer = Trailer
	return 0
}

// lua_Request_RemoteAddr_getter 获取 Request.RemoteAddr 字段值
// Lua 用法: local value = obj.RemoteAddr
func lua_Request_RemoteAddr_getter(L *lua.LState, obj *http.Request) int {
	var RemoteAddr = lua.LString(obj.RemoteAddr)
	L.Push(RemoteAddr)
	return 1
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
func lua_Request_RequestURI_getter(L *lua.LState, obj *http.Request) int {
	var RequestURI = lua.LString(obj.RequestURI)
	L.Push(RequestURI)
	return 1
}

// lua_Request_RequestURI_setter 设置 Request.RequestURI 字段值
// Lua 用法: obj.RequestURI = value
func lua_Request_RequestURI_setter(L *lua.LState, obj *http.Request, index int) int {
	var RequestURI = (string)(lua.LVAsString(L.Get(index)))
	obj.RequestURI = RequestURI
	return 0
}

// lua_Request_TLS_getter 获取 Request.TLS 字段值
// Lua 用法: local value = obj.TLS
func lua_Request_TLS_getter(L *lua.LState, obj *http.Request) int {
	var TLS = converter.GoAnyToLuaValue(L, obj.TLS)
	L.Push(TLS)
	return 1
}

// lua_Request_TLS_setter 设置 Request.TLS 字段值
// Lua 用法: obj.TLS = value
func lua_Request_TLS_setter(L *lua.LState, obj *http.Request, index int) int {
	var TLS = converter.LuaValueToGoAny(L, L.Get(index)).(*tls.ConnectionState)
	obj.TLS = TLS
	return 0
}

// lua_Request_Response_getter 获取 Request.Response 字段值
// Lua 用法: local value = obj.Response
func lua_Request_Response_getter(L *lua.LState, obj *http.Request) int {
	var Response = ResponseToLuaValue(L, obj.Response)
	L.Push(Response)
	return 1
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

// lua_Request_Pattern_getter 获取 Request.Pattern 字段值
// Lua 用法: local value = obj.Pattern
func lua_Request_Pattern_getter(L *lua.LState, obj *http.Request) int {
	var Pattern = lua.LString(obj.Pattern)
	L.Push(Pattern)
	return 1
}

// lua_Request_Pattern_setter 设置 Request.Pattern 字段值
// Lua 用法: obj.Pattern = value
func lua_Request_Pattern_setter(L *lua.LState, obj *http.Request, index int) int {
	var Pattern = (string)(lua.LVAsString(L.Get(index)))
	obj.Pattern = Pattern
	return 0
}

func lua_Request_Context(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1 := obj.Context()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Context'")
	return 0
}

func lua_Request_WithContext(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(context.Context)

		result1 := obj.WithContext(arg1)

		var lresult1 = RequestToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WithContext'")
	return 0
}

func lua_Request_Clone(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(context.Context)

		result1 := obj.Clone(arg1)

		var lresult1 = RequestToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Clone'")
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

func lua_Request_MultipartReader(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MultipartReader()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MultipartReader'")
	return 0
}

func lua_Request_Write(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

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
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

		result1 := obj.WriteProxy(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteProxy'")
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

func lua_Request_FormFile(L *lua.LState) int {
	if obj := LuaValueToRequest(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.FormFile(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoAnyToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'FormFile'")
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

// registerRequest 注册 Request 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRequest(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.Request")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRequest(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Context":
				L.Push(L.NewFunction(lua_Request_Context))
				return 1
			case "WithContext":
				L.Push(L.NewFunction(lua_Request_WithContext))
				return 1
			case "Clone":
				L.Push(L.NewFunction(lua_Request_Clone))
				return 1
			case "ProtoAtLeast":
				L.Push(L.NewFunction(lua_Request_ProtoAtLeast))
				return 1
			case "UserAgent":
				L.Push(L.NewFunction(lua_Request_UserAgent))
				return 1
			case "Cookies":
				L.Push(L.NewFunction(lua_Request_Cookies))
				return 1
			case "CookiesNamed":
				L.Push(L.NewFunction(lua_Request_CookiesNamed))
				return 1
			case "Cookie":
				L.Push(L.NewFunction(lua_Request_Cookie))
				return 1
			case "AddCookie":
				L.Push(L.NewFunction(lua_Request_AddCookie))
				return 1
			case "Referer":
				L.Push(L.NewFunction(lua_Request_Referer))
				return 1
			case "MultipartReader":
				L.Push(L.NewFunction(lua_Request_MultipartReader))
				return 1
			case "Write":
				L.Push(L.NewFunction(lua_Request_Write))
				return 1
			case "WriteProxy":
				L.Push(L.NewFunction(lua_Request_WriteProxy))
				return 1
			case "BasicAuth":
				L.Push(L.NewFunction(lua_Request_BasicAuth))
				return 1
			case "SetBasicAuth":
				L.Push(L.NewFunction(lua_Request_SetBasicAuth))
				return 1
			case "ParseForm":
				L.Push(L.NewFunction(lua_Request_ParseForm))
				return 1
			case "ParseMultipartForm":
				L.Push(L.NewFunction(lua_Request_ParseMultipartForm))
				return 1
			case "FormValue":
				L.Push(L.NewFunction(lua_Request_FormValue))
				return 1
			case "PostFormValue":
				L.Push(L.NewFunction(lua_Request_PostFormValue))
				return 1
			case "FormFile":
				L.Push(L.NewFunction(lua_Request_FormFile))
				return 1
			case "PathValue":
				L.Push(L.NewFunction(lua_Request_PathValue))
				return 1
			case "SetPathValue":
				L.Push(L.NewFunction(lua_Request_SetPathValue))
				return 1
			case "Method":
				return lua_Request_Method_getter(L, obj)
			case "URL":
				return lua_Request_URL_getter(L, obj)
			case "Proto":
				return lua_Request_Proto_getter(L, obj)
			case "ProtoMajor":
				return lua_Request_ProtoMajor_getter(L, obj)
			case "ProtoMinor":
				return lua_Request_ProtoMinor_getter(L, obj)
			case "Header":
				return lua_Request_Header_getter(L, obj)
			case "Body":
				return lua_Request_Body_getter(L, obj)
			case "GetBody":
				return lua_Request_GetBody_getter(L, obj)
			case "ContentLength":
				return lua_Request_ContentLength_getter(L, obj)
			case "TransferEncoding":
				return lua_Request_TransferEncoding_getter(L, obj)
			case "Close":
				return lua_Request_Close_getter(L, obj)
			case "Host":
				return lua_Request_Host_getter(L, obj)
			case "Form":
				return lua_Request_Form_getter(L, obj)
			case "PostForm":
				return lua_Request_PostForm_getter(L, obj)
			case "MultipartForm":
				return lua_Request_MultipartForm_getter(L, obj)
			case "Trailer":
				return lua_Request_Trailer_getter(L, obj)
			case "RemoteAddr":
				return lua_Request_RemoteAddr_getter(L, obj)
			case "RequestURI":
				return lua_Request_RequestURI_getter(L, obj)
			case "TLS":
				return lua_Request_TLS_getter(L, obj)
			case "Response":
				return lua_Request_Response_getter(L, obj)
			case "Pattern":
				return lua_Request_Pattern_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRequest(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Method":
				return lua_Request_Method_setter(L, obj, 3)
			case "URL":
				return lua_Request_URL_setter(L, obj, 3)
			case "Proto":
				return lua_Request_Proto_setter(L, obj, 3)
			case "ProtoMajor":
				return lua_Request_ProtoMajor_setter(L, obj, 3)
			case "ProtoMinor":
				return lua_Request_ProtoMinor_setter(L, obj, 3)
			case "Header":
				return lua_Request_Header_setter(L, obj, 3)
			case "Body":
				return lua_Request_Body_setter(L, obj, 3)
			case "GetBody":
				return lua_Request_GetBody_setter(L, obj, 3)
			case "ContentLength":
				return lua_Request_ContentLength_setter(L, obj, 3)
			case "TransferEncoding":
				return lua_Request_TransferEncoding_setter(L, obj, 3)
			case "Close":
				return lua_Request_Close_setter(L, obj, 3)
			case "Host":
				return lua_Request_Host_setter(L, obj, 3)
			case "Form":
				return lua_Request_Form_setter(L, obj, 3)
			case "PostForm":
				return lua_Request_PostForm_setter(L, obj, 3)
			case "MultipartForm":
				return lua_Request_MultipartForm_setter(L, obj, 3)
			case "Trailer":
				return lua_Request_Trailer_setter(L, obj, 3)
			case "RemoteAddr":
				return lua_Request_RemoteAddr_setter(L, obj, 3)
			case "RequestURI":
				return lua_Request_RequestURI_setter(L, obj, 3)
			case "TLS":
				return lua_Request_TLS_setter(L, obj, 3)
			case "Response":
				return lua_Request_Response_setter(L, obj, 3)
			case "Pattern":
				return lua_Request_Pattern_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Request { return new(http.Request) }
	convertFunc := RequestToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Request"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Response)
	if !ok {
		L.ArgError(1, "is not '*http.Response'")
		return nil
	}
	return obj
}

// ResponseToLuaValue 将 Go *http.Response 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseToLuaValue(L *lua.LState, obj *http.Response) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Response")
}

// lua_Response_Status_getter 获取 Response.Status 字段值
// Lua 用法: local value = obj.Status
func lua_Response_Status_getter(L *lua.LState, obj *http.Response) int {
	var Status = lua.LString(obj.Status)
	L.Push(Status)
	return 1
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
func lua_Response_StatusCode_getter(L *lua.LState, obj *http.Response) int {
	var StatusCode = lua.LNumber(obj.StatusCode)
	L.Push(StatusCode)
	return 1
}

// lua_Response_StatusCode_setter 设置 Response.StatusCode 字段值
// Lua 用法: obj.StatusCode = value
func lua_Response_StatusCode_setter(L *lua.LState, obj *http.Response, index int) int {
	var StatusCode = (int)(lua.LVAsNumber(L.Get(index)))
	obj.StatusCode = StatusCode
	return 0
}

// lua_Response_Proto_getter 获取 Response.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_Response_Proto_getter(L *lua.LState, obj *http.Response) int {
	var Proto = lua.LString(obj.Proto)
	L.Push(Proto)
	return 1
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
func lua_Response_ProtoMajor_getter(L *lua.LState, obj *http.Response) int {
	var ProtoMajor = lua.LNumber(obj.ProtoMajor)
	L.Push(ProtoMajor)
	return 1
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
func lua_Response_ProtoMinor_getter(L *lua.LState, obj *http.Response) int {
	var ProtoMinor = lua.LNumber(obj.ProtoMinor)
	L.Push(ProtoMinor)
	return 1
}

// lua_Response_ProtoMinor_setter 设置 Response.ProtoMinor 字段值
// Lua 用法: obj.ProtoMinor = value
func lua_Response_ProtoMinor_setter(L *lua.LState, obj *http.Response, index int) int {
	var ProtoMinor = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ProtoMinor = ProtoMinor
	return 0
}

// lua_Response_Header_getter 获取 Response.Header 字段值
// Lua 用法: local value = obj.Header
func lua_Response_Header_getter(L *lua.LState, obj *http.Response) int {
	var Header = converter.GoAnyToLuaValue(L, obj.Header)
	L.Push(Header)
	return 1
}

// lua_Response_Header_setter 设置 Response.Header 字段值
// Lua 用法: obj.Header = value
func lua_Response_Header_setter(L *lua.LState, obj *http.Response, index int) int {
	var Header = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.Header = Header
	return 0
}

// lua_Response_Body_getter 获取 Response.Body 字段值
// Lua 用法: local value = obj.Body
func lua_Response_Body_getter(L *lua.LState, obj *http.Response) int {
	var Body = converter.GoAnyToLuaValue(L, obj.Body)
	L.Push(Body)
	return 1
}

// lua_Response_Body_setter 设置 Response.Body 字段值
// Lua 用法: obj.Body = value
func lua_Response_Body_setter(L *lua.LState, obj *http.Response, index int) int {
	var Body = converter.LuaValueToGoAny(L, L.Get(index)).(io.ReadCloser)
	obj.Body = Body
	return 0
}

// lua_Response_ContentLength_getter 获取 Response.ContentLength 字段值
// Lua 用法: local value = obj.ContentLength
func lua_Response_ContentLength_getter(L *lua.LState, obj *http.Response) int {
	var ContentLength = lua.LNumber(obj.ContentLength)
	L.Push(ContentLength)
	return 1
}

// lua_Response_ContentLength_setter 设置 Response.ContentLength 字段值
// Lua 用法: obj.ContentLength = value
func lua_Response_ContentLength_setter(L *lua.LState, obj *http.Response, index int) int {
	var ContentLength = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.ContentLength = ContentLength
	return 0
}

// lua_Response_TransferEncoding_getter 获取 Response.TransferEncoding 字段值
// Lua 用法: local value = obj.TransferEncoding
func lua_Response_TransferEncoding_getter(L *lua.LState, obj *http.Response) int {
	var TransferEncoding = L.NewTable()
	if len(obj.TransferEncoding) > 0 {
		for _, gv := range obj.TransferEncoding {
			var TransferEncoding_item = lua.LString(gv)
			TransferEncoding.Append(TransferEncoding_item)
		}
	}
	L.Push(TransferEncoding)
	return 1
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

// lua_Response_Close_getter 获取 Response.Close 字段值
// Lua 用法: local value = obj.Close
func lua_Response_Close_getter(L *lua.LState, obj *http.Response) int {
	var Close = lua.LBool(obj.Close)
	L.Push(Close)
	return 1
}

// lua_Response_Close_setter 设置 Response.Close 字段值
// Lua 用法: obj.Close = value
func lua_Response_Close_setter(L *lua.LState, obj *http.Response, index int) int {
	var Close = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Close = Close
	return 0
}

// lua_Response_Uncompressed_getter 获取 Response.Uncompressed 字段值
// Lua 用法: local value = obj.Uncompressed
func lua_Response_Uncompressed_getter(L *lua.LState, obj *http.Response) int {
	var Uncompressed = lua.LBool(obj.Uncompressed)
	L.Push(Uncompressed)
	return 1
}

// lua_Response_Uncompressed_setter 设置 Response.Uncompressed 字段值
// Lua 用法: obj.Uncompressed = value
func lua_Response_Uncompressed_setter(L *lua.LState, obj *http.Response, index int) int {
	var Uncompressed = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Uncompressed = Uncompressed
	return 0
}

// lua_Response_Trailer_getter 获取 Response.Trailer 字段值
// Lua 用法: local value = obj.Trailer
func lua_Response_Trailer_getter(L *lua.LState, obj *http.Response) int {
	var Trailer = converter.GoAnyToLuaValue(L, obj.Trailer)
	L.Push(Trailer)
	return 1
}

// lua_Response_Trailer_setter 设置 Response.Trailer 字段值
// Lua 用法: obj.Trailer = value
func lua_Response_Trailer_setter(L *lua.LState, obj *http.Response, index int) int {
	var Trailer = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.Trailer = Trailer
	return 0
}

// lua_Response_Request_getter 获取 Response.Request 字段值
// Lua 用法: local value = obj.Request
func lua_Response_Request_getter(L *lua.LState, obj *http.Response) int {
	var Request = RequestToLuaValue(L, obj.Request)
	L.Push(Request)
	return 1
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

// lua_Response_TLS_getter 获取 Response.TLS 字段值
// Lua 用法: local value = obj.TLS
func lua_Response_TLS_getter(L *lua.LState, obj *http.Response) int {
	var TLS = converter.GoAnyToLuaValue(L, obj.TLS)
	L.Push(TLS)
	return 1
}

// lua_Response_TLS_setter 设置 Response.TLS 字段值
// Lua 用法: obj.TLS = value
func lua_Response_TLS_setter(L *lua.LState, obj *http.Response, index int) int {
	var TLS = converter.LuaValueToGoAny(L, L.Get(index)).(*tls.ConnectionState)
	obj.TLS = TLS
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

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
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
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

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
	mt := L.NewTypeMetatable("http.Response")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponse(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Cookies":
				L.Push(L.NewFunction(lua_Response_Cookies))
				return 1
			case "Location":
				L.Push(L.NewFunction(lua_Response_Location))
				return 1
			case "ProtoAtLeast":
				L.Push(L.NewFunction(lua_Response_ProtoAtLeast))
				return 1
			case "Write":
				L.Push(L.NewFunction(lua_Response_Write))
				return 1
			case "Status":
				return lua_Response_Status_getter(L, obj)
			case "StatusCode":
				return lua_Response_StatusCode_getter(L, obj)
			case "Proto":
				return lua_Response_Proto_getter(L, obj)
			case "ProtoMajor":
				return lua_Response_ProtoMajor_getter(L, obj)
			case "ProtoMinor":
				return lua_Response_ProtoMinor_getter(L, obj)
			case "Header":
				return lua_Response_Header_getter(L, obj)
			case "Body":
				return lua_Response_Body_getter(L, obj)
			case "ContentLength":
				return lua_Response_ContentLength_getter(L, obj)
			case "TransferEncoding":
				return lua_Response_TransferEncoding_getter(L, obj)
			case "Close":
				return lua_Response_Close_getter(L, obj)
			case "Uncompressed":
				return lua_Response_Uncompressed_getter(L, obj)
			case "Trailer":
				return lua_Response_Trailer_getter(L, obj)
			case "Request":
				return lua_Response_Request_getter(L, obj)
			case "TLS":
				return lua_Response_TLS_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponse(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Status":
				return lua_Response_Status_setter(L, obj, 3)
			case "StatusCode":
				return lua_Response_StatusCode_setter(L, obj, 3)
			case "Proto":
				return lua_Response_Proto_setter(L, obj, 3)
			case "ProtoMajor":
				return lua_Response_ProtoMajor_setter(L, obj, 3)
			case "ProtoMinor":
				return lua_Response_ProtoMinor_setter(L, obj, 3)
			case "Header":
				return lua_Response_Header_setter(L, obj, 3)
			case "Body":
				return lua_Response_Body_setter(L, obj, 3)
			case "ContentLength":
				return lua_Response_ContentLength_setter(L, obj, 3)
			case "TransferEncoding":
				return lua_Response_TransferEncoding_setter(L, obj, 3)
			case "Close":
				return lua_Response_Close_setter(L, obj, 3)
			case "Uncompressed":
				return lua_Response_Uncompressed_setter(L, obj, 3)
			case "Trailer":
				return lua_Response_Trailer_setter(L, obj, 3)
			case "Request":
				return lua_Response_Request_setter(L, obj, 3)
			case "TLS":
				return lua_Response_TLS_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Response { return new(http.Response) }
	convertFunc := ResponseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Response"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.ResponseController)
	if !ok {
		L.ArgError(1, "is not '*http.ResponseController'")
		return nil
	}
	return obj
}

// ResponseControllerToLuaValue 将 Go *http.ResponseController 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseControllerToLuaValue(L *lua.LState, obj *http.ResponseController) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.ResponseController")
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

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoAnyToLuaValue(L, result2)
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
		if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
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
		if value := converter.LuaValueToGoAny(L, L.Get(2)).(*time.Time); value != nil {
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

// registerResponseController 注册 ResponseController 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResponseController(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.ResponseController")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponseController(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Flush":
				L.Push(L.NewFunction(lua_ResponseController_Flush))
				return 1
			case "Hijack":
				L.Push(L.NewFunction(lua_ResponseController_Hijack))
				return 1
			case "SetReadDeadline":
				L.Push(L.NewFunction(lua_ResponseController_SetReadDeadline))
				return 1
			case "SetWriteDeadline":
				L.Push(L.NewFunction(lua_ResponseController_SetWriteDeadline))
				return 1
			case "EnableFullDuplex":
				L.Push(L.NewFunction(lua_ResponseController_EnableFullDuplex))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponseController(L, L.Get(1))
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
	creatorFunc := func() *http.ResponseController { return new(http.ResponseController) }
	convertFunc := ResponseControllerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResponseController"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.ResponseWriter)
	if !ok {
		L.ArgError(1, "is not 'http.ResponseWriter'")
		return nil
	}
	return obj
}

// ResponseWriterToLuaValue 将 Go http.ResponseWriter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResponseWriterToLuaValue(L *lua.LState, obj http.ResponseWriter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.ResponseWriter")
}

func lua_ResponseWriter_Header(L *lua.LState) int {
	if obj := LuaValueToResponseWriter(L, L.Get(1)); obj != nil {

		result1 := obj.Header()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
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
	mt := L.NewTypeMetatable("http.ResponseWriter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponseWriter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Header":
				L.Push(L.NewFunction(lua_ResponseWriter_Header))
				return 1
			case "Write":
				L.Push(L.NewFunction(lua_ResponseWriter_Write))
				return 1
			case "WriteHeader":
				L.Push(L.NewFunction(lua_ResponseWriter_WriteHeader))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResponseWriter(L, L.Get(1))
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
	creatorFunc := func() http.ResponseWriter { return nil }
	convertFunc := ResponseWriterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResponseWriter"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(http.RoundTripper)
	if !ok {
		L.ArgError(1, "is not 'http.RoundTripper'")
		return nil
	}
	return obj
}

// RoundTripperToLuaValue 将 Go http.RoundTripper 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RoundTripperToLuaValue(L *lua.LState, obj http.RoundTripper) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.RoundTripper")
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
	mt := L.NewTypeMetatable("http.RoundTripper")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRoundTripper(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "RoundTrip":
				L.Push(L.NewFunction(lua_RoundTripper_RoundTrip))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToRoundTripper(L, L.Get(1))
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
	creatorFunc := func() http.RoundTripper { return nil }
	convertFunc := RoundTripperToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RoundTripper"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.SameSite)
	if !ok {
		L.ArgError(1, "is not '*http.SameSite'")
		return nil
	}
	return obj
}

// SameSiteToLuaValue 将 Go *http.SameSite 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SameSiteToLuaValue(L *lua.LState, obj *http.SameSite) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.SameSite")
} // registerSameSite 注册 SameSite 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSameSite(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.SameSite")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSameSite(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToSameSite(L, L.Get(1))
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
	creatorFunc := func() *http.SameSite { return new(http.SameSite) }
	convertFunc := SameSiteToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SameSite"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.ServeMux)
	if !ok {
		L.ArgError(1, "is not '*http.ServeMux'")
		return nil
	}
	return obj
}

// ServeMuxToLuaValue 将 Go *http.ServeMux 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ServeMuxToLuaValue(L *lua.LState, obj *http.ServeMux) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.ServeMux")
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
			arg2 = func(a1 http.ResponseWriter, a2 *http.Request) {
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

// registerServeMux 注册 ServeMux 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerServeMux(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.ServeMux")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToServeMux(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Handler":
				L.Push(L.NewFunction(lua_ServeMux_Handler))
				return 1
			case "ServeHTTP":
				L.Push(L.NewFunction(lua_ServeMux_ServeHTTP))
				return 1
			case "Handle":
				L.Push(L.NewFunction(lua_ServeMux_Handle))
				return 1
			case "HandleFunc":
				L.Push(L.NewFunction(lua_ServeMux_HandleFunc))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToServeMux(L, L.Get(1))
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
	creatorFunc := func() *http.ServeMux { return new(http.ServeMux) }
	convertFunc := ServeMuxToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ServeMux"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Server)
	if !ok {
		L.ArgError(1, "is not '*http.Server'")
		return nil
	}
	return obj
}

// ServerToLuaValue 将 Go *http.Server 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ServerToLuaValue(L *lua.LState, obj *http.Server) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Server")
}

// lua_Server_Addr_getter 获取 Server.Addr 字段值
// Lua 用法: local value = obj.Addr
func lua_Server_Addr_getter(L *lua.LState, obj *http.Server) int {
	var Addr = lua.LString(obj.Addr)
	L.Push(Addr)
	return 1
}

// lua_Server_Addr_setter 设置 Server.Addr 字段值
// Lua 用法: obj.Addr = value
func lua_Server_Addr_setter(L *lua.LState, obj *http.Server, index int) int {
	var Addr = (string)(lua.LVAsString(L.Get(index)))
	obj.Addr = Addr
	return 0
}

// lua_Server_Handler_getter 获取 Server.Handler 字段值
// Lua 用法: local value = obj.Handler
func lua_Server_Handler_getter(L *lua.LState, obj *http.Server) int {
	var Handler = HandlerToLuaValue(L, obj.Handler)
	L.Push(Handler)
	return 1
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

// lua_Server_DisableGeneralOptionsHandler_getter 获取 Server.DisableGeneralOptionsHandler 字段值
// Lua 用法: local value = obj.DisableGeneralOptionsHandler
func lua_Server_DisableGeneralOptionsHandler_getter(L *lua.LState, obj *http.Server) int {
	var DisableGeneralOptionsHandler = lua.LBool(obj.DisableGeneralOptionsHandler)
	L.Push(DisableGeneralOptionsHandler)
	return 1
}

// lua_Server_DisableGeneralOptionsHandler_setter 设置 Server.DisableGeneralOptionsHandler 字段值
// Lua 用法: obj.DisableGeneralOptionsHandler = value
func lua_Server_DisableGeneralOptionsHandler_setter(L *lua.LState, obj *http.Server, index int) int {
	var DisableGeneralOptionsHandler = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableGeneralOptionsHandler = DisableGeneralOptionsHandler
	return 0
}

// lua_Server_TLSConfig_getter 获取 Server.TLSConfig 字段值
// Lua 用法: local value = obj.TLSConfig
func lua_Server_TLSConfig_getter(L *lua.LState, obj *http.Server) int {
	var TLSConfig = converter.GoAnyToLuaValue(L, obj.TLSConfig)
	L.Push(TLSConfig)
	return 1
}

// lua_Server_TLSConfig_setter 设置 Server.TLSConfig 字段值
// Lua 用法: obj.TLSConfig = value
func lua_Server_TLSConfig_setter(L *lua.LState, obj *http.Server, index int) int {
	var TLSConfig = converter.LuaValueToGoAny(L, L.Get(index)).(*tls.Config)
	obj.TLSConfig = TLSConfig
	return 0
}

// lua_Server_ReadTimeout_getter 获取 Server.ReadTimeout 字段值
// Lua 用法: local value = obj.ReadTimeout
func lua_Server_ReadTimeout_getter(L *lua.LState, obj *http.Server) int {
	var ReadTimeout = lua.LNumber(obj.ReadTimeout)
	L.Push(ReadTimeout)
	return 1
}

// lua_Server_ReadTimeout_setter 设置 Server.ReadTimeout 字段值
// Lua 用法: obj.ReadTimeout = value
func lua_Server_ReadTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var ReadTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ReadTimeout = ReadTimeout
	return 0
}

// lua_Server_ReadHeaderTimeout_getter 获取 Server.ReadHeaderTimeout 字段值
// Lua 用法: local value = obj.ReadHeaderTimeout
func lua_Server_ReadHeaderTimeout_getter(L *lua.LState, obj *http.Server) int {
	var ReadHeaderTimeout = lua.LNumber(obj.ReadHeaderTimeout)
	L.Push(ReadHeaderTimeout)
	return 1
}

// lua_Server_ReadHeaderTimeout_setter 设置 Server.ReadHeaderTimeout 字段值
// Lua 用法: obj.ReadHeaderTimeout = value
func lua_Server_ReadHeaderTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var ReadHeaderTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ReadHeaderTimeout = ReadHeaderTimeout
	return 0
}

// lua_Server_WriteTimeout_getter 获取 Server.WriteTimeout 字段值
// Lua 用法: local value = obj.WriteTimeout
func lua_Server_WriteTimeout_getter(L *lua.LState, obj *http.Server) int {
	var WriteTimeout = lua.LNumber(obj.WriteTimeout)
	L.Push(WriteTimeout)
	return 1
}

// lua_Server_WriteTimeout_setter 设置 Server.WriteTimeout 字段值
// Lua 用法: obj.WriteTimeout = value
func lua_Server_WriteTimeout_setter(L *lua.LState, obj *http.Server, index int) int {
	var WriteTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.WriteTimeout = WriteTimeout
	return 0
}

// lua_Server_IdleTimeout_getter 获取 Server.IdleTimeout 字段值
// Lua 用法: local value = obj.IdleTimeout
func lua_Server_IdleTimeout_getter(L *lua.LState, obj *http.Server) int {
	var IdleTimeout = lua.LNumber(obj.IdleTimeout)
	L.Push(IdleTimeout)
	return 1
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
func lua_Server_MaxHeaderBytes_getter(L *lua.LState, obj *http.Server) int {
	var MaxHeaderBytes = lua.LNumber(obj.MaxHeaderBytes)
	L.Push(MaxHeaderBytes)
	return 1
}

// lua_Server_MaxHeaderBytes_setter 设置 Server.MaxHeaderBytes 字段值
// Lua 用法: obj.MaxHeaderBytes = value
func lua_Server_MaxHeaderBytes_setter(L *lua.LState, obj *http.Server, index int) int {
	var MaxHeaderBytes = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxHeaderBytes = MaxHeaderBytes
	return 0
}

// lua_Server_TLSNextProto_getter 获取 Server.TLSNextProto 字段值
// Lua 用法: local value = obj.TLSNextProto
func lua_Server_TLSNextProto_getter(L *lua.LState, obj *http.Server) int {
	var TLSNextProto = converter.GoAnyToLuaValue(L, obj.TLSNextProto)
	L.Push(TLSNextProto)
	return 1
}

// lua_Server_TLSNextProto_setter 设置 Server.TLSNextProto 字段值
// Lua 用法: obj.TLSNextProto = value
func lua_Server_TLSNextProto_setter(L *lua.LState, obj *http.Server, index int) int {
	var TLSNextProto = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]func(*http.Server, *tls.Conn, http.Handler))
	obj.TLSNextProto = TLSNextProto
	return 0
}

// lua_Server_ConnState_getter 获取 Server.ConnState 字段值
// Lua 用法: local value = obj.ConnState
func lua_Server_ConnState_getter(L *lua.LState, obj *http.Server) int {
	var ConnState = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(net.Conn)
		var arg2 = (http.ConnState)(lua.LVAsNumber(L.Get(2)))

		obj.ConnState(arg1, arg2)

		return 0
	})
	L.Push(ConnState)
	return 1
}

// lua_Server_ConnState_setter 设置 Server.ConnState 字段值
// Lua 用法: obj.ConnState = value
func lua_Server_ConnState_setter(L *lua.LState, obj *http.Server, index int) int {
	var ConnState func(net.Conn, http.ConnState)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		ConnState = func(a1 net.Conn, a2 http.ConnState) {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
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

// lua_Server_ErrorLog_getter 获取 Server.ErrorLog 字段值
// Lua 用法: local value = obj.ErrorLog
func lua_Server_ErrorLog_getter(L *lua.LState, obj *http.Server) int {
	var ErrorLog = converter.GoAnyToLuaValue(L, obj.ErrorLog)
	L.Push(ErrorLog)
	return 1
}

// lua_Server_ErrorLog_setter 设置 Server.ErrorLog 字段值
// Lua 用法: obj.ErrorLog = value
func lua_Server_ErrorLog_setter(L *lua.LState, obj *http.Server, index int) int {
	var ErrorLog = converter.LuaValueToGoAny(L, L.Get(index)).(*log.Logger)
	obj.ErrorLog = ErrorLog
	return 0
}

// lua_Server_BaseContext_getter 获取 Server.BaseContext 字段值
// Lua 用法: local value = obj.BaseContext
func lua_Server_BaseContext_getter(L *lua.LState, obj *http.Server) int {
	var BaseContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(net.Listener)

		result1 := obj.BaseContext(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(BaseContext)
	return 1
}

// lua_Server_BaseContext_setter 设置 Server.BaseContext 字段值
// Lua 用法: obj.BaseContext = value
func lua_Server_BaseContext_setter(L *lua.LState, obj *http.Server, index int) int {
	var BaseContext func(net.Listener) context.Context
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		BaseContext = func(a1 net.Listener) context.Context {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-1)).(context.Context)
			L.Pop(1)
			return r1
		}
	}
	obj.BaseContext = BaseContext
	return 0
}

// lua_Server_ConnContext_getter 获取 Server.ConnContext 字段值
// Lua 用法: local value = obj.ConnContext
func lua_Server_ConnContext_getter(L *lua.LState, obj *http.Server) int {
	var ConnContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
		var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(net.Conn)

		result1 := obj.ConnContext(arg1, arg2)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(ConnContext)
	return 1
}

// lua_Server_ConnContext_setter 设置 Server.ConnContext 字段值
// Lua 用法: obj.ConnContext = value
func lua_Server_ConnContext_setter(L *lua.LState, obj *http.Server, index int) int {
	var ConnContext func(context.Context, net.Conn) context.Context
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		ConnContext = func(a1 context.Context, a2 net.Conn) context.Context {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoAnyToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-1)).(context.Context)
			L.Pop(1)
			return r1
		}
	}
	obj.ConnContext = ConnContext
	return 0
}

// lua_Server_HTTP2_getter 获取 Server.HTTP2 字段值
// Lua 用法: local value = obj.HTTP2
func lua_Server_HTTP2_getter(L *lua.LState, obj *http.Server) int {
	var HTTP2 = HTTP2ConfigToLuaValue(L, obj.HTTP2)
	L.Push(HTTP2)
	return 1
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

// lua_Server_Protocols_getter 获取 Server.Protocols 字段值
// Lua 用法: local value = obj.Protocols
func lua_Server_Protocols_getter(L *lua.LState, obj *http.Server) int {
	var Protocols = ProtocolsToLuaValue(L, obj.Protocols)
	L.Push(Protocols)
	return 1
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

func lua_Server_Shutdown(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(context.Context)

		result1 := obj.Shutdown(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Shutdown'")
	return 0
}

func lua_Server_RegisterOnShutdown(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 func()
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func() {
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

func lua_Server_Serve(L *lua.LState) int {
	if obj := LuaValueToServer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(net.Listener)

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
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(net.Listener)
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

// registerServer 注册 Server 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerServer(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.Server")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToServer(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Close":
				L.Push(L.NewFunction(lua_Server_Close))
				return 1
			case "Shutdown":
				L.Push(L.NewFunction(lua_Server_Shutdown))
				return 1
			case "RegisterOnShutdown":
				L.Push(L.NewFunction(lua_Server_RegisterOnShutdown))
				return 1
			case "ListenAndServe":
				L.Push(L.NewFunction(lua_Server_ListenAndServe))
				return 1
			case "Serve":
				L.Push(L.NewFunction(lua_Server_Serve))
				return 1
			case "ServeTLS":
				L.Push(L.NewFunction(lua_Server_ServeTLS))
				return 1
			case "SetKeepAlivesEnabled":
				L.Push(L.NewFunction(lua_Server_SetKeepAlivesEnabled))
				return 1
			case "ListenAndServeTLS":
				L.Push(L.NewFunction(lua_Server_ListenAndServeTLS))
				return 1
			case "Addr":
				return lua_Server_Addr_getter(L, obj)
			case "Handler":
				return lua_Server_Handler_getter(L, obj)
			case "DisableGeneralOptionsHandler":
				return lua_Server_DisableGeneralOptionsHandler_getter(L, obj)
			case "TLSConfig":
				return lua_Server_TLSConfig_getter(L, obj)
			case "ReadTimeout":
				return lua_Server_ReadTimeout_getter(L, obj)
			case "ReadHeaderTimeout":
				return lua_Server_ReadHeaderTimeout_getter(L, obj)
			case "WriteTimeout":
				return lua_Server_WriteTimeout_getter(L, obj)
			case "IdleTimeout":
				return lua_Server_IdleTimeout_getter(L, obj)
			case "MaxHeaderBytes":
				return lua_Server_MaxHeaderBytes_getter(L, obj)
			case "TLSNextProto":
				return lua_Server_TLSNextProto_getter(L, obj)
			case "ConnState":
				return lua_Server_ConnState_getter(L, obj)
			case "ErrorLog":
				return lua_Server_ErrorLog_getter(L, obj)
			case "BaseContext":
				return lua_Server_BaseContext_getter(L, obj)
			case "ConnContext":
				return lua_Server_ConnContext_getter(L, obj)
			case "HTTP2":
				return lua_Server_HTTP2_getter(L, obj)
			case "Protocols":
				return lua_Server_Protocols_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToServer(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Addr":
				return lua_Server_Addr_setter(L, obj, 3)
			case "Handler":
				return lua_Server_Handler_setter(L, obj, 3)
			case "DisableGeneralOptionsHandler":
				return lua_Server_DisableGeneralOptionsHandler_setter(L, obj, 3)
			case "TLSConfig":
				return lua_Server_TLSConfig_setter(L, obj, 3)
			case "ReadTimeout":
				return lua_Server_ReadTimeout_setter(L, obj, 3)
			case "ReadHeaderTimeout":
				return lua_Server_ReadHeaderTimeout_setter(L, obj, 3)
			case "WriteTimeout":
				return lua_Server_WriteTimeout_setter(L, obj, 3)
			case "IdleTimeout":
				return lua_Server_IdleTimeout_setter(L, obj, 3)
			case "MaxHeaderBytes":
				return lua_Server_MaxHeaderBytes_setter(L, obj, 3)
			case "TLSNextProto":
				return lua_Server_TLSNextProto_setter(L, obj, 3)
			case "ConnState":
				return lua_Server_ConnState_setter(L, obj, 3)
			case "ErrorLog":
				return lua_Server_ErrorLog_setter(L, obj, 3)
			case "BaseContext":
				return lua_Server_BaseContext_setter(L, obj, 3)
			case "ConnContext":
				return lua_Server_ConnContext_setter(L, obj, 3)
			case "HTTP2":
				return lua_Server_HTTP2_setter(L, obj, 3)
			case "Protocols":
				return lua_Server_Protocols_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Server { return new(http.Server) }
	convertFunc := ServerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Server"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*http.Transport)
	if !ok {
		L.ArgError(1, "is not '*http.Transport'")
		return nil
	}
	return obj
}

// TransportToLuaValue 将 Go *http.Transport 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TransportToLuaValue(L *lua.LState, obj *http.Transport) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "http.Transport")
}

// lua_Transport_Proxy_getter 获取 Transport.Proxy 字段值
// Lua 用法: local value = obj.Proxy
func lua_Transport_Proxy_getter(L *lua.LState, obj *http.Transport) int {
	var Proxy = L.NewFunction(func(L *lua.LState) int {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1, result2 := obj.Proxy(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(Proxy)
	return 1
}

// lua_Transport_Proxy_setter 设置 Transport.Proxy 字段值
// Lua 用法: obj.Proxy = value
func lua_Transport_Proxy_setter(L *lua.LState, obj *http.Transport, index int) int {
	var Proxy func(*http.Request) (*url.URL, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Proxy = func(a1 *http.Request) (*url.URL, error) {
			luaArgs := []lua.LValue{}
			var arg1 = RequestToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(*url.URL)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.Proxy = Proxy
	return 0
}

// lua_Transport_OnProxyConnectResponse_getter 获取 Transport.OnProxyConnectResponse 字段值
// Lua 用法: local value = obj.OnProxyConnectResponse
func lua_Transport_OnProxyConnectResponse_getter(L *lua.LState, obj *http.Transport) int {
	var OnProxyConnectResponse = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
		var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(*url.URL)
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
	L.Push(OnProxyConnectResponse)
	return 1
}

// lua_Transport_OnProxyConnectResponse_setter 设置 Transport.OnProxyConnectResponse 字段值
// Lua 用法: obj.OnProxyConnectResponse = value
func lua_Transport_OnProxyConnectResponse_setter(L *lua.LState, obj *http.Transport, index int) int {
	var OnProxyConnectResponse func(context.Context, *url.URL, *http.Request, *http.Response) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		OnProxyConnectResponse = func(a1 context.Context, a2 *url.URL, a3 *http.Request, a4 *http.Response) error {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoAnyToLuaValue(L, a2)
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

// lua_Transport_DialContext_getter 获取 Transport.DialContext 字段值
// Lua 用法: local value = obj.DialContext
func lua_Transport_DialContext_getter(L *lua.LState, obj *http.Transport) int {
	var DialContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.DialContext(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(DialContext)
	return 1
}

// lua_Transport_DialContext_setter 设置 Transport.DialContext 字段值
// Lua 用法: obj.DialContext = value
func lua_Transport_DialContext_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialContext func(context.Context, string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		DialContext = func(a1 context.Context, a2 string, a3 string) (net.Conn, error) {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(net.Conn)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialContext = DialContext
	return 0
}

// lua_Transport_Dial_getter 获取 Transport.Dial 字段值
// Lua 用法: local value = obj.Dial
func lua_Transport_Dial_getter(L *lua.LState, obj *http.Transport) int {
	var Dial = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Dial(arg1, arg2)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(Dial)
	return 1
}

// lua_Transport_Dial_setter 设置 Transport.Dial 字段值
// Lua 用法: obj.Dial = value
func lua_Transport_Dial_setter(L *lua.LState, obj *http.Transport, index int) int {
	var Dial func(string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Dial = func(a1 string, a2 string) (net.Conn, error) {
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(net.Conn)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.Dial = Dial
	return 0
}

// lua_Transport_DialTLSContext_getter 获取 Transport.DialTLSContext 字段值
// Lua 用法: local value = obj.DialTLSContext
func lua_Transport_DialTLSContext_getter(L *lua.LState, obj *http.Transport) int {
	var DialTLSContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.DialTLSContext(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(DialTLSContext)
	return 1
}

// lua_Transport_DialTLSContext_setter 设置 Transport.DialTLSContext 字段值
// Lua 用法: obj.DialTLSContext = value
func lua_Transport_DialTLSContext_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialTLSContext func(context.Context, string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		DialTLSContext = func(a1 context.Context, a2 string, a3 string) (net.Conn, error) {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(net.Conn)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialTLSContext = DialTLSContext
	return 0
}

// lua_Transport_DialTLS_getter 获取 Transport.DialTLS 字段值
// Lua 用法: local value = obj.DialTLS
func lua_Transport_DialTLS_getter(L *lua.LState, obj *http.Transport) int {
	var DialTLS = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.DialTLS(arg1, arg2)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(DialTLS)
	return 1
}

// lua_Transport_DialTLS_setter 设置 Transport.DialTLS 字段值
// Lua 用法: obj.DialTLS = value
func lua_Transport_DialTLS_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DialTLS func(string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		DialTLS = func(a1 string, a2 string) (net.Conn, error) {
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = lua.LString(a2)
			luaArgs = append(luaArgs, arg2)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(net.Conn)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.DialTLS = DialTLS
	return 0
}

// lua_Transport_TLSClientConfig_getter 获取 Transport.TLSClientConfig 字段值
// Lua 用法: local value = obj.TLSClientConfig
func lua_Transport_TLSClientConfig_getter(L *lua.LState, obj *http.Transport) int {
	var TLSClientConfig = converter.GoAnyToLuaValue(L, obj.TLSClientConfig)
	L.Push(TLSClientConfig)
	return 1
}

// lua_Transport_TLSClientConfig_setter 设置 Transport.TLSClientConfig 字段值
// Lua 用法: obj.TLSClientConfig = value
func lua_Transport_TLSClientConfig_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSClientConfig = converter.LuaValueToGoAny(L, L.Get(index)).(*tls.Config)
	obj.TLSClientConfig = TLSClientConfig
	return 0
}

// lua_Transport_TLSHandshakeTimeout_getter 获取 Transport.TLSHandshakeTimeout 字段值
// Lua 用法: local value = obj.TLSHandshakeTimeout
func lua_Transport_TLSHandshakeTimeout_getter(L *lua.LState, obj *http.Transport) int {
	var TLSHandshakeTimeout = lua.LNumber(obj.TLSHandshakeTimeout)
	L.Push(TLSHandshakeTimeout)
	return 1
}

// lua_Transport_TLSHandshakeTimeout_setter 设置 Transport.TLSHandshakeTimeout 字段值
// Lua 用法: obj.TLSHandshakeTimeout = value
func lua_Transport_TLSHandshakeTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSHandshakeTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.TLSHandshakeTimeout = TLSHandshakeTimeout
	return 0
}

// lua_Transport_DisableKeepAlives_getter 获取 Transport.DisableKeepAlives 字段值
// Lua 用法: local value = obj.DisableKeepAlives
func lua_Transport_DisableKeepAlives_getter(L *lua.LState, obj *http.Transport) int {
	var DisableKeepAlives = lua.LBool(obj.DisableKeepAlives)
	L.Push(DisableKeepAlives)
	return 1
}

// lua_Transport_DisableKeepAlives_setter 设置 Transport.DisableKeepAlives 字段值
// Lua 用法: obj.DisableKeepAlives = value
func lua_Transport_DisableKeepAlives_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DisableKeepAlives = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableKeepAlives = DisableKeepAlives
	return 0
}

// lua_Transport_DisableCompression_getter 获取 Transport.DisableCompression 字段值
// Lua 用法: local value = obj.DisableCompression
func lua_Transport_DisableCompression_getter(L *lua.LState, obj *http.Transport) int {
	var DisableCompression = lua.LBool(obj.DisableCompression)
	L.Push(DisableCompression)
	return 1
}

// lua_Transport_DisableCompression_setter 设置 Transport.DisableCompression 字段值
// Lua 用法: obj.DisableCompression = value
func lua_Transport_DisableCompression_setter(L *lua.LState, obj *http.Transport, index int) int {
	var DisableCompression = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DisableCompression = DisableCompression
	return 0
}

// lua_Transport_MaxIdleConns_getter 获取 Transport.MaxIdleConns 字段值
// Lua 用法: local value = obj.MaxIdleConns
func lua_Transport_MaxIdleConns_getter(L *lua.LState, obj *http.Transport) int {
	var MaxIdleConns = lua.LNumber(obj.MaxIdleConns)
	L.Push(MaxIdleConns)
	return 1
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
func lua_Transport_MaxIdleConnsPerHost_getter(L *lua.LState, obj *http.Transport) int {
	var MaxIdleConnsPerHost = lua.LNumber(obj.MaxIdleConnsPerHost)
	L.Push(MaxIdleConnsPerHost)
	return 1
}

// lua_Transport_MaxIdleConnsPerHost_setter 设置 Transport.MaxIdleConnsPerHost 字段值
// Lua 用法: obj.MaxIdleConnsPerHost = value
func lua_Transport_MaxIdleConnsPerHost_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxIdleConnsPerHost = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxIdleConnsPerHost = MaxIdleConnsPerHost
	return 0
}

// lua_Transport_MaxConnsPerHost_getter 获取 Transport.MaxConnsPerHost 字段值
// Lua 用法: local value = obj.MaxConnsPerHost
func lua_Transport_MaxConnsPerHost_getter(L *lua.LState, obj *http.Transport) int {
	var MaxConnsPerHost = lua.LNumber(obj.MaxConnsPerHost)
	L.Push(MaxConnsPerHost)
	return 1
}

// lua_Transport_MaxConnsPerHost_setter 设置 Transport.MaxConnsPerHost 字段值
// Lua 用法: obj.MaxConnsPerHost = value
func lua_Transport_MaxConnsPerHost_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxConnsPerHost = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MaxConnsPerHost = MaxConnsPerHost
	return 0
}

// lua_Transport_IdleConnTimeout_getter 获取 Transport.IdleConnTimeout 字段值
// Lua 用法: local value = obj.IdleConnTimeout
func lua_Transport_IdleConnTimeout_getter(L *lua.LState, obj *http.Transport) int {
	var IdleConnTimeout = lua.LNumber(obj.IdleConnTimeout)
	L.Push(IdleConnTimeout)
	return 1
}

// lua_Transport_IdleConnTimeout_setter 设置 Transport.IdleConnTimeout 字段值
// Lua 用法: obj.IdleConnTimeout = value
func lua_Transport_IdleConnTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var IdleConnTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.IdleConnTimeout = IdleConnTimeout
	return 0
}

// lua_Transport_ResponseHeaderTimeout_getter 获取 Transport.ResponseHeaderTimeout 字段值
// Lua 用法: local value = obj.ResponseHeaderTimeout
func lua_Transport_ResponseHeaderTimeout_getter(L *lua.LState, obj *http.Transport) int {
	var ResponseHeaderTimeout = lua.LNumber(obj.ResponseHeaderTimeout)
	L.Push(ResponseHeaderTimeout)
	return 1
}

// lua_Transport_ResponseHeaderTimeout_setter 设置 Transport.ResponseHeaderTimeout 字段值
// Lua 用法: obj.ResponseHeaderTimeout = value
func lua_Transport_ResponseHeaderTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ResponseHeaderTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ResponseHeaderTimeout = ResponseHeaderTimeout
	return 0
}

// lua_Transport_ExpectContinueTimeout_getter 获取 Transport.ExpectContinueTimeout 字段值
// Lua 用法: local value = obj.ExpectContinueTimeout
func lua_Transport_ExpectContinueTimeout_getter(L *lua.LState, obj *http.Transport) int {
	var ExpectContinueTimeout = lua.LNumber(obj.ExpectContinueTimeout)
	L.Push(ExpectContinueTimeout)
	return 1
}

// lua_Transport_ExpectContinueTimeout_setter 设置 Transport.ExpectContinueTimeout 字段值
// Lua 用法: obj.ExpectContinueTimeout = value
func lua_Transport_ExpectContinueTimeout_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ExpectContinueTimeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.ExpectContinueTimeout = ExpectContinueTimeout
	return 0
}

// lua_Transport_TLSNextProto_getter 获取 Transport.TLSNextProto 字段值
// Lua 用法: local value = obj.TLSNextProto
func lua_Transport_TLSNextProto_getter(L *lua.LState, obj *http.Transport) int {
	var TLSNextProto = converter.GoAnyToLuaValue(L, obj.TLSNextProto)
	L.Push(TLSNextProto)
	return 1
}

// lua_Transport_TLSNextProto_setter 设置 Transport.TLSNextProto 字段值
// Lua 用法: obj.TLSNextProto = value
func lua_Transport_TLSNextProto_setter(L *lua.LState, obj *http.Transport, index int) int {
	var TLSNextProto = converter.LuaValueToGoAny(L, L.Get(index)).(map[string]func(string, *tls.Conn) http.RoundTripper)
	obj.TLSNextProto = TLSNextProto
	return 0
}

// lua_Transport_ProxyConnectHeader_getter 获取 Transport.ProxyConnectHeader 字段值
// Lua 用法: local value = obj.ProxyConnectHeader
func lua_Transport_ProxyConnectHeader_getter(L *lua.LState, obj *http.Transport) int {
	var ProxyConnectHeader = converter.GoAnyToLuaValue(L, obj.ProxyConnectHeader)
	L.Push(ProxyConnectHeader)
	return 1
}

// lua_Transport_ProxyConnectHeader_setter 设置 Transport.ProxyConnectHeader 字段值
// Lua 用法: obj.ProxyConnectHeader = value
func lua_Transport_ProxyConnectHeader_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ProxyConnectHeader = converter.LuaValueToGoAny(L, L.Get(index)).(http.Header)
	obj.ProxyConnectHeader = ProxyConnectHeader
	return 0
}

// lua_Transport_GetProxyConnectHeader_getter 获取 Transport.GetProxyConnectHeader 字段值
// Lua 用法: local value = obj.GetProxyConnectHeader
func lua_Transport_GetProxyConnectHeader_getter(L *lua.LState, obj *http.Transport) int {
	var GetProxyConnectHeader = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
		var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(*url.URL)
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.GetProxyConnectHeader(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(GetProxyConnectHeader)
	return 1
}

// lua_Transport_GetProxyConnectHeader_setter 设置 Transport.GetProxyConnectHeader 字段值
// Lua 用法: obj.GetProxyConnectHeader = value
func lua_Transport_GetProxyConnectHeader_setter(L *lua.LState, obj *http.Transport, index int) int {
	var GetProxyConnectHeader func(context.Context, *url.URL, string) (http.Header, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		GetProxyConnectHeader = func(a1 context.Context, a2 *url.URL, a3 string) (http.Header, error) {
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoAnyToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var arg2 = converter.GoAnyToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = lua.LString(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2)).(http.Header)
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.GetProxyConnectHeader = GetProxyConnectHeader
	return 0
}

// lua_Transport_MaxResponseHeaderBytes_getter 获取 Transport.MaxResponseHeaderBytes 字段值
// Lua 用法: local value = obj.MaxResponseHeaderBytes
func lua_Transport_MaxResponseHeaderBytes_getter(L *lua.LState, obj *http.Transport) int {
	var MaxResponseHeaderBytes = lua.LNumber(obj.MaxResponseHeaderBytes)
	L.Push(MaxResponseHeaderBytes)
	return 1
}

// lua_Transport_MaxResponseHeaderBytes_setter 设置 Transport.MaxResponseHeaderBytes 字段值
// Lua 用法: obj.MaxResponseHeaderBytes = value
func lua_Transport_MaxResponseHeaderBytes_setter(L *lua.LState, obj *http.Transport, index int) int {
	var MaxResponseHeaderBytes = (int64)(lua.LVAsNumber(L.Get(index)))
	obj.MaxResponseHeaderBytes = MaxResponseHeaderBytes
	return 0
}

// lua_Transport_WriteBufferSize_getter 获取 Transport.WriteBufferSize 字段值
// Lua 用法: local value = obj.WriteBufferSize
func lua_Transport_WriteBufferSize_getter(L *lua.LState, obj *http.Transport) int {
	var WriteBufferSize = lua.LNumber(obj.WriteBufferSize)
	L.Push(WriteBufferSize)
	return 1
}

// lua_Transport_WriteBufferSize_setter 设置 Transport.WriteBufferSize 字段值
// Lua 用法: obj.WriteBufferSize = value
func lua_Transport_WriteBufferSize_setter(L *lua.LState, obj *http.Transport, index int) int {
	var WriteBufferSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.WriteBufferSize = WriteBufferSize
	return 0
}

// lua_Transport_ReadBufferSize_getter 获取 Transport.ReadBufferSize 字段值
// Lua 用法: local value = obj.ReadBufferSize
func lua_Transport_ReadBufferSize_getter(L *lua.LState, obj *http.Transport) int {
	var ReadBufferSize = lua.LNumber(obj.ReadBufferSize)
	L.Push(ReadBufferSize)
	return 1
}

// lua_Transport_ReadBufferSize_setter 设置 Transport.ReadBufferSize 字段值
// Lua 用法: obj.ReadBufferSize = value
func lua_Transport_ReadBufferSize_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ReadBufferSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.ReadBufferSize = ReadBufferSize
	return 0
}

// lua_Transport_ForceAttemptHTTP2_getter 获取 Transport.ForceAttemptHTTP2 字段值
// Lua 用法: local value = obj.ForceAttemptHTTP2
func lua_Transport_ForceAttemptHTTP2_getter(L *lua.LState, obj *http.Transport) int {
	var ForceAttemptHTTP2 = lua.LBool(obj.ForceAttemptHTTP2)
	L.Push(ForceAttemptHTTP2)
	return 1
}

// lua_Transport_ForceAttemptHTTP2_setter 设置 Transport.ForceAttemptHTTP2 字段值
// Lua 用法: obj.ForceAttemptHTTP2 = value
func lua_Transport_ForceAttemptHTTP2_setter(L *lua.LState, obj *http.Transport, index int) int {
	var ForceAttemptHTTP2 = (bool)(lua.LVAsBool(L.Get(index)))
	obj.ForceAttemptHTTP2 = ForceAttemptHTTP2
	return 0
}

// lua_Transport_HTTP2_getter 获取 Transport.HTTP2 字段值
// Lua 用法: local value = obj.HTTP2
func lua_Transport_HTTP2_getter(L *lua.LState, obj *http.Transport) int {
	var HTTP2 = HTTP2ConfigToLuaValue(L, obj.HTTP2)
	L.Push(HTTP2)
	return 1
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

// lua_Transport_Protocols_getter 获取 Transport.Protocols 字段值
// Lua 用法: local value = obj.Protocols
func lua_Transport_Protocols_getter(L *lua.LState, obj *http.Transport) int {
	var Protocols = ProtocolsToLuaValue(L, obj.Protocols)
	L.Push(Protocols)
	return 1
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

func lua_Transport_CloseIdleConnections(L *lua.LState) int {
	if obj := LuaValueToTransport(L, L.Get(1)); obj != nil {

		obj.CloseIdleConnections()

		return 0
	}
	L.ArgError(1, "does not 'CloseIdleConnections'")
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

// registerTransport 注册 Transport 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTransport(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("http.Transport")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToTransport(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Clone":
				L.Push(L.NewFunction(lua_Transport_Clone))
				return 1
			case "RegisterProtocol":
				L.Push(L.NewFunction(lua_Transport_RegisterProtocol))
				return 1
			case "CloseIdleConnections":
				L.Push(L.NewFunction(lua_Transport_CloseIdleConnections))
				return 1
			case "CancelRequest":
				L.Push(L.NewFunction(lua_Transport_CancelRequest))
				return 1
			case "Proxy":
				return lua_Transport_Proxy_getter(L, obj)
			case "OnProxyConnectResponse":
				return lua_Transport_OnProxyConnectResponse_getter(L, obj)
			case "DialContext":
				return lua_Transport_DialContext_getter(L, obj)
			case "Dial":
				return lua_Transport_Dial_getter(L, obj)
			case "DialTLSContext":
				return lua_Transport_DialTLSContext_getter(L, obj)
			case "DialTLS":
				return lua_Transport_DialTLS_getter(L, obj)
			case "TLSClientConfig":
				return lua_Transport_TLSClientConfig_getter(L, obj)
			case "TLSHandshakeTimeout":
				return lua_Transport_TLSHandshakeTimeout_getter(L, obj)
			case "DisableKeepAlives":
				return lua_Transport_DisableKeepAlives_getter(L, obj)
			case "DisableCompression":
				return lua_Transport_DisableCompression_getter(L, obj)
			case "MaxIdleConns":
				return lua_Transport_MaxIdleConns_getter(L, obj)
			case "MaxIdleConnsPerHost":
				return lua_Transport_MaxIdleConnsPerHost_getter(L, obj)
			case "MaxConnsPerHost":
				return lua_Transport_MaxConnsPerHost_getter(L, obj)
			case "IdleConnTimeout":
				return lua_Transport_IdleConnTimeout_getter(L, obj)
			case "ResponseHeaderTimeout":
				return lua_Transport_ResponseHeaderTimeout_getter(L, obj)
			case "ExpectContinueTimeout":
				return lua_Transport_ExpectContinueTimeout_getter(L, obj)
			case "TLSNextProto":
				return lua_Transport_TLSNextProto_getter(L, obj)
			case "ProxyConnectHeader":
				return lua_Transport_ProxyConnectHeader_getter(L, obj)
			case "GetProxyConnectHeader":
				return lua_Transport_GetProxyConnectHeader_getter(L, obj)
			case "MaxResponseHeaderBytes":
				return lua_Transport_MaxResponseHeaderBytes_getter(L, obj)
			case "WriteBufferSize":
				return lua_Transport_WriteBufferSize_getter(L, obj)
			case "ReadBufferSize":
				return lua_Transport_ReadBufferSize_getter(L, obj)
			case "ForceAttemptHTTP2":
				return lua_Transport_ForceAttemptHTTP2_getter(L, obj)
			case "HTTP2":
				return lua_Transport_HTTP2_getter(L, obj)
			case "Protocols":
				return lua_Transport_Protocols_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToTransport(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Proxy":
				return lua_Transport_Proxy_setter(L, obj, 3)
			case "OnProxyConnectResponse":
				return lua_Transport_OnProxyConnectResponse_setter(L, obj, 3)
			case "DialContext":
				return lua_Transport_DialContext_setter(L, obj, 3)
			case "Dial":
				return lua_Transport_Dial_setter(L, obj, 3)
			case "DialTLSContext":
				return lua_Transport_DialTLSContext_setter(L, obj, 3)
			case "DialTLS":
				return lua_Transport_DialTLS_setter(L, obj, 3)
			case "TLSClientConfig":
				return lua_Transport_TLSClientConfig_setter(L, obj, 3)
			case "TLSHandshakeTimeout":
				return lua_Transport_TLSHandshakeTimeout_setter(L, obj, 3)
			case "DisableKeepAlives":
				return lua_Transport_DisableKeepAlives_setter(L, obj, 3)
			case "DisableCompression":
				return lua_Transport_DisableCompression_setter(L, obj, 3)
			case "MaxIdleConns":
				return lua_Transport_MaxIdleConns_setter(L, obj, 3)
			case "MaxIdleConnsPerHost":
				return lua_Transport_MaxIdleConnsPerHost_setter(L, obj, 3)
			case "MaxConnsPerHost":
				return lua_Transport_MaxConnsPerHost_setter(L, obj, 3)
			case "IdleConnTimeout":
				return lua_Transport_IdleConnTimeout_setter(L, obj, 3)
			case "ResponseHeaderTimeout":
				return lua_Transport_ResponseHeaderTimeout_setter(L, obj, 3)
			case "ExpectContinueTimeout":
				return lua_Transport_ExpectContinueTimeout_setter(L, obj, 3)
			case "TLSNextProto":
				return lua_Transport_TLSNextProto_setter(L, obj, 3)
			case "ProxyConnectHeader":
				return lua_Transport_ProxyConnectHeader_setter(L, obj, 3)
			case "GetProxyConnectHeader":
				return lua_Transport_GetProxyConnectHeader_setter(L, obj, 3)
			case "MaxResponseHeaderBytes":
				return lua_Transport_MaxResponseHeaderBytes_setter(L, obj, 3)
			case "WriteBufferSize":
				return lua_Transport_WriteBufferSize_setter(L, obj, 3)
			case "ReadBufferSize":
				return lua_Transport_ReadBufferSize_setter(L, obj, 3)
			case "ForceAttemptHTTP2":
				return lua_Transport_ForceAttemptHTTP2_setter(L, obj, 3)
			case "HTTP2":
				return lua_Transport_HTTP2_setter(L, obj, 3)
			case "Protocols":
				return lua_Transport_Protocols_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *http.Transport { return new(http.Transport) }
	convertFunc := TransportToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Transport"))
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(fs.FS)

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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(fs.FS)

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
		arg2 = func(a1 http.ResponseWriter, a2 *http.Request) {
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
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(io.ReadCloser)
	var arg3 = (int64)(lua.LVAsNumber(L.Get(3)))

	result1 := http.MaxBytesReader(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(fs.FS)

	result1 := http.NewFileTransportFS(arg1)

	var lresult1 = RoundTripperToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewRequest(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3)).(io.Reader)

	result1, result2 := http.NewRequest(arg1, arg2, arg3)

	var lresult1 = RequestToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewRequestWithContext(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(context.Context)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = converter.LuaValueToGoAny(L, L.Get(4)).(io.Reader)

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

	var lresult1 = converter.GoAnyToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Post(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3)).(io.Reader)

	result1, result2 := http.Post(arg1, arg2, arg3)

	var lresult1 = ResponseToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_PostForm(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(url.Values)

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

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ProxyURL(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*url.URL)

	result1 := http.ProxyURL(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 *http.Request
		if value := LuaValueToRequest(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1, result2 := result1(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(lresult1)
	return 1
}

func lua_ReadRequest(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bufio.Reader)

	result1, result2 := http.ReadRequest(arg1)

	var lresult1 = RequestToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ReadResponse(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bufio.Reader)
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
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(net.Listener)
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
	if value := converter.LuaValueToGoAny(L, L.Get(4)).(*time.Time); value != nil {
		arg4 = *value
	}
	var arg5 = converter.LuaValueToGoAny(L, L.Get(5)).(io.ReadSeeker)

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
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3)).(fs.FS)
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	http.ServeFileFS(arg1, arg2, arg3, arg4)

	return 0
}

func lua_ServeTLS(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(net.Listener)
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
func lua_DefaultClient_getter(L *lua.LState) int {
	var DefaultClient = ClientToLuaValue(L, http.DefaultClient)
	L.Push(DefaultClient)
	return 1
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
func lua_DefaultServeMux_getter(L *lua.LState) int {
	var DefaultServeMux = ServeMuxToLuaValue(L, http.DefaultServeMux)
	L.Push(DefaultServeMux)
	return 1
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
func lua_DefaultTransport_getter(L *lua.LState) int {
	var DefaultTransport = RoundTripperToLuaValue(L, http.DefaultTransport)
	L.Push(DefaultTransport)
	return 1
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
func lua_ErrAbortHandler_getter(L *lua.LState) int {
	var ErrAbortHandler = converter.GoErrorToLuaValue(http.ErrAbortHandler)
	L.Push(ErrAbortHandler)
	return 1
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
func lua_ErrBodyNotAllowed_getter(L *lua.LState) int {
	var ErrBodyNotAllowed = converter.GoErrorToLuaValue(http.ErrBodyNotAllowed)
	L.Push(ErrBodyNotAllowed)
	return 1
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
func lua_ErrBodyReadAfterClose_getter(L *lua.LState) int {
	var ErrBodyReadAfterClose = converter.GoErrorToLuaValue(http.ErrBodyReadAfterClose)
	L.Push(ErrBodyReadAfterClose)
	return 1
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
func lua_ErrContentLength_getter(L *lua.LState) int {
	var ErrContentLength = converter.GoErrorToLuaValue(http.ErrContentLength)
	L.Push(ErrContentLength)
	return 1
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
func lua_ErrHandlerTimeout_getter(L *lua.LState) int {
	var ErrHandlerTimeout = converter.GoErrorToLuaValue(http.ErrHandlerTimeout)
	L.Push(ErrHandlerTimeout)
	return 1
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
func lua_ErrHeaderTooLong_getter(L *lua.LState) int {
	var ErrHeaderTooLong = ProtocolErrorToLuaValue(L, http.ErrHeaderTooLong)
	L.Push(ErrHeaderTooLong)
	return 1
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
func lua_ErrHijacked_getter(L *lua.LState) int {
	var ErrHijacked = converter.GoErrorToLuaValue(http.ErrHijacked)
	L.Push(ErrHijacked)
	return 1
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
func lua_ErrLineTooLong_getter(L *lua.LState) int {
	var ErrLineTooLong = converter.GoErrorToLuaValue(http.ErrLineTooLong)
	L.Push(ErrLineTooLong)
	return 1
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
func lua_ErrMissingBoundary_getter(L *lua.LState) int {
	var ErrMissingBoundary = ProtocolErrorToLuaValue(L, http.ErrMissingBoundary)
	L.Push(ErrMissingBoundary)
	return 1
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
func lua_ErrMissingContentLength_getter(L *lua.LState) int {
	var ErrMissingContentLength = ProtocolErrorToLuaValue(L, http.ErrMissingContentLength)
	L.Push(ErrMissingContentLength)
	return 1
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
func lua_ErrMissingFile_getter(L *lua.LState) int {
	var ErrMissingFile = converter.GoErrorToLuaValue(http.ErrMissingFile)
	L.Push(ErrMissingFile)
	return 1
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
func lua_ErrNoCookie_getter(L *lua.LState) int {
	var ErrNoCookie = converter.GoErrorToLuaValue(http.ErrNoCookie)
	L.Push(ErrNoCookie)
	return 1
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
func lua_ErrNoLocation_getter(L *lua.LState) int {
	var ErrNoLocation = converter.GoErrorToLuaValue(http.ErrNoLocation)
	L.Push(ErrNoLocation)
	return 1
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
func lua_ErrNotMultipart_getter(L *lua.LState) int {
	var ErrNotMultipart = ProtocolErrorToLuaValue(L, http.ErrNotMultipart)
	L.Push(ErrNotMultipart)
	return 1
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
func lua_ErrNotSupported_getter(L *lua.LState) int {
	var ErrNotSupported = ProtocolErrorToLuaValue(L, http.ErrNotSupported)
	L.Push(ErrNotSupported)
	return 1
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
func lua_ErrSchemeMismatch_getter(L *lua.LState) int {
	var ErrSchemeMismatch = converter.GoErrorToLuaValue(http.ErrSchemeMismatch)
	L.Push(ErrSchemeMismatch)
	return 1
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
func lua_ErrServerClosed_getter(L *lua.LState) int {
	var ErrServerClosed = converter.GoErrorToLuaValue(http.ErrServerClosed)
	L.Push(ErrServerClosed)
	return 1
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
func lua_ErrShortBody_getter(L *lua.LState) int {
	var ErrShortBody = ProtocolErrorToLuaValue(L, http.ErrShortBody)
	L.Push(ErrShortBody)
	return 1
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
func lua_ErrSkipAltProtocol_getter(L *lua.LState) int {
	var ErrSkipAltProtocol = converter.GoErrorToLuaValue(http.ErrSkipAltProtocol)
	L.Push(ErrSkipAltProtocol)
	return 1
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
func lua_ErrUnexpectedTrailer_getter(L *lua.LState) int {
	var ErrUnexpectedTrailer = ProtocolErrorToLuaValue(L, http.ErrUnexpectedTrailer)
	L.Push(ErrUnexpectedTrailer)
	return 1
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
func lua_ErrUseLastResponse_getter(L *lua.LState) int {
	var ErrUseLastResponse = converter.GoErrorToLuaValue(http.ErrUseLastResponse)
	L.Push(ErrUseLastResponse)
	return 1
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
func lua_ErrWriteAfterFlush_getter(L *lua.LState) int {
	var ErrWriteAfterFlush = converter.GoErrorToLuaValue(http.ErrWriteAfterFlush)
	L.Push(ErrWriteAfterFlush)
	return 1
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
func lua_DefaultMaxHeaderBytes_getter(L *lua.LState) int {
	var DefaultMaxHeaderBytes = lua.LNumber(http.DefaultMaxHeaderBytes)
	L.Push(DefaultMaxHeaderBytes)
	return 1
}

// lua_DefaultMaxIdleConnsPerHost_getter 获取常量 DefaultMaxIdleConnsPerHost 的值
// Lua 用法: local value = mypkg.DefaultMaxIdleConnsPerHost
// 注意: 常量只读，无 setter
func lua_DefaultMaxIdleConnsPerHost_getter(L *lua.LState) int {
	var DefaultMaxIdleConnsPerHost = lua.LNumber(http.DefaultMaxIdleConnsPerHost)
	L.Push(DefaultMaxIdleConnsPerHost)
	return 1
}

// lua_MethodConnect_getter 获取常量 MethodConnect 的值
// Lua 用法: local value = mypkg.MethodConnect
// 注意: 常量只读，无 setter
func lua_MethodConnect_getter(L *lua.LState) int {
	var MethodConnect = lua.LString(http.MethodConnect)
	L.Push(MethodConnect)
	return 1
}

// lua_MethodDelete_getter 获取常量 MethodDelete 的值
// Lua 用法: local value = mypkg.MethodDelete
// 注意: 常量只读，无 setter
func lua_MethodDelete_getter(L *lua.LState) int {
	var MethodDelete = lua.LString(http.MethodDelete)
	L.Push(MethodDelete)
	return 1
}

// lua_MethodGet_getter 获取常量 MethodGet 的值
// Lua 用法: local value = mypkg.MethodGet
// 注意: 常量只读，无 setter
func lua_MethodGet_getter(L *lua.LState) int {
	var MethodGet = lua.LString(http.MethodGet)
	L.Push(MethodGet)
	return 1
}

// lua_MethodHead_getter 获取常量 MethodHead 的值
// Lua 用法: local value = mypkg.MethodHead
// 注意: 常量只读，无 setter
func lua_MethodHead_getter(L *lua.LState) int {
	var MethodHead = lua.LString(http.MethodHead)
	L.Push(MethodHead)
	return 1
}

// lua_MethodOptions_getter 获取常量 MethodOptions 的值
// Lua 用法: local value = mypkg.MethodOptions
// 注意: 常量只读，无 setter
func lua_MethodOptions_getter(L *lua.LState) int {
	var MethodOptions = lua.LString(http.MethodOptions)
	L.Push(MethodOptions)
	return 1
}

// lua_MethodPatch_getter 获取常量 MethodPatch 的值
// Lua 用法: local value = mypkg.MethodPatch
// 注意: 常量只读，无 setter
func lua_MethodPatch_getter(L *lua.LState) int {
	var MethodPatch = lua.LString(http.MethodPatch)
	L.Push(MethodPatch)
	return 1
}

// lua_MethodPost_getter 获取常量 MethodPost 的值
// Lua 用法: local value = mypkg.MethodPost
// 注意: 常量只读，无 setter
func lua_MethodPost_getter(L *lua.LState) int {
	var MethodPost = lua.LString(http.MethodPost)
	L.Push(MethodPost)
	return 1
}

// lua_MethodPut_getter 获取常量 MethodPut 的值
// Lua 用法: local value = mypkg.MethodPut
// 注意: 常量只读，无 setter
func lua_MethodPut_getter(L *lua.LState) int {
	var MethodPut = lua.LString(http.MethodPut)
	L.Push(MethodPut)
	return 1
}

// lua_MethodTrace_getter 获取常量 MethodTrace 的值
// Lua 用法: local value = mypkg.MethodTrace
// 注意: 常量只读，无 setter
func lua_MethodTrace_getter(L *lua.LState) int {
	var MethodTrace = lua.LString(http.MethodTrace)
	L.Push(MethodTrace)
	return 1
}

// lua_SameSiteDefaultMode_getter 获取常量 SameSiteDefaultMode 的值
// Lua 用法: local value = mypkg.SameSiteDefaultMode
// 注意: 常量只读，无 setter
func lua_SameSiteDefaultMode_getter(L *lua.LState) int {
	var SameSiteDefaultMode = lua.LNumber(http.SameSiteDefaultMode)
	L.Push(SameSiteDefaultMode)
	return 1
}

// lua_SameSiteLaxMode_getter 获取常量 SameSiteLaxMode 的值
// Lua 用法: local value = mypkg.SameSiteLaxMode
// 注意: 常量只读，无 setter
func lua_SameSiteLaxMode_getter(L *lua.LState) int {
	var SameSiteLaxMode = lua.LNumber(http.SameSiteLaxMode)
	L.Push(SameSiteLaxMode)
	return 1
}

// lua_SameSiteNoneMode_getter 获取常量 SameSiteNoneMode 的值
// Lua 用法: local value = mypkg.SameSiteNoneMode
// 注意: 常量只读，无 setter
func lua_SameSiteNoneMode_getter(L *lua.LState) int {
	var SameSiteNoneMode = lua.LNumber(http.SameSiteNoneMode)
	L.Push(SameSiteNoneMode)
	return 1
}

// lua_SameSiteStrictMode_getter 获取常量 SameSiteStrictMode 的值
// Lua 用法: local value = mypkg.SameSiteStrictMode
// 注意: 常量只读，无 setter
func lua_SameSiteStrictMode_getter(L *lua.LState) int {
	var SameSiteStrictMode = lua.LNumber(http.SameSiteStrictMode)
	L.Push(SameSiteStrictMode)
	return 1
}

// lua_StateActive_getter 获取常量 StateActive 的值
// Lua 用法: local value = mypkg.StateActive
// 注意: 常量只读，无 setter
func lua_StateActive_getter(L *lua.LState) int {
	var StateActive = lua.LNumber(http.StateActive)
	L.Push(StateActive)
	return 1
}

// lua_StateClosed_getter 获取常量 StateClosed 的值
// Lua 用法: local value = mypkg.StateClosed
// 注意: 常量只读，无 setter
func lua_StateClosed_getter(L *lua.LState) int {
	var StateClosed = lua.LNumber(http.StateClosed)
	L.Push(StateClosed)
	return 1
}

// lua_StateHijacked_getter 获取常量 StateHijacked 的值
// Lua 用法: local value = mypkg.StateHijacked
// 注意: 常量只读，无 setter
func lua_StateHijacked_getter(L *lua.LState) int {
	var StateHijacked = lua.LNumber(http.StateHijacked)
	L.Push(StateHijacked)
	return 1
}

// lua_StateIdle_getter 获取常量 StateIdle 的值
// Lua 用法: local value = mypkg.StateIdle
// 注意: 常量只读，无 setter
func lua_StateIdle_getter(L *lua.LState) int {
	var StateIdle = lua.LNumber(http.StateIdle)
	L.Push(StateIdle)
	return 1
}

// lua_StateNew_getter 获取常量 StateNew 的值
// Lua 用法: local value = mypkg.StateNew
// 注意: 常量只读，无 setter
func lua_StateNew_getter(L *lua.LState) int {
	var StateNew = lua.LNumber(http.StateNew)
	L.Push(StateNew)
	return 1
}

// lua_StatusAccepted_getter 获取常量 StatusAccepted 的值
// Lua 用法: local value = mypkg.StatusAccepted
// 注意: 常量只读，无 setter
func lua_StatusAccepted_getter(L *lua.LState) int {
	var StatusAccepted = lua.LNumber(http.StatusAccepted)
	L.Push(StatusAccepted)
	return 1
}

// lua_StatusAlreadyReported_getter 获取常量 StatusAlreadyReported 的值
// Lua 用法: local value = mypkg.StatusAlreadyReported
// 注意: 常量只读，无 setter
func lua_StatusAlreadyReported_getter(L *lua.LState) int {
	var StatusAlreadyReported = lua.LNumber(http.StatusAlreadyReported)
	L.Push(StatusAlreadyReported)
	return 1
}

// lua_StatusBadGateway_getter 获取常量 StatusBadGateway 的值
// Lua 用法: local value = mypkg.StatusBadGateway
// 注意: 常量只读，无 setter
func lua_StatusBadGateway_getter(L *lua.LState) int {
	var StatusBadGateway = lua.LNumber(http.StatusBadGateway)
	L.Push(StatusBadGateway)
	return 1
}

// lua_StatusBadRequest_getter 获取常量 StatusBadRequest 的值
// Lua 用法: local value = mypkg.StatusBadRequest
// 注意: 常量只读，无 setter
func lua_StatusBadRequest_getter(L *lua.LState) int {
	var StatusBadRequest = lua.LNumber(http.StatusBadRequest)
	L.Push(StatusBadRequest)
	return 1
}

// lua_StatusConflict_getter 获取常量 StatusConflict 的值
// Lua 用法: local value = mypkg.StatusConflict
// 注意: 常量只读，无 setter
func lua_StatusConflict_getter(L *lua.LState) int {
	var StatusConflict = lua.LNumber(http.StatusConflict)
	L.Push(StatusConflict)
	return 1
}

// lua_StatusContinue_getter 获取常量 StatusContinue 的值
// Lua 用法: local value = mypkg.StatusContinue
// 注意: 常量只读，无 setter
func lua_StatusContinue_getter(L *lua.LState) int {
	var StatusContinue = lua.LNumber(http.StatusContinue)
	L.Push(StatusContinue)
	return 1
}

// lua_StatusCreated_getter 获取常量 StatusCreated 的值
// Lua 用法: local value = mypkg.StatusCreated
// 注意: 常量只读，无 setter
func lua_StatusCreated_getter(L *lua.LState) int {
	var StatusCreated = lua.LNumber(http.StatusCreated)
	L.Push(StatusCreated)
	return 1
}

// lua_StatusEarlyHints_getter 获取常量 StatusEarlyHints 的值
// Lua 用法: local value = mypkg.StatusEarlyHints
// 注意: 常量只读，无 setter
func lua_StatusEarlyHints_getter(L *lua.LState) int {
	var StatusEarlyHints = lua.LNumber(http.StatusEarlyHints)
	L.Push(StatusEarlyHints)
	return 1
}

// lua_StatusExpectationFailed_getter 获取常量 StatusExpectationFailed 的值
// Lua 用法: local value = mypkg.StatusExpectationFailed
// 注意: 常量只读，无 setter
func lua_StatusExpectationFailed_getter(L *lua.LState) int {
	var StatusExpectationFailed = lua.LNumber(http.StatusExpectationFailed)
	L.Push(StatusExpectationFailed)
	return 1
}

// lua_StatusFailedDependency_getter 获取常量 StatusFailedDependency 的值
// Lua 用法: local value = mypkg.StatusFailedDependency
// 注意: 常量只读，无 setter
func lua_StatusFailedDependency_getter(L *lua.LState) int {
	var StatusFailedDependency = lua.LNumber(http.StatusFailedDependency)
	L.Push(StatusFailedDependency)
	return 1
}

// lua_StatusForbidden_getter 获取常量 StatusForbidden 的值
// Lua 用法: local value = mypkg.StatusForbidden
// 注意: 常量只读，无 setter
func lua_StatusForbidden_getter(L *lua.LState) int {
	var StatusForbidden = lua.LNumber(http.StatusForbidden)
	L.Push(StatusForbidden)
	return 1
}

// lua_StatusFound_getter 获取常量 StatusFound 的值
// Lua 用法: local value = mypkg.StatusFound
// 注意: 常量只读，无 setter
func lua_StatusFound_getter(L *lua.LState) int {
	var StatusFound = lua.LNumber(http.StatusFound)
	L.Push(StatusFound)
	return 1
}

// lua_StatusGatewayTimeout_getter 获取常量 StatusGatewayTimeout 的值
// Lua 用法: local value = mypkg.StatusGatewayTimeout
// 注意: 常量只读，无 setter
func lua_StatusGatewayTimeout_getter(L *lua.LState) int {
	var StatusGatewayTimeout = lua.LNumber(http.StatusGatewayTimeout)
	L.Push(StatusGatewayTimeout)
	return 1
}

// lua_StatusGone_getter 获取常量 StatusGone 的值
// Lua 用法: local value = mypkg.StatusGone
// 注意: 常量只读，无 setter
func lua_StatusGone_getter(L *lua.LState) int {
	var StatusGone = lua.LNumber(http.StatusGone)
	L.Push(StatusGone)
	return 1
}

// lua_StatusHTTPVersionNotSupported_getter 获取常量 StatusHTTPVersionNotSupported 的值
// Lua 用法: local value = mypkg.StatusHTTPVersionNotSupported
// 注意: 常量只读，无 setter
func lua_StatusHTTPVersionNotSupported_getter(L *lua.LState) int {
	var StatusHTTPVersionNotSupported = lua.LNumber(http.StatusHTTPVersionNotSupported)
	L.Push(StatusHTTPVersionNotSupported)
	return 1
}

// lua_StatusIMUsed_getter 获取常量 StatusIMUsed 的值
// Lua 用法: local value = mypkg.StatusIMUsed
// 注意: 常量只读，无 setter
func lua_StatusIMUsed_getter(L *lua.LState) int {
	var StatusIMUsed = lua.LNumber(http.StatusIMUsed)
	L.Push(StatusIMUsed)
	return 1
}

// lua_StatusInsufficientStorage_getter 获取常量 StatusInsufficientStorage 的值
// Lua 用法: local value = mypkg.StatusInsufficientStorage
// 注意: 常量只读，无 setter
func lua_StatusInsufficientStorage_getter(L *lua.LState) int {
	var StatusInsufficientStorage = lua.LNumber(http.StatusInsufficientStorage)
	L.Push(StatusInsufficientStorage)
	return 1
}

// lua_StatusInternalServerError_getter 获取常量 StatusInternalServerError 的值
// Lua 用法: local value = mypkg.StatusInternalServerError
// 注意: 常量只读，无 setter
func lua_StatusInternalServerError_getter(L *lua.LState) int {
	var StatusInternalServerError = lua.LNumber(http.StatusInternalServerError)
	L.Push(StatusInternalServerError)
	return 1
}

// lua_StatusLengthRequired_getter 获取常量 StatusLengthRequired 的值
// Lua 用法: local value = mypkg.StatusLengthRequired
// 注意: 常量只读，无 setter
func lua_StatusLengthRequired_getter(L *lua.LState) int {
	var StatusLengthRequired = lua.LNumber(http.StatusLengthRequired)
	L.Push(StatusLengthRequired)
	return 1
}

// lua_StatusLocked_getter 获取常量 StatusLocked 的值
// Lua 用法: local value = mypkg.StatusLocked
// 注意: 常量只读，无 setter
func lua_StatusLocked_getter(L *lua.LState) int {
	var StatusLocked = lua.LNumber(http.StatusLocked)
	L.Push(StatusLocked)
	return 1
}

// lua_StatusLoopDetected_getter 获取常量 StatusLoopDetected 的值
// Lua 用法: local value = mypkg.StatusLoopDetected
// 注意: 常量只读，无 setter
func lua_StatusLoopDetected_getter(L *lua.LState) int {
	var StatusLoopDetected = lua.LNumber(http.StatusLoopDetected)
	L.Push(StatusLoopDetected)
	return 1
}

// lua_StatusMethodNotAllowed_getter 获取常量 StatusMethodNotAllowed 的值
// Lua 用法: local value = mypkg.StatusMethodNotAllowed
// 注意: 常量只读，无 setter
func lua_StatusMethodNotAllowed_getter(L *lua.LState) int {
	var StatusMethodNotAllowed = lua.LNumber(http.StatusMethodNotAllowed)
	L.Push(StatusMethodNotAllowed)
	return 1
}

// lua_StatusMisdirectedRequest_getter 获取常量 StatusMisdirectedRequest 的值
// Lua 用法: local value = mypkg.StatusMisdirectedRequest
// 注意: 常量只读，无 setter
func lua_StatusMisdirectedRequest_getter(L *lua.LState) int {
	var StatusMisdirectedRequest = lua.LNumber(http.StatusMisdirectedRequest)
	L.Push(StatusMisdirectedRequest)
	return 1
}

// lua_StatusMovedPermanently_getter 获取常量 StatusMovedPermanently 的值
// Lua 用法: local value = mypkg.StatusMovedPermanently
// 注意: 常量只读，无 setter
func lua_StatusMovedPermanently_getter(L *lua.LState) int {
	var StatusMovedPermanently = lua.LNumber(http.StatusMovedPermanently)
	L.Push(StatusMovedPermanently)
	return 1
}

// lua_StatusMultiStatus_getter 获取常量 StatusMultiStatus 的值
// Lua 用法: local value = mypkg.StatusMultiStatus
// 注意: 常量只读，无 setter
func lua_StatusMultiStatus_getter(L *lua.LState) int {
	var StatusMultiStatus = lua.LNumber(http.StatusMultiStatus)
	L.Push(StatusMultiStatus)
	return 1
}

// lua_StatusMultipleChoices_getter 获取常量 StatusMultipleChoices 的值
// Lua 用法: local value = mypkg.StatusMultipleChoices
// 注意: 常量只读，无 setter
func lua_StatusMultipleChoices_getter(L *lua.LState) int {
	var StatusMultipleChoices = lua.LNumber(http.StatusMultipleChoices)
	L.Push(StatusMultipleChoices)
	return 1
}

// lua_StatusNetworkAuthenticationRequired_getter 获取常量 StatusNetworkAuthenticationRequired 的值
// Lua 用法: local value = mypkg.StatusNetworkAuthenticationRequired
// 注意: 常量只读，无 setter
func lua_StatusNetworkAuthenticationRequired_getter(L *lua.LState) int {
	var StatusNetworkAuthenticationRequired = lua.LNumber(http.StatusNetworkAuthenticationRequired)
	L.Push(StatusNetworkAuthenticationRequired)
	return 1
}

// lua_StatusNoContent_getter 获取常量 StatusNoContent 的值
// Lua 用法: local value = mypkg.StatusNoContent
// 注意: 常量只读，无 setter
func lua_StatusNoContent_getter(L *lua.LState) int {
	var StatusNoContent = lua.LNumber(http.StatusNoContent)
	L.Push(StatusNoContent)
	return 1
}

// lua_StatusNonAuthoritativeInfo_getter 获取常量 StatusNonAuthoritativeInfo 的值
// Lua 用法: local value = mypkg.StatusNonAuthoritativeInfo
// 注意: 常量只读，无 setter
func lua_StatusNonAuthoritativeInfo_getter(L *lua.LState) int {
	var StatusNonAuthoritativeInfo = lua.LNumber(http.StatusNonAuthoritativeInfo)
	L.Push(StatusNonAuthoritativeInfo)
	return 1
}

// lua_StatusNotAcceptable_getter 获取常量 StatusNotAcceptable 的值
// Lua 用法: local value = mypkg.StatusNotAcceptable
// 注意: 常量只读，无 setter
func lua_StatusNotAcceptable_getter(L *lua.LState) int {
	var StatusNotAcceptable = lua.LNumber(http.StatusNotAcceptable)
	L.Push(StatusNotAcceptable)
	return 1
}

// lua_StatusNotExtended_getter 获取常量 StatusNotExtended 的值
// Lua 用法: local value = mypkg.StatusNotExtended
// 注意: 常量只读，无 setter
func lua_StatusNotExtended_getter(L *lua.LState) int {
	var StatusNotExtended = lua.LNumber(http.StatusNotExtended)
	L.Push(StatusNotExtended)
	return 1
}

// lua_StatusNotFound_getter 获取常量 StatusNotFound 的值
// Lua 用法: local value = mypkg.StatusNotFound
// 注意: 常量只读，无 setter
func lua_StatusNotFound_getter(L *lua.LState) int {
	var StatusNotFound = lua.LNumber(http.StatusNotFound)
	L.Push(StatusNotFound)
	return 1
}

// lua_StatusNotImplemented_getter 获取常量 StatusNotImplemented 的值
// Lua 用法: local value = mypkg.StatusNotImplemented
// 注意: 常量只读，无 setter
func lua_StatusNotImplemented_getter(L *lua.LState) int {
	var StatusNotImplemented = lua.LNumber(http.StatusNotImplemented)
	L.Push(StatusNotImplemented)
	return 1
}

// lua_StatusNotModified_getter 获取常量 StatusNotModified 的值
// Lua 用法: local value = mypkg.StatusNotModified
// 注意: 常量只读，无 setter
func lua_StatusNotModified_getter(L *lua.LState) int {
	var StatusNotModified = lua.LNumber(http.StatusNotModified)
	L.Push(StatusNotModified)
	return 1
}

// lua_StatusOK_getter 获取常量 StatusOK 的值
// Lua 用法: local value = mypkg.StatusOK
// 注意: 常量只读，无 setter
func lua_StatusOK_getter(L *lua.LState) int {
	var StatusOK = lua.LNumber(http.StatusOK)
	L.Push(StatusOK)
	return 1
}

// lua_StatusPartialContent_getter 获取常量 StatusPartialContent 的值
// Lua 用法: local value = mypkg.StatusPartialContent
// 注意: 常量只读，无 setter
func lua_StatusPartialContent_getter(L *lua.LState) int {
	var StatusPartialContent = lua.LNumber(http.StatusPartialContent)
	L.Push(StatusPartialContent)
	return 1
}

// lua_StatusPaymentRequired_getter 获取常量 StatusPaymentRequired 的值
// Lua 用法: local value = mypkg.StatusPaymentRequired
// 注意: 常量只读，无 setter
func lua_StatusPaymentRequired_getter(L *lua.LState) int {
	var StatusPaymentRequired = lua.LNumber(http.StatusPaymentRequired)
	L.Push(StatusPaymentRequired)
	return 1
}

// lua_StatusPermanentRedirect_getter 获取常量 StatusPermanentRedirect 的值
// Lua 用法: local value = mypkg.StatusPermanentRedirect
// 注意: 常量只读，无 setter
func lua_StatusPermanentRedirect_getter(L *lua.LState) int {
	var StatusPermanentRedirect = lua.LNumber(http.StatusPermanentRedirect)
	L.Push(StatusPermanentRedirect)
	return 1
}

// lua_StatusPreconditionFailed_getter 获取常量 StatusPreconditionFailed 的值
// Lua 用法: local value = mypkg.StatusPreconditionFailed
// 注意: 常量只读，无 setter
func lua_StatusPreconditionFailed_getter(L *lua.LState) int {
	var StatusPreconditionFailed = lua.LNumber(http.StatusPreconditionFailed)
	L.Push(StatusPreconditionFailed)
	return 1
}

// lua_StatusPreconditionRequired_getter 获取常量 StatusPreconditionRequired 的值
// Lua 用法: local value = mypkg.StatusPreconditionRequired
// 注意: 常量只读，无 setter
func lua_StatusPreconditionRequired_getter(L *lua.LState) int {
	var StatusPreconditionRequired = lua.LNumber(http.StatusPreconditionRequired)
	L.Push(StatusPreconditionRequired)
	return 1
}

// lua_StatusProcessing_getter 获取常量 StatusProcessing 的值
// Lua 用法: local value = mypkg.StatusProcessing
// 注意: 常量只读，无 setter
func lua_StatusProcessing_getter(L *lua.LState) int {
	var StatusProcessing = lua.LNumber(http.StatusProcessing)
	L.Push(StatusProcessing)
	return 1
}

// lua_StatusProxyAuthRequired_getter 获取常量 StatusProxyAuthRequired 的值
// Lua 用法: local value = mypkg.StatusProxyAuthRequired
// 注意: 常量只读，无 setter
func lua_StatusProxyAuthRequired_getter(L *lua.LState) int {
	var StatusProxyAuthRequired = lua.LNumber(http.StatusProxyAuthRequired)
	L.Push(StatusProxyAuthRequired)
	return 1
}

// lua_StatusRequestEntityTooLarge_getter 获取常量 StatusRequestEntityTooLarge 的值
// Lua 用法: local value = mypkg.StatusRequestEntityTooLarge
// 注意: 常量只读，无 setter
func lua_StatusRequestEntityTooLarge_getter(L *lua.LState) int {
	var StatusRequestEntityTooLarge = lua.LNumber(http.StatusRequestEntityTooLarge)
	L.Push(StatusRequestEntityTooLarge)
	return 1
}

// lua_StatusRequestHeaderFieldsTooLarge_getter 获取常量 StatusRequestHeaderFieldsTooLarge 的值
// Lua 用法: local value = mypkg.StatusRequestHeaderFieldsTooLarge
// 注意: 常量只读，无 setter
func lua_StatusRequestHeaderFieldsTooLarge_getter(L *lua.LState) int {
	var StatusRequestHeaderFieldsTooLarge = lua.LNumber(http.StatusRequestHeaderFieldsTooLarge)
	L.Push(StatusRequestHeaderFieldsTooLarge)
	return 1
}

// lua_StatusRequestTimeout_getter 获取常量 StatusRequestTimeout 的值
// Lua 用法: local value = mypkg.StatusRequestTimeout
// 注意: 常量只读，无 setter
func lua_StatusRequestTimeout_getter(L *lua.LState) int {
	var StatusRequestTimeout = lua.LNumber(http.StatusRequestTimeout)
	L.Push(StatusRequestTimeout)
	return 1
}

// lua_StatusRequestURITooLong_getter 获取常量 StatusRequestURITooLong 的值
// Lua 用法: local value = mypkg.StatusRequestURITooLong
// 注意: 常量只读，无 setter
func lua_StatusRequestURITooLong_getter(L *lua.LState) int {
	var StatusRequestURITooLong = lua.LNumber(http.StatusRequestURITooLong)
	L.Push(StatusRequestURITooLong)
	return 1
}

// lua_StatusRequestedRangeNotSatisfiable_getter 获取常量 StatusRequestedRangeNotSatisfiable 的值
// Lua 用法: local value = mypkg.StatusRequestedRangeNotSatisfiable
// 注意: 常量只读，无 setter
func lua_StatusRequestedRangeNotSatisfiable_getter(L *lua.LState) int {
	var StatusRequestedRangeNotSatisfiable = lua.LNumber(http.StatusRequestedRangeNotSatisfiable)
	L.Push(StatusRequestedRangeNotSatisfiable)
	return 1
}

// lua_StatusResetContent_getter 获取常量 StatusResetContent 的值
// Lua 用法: local value = mypkg.StatusResetContent
// 注意: 常量只读，无 setter
func lua_StatusResetContent_getter(L *lua.LState) int {
	var StatusResetContent = lua.LNumber(http.StatusResetContent)
	L.Push(StatusResetContent)
	return 1
}

// lua_StatusSeeOther_getter 获取常量 StatusSeeOther 的值
// Lua 用法: local value = mypkg.StatusSeeOther
// 注意: 常量只读，无 setter
func lua_StatusSeeOther_getter(L *lua.LState) int {
	var StatusSeeOther = lua.LNumber(http.StatusSeeOther)
	L.Push(StatusSeeOther)
	return 1
}

// lua_StatusServiceUnavailable_getter 获取常量 StatusServiceUnavailable 的值
// Lua 用法: local value = mypkg.StatusServiceUnavailable
// 注意: 常量只读，无 setter
func lua_StatusServiceUnavailable_getter(L *lua.LState) int {
	var StatusServiceUnavailable = lua.LNumber(http.StatusServiceUnavailable)
	L.Push(StatusServiceUnavailable)
	return 1
}

// lua_StatusSwitchingProtocols_getter 获取常量 StatusSwitchingProtocols 的值
// Lua 用法: local value = mypkg.StatusSwitchingProtocols
// 注意: 常量只读，无 setter
func lua_StatusSwitchingProtocols_getter(L *lua.LState) int {
	var StatusSwitchingProtocols = lua.LNumber(http.StatusSwitchingProtocols)
	L.Push(StatusSwitchingProtocols)
	return 1
}

// lua_StatusTeapot_getter 获取常量 StatusTeapot 的值
// Lua 用法: local value = mypkg.StatusTeapot
// 注意: 常量只读，无 setter
func lua_StatusTeapot_getter(L *lua.LState) int {
	var StatusTeapot = lua.LNumber(http.StatusTeapot)
	L.Push(StatusTeapot)
	return 1
}

// lua_StatusTemporaryRedirect_getter 获取常量 StatusTemporaryRedirect 的值
// Lua 用法: local value = mypkg.StatusTemporaryRedirect
// 注意: 常量只读，无 setter
func lua_StatusTemporaryRedirect_getter(L *lua.LState) int {
	var StatusTemporaryRedirect = lua.LNumber(http.StatusTemporaryRedirect)
	L.Push(StatusTemporaryRedirect)
	return 1
}

// lua_StatusTooEarly_getter 获取常量 StatusTooEarly 的值
// Lua 用法: local value = mypkg.StatusTooEarly
// 注意: 常量只读，无 setter
func lua_StatusTooEarly_getter(L *lua.LState) int {
	var StatusTooEarly = lua.LNumber(http.StatusTooEarly)
	L.Push(StatusTooEarly)
	return 1
}

// lua_StatusTooManyRequests_getter 获取常量 StatusTooManyRequests 的值
// Lua 用法: local value = mypkg.StatusTooManyRequests
// 注意: 常量只读，无 setter
func lua_StatusTooManyRequests_getter(L *lua.LState) int {
	var StatusTooManyRequests = lua.LNumber(http.StatusTooManyRequests)
	L.Push(StatusTooManyRequests)
	return 1
}

// lua_StatusUnauthorized_getter 获取常量 StatusUnauthorized 的值
// Lua 用法: local value = mypkg.StatusUnauthorized
// 注意: 常量只读，无 setter
func lua_StatusUnauthorized_getter(L *lua.LState) int {
	var StatusUnauthorized = lua.LNumber(http.StatusUnauthorized)
	L.Push(StatusUnauthorized)
	return 1
}

// lua_StatusUnavailableForLegalReasons_getter 获取常量 StatusUnavailableForLegalReasons 的值
// Lua 用法: local value = mypkg.StatusUnavailableForLegalReasons
// 注意: 常量只读，无 setter
func lua_StatusUnavailableForLegalReasons_getter(L *lua.LState) int {
	var StatusUnavailableForLegalReasons = lua.LNumber(http.StatusUnavailableForLegalReasons)
	L.Push(StatusUnavailableForLegalReasons)
	return 1
}

// lua_StatusUnprocessableEntity_getter 获取常量 StatusUnprocessableEntity 的值
// Lua 用法: local value = mypkg.StatusUnprocessableEntity
// 注意: 常量只读，无 setter
func lua_StatusUnprocessableEntity_getter(L *lua.LState) int {
	var StatusUnprocessableEntity = lua.LNumber(http.StatusUnprocessableEntity)
	L.Push(StatusUnprocessableEntity)
	return 1
}

// lua_StatusUnsupportedMediaType_getter 获取常量 StatusUnsupportedMediaType 的值
// Lua 用法: local value = mypkg.StatusUnsupportedMediaType
// 注意: 常量只读，无 setter
func lua_StatusUnsupportedMediaType_getter(L *lua.LState) int {
	var StatusUnsupportedMediaType = lua.LNumber(http.StatusUnsupportedMediaType)
	L.Push(StatusUnsupportedMediaType)
	return 1
}

// lua_StatusUpgradeRequired_getter 获取常量 StatusUpgradeRequired 的值
// Lua 用法: local value = mypkg.StatusUpgradeRequired
// 注意: 常量只读，无 setter
func lua_StatusUpgradeRequired_getter(L *lua.LState) int {
	var StatusUpgradeRequired = lua.LNumber(http.StatusUpgradeRequired)
	L.Push(StatusUpgradeRequired)
	return 1
}

// lua_StatusUseProxy_getter 获取常量 StatusUseProxy 的值
// Lua 用法: local value = mypkg.StatusUseProxy
// 注意: 常量只读，无 setter
func lua_StatusUseProxy_getter(L *lua.LState) int {
	var StatusUseProxy = lua.LNumber(http.StatusUseProxy)
	L.Push(StatusUseProxy)
	return 1
}

// lua_StatusVariantAlsoNegotiates_getter 获取常量 StatusVariantAlsoNegotiates 的值
// Lua 用法: local value = mypkg.StatusVariantAlsoNegotiates
// 注意: 常量只读，无 setter
func lua_StatusVariantAlsoNegotiates_getter(L *lua.LState) int {
	var StatusVariantAlsoNegotiates = lua.LNumber(http.StatusVariantAlsoNegotiates)
	L.Push(StatusVariantAlsoNegotiates)
	return 1
}

// lua_TimeFormat_getter 获取常量 TimeFormat 的值
// Lua 用法: local value = mypkg.TimeFormat
// 注意: 常量只读，无 setter
func lua_TimeFormat_getter(L *lua.LState) int {
	var TimeFormat = lua.LString(http.TimeFormat)
	L.Push(TimeFormat)
	return 1
}

// lua_TrailerPrefix_getter 获取常量 TrailerPrefix 的值
// Lua 用法: local value = mypkg.TrailerPrefix
// 注意: 常量只读，无 setter
func lua_TrailerPrefix_getter(L *lua.LState) int {
	var TrailerPrefix = lua.LString(http.TrailerPrefix)
	L.Push(TrailerPrefix)
	return 1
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
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			case "DefaultClient":
				return lua_DefaultClient_getter(L)
			case "DefaultServeMux":
				return lua_DefaultServeMux_getter(L)
			case "DefaultTransport":
				return lua_DefaultTransport_getter(L)
			case "ErrAbortHandler":
				return lua_ErrAbortHandler_getter(L)
			case "ErrBodyNotAllowed":
				return lua_ErrBodyNotAllowed_getter(L)
			case "ErrBodyReadAfterClose":
				return lua_ErrBodyReadAfterClose_getter(L)
			case "ErrContentLength":
				return lua_ErrContentLength_getter(L)
			case "ErrHandlerTimeout":
				return lua_ErrHandlerTimeout_getter(L)
			case "ErrHeaderTooLong":
				return lua_ErrHeaderTooLong_getter(L)
			case "ErrHijacked":
				return lua_ErrHijacked_getter(L)
			case "ErrLineTooLong":
				return lua_ErrLineTooLong_getter(L)
			case "ErrMissingBoundary":
				return lua_ErrMissingBoundary_getter(L)
			case "ErrMissingContentLength":
				return lua_ErrMissingContentLength_getter(L)
			case "ErrMissingFile":
				return lua_ErrMissingFile_getter(L)
			case "ErrNoCookie":
				return lua_ErrNoCookie_getter(L)
			case "ErrNoLocation":
				return lua_ErrNoLocation_getter(L)
			case "ErrNotMultipart":
				return lua_ErrNotMultipart_getter(L)
			case "ErrNotSupported":
				return lua_ErrNotSupported_getter(L)
			case "ErrSchemeMismatch":
				return lua_ErrSchemeMismatch_getter(L)
			case "ErrServerClosed":
				return lua_ErrServerClosed_getter(L)
			case "ErrShortBody":
				return lua_ErrShortBody_getter(L)
			case "ErrSkipAltProtocol":
				return lua_ErrSkipAltProtocol_getter(L)
			case "ErrUnexpectedTrailer":
				return lua_ErrUnexpectedTrailer_getter(L)
			case "ErrUseLastResponse":
				return lua_ErrUseLastResponse_getter(L)
			case "ErrWriteAfterFlush":
				return lua_ErrWriteAfterFlush_getter(L)
			case "DefaultMaxHeaderBytes":
				return lua_DefaultMaxHeaderBytes_getter(L)
			case "DefaultMaxIdleConnsPerHost":
				return lua_DefaultMaxIdleConnsPerHost_getter(L)
			case "MethodConnect":
				return lua_MethodConnect_getter(L)
			case "MethodDelete":
				return lua_MethodDelete_getter(L)
			case "MethodGet":
				return lua_MethodGet_getter(L)
			case "MethodHead":
				return lua_MethodHead_getter(L)
			case "MethodOptions":
				return lua_MethodOptions_getter(L)
			case "MethodPatch":
				return lua_MethodPatch_getter(L)
			case "MethodPost":
				return lua_MethodPost_getter(L)
			case "MethodPut":
				return lua_MethodPut_getter(L)
			case "MethodTrace":
				return lua_MethodTrace_getter(L)
			case "SameSiteDefaultMode":
				return lua_SameSiteDefaultMode_getter(L)
			case "SameSiteLaxMode":
				return lua_SameSiteLaxMode_getter(L)
			case "SameSiteNoneMode":
				return lua_SameSiteNoneMode_getter(L)
			case "SameSiteStrictMode":
				return lua_SameSiteStrictMode_getter(L)
			case "StateActive":
				return lua_StateActive_getter(L)
			case "StateClosed":
				return lua_StateClosed_getter(L)
			case "StateHijacked":
				return lua_StateHijacked_getter(L)
			case "StateIdle":
				return lua_StateIdle_getter(L)
			case "StateNew":
				return lua_StateNew_getter(L)
			case "StatusAccepted":
				return lua_StatusAccepted_getter(L)
			case "StatusAlreadyReported":
				return lua_StatusAlreadyReported_getter(L)
			case "StatusBadGateway":
				return lua_StatusBadGateway_getter(L)
			case "StatusBadRequest":
				return lua_StatusBadRequest_getter(L)
			case "StatusConflict":
				return lua_StatusConflict_getter(L)
			case "StatusContinue":
				return lua_StatusContinue_getter(L)
			case "StatusCreated":
				return lua_StatusCreated_getter(L)
			case "StatusEarlyHints":
				return lua_StatusEarlyHints_getter(L)
			case "StatusExpectationFailed":
				return lua_StatusExpectationFailed_getter(L)
			case "StatusFailedDependency":
				return lua_StatusFailedDependency_getter(L)
			case "StatusForbidden":
				return lua_StatusForbidden_getter(L)
			case "StatusFound":
				return lua_StatusFound_getter(L)
			case "StatusGatewayTimeout":
				return lua_StatusGatewayTimeout_getter(L)
			case "StatusGone":
				return lua_StatusGone_getter(L)
			case "StatusHTTPVersionNotSupported":
				return lua_StatusHTTPVersionNotSupported_getter(L)
			case "StatusIMUsed":
				return lua_StatusIMUsed_getter(L)
			case "StatusInsufficientStorage":
				return lua_StatusInsufficientStorage_getter(L)
			case "StatusInternalServerError":
				return lua_StatusInternalServerError_getter(L)
			case "StatusLengthRequired":
				return lua_StatusLengthRequired_getter(L)
			case "StatusLocked":
				return lua_StatusLocked_getter(L)
			case "StatusLoopDetected":
				return lua_StatusLoopDetected_getter(L)
			case "StatusMethodNotAllowed":
				return lua_StatusMethodNotAllowed_getter(L)
			case "StatusMisdirectedRequest":
				return lua_StatusMisdirectedRequest_getter(L)
			case "StatusMovedPermanently":
				return lua_StatusMovedPermanently_getter(L)
			case "StatusMultiStatus":
				return lua_StatusMultiStatus_getter(L)
			case "StatusMultipleChoices":
				return lua_StatusMultipleChoices_getter(L)
			case "StatusNetworkAuthenticationRequired":
				return lua_StatusNetworkAuthenticationRequired_getter(L)
			case "StatusNoContent":
				return lua_StatusNoContent_getter(L)
			case "StatusNonAuthoritativeInfo":
				return lua_StatusNonAuthoritativeInfo_getter(L)
			case "StatusNotAcceptable":
				return lua_StatusNotAcceptable_getter(L)
			case "StatusNotExtended":
				return lua_StatusNotExtended_getter(L)
			case "StatusNotFound":
				return lua_StatusNotFound_getter(L)
			case "StatusNotImplemented":
				return lua_StatusNotImplemented_getter(L)
			case "StatusNotModified":
				return lua_StatusNotModified_getter(L)
			case "StatusOK":
				return lua_StatusOK_getter(L)
			case "StatusPartialContent":
				return lua_StatusPartialContent_getter(L)
			case "StatusPaymentRequired":
				return lua_StatusPaymentRequired_getter(L)
			case "StatusPermanentRedirect":
				return lua_StatusPermanentRedirect_getter(L)
			case "StatusPreconditionFailed":
				return lua_StatusPreconditionFailed_getter(L)
			case "StatusPreconditionRequired":
				return lua_StatusPreconditionRequired_getter(L)
			case "StatusProcessing":
				return lua_StatusProcessing_getter(L)
			case "StatusProxyAuthRequired":
				return lua_StatusProxyAuthRequired_getter(L)
			case "StatusRequestEntityTooLarge":
				return lua_StatusRequestEntityTooLarge_getter(L)
			case "StatusRequestHeaderFieldsTooLarge":
				return lua_StatusRequestHeaderFieldsTooLarge_getter(L)
			case "StatusRequestTimeout":
				return lua_StatusRequestTimeout_getter(L)
			case "StatusRequestURITooLong":
				return lua_StatusRequestURITooLong_getter(L)
			case "StatusRequestedRangeNotSatisfiable":
				return lua_StatusRequestedRangeNotSatisfiable_getter(L)
			case "StatusResetContent":
				return lua_StatusResetContent_getter(L)
			case "StatusSeeOther":
				return lua_StatusSeeOther_getter(L)
			case "StatusServiceUnavailable":
				return lua_StatusServiceUnavailable_getter(L)
			case "StatusSwitchingProtocols":
				return lua_StatusSwitchingProtocols_getter(L)
			case "StatusTeapot":
				return lua_StatusTeapot_getter(L)
			case "StatusTemporaryRedirect":
				return lua_StatusTemporaryRedirect_getter(L)
			case "StatusTooEarly":
				return lua_StatusTooEarly_getter(L)
			case "StatusTooManyRequests":
				return lua_StatusTooManyRequests_getter(L)
			case "StatusUnauthorized":
				return lua_StatusUnauthorized_getter(L)
			case "StatusUnavailableForLegalReasons":
				return lua_StatusUnavailableForLegalReasons_getter(L)
			case "StatusUnprocessableEntity":
				return lua_StatusUnprocessableEntity_getter(L)
			case "StatusUnsupportedMediaType":
				return lua_StatusUnsupportedMediaType_getter(L)
			case "StatusUpgradeRequired":
				return lua_StatusUpgradeRequired_getter(L)
			case "StatusUseProxy":
				return lua_StatusUseProxy_getter(L)
			case "StatusVariantAlsoNegotiates":
				return lua_StatusVariantAlsoNegotiates_getter(L)
			case "TimeFormat":
				return lua_TimeFormat_getter(L)
			case "TrailerPrefix":
				return lua_TrailerPrefix_getter(L)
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
			case "DefaultClient":
				return lua_DefaultClient_setter(L, 3)
			case "DefaultServeMux":
				return lua_DefaultServeMux_setter(L, 3)
			case "DefaultTransport":
				return lua_DefaultTransport_setter(L, 3)
			case "ErrAbortHandler":
				return lua_ErrAbortHandler_setter(L, 3)
			case "ErrBodyNotAllowed":
				return lua_ErrBodyNotAllowed_setter(L, 3)
			case "ErrBodyReadAfterClose":
				return lua_ErrBodyReadAfterClose_setter(L, 3)
			case "ErrContentLength":
				return lua_ErrContentLength_setter(L, 3)
			case "ErrHandlerTimeout":
				return lua_ErrHandlerTimeout_setter(L, 3)
			case "ErrHeaderTooLong":
				return lua_ErrHeaderTooLong_setter(L, 3)
			case "ErrHijacked":
				return lua_ErrHijacked_setter(L, 3)
			case "ErrLineTooLong":
				return lua_ErrLineTooLong_setter(L, 3)
			case "ErrMissingBoundary":
				return lua_ErrMissingBoundary_setter(L, 3)
			case "ErrMissingContentLength":
				return lua_ErrMissingContentLength_setter(L, 3)
			case "ErrMissingFile":
				return lua_ErrMissingFile_setter(L, 3)
			case "ErrNoCookie":
				return lua_ErrNoCookie_setter(L, 3)
			case "ErrNoLocation":
				return lua_ErrNoLocation_setter(L, 3)
			case "ErrNotMultipart":
				return lua_ErrNotMultipart_setter(L, 3)
			case "ErrNotSupported":
				return lua_ErrNotSupported_setter(L, 3)
			case "ErrSchemeMismatch":
				return lua_ErrSchemeMismatch_setter(L, 3)
			case "ErrServerClosed":
				return lua_ErrServerClosed_setter(L, 3)
			case "ErrShortBody":
				return lua_ErrShortBody_setter(L, 3)
			case "ErrSkipAltProtocol":
				return lua_ErrSkipAltProtocol_setter(L, 3)
			case "ErrUnexpectedTrailer":
				return lua_ErrUnexpectedTrailer_setter(L, 3)
			case "ErrUseLastResponse":
				return lua_ErrUseLastResponse_setter(L, 3)
			case "ErrWriteAfterFlush":
				return lua_ErrWriteAfterFlush_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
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
