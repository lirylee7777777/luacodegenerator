package lua_net

import (
	"context"
	"io"
	"luacodegenerator/pkg/converter"
	"net"
	"net/netip"
	"os"
	"syscall"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "net"

// ============================================================
//
// # Addr - Lua 类型绑定
//
// ============================================================

// Go 类型: net.Addr
// Lua 类型: Addr
// Metatable 名称: net.Addr
// LuaValueToAddr 将 Lua 值转换为 Go net.Addr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.Addr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAddr(L *lua.LState, lv lua.LValue) net.Addr {
	return converter.LuaValueToGoGeneric[net.Addr](L, lv)
}

// AddrToLuaValue 将 Go net.Addr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrToLuaValue(L *lua.LState, obj net.Addr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Addr_Network(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_Addr_String(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerAddr 注册 Addr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.Addr](L)
	L.SetField(mt, "__metatable", lua.LString("net.Addr"))
	getter := map[string]func(L *lua.LState, obj net.Addr) lua.LValue{
		"Network": func(L *lua.LState, obj net.Addr) lua.LValue { return L.NewFunction(lua_Addr_Network) },
		"String":  func(L *lua.LState, obj net.Addr) lua.LValue { return L.NewFunction(lua_Addr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAddr)))

	setter := map[string]func(L *lua.LState, obj net.Addr, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAddr)))

	// 注册构造方法
	creatorFunc := func() net.Addr { return nil }
	convertFunc := AddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Addr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.Addr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Addr", tb)
}

// ============================================================
//
// # AddrError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.AddrError
// Lua 类型: AddrError
// Metatable 名称: net.AddrError
// LuaValueToAddrError 将 Lua 值转换为 Go *net.AddrError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.AddrError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAddrError(L *lua.LState, lv lua.LValue) *net.AddrError {
	return converter.LuaValueToGoGeneric[*net.AddrError](L, lv)
}

// AddrErrorToLuaValue 将 Go *net.AddrError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrErrorToLuaValue(L *lua.LState, obj *net.AddrError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_AddrError_Addr_getter 获取 AddrError.Addr 字段值
// Lua 用法: local value = obj.Addr
func lua_AddrError_Addr_getter(L *lua.LState, obj *net.AddrError) lua.LValue {
	var Addr = lua.LString(obj.Addr)
	return Addr
}

// lua_AddrError_Addr_setter 设置 AddrError.Addr 字段值
// Lua 用法: obj.Addr = value
func lua_AddrError_Addr_setter(L *lua.LState, obj *net.AddrError, index int) int {
	var Addr = (string)(lua.LVAsString(L.Get(index)))
	obj.Addr = Addr
	return 0
}

// lua_AddrError_Err_getter 获取 AddrError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_AddrError_Err_getter(L *lua.LState, obj *net.AddrError) lua.LValue {
	var Err = lua.LString(obj.Err)
	return Err
}

// lua_AddrError_Err_setter 设置 AddrError.Err 字段值
// Lua 用法: obj.Err = value
func lua_AddrError_Err_setter(L *lua.LState, obj *net.AddrError, index int) int {
	var Err = (string)(lua.LVAsString(L.Get(index)))
	obj.Err = Err
	return 0
}

func lua_AddrError_Error(L *lua.LState) int {
	if obj := LuaValueToAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_AddrError_Temporary(L *lua.LState) int {
	if obj := LuaValueToAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_AddrError_Timeout(L *lua.LState) int {
	if obj := LuaValueToAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

// registerAddrError 注册 AddrError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddrError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.AddrError](L)
	L.SetField(mt, "__metatable", lua.LString("net.AddrError"))
	getter := map[string]func(L *lua.LState, obj *net.AddrError) lua.LValue{
		"Addr":      lua_AddrError_Addr_getter,
		"Err":       lua_AddrError_Err_getter,
		"Error":     func(L *lua.LState, obj *net.AddrError) lua.LValue { return L.NewFunction(lua_AddrError_Error) },
		"Temporary": func(L *lua.LState, obj *net.AddrError) lua.LValue { return L.NewFunction(lua_AddrError_Temporary) },
		"Timeout":   func(L *lua.LState, obj *net.AddrError) lua.LValue { return L.NewFunction(lua_AddrError_Timeout) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAddrError)))

	setter := map[string]func(L *lua.LState, obj *net.AddrError, idx int) int{
		"Addr": lua_AddrError_Addr_setter,
		"Err":  lua_AddrError_Err_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAddrError)))

	// 注册构造方法
	creatorFunc := func() *net.AddrError { return new(net.AddrError) }
	convertFunc := AddrErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("AddrError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.AddrError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("AddrError", tb)
}

// ============================================================
//
// # Buffers - Lua 类型绑定
//
// ============================================================

// Go 类型: net.Buffers
// Lua 类型: Buffers
// Metatable 名称: net.Buffers
// LuaValueToBuffers 将 Lua 值转换为 Go net.Buffers 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.Buffers: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBuffers(L *lua.LState, lv lua.LValue) net.Buffers {
	return converter.LuaValueToGoGeneric[net.Buffers](L, lv)
}

// BuffersToLuaValue 将 Go net.Buffers 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BuffersToLuaValue(L *lua.LState, obj net.Buffers) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Buffers_Read(L *lua.LState) int {
	if obj := LuaValueToBuffers(L, L.Get(1)); obj != nil {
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

func lua_Buffers_WriteTo(L *lua.LState) int {
	if obj := LuaValueToBuffers(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1, result2 := obj.WriteTo(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerBuffers 注册 Buffers 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBuffers(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.Buffers](L)
	L.SetField(mt, "__metatable", lua.LString("net.Buffers"))
	getter := map[string]func(L *lua.LState, obj net.Buffers) lua.LValue{
		"Read":    func(L *lua.LState, obj net.Buffers) lua.LValue { return L.NewFunction(lua_Buffers_Read) },
		"WriteTo": func(L *lua.LState, obj net.Buffers) lua.LValue { return L.NewFunction(lua_Buffers_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBuffers)))

	setter := map[string]func(L *lua.LState, obj net.Buffers, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBuffers)))

	// 注册构造方法
	creatorFunc := func() net.Buffers { return nil }
	convertFunc := BuffersToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Buffers"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.Buffers](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Buffers", tb)
}

// ============================================================
//
// # Conn - Lua 类型绑定
//
// ============================================================

// Go 类型: net.Conn
// Lua 类型: Conn
// Metatable 名称: net.Conn
// LuaValueToConn 将 Lua 值转换为 Go net.Conn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.Conn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToConn(L *lua.LState, lv lua.LValue) net.Conn {
	return converter.LuaValueToGoGeneric[net.Conn](L, lv)
}

// ConnToLuaValue 将 Go net.Conn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ConnToLuaValue(L *lua.LState, obj net.Conn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Conn_Close(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_Conn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_Conn_Read(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {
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

func lua_Conn_RemoteAddr(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {

		result1 := obj.RemoteAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoteAddr'")
	return 0
}

func lua_Conn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_Conn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {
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

func lua_Conn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {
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

func lua_Conn_Write(L *lua.LState) int {
	if obj := LuaValueToConn(L, L.Get(1)); obj != nil {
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

// registerConn 注册 Conn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.Conn](L)
	L.SetField(mt, "__metatable", lua.LString("net.Conn"))
	getter := map[string]func(L *lua.LState, obj net.Conn) lua.LValue{
		"Close":            func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_Close) },
		"LocalAddr":        func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_LocalAddr) },
		"Read":             func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_Read) },
		"RemoteAddr":       func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_RemoteAddr) },
		"SetDeadline":      func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_SetDeadline) },
		"SetReadDeadline":  func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_SetReadDeadline) },
		"SetWriteDeadline": func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_SetWriteDeadline) },
		"Write":            func(L *lua.LState, obj net.Conn) lua.LValue { return L.NewFunction(lua_Conn_Write) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToConn)))

	setter := map[string]func(L *lua.LState, obj net.Conn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToConn)))

	// 注册构造方法
	creatorFunc := func() net.Conn { return nil }
	convertFunc := ConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Conn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.Conn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Conn", tb)
}

// ============================================================
//
// # DNSConfigError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.DNSConfigError
// Lua 类型: DNSConfigError
// Metatable 名称: net.DNSConfigError
// LuaValueToDNSConfigError 将 Lua 值转换为 Go *net.DNSConfigError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.DNSConfigError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDNSConfigError(L *lua.LState, lv lua.LValue) *net.DNSConfigError {
	return converter.LuaValueToGoGeneric[*net.DNSConfigError](L, lv)
}

// DNSConfigErrorToLuaValue 将 Go *net.DNSConfigError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DNSConfigErrorToLuaValue(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DNSConfigError_Err_getter 获取 DNSConfigError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_DNSConfigError_Err_getter(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_DNSConfigError_Err_setter 设置 DNSConfigError.Err 字段值
// Lua 用法: obj.Err = value
func lua_DNSConfigError_Err_setter(L *lua.LState, obj *net.DNSConfigError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

func lua_DNSConfigError_Error(L *lua.LState) int {
	if obj := LuaValueToDNSConfigError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_DNSConfigError_Temporary(L *lua.LState) int {
	if obj := LuaValueToDNSConfigError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_DNSConfigError_Timeout(L *lua.LState) int {
	if obj := LuaValueToDNSConfigError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

func lua_DNSConfigError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToDNSConfigError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerDNSConfigError 注册 DNSConfigError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDNSConfigError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.DNSConfigError](L)
	L.SetField(mt, "__metatable", lua.LString("net.DNSConfigError"))
	getter := map[string]func(L *lua.LState, obj *net.DNSConfigError) lua.LValue{
		"Err": lua_DNSConfigError_Err_getter,
		"Error": func(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
			return L.NewFunction(lua_DNSConfigError_Error)
		},
		"Temporary": func(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
			return L.NewFunction(lua_DNSConfigError_Temporary)
		},
		"Timeout": func(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
			return L.NewFunction(lua_DNSConfigError_Timeout)
		},
		"Unwrap": func(L *lua.LState, obj *net.DNSConfigError) lua.LValue {
			return L.NewFunction(lua_DNSConfigError_Unwrap)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDNSConfigError)))

	setter := map[string]func(L *lua.LState, obj *net.DNSConfigError, idx int) int{
		"Err": lua_DNSConfigError_Err_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDNSConfigError)))

	// 注册构造方法
	creatorFunc := func() *net.DNSConfigError { return new(net.DNSConfigError) }
	convertFunc := DNSConfigErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DNSConfigError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.DNSConfigError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DNSConfigError", tb)
}

// ============================================================
//
// # DNSError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.DNSError
// Lua 类型: DNSError
// Metatable 名称: net.DNSError
// LuaValueToDNSError 将 Lua 值转换为 Go *net.DNSError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.DNSError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDNSError(L *lua.LState, lv lua.LValue) *net.DNSError {
	return converter.LuaValueToGoGeneric[*net.DNSError](L, lv)
}

// DNSErrorToLuaValue 将 Go *net.DNSError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DNSErrorToLuaValue(L *lua.LState, obj *net.DNSError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DNSError_Err_getter 获取 DNSError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_DNSError_Err_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var Err = lua.LString(obj.Err)
	return Err
}

// lua_DNSError_Err_setter 设置 DNSError.Err 字段值
// Lua 用法: obj.Err = value
func lua_DNSError_Err_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var Err = (string)(lua.LVAsString(L.Get(index)))
	obj.Err = Err
	return 0
}

// lua_DNSError_IsNotFound_getter 获取 DNSError.IsNotFound 字段值
// Lua 用法: local value = obj.IsNotFound
func lua_DNSError_IsNotFound_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var IsNotFound = lua.LBool(obj.IsNotFound)
	return IsNotFound
}

// lua_DNSError_IsNotFound_setter 设置 DNSError.IsNotFound 字段值
// Lua 用法: obj.IsNotFound = value
func lua_DNSError_IsNotFound_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var IsNotFound = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsNotFound = IsNotFound
	return 0
}

// lua_DNSError_IsTemporary_getter 获取 DNSError.IsTemporary 字段值
// Lua 用法: local value = obj.IsTemporary
func lua_DNSError_IsTemporary_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var IsTemporary = lua.LBool(obj.IsTemporary)
	return IsTemporary
}

// lua_DNSError_IsTemporary_setter 设置 DNSError.IsTemporary 字段值
// Lua 用法: obj.IsTemporary = value
func lua_DNSError_IsTemporary_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var IsTemporary = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsTemporary = IsTemporary
	return 0
}

// lua_DNSError_IsTimeout_getter 获取 DNSError.IsTimeout 字段值
// Lua 用法: local value = obj.IsTimeout
func lua_DNSError_IsTimeout_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var IsTimeout = lua.LBool(obj.IsTimeout)
	return IsTimeout
}

// lua_DNSError_IsTimeout_setter 设置 DNSError.IsTimeout 字段值
// Lua 用法: obj.IsTimeout = value
func lua_DNSError_IsTimeout_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var IsTimeout = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsTimeout = IsTimeout
	return 0
}

// lua_DNSError_Name_getter 获取 DNSError.Name 字段值
// Lua 用法: local value = obj.Name
func lua_DNSError_Name_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_DNSError_Name_setter 设置 DNSError.Name 字段值
// Lua 用法: obj.Name = value
func lua_DNSError_Name_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_DNSError_Server_getter 获取 DNSError.Server 字段值
// Lua 用法: local value = obj.Server
func lua_DNSError_Server_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var Server = lua.LString(obj.Server)
	return Server
}

// lua_DNSError_Server_setter 设置 DNSError.Server 字段值
// Lua 用法: obj.Server = value
func lua_DNSError_Server_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var Server = (string)(lua.LVAsString(L.Get(index)))
	obj.Server = Server
	return 0
}

// lua_DNSError_UnwrapErr_getter 获取 DNSError.UnwrapErr 字段值
// Lua 用法: local value = obj.UnwrapErr
func lua_DNSError_UnwrapErr_getter(L *lua.LState, obj *net.DNSError) lua.LValue {
	var UnwrapErr = converter.GoErrorToLuaValue(obj.UnwrapErr)
	return UnwrapErr
}

// lua_DNSError_UnwrapErr_setter 设置 DNSError.UnwrapErr 字段值
// Lua 用法: obj.UnwrapErr = value
func lua_DNSError_UnwrapErr_setter(L *lua.LState, obj *net.DNSError, index int) int {
	var UnwrapErr = converter.LuaValueToGoError(L, L.Get(index))
	obj.UnwrapErr = UnwrapErr
	return 0
}

func lua_DNSError_Error(L *lua.LState) int {
	if obj := LuaValueToDNSError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_DNSError_Temporary(L *lua.LState) int {
	if obj := LuaValueToDNSError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_DNSError_Timeout(L *lua.LState) int {
	if obj := LuaValueToDNSError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

func lua_DNSError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToDNSError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerDNSError 注册 DNSError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDNSError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.DNSError](L)
	L.SetField(mt, "__metatable", lua.LString("net.DNSError"))
	getter := map[string]func(L *lua.LState, obj *net.DNSError) lua.LValue{
		"Err":         lua_DNSError_Err_getter,
		"IsNotFound":  lua_DNSError_IsNotFound_getter,
		"IsTemporary": lua_DNSError_IsTemporary_getter,
		"IsTimeout":   lua_DNSError_IsTimeout_getter,
		"Name":        lua_DNSError_Name_getter,
		"Server":      lua_DNSError_Server_getter,
		"UnwrapErr":   lua_DNSError_UnwrapErr_getter,
		"Error":       func(L *lua.LState, obj *net.DNSError) lua.LValue { return L.NewFunction(lua_DNSError_Error) },
		"Temporary":   func(L *lua.LState, obj *net.DNSError) lua.LValue { return L.NewFunction(lua_DNSError_Temporary) },
		"Timeout":     func(L *lua.LState, obj *net.DNSError) lua.LValue { return L.NewFunction(lua_DNSError_Timeout) },
		"Unwrap":      func(L *lua.LState, obj *net.DNSError) lua.LValue { return L.NewFunction(lua_DNSError_Unwrap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDNSError)))

	setter := map[string]func(L *lua.LState, obj *net.DNSError, idx int) int{
		"Err":         lua_DNSError_Err_setter,
		"IsNotFound":  lua_DNSError_IsNotFound_setter,
		"IsTemporary": lua_DNSError_IsTemporary_setter,
		"IsTimeout":   lua_DNSError_IsTimeout_setter,
		"Name":        lua_DNSError_Name_setter,
		"Server":      lua_DNSError_Server_setter,
		"UnwrapErr":   lua_DNSError_UnwrapErr_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDNSError)))

	// 注册构造方法
	creatorFunc := func() *net.DNSError { return new(net.DNSError) }
	convertFunc := DNSErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DNSError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.DNSError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DNSError", tb)
}

// ============================================================
//
// # Dialer - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.Dialer
// Lua 类型: Dialer
// Metatable 名称: net.Dialer
// LuaValueToDialer 将 Lua 值转换为 Go *net.Dialer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.Dialer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDialer(L *lua.LState, lv lua.LValue) *net.Dialer {
	return converter.LuaValueToGoGeneric[*net.Dialer](L, lv)
}

// DialerToLuaValue 将 Go *net.Dialer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DialerToLuaValue(L *lua.LState, obj *net.Dialer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Dialer_Control_getter 获取 Dialer.Control 字段值
// Lua 用法: local value = obj.Control
func lua_Dialer_Control_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var Control = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = converter.LuaValueToGoGeneric[syscall.RawConn](L, L.Get(3))

		result1 := obj.Control(arg1, arg2, arg3)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return Control
}

// lua_Dialer_Control_setter 设置 Dialer.Control 字段值
// Lua 用法: obj.Control = value
func lua_Dialer_Control_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var Control func(string, string, syscall.RawConn) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Control = func(a1 string, a2 string, a3 syscall.RawConn) error {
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
			var arg3 = converter.GoGenericToLuaValue(L, a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.Control = Control
	return 0
}

// lua_Dialer_ControlContext_getter 获取 Dialer.ControlContext 字段值
// Lua 用法: local value = obj.ControlContext
func lua_Dialer_ControlContext_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var ControlContext = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))
		var arg4 = converter.LuaValueToGoGeneric[syscall.RawConn](L, L.Get(4))

		result1 := obj.ControlContext(arg1, arg2, arg3, arg4)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return ControlContext
}

// lua_Dialer_ControlContext_setter 设置 Dialer.ControlContext 字段值
// Lua 用法: obj.ControlContext = value
func lua_Dialer_ControlContext_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var ControlContext func(context.Context, string, string, syscall.RawConn) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		ControlContext = func(a1 context.Context, a2 string, a3 string, a4 syscall.RawConn) error {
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
			var arg4 = converter.GoGenericToLuaValue(L, a4)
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
	obj.ControlContext = ControlContext
	return 0
}

// lua_Dialer_Deadline_getter 获取 Dialer.Deadline 字段值
// Lua 用法: local value = obj.Deadline
func lua_Dialer_Deadline_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var Deadline = converter.GoGenericToLuaValue(L, &obj.Deadline)
	return Deadline
}

// lua_Dialer_Deadline_setter 设置 Dialer.Deadline 字段值
// Lua 用法: obj.Deadline = value
func lua_Dialer_Deadline_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var Deadline time.Time
	if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(index)); value != nil {
		Deadline = *value
	}
	obj.Deadline = Deadline
	return 0
}

// lua_Dialer_DualStack_getter 获取 Dialer.DualStack 字段值
// Lua 用法: local value = obj.DualStack
func lua_Dialer_DualStack_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var DualStack = lua.LBool(obj.DualStack)
	return DualStack
}

// lua_Dialer_DualStack_setter 设置 Dialer.DualStack 字段值
// Lua 用法: obj.DualStack = value
func lua_Dialer_DualStack_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var DualStack = (bool)(lua.LVAsBool(L.Get(index)))
	obj.DualStack = DualStack
	return 0
}

// lua_Dialer_FallbackDelay_getter 获取 Dialer.FallbackDelay 字段值
// Lua 用法: local value = obj.FallbackDelay
func lua_Dialer_FallbackDelay_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var FallbackDelay = lua.LNumber(obj.FallbackDelay)
	return FallbackDelay
}

// lua_Dialer_FallbackDelay_setter 设置 Dialer.FallbackDelay 字段值
// Lua 用法: obj.FallbackDelay = value
func lua_Dialer_FallbackDelay_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var FallbackDelay = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.FallbackDelay = FallbackDelay
	return 0
}

// lua_Dialer_KeepAlive_getter 获取 Dialer.KeepAlive 字段值
// Lua 用法: local value = obj.KeepAlive
func lua_Dialer_KeepAlive_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var KeepAlive = lua.LNumber(obj.KeepAlive)
	return KeepAlive
}

// lua_Dialer_KeepAlive_setter 设置 Dialer.KeepAlive 字段值
// Lua 用法: obj.KeepAlive = value
func lua_Dialer_KeepAlive_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var KeepAlive = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.KeepAlive = KeepAlive
	return 0
}

// lua_Dialer_KeepAliveConfig_getter 获取 Dialer.KeepAliveConfig 字段值
// Lua 用法: local value = obj.KeepAliveConfig
func lua_Dialer_KeepAliveConfig_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var KeepAliveConfig = KeepAliveConfigToLuaValue(L, &obj.KeepAliveConfig)
	return KeepAliveConfig
}

// lua_Dialer_KeepAliveConfig_setter 设置 Dialer.KeepAliveConfig 字段值
// Lua 用法: obj.KeepAliveConfig = value
func lua_Dialer_KeepAliveConfig_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var KeepAliveConfig net.KeepAliveConfig
	if value := LuaValueToKeepAliveConfig(L, L.Get(index)); value != nil {
		KeepAliveConfig = *value
	}
	obj.KeepAliveConfig = KeepAliveConfig
	return 0
}

// lua_Dialer_LocalAddr_getter 获取 Dialer.LocalAddr 字段值
// Lua 用法: local value = obj.LocalAddr
func lua_Dialer_LocalAddr_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var LocalAddr = AddrToLuaValue(L, obj.LocalAddr)
	return LocalAddr
}

// lua_Dialer_LocalAddr_setter 设置 Dialer.LocalAddr 字段值
// Lua 用法: obj.LocalAddr = value
func lua_Dialer_LocalAddr_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var LocalAddr net.Addr
	if value := LuaValueToAddr(L, L.Get(index)); value != nil {
		LocalAddr = value
	}
	obj.LocalAddr = LocalAddr
	return 0
}

// lua_Dialer_Resolver_getter 获取 Dialer.Resolver 字段值
// Lua 用法: local value = obj.Resolver
func lua_Dialer_Resolver_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var Resolver = ResolverToLuaValue(L, obj.Resolver)
	return Resolver
}

// lua_Dialer_Resolver_setter 设置 Dialer.Resolver 字段值
// Lua 用法: obj.Resolver = value
func lua_Dialer_Resolver_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var Resolver *net.Resolver
	if value := LuaValueToResolver(L, L.Get(index)); value != nil {
		Resolver = value
	}
	obj.Resolver = Resolver
	return 0
}

// lua_Dialer_Timeout_getter 获取 Dialer.Timeout 字段值
// Lua 用法: local value = obj.Timeout
func lua_Dialer_Timeout_getter(L *lua.LState, obj *net.Dialer) lua.LValue {
	var Timeout = lua.LNumber(obj.Timeout)
	return Timeout
}

// lua_Dialer_Timeout_setter 设置 Dialer.Timeout 字段值
// Lua 用法: obj.Timeout = value
func lua_Dialer_Timeout_setter(L *lua.LState, obj *net.Dialer, index int) int {
	var Timeout = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.Timeout = Timeout
	return 0
}

func lua_Dialer_Dial(L *lua.LState) int {
	if obj := LuaValueToDialer(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.Dial(arg1, arg2)

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Dial'")
	return 0
}

func lua_Dialer_DialContext(L *lua.LState) int {
	if obj := LuaValueToDialer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.DialContext(arg1, arg2, arg3)

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'DialContext'")
	return 0
}

func lua_Dialer_MultipathTCP(L *lua.LState) int {
	if obj := LuaValueToDialer(L, L.Get(1)); obj != nil {

		result1 := obj.MultipathTCP()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MultipathTCP'")
	return 0
}

func lua_Dialer_SetMultipathTCP(L *lua.LState) int {
	if obj := LuaValueToDialer(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetMultipathTCP(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetMultipathTCP'")
	return 0
}

// registerDialer 注册 Dialer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDialer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.Dialer](L)
	L.SetField(mt, "__metatable", lua.LString("net.Dialer"))
	getter := map[string]func(L *lua.LState, obj *net.Dialer) lua.LValue{
		"Control":         lua_Dialer_Control_getter,
		"ControlContext":  lua_Dialer_ControlContext_getter,
		"Deadline":        lua_Dialer_Deadline_getter,
		"DualStack":       lua_Dialer_DualStack_getter,
		"FallbackDelay":   lua_Dialer_FallbackDelay_getter,
		"KeepAlive":       lua_Dialer_KeepAlive_getter,
		"KeepAliveConfig": lua_Dialer_KeepAliveConfig_getter,
		"LocalAddr":       lua_Dialer_LocalAddr_getter,
		"Resolver":        lua_Dialer_Resolver_getter,
		"Timeout":         lua_Dialer_Timeout_getter,
		"Dial":            func(L *lua.LState, obj *net.Dialer) lua.LValue { return L.NewFunction(lua_Dialer_Dial) },
		"DialContext":     func(L *lua.LState, obj *net.Dialer) lua.LValue { return L.NewFunction(lua_Dialer_DialContext) },
		"MultipathTCP":    func(L *lua.LState, obj *net.Dialer) lua.LValue { return L.NewFunction(lua_Dialer_MultipathTCP) },
		"SetMultipathTCP": func(L *lua.LState, obj *net.Dialer) lua.LValue { return L.NewFunction(lua_Dialer_SetMultipathTCP) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDialer)))

	setter := map[string]func(L *lua.LState, obj *net.Dialer, idx int) int{
		"Control":         lua_Dialer_Control_setter,
		"ControlContext":  lua_Dialer_ControlContext_setter,
		"Deadline":        lua_Dialer_Deadline_setter,
		"DualStack":       lua_Dialer_DualStack_setter,
		"FallbackDelay":   lua_Dialer_FallbackDelay_setter,
		"KeepAlive":       lua_Dialer_KeepAlive_setter,
		"KeepAliveConfig": lua_Dialer_KeepAliveConfig_setter,
		"LocalAddr":       lua_Dialer_LocalAddr_setter,
		"Resolver":        lua_Dialer_Resolver_setter,
		"Timeout":         lua_Dialer_Timeout_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDialer)))

	// 注册构造方法
	creatorFunc := func() *net.Dialer { return new(net.Dialer) }
	convertFunc := DialerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Dialer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.Dialer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Dialer", tb)
}

// ============================================================
//
// # Error - Lua 类型绑定
//
// ============================================================

// Go 类型: net.Error
// Lua 类型: Error
// Metatable 名称: net.Error
// LuaValueToError 将 Lua 值转换为 Go net.Error 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.Error: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToError(L *lua.LState, lv lua.LValue) net.Error {
	return converter.LuaValueToGoGeneric[net.Error](L, lv)
}

// ErrorToLuaValue 将 Go net.Error 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorToLuaValue(L *lua.LState, obj net.Error) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

// registerError 注册 Error 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.Error](L)
	L.SetField(mt, "__metatable", lua.LString("net.Error"))
	getter := map[string]func(L *lua.LState, obj net.Error) lua.LValue{
		"Error":     func(L *lua.LState, obj net.Error) lua.LValue { return L.NewFunction(lua_Error_Error) },
		"Temporary": func(L *lua.LState, obj net.Error) lua.LValue { return L.NewFunction(lua_Error_Temporary) },
		"Timeout":   func(L *lua.LState, obj net.Error) lua.LValue { return L.NewFunction(lua_Error_Timeout) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToError)))

	setter := map[string]func(L *lua.LState, obj net.Error, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToError)))

	// 注册构造方法
	creatorFunc := func() net.Error { return nil }
	convertFunc := ErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Error"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.Error](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Error", tb)
}

// ============================================================
//
// # Flags - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.Flags
// Lua 类型: Flags
// Metatable 名称: net.Flags
// LuaValueToFlags 将 Lua 值转换为 Go *net.Flags 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.Flags: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFlags(L *lua.LState, lv lua.LValue) *net.Flags {
	return converter.LuaValueToGoGeneric[*net.Flags](L, lv)
}

// FlagsToLuaValue 将 Go *net.Flags 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FlagsToLuaValue(L *lua.LState, obj *net.Flags) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Flags_String(L *lua.LState) int {
	if obj := LuaValueToFlags(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerFlags 注册 Flags 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFlags(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.Flags](L)
	L.SetField(mt, "__metatable", lua.LString("net.Flags"))
	getter := map[string]func(L *lua.LState, obj *net.Flags) lua.LValue{
		"String": func(L *lua.LState, obj *net.Flags) lua.LValue { return L.NewFunction(lua_Flags_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFlags)))

	setter := map[string]func(L *lua.LState, obj *net.Flags, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFlags)))

	// 注册构造方法
	creatorFunc := func() *net.Flags { return new(net.Flags) }
	convertFunc := FlagsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Flags"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.Flags](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Flags", tb)
}

// ============================================================
//
// # HardwareAddr - Lua 类型绑定
//
// ============================================================

// Go 类型: net.HardwareAddr
// Lua 类型: HardwareAddr
// Metatable 名称: net.HardwareAddr
// LuaValueToHardwareAddr 将 Lua 值转换为 Go net.HardwareAddr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.HardwareAddr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHardwareAddr(L *lua.LState, lv lua.LValue) net.HardwareAddr {
	return converter.LuaValueToGoGeneric[net.HardwareAddr](L, lv)
}

// HardwareAddrToLuaValue 将 Go net.HardwareAddr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HardwareAddrToLuaValue(L *lua.LState, obj net.HardwareAddr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_HardwareAddr_String(L *lua.LState) int {
	if obj := LuaValueToHardwareAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerHardwareAddr 注册 HardwareAddr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHardwareAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.HardwareAddr](L)
	L.SetField(mt, "__metatable", lua.LString("net.HardwareAddr"))
	getter := map[string]func(L *lua.LState, obj net.HardwareAddr) lua.LValue{
		"String": func(L *lua.LState, obj net.HardwareAddr) lua.LValue { return L.NewFunction(lua_HardwareAddr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToHardwareAddr)))

	setter := map[string]func(L *lua.LState, obj net.HardwareAddr, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToHardwareAddr)))

	// 注册构造方法
	creatorFunc := func() net.HardwareAddr { return nil }
	convertFunc := HardwareAddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("HardwareAddr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.HardwareAddr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("HardwareAddr", tb)
}

// ============================================================
//
// # IP - Lua 类型绑定
//
// ============================================================

// Go 类型: net.IP
// Lua 类型: IP
// Metatable 名称: net.IP
// LuaValueToIP 将 Lua 值转换为 Go net.IP 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.IP: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIP(L *lua.LState, lv lua.LValue) net.IP {
	return converter.LuaValueToGoGeneric[net.IP](L, lv)
}

// IPToLuaValue 将 Go net.IP 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IPToLuaValue(L *lua.LState, obj net.IP) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_IP_AppendText(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {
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

func lua_IP_DefaultMask(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.DefaultMask()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'DefaultMask'")
	return 0
}

func lua_IP_Equal(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {
		var arg1 = []byte{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Equal(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Equal'")
	return 0
}

func lua_IP_IsGlobalUnicast(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsGlobalUnicast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsGlobalUnicast'")
	return 0
}

func lua_IP_IsInterfaceLocalMulticast(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsInterfaceLocalMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsInterfaceLocalMulticast'")
	return 0
}

func lua_IP_IsLinkLocalMulticast(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsLinkLocalMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLinkLocalMulticast'")
	return 0
}

func lua_IP_IsLinkLocalUnicast(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsLinkLocalUnicast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLinkLocalUnicast'")
	return 0
}

func lua_IP_IsLoopback(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsLoopback()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLoopback'")
	return 0
}

func lua_IP_IsMulticast(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsMulticast'")
	return 0
}

func lua_IP_IsPrivate(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsPrivate()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsPrivate'")
	return 0
}

func lua_IP_IsUnspecified(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.IsUnspecified()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsUnspecified'")
	return 0
}

func lua_IP_MarshalText(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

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

func lua_IP_Mask(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {
		var arg1 = []byte{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Mask(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Mask'")
	return 0
}

func lua_IP_String(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_IP_To16(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.To16()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'To16'")
	return 0
}

func lua_IP_To4(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {

		result1 := obj.To4()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'To4'")
	return 0
}

func lua_IP_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToIP(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

// registerIP 注册 IP 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIP(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.IP](L)
	L.SetField(mt, "__metatable", lua.LString("net.IP"))
	getter := map[string]func(L *lua.LState, obj net.IP) lua.LValue{
		"AppendText":                func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_AppendText) },
		"DefaultMask":               func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_DefaultMask) },
		"Equal":                     func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_Equal) },
		"IsGlobalUnicast":           func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsGlobalUnicast) },
		"IsInterfaceLocalMulticast": func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsInterfaceLocalMulticast) },
		"IsLinkLocalMulticast":      func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsLinkLocalMulticast) },
		"IsLinkLocalUnicast":        func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsLinkLocalUnicast) },
		"IsLoopback":                func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsLoopback) },
		"IsMulticast":               func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsMulticast) },
		"IsPrivate":                 func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsPrivate) },
		"IsUnspecified":             func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_IsUnspecified) },
		"MarshalText":               func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_MarshalText) },
		"Mask":                      func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_Mask) },
		"String":                    func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_String) },
		"To16":                      func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_To16) },
		"To4":                       func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_To4) },
		"UnmarshalText":             func(L *lua.LState, obj net.IP) lua.LValue { return L.NewFunction(lua_IP_UnmarshalText) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIP)))

	setter := map[string]func(L *lua.LState, obj net.IP, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIP)))

	// 注册构造方法
	creatorFunc := func() net.IP { return nil }
	convertFunc := IPToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IP"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.IP](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IP", tb)
}

// ============================================================
//
// # IPAddr - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.IPAddr
// Lua 类型: IPAddr
// Metatable 名称: net.IPAddr
// LuaValueToIPAddr 将 Lua 值转换为 Go *net.IPAddr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.IPAddr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIPAddr(L *lua.LState, lv lua.LValue) *net.IPAddr {
	return converter.LuaValueToGoGeneric[*net.IPAddr](L, lv)
}

// IPAddrToLuaValue 将 Go *net.IPAddr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IPAddrToLuaValue(L *lua.LState, obj *net.IPAddr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IPAddr_IP_getter 获取 IPAddr.IP 字段值
// Lua 用法: local value = obj.IP
func lua_IPAddr_IP_getter(L *lua.LState, obj *net.IPAddr) lua.LValue {
	var IP = L.NewTable()
	if len(obj.IP) > 0 {
		for _, gv := range obj.IP {
			var IP_item = converter.GoGenericToLuaValue(L, gv)
			IP.Append(IP_item)
		}
	}
	return IP
}

// lua_IPAddr_IP_setter 设置 IPAddr.IP 字段值
// Lua 用法: obj.IP = value
func lua_IPAddr_IP_setter(L *lua.LState, obj *net.IPAddr, index int) int {
	var IP = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IP = append(IP, gv)
		}
	}
	obj.IP = IP
	return 0
}

// lua_IPAddr_Zone_getter 获取 IPAddr.Zone 字段值
// Lua 用法: local value = obj.Zone
func lua_IPAddr_Zone_getter(L *lua.LState, obj *net.IPAddr) lua.LValue {
	var Zone = lua.LString(obj.Zone)
	return Zone
}

// lua_IPAddr_Zone_setter 设置 IPAddr.Zone 字段值
// Lua 用法: obj.Zone = value
func lua_IPAddr_Zone_setter(L *lua.LState, obj *net.IPAddr, index int) int {
	var Zone = (string)(lua.LVAsString(L.Get(index)))
	obj.Zone = Zone
	return 0
}

func lua_IPAddr_Network(L *lua.LState) int {
	if obj := LuaValueToIPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_IPAddr_String(L *lua.LState) int {
	if obj := LuaValueToIPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerIPAddr 注册 IPAddr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIPAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.IPAddr](L)
	L.SetField(mt, "__metatable", lua.LString("net.IPAddr"))
	getter := map[string]func(L *lua.LState, obj *net.IPAddr) lua.LValue{
		"IP":      lua_IPAddr_IP_getter,
		"Zone":    lua_IPAddr_Zone_getter,
		"Network": func(L *lua.LState, obj *net.IPAddr) lua.LValue { return L.NewFunction(lua_IPAddr_Network) },
		"String":  func(L *lua.LState, obj *net.IPAddr) lua.LValue { return L.NewFunction(lua_IPAddr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIPAddr)))

	setter := map[string]func(L *lua.LState, obj *net.IPAddr, idx int) int{
		"IP":   lua_IPAddr_IP_setter,
		"Zone": lua_IPAddr_Zone_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIPAddr)))

	// 注册构造方法
	creatorFunc := func() *net.IPAddr { return new(net.IPAddr) }
	convertFunc := IPAddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IPAddr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.IPAddr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IPAddr", tb)
}

// ============================================================
//
// # IPConn - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.IPConn
// Lua 类型: IPConn
// Metatable 名称: net.IPConn
// LuaValueToIPConn 将 Lua 值转换为 Go *net.IPConn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.IPConn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIPConn(L *lua.LState, lv lua.LValue) *net.IPConn {
	return converter.LuaValueToGoGeneric[*net.IPConn](L, lv)
}

// IPConnToLuaValue 将 Go *net.IPConn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IPConnToLuaValue(L *lua.LState, obj *net.IPConn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_IPConn_Close(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_IPConn_File(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_IPConn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_IPConn_Read(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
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

func lua_IPConn_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = AddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_IPConn_ReadFromIP(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFromIP(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = IPAddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFromIP'")
	return 0
}

func lua_IPConn_ReadMsgIP(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1, result2, result3, result4, result5 := obj.ReadMsgIP(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		var lresult4 = IPAddrToLuaValue(L, result4)
		L.Push(lresult4)
		var lresult5 = converter.GoErrorToLuaValue(result5)
		L.Push(lresult5)
		return 5
	}
	L.ArgError(1, "does not 'ReadMsgIP'")
	return 0
}

func lua_IPConn_RemoteAddr(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {

		result1 := obj.RemoteAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoteAddr'")
	return 0
}

func lua_IPConn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_IPConn_SetReadBuffer(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetReadBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadBuffer'")
	return 0
}

func lua_IPConn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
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

func lua_IPConn_SetWriteBuffer(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetWriteBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteBuffer'")
	return 0
}

func lua_IPConn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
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

func lua_IPConn_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

func lua_IPConn_Write(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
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

func lua_IPConn_WriteMsgIP(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))
		var arg3 *net.IPAddr
		if value := LuaValueToIPAddr(L, L.Get(4)); value != nil {
			arg3 = value
		}

		result1, result2, result3 := obj.WriteMsgIP(arg1, arg2, arg3)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'WriteMsgIP'")
	return 0
}

func lua_IPConn_WriteTo(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 net.Addr
		if value := LuaValueToAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteTo(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

func lua_IPConn_WriteToIP(L *lua.LState) int {
	if obj := LuaValueToIPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 *net.IPAddr
		if value := LuaValueToIPAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteToIP(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteToIP'")
	return 0
}

// registerIPConn 注册 IPConn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIPConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.IPConn](L)
	L.SetField(mt, "__metatable", lua.LString("net.IPConn"))
	getter := map[string]func(L *lua.LState, obj *net.IPConn) lua.LValue{
		"Close":            func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_Close) },
		"File":             func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_File) },
		"LocalAddr":        func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_LocalAddr) },
		"Read":             func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_Read) },
		"ReadFrom":         func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_ReadFrom) },
		"ReadFromIP":       func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_ReadFromIP) },
		"ReadMsgIP":        func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_ReadMsgIP) },
		"RemoteAddr":       func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_RemoteAddr) },
		"SetDeadline":      func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SetDeadline) },
		"SetReadBuffer":    func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SetReadBuffer) },
		"SetReadDeadline":  func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SetReadDeadline) },
		"SetWriteBuffer":   func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SetWriteBuffer) },
		"SetWriteDeadline": func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SetWriteDeadline) },
		"SyscallConn":      func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_SyscallConn) },
		"Write":            func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_Write) },
		"WriteMsgIP":       func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_WriteMsgIP) },
		"WriteTo":          func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_WriteTo) },
		"WriteToIP":        func(L *lua.LState, obj *net.IPConn) lua.LValue { return L.NewFunction(lua_IPConn_WriteToIP) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIPConn)))

	setter := map[string]func(L *lua.LState, obj *net.IPConn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIPConn)))

	// 注册构造方法
	creatorFunc := func() *net.IPConn { return new(net.IPConn) }
	convertFunc := IPConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IPConn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.IPConn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IPConn", tb)
}

// ============================================================
//
// # IPMask - Lua 类型绑定
//
// ============================================================

// Go 类型: net.IPMask
// Lua 类型: IPMask
// Metatable 名称: net.IPMask
// LuaValueToIPMask 将 Lua 值转换为 Go net.IPMask 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.IPMask: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIPMask(L *lua.LState, lv lua.LValue) net.IPMask {
	return converter.LuaValueToGoGeneric[net.IPMask](L, lv)
}

// IPMaskToLuaValue 将 Go net.IPMask 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IPMaskToLuaValue(L *lua.LState, obj net.IPMask) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_IPMask_Size(L *lua.LState) int {
	if obj := LuaValueToIPMask(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_IPMask_String(L *lua.LState) int {
	if obj := LuaValueToIPMask(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerIPMask 注册 IPMask 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIPMask(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.IPMask](L)
	L.SetField(mt, "__metatable", lua.LString("net.IPMask"))
	getter := map[string]func(L *lua.LState, obj net.IPMask) lua.LValue{
		"Size":   func(L *lua.LState, obj net.IPMask) lua.LValue { return L.NewFunction(lua_IPMask_Size) },
		"String": func(L *lua.LState, obj net.IPMask) lua.LValue { return L.NewFunction(lua_IPMask_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIPMask)))

	setter := map[string]func(L *lua.LState, obj net.IPMask, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIPMask)))

	// 注册构造方法
	creatorFunc := func() net.IPMask { return nil }
	convertFunc := IPMaskToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IPMask"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.IPMask](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IPMask", tb)
}

// ============================================================
//
// # IPNet - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.IPNet
// Lua 类型: IPNet
// Metatable 名称: net.IPNet
// LuaValueToIPNet 将 Lua 值转换为 Go *net.IPNet 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.IPNet: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToIPNet(L *lua.LState, lv lua.LValue) *net.IPNet {
	return converter.LuaValueToGoGeneric[*net.IPNet](L, lv)
}

// IPNetToLuaValue 将 Go *net.IPNet 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func IPNetToLuaValue(L *lua.LState, obj *net.IPNet) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_IPNet_IP_getter 获取 IPNet.IP 字段值
// Lua 用法: local value = obj.IP
func lua_IPNet_IP_getter(L *lua.LState, obj *net.IPNet) lua.LValue {
	var IP = L.NewTable()
	if len(obj.IP) > 0 {
		for _, gv := range obj.IP {
			var IP_item = converter.GoGenericToLuaValue(L, gv)
			IP.Append(IP_item)
		}
	}
	return IP
}

// lua_IPNet_IP_setter 设置 IPNet.IP 字段值
// Lua 用法: obj.IP = value
func lua_IPNet_IP_setter(L *lua.LState, obj *net.IPNet, index int) int {
	var IP = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IP = append(IP, gv)
		}
	}
	obj.IP = IP
	return 0
}

// lua_IPNet_Mask_getter 获取 IPNet.Mask 字段值
// Lua 用法: local value = obj.Mask
func lua_IPNet_Mask_getter(L *lua.LState, obj *net.IPNet) lua.LValue {
	var Mask = L.NewTable()
	if len(obj.Mask) > 0 {
		for _, gv := range obj.Mask {
			var Mask_item = converter.GoGenericToLuaValue(L, gv)
			Mask.Append(Mask_item)
		}
	}
	return Mask
}

// lua_IPNet_Mask_setter 设置 IPNet.Mask 字段值
// Lua 用法: obj.Mask = value
func lua_IPNet_Mask_setter(L *lua.LState, obj *net.IPNet, index int) int {
	var Mask = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			Mask = append(Mask, gv)
		}
	}
	obj.Mask = Mask
	return 0
}

func lua_IPNet_Contains(L *lua.LState) int {
	if obj := LuaValueToIPNet(L, L.Get(1)); obj != nil {
		var arg1 = []byte{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Contains(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Contains'")
	return 0
}

func lua_IPNet_Network(L *lua.LState) int {
	if obj := LuaValueToIPNet(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_IPNet_String(L *lua.LState) int {
	if obj := LuaValueToIPNet(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerIPNet 注册 IPNet 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerIPNet(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.IPNet](L)
	L.SetField(mt, "__metatable", lua.LString("net.IPNet"))
	getter := map[string]func(L *lua.LState, obj *net.IPNet) lua.LValue{
		"IP":       lua_IPNet_IP_getter,
		"Mask":     lua_IPNet_Mask_getter,
		"Contains": func(L *lua.LState, obj *net.IPNet) lua.LValue { return L.NewFunction(lua_IPNet_Contains) },
		"Network":  func(L *lua.LState, obj *net.IPNet) lua.LValue { return L.NewFunction(lua_IPNet_Network) },
		"String":   func(L *lua.LState, obj *net.IPNet) lua.LValue { return L.NewFunction(lua_IPNet_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToIPNet)))

	setter := map[string]func(L *lua.LState, obj *net.IPNet, idx int) int{
		"IP":   lua_IPNet_IP_setter,
		"Mask": lua_IPNet_Mask_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToIPNet)))

	// 注册构造方法
	creatorFunc := func() *net.IPNet { return new(net.IPNet) }
	convertFunc := IPNetToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("IPNet"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.IPNet](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("IPNet", tb)
}

// ============================================================
//
// # Interface - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.Interface
// Lua 类型: Interface
// Metatable 名称: net.Interface
// LuaValueToInterface 将 Lua 值转换为 Go *net.Interface 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.Interface: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInterface(L *lua.LState, lv lua.LValue) *net.Interface {
	return converter.LuaValueToGoGeneric[*net.Interface](L, lv)
}

// InterfaceToLuaValue 将 Go *net.Interface 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InterfaceToLuaValue(L *lua.LState, obj *net.Interface) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Interface_Flags_getter 获取 Interface.Flags 字段值
// Lua 用法: local value = obj.Flags
func lua_Interface_Flags_getter(L *lua.LState, obj *net.Interface) lua.LValue {
	var Flags = lua.LNumber(obj.Flags)
	return Flags
}

// lua_Interface_Flags_setter 设置 Interface.Flags 字段值
// Lua 用法: obj.Flags = value
func lua_Interface_Flags_setter(L *lua.LState, obj *net.Interface, index int) int {
	var Flags = (net.Flags)(lua.LVAsNumber(L.Get(index)))
	obj.Flags = Flags
	return 0
}

// lua_Interface_HardwareAddr_getter 获取 Interface.HardwareAddr 字段值
// Lua 用法: local value = obj.HardwareAddr
func lua_Interface_HardwareAddr_getter(L *lua.LState, obj *net.Interface) lua.LValue {
	var HardwareAddr = L.NewTable()
	if len(obj.HardwareAddr) > 0 {
		for _, gv := range obj.HardwareAddr {
			var HardwareAddr_item = converter.GoGenericToLuaValue(L, gv)
			HardwareAddr.Append(HardwareAddr_item)
		}
	}
	return HardwareAddr
}

// lua_Interface_HardwareAddr_setter 设置 Interface.HardwareAddr 字段值
// Lua 用法: obj.HardwareAddr = value
func lua_Interface_HardwareAddr_setter(L *lua.LState, obj *net.Interface, index int) int {
	var HardwareAddr = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			HardwareAddr = append(HardwareAddr, gv)
		}
	}
	obj.HardwareAddr = HardwareAddr
	return 0
}

// lua_Interface_Index_getter 获取 Interface.Index 字段值
// Lua 用法: local value = obj.Index
func lua_Interface_Index_getter(L *lua.LState, obj *net.Interface) lua.LValue {
	var Index = lua.LNumber(obj.Index)
	return Index
}

// lua_Interface_Index_setter 设置 Interface.Index 字段值
// Lua 用法: obj.Index = value
func lua_Interface_Index_setter(L *lua.LState, obj *net.Interface, index int) int {
	var Index = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Index = Index
	return 0
}

// lua_Interface_MTU_getter 获取 Interface.MTU 字段值
// Lua 用法: local value = obj.MTU
func lua_Interface_MTU_getter(L *lua.LState, obj *net.Interface) lua.LValue {
	var MTU = lua.LNumber(obj.MTU)
	return MTU
}

// lua_Interface_MTU_setter 设置 Interface.MTU 字段值
// Lua 用法: obj.MTU = value
func lua_Interface_MTU_setter(L *lua.LState, obj *net.Interface, index int) int {
	var MTU = (int)(lua.LVAsNumber(L.Get(index)))
	obj.MTU = MTU
	return 0
}

// lua_Interface_Name_getter 获取 Interface.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Interface_Name_getter(L *lua.LState, obj *net.Interface) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Interface_Name_setter 设置 Interface.Name 字段值
// Lua 用法: obj.Name = value
func lua_Interface_Name_setter(L *lua.LState, obj *net.Interface, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

func lua_Interface_Addrs(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Addrs()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = AddrToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Addrs'")
	return 0
}

func lua_Interface_MulticastAddrs(L *lua.LState) int {
	if obj := LuaValueToInterface(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MulticastAddrs()

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = AddrToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MulticastAddrs'")
	return 0
}

// registerInterface 注册 Interface 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInterface(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.Interface](L)
	L.SetField(mt, "__metatable", lua.LString("net.Interface"))
	getter := map[string]func(L *lua.LState, obj *net.Interface) lua.LValue{
		"Flags":          lua_Interface_Flags_getter,
		"HardwareAddr":   lua_Interface_HardwareAddr_getter,
		"Index":          lua_Interface_Index_getter,
		"MTU":            lua_Interface_MTU_getter,
		"Name":           lua_Interface_Name_getter,
		"Addrs":          func(L *lua.LState, obj *net.Interface) lua.LValue { return L.NewFunction(lua_Interface_Addrs) },
		"MulticastAddrs": func(L *lua.LState, obj *net.Interface) lua.LValue { return L.NewFunction(lua_Interface_MulticastAddrs) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInterface)))

	setter := map[string]func(L *lua.LState, obj *net.Interface, idx int) int{
		"Flags":        lua_Interface_Flags_setter,
		"HardwareAddr": lua_Interface_HardwareAddr_setter,
		"Index":        lua_Interface_Index_setter,
		"MTU":          lua_Interface_MTU_setter,
		"Name":         lua_Interface_Name_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInterface)))

	// 注册构造方法
	creatorFunc := func() *net.Interface { return new(net.Interface) }
	convertFunc := InterfaceToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Interface"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.Interface](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Interface", tb)
}

// ============================================================
//
// # InvalidAddrError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.InvalidAddrError
// Lua 类型: InvalidAddrError
// Metatable 名称: net.InvalidAddrError
// LuaValueToInvalidAddrError 将 Lua 值转换为 Go *net.InvalidAddrError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.InvalidAddrError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToInvalidAddrError(L *lua.LState, lv lua.LValue) *net.InvalidAddrError {
	return converter.LuaValueToGoGeneric[*net.InvalidAddrError](L, lv)
}

// InvalidAddrErrorToLuaValue 将 Go *net.InvalidAddrError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func InvalidAddrErrorToLuaValue(L *lua.LState, obj *net.InvalidAddrError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_InvalidAddrError_Error(L *lua.LState) int {
	if obj := LuaValueToInvalidAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_InvalidAddrError_Temporary(L *lua.LState) int {
	if obj := LuaValueToInvalidAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_InvalidAddrError_Timeout(L *lua.LState) int {
	if obj := LuaValueToInvalidAddrError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

// registerInvalidAddrError 注册 InvalidAddrError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerInvalidAddrError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.InvalidAddrError](L)
	L.SetField(mt, "__metatable", lua.LString("net.InvalidAddrError"))
	getter := map[string]func(L *lua.LState, obj *net.InvalidAddrError) lua.LValue{
		"Error": func(L *lua.LState, obj *net.InvalidAddrError) lua.LValue {
			return L.NewFunction(lua_InvalidAddrError_Error)
		},
		"Temporary": func(L *lua.LState, obj *net.InvalidAddrError) lua.LValue {
			return L.NewFunction(lua_InvalidAddrError_Temporary)
		},
		"Timeout": func(L *lua.LState, obj *net.InvalidAddrError) lua.LValue {
			return L.NewFunction(lua_InvalidAddrError_Timeout)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToInvalidAddrError)))

	setter := map[string]func(L *lua.LState, obj *net.InvalidAddrError, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToInvalidAddrError)))

	// 注册构造方法
	creatorFunc := func() *net.InvalidAddrError { return new(net.InvalidAddrError) }
	convertFunc := InvalidAddrErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("InvalidAddrError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.InvalidAddrError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("InvalidAddrError", tb)
}

// ============================================================
//
// # KeepAliveConfig - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.KeepAliveConfig
// Lua 类型: KeepAliveConfig
// Metatable 名称: net.KeepAliveConfig
// LuaValueToKeepAliveConfig 将 Lua 值转换为 Go *net.KeepAliveConfig 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.KeepAliveConfig: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToKeepAliveConfig(L *lua.LState, lv lua.LValue) *net.KeepAliveConfig {
	return converter.LuaValueToGoGeneric[*net.KeepAliveConfig](L, lv)
}

// KeepAliveConfigToLuaValue 将 Go *net.KeepAliveConfig 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func KeepAliveConfigToLuaValue(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_KeepAliveConfig_Count_getter 获取 KeepAliveConfig.Count 字段值
// Lua 用法: local value = obj.Count
func lua_KeepAliveConfig_Count_getter(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue {
	var Count = lua.LNumber(obj.Count)
	return Count
}

// lua_KeepAliveConfig_Count_setter 设置 KeepAliveConfig.Count 字段值
// Lua 用法: obj.Count = value
func lua_KeepAliveConfig_Count_setter(L *lua.LState, obj *net.KeepAliveConfig, index int) int {
	var Count = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Count = Count
	return 0
}

// lua_KeepAliveConfig_Enable_getter 获取 KeepAliveConfig.Enable 字段值
// Lua 用法: local value = obj.Enable
func lua_KeepAliveConfig_Enable_getter(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue {
	var Enable = lua.LBool(obj.Enable)
	return Enable
}

// lua_KeepAliveConfig_Enable_setter 设置 KeepAliveConfig.Enable 字段值
// Lua 用法: obj.Enable = value
func lua_KeepAliveConfig_Enable_setter(L *lua.LState, obj *net.KeepAliveConfig, index int) int {
	var Enable = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Enable = Enable
	return 0
}

// lua_KeepAliveConfig_Idle_getter 获取 KeepAliveConfig.Idle 字段值
// Lua 用法: local value = obj.Idle
func lua_KeepAliveConfig_Idle_getter(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue {
	var Idle = lua.LNumber(obj.Idle)
	return Idle
}

// lua_KeepAliveConfig_Idle_setter 设置 KeepAliveConfig.Idle 字段值
// Lua 用法: obj.Idle = value
func lua_KeepAliveConfig_Idle_setter(L *lua.LState, obj *net.KeepAliveConfig, index int) int {
	var Idle = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.Idle = Idle
	return 0
}

// lua_KeepAliveConfig_Interval_getter 获取 KeepAliveConfig.Interval 字段值
// Lua 用法: local value = obj.Interval
func lua_KeepAliveConfig_Interval_getter(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue {
	var Interval = lua.LNumber(obj.Interval)
	return Interval
}

// lua_KeepAliveConfig_Interval_setter 设置 KeepAliveConfig.Interval 字段值
// Lua 用法: obj.Interval = value
func lua_KeepAliveConfig_Interval_setter(L *lua.LState, obj *net.KeepAliveConfig, index int) int {
	var Interval = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.Interval = Interval
	return 0
}

// registerKeepAliveConfig 注册 KeepAliveConfig 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerKeepAliveConfig(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.KeepAliveConfig](L)
	L.SetField(mt, "__metatable", lua.LString("net.KeepAliveConfig"))
	getter := map[string]func(L *lua.LState, obj *net.KeepAliveConfig) lua.LValue{
		"Count":    lua_KeepAliveConfig_Count_getter,
		"Enable":   lua_KeepAliveConfig_Enable_getter,
		"Idle":     lua_KeepAliveConfig_Idle_getter,
		"Interval": lua_KeepAliveConfig_Interval_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToKeepAliveConfig)))

	setter := map[string]func(L *lua.LState, obj *net.KeepAliveConfig, idx int) int{
		"Count":    lua_KeepAliveConfig_Count_setter,
		"Enable":   lua_KeepAliveConfig_Enable_setter,
		"Idle":     lua_KeepAliveConfig_Idle_setter,
		"Interval": lua_KeepAliveConfig_Interval_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToKeepAliveConfig)))

	// 注册构造方法
	creatorFunc := func() *net.KeepAliveConfig { return new(net.KeepAliveConfig) }
	convertFunc := KeepAliveConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("KeepAliveConfig"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.KeepAliveConfig](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("KeepAliveConfig", tb)
}

// ============================================================
//
// # ListenConfig - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.ListenConfig
// Lua 类型: ListenConfig
// Metatable 名称: net.ListenConfig
// LuaValueToListenConfig 将 Lua 值转换为 Go *net.ListenConfig 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.ListenConfig: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToListenConfig(L *lua.LState, lv lua.LValue) *net.ListenConfig {
	return converter.LuaValueToGoGeneric[*net.ListenConfig](L, lv)
}

// ListenConfigToLuaValue 将 Go *net.ListenConfig 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ListenConfigToLuaValue(L *lua.LState, obj *net.ListenConfig) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ListenConfig_Control_getter 获取 ListenConfig.Control 字段值
// Lua 用法: local value = obj.Control
func lua_ListenConfig_Control_getter(L *lua.LState, obj *net.ListenConfig) lua.LValue {
	var Control = L.NewFunction(func(L *lua.LState) int {
		var arg1 = (string)(lua.LVAsString(L.Get(1)))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = converter.LuaValueToGoGeneric[syscall.RawConn](L, L.Get(3))

		result1 := obj.Control(arg1, arg2, arg3)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	})
	return Control
}

// lua_ListenConfig_Control_setter 设置 ListenConfig.Control 字段值
// Lua 用法: obj.Control = value
func lua_ListenConfig_Control_setter(L *lua.LState, obj *net.ListenConfig, index int) int {
	var Control func(string, string, syscall.RawConn) error
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Control = func(a1 string, a2 string, a3 syscall.RawConn) error {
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
			var arg3 = converter.GoGenericToLuaValue(L, a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.Control = Control
	return 0
}

// lua_ListenConfig_KeepAlive_getter 获取 ListenConfig.KeepAlive 字段值
// Lua 用法: local value = obj.KeepAlive
func lua_ListenConfig_KeepAlive_getter(L *lua.LState, obj *net.ListenConfig) lua.LValue {
	var KeepAlive = lua.LNumber(obj.KeepAlive)
	return KeepAlive
}

// lua_ListenConfig_KeepAlive_setter 设置 ListenConfig.KeepAlive 字段值
// Lua 用法: obj.KeepAlive = value
func lua_ListenConfig_KeepAlive_setter(L *lua.LState, obj *net.ListenConfig, index int) int {
	var KeepAlive = (time.Duration)(lua.LVAsNumber(L.Get(index)))
	obj.KeepAlive = KeepAlive
	return 0
}

// lua_ListenConfig_KeepAliveConfig_getter 获取 ListenConfig.KeepAliveConfig 字段值
// Lua 用法: local value = obj.KeepAliveConfig
func lua_ListenConfig_KeepAliveConfig_getter(L *lua.LState, obj *net.ListenConfig) lua.LValue {
	var KeepAliveConfig = KeepAliveConfigToLuaValue(L, &obj.KeepAliveConfig)
	return KeepAliveConfig
}

// lua_ListenConfig_KeepAliveConfig_setter 设置 ListenConfig.KeepAliveConfig 字段值
// Lua 用法: obj.KeepAliveConfig = value
func lua_ListenConfig_KeepAliveConfig_setter(L *lua.LState, obj *net.ListenConfig, index int) int {
	var KeepAliveConfig net.KeepAliveConfig
	if value := LuaValueToKeepAliveConfig(L, L.Get(index)); value != nil {
		KeepAliveConfig = *value
	}
	obj.KeepAliveConfig = KeepAliveConfig
	return 0
}

func lua_ListenConfig_Listen(L *lua.LState) int {
	if obj := LuaValueToListenConfig(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.Listen(arg1, arg2, arg3)

		var lresult1 = ListenerToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Listen'")
	return 0
}

func lua_ListenConfig_ListenPacket(L *lua.LState) int {
	if obj := LuaValueToListenConfig(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.ListenPacket(arg1, arg2, arg3)

		var lresult1 = PacketConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ListenPacket'")
	return 0
}

func lua_ListenConfig_MultipathTCP(L *lua.LState) int {
	if obj := LuaValueToListenConfig(L, L.Get(1)); obj != nil {

		result1 := obj.MultipathTCP()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MultipathTCP'")
	return 0
}

func lua_ListenConfig_SetMultipathTCP(L *lua.LState) int {
	if obj := LuaValueToListenConfig(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetMultipathTCP(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetMultipathTCP'")
	return 0
}

// registerListenConfig 注册 ListenConfig 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerListenConfig(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.ListenConfig](L)
	L.SetField(mt, "__metatable", lua.LString("net.ListenConfig"))
	getter := map[string]func(L *lua.LState, obj *net.ListenConfig) lua.LValue{
		"Control":         lua_ListenConfig_Control_getter,
		"KeepAlive":       lua_ListenConfig_KeepAlive_getter,
		"KeepAliveConfig": lua_ListenConfig_KeepAliveConfig_getter,
		"Listen":          func(L *lua.LState, obj *net.ListenConfig) lua.LValue { return L.NewFunction(lua_ListenConfig_Listen) },
		"ListenPacket": func(L *lua.LState, obj *net.ListenConfig) lua.LValue {
			return L.NewFunction(lua_ListenConfig_ListenPacket)
		},
		"MultipathTCP": func(L *lua.LState, obj *net.ListenConfig) lua.LValue {
			return L.NewFunction(lua_ListenConfig_MultipathTCP)
		},
		"SetMultipathTCP": func(L *lua.LState, obj *net.ListenConfig) lua.LValue {
			return L.NewFunction(lua_ListenConfig_SetMultipathTCP)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToListenConfig)))

	setter := map[string]func(L *lua.LState, obj *net.ListenConfig, idx int) int{
		"Control":         lua_ListenConfig_Control_setter,
		"KeepAlive":       lua_ListenConfig_KeepAlive_setter,
		"KeepAliveConfig": lua_ListenConfig_KeepAliveConfig_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToListenConfig)))

	// 注册构造方法
	creatorFunc := func() *net.ListenConfig { return new(net.ListenConfig) }
	convertFunc := ListenConfigToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ListenConfig"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.ListenConfig](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ListenConfig", tb)
}

// ============================================================
//
// # Listener - Lua 类型绑定
//
// ============================================================

// Go 类型: net.Listener
// Lua 类型: Listener
// Metatable 名称: net.Listener
// LuaValueToListener 将 Lua 值转换为 Go net.Listener 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.Listener: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToListener(L *lua.LState, lv lua.LValue) net.Listener {
	return converter.LuaValueToGoGeneric[net.Listener](L, lv)
}

// ListenerToLuaValue 将 Go net.Listener 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ListenerToLuaValue(L *lua.LState, obj net.Listener) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Listener_Accept(L *lua.LState) int {
	if obj := LuaValueToListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Accept()

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Accept'")
	return 0
}

func lua_Listener_Addr(L *lua.LState) int {
	if obj := LuaValueToListener(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_Listener_Close(L *lua.LState) int {
	if obj := LuaValueToListener(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

// registerListener 注册 Listener 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerListener(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.Listener](L)
	L.SetField(mt, "__metatable", lua.LString("net.Listener"))
	getter := map[string]func(L *lua.LState, obj net.Listener) lua.LValue{
		"Accept": func(L *lua.LState, obj net.Listener) lua.LValue { return L.NewFunction(lua_Listener_Accept) },
		"Addr":   func(L *lua.LState, obj net.Listener) lua.LValue { return L.NewFunction(lua_Listener_Addr) },
		"Close":  func(L *lua.LState, obj net.Listener) lua.LValue { return L.NewFunction(lua_Listener_Close) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToListener)))

	setter := map[string]func(L *lua.LState, obj net.Listener, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToListener)))

	// 注册构造方法
	creatorFunc := func() net.Listener { return nil }
	convertFunc := ListenerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Listener"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.Listener](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Listener", tb)
}

// ============================================================
//
// # MX - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.MX
// Lua 类型: MX
// Metatable 名称: net.MX
// LuaValueToMX 将 Lua 值转换为 Go *net.MX 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.MX: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMX(L *lua.LState, lv lua.LValue) *net.MX {
	return converter.LuaValueToGoGeneric[*net.MX](L, lv)
}

// MXToLuaValue 将 Go *net.MX 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MXToLuaValue(L *lua.LState, obj *net.MX) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_MX_Host_getter 获取 MX.Host 字段值
// Lua 用法: local value = obj.Host
func lua_MX_Host_getter(L *lua.LState, obj *net.MX) lua.LValue {
	var Host = lua.LString(obj.Host)
	return Host
}

// lua_MX_Host_setter 设置 MX.Host 字段值
// Lua 用法: obj.Host = value
func lua_MX_Host_setter(L *lua.LState, obj *net.MX, index int) int {
	var Host = (string)(lua.LVAsString(L.Get(index)))
	obj.Host = Host
	return 0
}

// lua_MX_Pref_getter 获取 MX.Pref 字段值
// Lua 用法: local value = obj.Pref
func lua_MX_Pref_getter(L *lua.LState, obj *net.MX) lua.LValue {
	var Pref = lua.LNumber(obj.Pref)
	return Pref
}

// lua_MX_Pref_setter 设置 MX.Pref 字段值
// Lua 用法: obj.Pref = value
func lua_MX_Pref_setter(L *lua.LState, obj *net.MX, index int) int {
	var Pref = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Pref = Pref
	return 0
}

// registerMX 注册 MX 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMX(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.MX](L)
	L.SetField(mt, "__metatable", lua.LString("net.MX"))
	getter := map[string]func(L *lua.LState, obj *net.MX) lua.LValue{
		"Host": lua_MX_Host_getter,
		"Pref": lua_MX_Pref_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMX)))

	setter := map[string]func(L *lua.LState, obj *net.MX, idx int) int{
		"Host": lua_MX_Host_setter,
		"Pref": lua_MX_Pref_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMX)))

	// 注册构造方法
	creatorFunc := func() *net.MX { return new(net.MX) }
	convertFunc := MXToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("MX"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.MX](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("MX", tb)
}

// ============================================================
//
// # NS - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.NS
// Lua 类型: NS
// Metatable 名称: net.NS
// LuaValueToNS 将 Lua 值转换为 Go *net.NS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.NS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNS(L *lua.LState, lv lua.LValue) *net.NS {
	return converter.LuaValueToGoGeneric[*net.NS](L, lv)
}

// NSToLuaValue 将 Go *net.NS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NSToLuaValue(L *lua.LState, obj *net.NS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_NS_Host_getter 获取 NS.Host 字段值
// Lua 用法: local value = obj.Host
func lua_NS_Host_getter(L *lua.LState, obj *net.NS) lua.LValue {
	var Host = lua.LString(obj.Host)
	return Host
}

// lua_NS_Host_setter 设置 NS.Host 字段值
// Lua 用法: obj.Host = value
func lua_NS_Host_setter(L *lua.LState, obj *net.NS, index int) int {
	var Host = (string)(lua.LVAsString(L.Get(index)))
	obj.Host = Host
	return 0
}

// registerNS 注册 NS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.NS](L)
	L.SetField(mt, "__metatable", lua.LString("net.NS"))
	getter := map[string]func(L *lua.LState, obj *net.NS) lua.LValue{
		"Host": lua_NS_Host_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToNS)))

	setter := map[string]func(L *lua.LState, obj *net.NS, idx int) int{
		"Host": lua_NS_Host_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToNS)))

	// 注册构造方法
	creatorFunc := func() *net.NS { return new(net.NS) }
	convertFunc := NSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("NS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.NS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("NS", tb)
}

// ============================================================
//
// # OpError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.OpError
// Lua 类型: OpError
// Metatable 名称: net.OpError
// LuaValueToOpError 将 Lua 值转换为 Go *net.OpError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.OpError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToOpError(L *lua.LState, lv lua.LValue) *net.OpError {
	return converter.LuaValueToGoGeneric[*net.OpError](L, lv)
}

// OpErrorToLuaValue 将 Go *net.OpError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OpErrorToLuaValue(L *lua.LState, obj *net.OpError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_OpError_Addr_getter 获取 OpError.Addr 字段值
// Lua 用法: local value = obj.Addr
func lua_OpError_Addr_getter(L *lua.LState, obj *net.OpError) lua.LValue {
	var Addr = AddrToLuaValue(L, obj.Addr)
	return Addr
}

// lua_OpError_Addr_setter 设置 OpError.Addr 字段值
// Lua 用法: obj.Addr = value
func lua_OpError_Addr_setter(L *lua.LState, obj *net.OpError, index int) int {
	var Addr net.Addr
	if value := LuaValueToAddr(L, L.Get(index)); value != nil {
		Addr = value
	}
	obj.Addr = Addr
	return 0
}

// lua_OpError_Err_getter 获取 OpError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_OpError_Err_getter(L *lua.LState, obj *net.OpError) lua.LValue {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	return Err
}

// lua_OpError_Err_setter 设置 OpError.Err 字段值
// Lua 用法: obj.Err = value
func lua_OpError_Err_setter(L *lua.LState, obj *net.OpError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

// lua_OpError_Net_getter 获取 OpError.Net 字段值
// Lua 用法: local value = obj.Net
func lua_OpError_Net_getter(L *lua.LState, obj *net.OpError) lua.LValue {
	var Net = lua.LString(obj.Net)
	return Net
}

// lua_OpError_Net_setter 设置 OpError.Net 字段值
// Lua 用法: obj.Net = value
func lua_OpError_Net_setter(L *lua.LState, obj *net.OpError, index int) int {
	var Net = (string)(lua.LVAsString(L.Get(index)))
	obj.Net = Net
	return 0
}

// lua_OpError_Op_getter 获取 OpError.Op 字段值
// Lua 用法: local value = obj.Op
func lua_OpError_Op_getter(L *lua.LState, obj *net.OpError) lua.LValue {
	var Op = lua.LString(obj.Op)
	return Op
}

// lua_OpError_Op_setter 设置 OpError.Op 字段值
// Lua 用法: obj.Op = value
func lua_OpError_Op_setter(L *lua.LState, obj *net.OpError, index int) int {
	var Op = (string)(lua.LVAsString(L.Get(index)))
	obj.Op = Op
	return 0
}

// lua_OpError_Source_getter 获取 OpError.Source 字段值
// Lua 用法: local value = obj.Source
func lua_OpError_Source_getter(L *lua.LState, obj *net.OpError) lua.LValue {
	var Source = AddrToLuaValue(L, obj.Source)
	return Source
}

// lua_OpError_Source_setter 设置 OpError.Source 字段值
// Lua 用法: obj.Source = value
func lua_OpError_Source_setter(L *lua.LState, obj *net.OpError, index int) int {
	var Source net.Addr
	if value := LuaValueToAddr(L, L.Get(index)); value != nil {
		Source = value
	}
	obj.Source = Source
	return 0
}

func lua_OpError_Error(L *lua.LState) int {
	if obj := LuaValueToOpError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_OpError_Temporary(L *lua.LState) int {
	if obj := LuaValueToOpError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_OpError_Timeout(L *lua.LState) int {
	if obj := LuaValueToOpError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

func lua_OpError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToOpError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerOpError 注册 OpError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOpError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.OpError](L)
	L.SetField(mt, "__metatable", lua.LString("net.OpError"))
	getter := map[string]func(L *lua.LState, obj *net.OpError) lua.LValue{
		"Addr":      lua_OpError_Addr_getter,
		"Err":       lua_OpError_Err_getter,
		"Net":       lua_OpError_Net_getter,
		"Op":        lua_OpError_Op_getter,
		"Source":    lua_OpError_Source_getter,
		"Error":     func(L *lua.LState, obj *net.OpError) lua.LValue { return L.NewFunction(lua_OpError_Error) },
		"Temporary": func(L *lua.LState, obj *net.OpError) lua.LValue { return L.NewFunction(lua_OpError_Temporary) },
		"Timeout":   func(L *lua.LState, obj *net.OpError) lua.LValue { return L.NewFunction(lua_OpError_Timeout) },
		"Unwrap":    func(L *lua.LState, obj *net.OpError) lua.LValue { return L.NewFunction(lua_OpError_Unwrap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToOpError)))

	setter := map[string]func(L *lua.LState, obj *net.OpError, idx int) int{
		"Addr":   lua_OpError_Addr_setter,
		"Err":    lua_OpError_Err_setter,
		"Net":    lua_OpError_Net_setter,
		"Op":     lua_OpError_Op_setter,
		"Source": lua_OpError_Source_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToOpError)))

	// 注册构造方法
	creatorFunc := func() *net.OpError { return new(net.OpError) }
	convertFunc := OpErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("OpError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.OpError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("OpError", tb)
}

// ============================================================
//
// # PacketConn - Lua 类型绑定
//
// ============================================================

// Go 类型: net.PacketConn
// Lua 类型: PacketConn
// Metatable 名称: net.PacketConn
// LuaValueToPacketConn 将 Lua 值转换为 Go net.PacketConn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - net.PacketConn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPacketConn(L *lua.LState, lv lua.LValue) net.PacketConn {
	return converter.LuaValueToGoGeneric[net.PacketConn](L, lv)
}

// PacketConnToLuaValue 将 Go net.PacketConn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PacketConnToLuaValue(L *lua.LState, obj net.PacketConn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_PacketConn_Close(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_PacketConn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_PacketConn_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = AddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_PacketConn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_PacketConn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {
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

func lua_PacketConn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {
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

func lua_PacketConn_WriteTo(L *lua.LState) int {
	if obj := LuaValueToPacketConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 net.Addr
		if value := LuaValueToAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteTo(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerPacketConn 注册 PacketConn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPacketConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[net.PacketConn](L)
	L.SetField(mt, "__metatable", lua.LString("net.PacketConn"))
	getter := map[string]func(L *lua.LState, obj net.PacketConn) lua.LValue{
		"Close":       func(L *lua.LState, obj net.PacketConn) lua.LValue { return L.NewFunction(lua_PacketConn_Close) },
		"LocalAddr":   func(L *lua.LState, obj net.PacketConn) lua.LValue { return L.NewFunction(lua_PacketConn_LocalAddr) },
		"ReadFrom":    func(L *lua.LState, obj net.PacketConn) lua.LValue { return L.NewFunction(lua_PacketConn_ReadFrom) },
		"SetDeadline": func(L *lua.LState, obj net.PacketConn) lua.LValue { return L.NewFunction(lua_PacketConn_SetDeadline) },
		"SetReadDeadline": func(L *lua.LState, obj net.PacketConn) lua.LValue {
			return L.NewFunction(lua_PacketConn_SetReadDeadline)
		},
		"SetWriteDeadline": func(L *lua.LState, obj net.PacketConn) lua.LValue {
			return L.NewFunction(lua_PacketConn_SetWriteDeadline)
		},
		"WriteTo": func(L *lua.LState, obj net.PacketConn) lua.LValue { return L.NewFunction(lua_PacketConn_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPacketConn)))

	setter := map[string]func(L *lua.LState, obj net.PacketConn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPacketConn)))

	// 注册构造方法
	creatorFunc := func() net.PacketConn { return nil }
	convertFunc := PacketConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("PacketConn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[net.PacketConn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("PacketConn", tb)
}

// ============================================================
//
// # ParseError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.ParseError
// Lua 类型: ParseError
// Metatable 名称: net.ParseError
// LuaValueToParseError 将 Lua 值转换为 Go *net.ParseError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.ParseError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToParseError(L *lua.LState, lv lua.LValue) *net.ParseError {
	return converter.LuaValueToGoGeneric[*net.ParseError](L, lv)
}

// ParseErrorToLuaValue 将 Go *net.ParseError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ParseErrorToLuaValue(L *lua.LState, obj *net.ParseError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ParseError_Text_getter 获取 ParseError.Text 字段值
// Lua 用法: local value = obj.Text
func lua_ParseError_Text_getter(L *lua.LState, obj *net.ParseError) lua.LValue {
	var Text = lua.LString(obj.Text)
	return Text
}

// lua_ParseError_Text_setter 设置 ParseError.Text 字段值
// Lua 用法: obj.Text = value
func lua_ParseError_Text_setter(L *lua.LState, obj *net.ParseError, index int) int {
	var Text = (string)(lua.LVAsString(L.Get(index)))
	obj.Text = Text
	return 0
}

// lua_ParseError_Type_getter 获取 ParseError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_ParseError_Type_getter(L *lua.LState, obj *net.ParseError) lua.LValue {
	var Type = lua.LString(obj.Type)
	return Type
}

// lua_ParseError_Type_setter 设置 ParseError.Type 字段值
// Lua 用法: obj.Type = value
func lua_ParseError_Type_setter(L *lua.LState, obj *net.ParseError, index int) int {
	var Type = (string)(lua.LVAsString(L.Get(index)))
	obj.Type = Type
	return 0
}

func lua_ParseError_Error(L *lua.LState) int {
	if obj := LuaValueToParseError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_ParseError_Temporary(L *lua.LState) int {
	if obj := LuaValueToParseError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_ParseError_Timeout(L *lua.LState) int {
	if obj := LuaValueToParseError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

// registerParseError 注册 ParseError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerParseError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.ParseError](L)
	L.SetField(mt, "__metatable", lua.LString("net.ParseError"))
	getter := map[string]func(L *lua.LState, obj *net.ParseError) lua.LValue{
		"Text":      lua_ParseError_Text_getter,
		"Type":      lua_ParseError_Type_getter,
		"Error":     func(L *lua.LState, obj *net.ParseError) lua.LValue { return L.NewFunction(lua_ParseError_Error) },
		"Temporary": func(L *lua.LState, obj *net.ParseError) lua.LValue { return L.NewFunction(lua_ParseError_Temporary) },
		"Timeout":   func(L *lua.LState, obj *net.ParseError) lua.LValue { return L.NewFunction(lua_ParseError_Timeout) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToParseError)))

	setter := map[string]func(L *lua.LState, obj *net.ParseError, idx int) int{
		"Text": lua_ParseError_Text_setter,
		"Type": lua_ParseError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToParseError)))

	// 注册构造方法
	creatorFunc := func() *net.ParseError { return new(net.ParseError) }
	convertFunc := ParseErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ParseError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.ParseError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ParseError", tb)
}

// ============================================================
//
// # Resolver - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.Resolver
// Lua 类型: Resolver
// Metatable 名称: net.Resolver
// LuaValueToResolver 将 Lua 值转换为 Go *net.Resolver 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.Resolver: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToResolver(L *lua.LState, lv lua.LValue) *net.Resolver {
	return converter.LuaValueToGoGeneric[*net.Resolver](L, lv)
}

// ResolverToLuaValue 将 Go *net.Resolver 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResolverToLuaValue(L *lua.LState, obj *net.Resolver) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Resolver_Dial_getter 获取 Resolver.Dial 字段值
// Lua 用法: local value = obj.Dial
func lua_Resolver_Dial_getter(L *lua.LState, obj *net.Resolver) lua.LValue {
	var Dial = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(1))
		var arg2 = (string)(lua.LVAsString(L.Get(2)))
		var arg3 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.Dial(arg1, arg2, arg3)

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	})
	return Dial
}

// lua_Resolver_Dial_setter 设置 Resolver.Dial 字段值
// Lua 用法: obj.Dial = value
func lua_Resolver_Dial_setter(L *lua.LState, obj *net.Resolver, index int) int {
	var Dial func(context.Context, string, string) (net.Conn, error)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Dial = func(a1 context.Context, a2 string, a3 string) (net.Conn, error) {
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
			var r1 net.Conn
			if value := LuaValueToConn(L, L.Get(-2)); value != nil {
				r1 = value
			}
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}
	obj.Dial = Dial
	return 0
}

// lua_Resolver_PreferGo_getter 获取 Resolver.PreferGo 字段值
// Lua 用法: local value = obj.PreferGo
func lua_Resolver_PreferGo_getter(L *lua.LState, obj *net.Resolver) lua.LValue {
	var PreferGo = lua.LBool(obj.PreferGo)
	return PreferGo
}

// lua_Resolver_PreferGo_setter 设置 Resolver.PreferGo 字段值
// Lua 用法: obj.PreferGo = value
func lua_Resolver_PreferGo_setter(L *lua.LState, obj *net.Resolver, index int) int {
	var PreferGo = (bool)(lua.LVAsBool(L.Get(index)))
	obj.PreferGo = PreferGo
	return 0
}

// lua_Resolver_StrictErrors_getter 获取 Resolver.StrictErrors 字段值
// Lua 用法: local value = obj.StrictErrors
func lua_Resolver_StrictErrors_getter(L *lua.LState, obj *net.Resolver) lua.LValue {
	var StrictErrors = lua.LBool(obj.StrictErrors)
	return StrictErrors
}

// lua_Resolver_StrictErrors_setter 设置 Resolver.StrictErrors 字段值
// Lua 用法: obj.StrictErrors = value
func lua_Resolver_StrictErrors_setter(L *lua.LState, obj *net.Resolver, index int) int {
	var StrictErrors = (bool)(lua.LVAsBool(L.Get(index)))
	obj.StrictErrors = StrictErrors
	return 0
}

func lua_Resolver_LookupAddr(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupAddr(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupAddr'")
	return 0
}

func lua_Resolver_LookupCNAME(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupCNAME(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupCNAME'")
	return 0
}

func lua_Resolver_LookupHost(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupHost(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupHost'")
	return 0
}

func lua_Resolver_LookupIP(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.LookupIP(arg1, arg2, arg3)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = L.NewTable()
				if len(gv) > 0 {
					for _, gv := range gv {
						var lresult1_item_item = converter.GoGenericToLuaValue(L, gv)
						lresult1_item.Append(lresult1_item_item)
					}
				}
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupIP'")
	return 0
}

func lua_Resolver_LookupIPAddr(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupIPAddr(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = IPAddrToLuaValue(L, &gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupIPAddr'")
	return 0
}

func lua_Resolver_LookupMX(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupMX(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = MXToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupMX'")
	return 0
}

func lua_Resolver_LookupNS(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupNS(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = NSToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupNS'")
	return 0
}

func lua_Resolver_LookupNetIP(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.LookupNetIP(arg1, arg2, arg3)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, &gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupNetIP'")
	return 0
}

func lua_Resolver_LookupPort(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1, result2 := obj.LookupPort(arg1, arg2, arg3)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupPort'")
	return 0
}

func lua_Resolver_LookupSRV(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		result1, result2, result3 := obj.LookupSRV(arg1, arg2, arg3, arg4)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = L.NewTable()
		if len(result2) > 0 {
			for _, gv := range result2 {
				var lresult2_item = SRVToLuaValue(L, gv)
				lresult2.Append(lresult2_item)
			}
		}
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'LookupSRV'")
	return 0
}

func lua_Resolver_LookupTXT(L *lua.LState) int {
	if obj := LuaValueToResolver(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.LookupTXT(arg1, arg2)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = lua.LString(gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LookupTXT'")
	return 0
}

// registerResolver 注册 Resolver 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResolver(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.Resolver](L)
	L.SetField(mt, "__metatable", lua.LString("net.Resolver"))
	getter := map[string]func(L *lua.LState, obj *net.Resolver) lua.LValue{
		"Dial":         lua_Resolver_Dial_getter,
		"PreferGo":     lua_Resolver_PreferGo_getter,
		"StrictErrors": lua_Resolver_StrictErrors_getter,
		"LookupAddr":   func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupAddr) },
		"LookupCNAME":  func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupCNAME) },
		"LookupHost":   func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupHost) },
		"LookupIP":     func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupIP) },
		"LookupIPAddr": func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupIPAddr) },
		"LookupMX":     func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupMX) },
		"LookupNS":     func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupNS) },
		"LookupNetIP":  func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupNetIP) },
		"LookupPort":   func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupPort) },
		"LookupSRV":    func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupSRV) },
		"LookupTXT":    func(L *lua.LState, obj *net.Resolver) lua.LValue { return L.NewFunction(lua_Resolver_LookupTXT) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToResolver)))

	setter := map[string]func(L *lua.LState, obj *net.Resolver, idx int) int{
		"Dial":         lua_Resolver_Dial_setter,
		"PreferGo":     lua_Resolver_PreferGo_setter,
		"StrictErrors": lua_Resolver_StrictErrors_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToResolver)))

	// 注册构造方法
	creatorFunc := func() *net.Resolver { return new(net.Resolver) }
	convertFunc := ResolverToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Resolver"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.Resolver](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Resolver", tb)
}

// ============================================================
//
// # SRV - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.SRV
// Lua 类型: SRV
// Metatable 名称: net.SRV
// LuaValueToSRV 将 Lua 值转换为 Go *net.SRV 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.SRV: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSRV(L *lua.LState, lv lua.LValue) *net.SRV {
	return converter.LuaValueToGoGeneric[*net.SRV](L, lv)
}

// SRVToLuaValue 将 Go *net.SRV 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SRVToLuaValue(L *lua.LState, obj *net.SRV) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_SRV_Port_getter 获取 SRV.Port 字段值
// Lua 用法: local value = obj.Port
func lua_SRV_Port_getter(L *lua.LState, obj *net.SRV) lua.LValue {
	var Port = lua.LNumber(obj.Port)
	return Port
}

// lua_SRV_Port_setter 设置 SRV.Port 字段值
// Lua 用法: obj.Port = value
func lua_SRV_Port_setter(L *lua.LState, obj *net.SRV, index int) int {
	var Port = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Port = Port
	return 0
}

// lua_SRV_Priority_getter 获取 SRV.Priority 字段值
// Lua 用法: local value = obj.Priority
func lua_SRV_Priority_getter(L *lua.LState, obj *net.SRV) lua.LValue {
	var Priority = lua.LNumber(obj.Priority)
	return Priority
}

// lua_SRV_Priority_setter 设置 SRV.Priority 字段值
// Lua 用法: obj.Priority = value
func lua_SRV_Priority_setter(L *lua.LState, obj *net.SRV, index int) int {
	var Priority = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Priority = Priority
	return 0
}

// lua_SRV_Target_getter 获取 SRV.Target 字段值
// Lua 用法: local value = obj.Target
func lua_SRV_Target_getter(L *lua.LState, obj *net.SRV) lua.LValue {
	var Target = lua.LString(obj.Target)
	return Target
}

// lua_SRV_Target_setter 设置 SRV.Target 字段值
// Lua 用法: obj.Target = value
func lua_SRV_Target_setter(L *lua.LState, obj *net.SRV, index int) int {
	var Target = (string)(lua.LVAsString(L.Get(index)))
	obj.Target = Target
	return 0
}

// lua_SRV_Weight_getter 获取 SRV.Weight 字段值
// Lua 用法: local value = obj.Weight
func lua_SRV_Weight_getter(L *lua.LState, obj *net.SRV) lua.LValue {
	var Weight = lua.LNumber(obj.Weight)
	return Weight
}

// lua_SRV_Weight_setter 设置 SRV.Weight 字段值
// Lua 用法: obj.Weight = value
func lua_SRV_Weight_setter(L *lua.LState, obj *net.SRV, index int) int {
	var Weight = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Weight = Weight
	return 0
}

// registerSRV 注册 SRV 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSRV(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.SRV](L)
	L.SetField(mt, "__metatable", lua.LString("net.SRV"))
	getter := map[string]func(L *lua.LState, obj *net.SRV) lua.LValue{
		"Port":     lua_SRV_Port_getter,
		"Priority": lua_SRV_Priority_getter,
		"Target":   lua_SRV_Target_getter,
		"Weight":   lua_SRV_Weight_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSRV)))

	setter := map[string]func(L *lua.LState, obj *net.SRV, idx int) int{
		"Port":     lua_SRV_Port_setter,
		"Priority": lua_SRV_Priority_setter,
		"Target":   lua_SRV_Target_setter,
		"Weight":   lua_SRV_Weight_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSRV)))

	// 注册构造方法
	creatorFunc := func() *net.SRV { return new(net.SRV) }
	convertFunc := SRVToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SRV"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.SRV](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SRV", tb)
}

// ============================================================
//
// # TCPAddr - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.TCPAddr
// Lua 类型: TCPAddr
// Metatable 名称: net.TCPAddr
// LuaValueToTCPAddr 将 Lua 值转换为 Go *net.TCPAddr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.TCPAddr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTCPAddr(L *lua.LState, lv lua.LValue) *net.TCPAddr {
	return converter.LuaValueToGoGeneric[*net.TCPAddr](L, lv)
}

// TCPAddrToLuaValue 将 Go *net.TCPAddr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TCPAddrToLuaValue(L *lua.LState, obj *net.TCPAddr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_TCPAddr_IP_getter 获取 TCPAddr.IP 字段值
// Lua 用法: local value = obj.IP
func lua_TCPAddr_IP_getter(L *lua.LState, obj *net.TCPAddr) lua.LValue {
	var IP = L.NewTable()
	if len(obj.IP) > 0 {
		for _, gv := range obj.IP {
			var IP_item = converter.GoGenericToLuaValue(L, gv)
			IP.Append(IP_item)
		}
	}
	return IP
}

// lua_TCPAddr_IP_setter 设置 TCPAddr.IP 字段值
// Lua 用法: obj.IP = value
func lua_TCPAddr_IP_setter(L *lua.LState, obj *net.TCPAddr, index int) int {
	var IP = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IP = append(IP, gv)
		}
	}
	obj.IP = IP
	return 0
}

// lua_TCPAddr_Port_getter 获取 TCPAddr.Port 字段值
// Lua 用法: local value = obj.Port
func lua_TCPAddr_Port_getter(L *lua.LState, obj *net.TCPAddr) lua.LValue {
	var Port = lua.LNumber(obj.Port)
	return Port
}

// lua_TCPAddr_Port_setter 设置 TCPAddr.Port 字段值
// Lua 用法: obj.Port = value
func lua_TCPAddr_Port_setter(L *lua.LState, obj *net.TCPAddr, index int) int {
	var Port = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Port = Port
	return 0
}

// lua_TCPAddr_Zone_getter 获取 TCPAddr.Zone 字段值
// Lua 用法: local value = obj.Zone
func lua_TCPAddr_Zone_getter(L *lua.LState, obj *net.TCPAddr) lua.LValue {
	var Zone = lua.LString(obj.Zone)
	return Zone
}

// lua_TCPAddr_Zone_setter 设置 TCPAddr.Zone 字段值
// Lua 用法: obj.Zone = value
func lua_TCPAddr_Zone_setter(L *lua.LState, obj *net.TCPAddr, index int) int {
	var Zone = (string)(lua.LVAsString(L.Get(index)))
	obj.Zone = Zone
	return 0
}

func lua_TCPAddr_AddrPort(L *lua.LState) int {
	if obj := LuaValueToTCPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.AddrPort()

		var lresult1 = converter.GoGenericToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AddrPort'")
	return 0
}

func lua_TCPAddr_Network(L *lua.LState) int {
	if obj := LuaValueToTCPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_TCPAddr_String(L *lua.LState) int {
	if obj := LuaValueToTCPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerTCPAddr 注册 TCPAddr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTCPAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.TCPAddr](L)
	L.SetField(mt, "__metatable", lua.LString("net.TCPAddr"))
	getter := map[string]func(L *lua.LState, obj *net.TCPAddr) lua.LValue{
		"IP":       lua_TCPAddr_IP_getter,
		"Port":     lua_TCPAddr_Port_getter,
		"Zone":     lua_TCPAddr_Zone_getter,
		"AddrPort": func(L *lua.LState, obj *net.TCPAddr) lua.LValue { return L.NewFunction(lua_TCPAddr_AddrPort) },
		"Network":  func(L *lua.LState, obj *net.TCPAddr) lua.LValue { return L.NewFunction(lua_TCPAddr_Network) },
		"String":   func(L *lua.LState, obj *net.TCPAddr) lua.LValue { return L.NewFunction(lua_TCPAddr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTCPAddr)))

	setter := map[string]func(L *lua.LState, obj *net.TCPAddr, idx int) int{
		"IP":   lua_TCPAddr_IP_setter,
		"Port": lua_TCPAddr_Port_setter,
		"Zone": lua_TCPAddr_Zone_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTCPAddr)))

	// 注册构造方法
	creatorFunc := func() *net.TCPAddr { return new(net.TCPAddr) }
	convertFunc := TCPAddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TCPAddr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.TCPAddr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TCPAddr", tb)
}

// ============================================================
//
// # TCPConn - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.TCPConn
// Lua 类型: TCPConn
// Metatable 名称: net.TCPConn
// LuaValueToTCPConn 将 Lua 值转换为 Go *net.TCPConn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.TCPConn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTCPConn(L *lua.LState, lv lua.LValue) *net.TCPConn {
	return converter.LuaValueToGoGeneric[*net.TCPConn](L, lv)
}

// TCPConnToLuaValue 将 Go *net.TCPConn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TCPConnToLuaValue(L *lua.LState, obj *net.TCPConn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TCPConn_Close(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_TCPConn_CloseRead(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1 := obj.CloseRead()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseRead'")
	return 0
}

func lua_TCPConn_CloseWrite(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1 := obj.CloseWrite()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseWrite'")
	return 0
}

func lua_TCPConn_File(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_TCPConn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_TCPConn_MultipathTCP(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MultipathTCP()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MultipathTCP'")
	return 0
}

func lua_TCPConn_Read(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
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

func lua_TCPConn_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(2))

		result1, result2 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_TCPConn_RemoteAddr(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1 := obj.RemoteAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoteAddr'")
	return 0
}

func lua_TCPConn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_TCPConn_SetKeepAlive(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		result1 := obj.SetKeepAlive(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetKeepAlive'")
	return 0
}

func lua_TCPConn_SetKeepAliveConfig(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 net.KeepAliveConfig
		if value := LuaValueToKeepAliveConfig(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetKeepAliveConfig(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetKeepAliveConfig'")
	return 0
}

func lua_TCPConn_SetKeepAlivePeriod(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetKeepAlivePeriod(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetKeepAlivePeriod'")
	return 0
}

func lua_TCPConn_SetLinger(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetLinger(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetLinger'")
	return 0
}

func lua_TCPConn_SetNoDelay(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		result1 := obj.SetNoDelay(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetNoDelay'")
	return 0
}

func lua_TCPConn_SetReadBuffer(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetReadBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadBuffer'")
	return 0
}

func lua_TCPConn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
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

func lua_TCPConn_SetWriteBuffer(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetWriteBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteBuffer'")
	return 0
}

func lua_TCPConn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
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

func lua_TCPConn_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

func lua_TCPConn_Write(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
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

func lua_TCPConn_WriteTo(L *lua.LState) int {
	if obj := LuaValueToTCPConn(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))

		result1, result2 := obj.WriteTo(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

// registerTCPConn 注册 TCPConn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTCPConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.TCPConn](L)
	L.SetField(mt, "__metatable", lua.LString("net.TCPConn"))
	getter := map[string]func(L *lua.LState, obj *net.TCPConn) lua.LValue{
		"Close":              func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_Close) },
		"CloseRead":          func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_CloseRead) },
		"CloseWrite":         func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_CloseWrite) },
		"File":               func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_File) },
		"LocalAddr":          func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_LocalAddr) },
		"MultipathTCP":       func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_MultipathTCP) },
		"Read":               func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_Read) },
		"ReadFrom":           func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_ReadFrom) },
		"RemoteAddr":         func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_RemoteAddr) },
		"SetDeadline":        func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetDeadline) },
		"SetKeepAlive":       func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetKeepAlive) },
		"SetKeepAliveConfig": func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetKeepAliveConfig) },
		"SetKeepAlivePeriod": func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetKeepAlivePeriod) },
		"SetLinger":          func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetLinger) },
		"SetNoDelay":         func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetNoDelay) },
		"SetReadBuffer":      func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetReadBuffer) },
		"SetReadDeadline":    func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetReadDeadline) },
		"SetWriteBuffer":     func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetWriteBuffer) },
		"SetWriteDeadline":   func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SetWriteDeadline) },
		"SyscallConn":        func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_SyscallConn) },
		"Write":              func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_Write) },
		"WriteTo":            func(L *lua.LState, obj *net.TCPConn) lua.LValue { return L.NewFunction(lua_TCPConn_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTCPConn)))

	setter := map[string]func(L *lua.LState, obj *net.TCPConn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTCPConn)))

	// 注册构造方法
	creatorFunc := func() *net.TCPConn { return new(net.TCPConn) }
	convertFunc := TCPConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TCPConn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.TCPConn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TCPConn", tb)
}

// ============================================================
//
// # TCPListener - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.TCPListener
// Lua 类型: TCPListener
// Metatable 名称: net.TCPListener
// LuaValueToTCPListener 将 Lua 值转换为 Go *net.TCPListener 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.TCPListener: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTCPListener(L *lua.LState, lv lua.LValue) *net.TCPListener {
	return converter.LuaValueToGoGeneric[*net.TCPListener](L, lv)
}

// TCPListenerToLuaValue 将 Go *net.TCPListener 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TCPListenerToLuaValue(L *lua.LState, obj *net.TCPListener) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_TCPListener_Accept(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Accept()

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Accept'")
	return 0
}

func lua_TCPListener_AcceptTCP(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.AcceptTCP()

		var lresult1 = TCPConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AcceptTCP'")
	return 0
}

func lua_TCPListener_Addr(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_TCPListener_Close(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_TCPListener_File(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_TCPListener_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_TCPListener_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToTCPListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

// registerTCPListener 注册 TCPListener 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTCPListener(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.TCPListener](L)
	L.SetField(mt, "__metatable", lua.LString("net.TCPListener"))
	getter := map[string]func(L *lua.LState, obj *net.TCPListener) lua.LValue{
		"Accept":    func(L *lua.LState, obj *net.TCPListener) lua.LValue { return L.NewFunction(lua_TCPListener_Accept) },
		"AcceptTCP": func(L *lua.LState, obj *net.TCPListener) lua.LValue { return L.NewFunction(lua_TCPListener_AcceptTCP) },
		"Addr":      func(L *lua.LState, obj *net.TCPListener) lua.LValue { return L.NewFunction(lua_TCPListener_Addr) },
		"Close":     func(L *lua.LState, obj *net.TCPListener) lua.LValue { return L.NewFunction(lua_TCPListener_Close) },
		"File":      func(L *lua.LState, obj *net.TCPListener) lua.LValue { return L.NewFunction(lua_TCPListener_File) },
		"SetDeadline": func(L *lua.LState, obj *net.TCPListener) lua.LValue {
			return L.NewFunction(lua_TCPListener_SetDeadline)
		},
		"SyscallConn": func(L *lua.LState, obj *net.TCPListener) lua.LValue {
			return L.NewFunction(lua_TCPListener_SyscallConn)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTCPListener)))

	setter := map[string]func(L *lua.LState, obj *net.TCPListener, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTCPListener)))

	// 注册构造方法
	creatorFunc := func() *net.TCPListener { return new(net.TCPListener) }
	convertFunc := TCPListenerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("TCPListener"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.TCPListener](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("TCPListener", tb)
}

// ============================================================
//
// # UDPAddr - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UDPAddr
// Lua 类型: UDPAddr
// Metatable 名称: net.UDPAddr
// LuaValueToUDPAddr 将 Lua 值转换为 Go *net.UDPAddr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UDPAddr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUDPAddr(L *lua.LState, lv lua.LValue) *net.UDPAddr {
	return converter.LuaValueToGoGeneric[*net.UDPAddr](L, lv)
}

// UDPAddrToLuaValue 将 Go *net.UDPAddr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UDPAddrToLuaValue(L *lua.LState, obj *net.UDPAddr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UDPAddr_IP_getter 获取 UDPAddr.IP 字段值
// Lua 用法: local value = obj.IP
func lua_UDPAddr_IP_getter(L *lua.LState, obj *net.UDPAddr) lua.LValue {
	var IP = L.NewTable()
	if len(obj.IP) > 0 {
		for _, gv := range obj.IP {
			var IP_item = converter.GoGenericToLuaValue(L, gv)
			IP.Append(IP_item)
		}
	}
	return IP
}

// lua_UDPAddr_IP_setter 设置 UDPAddr.IP 字段值
// Lua 用法: obj.IP = value
func lua_UDPAddr_IP_setter(L *lua.LState, obj *net.UDPAddr, index int) int {
	var IP = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IP = append(IP, gv)
		}
	}
	obj.IP = IP
	return 0
}

// lua_UDPAddr_Port_getter 获取 UDPAddr.Port 字段值
// Lua 用法: local value = obj.Port
func lua_UDPAddr_Port_getter(L *lua.LState, obj *net.UDPAddr) lua.LValue {
	var Port = lua.LNumber(obj.Port)
	return Port
}

// lua_UDPAddr_Port_setter 设置 UDPAddr.Port 字段值
// Lua 用法: obj.Port = value
func lua_UDPAddr_Port_setter(L *lua.LState, obj *net.UDPAddr, index int) int {
	var Port = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Port = Port
	return 0
}

// lua_UDPAddr_Zone_getter 获取 UDPAddr.Zone 字段值
// Lua 用法: local value = obj.Zone
func lua_UDPAddr_Zone_getter(L *lua.LState, obj *net.UDPAddr) lua.LValue {
	var Zone = lua.LString(obj.Zone)
	return Zone
}

// lua_UDPAddr_Zone_setter 设置 UDPAddr.Zone 字段值
// Lua 用法: obj.Zone = value
func lua_UDPAddr_Zone_setter(L *lua.LState, obj *net.UDPAddr, index int) int {
	var Zone = (string)(lua.LVAsString(L.Get(index)))
	obj.Zone = Zone
	return 0
}

func lua_UDPAddr_AddrPort(L *lua.LState) int {
	if obj := LuaValueToUDPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.AddrPort()

		var lresult1 = converter.GoGenericToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AddrPort'")
	return 0
}

func lua_UDPAddr_Network(L *lua.LState) int {
	if obj := LuaValueToUDPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_UDPAddr_String(L *lua.LState) int {
	if obj := LuaValueToUDPAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerUDPAddr 注册 UDPAddr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUDPAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UDPAddr](L)
	L.SetField(mt, "__metatable", lua.LString("net.UDPAddr"))
	getter := map[string]func(L *lua.LState, obj *net.UDPAddr) lua.LValue{
		"IP":       lua_UDPAddr_IP_getter,
		"Port":     lua_UDPAddr_Port_getter,
		"Zone":     lua_UDPAddr_Zone_getter,
		"AddrPort": func(L *lua.LState, obj *net.UDPAddr) lua.LValue { return L.NewFunction(lua_UDPAddr_AddrPort) },
		"Network":  func(L *lua.LState, obj *net.UDPAddr) lua.LValue { return L.NewFunction(lua_UDPAddr_Network) },
		"String":   func(L *lua.LState, obj *net.UDPAddr) lua.LValue { return L.NewFunction(lua_UDPAddr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUDPAddr)))

	setter := map[string]func(L *lua.LState, obj *net.UDPAddr, idx int) int{
		"IP":   lua_UDPAddr_IP_setter,
		"Port": lua_UDPAddr_Port_setter,
		"Zone": lua_UDPAddr_Zone_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUDPAddr)))

	// 注册构造方法
	creatorFunc := func() *net.UDPAddr { return new(net.UDPAddr) }
	convertFunc := UDPAddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UDPAddr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UDPAddr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UDPAddr", tb)
}

// ============================================================
//
// # UDPConn - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UDPConn
// Lua 类型: UDPConn
// Metatable 名称: net.UDPConn
// LuaValueToUDPConn 将 Lua 值转换为 Go *net.UDPConn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UDPConn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUDPConn(L *lua.LState, lv lua.LValue) *net.UDPConn {
	return converter.LuaValueToGoGeneric[*net.UDPConn](L, lv)
}

// UDPConnToLuaValue 将 Go *net.UDPConn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UDPConnToLuaValue(L *lua.LState, obj *net.UDPConn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_UDPConn_Close(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_UDPConn_File(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_UDPConn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_UDPConn_Read(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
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

func lua_UDPConn_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = AddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_UDPConn_ReadFromUDP(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFromUDP(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = UDPAddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFromUDP'")
	return 0
}

func lua_UDPConn_ReadFromUDPAddrPort(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFromUDPAddrPort(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoGenericToLuaValue(L, &result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFromUDPAddrPort'")
	return 0
}

func lua_UDPConn_ReadMsgUDP(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1, result2, result3, result4, result5 := obj.ReadMsgUDP(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		var lresult4 = UDPAddrToLuaValue(L, result4)
		L.Push(lresult4)
		var lresult5 = converter.GoErrorToLuaValue(result5)
		L.Push(lresult5)
		return 5
	}
	L.ArgError(1, "does not 'ReadMsgUDP'")
	return 0
}

func lua_UDPConn_ReadMsgUDPAddrPort(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1, result2, result3, result4, result5 := obj.ReadMsgUDPAddrPort(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		var lresult4 = converter.GoGenericToLuaValue(L, &result4)
		L.Push(lresult4)
		var lresult5 = converter.GoErrorToLuaValue(result5)
		L.Push(lresult5)
		return 5
	}
	L.ArgError(1, "does not 'ReadMsgUDPAddrPort'")
	return 0
}

func lua_UDPConn_RemoteAddr(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {

		result1 := obj.RemoteAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoteAddr'")
	return 0
}

func lua_UDPConn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_UDPConn_SetReadBuffer(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetReadBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadBuffer'")
	return 0
}

func lua_UDPConn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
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

func lua_UDPConn_SetWriteBuffer(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetWriteBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteBuffer'")
	return 0
}

func lua_UDPConn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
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

func lua_UDPConn_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

func lua_UDPConn_Write(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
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

func lua_UDPConn_WriteMsgUDP(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))
		var arg3 *net.UDPAddr
		if value := LuaValueToUDPAddr(L, L.Get(4)); value != nil {
			arg3 = value
		}

		result1, result2, result3 := obj.WriteMsgUDP(arg1, arg2, arg3)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'WriteMsgUDP'")
	return 0
}

func lua_UDPConn_WriteMsgUDPAddrPort(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))
		var arg3 netip.AddrPort
		if value := converter.LuaValueToGoGeneric[*netip.AddrPort](L, L.Get(4)); value != nil {
			arg3 = *value
		}

		result1, result2, result3 := obj.WriteMsgUDPAddrPort(arg1, arg2, arg3)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'WriteMsgUDPAddrPort'")
	return 0
}

func lua_UDPConn_WriteTo(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 net.Addr
		if value := LuaValueToAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteTo(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

func lua_UDPConn_WriteToUDP(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 *net.UDPAddr
		if value := LuaValueToUDPAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteToUDP(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteToUDP'")
	return 0
}

func lua_UDPConn_WriteToUDPAddrPort(L *lua.LState) int {
	if obj := LuaValueToUDPConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 netip.AddrPort
		if value := converter.LuaValueToGoGeneric[*netip.AddrPort](L, L.Get(3)); value != nil {
			arg2 = *value
		}

		result1, result2 := obj.WriteToUDPAddrPort(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteToUDPAddrPort'")
	return 0
}

// registerUDPConn 注册 UDPConn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUDPConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UDPConn](L)
	L.SetField(mt, "__metatable", lua.LString("net.UDPConn"))
	getter := map[string]func(L *lua.LState, obj *net.UDPConn) lua.LValue{
		"Close":       func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_Close) },
		"File":        func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_File) },
		"LocalAddr":   func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_LocalAddr) },
		"Read":        func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_Read) },
		"ReadFrom":    func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_ReadFrom) },
		"ReadFromUDP": func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_ReadFromUDP) },
		"ReadFromUDPAddrPort": func(L *lua.LState, obj *net.UDPConn) lua.LValue {
			return L.NewFunction(lua_UDPConn_ReadFromUDPAddrPort)
		},
		"ReadMsgUDP":         func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_ReadMsgUDP) },
		"ReadMsgUDPAddrPort": func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_ReadMsgUDPAddrPort) },
		"RemoteAddr":         func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_RemoteAddr) },
		"SetDeadline":        func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SetDeadline) },
		"SetReadBuffer":      func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SetReadBuffer) },
		"SetReadDeadline":    func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SetReadDeadline) },
		"SetWriteBuffer":     func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SetWriteBuffer) },
		"SetWriteDeadline":   func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SetWriteDeadline) },
		"SyscallConn":        func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_SyscallConn) },
		"Write":              func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_Write) },
		"WriteMsgUDP":        func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_WriteMsgUDP) },
		"WriteMsgUDPAddrPort": func(L *lua.LState, obj *net.UDPConn) lua.LValue {
			return L.NewFunction(lua_UDPConn_WriteMsgUDPAddrPort)
		},
		"WriteTo":            func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_WriteTo) },
		"WriteToUDP":         func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_WriteToUDP) },
		"WriteToUDPAddrPort": func(L *lua.LState, obj *net.UDPConn) lua.LValue { return L.NewFunction(lua_UDPConn_WriteToUDPAddrPort) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUDPConn)))

	setter := map[string]func(L *lua.LState, obj *net.UDPConn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUDPConn)))

	// 注册构造方法
	creatorFunc := func() *net.UDPConn { return new(net.UDPConn) }
	convertFunc := UDPConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UDPConn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UDPConn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UDPConn", tb)
}

// ============================================================
//
// # UnixAddr - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UnixAddr
// Lua 类型: UnixAddr
// Metatable 名称: net.UnixAddr
// LuaValueToUnixAddr 将 Lua 值转换为 Go *net.UnixAddr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UnixAddr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnixAddr(L *lua.LState, lv lua.LValue) *net.UnixAddr {
	return converter.LuaValueToGoGeneric[*net.UnixAddr](L, lv)
}

// UnixAddrToLuaValue 将 Go *net.UnixAddr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnixAddrToLuaValue(L *lua.LState, obj *net.UnixAddr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_UnixAddr_Name_getter 获取 UnixAddr.Name 字段值
// Lua 用法: local value = obj.Name
func lua_UnixAddr_Name_getter(L *lua.LState, obj *net.UnixAddr) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_UnixAddr_Name_setter 设置 UnixAddr.Name 字段值
// Lua 用法: obj.Name = value
func lua_UnixAddr_Name_setter(L *lua.LState, obj *net.UnixAddr, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_UnixAddr_Net_getter 获取 UnixAddr.Net 字段值
// Lua 用法: local value = obj.Net
func lua_UnixAddr_Net_getter(L *lua.LState, obj *net.UnixAddr) lua.LValue {
	var Net = lua.LString(obj.Net)
	return Net
}

// lua_UnixAddr_Net_setter 设置 UnixAddr.Net 字段值
// Lua 用法: obj.Net = value
func lua_UnixAddr_Net_setter(L *lua.LState, obj *net.UnixAddr, index int) int {
	var Net = (string)(lua.LVAsString(L.Get(index)))
	obj.Net = Net
	return 0
}

func lua_UnixAddr_Network(L *lua.LState) int {
	if obj := LuaValueToUnixAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Network()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Network'")
	return 0
}

func lua_UnixAddr_String(L *lua.LState) int {
	if obj := LuaValueToUnixAddr(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerUnixAddr 注册 UnixAddr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnixAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UnixAddr](L)
	L.SetField(mt, "__metatable", lua.LString("net.UnixAddr"))
	getter := map[string]func(L *lua.LState, obj *net.UnixAddr) lua.LValue{
		"Name":    lua_UnixAddr_Name_getter,
		"Net":     lua_UnixAddr_Net_getter,
		"Network": func(L *lua.LState, obj *net.UnixAddr) lua.LValue { return L.NewFunction(lua_UnixAddr_Network) },
		"String":  func(L *lua.LState, obj *net.UnixAddr) lua.LValue { return L.NewFunction(lua_UnixAddr_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnixAddr)))

	setter := map[string]func(L *lua.LState, obj *net.UnixAddr, idx int) int{
		"Name": lua_UnixAddr_Name_setter,
		"Net":  lua_UnixAddr_Net_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnixAddr)))

	// 注册构造方法
	creatorFunc := func() *net.UnixAddr { return new(net.UnixAddr) }
	convertFunc := UnixAddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnixAddr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UnixAddr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnixAddr", tb)
}

// ============================================================
//
// # UnixConn - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UnixConn
// Lua 类型: UnixConn
// Metatable 名称: net.UnixConn
// LuaValueToUnixConn 将 Lua 值转换为 Go *net.UnixConn 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UnixConn: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnixConn(L *lua.LState, lv lua.LValue) *net.UnixConn {
	return converter.LuaValueToGoGeneric[*net.UnixConn](L, lv)
}

// UnixConnToLuaValue 将 Go *net.UnixConn 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnixConnToLuaValue(L *lua.LState, obj *net.UnixConn) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_UnixConn_Close(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_UnixConn_CloseRead(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1 := obj.CloseRead()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseRead'")
	return 0
}

func lua_UnixConn_CloseWrite(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1 := obj.CloseWrite()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CloseWrite'")
	return 0
}

func lua_UnixConn_File(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_UnixConn_LocalAddr(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1 := obj.LocalAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LocalAddr'")
	return 0
}

func lua_UnixConn_Read(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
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

func lua_UnixConn_ReadFrom(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFrom(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = AddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFrom'")
	return 0
}

func lua_UnixConn_ReadFromUnix(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2, result3 := obj.ReadFromUnix(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = UnixAddrToLuaValue(L, result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadFromUnix'")
	return 0
}

func lua_UnixConn_ReadMsgUnix(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))

		result1, result2, result3, result4, result5 := obj.ReadMsgUnix(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		var lresult4 = UnixAddrToLuaValue(L, result4)
		L.Push(lresult4)
		var lresult5 = converter.GoErrorToLuaValue(result5)
		L.Push(lresult5)
		return 5
	}
	L.ArgError(1, "does not 'ReadMsgUnix'")
	return 0
}

func lua_UnixConn_RemoteAddr(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1 := obj.RemoteAddr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoteAddr'")
	return 0
}

func lua_UnixConn_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_UnixConn_SetReadBuffer(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetReadBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetReadBuffer'")
	return 0
}

func lua_UnixConn_SetReadDeadline(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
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

func lua_UnixConn_SetWriteBuffer(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.SetWriteBuffer(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetWriteBuffer'")
	return 0
}

func lua_UnixConn_SetWriteDeadline(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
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

func lua_UnixConn_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

func lua_UnixConn_Write(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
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

func lua_UnixConn_WriteMsgUnix(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = ([]byte)(lua.LVAsString(L.Get(3)))
		var arg3 *net.UnixAddr
		if value := LuaValueToUnixAddr(L, L.Get(4)); value != nil {
			arg3 = value
		}

		result1, result2, result3 := obj.WriteMsgUnix(arg1, arg2, arg3)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'WriteMsgUnix'")
	return 0
}

func lua_UnixConn_WriteTo(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 net.Addr
		if value := LuaValueToAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteTo(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteTo'")
	return 0
}

func lua_UnixConn_WriteToUnix(L *lua.LState) int {
	if obj := LuaValueToUnixConn(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 *net.UnixAddr
		if value := LuaValueToUnixAddr(L, L.Get(3)); value != nil {
			arg2 = value
		}

		result1, result2 := obj.WriteToUnix(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteToUnix'")
	return 0
}

// registerUnixConn 注册 UnixConn 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnixConn(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UnixConn](L)
	L.SetField(mt, "__metatable", lua.LString("net.UnixConn"))
	getter := map[string]func(L *lua.LState, obj *net.UnixConn) lua.LValue{
		"Close":            func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_Close) },
		"CloseRead":        func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_CloseRead) },
		"CloseWrite":       func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_CloseWrite) },
		"File":             func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_File) },
		"LocalAddr":        func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_LocalAddr) },
		"Read":             func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_Read) },
		"ReadFrom":         func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_ReadFrom) },
		"ReadFromUnix":     func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_ReadFromUnix) },
		"ReadMsgUnix":      func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_ReadMsgUnix) },
		"RemoteAddr":       func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_RemoteAddr) },
		"SetDeadline":      func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SetDeadline) },
		"SetReadBuffer":    func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SetReadBuffer) },
		"SetReadDeadline":  func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SetReadDeadline) },
		"SetWriteBuffer":   func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SetWriteBuffer) },
		"SetWriteDeadline": func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SetWriteDeadline) },
		"SyscallConn":      func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_SyscallConn) },
		"Write":            func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_Write) },
		"WriteMsgUnix":     func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_WriteMsgUnix) },
		"WriteTo":          func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_WriteTo) },
		"WriteToUnix":      func(L *lua.LState, obj *net.UnixConn) lua.LValue { return L.NewFunction(lua_UnixConn_WriteToUnix) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnixConn)))

	setter := map[string]func(L *lua.LState, obj *net.UnixConn, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnixConn)))

	// 注册构造方法
	creatorFunc := func() *net.UnixConn { return new(net.UnixConn) }
	convertFunc := UnixConnToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnixConn"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UnixConn](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnixConn", tb)
}

// ============================================================
//
// # UnixListener - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UnixListener
// Lua 类型: UnixListener
// Metatable 名称: net.UnixListener
// LuaValueToUnixListener 将 Lua 值转换为 Go *net.UnixListener 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UnixListener: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnixListener(L *lua.LState, lv lua.LValue) *net.UnixListener {
	return converter.LuaValueToGoGeneric[*net.UnixListener](L, lv)
}

// UnixListenerToLuaValue 将 Go *net.UnixListener 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnixListenerToLuaValue(L *lua.LState, obj *net.UnixListener) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_UnixListener_Accept(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Accept()

		var lresult1 = ConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Accept'")
	return 0
}

func lua_UnixListener_AcceptUnix(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.AcceptUnix()

		var lresult1 = UnixConnToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AcceptUnix'")
	return 0
}

func lua_UnixListener_Addr(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = AddrToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_UnixListener_Close(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1 := obj.Close()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_UnixListener_File(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.File()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'File'")
	return 0
}

func lua_UnixListener_SetDeadline(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.SetDeadline(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetDeadline'")
	return 0
}

func lua_UnixListener_SetUnlinkOnClose(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))

		obj.SetUnlinkOnClose(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetUnlinkOnClose'")
	return 0
}

func lua_UnixListener_SyscallConn(L *lua.LState) int {
	if obj := LuaValueToUnixListener(L, L.Get(1)); obj != nil {

		result1, result2 := obj.SyscallConn()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'SyscallConn'")
	return 0
}

// registerUnixListener 注册 UnixListener 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnixListener(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UnixListener](L)
	L.SetField(mt, "__metatable", lua.LString("net.UnixListener"))
	getter := map[string]func(L *lua.LState, obj *net.UnixListener) lua.LValue{
		"Accept": func(L *lua.LState, obj *net.UnixListener) lua.LValue { return L.NewFunction(lua_UnixListener_Accept) },
		"AcceptUnix": func(L *lua.LState, obj *net.UnixListener) lua.LValue {
			return L.NewFunction(lua_UnixListener_AcceptUnix)
		},
		"Addr":  func(L *lua.LState, obj *net.UnixListener) lua.LValue { return L.NewFunction(lua_UnixListener_Addr) },
		"Close": func(L *lua.LState, obj *net.UnixListener) lua.LValue { return L.NewFunction(lua_UnixListener_Close) },
		"File":  func(L *lua.LState, obj *net.UnixListener) lua.LValue { return L.NewFunction(lua_UnixListener_File) },
		"SetDeadline": func(L *lua.LState, obj *net.UnixListener) lua.LValue {
			return L.NewFunction(lua_UnixListener_SetDeadline)
		},
		"SetUnlinkOnClose": func(L *lua.LState, obj *net.UnixListener) lua.LValue {
			return L.NewFunction(lua_UnixListener_SetUnlinkOnClose)
		},
		"SyscallConn": func(L *lua.LState, obj *net.UnixListener) lua.LValue {
			return L.NewFunction(lua_UnixListener_SyscallConn)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnixListener)))

	setter := map[string]func(L *lua.LState, obj *net.UnixListener, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnixListener)))

	// 注册构造方法
	creatorFunc := func() *net.UnixListener { return new(net.UnixListener) }
	convertFunc := UnixListenerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnixListener"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UnixListener](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnixListener", tb)
}

// ============================================================
//
// # UnknownNetworkError - Lua 类型绑定
//
// ============================================================

// Go 类型: *net.UnknownNetworkError
// Lua 类型: UnknownNetworkError
// Metatable 名称: net.UnknownNetworkError
// LuaValueToUnknownNetworkError 将 Lua 值转换为 Go *net.UnknownNetworkError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *net.UnknownNetworkError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUnknownNetworkError(L *lua.LState, lv lua.LValue) *net.UnknownNetworkError {
	return converter.LuaValueToGoGeneric[*net.UnknownNetworkError](L, lv)
}

// UnknownNetworkErrorToLuaValue 将 Go *net.UnknownNetworkError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UnknownNetworkErrorToLuaValue(L *lua.LState, obj *net.UnknownNetworkError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_UnknownNetworkError_Error(L *lua.LState) int {
	if obj := LuaValueToUnknownNetworkError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_UnknownNetworkError_Temporary(L *lua.LState) int {
	if obj := LuaValueToUnknownNetworkError(L, L.Get(1)); obj != nil {

		result1 := obj.Temporary()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Temporary'")
	return 0
}

func lua_UnknownNetworkError_Timeout(L *lua.LState) int {
	if obj := LuaValueToUnknownNetworkError(L, L.Get(1)); obj != nil {

		result1 := obj.Timeout()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Timeout'")
	return 0
}

// registerUnknownNetworkError 注册 UnknownNetworkError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUnknownNetworkError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*net.UnknownNetworkError](L)
	L.SetField(mt, "__metatable", lua.LString("net.UnknownNetworkError"))
	getter := map[string]func(L *lua.LState, obj *net.UnknownNetworkError) lua.LValue{
		"Error": func(L *lua.LState, obj *net.UnknownNetworkError) lua.LValue {
			return L.NewFunction(lua_UnknownNetworkError_Error)
		},
		"Temporary": func(L *lua.LState, obj *net.UnknownNetworkError) lua.LValue {
			return L.NewFunction(lua_UnknownNetworkError_Temporary)
		},
		"Timeout": func(L *lua.LState, obj *net.UnknownNetworkError) lua.LValue {
			return L.NewFunction(lua_UnknownNetworkError_Timeout)
		},
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUnknownNetworkError)))

	setter := map[string]func(L *lua.LState, obj *net.UnknownNetworkError, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUnknownNetworkError)))

	// 注册构造方法
	creatorFunc := func() *net.UnknownNetworkError { return new(net.UnknownNetworkError) }
	convertFunc := UnknownNetworkErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("UnknownNetworkError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*net.UnknownNetworkError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("UnknownNetworkError", tb)
}

func lua_CIDRMask(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := net.CIDRMask(arg1, arg2)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoGenericToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_Dial(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.Dial(arg1, arg2)

	var lresult1 = ConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DialIP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.IPAddr
	if value := LuaValueToIPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *net.IPAddr
	if value := LuaValueToIPAddr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := net.DialIP(arg1, arg2, arg3)

	var lresult1 = IPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DialTCP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.TCPAddr
	if value := LuaValueToTCPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *net.TCPAddr
	if value := LuaValueToTCPAddr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := net.DialTCP(arg1, arg2, arg3)

	var lresult1 = TCPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DialTimeout(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (time.Duration)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := net.DialTimeout(arg1, arg2, arg3)

	var lresult1 = ConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DialUDP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.UDPAddr
	if value := LuaValueToUDPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *net.UDPAddr
	if value := LuaValueToUDPAddr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := net.DialUDP(arg1, arg2, arg3)

	var lresult1 = UDPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_DialUnix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.UnixAddr
	if value := LuaValueToUnixAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *net.UnixAddr
	if value := LuaValueToUnixAddr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := net.DialUnix(arg1, arg2, arg3)

	var lresult1 = UnixConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_FileConn(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*os.File](L, L.Get(1))

	result1, result2 := net.FileConn(arg1)

	var lresult1 = ConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_FileListener(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*os.File](L, L.Get(1))

	result1, result2 := net.FileListener(arg1)

	var lresult1 = ListenerToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_FilePacketConn(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*os.File](L, L.Get(1))

	result1, result2 := net.FilePacketConn(arg1)

	var lresult1 = PacketConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_IPv4(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(1))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))
	var arg3 = converter.LuaValueToGoGeneric[byte](L, L.Get(3))
	var arg4 = converter.LuaValueToGoGeneric[byte](L, L.Get(4))

	result1 := net.IPv4(arg1, arg2, arg3, arg4)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoGenericToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_IPv4Mask(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(1))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))
	var arg3 = converter.LuaValueToGoGeneric[byte](L, L.Get(3))
	var arg4 = converter.LuaValueToGoGeneric[byte](L, L.Get(4))

	result1 := net.IPv4Mask(arg1, arg2, arg3, arg4)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoGenericToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_InterfaceAddrs(L *lua.LState) int {

	result1, result2 := net.InterfaceAddrs()

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = AddrToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_InterfaceByIndex(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := net.InterfaceByIndex(arg1)

	var lresult1 = InterfaceToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_InterfaceByName(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.InterfaceByName(arg1)

	var lresult1 = InterfaceToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Interfaces(L *lua.LState) int {

	result1, result2 := net.Interfaces()

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = InterfaceToLuaValue(L, &gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_JoinHostPort(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := net.JoinHostPort(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Listen(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.Listen(arg1, arg2)

	var lresult1 = ListenerToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenIP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.IPAddr
	if value := LuaValueToIPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := net.ListenIP(arg1, arg2)

	var lresult1 = IPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenMulticastUDP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.Interface
	if value := LuaValueToInterface(L, L.Get(2)); value != nil {
		arg2 = value
	}
	var arg3 *net.UDPAddr
	if value := LuaValueToUDPAddr(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := net.ListenMulticastUDP(arg1, arg2, arg3)

	var lresult1 = UDPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenPacket(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.ListenPacket(arg1, arg2)

	var lresult1 = PacketConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenTCP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.TCPAddr
	if value := LuaValueToTCPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := net.ListenTCP(arg1, arg2)

	var lresult1 = TCPListenerToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenUDP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.UDPAddr
	if value := LuaValueToUDPAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := net.ListenUDP(arg1, arg2)

	var lresult1 = UDPConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenUnix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.UnixAddr
	if value := LuaValueToUnixAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := net.ListenUnix(arg1, arg2)

	var lresult1 = UnixListenerToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ListenUnixgram(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 *net.UnixAddr
	if value := LuaValueToUnixAddr(L, L.Get(2)); value != nil {
		arg2 = value
	}

	result1, result2 := net.ListenUnixgram(arg1, arg2)

	var lresult1 = UnixConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupAddr(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupCNAME(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupCNAME(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupHost(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupHost(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupIP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupIP(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = L.NewTable()
			if len(gv) > 0 {
				for _, gv := range gv {
					var lresult1_item_item = converter.GoGenericToLuaValue(L, gv)
					lresult1_item.Append(lresult1_item_item)
				}
			}
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupMX(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupMX(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = MXToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupNS(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupNS(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = NSToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupPort(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.LookupPort(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LookupSRV(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1, result2, result3 := net.LookupSRV(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = L.NewTable()
	if len(result2) > 0 {
		for _, gv := range result2 {
			var lresult2_item = SRVToLuaValue(L, gv)
			lresult2.Append(lresult2_item)
		}
	}
	L.Push(lresult2)
	var lresult3 = converter.GoErrorToLuaValue(result3)
	L.Push(lresult3)
	return 3
}

func lua_LookupTXT(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.LookupTXT(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseCIDR(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2, result3 := net.ParseCIDR(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoGenericToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = IPNetToLuaValue(L, result2)
	L.Push(lresult2)
	var lresult3 = converter.GoErrorToLuaValue(result3)
	L.Push(lresult3)
	return 3
}

func lua_ParseIP(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := net.ParseIP(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = converter.GoGenericToLuaValue(L, gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_ParseMAC(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := net.ParseMAC(arg1)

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

func lua_Pipe(L *lua.LState) int {

	result1, result2 := net.Pipe()

	var lresult1 = ConnToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = ConnToLuaValue(L, result2)
	L.Push(lresult2)
	return 2
}

func lua_ResolveIPAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.ResolveIPAddr(arg1, arg2)

	var lresult1 = IPAddrToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ResolveTCPAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.ResolveTCPAddr(arg1, arg2)

	var lresult1 = TCPAddrToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ResolveUDPAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.ResolveUDPAddr(arg1, arg2)

	var lresult1 = UDPAddrToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ResolveUnixAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := net.ResolveUnixAddr(arg1, arg2)

	var lresult1 = UnixAddrToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_SplitHostPort(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2, result3 := net.SplitHostPort(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LString(result2)
	L.Push(lresult2)
	var lresult3 = converter.GoErrorToLuaValue(result3)
	L.Push(lresult3)
	return 3
}

func lua_TCPAddrFromAddrPort(L *lua.LState) int {
	var arg1 netip.AddrPort
	if value := converter.LuaValueToGoGeneric[*netip.AddrPort](L, L.Get(1)); value != nil {
		arg1 = *value
	}

	result1 := net.TCPAddrFromAddrPort(arg1)

	var lresult1 = TCPAddrToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_UDPAddrFromAddrPort(L *lua.LState) int {
	var arg1 netip.AddrPort
	if value := converter.LuaValueToGoGeneric[*netip.AddrPort](L, L.Get(1)); value != nil {
		arg1 = *value
	}

	result1 := net.UDPAddrFromAddrPort(arg1)

	var lresult1 = UDPAddrToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_DefaultResolver_getter 获取 DefaultResolver 字段值
// Lua 用法: local value = obj.DefaultResolver
func lua_DefaultResolver_getter(L *lua.LState) lua.LValue {
	var DefaultResolver = ResolverToLuaValue(L, net.DefaultResolver)
	return DefaultResolver
}

// lua_DefaultResolver_setter 设置 DefaultResolver 字段值
// Lua 用法: obj.DefaultResolver = value
func lua_DefaultResolver_setter(L *lua.LState, index int) int {
	var DefaultResolver *net.Resolver
	if value := LuaValueToResolver(L, L.Get(index)); value != nil {
		DefaultResolver = value
	}
	net.DefaultResolver = DefaultResolver
	return 0
}

// lua_ErrClosed_getter 获取 ErrClosed 字段值
// Lua 用法: local value = obj.ErrClosed
func lua_ErrClosed_getter(L *lua.LState) lua.LValue {
	var ErrClosed = converter.GoErrorToLuaValue(net.ErrClosed)
	return ErrClosed
}

// lua_ErrClosed_setter 设置 ErrClosed 字段值
// Lua 用法: obj.ErrClosed = value
func lua_ErrClosed_setter(L *lua.LState, index int) int {
	var ErrClosed = converter.LuaValueToGoError(L, L.Get(index))
	net.ErrClosed = ErrClosed
	return 0
}

// lua_ErrWriteToConnected_getter 获取 ErrWriteToConnected 字段值
// Lua 用法: local value = obj.ErrWriteToConnected
func lua_ErrWriteToConnected_getter(L *lua.LState) lua.LValue {
	var ErrWriteToConnected = converter.GoErrorToLuaValue(net.ErrWriteToConnected)
	return ErrWriteToConnected
}

// lua_ErrWriteToConnected_setter 设置 ErrWriteToConnected 字段值
// Lua 用法: obj.ErrWriteToConnected = value
func lua_ErrWriteToConnected_setter(L *lua.LState, index int) int {
	var ErrWriteToConnected = converter.LuaValueToGoError(L, L.Get(index))
	net.ErrWriteToConnected = ErrWriteToConnected
	return 0
}

// lua_IPv4allrouter_getter 获取 IPv4allrouter 字段值
// Lua 用法: local value = obj.IPv4allrouter
func lua_IPv4allrouter_getter(L *lua.LState) lua.LValue {
	var IPv4allrouter = L.NewTable()
	if len(net.IPv4allrouter) > 0 {
		for _, gv := range net.IPv4allrouter {
			var IPv4allrouter_item = converter.GoGenericToLuaValue(L, gv)
			IPv4allrouter.Append(IPv4allrouter_item)
		}
	}
	return IPv4allrouter
}

// lua_IPv4allrouter_setter 设置 IPv4allrouter 字段值
// Lua 用法: obj.IPv4allrouter = value
func lua_IPv4allrouter_setter(L *lua.LState, index int) int {
	var IPv4allrouter = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv4allrouter = append(IPv4allrouter, gv)
		}
	}
	net.IPv4allrouter = IPv4allrouter
	return 0
}

// lua_IPv4allsys_getter 获取 IPv4allsys 字段值
// Lua 用法: local value = obj.IPv4allsys
func lua_IPv4allsys_getter(L *lua.LState) lua.LValue {
	var IPv4allsys = L.NewTable()
	if len(net.IPv4allsys) > 0 {
		for _, gv := range net.IPv4allsys {
			var IPv4allsys_item = converter.GoGenericToLuaValue(L, gv)
			IPv4allsys.Append(IPv4allsys_item)
		}
	}
	return IPv4allsys
}

// lua_IPv4allsys_setter 设置 IPv4allsys 字段值
// Lua 用法: obj.IPv4allsys = value
func lua_IPv4allsys_setter(L *lua.LState, index int) int {
	var IPv4allsys = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv4allsys = append(IPv4allsys, gv)
		}
	}
	net.IPv4allsys = IPv4allsys
	return 0
}

// lua_IPv4bcast_getter 获取 IPv4bcast 字段值
// Lua 用法: local value = obj.IPv4bcast
func lua_IPv4bcast_getter(L *lua.LState) lua.LValue {
	var IPv4bcast = L.NewTable()
	if len(net.IPv4bcast) > 0 {
		for _, gv := range net.IPv4bcast {
			var IPv4bcast_item = converter.GoGenericToLuaValue(L, gv)
			IPv4bcast.Append(IPv4bcast_item)
		}
	}
	return IPv4bcast
}

// lua_IPv4bcast_setter 设置 IPv4bcast 字段值
// Lua 用法: obj.IPv4bcast = value
func lua_IPv4bcast_setter(L *lua.LState, index int) int {
	var IPv4bcast = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv4bcast = append(IPv4bcast, gv)
		}
	}
	net.IPv4bcast = IPv4bcast
	return 0
}

// lua_IPv4zero_getter 获取 IPv4zero 字段值
// Lua 用法: local value = obj.IPv4zero
func lua_IPv4zero_getter(L *lua.LState) lua.LValue {
	var IPv4zero = L.NewTable()
	if len(net.IPv4zero) > 0 {
		for _, gv := range net.IPv4zero {
			var IPv4zero_item = converter.GoGenericToLuaValue(L, gv)
			IPv4zero.Append(IPv4zero_item)
		}
	}
	return IPv4zero
}

// lua_IPv4zero_setter 设置 IPv4zero 字段值
// Lua 用法: obj.IPv4zero = value
func lua_IPv4zero_setter(L *lua.LState, index int) int {
	var IPv4zero = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv4zero = append(IPv4zero, gv)
		}
	}
	net.IPv4zero = IPv4zero
	return 0
}

// lua_IPv6interfacelocalallnodes_getter 获取 IPv6interfacelocalallnodes 字段值
// Lua 用法: local value = obj.IPv6interfacelocalallnodes
func lua_IPv6interfacelocalallnodes_getter(L *lua.LState) lua.LValue {
	var IPv6interfacelocalallnodes = L.NewTable()
	if len(net.IPv6interfacelocalallnodes) > 0 {
		for _, gv := range net.IPv6interfacelocalallnodes {
			var IPv6interfacelocalallnodes_item = converter.GoGenericToLuaValue(L, gv)
			IPv6interfacelocalallnodes.Append(IPv6interfacelocalallnodes_item)
		}
	}
	return IPv6interfacelocalallnodes
}

// lua_IPv6interfacelocalallnodes_setter 设置 IPv6interfacelocalallnodes 字段值
// Lua 用法: obj.IPv6interfacelocalallnodes = value
func lua_IPv6interfacelocalallnodes_setter(L *lua.LState, index int) int {
	var IPv6interfacelocalallnodes = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6interfacelocalallnodes = append(IPv6interfacelocalallnodes, gv)
		}
	}
	net.IPv6interfacelocalallnodes = IPv6interfacelocalallnodes
	return 0
}

// lua_IPv6linklocalallnodes_getter 获取 IPv6linklocalallnodes 字段值
// Lua 用法: local value = obj.IPv6linklocalallnodes
func lua_IPv6linklocalallnodes_getter(L *lua.LState) lua.LValue {
	var IPv6linklocalallnodes = L.NewTable()
	if len(net.IPv6linklocalallnodes) > 0 {
		for _, gv := range net.IPv6linklocalallnodes {
			var IPv6linklocalallnodes_item = converter.GoGenericToLuaValue(L, gv)
			IPv6linklocalallnodes.Append(IPv6linklocalallnodes_item)
		}
	}
	return IPv6linklocalallnodes
}

// lua_IPv6linklocalallnodes_setter 设置 IPv6linklocalallnodes 字段值
// Lua 用法: obj.IPv6linklocalallnodes = value
func lua_IPv6linklocalallnodes_setter(L *lua.LState, index int) int {
	var IPv6linklocalallnodes = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6linklocalallnodes = append(IPv6linklocalallnodes, gv)
		}
	}
	net.IPv6linklocalallnodes = IPv6linklocalallnodes
	return 0
}

// lua_IPv6linklocalallrouters_getter 获取 IPv6linklocalallrouters 字段值
// Lua 用法: local value = obj.IPv6linklocalallrouters
func lua_IPv6linklocalallrouters_getter(L *lua.LState) lua.LValue {
	var IPv6linklocalallrouters = L.NewTable()
	if len(net.IPv6linklocalallrouters) > 0 {
		for _, gv := range net.IPv6linklocalallrouters {
			var IPv6linklocalallrouters_item = converter.GoGenericToLuaValue(L, gv)
			IPv6linklocalallrouters.Append(IPv6linklocalallrouters_item)
		}
	}
	return IPv6linklocalallrouters
}

// lua_IPv6linklocalallrouters_setter 设置 IPv6linklocalallrouters 字段值
// Lua 用法: obj.IPv6linklocalallrouters = value
func lua_IPv6linklocalallrouters_setter(L *lua.LState, index int) int {
	var IPv6linklocalallrouters = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6linklocalallrouters = append(IPv6linklocalallrouters, gv)
		}
	}
	net.IPv6linklocalallrouters = IPv6linklocalallrouters
	return 0
}

// lua_IPv6loopback_getter 获取 IPv6loopback 字段值
// Lua 用法: local value = obj.IPv6loopback
func lua_IPv6loopback_getter(L *lua.LState) lua.LValue {
	var IPv6loopback = L.NewTable()
	if len(net.IPv6loopback) > 0 {
		for _, gv := range net.IPv6loopback {
			var IPv6loopback_item = converter.GoGenericToLuaValue(L, gv)
			IPv6loopback.Append(IPv6loopback_item)
		}
	}
	return IPv6loopback
}

// lua_IPv6loopback_setter 设置 IPv6loopback 字段值
// Lua 用法: obj.IPv6loopback = value
func lua_IPv6loopback_setter(L *lua.LState, index int) int {
	var IPv6loopback = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6loopback = append(IPv6loopback, gv)
		}
	}
	net.IPv6loopback = IPv6loopback
	return 0
}

// lua_IPv6unspecified_getter 获取 IPv6unspecified 字段值
// Lua 用法: local value = obj.IPv6unspecified
func lua_IPv6unspecified_getter(L *lua.LState) lua.LValue {
	var IPv6unspecified = L.NewTable()
	if len(net.IPv6unspecified) > 0 {
		for _, gv := range net.IPv6unspecified {
			var IPv6unspecified_item = converter.GoGenericToLuaValue(L, gv)
			IPv6unspecified.Append(IPv6unspecified_item)
		}
	}
	return IPv6unspecified
}

// lua_IPv6unspecified_setter 设置 IPv6unspecified 字段值
// Lua 用法: obj.IPv6unspecified = value
func lua_IPv6unspecified_setter(L *lua.LState, index int) int {
	var IPv6unspecified = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6unspecified = append(IPv6unspecified, gv)
		}
	}
	net.IPv6unspecified = IPv6unspecified
	return 0
}

// lua_IPv6zero_getter 获取 IPv6zero 字段值
// Lua 用法: local value = obj.IPv6zero
func lua_IPv6zero_getter(L *lua.LState) lua.LValue {
	var IPv6zero = L.NewTable()
	if len(net.IPv6zero) > 0 {
		for _, gv := range net.IPv6zero {
			var IPv6zero_item = converter.GoGenericToLuaValue(L, gv)
			IPv6zero.Append(IPv6zero_item)
		}
	}
	return IPv6zero
}

// lua_IPv6zero_setter 设置 IPv6zero 字段值
// Lua 用法: obj.IPv6zero = value
func lua_IPv6zero_setter(L *lua.LState, index int) int {
	var IPv6zero = []byte{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoGeneric[byte](L, tb.RawGetInt(i))
			IPv6zero = append(IPv6zero, gv)
		}
	}
	net.IPv6zero = IPv6zero
	return 0
}

// lua_FlagBroadcast_getter 获取常量 FlagBroadcast 的值
// Lua 用法: local value = mypkg.FlagBroadcast
// 注意: 常量只读，无 setter
func lua_FlagBroadcast_getter(L *lua.LState) lua.LValue {
	var FlagBroadcast = lua.LNumber(net.FlagBroadcast)
	return FlagBroadcast
}

// lua_FlagLoopback_getter 获取常量 FlagLoopback 的值
// Lua 用法: local value = mypkg.FlagLoopback
// 注意: 常量只读，无 setter
func lua_FlagLoopback_getter(L *lua.LState) lua.LValue {
	var FlagLoopback = lua.LNumber(net.FlagLoopback)
	return FlagLoopback
}

// lua_FlagMulticast_getter 获取常量 FlagMulticast 的值
// Lua 用法: local value = mypkg.FlagMulticast
// 注意: 常量只读，无 setter
func lua_FlagMulticast_getter(L *lua.LState) lua.LValue {
	var FlagMulticast = lua.LNumber(net.FlagMulticast)
	return FlagMulticast
}

// lua_FlagPointToPoint_getter 获取常量 FlagPointToPoint 的值
// Lua 用法: local value = mypkg.FlagPointToPoint
// 注意: 常量只读，无 setter
func lua_FlagPointToPoint_getter(L *lua.LState) lua.LValue {
	var FlagPointToPoint = lua.LNumber(net.FlagPointToPoint)
	return FlagPointToPoint
}

// lua_FlagRunning_getter 获取常量 FlagRunning 的值
// Lua 用法: local value = mypkg.FlagRunning
// 注意: 常量只读，无 setter
func lua_FlagRunning_getter(L *lua.LState) lua.LValue {
	var FlagRunning = lua.LNumber(net.FlagRunning)
	return FlagRunning
}

// lua_FlagUp_getter 获取常量 FlagUp 的值
// Lua 用法: local value = mypkg.FlagUp
// 注意: 常量只读，无 setter
func lua_FlagUp_getter(L *lua.LState) lua.LValue {
	var FlagUp = lua.LNumber(net.FlagUp)
	return FlagUp
}

// lua_IPv4len_getter 获取常量 IPv4len 的值
// Lua 用法: local value = mypkg.IPv4len
// 注意: 常量只读，无 setter
func lua_IPv4len_getter(L *lua.LState) lua.LValue {
	var IPv4len = lua.LNumber(net.IPv4len)
	return IPv4len
}

// lua_IPv6len_getter 获取常量 IPv6len 的值
// Lua 用法: local value = mypkg.IPv6len
// 注意: 常量只读，无 setter
func lua_IPv6len_getter(L *lua.LState) lua.LValue {
	var IPv6len = lua.LNumber(net.IPv6len)
	return IPv6len
}

// loader 模块加载函数
// 当 Lua 调用 require("net") 时执行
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
		"DefaultResolver":            lua_DefaultResolver_getter,
		"ErrClosed":                  lua_ErrClosed_getter,
		"ErrWriteToConnected":        lua_ErrWriteToConnected_getter,
		"IPv4allrouter":              lua_IPv4allrouter_getter,
		"IPv4allsys":                 lua_IPv4allsys_getter,
		"IPv4bcast":                  lua_IPv4bcast_getter,
		"IPv4zero":                   lua_IPv4zero_getter,
		"IPv6interfacelocalallnodes": lua_IPv6interfacelocalallnodes_getter,
		"IPv6linklocalallnodes":      lua_IPv6linklocalallnodes_getter,
		"IPv6linklocalallrouters":    lua_IPv6linklocalallrouters_getter,
		"IPv6loopback":               lua_IPv6loopback_getter,
		"IPv6unspecified":            lua_IPv6unspecified_getter,
		"IPv6zero":                   lua_IPv6zero_getter,
		"FlagBroadcast":              lua_FlagBroadcast_getter,
		"FlagLoopback":               lua_FlagLoopback_getter,
		"FlagMulticast":              lua_FlagMulticast_getter,
		"FlagPointToPoint":           lua_FlagPointToPoint_getter,
		"FlagRunning":                lua_FlagRunning_getter,
		"FlagUp":                     lua_FlagUp_getter,
		"IPv4len":                    lua_IPv4len_getter,
		"IPv6len":                    lua_IPv6len_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"DefaultResolver":            lua_DefaultResolver_setter,
		"ErrClosed":                  lua_ErrClosed_setter,
		"ErrWriteToConnected":        lua_ErrWriteToConnected_setter,
		"IPv4allrouter":              lua_IPv4allrouter_setter,
		"IPv4allsys":                 lua_IPv4allsys_setter,
		"IPv4bcast":                  lua_IPv4bcast_setter,
		"IPv4zero":                   lua_IPv4zero_setter,
		"IPv6interfacelocalallnodes": lua_IPv6interfacelocalallnodes_setter,
		"IPv6linklocalallnodes":      lua_IPv6linklocalallnodes_setter,
		"IPv6linklocalallrouters":    lua_IPv6linklocalallrouters_setter,
		"IPv6loopback":               lua_IPv6loopback_setter,
		"IPv6unspecified":            lua_IPv6unspecified_setter,
		"IPv6zero":                   lua_IPv6zero_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("CIDRMask", L.NewFunction(lua_CIDRMask))
	tb.RawSetString("Dial", L.NewFunction(lua_Dial))
	tb.RawSetString("DialIP", L.NewFunction(lua_DialIP))
	tb.RawSetString("DialTCP", L.NewFunction(lua_DialTCP))
	tb.RawSetString("DialTimeout", L.NewFunction(lua_DialTimeout))
	tb.RawSetString("DialUDP", L.NewFunction(lua_DialUDP))
	tb.RawSetString("DialUnix", L.NewFunction(lua_DialUnix))
	tb.RawSetString("FileConn", L.NewFunction(lua_FileConn))
	tb.RawSetString("FileListener", L.NewFunction(lua_FileListener))
	tb.RawSetString("FilePacketConn", L.NewFunction(lua_FilePacketConn))
	tb.RawSetString("IPv4", L.NewFunction(lua_IPv4))
	tb.RawSetString("IPv4Mask", L.NewFunction(lua_IPv4Mask))
	tb.RawSetString("InterfaceAddrs", L.NewFunction(lua_InterfaceAddrs))
	tb.RawSetString("InterfaceByIndex", L.NewFunction(lua_InterfaceByIndex))
	tb.RawSetString("InterfaceByName", L.NewFunction(lua_InterfaceByName))
	tb.RawSetString("Interfaces", L.NewFunction(lua_Interfaces))
	tb.RawSetString("JoinHostPort", L.NewFunction(lua_JoinHostPort))
	tb.RawSetString("Listen", L.NewFunction(lua_Listen))
	tb.RawSetString("ListenIP", L.NewFunction(lua_ListenIP))
	tb.RawSetString("ListenMulticastUDP", L.NewFunction(lua_ListenMulticastUDP))
	tb.RawSetString("ListenPacket", L.NewFunction(lua_ListenPacket))
	tb.RawSetString("ListenTCP", L.NewFunction(lua_ListenTCP))
	tb.RawSetString("ListenUDP", L.NewFunction(lua_ListenUDP))
	tb.RawSetString("ListenUnix", L.NewFunction(lua_ListenUnix))
	tb.RawSetString("ListenUnixgram", L.NewFunction(lua_ListenUnixgram))
	tb.RawSetString("LookupAddr", L.NewFunction(lua_LookupAddr))
	tb.RawSetString("LookupCNAME", L.NewFunction(lua_LookupCNAME))
	tb.RawSetString("LookupHost", L.NewFunction(lua_LookupHost))
	tb.RawSetString("LookupIP", L.NewFunction(lua_LookupIP))
	tb.RawSetString("LookupMX", L.NewFunction(lua_LookupMX))
	tb.RawSetString("LookupNS", L.NewFunction(lua_LookupNS))
	tb.RawSetString("LookupPort", L.NewFunction(lua_LookupPort))
	tb.RawSetString("LookupSRV", L.NewFunction(lua_LookupSRV))
	tb.RawSetString("LookupTXT", L.NewFunction(lua_LookupTXT))
	tb.RawSetString("ParseCIDR", L.NewFunction(lua_ParseCIDR))
	tb.RawSetString("ParseIP", L.NewFunction(lua_ParseIP))
	tb.RawSetString("ParseMAC", L.NewFunction(lua_ParseMAC))
	tb.RawSetString("Pipe", L.NewFunction(lua_Pipe))
	tb.RawSetString("ResolveIPAddr", L.NewFunction(lua_ResolveIPAddr))
	tb.RawSetString("ResolveTCPAddr", L.NewFunction(lua_ResolveTCPAddr))
	tb.RawSetString("ResolveUDPAddr", L.NewFunction(lua_ResolveUDPAddr))
	tb.RawSetString("ResolveUnixAddr", L.NewFunction(lua_ResolveUnixAddr))
	tb.RawSetString("SplitHostPort", L.NewFunction(lua_SplitHostPort))
	tb.RawSetString("TCPAddrFromAddrPort", L.NewFunction(lua_TCPAddrFromAddrPort))
	tb.RawSetString("UDPAddrFromAddrPort", L.NewFunction(lua_UDPAddrFromAddrPort))

	// 注册所有类型
	registerAddr(L, tb)
	registerAddrError(L, tb)
	registerBuffers(L, tb)
	registerConn(L, tb)
	registerDNSConfigError(L, tb)
	registerDNSError(L, tb)
	registerDialer(L, tb)
	registerError(L, tb)
	registerFlags(L, tb)
	registerHardwareAddr(L, tb)
	registerIP(L, tb)
	registerIPAddr(L, tb)
	registerIPConn(L, tb)
	registerIPMask(L, tb)
	registerIPNet(L, tb)
	registerInterface(L, tb)
	registerInvalidAddrError(L, tb)
	registerKeepAliveConfig(L, tb)
	registerListenConfig(L, tb)
	registerListener(L, tb)
	registerMX(L, tb)
	registerNS(L, tb)
	registerOpError(L, tb)
	registerPacketConn(L, tb)
	registerParseError(L, tb)
	registerResolver(L, tb)
	registerSRV(L, tb)
	registerTCPAddr(L, tb)
	registerTCPConn(L, tb)
	registerTCPListener(L, tb)
	registerUDPAddr(L, tb)
	registerUDPConn(L, tb)
	registerUnixAddr(L, tb)
	registerUnixConn(L, tb)
	registerUnixListener(L, tb)
	registerUnknownNetworkError(L, tb)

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
//	local mypkg = require("net")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
