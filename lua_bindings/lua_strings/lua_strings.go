package lua_strings

import (
	"io"
	"luacodegenerator/pkg/converter"
	"strings"
	"unicode"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "strings"

// ============================================================
//
// # Builder - Lua 类型绑定
//
// ============================================================

// Go 类型: *strings.Builder
// Lua 类型: Builder
// Metatable 名称: strings.Builder
// LuaValueToBuilder 将 Lua 值转换为 Go *strings.Builder 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *strings.Builder: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToBuilder(L *lua.LState, lv lua.LValue) *strings.Builder {
	return converter.LuaValueToGoGeneric[*strings.Builder](L, lv)
}

// BuilderToLuaValue 将 Go *strings.Builder 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func BuilderToLuaValue(L *lua.LState, obj *strings.Builder) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Builder_Cap(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {

		result1 := obj.Cap()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Cap'")
	return 0
}

func lua_Builder_Grow(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Grow(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Grow'")
	return 0
}

func lua_Builder_Len(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Builder_Reset(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {

		obj.Reset()

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Builder_String(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Builder_Write(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {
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

func lua_Builder_WriteByte(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

		result1 := obj.WriteByte(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'WriteByte'")
	return 0
}

func lua_Builder_WriteRune(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.WriteRune(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteRune'")
	return 0
}

func lua_Builder_WriteString(L *lua.LState) int {
	if obj := LuaValueToBuilder(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.WriteString(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteString'")
	return 0
}

// registerBuilder 注册 Builder 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerBuilder(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*strings.Builder](L)
	L.SetField(mt, "__metatable", lua.LString("strings.Builder"))
	getter := map[string]func(L *lua.LState, obj *strings.Builder) lua.LValue{
		"Cap":         func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_Cap) },
		"Grow":        func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_Grow) },
		"Len":         func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_Len) },
		"Reset":       func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_Reset) },
		"String":      func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_String) },
		"Write":       func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_Write) },
		"WriteByte":   func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_WriteByte) },
		"WriteRune":   func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_WriteRune) },
		"WriteString": func(L *lua.LState, obj *strings.Builder) lua.LValue { return L.NewFunction(lua_Builder_WriteString) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToBuilder)))

	setter := map[string]func(L *lua.LState, obj *strings.Builder, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToBuilder)))

	// 注册构造方法
	creatorFunc := func() *strings.Builder { return new(strings.Builder) }
	convertFunc := BuilderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Builder"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*strings.Builder](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Builder", tb)
}

// ============================================================
//
// # Reader - Lua 类型绑定
//
// ============================================================

// Go 类型: *strings.Reader
// Lua 类型: Reader
// Metatable 名称: strings.Reader
// LuaValueToReader 将 Lua 值转换为 Go *strings.Reader 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *strings.Reader: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReader(L *lua.LState, lv lua.LValue) *strings.Reader {
	return converter.LuaValueToGoGeneric[*strings.Reader](L, lv)
}

// ReaderToLuaValue 将 Go *strings.Reader 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReaderToLuaValue(L *lua.LState, obj *strings.Reader) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Reader_Len(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_Reader_Read(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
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

func lua_Reader_ReadAt(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.ReadAt(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadAt'")
	return 0
}

func lua_Reader_ReadByte(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ReadByte()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadByte'")
	return 0
}

func lua_Reader_ReadRune(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.ReadRune()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadRune'")
	return 0
}

func lua_Reader_Reset(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		obj.Reset(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Reader_Seek(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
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

func lua_Reader_Size(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_Reader_UnreadByte(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadByte()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadByte'")
	return 0
}

func lua_Reader_UnreadRune(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadRune()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadRune'")
	return 0
}

func lua_Reader_WriteTo(L *lua.LState) int {
	if obj := LuaValueToReader(L, L.Get(1)); obj != nil {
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

// registerReader 注册 Reader 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReader(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*strings.Reader](L)
	L.SetField(mt, "__metatable", lua.LString("strings.Reader"))
	getter := map[string]func(L *lua.LState, obj *strings.Reader) lua.LValue{
		"Len":        func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_Len) },
		"Read":       func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_Read) },
		"ReadAt":     func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadAt) },
		"ReadByte":   func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadByte) },
		"ReadRune":   func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_ReadRune) },
		"Reset":      func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_Reset) },
		"Seek":       func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_Seek) },
		"Size":       func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_Size) },
		"UnreadByte": func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_UnreadByte) },
		"UnreadRune": func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_UnreadRune) },
		"WriteTo":    func(L *lua.LState, obj *strings.Reader) lua.LValue { return L.NewFunction(lua_Reader_WriteTo) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReader)))

	setter := map[string]func(L *lua.LState, obj *strings.Reader, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReader)))

	// 注册构造方法
	creatorFunc := func() *strings.Reader { return new(strings.Reader) }
	convertFunc := ReaderToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Reader"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*strings.Reader](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Reader", tb)
}

// ============================================================
//
// # Replacer - Lua 类型绑定
//
// ============================================================

// Go 类型: *strings.Replacer
// Lua 类型: Replacer
// Metatable 名称: strings.Replacer
// LuaValueToReplacer 将 Lua 值转换为 Go *strings.Replacer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *strings.Replacer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToReplacer(L *lua.LState, lv lua.LValue) *strings.Replacer {
	return converter.LuaValueToGoGeneric[*strings.Replacer](L, lv)
}

// ReplacerToLuaValue 将 Go *strings.Replacer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ReplacerToLuaValue(L *lua.LState, obj *strings.Replacer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Replacer_Replace(L *lua.LState) int {
	if obj := LuaValueToReplacer(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Replace(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Replace'")
	return 0
}

func lua_Replacer_WriteString(L *lua.LState) int {
	if obj := LuaValueToReplacer(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Writer](L, L.Get(2))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.WriteString(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'WriteString'")
	return 0
}

// registerReplacer 注册 Replacer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerReplacer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*strings.Replacer](L)
	L.SetField(mt, "__metatable", lua.LString("strings.Replacer"))
	getter := map[string]func(L *lua.LState, obj *strings.Replacer) lua.LValue{
		"Replace":     func(L *lua.LState, obj *strings.Replacer) lua.LValue { return L.NewFunction(lua_Replacer_Replace) },
		"WriteString": func(L *lua.LState, obj *strings.Replacer) lua.LValue { return L.NewFunction(lua_Replacer_WriteString) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToReplacer)))

	setter := map[string]func(L *lua.LState, obj *strings.Replacer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToReplacer)))

	// 注册构造方法
	creatorFunc := func() *strings.Replacer { return new(strings.Replacer) }
	convertFunc := ReplacerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Replacer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*strings.Replacer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Replacer", tb)
}

func lua_Clone(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.Clone(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Compare(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Compare(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Contains(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Contains(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsAny(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.ContainsAny(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.ContainsFunc(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_ContainsRune(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := strings.ContainsRune(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Count(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Count(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Cut(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2, result3 := strings.Cut(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LString(result2)
	L.Push(lresult2)
	var lresult3 = lua.LBool(result3)
	L.Push(lresult3)
	return 3
}

func lua_CutPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := strings.CutPrefix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_CutSuffix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := strings.CutSuffix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	return 2
}

func lua_EqualFold(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.EqualFold(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Fields(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.Fields(arg1)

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

func lua_FieldsFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.FieldsFunc(arg1, arg2)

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

func lua_FieldsFuncSeq(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.FieldsFuncSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(string) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_FieldsSeq(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.FieldsSeq(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(string) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_HasPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.HasPrefix(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_HasSuffix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.HasSuffix(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Index(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Index(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexAny(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.IndexAny(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexByte(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

	result1 := strings.IndexByte(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.IndexFunc(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IndexRune(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := strings.IndexRune(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Join(L *lua.LState) int {
	var arg1 = []string{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Join(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndex(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.LastIndex(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexAny(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.LastIndexAny(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexByte(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoGeneric[byte](L, L.Get(2))

	result1 := strings.LastIndexByte(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LastIndexFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.LastIndexFunc(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Lines(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.Lines(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(string) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_Map(L *lua.LState) int {
	var arg1 func(rune) rune
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg1 = func(a1 rune) rune {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (rune)(lua.LVAsNumber(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Map(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewReader(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.NewReader(arg1)

	var lresult1 = ReaderToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewReplacer(L *lua.LState) int {
	var arg1 = []string{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg1 = append(arg1, gv)
	}

	result1 := strings.NewReplacer(arg1...)

	var lresult1 = ReplacerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Repeat(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := strings.Repeat(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Replace(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))

	result1 := strings.Replace(arg1, arg2, arg3, arg4)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ReplaceAll(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := strings.ReplaceAll(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Split(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Split(arg1, arg2)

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

func lua_SplitAfter(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.SplitAfter(arg1, arg2)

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

func lua_SplitAfterN(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := strings.SplitAfterN(arg1, arg2, arg3)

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

func lua_SplitAfterSeq(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.SplitAfterSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(string) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_SplitN(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := strings.SplitN(arg1, arg2, arg3)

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

func lua_SplitSeq(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.SplitSeq(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {
		var arg1 func(string) bool
		if value, ok := (L.Get(1)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 string) bool {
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
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1(arg1)

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_Title(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.Title(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLower(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.ToLower(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLowerSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.ToLowerSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitle(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.ToTitle(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitleSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.ToTitleSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpper(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.ToUpper(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpperSpecial(L *lua.LState) int {
	var arg1 = []unicode.CaseRange{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := converter.LuaValueToGoGeneric[*unicode.CaseRange](L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.ToUpperSpecial(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToValidUTF8(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.ToValidUTF8(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Trim(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.Trim(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.TrimFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimLeft(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.TrimLeft(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimLeftFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.TrimLeftFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.TrimPrefix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimRight(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.TrimRight(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimRightFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 func(rune) bool
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 rune) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LNumber(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}

	result1 := strings.TrimRightFunc(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimSpace(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strings.TrimSpace(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_TrimSuffix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strings.TrimSuffix(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("strings") 时执行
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
	tb.RawSetString("Clone", L.NewFunction(lua_Clone))
	tb.RawSetString("Compare", L.NewFunction(lua_Compare))
	tb.RawSetString("Contains", L.NewFunction(lua_Contains))
	tb.RawSetString("ContainsAny", L.NewFunction(lua_ContainsAny))
	tb.RawSetString("ContainsFunc", L.NewFunction(lua_ContainsFunc))
	tb.RawSetString("ContainsRune", L.NewFunction(lua_ContainsRune))
	tb.RawSetString("Count", L.NewFunction(lua_Count))
	tb.RawSetString("Cut", L.NewFunction(lua_Cut))
	tb.RawSetString("CutPrefix", L.NewFunction(lua_CutPrefix))
	tb.RawSetString("CutSuffix", L.NewFunction(lua_CutSuffix))
	tb.RawSetString("EqualFold", L.NewFunction(lua_EqualFold))
	tb.RawSetString("Fields", L.NewFunction(lua_Fields))
	tb.RawSetString("FieldsFunc", L.NewFunction(lua_FieldsFunc))
	tb.RawSetString("FieldsFuncSeq", L.NewFunction(lua_FieldsFuncSeq))
	tb.RawSetString("FieldsSeq", L.NewFunction(lua_FieldsSeq))
	tb.RawSetString("HasPrefix", L.NewFunction(lua_HasPrefix))
	tb.RawSetString("HasSuffix", L.NewFunction(lua_HasSuffix))
	tb.RawSetString("Index", L.NewFunction(lua_Index))
	tb.RawSetString("IndexAny", L.NewFunction(lua_IndexAny))
	tb.RawSetString("IndexByte", L.NewFunction(lua_IndexByte))
	tb.RawSetString("IndexFunc", L.NewFunction(lua_IndexFunc))
	tb.RawSetString("IndexRune", L.NewFunction(lua_IndexRune))
	tb.RawSetString("Join", L.NewFunction(lua_Join))
	tb.RawSetString("LastIndex", L.NewFunction(lua_LastIndex))
	tb.RawSetString("LastIndexAny", L.NewFunction(lua_LastIndexAny))
	tb.RawSetString("LastIndexByte", L.NewFunction(lua_LastIndexByte))
	tb.RawSetString("LastIndexFunc", L.NewFunction(lua_LastIndexFunc))
	tb.RawSetString("Lines", L.NewFunction(lua_Lines))
	tb.RawSetString("Map", L.NewFunction(lua_Map))
	tb.RawSetString("NewReader", L.NewFunction(lua_NewReader))
	tb.RawSetString("NewReplacer", L.NewFunction(lua_NewReplacer))
	tb.RawSetString("Repeat", L.NewFunction(lua_Repeat))
	tb.RawSetString("Replace", L.NewFunction(lua_Replace))
	tb.RawSetString("ReplaceAll", L.NewFunction(lua_ReplaceAll))
	tb.RawSetString("Split", L.NewFunction(lua_Split))
	tb.RawSetString("SplitAfter", L.NewFunction(lua_SplitAfter))
	tb.RawSetString("SplitAfterN", L.NewFunction(lua_SplitAfterN))
	tb.RawSetString("SplitAfterSeq", L.NewFunction(lua_SplitAfterSeq))
	tb.RawSetString("SplitN", L.NewFunction(lua_SplitN))
	tb.RawSetString("SplitSeq", L.NewFunction(lua_SplitSeq))
	tb.RawSetString("Title", L.NewFunction(lua_Title))
	tb.RawSetString("ToLower", L.NewFunction(lua_ToLower))
	tb.RawSetString("ToLowerSpecial", L.NewFunction(lua_ToLowerSpecial))
	tb.RawSetString("ToTitle", L.NewFunction(lua_ToTitle))
	tb.RawSetString("ToTitleSpecial", L.NewFunction(lua_ToTitleSpecial))
	tb.RawSetString("ToUpper", L.NewFunction(lua_ToUpper))
	tb.RawSetString("ToUpperSpecial", L.NewFunction(lua_ToUpperSpecial))
	tb.RawSetString("ToValidUTF8", L.NewFunction(lua_ToValidUTF8))
	tb.RawSetString("Trim", L.NewFunction(lua_Trim))
	tb.RawSetString("TrimFunc", L.NewFunction(lua_TrimFunc))
	tb.RawSetString("TrimLeft", L.NewFunction(lua_TrimLeft))
	tb.RawSetString("TrimLeftFunc", L.NewFunction(lua_TrimLeftFunc))
	tb.RawSetString("TrimPrefix", L.NewFunction(lua_TrimPrefix))
	tb.RawSetString("TrimRight", L.NewFunction(lua_TrimRight))
	tb.RawSetString("TrimRightFunc", L.NewFunction(lua_TrimRightFunc))
	tb.RawSetString("TrimSpace", L.NewFunction(lua_TrimSpace))
	tb.RawSetString("TrimSuffix", L.NewFunction(lua_TrimSuffix))

	// 注册所有类型
	registerBuilder(L, tb)
	registerReader(L, tb)
	registerReplacer(L, tb)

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
//	local mypkg = require("strings")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
