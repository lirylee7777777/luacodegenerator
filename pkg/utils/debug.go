package utils

import (
	"fmt"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// 获取虚拟机地址
func DebugLStatePtr(L *lua.LState) string {
	return fmt.Sprintf("%p", L)
}

// 打印堆栈
func DebugPrintStack(L *lua.LState) {
	top := L.GetTop()
	for i := 1; i <= top; i++ {
		v := L.Get(i)
		fmt.Printf("stack[%v] => type=%v, value=%v\n", i, v.Type().String(), v)
	}
}

// 打印lua值
func DebugDump(lv lua.LValue, desciption string, nesting int) {
	if nesting <= 0 {
		nesting = 3
	}
	dump(lv, desciption, nesting)
}

func dump(lv lua.LValue, desciption string, nesting int) {
	if desciption == "" {
		desciption = fmt.Sprintf("<%s>", lv.Type().String())
	}

	lookup := make(map[string]bool)
	dumpValue(lv, desciption, "", nesting, 1, lookup)
}

func dumpValue(lv lua.LValue, desc string, indent string, maxNest int, currentNest int, lookup map[string]bool) {
	if lv.Type() != lua.LTTable {
		fmt.Printf("%s%s = %s\n", indent, desc, formatValue(lv))
		return
	}

	tbl, ok := lv.(*lua.LTable)
	if !ok {
		fmt.Printf("%s%s = %s\n", indent, desc, formatValue(lv))
		return
	}

	// Check for circular reference
	tblStr := lv.String()
	if lookup[tblStr] {
		fmt.Printf("%s%s = *REF*\n", indent, desc)
		return
	}
	lookup[tblStr] = true

	// Check nesting limit
	if currentNest > maxNest {
		fmt.Printf("%s%s = *MAX NESTING*\n", indent, desc)
		return
	}

	fmt.Printf("%s%s = {\n", indent, desc)

	// Collect and sort keys
	var keys []lua.LValue
	var keyLens []int
	maxKeyLen := 0

	tbl.ForEach(func(key lua.LValue, value lua.LValue) {
		keys = append(keys, key)
		keyStr := formatValue(key)
		keyLen := len(keyStr)
		keyLens = append(keyLens, keyLen)
		if keyLen > maxKeyLen {
			maxKeyLen = keyLen
		}
	})

	// Sort keys
	sortKeys(keys)

	// Dump each key-value pair
	indent2 := indent + "    "
	for i, key := range keys {
		value := tbl.RawGet(key)
		keyStr := formatValue(key)
		spc := ""
		if keyLens[i] < maxKeyLen {
			spc = strings.Repeat(" ", maxKeyLen-keyLens[i])
		}
		dumpValue(value, keyStr+spc, indent2, maxNest, currentNest+1, lookup)
	}

	fmt.Printf("%s}\n", indent)
}

func formatValue(lv lua.LValue) string {
	switch lv.Type() {
	case lua.LTString:
		return "\"" + lv.String() + "\""
	case lua.LTNumber, lua.LTBool, lua.LTNil:
		return lv.String()
	default:
		return lv.String()
	}
}

func sortKeys(keys []lua.LValue) {
	// Simple bubble sort for mixed types
	n := len(keys)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if compareKeys(keys[j+1], keys[j]) {
				keys[j], keys[j+1] = keys[j+1], keys[j]
			}
		}
	}
}

func compareKeys(a, b lua.LValue) bool {
	// Numbers come first, then strings
	if a.Type() == lua.LTNumber && b.Type() == lua.LTNumber {
		return a.(lua.LNumber) < b.(lua.LNumber)
	}
	if a.Type() == lua.LTNumber && b.Type() != lua.LTNumber {
		return true
	}
	if a.Type() != lua.LTNumber && b.Type() == lua.LTNumber {
		return false
	}
	// Both non-numbers: compare as strings
	return a.String() < b.String()
}
