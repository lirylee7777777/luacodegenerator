package converter

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	lua "github.com/yuin/gopher-lua"
)

func Check[T any](L *lua.LState) int {
	ud := L.CheckUserData(1)
	if ud == nil {
		L.Push(lua.LFalse)
		return 1
	}
	_, ok := ud.Value.(T)
	L.Push(lua.LBool(ok))
	return 1
}

type Creator[T any] func() T
type Convert[T any] func(L *lua.LState, goValue T) lua.LValue

func CreateGoTypeFromTable[T any](L *lua.LState, creator Creator[T], convert Convert[T]) int {
	lv := L.CheckTable(1)
	if lv == nil {
		return 0
	}
	value := creator()
	if err := LuaTableToGoAny(lv, value); err == nil {
		L.Push(convert(L, value))
	} else {
		L.RaiseError("tb to go error: %s\n", err.Error())
		L.Push(nil)
	}
	return 1
}

func CreateGoTypeFromJson[T any](L *lua.LState, creator Creator[T], convert Convert[T]) int {
	lv := L.CheckString(1)
	if len(lv) <= 0 {
		return 0
	}
	value := creator()
	if err := json.Unmarshal([]byte(lv), value); err == nil {
		L.Push(convert(L, value))
	} else {
		L.RaiseError("json to go error: %s\n", err.Error())
		L.Push(nil)
	}
	return 1
}

func CreateGoTypeFromUserData[T any](L *lua.LState, creator Creator[T], convert Convert[T]) int {
	lv := L.CheckUserData(1)
	if lv == nil {
		return 0
	}
	if value, ok := lv.Value.(T); ok {
		L.Push(convert(L, value))
	} else {
		L.RaiseError("ud to go error.\n")
		L.Push(nil)
	}
	return 1
}

func CreateGoTypeFromAny[T any](L *lua.LState, creator Creator[T], convert Convert[T]) int {
	if L.GetTop() >= 1 {
		lv := L.Get(1)
		var gv any
		switch lv.Type() {
		case lua.LTNil:
			gv = nil
		case lua.LTBool:
			gv = lua.LVAsBool(lv)
		case lua.LTNumber:
			gv = lua.LVAsNumber(lv)
		case lua.LTString:
			gv = lua.LVAsString(lv)
		case lua.LTFunction:
			gv = lv.(*lua.LFunction)
		case lua.LTUserData:
			gv = lv.(*lua.LUserData).Value
		case lua.LTThread:
			gv = lv.(*lua.LState)
		case lua.LTTable:
			tb := lv.(*lua.LTable)
			maxn := tb.MaxN()
			if maxn == 0 { // table
				gv = LuaTableToGoMap(L, tb)
			} else { // array
				gv = LuaTableToGoArray(L, tb)
			}
		case lua.LTChannel:
			gv = lv.(lua.LChannel)
		}
		value := creator()

		if gv != nil {
			rv := reflect.ValueOf(&value).Elem()

			// 处理指针类型
			if rv.Kind() == reflect.Ptr {
				// 如果指针是 nil，需要先分配内存
				if rv.IsNil() {
					// 创建指针指向的新值
					elemType := rv.Type().Elem()
					newValue := reflect.New(elemType)
					rv.Set(newValue)
				}

				// 获取指针指向的值
				elem := rv.Elem()
				gvValue := reflect.ValueOf(gv)

				// 尝试赋值给指针指向的值
				if setValueToTarget(elem, gvValue) {
					// 赋值成功，将结果推入 Lua 栈
					L.Push(convert(L, value))
					return 1
				}
			} else {
				// 非指针类型，直接赋值
				gvValue := reflect.ValueOf(gv)
				if setValueToTarget(rv, gvValue) {
					// 赋值成功，将结果推入 Lua 栈
					L.Push(convert(L, value))
					return 1
				}
			}
		} else {
			// gv 是 nil，对于指针类型可以设置为 nil
			rv := reflect.ValueOf(&value).Elem()
			if rv.Kind() == reflect.Ptr {
				rv.Set(reflect.Zero(rv.Type()))
			}
		}
		L.Push(convert(L, value))
	} else {
		L.Push(convert(L, creator()))
	}
	return 1
}

func setValueToTarget(target, source reflect.Value) bool {
	targetType := target.Type()
	sourceType := source.Type()

	// 1. 直接赋值
	if sourceType.AssignableTo(targetType) {
		target.Set(source)
		return true
	}

	// 2. 类型转换
	if sourceType.ConvertibleTo(targetType) {
		converted := source.Convert(targetType)
		target.Set(converted)
		return true
	}

	// 3. 处理指针到值的赋值
	if source.Kind() == reflect.Ptr && !source.IsNil() {
		// 如果 source 是指针，尝试解引用后赋值
		elem := source.Elem()
		if elem.Type().AssignableTo(targetType) {
			target.Set(elem)
			return true
		} else if elem.Type().ConvertibleTo(targetType) {
			converted := elem.Convert(targetType)
			target.Set(converted)
			return true
		}
	}

	// 4. 处理值到指针的赋值
	if target.Kind() == reflect.Ptr {
		// 如果 target 是指针，需要确保指针不为 nil
		if target.IsNil() {
			// 创建新值
			elemType := target.Type().Elem()
			newValue := reflect.New(elemType)
			target.Set(newValue)
		}

		// 获取指针指向的值
		elem := target.Elem()

		// 递归尝试赋值
		if setValueToTarget(elem, source) {
			return true
		}
	}

	// 5. 特殊类型转换处理
	return handleSpecialTypeConversions(target, source)
}

func handleSpecialTypeConversions(target, source reflect.Value) bool {
	targetKind := target.Kind()
	sourceKind := source.Kind()

	// 数字类型转换
	if isNumericKind(targetKind) && isNumericKind(sourceKind) {
		return handleNumericConversion(target, source)
	}

	// 字符串转换
	if targetKind == reflect.String {
		target.SetString(fmt.Sprintf("%v", source.Interface()))
		return true
	}

	// 布尔值转换
	if targetKind == reflect.Bool {
		return handleBoolConversion(target, source)
	}

	return false
}

func handleNumericConversion(target, source reflect.Value) bool {
	targetKind := target.Kind()

	switch targetKind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var intVal int64

		switch source.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intVal = source.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			intVal = int64(source.Uint())
		case reflect.Float32, reflect.Float64:
			intVal = int64(source.Float())
		case reflect.String:
			if val, err := strconv.ParseInt(source.String(), 10, 64); err == nil {
				intVal = val
			} else {
				return false
			}
		default:
			return false
		}

		target.SetInt(intVal)
		return true

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var uintVal uint64

		switch source.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intVal := source.Int()
			if intVal >= 0 {
				uintVal = uint64(intVal)
			} else {
				return false
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			uintVal = source.Uint()
		case reflect.Float32, reflect.Float64:
			floatVal := source.Float()
			if floatVal >= 0 {
				uintVal = uint64(floatVal)
			} else {
				return false
			}
		case reflect.String:
			if val, err := strconv.ParseUint(source.String(), 10, 64); err == nil {
				uintVal = val
			} else {
				return false
			}
		default:
			return false
		}

		target.SetUint(uintVal)
		return true

	case reflect.Float32, reflect.Float64:
		var floatVal float64

		switch source.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			floatVal = float64(source.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			floatVal = float64(source.Uint())
		case reflect.Float32, reflect.Float64:
			floatVal = source.Float()
		case reflect.String:
			if val, err := strconv.ParseFloat(source.String(), 64); err == nil {
				floatVal = val
			} else {
				return false
			}
		default:
			return false
		}

		target.SetFloat(floatVal)
		return true
	}

	return false
}

func handleBoolConversion(target, source reflect.Value) bool {
	switch source.Kind() {
	case reflect.Bool:
		target.SetBool(source.Bool())
		return true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		target.SetBool(source.Int() != 0)
		return true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		target.SetBool(source.Uint() != 0)
		return true
	case reflect.Float32, reflect.Float64:
		target.SetBool(source.Float() != 0)
		return true
	case reflect.String:
		if val, err := strconv.ParseBool(source.String()); err == nil {
			target.SetBool(val)
			return true
		}
	}
	return false
}

func isNumericKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
