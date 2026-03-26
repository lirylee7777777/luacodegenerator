package lua_netip

import (
	"luacodegenerator/pkg/converter"
	"net/netip"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "netip"

// ============================================================
//
// # Addr - Lua 类型绑定
//
// ============================================================

// Go 类型: *netip.Addr
// Lua 类型: Addr
// Metatable 名称: netip.Addr
// LuaValueToAddr 将 Lua 值转换为 Go *netip.Addr 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *netip.Addr: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAddr(L *lua.LState, lv lua.LValue) *netip.Addr {
	return converter.LuaValueToGoGeneric[*netip.Addr](L, lv)
}

// AddrToLuaValue 将 Go *netip.Addr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrToLuaValue(L *lua.LState, obj *netip.Addr) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Addr_AppendBinary(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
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

func lua_Addr_AppendText(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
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

func lua_Addr_AppendTo(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.AppendTo(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AppendTo'")
	return 0
}

func lua_Addr_As16(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.As16()

		var lresult1 = lua.LString(result1[:])
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'As16'")
	return 0
}

func lua_Addr_As4(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.As4()

		var lresult1 = lua.LString(result1[:])
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'As4'")
	return 0
}

func lua_Addr_AsSlice(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.AsSlice()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AsSlice'")
	return 0
}

func lua_Addr_BitLen(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.BitLen()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'BitLen'")
	return 0
}

func lua_Addr_Compare(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 netip.Addr
		if value := LuaValueToAddr(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Compare(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Compare'")
	return 0
}

func lua_Addr_Is4(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Is4()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Is4'")
	return 0
}

func lua_Addr_Is4In6(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Is4In6()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Is4In6'")
	return 0
}

func lua_Addr_Is6(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Is6()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Is6'")
	return 0
}

func lua_Addr_IsGlobalUnicast(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsGlobalUnicast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsGlobalUnicast'")
	return 0
}

func lua_Addr_IsInterfaceLocalMulticast(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsInterfaceLocalMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsInterfaceLocalMulticast'")
	return 0
}

func lua_Addr_IsLinkLocalMulticast(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsLinkLocalMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLinkLocalMulticast'")
	return 0
}

func lua_Addr_IsLinkLocalUnicast(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsLinkLocalUnicast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLinkLocalUnicast'")
	return 0
}

func lua_Addr_IsLoopback(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsLoopback()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsLoopback'")
	return 0
}

func lua_Addr_IsMulticast(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsMulticast()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsMulticast'")
	return 0
}

func lua_Addr_IsPrivate(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsPrivate()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsPrivate'")
	return 0
}

func lua_Addr_IsUnspecified(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsUnspecified()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsUnspecified'")
	return 0
}

func lua_Addr_IsValid(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

func lua_Addr_Less(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 netip.Addr
		if value := LuaValueToAddr(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Less(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Less'")
	return 0
}

func lua_Addr_MarshalBinary(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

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

func lua_Addr_MarshalText(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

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

func lua_Addr_Next(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Next()

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Next'")
	return 0
}

func lua_Addr_Prefix(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.Prefix(arg1)

		var lresult1 = PrefixToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Prefix'")
	return 0
}

func lua_Addr_Prev(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Prev()

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Prev'")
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

func lua_Addr_StringExpanded(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.StringExpanded()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'StringExpanded'")
	return 0
}

func lua_Addr_Unmap(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Unmap()

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unmap'")
	return 0
}

func lua_Addr_UnmarshalBinary(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalBinary(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalBinary'")
	return 0
}

func lua_Addr_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

func lua_Addr_WithZone(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.WithZone(arg1)

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WithZone'")
	return 0
}

func lua_Addr_Zone(L *lua.LState) int {
	if obj := LuaValueToAddr(L, L.Get(1)); obj != nil {

		result1 := obj.Zone()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Zone'")
	return 0
}

// registerAddr 注册 Addr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddr(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*netip.Addr](L)
	L.SetField(mt, "__metatable", lua.LString("netip.Addr"))
	getter := map[string]func(L *lua.LState, obj *netip.Addr) lua.LValue{
		"AppendBinary":    func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_AppendBinary) },
		"AppendText":      func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_AppendText) },
		"AppendTo":        func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_AppendTo) },
		"As16":            func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_As16) },
		"As4":             func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_As4) },
		"AsSlice":         func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_AsSlice) },
		"BitLen":          func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_BitLen) },
		"Compare":         func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Compare) },
		"Is4":             func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Is4) },
		"Is4In6":          func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Is4In6) },
		"Is6":             func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Is6) },
		"IsGlobalUnicast": func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsGlobalUnicast) },
		"IsInterfaceLocalMulticast": func(L *lua.LState, obj *netip.Addr) lua.LValue {
			return L.NewFunction(lua_Addr_IsInterfaceLocalMulticast)
		},
		"IsLinkLocalMulticast": func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsLinkLocalMulticast) },
		"IsLinkLocalUnicast":   func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsLinkLocalUnicast) },
		"IsLoopback":           func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsLoopback) },
		"IsMulticast":          func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsMulticast) },
		"IsPrivate":            func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsPrivate) },
		"IsUnspecified":        func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsUnspecified) },
		"IsValid":              func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_IsValid) },
		"Less":                 func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Less) },
		"MarshalBinary":        func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_MarshalBinary) },
		"MarshalText":          func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_MarshalText) },
		"Next":                 func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Next) },
		"Prefix":               func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Prefix) },
		"Prev":                 func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Prev) },
		"String":               func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_String) },
		"StringExpanded":       func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_StringExpanded) },
		"Unmap":                func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Unmap) },
		"UnmarshalBinary":      func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_UnmarshalBinary) },
		"UnmarshalText":        func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_UnmarshalText) },
		"WithZone":             func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_WithZone) },
		"Zone":                 func(L *lua.LState, obj *netip.Addr) lua.LValue { return L.NewFunction(lua_Addr_Zone) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAddr)))

	setter := map[string]func(L *lua.LState, obj *netip.Addr, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAddr)))

	// 注册构造方法
	creatorFunc := func() *netip.Addr { return new(netip.Addr) }
	convertFunc := AddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Addr"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*netip.Addr](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Addr", tb)
}

// ============================================================
//
// # AddrPort - Lua 类型绑定
//
// ============================================================

// Go 类型: *netip.AddrPort
// Lua 类型: AddrPort
// Metatable 名称: netip.AddrPort
// LuaValueToAddrPort 将 Lua 值转换为 Go *netip.AddrPort 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *netip.AddrPort: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToAddrPort(L *lua.LState, lv lua.LValue) *netip.AddrPort {
	return converter.LuaValueToGoGeneric[*netip.AddrPort](L, lv)
}

// AddrPortToLuaValue 将 Go *netip.AddrPort 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrPortToLuaValue(L *lua.LState, obj *netip.AddrPort) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_AddrPort_Addr(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_AddrPort_AppendBinary(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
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

func lua_AddrPort_AppendText(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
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

func lua_AddrPort_AppendTo(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.AppendTo(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AppendTo'")
	return 0
}

func lua_AddrPort_Compare(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
		var arg1 netip.AddrPort
		if value := LuaValueToAddrPort(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Compare(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Compare'")
	return 0
}

func lua_AddrPort_IsValid(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

func lua_AddrPort_MarshalBinary(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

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

func lua_AddrPort_MarshalText(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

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

func lua_AddrPort_Port(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

		result1 := obj.Port()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Port'")
	return 0
}

func lua_AddrPort_String(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_AddrPort_UnmarshalBinary(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalBinary(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalBinary'")
	return 0
}

func lua_AddrPort_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToAddrPort(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

// registerAddrPort 注册 AddrPort 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddrPort(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*netip.AddrPort](L)
	L.SetField(mt, "__metatable", lua.LString("netip.AddrPort"))
	getter := map[string]func(L *lua.LState, obj *netip.AddrPort) lua.LValue{
		"Addr":          func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_Addr) },
		"AppendBinary":  func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_AppendBinary) },
		"AppendText":    func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_AppendText) },
		"AppendTo":      func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_AppendTo) },
		"Compare":       func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_Compare) },
		"IsValid":       func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_IsValid) },
		"MarshalBinary": func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_MarshalBinary) },
		"MarshalText":   func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_MarshalText) },
		"Port":          func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_Port) },
		"String":        func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_String) },
		"UnmarshalBinary": func(L *lua.LState, obj *netip.AddrPort) lua.LValue {
			return L.NewFunction(lua_AddrPort_UnmarshalBinary)
		},
		"UnmarshalText": func(L *lua.LState, obj *netip.AddrPort) lua.LValue { return L.NewFunction(lua_AddrPort_UnmarshalText) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToAddrPort)))

	setter := map[string]func(L *lua.LState, obj *netip.AddrPort, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToAddrPort)))

	// 注册构造方法
	creatorFunc := func() *netip.AddrPort { return new(netip.AddrPort) }
	convertFunc := AddrPortToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("AddrPort"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*netip.AddrPort](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("AddrPort", tb)
}

// ============================================================
//
// # Prefix - Lua 类型绑定
//
// ============================================================

// Go 类型: *netip.Prefix
// Lua 类型: Prefix
// Metatable 名称: netip.Prefix
// LuaValueToPrefix 将 Lua 值转换为 Go *netip.Prefix 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *netip.Prefix: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPrefix(L *lua.LState, lv lua.LValue) *netip.Prefix {
	return converter.LuaValueToGoGeneric[*netip.Prefix](L, lv)
}

// PrefixToLuaValue 将 Go *netip.Prefix 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PrefixToLuaValue(L *lua.LState, obj *netip.Prefix) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Prefix_Addr(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.Addr()

		var lresult1 = AddrToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Addr'")
	return 0
}

func lua_Prefix_AppendBinary(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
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

func lua_Prefix_AppendText(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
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

func lua_Prefix_AppendTo(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.AppendTo(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AppendTo'")
	return 0
}

func lua_Prefix_Bits(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.Bits()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bits'")
	return 0
}

func lua_Prefix_Contains(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
		var arg1 netip.Addr
		if value := LuaValueToAddr(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Contains(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Contains'")
	return 0
}

func lua_Prefix_IsSingleIP(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.IsSingleIP()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsSingleIP'")
	return 0
}

func lua_Prefix_IsValid(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.IsValid()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsValid'")
	return 0
}

func lua_Prefix_MarshalBinary(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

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

func lua_Prefix_MarshalText(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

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

func lua_Prefix_Masked(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.Masked()

		var lresult1 = PrefixToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Masked'")
	return 0
}

func lua_Prefix_Overlaps(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
		var arg1 netip.Prefix
		if value := LuaValueToPrefix(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Overlaps(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Overlaps'")
	return 0
}

func lua_Prefix_String(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Prefix_UnmarshalBinary(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalBinary(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalBinary'")
	return 0
}

func lua_Prefix_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToPrefix(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

// registerPrefix 注册 Prefix 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPrefix(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*netip.Prefix](L)
	L.SetField(mt, "__metatable", lua.LString("netip.Prefix"))
	getter := map[string]func(L *lua.LState, obj *netip.Prefix) lua.LValue{
		"Addr":            func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_Addr) },
		"AppendBinary":    func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_AppendBinary) },
		"AppendText":      func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_AppendText) },
		"AppendTo":        func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_AppendTo) },
		"Bits":            func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_Bits) },
		"Contains":        func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_Contains) },
		"IsSingleIP":      func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_IsSingleIP) },
		"IsValid":         func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_IsValid) },
		"MarshalBinary":   func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_MarshalBinary) },
		"MarshalText":     func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_MarshalText) },
		"Masked":          func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_Masked) },
		"Overlaps":        func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_Overlaps) },
		"String":          func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_String) },
		"UnmarshalBinary": func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_UnmarshalBinary) },
		"UnmarshalText":   func(L *lua.LState, obj *netip.Prefix) lua.LValue { return L.NewFunction(lua_Prefix_UnmarshalText) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPrefix)))

	setter := map[string]func(L *lua.LState, obj *netip.Prefix, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPrefix)))

	// 注册构造方法
	creatorFunc := func() *netip.Prefix { return new(netip.Prefix) }
	convertFunc := PrefixToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Prefix"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*netip.Prefix](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Prefix", tb)
}

func lua_AddrFrom16(L *lua.LState) int {
	var arg1 [16]byte
	copy(arg1[:], lua.LVAsString(L.Get(1)))

	result1 := netip.AddrFrom16(arg1)

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_AddrFrom4(L *lua.LState) int {
	var arg1 [4]byte
	copy(arg1[:], lua.LVAsString(L.Get(1)))

	result1 := netip.AddrFrom4(arg1)

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_AddrFromSlice(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1, result2 := netip.AddrFromSlice(arg1)

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_AddrPortFrom(L *lua.LState) int {
	var arg1 netip.Addr
	if value := LuaValueToAddr(L, L.Get(1)); value != nil {
		arg1 = *value
	}
	var arg2 = (uint16)(lua.LVAsNumber(L.Get(2)))

	result1 := netip.AddrPortFrom(arg1, arg2)

	var lresult1 = AddrPortToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_IPv4Unspecified(L *lua.LState) int {

	result1 := netip.IPv4Unspecified()

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_IPv6LinkLocalAllNodes(L *lua.LState) int {

	result1 := netip.IPv6LinkLocalAllNodes()

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_IPv6LinkLocalAllRouters(L *lua.LState) int {

	result1 := netip.IPv6LinkLocalAllRouters()

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_IPv6Loopback(L *lua.LState) int {

	result1 := netip.IPv6Loopback()

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_IPv6Unspecified(L *lua.LState) int {

	result1 := netip.IPv6Unspecified()

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MustParseAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := netip.MustParseAddr(arg1)

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MustParseAddrPort(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := netip.MustParseAddrPort(arg1)

	var lresult1 = AddrPortToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_MustParsePrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := netip.MustParsePrefix(arg1)

	var lresult1 = PrefixToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_ParseAddr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := netip.ParseAddr(arg1)

	var lresult1 = AddrToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseAddrPort(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := netip.ParseAddrPort(arg1)

	var lresult1 = AddrPortToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParsePrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := netip.ParsePrefix(arg1)

	var lresult1 = PrefixToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_PrefixFrom(L *lua.LState) int {
	var arg1 netip.Addr
	if value := LuaValueToAddr(L, L.Get(1)); value != nil {
		arg1 = *value
	}
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := netip.PrefixFrom(arg1, arg2)

	var lresult1 = PrefixToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("netip") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("AddrFrom16", L.NewFunction(lua_AddrFrom16))
	tb.RawSetString("AddrFrom4", L.NewFunction(lua_AddrFrom4))
	tb.RawSetString("AddrFromSlice", L.NewFunction(lua_AddrFromSlice))
	tb.RawSetString("AddrPortFrom", L.NewFunction(lua_AddrPortFrom))
	tb.RawSetString("IPv4Unspecified", L.NewFunction(lua_IPv4Unspecified))
	tb.RawSetString("IPv6LinkLocalAllNodes", L.NewFunction(lua_IPv6LinkLocalAllNodes))
	tb.RawSetString("IPv6LinkLocalAllRouters", L.NewFunction(lua_IPv6LinkLocalAllRouters))
	tb.RawSetString("IPv6Loopback", L.NewFunction(lua_IPv6Loopback))
	tb.RawSetString("IPv6Unspecified", L.NewFunction(lua_IPv6Unspecified))
	tb.RawSetString("MustParseAddr", L.NewFunction(lua_MustParseAddr))
	tb.RawSetString("MustParseAddrPort", L.NewFunction(lua_MustParseAddrPort))
	tb.RawSetString("MustParsePrefix", L.NewFunction(lua_MustParsePrefix))
	tb.RawSetString("ParseAddr", L.NewFunction(lua_ParseAddr))
	tb.RawSetString("ParseAddrPort", L.NewFunction(lua_ParseAddrPort))
	tb.RawSetString("ParsePrefix", L.NewFunction(lua_ParsePrefix))
	tb.RawSetString("PrefixFrom", L.NewFunction(lua_PrefixFrom))

	// 注册所有类型
	registerAddr(L, tb)
	registerAddrPort(L, tb)
	registerPrefix(L, tb)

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
//	local mypkg = require("netip")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
