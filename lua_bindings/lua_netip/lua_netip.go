package lua_netip

import (
	"luacodegenerator/pkg/converter"
	"net/netip"

	lua "github.com/yuin/gopher-lua"
)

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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*netip.Addr)
	if !ok {
		L.ArgError(1, "is not '*netip.Addr'")
		return nil
	}
	return obj
}

// AddrToLuaValue 将 Go *netip.Addr 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrToLuaValue(L *lua.LState, obj *netip.Addr) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "netip.Addr")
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

// registerAddr 注册 Addr 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddr(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("netip.Addr")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToAddr(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "IsValid":
				L.Push(L.NewFunction(lua_Addr_IsValid))
				return 1
			case "BitLen":
				L.Push(L.NewFunction(lua_Addr_BitLen))
				return 1
			case "Zone":
				L.Push(L.NewFunction(lua_Addr_Zone))
				return 1
			case "Compare":
				L.Push(L.NewFunction(lua_Addr_Compare))
				return 1
			case "Less":
				L.Push(L.NewFunction(lua_Addr_Less))
				return 1
			case "Is4":
				L.Push(L.NewFunction(lua_Addr_Is4))
				return 1
			case "Is4In6":
				L.Push(L.NewFunction(lua_Addr_Is4In6))
				return 1
			case "Is6":
				L.Push(L.NewFunction(lua_Addr_Is6))
				return 1
			case "Unmap":
				L.Push(L.NewFunction(lua_Addr_Unmap))
				return 1
			case "WithZone":
				L.Push(L.NewFunction(lua_Addr_WithZone))
				return 1
			case "IsLinkLocalUnicast":
				L.Push(L.NewFunction(lua_Addr_IsLinkLocalUnicast))
				return 1
			case "IsLoopback":
				L.Push(L.NewFunction(lua_Addr_IsLoopback))
				return 1
			case "IsMulticast":
				L.Push(L.NewFunction(lua_Addr_IsMulticast))
				return 1
			case "IsInterfaceLocalMulticast":
				L.Push(L.NewFunction(lua_Addr_IsInterfaceLocalMulticast))
				return 1
			case "IsLinkLocalMulticast":
				L.Push(L.NewFunction(lua_Addr_IsLinkLocalMulticast))
				return 1
			case "IsGlobalUnicast":
				L.Push(L.NewFunction(lua_Addr_IsGlobalUnicast))
				return 1
			case "IsPrivate":
				L.Push(L.NewFunction(lua_Addr_IsPrivate))
				return 1
			case "IsUnspecified":
				L.Push(L.NewFunction(lua_Addr_IsUnspecified))
				return 1
			case "Prefix":
				L.Push(L.NewFunction(lua_Addr_Prefix))
				return 1
			case "As16":
				L.Push(L.NewFunction(lua_Addr_As16))
				return 1
			case "As4":
				L.Push(L.NewFunction(lua_Addr_As4))
				return 1
			case "AsSlice":
				L.Push(L.NewFunction(lua_Addr_AsSlice))
				return 1
			case "Next":
				L.Push(L.NewFunction(lua_Addr_Next))
				return 1
			case "Prev":
				L.Push(L.NewFunction(lua_Addr_Prev))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Addr_String))
				return 1
			case "AppendTo":
				L.Push(L.NewFunction(lua_Addr_AppendTo))
				return 1
			case "StringExpanded":
				L.Push(L.NewFunction(lua_Addr_StringExpanded))
				return 1
			case "AppendText":
				L.Push(L.NewFunction(lua_Addr_AppendText))
				return 1
			case "MarshalText":
				L.Push(L.NewFunction(lua_Addr_MarshalText))
				return 1
			case "UnmarshalText":
				L.Push(L.NewFunction(lua_Addr_UnmarshalText))
				return 1
			case "AppendBinary":
				L.Push(L.NewFunction(lua_Addr_AppendBinary))
				return 1
			case "MarshalBinary":
				L.Push(L.NewFunction(lua_Addr_MarshalBinary))
				return 1
			case "UnmarshalBinary":
				L.Push(L.NewFunction(lua_Addr_UnmarshalBinary))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToAddr(L, L.Get(1))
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
	creatorFunc := func() *netip.Addr { return new(netip.Addr) }
	convertFunc := AddrToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Addr"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*netip.AddrPort)
	if !ok {
		L.ArgError(1, "is not '*netip.AddrPort'")
		return nil
	}
	return obj
}

// AddrPortToLuaValue 将 Go *netip.AddrPort 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func AddrPortToLuaValue(L *lua.LState, obj *netip.AddrPort) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "netip.AddrPort")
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

// registerAddrPort 注册 AddrPort 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerAddrPort(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("netip.AddrPort")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToAddrPort(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Addr":
				L.Push(L.NewFunction(lua_AddrPort_Addr))
				return 1
			case "Port":
				L.Push(L.NewFunction(lua_AddrPort_Port))
				return 1
			case "IsValid":
				L.Push(L.NewFunction(lua_AddrPort_IsValid))
				return 1
			case "Compare":
				L.Push(L.NewFunction(lua_AddrPort_Compare))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_AddrPort_String))
				return 1
			case "AppendTo":
				L.Push(L.NewFunction(lua_AddrPort_AppendTo))
				return 1
			case "AppendText":
				L.Push(L.NewFunction(lua_AddrPort_AppendText))
				return 1
			case "MarshalText":
				L.Push(L.NewFunction(lua_AddrPort_MarshalText))
				return 1
			case "UnmarshalText":
				L.Push(L.NewFunction(lua_AddrPort_UnmarshalText))
				return 1
			case "AppendBinary":
				L.Push(L.NewFunction(lua_AddrPort_AppendBinary))
				return 1
			case "MarshalBinary":
				L.Push(L.NewFunction(lua_AddrPort_MarshalBinary))
				return 1
			case "UnmarshalBinary":
				L.Push(L.NewFunction(lua_AddrPort_UnmarshalBinary))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToAddrPort(L, L.Get(1))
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
	creatorFunc := func() *netip.AddrPort { return new(netip.AddrPort) }
	convertFunc := AddrPortToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("AddrPort"))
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
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*netip.Prefix)
	if !ok {
		L.ArgError(1, "is not '*netip.Prefix'")
		return nil
	}
	return obj
}

// PrefixToLuaValue 将 Go *netip.Prefix 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PrefixToLuaValue(L *lua.LState, obj *netip.Prefix) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "netip.Prefix")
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

// registerPrefix 注册 Prefix 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPrefix(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("netip.Prefix")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPrefix(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Addr":
				L.Push(L.NewFunction(lua_Prefix_Addr))
				return 1
			case "Bits":
				L.Push(L.NewFunction(lua_Prefix_Bits))
				return 1
			case "IsValid":
				L.Push(L.NewFunction(lua_Prefix_IsValid))
				return 1
			case "IsSingleIP":
				L.Push(L.NewFunction(lua_Prefix_IsSingleIP))
				return 1
			case "Masked":
				L.Push(L.NewFunction(lua_Prefix_Masked))
				return 1
			case "Contains":
				L.Push(L.NewFunction(lua_Prefix_Contains))
				return 1
			case "Overlaps":
				L.Push(L.NewFunction(lua_Prefix_Overlaps))
				return 1
			case "AppendTo":
				L.Push(L.NewFunction(lua_Prefix_AppendTo))
				return 1
			case "AppendText":
				L.Push(L.NewFunction(lua_Prefix_AppendText))
				return 1
			case "MarshalText":
				L.Push(L.NewFunction(lua_Prefix_MarshalText))
				return 1
			case "UnmarshalText":
				L.Push(L.NewFunction(lua_Prefix_UnmarshalText))
				return 1
			case "AppendBinary":
				L.Push(L.NewFunction(lua_Prefix_AppendBinary))
				return 1
			case "MarshalBinary":
				L.Push(L.NewFunction(lua_Prefix_MarshalBinary))
				return 1
			case "UnmarshalBinary":
				L.Push(L.NewFunction(lua_Prefix_UnmarshalBinary))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_Prefix_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToPrefix(L, L.Get(1))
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
	creatorFunc := func() *netip.Prefix { return new(netip.Prefix) }
	convertFunc := PrefixToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Prefix"))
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
