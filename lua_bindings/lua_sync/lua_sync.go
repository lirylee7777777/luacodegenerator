package lua_sync

import (
	"luacodegenerator/pkg/converter"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "sync"

// ============================================================
//
// # Cond - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.Cond
// Lua 类型: Cond
// Metatable 名称: sync.Cond
// LuaValueToCond 将 Lua 值转换为 Go *sync.Cond 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.Cond: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCond(L *lua.LState, lv lua.LValue) *sync.Cond {
	return converter.LuaValueToGoGeneric[*sync.Cond](L, lv)
}

// CondToLuaValue 将 Go *sync.Cond 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CondToLuaValue(L *lua.LState, obj *sync.Cond) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Cond_L_getter 获取 Cond.L 字段值
// Lua 用法: local value = obj.L
func lua_Cond_L_getter(L *lua.LState, obj *sync.Cond) lua.LValue {
	var _L = LockerToLuaValue(L, obj.L)
	return _L
}

// lua_Cond_L_setter 设置 Cond.L 字段值
// Lua 用法: obj.L = value
func lua_Cond_L_setter(L *lua.LState, obj *sync.Cond, index int) int {
	var _L sync.Locker
	if value := LuaValueToLocker(L, L.Get(index)); value != nil {
		_L = value
	}
	obj.L = _L
	return 0
}

func lua_Cond_Broadcast(L *lua.LState) int {
	if obj := LuaValueToCond(L, L.Get(1)); obj != nil {

		obj.Broadcast()

		return 0
	}
	L.ArgError(1, "does not 'Broadcast'")
	return 0
}

func lua_Cond_Signal(L *lua.LState) int {
	if obj := LuaValueToCond(L, L.Get(1)); obj != nil {

		obj.Signal()

		return 0
	}
	L.ArgError(1, "does not 'Signal'")
	return 0
}

func lua_Cond_Wait(L *lua.LState) int {
	if obj := LuaValueToCond(L, L.Get(1)); obj != nil {

		obj.Wait()

		return 0
	}
	L.ArgError(1, "does not 'Wait'")
	return 0
}

// registerCond 注册 Cond 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCond(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.Cond](L)
	L.SetField(mt, "__name", lua.LString("sync.Cond"))
	getter := map[string]func(L *lua.LState, obj *sync.Cond) lua.LValue{
		"L":         lua_Cond_L_getter,
		"Broadcast": func(L *lua.LState, obj *sync.Cond) lua.LValue { return L.NewFunction(lua_Cond_Broadcast) },
		"Signal":    func(L *lua.LState, obj *sync.Cond) lua.LValue { return L.NewFunction(lua_Cond_Signal) },
		"Wait":      func(L *lua.LState, obj *sync.Cond) lua.LValue { return L.NewFunction(lua_Cond_Wait) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCond)))

	setter := map[string]func(L *lua.LState, obj *sync.Cond, idx int) int{
		"L": lua_Cond_L_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCond)))

	// 注册构造方法
	creatorFunc := func() *sync.Cond { return new(sync.Cond) }
	convertFunc := CondToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Cond"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.Cond](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Cond", tb)
}

// ============================================================
//
// # Locker - Lua 类型绑定
//
// ============================================================

// Go 类型: sync.Locker
// Lua 类型: Locker
// Metatable 名称: sync.Locker
// LuaValueToLocker 将 Lua 值转换为 Go sync.Locker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - sync.Locker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLocker(L *lua.LState, lv lua.LValue) sync.Locker {
	return converter.LuaValueToGoGeneric[sync.Locker](L, lv)
}

// LockerToLuaValue 将 Go sync.Locker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LockerToLuaValue(L *lua.LState, obj sync.Locker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Locker_Lock(L *lua.LState) int {
	if obj := LuaValueToLocker(L, L.Get(1)); obj != nil {

		obj.Lock()

		return 0
	}
	L.ArgError(1, "does not 'Lock'")
	return 0
}

func lua_Locker_Unlock(L *lua.LState) int {
	if obj := LuaValueToLocker(L, L.Get(1)); obj != nil {

		obj.Unlock()

		return 0
	}
	L.ArgError(1, "does not 'Unlock'")
	return 0
}

// registerLocker 注册 Locker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLocker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[sync.Locker](L)
	L.SetField(mt, "__name", lua.LString("sync.Locker"))
	getter := map[string]func(L *lua.LState, obj sync.Locker) lua.LValue{
		"Lock":   func(L *lua.LState, obj sync.Locker) lua.LValue { return L.NewFunction(lua_Locker_Lock) },
		"Unlock": func(L *lua.LState, obj sync.Locker) lua.LValue { return L.NewFunction(lua_Locker_Unlock) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLocker)))

	setter := map[string]func(L *lua.LState, obj sync.Locker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLocker)))

	// 注册构造方法
	creatorFunc := func() sync.Locker { return nil }
	convertFunc := LockerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Locker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[sync.Locker](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Locker", tb)
}

// ============================================================
//
// # Map - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.Map
// Lua 类型: Map
// Metatable 名称: sync.Map
// LuaValueToMap 将 Lua 值转换为 Go *sync.Map 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.Map: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMap(L *lua.LState, lv lua.LValue) *sync.Map {
	return converter.LuaValueToGoGeneric[*sync.Map](L, lv)
}

// MapToLuaValue 将 Go *sync.Map 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MapToLuaValue(L *lua.LState, obj *sync.Map) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Map_Clear(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {

		obj.Clear()

		return 0
	}
	L.ArgError(1, "does not 'Clear'")
	return 0
}

func lua_Map_CompareAndDelete(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))

		result1 := obj.CompareAndDelete(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CompareAndDelete'")
	return 0
}

func lua_Map_CompareAndSwap(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))
		var arg3 = converter.LuaValueToGoAny(L, L.Get(4))

		result1 := obj.CompareAndSwap(arg1, arg2, arg3)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CompareAndSwap'")
	return 0
}

func lua_Map_Delete(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		obj.Delete(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Delete'")
	return 0
}

func lua_Map_Load(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		result1, result2 := obj.Load(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Load'")
	return 0
}

func lua_Map_LoadAndDelete(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		result1, result2 := obj.LoadAndDelete(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LoadAndDelete'")
	return 0
}

func lua_Map_LoadOrStore(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))

		result1, result2 := obj.LoadOrStore(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LoadOrStore'")
	return 0
}

func lua_Map_Range(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 func(any, any) bool
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 any, a2 any) bool {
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
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		obj.Range(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Range'")
	return 0
}

func lua_Map_Store(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))

		obj.Store(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Store'")
	return 0
}

func lua_Map_Swap(L *lua.LState) int {
	if obj := LuaValueToMap(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3))

		result1, result2 := obj.Swap(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Swap'")
	return 0
}

// registerMap 注册 Map 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMap(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.Map](L)
	L.SetField(mt, "__name", lua.LString("sync.Map"))
	getter := map[string]func(L *lua.LState, obj *sync.Map) lua.LValue{
		"Clear":            func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Clear) },
		"CompareAndDelete": func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_CompareAndDelete) },
		"CompareAndSwap":   func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_CompareAndSwap) },
		"Delete":           func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Delete) },
		"Load":             func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Load) },
		"LoadAndDelete":    func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_LoadAndDelete) },
		"LoadOrStore":      func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_LoadOrStore) },
		"Range":            func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Range) },
		"Store":            func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Store) },
		"Swap":             func(L *lua.LState, obj *sync.Map) lua.LValue { return L.NewFunction(lua_Map_Swap) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMap)))

	setter := map[string]func(L *lua.LState, obj *sync.Map, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMap)))

	// 注册构造方法
	creatorFunc := func() *sync.Map { return new(sync.Map) }
	convertFunc := MapToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Map"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.Map](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Map", tb)
}

// ============================================================
//
// # Mutex - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.Mutex
// Lua 类型: Mutex
// Metatable 名称: sync.Mutex
// LuaValueToMutex 将 Lua 值转换为 Go *sync.Mutex 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.Mutex: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMutex(L *lua.LState, lv lua.LValue) *sync.Mutex {
	return converter.LuaValueToGoGeneric[*sync.Mutex](L, lv)
}

// MutexToLuaValue 将 Go *sync.Mutex 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MutexToLuaValue(L *lua.LState, obj *sync.Mutex) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Mutex_Lock(L *lua.LState) int {
	if obj := LuaValueToMutex(L, L.Get(1)); obj != nil {

		obj.Lock()

		return 0
	}
	L.ArgError(1, "does not 'Lock'")
	return 0
}

func lua_Mutex_TryLock(L *lua.LState) int {
	if obj := LuaValueToMutex(L, L.Get(1)); obj != nil {

		result1 := obj.TryLock()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TryLock'")
	return 0
}

func lua_Mutex_Unlock(L *lua.LState) int {
	if obj := LuaValueToMutex(L, L.Get(1)); obj != nil {

		obj.Unlock()

		return 0
	}
	L.ArgError(1, "does not 'Unlock'")
	return 0
}

// registerMutex 注册 Mutex 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMutex(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.Mutex](L)
	L.SetField(mt, "__name", lua.LString("sync.Mutex"))
	getter := map[string]func(L *lua.LState, obj *sync.Mutex) lua.LValue{
		"Lock":    func(L *lua.LState, obj *sync.Mutex) lua.LValue { return L.NewFunction(lua_Mutex_Lock) },
		"TryLock": func(L *lua.LState, obj *sync.Mutex) lua.LValue { return L.NewFunction(lua_Mutex_TryLock) },
		"Unlock":  func(L *lua.LState, obj *sync.Mutex) lua.LValue { return L.NewFunction(lua_Mutex_Unlock) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMutex)))

	setter := map[string]func(L *lua.LState, obj *sync.Mutex, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMutex)))

	// 注册构造方法
	creatorFunc := func() *sync.Mutex { return new(sync.Mutex) }
	convertFunc := MutexToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Mutex"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.Mutex](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Mutex", tb)
}

// ============================================================
//
// # Once - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.Once
// Lua 类型: Once
// Metatable 名称: sync.Once
// LuaValueToOnce 将 Lua 值转换为 Go *sync.Once 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.Once: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToOnce(L *lua.LState, lv lua.LValue) *sync.Once {
	return converter.LuaValueToGoGeneric[*sync.Once](L, lv)
}

// OnceToLuaValue 将 Go *sync.Once 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OnceToLuaValue(L *lua.LState, obj *sync.Once) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Once_Do(L *lua.LState) int {
	if obj := LuaValueToOnce(L, L.Get(1)); obj != nil {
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

		obj.Do(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Do'")
	return 0
}

// registerOnce 注册 Once 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOnce(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.Once](L)
	L.SetField(mt, "__name", lua.LString("sync.Once"))
	getter := map[string]func(L *lua.LState, obj *sync.Once) lua.LValue{
		"Do": func(L *lua.LState, obj *sync.Once) lua.LValue { return L.NewFunction(lua_Once_Do) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToOnce)))

	setter := map[string]func(L *lua.LState, obj *sync.Once, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToOnce)))

	// 注册构造方法
	creatorFunc := func() *sync.Once { return new(sync.Once) }
	convertFunc := OnceToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Once"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.Once](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Once", tb)
}

// ============================================================
//
// # Pool - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.Pool
// Lua 类型: Pool
// Metatable 名称: sync.Pool
// LuaValueToPool 将 Lua 值转换为 Go *sync.Pool 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.Pool: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToPool(L *lua.LState, lv lua.LValue) *sync.Pool {
	return converter.LuaValueToGoGeneric[*sync.Pool](L, lv)
}

// PoolToLuaValue 将 Go *sync.Pool 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PoolToLuaValue(L *lua.LState, obj *sync.Pool) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Pool_New_getter 获取 Pool.New 字段值
// Lua 用法: local value = obj.New
func lua_Pool_New_getter(L *lua.LState, obj *sync.Pool) lua.LValue {
	var New = L.NewFunction(func(L *lua.LState) int {

		result1 := obj.New()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	return New
}

// lua_Pool_New_setter 设置 Pool.New 字段值
// Lua 用法: obj.New = value
func lua_Pool_New_setter(L *lua.LState, obj *sync.Pool, index int) int {
	var New func() any
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		New = func() any {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}
	obj.New = New
	return 0
}

func lua_Pool_Get(L *lua.LState) int {
	if obj := LuaValueToPool(L, L.Get(1)); obj != nil {

		result1 := obj.Get()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_Pool_Put(L *lua.LState) int {
	if obj := LuaValueToPool(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		obj.Put(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Put'")
	return 0
}

// registerPool 注册 Pool 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerPool(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.Pool](L)
	L.SetField(mt, "__name", lua.LString("sync.Pool"))
	getter := map[string]func(L *lua.LState, obj *sync.Pool) lua.LValue{
		"New": lua_Pool_New_getter,
		"Get": func(L *lua.LState, obj *sync.Pool) lua.LValue { return L.NewFunction(lua_Pool_Get) },
		"Put": func(L *lua.LState, obj *sync.Pool) lua.LValue { return L.NewFunction(lua_Pool_Put) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToPool)))

	setter := map[string]func(L *lua.LState, obj *sync.Pool, idx int) int{
		"New": lua_Pool_New_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToPool)))

	// 注册构造方法
	creatorFunc := func() *sync.Pool { return new(sync.Pool) }
	convertFunc := PoolToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Pool"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.Pool](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Pool", tb)
}

// ============================================================
//
// # RWMutex - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.RWMutex
// Lua 类型: RWMutex
// Metatable 名称: sync.RWMutex
// LuaValueToRWMutex 将 Lua 值转换为 Go *sync.RWMutex 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.RWMutex: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRWMutex(L *lua.LState, lv lua.LValue) *sync.RWMutex {
	return converter.LuaValueToGoGeneric[*sync.RWMutex](L, lv)
}

// RWMutexToLuaValue 将 Go *sync.RWMutex 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RWMutexToLuaValue(L *lua.LState, obj *sync.RWMutex) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_RWMutex_Lock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		obj.Lock()

		return 0
	}
	L.ArgError(1, "does not 'Lock'")
	return 0
}

func lua_RWMutex_RLock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		obj.RLock()

		return 0
	}
	L.ArgError(1, "does not 'RLock'")
	return 0
}

func lua_RWMutex_RLocker(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		result1 := obj.RLocker()

		var lresult1 = LockerToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RLocker'")
	return 0
}

func lua_RWMutex_RUnlock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		obj.RUnlock()

		return 0
	}
	L.ArgError(1, "does not 'RUnlock'")
	return 0
}

func lua_RWMutex_TryLock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		result1 := obj.TryLock()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TryLock'")
	return 0
}

func lua_RWMutex_TryRLock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		result1 := obj.TryRLock()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'TryRLock'")
	return 0
}

func lua_RWMutex_Unlock(L *lua.LState) int {
	if obj := LuaValueToRWMutex(L, L.Get(1)); obj != nil {

		obj.Unlock()

		return 0
	}
	L.ArgError(1, "does not 'Unlock'")
	return 0
}

// registerRWMutex 注册 RWMutex 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRWMutex(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.RWMutex](L)
	L.SetField(mt, "__name", lua.LString("sync.RWMutex"))
	getter := map[string]func(L *lua.LState, obj *sync.RWMutex) lua.LValue{
		"Lock":     func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_Lock) },
		"RLock":    func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_RLock) },
		"RLocker":  func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_RLocker) },
		"RUnlock":  func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_RUnlock) },
		"TryLock":  func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_TryLock) },
		"TryRLock": func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_TryRLock) },
		"Unlock":   func(L *lua.LState, obj *sync.RWMutex) lua.LValue { return L.NewFunction(lua_RWMutex_Unlock) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRWMutex)))

	setter := map[string]func(L *lua.LState, obj *sync.RWMutex, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRWMutex)))

	// 注册构造方法
	creatorFunc := func() *sync.RWMutex { return new(sync.RWMutex) }
	convertFunc := RWMutexToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RWMutex"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.RWMutex](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RWMutex", tb)
}

// ============================================================
//
// # WaitGroup - Lua 类型绑定
//
// ============================================================

// Go 类型: *sync.WaitGroup
// Lua 类型: WaitGroup
// Metatable 名称: sync.WaitGroup
// LuaValueToWaitGroup 将 Lua 值转换为 Go *sync.WaitGroup 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *sync.WaitGroup: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWaitGroup(L *lua.LState, lv lua.LValue) *sync.WaitGroup {
	return converter.LuaValueToGoGeneric[*sync.WaitGroup](L, lv)
}

// WaitGroupToLuaValue 将 Go *sync.WaitGroup 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WaitGroupToLuaValue(L *lua.LState, obj *sync.WaitGroup) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_WaitGroup_Add(L *lua.LState) int {
	if obj := LuaValueToWaitGroup(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Add(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Add'")
	return 0
}

func lua_WaitGroup_Done(L *lua.LState) int {
	if obj := LuaValueToWaitGroup(L, L.Get(1)); obj != nil {

		obj.Done()

		return 0
	}
	L.ArgError(1, "does not 'Done'")
	return 0
}

func lua_WaitGroup_Wait(L *lua.LState) int {
	if obj := LuaValueToWaitGroup(L, L.Get(1)); obj != nil {

		obj.Wait()

		return 0
	}
	L.ArgError(1, "does not 'Wait'")
	return 0
}

// registerWaitGroup 注册 WaitGroup 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWaitGroup(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*sync.WaitGroup](L)
	L.SetField(mt, "__name", lua.LString("sync.WaitGroup"))
	getter := map[string]func(L *lua.LState, obj *sync.WaitGroup) lua.LValue{
		"Add":  func(L *lua.LState, obj *sync.WaitGroup) lua.LValue { return L.NewFunction(lua_WaitGroup_Add) },
		"Done": func(L *lua.LState, obj *sync.WaitGroup) lua.LValue { return L.NewFunction(lua_WaitGroup_Done) },
		"Wait": func(L *lua.LState, obj *sync.WaitGroup) lua.LValue { return L.NewFunction(lua_WaitGroup_Wait) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWaitGroup)))

	setter := map[string]func(L *lua.LState, obj *sync.WaitGroup, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWaitGroup)))

	// 注册构造方法
	creatorFunc := func() *sync.WaitGroup { return new(sync.WaitGroup) }
	convertFunc := WaitGroupToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("WaitGroup"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*sync.WaitGroup](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("WaitGroup", tb)
}

func lua_NewCond(L *lua.LState) int {
	var arg1 sync.Locker
	if value := LuaValueToLocker(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := sync.NewCond(arg1)

	var lresult1 = CondToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_OnceFunc(L *lua.LState) int {
	var arg1 func()
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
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

	result1 := sync.OnceFunc(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {

		result1()

		return 0
	})
	L.Push(lresult1)
	return 1
}

func lua_OnceValue(L *lua.LState) int {
	var arg1 func() any
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg1 = func() any {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoAny(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	result1 := sync.OnceValue(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {

		result1 := result1()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(lresult1)
	return 1
}

func lua_OnceValues(L *lua.LState) int {
	var arg1 func() (any, any)
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg1 = func() (any, any) {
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
			var r1 = converter.LuaValueToGoAny(L, L.Get(-2))
			var r2 = converter.LuaValueToGoAny(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}

	result1 := sync.OnceValues(arg1)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {

		result1, result2 := result1()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoGenericToLuaValue(L, result2)
		L.Push(lresult2)
		return 2
	})
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("sync") 时执行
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
	tb.RawSetString("NewCond", L.NewFunction(lua_NewCond))
	tb.RawSetString("OnceFunc", L.NewFunction(lua_OnceFunc))
	tb.RawSetString("OnceValue", L.NewFunction(lua_OnceValue))
	tb.RawSetString("OnceValues", L.NewFunction(lua_OnceValues))

	// 注册所有类型
	registerCond(L, tb)
	registerLocker(L, tb)
	registerMap(L, tb)
	registerMutex(L, tb)
	registerOnce(L, tb)
	registerPool(L, tb)
	registerRWMutex(L, tb)
	registerWaitGroup(L, tb)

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
//	local mypkg = require("sync")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
