package converter

import (
	"errors"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestToGoError(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	tests := []struct {
		name     string
		lv       lua.LValue
		expected string
	}{
		{
			name:     "nil value",
			lv:       lua.LNil,
			expected: "",
		},
		{
			name:     "string value",
			lv:       lua.LString("test error"),
			expected: "test error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LuaValueToGoError(L, tt.lv)
			if tt.expected == "" {
				if result != nil {
					t.Errorf("Expected nil error, got %v", result)
				}
			} else {
				if result == nil {
					t.Error("Expected error, got nil")
				} else if result.Error() != tt.expected {
					t.Errorf("Expected %s, got %s", tt.expected, result.Error())
				}
			}
		})
	}
}

func TestToLuaError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected lua.LValueType
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: lua.LTNil,
		},
		{
			name:     "non-nil error",
			err:      errors.New("test error"),
			expected: lua.LTString,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GoErrorToLuaValue(tt.err)
			if result.Type() != tt.expected {
				t.Errorf("Expected type %v, got %v", tt.expected, result.Type())
			}
		})
	}
}

func TestToGoAny(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	tests := []struct {
		name     string
		lv       lua.LValue
		expected interface{}
	}{
		{
			name:     "nil",
			lv:       lua.LNil,
			expected: nil,
		},
		{
			name:     "bool true",
			lv:       lua.LBool(true),
			expected: true,
		},
		{
			name:     "bool false",
			lv:       lua.LBool(false),
			expected: false,
		},
		{
			name:     "number",
			lv:       lua.LNumber(42),
			expected: lua.LNumber(42),
		},
		{
			name:     "string",
			lv:       lua.LString("hello"),
			expected: "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LuaValueToGoAny(L, tt.lv)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestToLuaAny(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	tests := []struct {
		name  string
		value interface{}
	}{
		{
			name:  "int",
			value: 42,
		},
		{
			name:  "string",
			value: "hello",
		},
		{
			name:  "bool",
			value: true,
		},
		{
			name:  "slice",
			value: []int{1, 2, 3},
		},
		{
			name:  "map",
			value: map[string]int{"a": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GoAnyToLuaValue(L, tt.value)
			if result == nil {
				t.Error("GoAnyToLuaValue returned nil")
			}
		})
	}
}

func TestToGoMap(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	t.Run("nil value", func(t *testing.T) {
		gv := &map[string]interface{}{}
		result, err := LuaValueToGoMap(L, lua.LNil, gv)
		if err == nil {
			t.Error("Expected error for nil value")
		}
		if result == nil {
			t.Error("Result should not be nil")
		}
	})

	t.Run("non-table value", func(t *testing.T) {
		gv := &map[string]interface{}{}
		result, err := LuaValueToGoMap(L, lua.LString("not a table"), gv)
		if err == nil {
			t.Error("Expected error for non-table value")
		}
		if result == nil {
			t.Error("Result should not be nil")
		}
	})
}

func TestToLuaMap(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	t.Run("simple map", func(t *testing.T) {
		m := map[string]int{"a": 1, "b": 2}
		result := GoMapToLuaValue(L, m)
		if result == nil {
			t.Error("GoMapToLuaValue returned nil")
		}
		if result.Type() != lua.LTTable && result.Type() != lua.LTUserData {
			t.Errorf("Expected table or userdata, got %v", result.Type())
		}
	})
}

func TestToLuaMetaUserData(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	t.Run("with nil metatable", func(t *testing.T) {
		obj := struct{ Name string }{Name: "test"}
		result := GoAnyToLuaValueWithMetatable(L, obj, "NonExistentMetatable")
		if result == nil {
			t.Error("GoAnyToLuaValueWithMetatable returned nil")
		}
	})
}
