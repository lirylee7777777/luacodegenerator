---@meta

error("DO NOT REQUIRE THIS FILE")


---@class reflect
reflect = {}


-- ChanDir represents a channel type's direction.
---@class reflect.ChanDir
local ChanDir = {}
reflect.ChanDir = ChanDir

---create Go reflect.ChanDir
---@param value? any
---@return reflect.ChanDir "ChanDir" 
function ChanDir.New(value) end

---create Go reflect.ChanDir
---@param value? table
---@return reflect.ChanDir "ChanDir" 
function ChanDir.NewFromTable(value) end

---create Go reflect.ChanDir
---@param value? string
---@return reflect.ChanDir "ChanDir" 
function ChanDir.NewFromJson(value) end

---create Go reflect.ChanDir
---@param value? userdata
---@return reflect.ChanDir "ChanDir" 
function ChanDir.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function ChanDir:String() end


-- A Kind represents the specific kind of type that a [Type] represents.
-- The zero Kind is not a valid kind.
---@class reflect.Kind
local Kind = {}
reflect.Kind = Kind

---create Go reflect.Kind
---@param value? any
---@return reflect.Kind "Kind" 
function Kind.New(value) end

---create Go reflect.Kind
---@param value? table
---@return reflect.Kind "Kind" 
function Kind.NewFromTable(value) end

---create Go reflect.Kind
---@param value? string
---@return reflect.Kind "Kind" 
function Kind.NewFromJson(value) end

---create Go reflect.Kind
---@param value? userdata
---@return reflect.Kind "Kind" 
function Kind.NewFromUserData(value) end


---String
---func() string
-- String returns the name of k.
---@return string r1 "string"
function Kind:String() end


-- A MapIter is an iterator for ranging over a map.
-- See [Value.MapRange].
---@class reflect.MapIter
local MapIter = {}
reflect.MapIter = MapIter

---create Go reflect.MapIter
---@param value? any
---@return reflect.MapIter "MapIter" 
function MapIter.New(value) end

---create Go reflect.MapIter
---@param value? table
---@return reflect.MapIter "MapIter" 
function MapIter.NewFromTable(value) end

---create Go reflect.MapIter
---@param value? string
---@return reflect.MapIter "MapIter" 
function MapIter.NewFromJson(value) end

---create Go reflect.MapIter
---@param value? userdata
---@return reflect.MapIter "MapIter" 
function MapIter.NewFromUserData(value) end


---Key
---func() reflect.Value
-- Key returns the key of iter's current map entry.
---@return reflect.Value r1 "reflect.Value"
function MapIter:Key() end


---Value
---func() reflect.Value
-- Value returns the value of iter's current map entry.
---@return reflect.Value r1 "reflect.Value"
function MapIter:Value() end


---Next
---func() bool
-- Next advances the map iterator and reports whether there is another
-- entry. It returns false when iter is exhausted; subsequent
-- calls to [MapIter.Key], [MapIter.Value], or [MapIter.Next] will panic.
---@return boolean r1 "bool"
function MapIter:Next() end


---Reset
---func(reflect.Value)
-- Reset modifies iter to iterate over v.
-- It panics if v's Kind is not [Map] and v is not the zero Value.
-- Reset(Value{}) causes iter to not to refer to any map,
-- which may allow the previously iterated-over map to be garbage collected.
---@param v reflect.Value "reflect.Value"
function MapIter:Reset(v) end


-- Method represents a single method.
---@class reflect.Method
local Method = {}
reflect.Method = Method

---create Go reflect.Method
---@param value? any
---@return reflect.Method "Method" 
function Method.New(value) end

---create Go reflect.Method
---@param value? table
---@return reflect.Method "Method" 
function Method.NewFromTable(value) end

---create Go reflect.Method
---@param value? string
---@return reflect.Method "Method" 
function Method.NewFromJson(value) end

---create Go reflect.Method
---@param value? userdata
---@return reflect.Method "Method" 
function Method.NewFromUserData(value) end

---Name
---string
-- Name is the method name.
---@type string
Method.Name = nil

---PkgPath
---string
-- PkgPath is the package path that qualifies a lower case (unexported)
-- method name. It is empty for upper case (exported) method names.
-- The combination of PkgPath and Name uniquely identifies a method
-- in a method set.
-- See https:--golang.org/ref/spec#Uniqueness_of_identifiers
---@type string
Method.PkgPath = nil

---Type
---reflect.Type
-- method type
---@type reflect.Type
Method.Type = nil

---Func
---reflect.Value
-- func with receiver as first argument
---@type reflect.Value
Method.Func = nil

---Index
---int
-- index for Type.Method
---@type number
Method.Index = nil


---IsExported
---func() bool
-- IsExported reports whether the method is exported.
---@return boolean r1 "bool"
function Method:IsExported() end


-- A SelectCase describes a single case in a select operation.
-- The kind of case depends on Dir, the communication direction.
-- 
-- If Dir is SelectDefault, the case represents a default case.
-- Chan and Send must be zero Values.
-- 
-- If Dir is SelectSend, the case represents a send operation.
-- Normally Chan's underlying value must be a channel, and Send's underlying value must be
-- assignable to the channel's element type. As a special case, if Chan is a zero Value,
-- then the case is ignored, and the field Send will also be ignored and may be either zero
-- or non-zero.
-- 
-- If Dir is [SelectRecv], the case represents a receive operation.
-- Normally Chan's underlying value must be a channel and Send must be a zero Value.
-- If Chan is a zero Value, then the case is ignored, but Send must still be a zero Value.
-- When a receive operation is selected, the received Value is returned by Select.
---@class reflect.SelectCase
local SelectCase = {}
reflect.SelectCase = SelectCase

---create Go reflect.SelectCase
---@param value? any
---@return reflect.SelectCase "SelectCase" 
function SelectCase.New(value) end

---create Go reflect.SelectCase
---@param value? table
---@return reflect.SelectCase "SelectCase" 
function SelectCase.NewFromTable(value) end

---create Go reflect.SelectCase
---@param value? string
---@return reflect.SelectCase "SelectCase" 
function SelectCase.NewFromJson(value) end

---create Go reflect.SelectCase
---@param value? userdata
---@return reflect.SelectCase "SelectCase" 
function SelectCase.NewFromUserData(value) end

---Dir
---reflect.SelectDir
-- direction of case
---@type number
SelectCase.Dir = nil

---Chan
---reflect.Value
-- channel to use (for send or receive)
---@type reflect.Value
SelectCase.Chan = nil

---Send
---reflect.Value
-- value to send (for send)
---@type reflect.Value
SelectCase.Send = nil


-- A SelectDir describes the communication direction of a select case.
---@class reflect.SelectDir
local SelectDir = {}
reflect.SelectDir = SelectDir

---create Go reflect.SelectDir
---@param value? any
---@return reflect.SelectDir "SelectDir" 
function SelectDir.New(value) end

---create Go reflect.SelectDir
---@param value? table
---@return reflect.SelectDir "SelectDir" 
function SelectDir.NewFromTable(value) end

---create Go reflect.SelectDir
---@param value? string
---@return reflect.SelectDir "SelectDir" 
function SelectDir.NewFromJson(value) end

---create Go reflect.SelectDir
---@param value? userdata
---@return reflect.SelectDir "SelectDir" 
function SelectDir.NewFromUserData(value) end


-- SliceHeader is the runtime representation of a slice.
-- It cannot be used safely or portably and its representation may
-- change in a later release.
-- Moreover, the Data field is not sufficient to guarantee the data
-- it references will not be garbage collected, so programs must keep
-- a separate, correctly typed pointer to the underlying data.
-- 
-- Deprecated: Use unsafe.Slice or unsafe.SliceData instead.
---@class reflect.SliceHeader
local SliceHeader = {}
reflect.SliceHeader = SliceHeader

---create Go reflect.SliceHeader
---@param value? any
---@return reflect.SliceHeader "SliceHeader" 
function SliceHeader.New(value) end

---create Go reflect.SliceHeader
---@param value? table
---@return reflect.SliceHeader "SliceHeader" 
function SliceHeader.NewFromTable(value) end

---create Go reflect.SliceHeader
---@param value? string
---@return reflect.SliceHeader "SliceHeader" 
function SliceHeader.NewFromJson(value) end

---create Go reflect.SliceHeader
---@param value? userdata
---@return reflect.SliceHeader "SliceHeader" 
function SliceHeader.NewFromUserData(value) end

---Data
---uintptr
---@type number
SliceHeader.Data = nil

---Len
---int
---@type number
SliceHeader.Len = nil

---Cap
---int
---@type number
SliceHeader.Cap = nil


-- StringHeader is the runtime representation of a string.
-- It cannot be used safely or portably and its representation may
-- change in a later release.
-- Moreover, the Data field is not sufficient to guarantee the data
-- it references will not be garbage collected, so programs must keep
-- a separate, correctly typed pointer to the underlying data.
-- 
-- Deprecated: Use unsafe.String or unsafe.StringData instead.
---@class reflect.StringHeader
local StringHeader = {}
reflect.StringHeader = StringHeader

---create Go reflect.StringHeader
---@param value? any
---@return reflect.StringHeader "StringHeader" 
function StringHeader.New(value) end

---create Go reflect.StringHeader
---@param value? table
---@return reflect.StringHeader "StringHeader" 
function StringHeader.NewFromTable(value) end

---create Go reflect.StringHeader
---@param value? string
---@return reflect.StringHeader "StringHeader" 
function StringHeader.NewFromJson(value) end

---create Go reflect.StringHeader
---@param value? userdata
---@return reflect.StringHeader "StringHeader" 
function StringHeader.NewFromUserData(value) end

---Data
---uintptr
---@type number
StringHeader.Data = nil

---Len
---int
---@type number
StringHeader.Len = nil


-- A StructField describes a single field in a struct.
---@class reflect.StructField
local StructField = {}
reflect.StructField = StructField

---create Go reflect.StructField
---@param value? any
---@return reflect.StructField "StructField" 
function StructField.New(value) end

---create Go reflect.StructField
---@param value? table
---@return reflect.StructField "StructField" 
function StructField.NewFromTable(value) end

---create Go reflect.StructField
---@param value? string
---@return reflect.StructField "StructField" 
function StructField.NewFromJson(value) end

---create Go reflect.StructField
---@param value? userdata
---@return reflect.StructField "StructField" 
function StructField.NewFromUserData(value) end

---Name
---string
-- Name is the field name.
---@type string
StructField.Name = nil

---PkgPath
---string
-- PkgPath is the package path that qualifies a lower case (unexported)
-- field name. It is empty for upper case (exported) field names.
-- See https:--golang.org/ref/spec#Uniqueness_of_identifiers
---@type string
StructField.PkgPath = nil

---Type
---reflect.Type
-- field type
---@type reflect.Type
StructField.Type = nil

---Tag
---reflect.StructTag
-- field tag string
---@type string
StructField.Tag = nil

---Offset
---uintptr
-- offset within struct, in bytes
---@type number
StructField.Offset = nil

---Index
---[]int
-- index sequence for Type.FieldByIndex
---@type int[]
StructField.Index = nil

---Anonymous
---bool
-- is an embedded field
---@type boolean
StructField.Anonymous = nil


---IsExported
---func() bool
-- IsExported reports whether the field is exported.
---@return boolean r1 "bool"
function StructField:IsExported() end


-- A StructTag is the tag string in a struct field.
-- 
-- By convention, tag strings are a concatenation of
-- optionally space-separated key:"value" pairs.
-- Each key is a non-empty string consisting of non-control
-- characters other than space (U+0020 ' '), quote (U+0022 '"'),
-- and colon (U+003A ':').  Each value is quoted using U+0022 '"'
-- characters and Go string literal syntax.
---@class reflect.StructTag
local StructTag = {}
reflect.StructTag = StructTag

---create Go reflect.StructTag
---@param value? any
---@return reflect.StructTag "StructTag" 
function StructTag.New(value) end

---create Go reflect.StructTag
---@param value? table
---@return reflect.StructTag "StructTag" 
function StructTag.NewFromTable(value) end

---create Go reflect.StructTag
---@param value? string
---@return reflect.StructTag "StructTag" 
function StructTag.NewFromJson(value) end

---create Go reflect.StructTag
---@param value? userdata
---@return reflect.StructTag "StructTag" 
function StructTag.NewFromUserData(value) end


---Get
---func(string) string
-- Get returns the value associated with key in the tag string.
-- If there is no such key in the tag, Get returns the empty string.
-- If the tag does not have the conventional format, the value
-- returned by Get is unspecified. To determine whether a tag is
-- explicitly set to the empty string, use [StructTag.Lookup].
---@param key string "string"
---@return string r1 "string"
function StructTag:Get(key) end


---Lookup
---func(string) (string, bool)
-- Lookup returns the value associated with key in the tag string.
-- If the key is present in the tag the value (which may be empty)
-- is returned. Otherwise the returned value will be the empty string.
-- The ok return value reports whether the value was explicitly set in
-- the tag string. If the tag does not have the conventional format,
-- the value returned by Lookup is unspecified.
---@param key string "string"
---@return string value "string"
---@return boolean ok "bool"
function StructTag:Lookup(key) end


-- Type is the representation of a Go type.
-- 
-- Not all methods apply to all kinds of types. Restrictions,
-- if any, are noted in the documentation for each method.
-- Use the Kind method to find out the kind of type before
-- calling kind-specific methods. Calling a method
-- inappropriate to the kind of type causes a run-time panic.
-- 
-- Type values are comparable, such as with the == operator,
-- so they can be used as map keys.
-- Two Type values are equal if they represent identical types.
---@class reflect.Type
local Type = {}
reflect.Type = Type

---create Go reflect.Type
---@param value? any
---@return reflect.Type "Type" 
function Type.New(value) end

---create Go reflect.Type
---@param value? table
---@return reflect.Type "Type" 
function Type.NewFromTable(value) end

---create Go reflect.Type
---@param value? string
---@return reflect.Type "Type" 
function Type.NewFromJson(value) end

---create Go reflect.Type
---@param value? userdata
---@return reflect.Type "Type" 
function Type.NewFromUserData(value) end


---Align
---func() int
-- Align returns the alignment in bytes of a value of
-- this type when allocated in memory.
---@return number r1 "int"
function Type:Align() end


---FieldAlign
---func() int
-- FieldAlign returns the alignment in bytes of a value of
-- this type when used as a field in a struct.
---@return number r1 "int"
function Type:FieldAlign() end


---Method
---func(int) reflect.Method
-- Method returns the i'th method in the type's method set.
-- It panics if i is not in the range [0, NumMethod()).
-- 
-- For a non-interface type T or *T, the returned Method's Type and Func
-- fields describe a function whose first argument is the receiver,
-- and only exported methods are accessible.
-- 
-- For an interface type, the returned Method's Type field gives the
-- method signature, without a receiver, and the Func field is nil.
-- 
-- Methods are sorted in lexicographic order.
---@param a1 number "int"
---@return reflect.Method r1 "reflect.Method"
function Type:Method(a1) end


---MethodByName
---func(string) (reflect.Method, bool)
-- MethodByName returns the method with that name in the type's
-- method set and a boolean indicating if the method was found.
-- 
-- For a non-interface type T or *T, the returned Method's Type and Func
-- fields describe a function whose first argument is the receiver.
-- 
-- For an interface type, the returned Method's Type field gives the
-- method signature, without a receiver, and the Func field is nil.
---@param a1 string "string"
---@return reflect.Method r1 "reflect.Method"
---@return boolean r2 "bool"
function Type:MethodByName(a1) end


---NumMethod
---func() int
-- NumMethod returns the number of methods accessible using Method.
-- 
-- For a non-interface type, it returns the number of exported methods.
-- 
-- For an interface type, it returns the number of exported and unexported methods.
---@return number r1 "int"
function Type:NumMethod() end


---Name
---func() string
-- Name returns the type's name within its package for a defined type.
-- For other (non-defined) types it returns the empty string.
---@return string r1 "string"
function Type:Name() end


---PkgPath
---func() string
-- PkgPath returns a defined type's package path, that is, the import path
-- that uniquely identifies the package, such as "encoding/base64".
-- If the type was predeclared (string, error) or not defined (*T, struct{},
-- []int, or A where A is an alias for a non-defined type), the package path
-- will be the empty string.
---@return string r1 "string"
function Type:PkgPath() end


---Size
---func() uintptr
-- Size returns the number of bytes needed to store
-- a value of the given type; it is analogous to unsafe.Sizeof.
---@return number r1 "uintptr"
function Type:Size() end


---String
---func() string
-- String returns a string representation of the type.
-- The string representation may use shortened package names
-- (e.g., base64 instead of "encoding/base64") and is not
-- guaranteed to be unique among types. To test for type identity,
-- compare the Types directly.
---@return string r1 "string"
function Type:String() end


---Kind
---func() reflect.Kind
-- Kind returns the specific kind of this type.
---@return number r1 "reflect.Kind"
function Type:Kind() end


---Implements
---func(reflect.Type) bool
-- Implements reports whether the type implements the interface type u.
---@param u reflect.Type "reflect.Type"
---@return boolean r1 "bool"
function Type:Implements(u) end


---AssignableTo
---func(reflect.Type) bool
-- AssignableTo reports whether a value of the type is assignable to type u.
---@param u reflect.Type "reflect.Type"
---@return boolean r1 "bool"
function Type:AssignableTo(u) end


---ConvertibleTo
---func(reflect.Type) bool
-- ConvertibleTo reports whether a value of the type is convertible to type u.
-- Even if ConvertibleTo returns true, the conversion may still panic.
-- For example, a slice of type []T is convertible to *[N]T,
-- but the conversion will panic if its length is less than N.
---@param u reflect.Type "reflect.Type"
---@return boolean r1 "bool"
function Type:ConvertibleTo(u) end


---Comparable
---func() bool
-- Comparable reports whether values of this type are comparable.
-- Even if Comparable returns true, the comparison may still panic.
-- For example, values of interface type are comparable,
-- but the comparison will panic if their dynamic type is not comparable.
---@return boolean r1 "bool"
function Type:Comparable() end


---Bits
---func() int
-- Bits returns the size of the type in bits.
-- It panics if the type's Kind is not one of the
-- sized or unsized Int, Uint, Float, or Complex kinds.
---@return number r1 "int"
function Type:Bits() end


---ChanDir
---func() reflect.ChanDir
-- ChanDir returns a channel type's direction.
-- It panics if the type's Kind is not Chan.
---@return number r1 "reflect.ChanDir"
function Type:ChanDir() end


---IsVariadic
---func() bool
-- IsVariadic reports whether a function type's final input parameter
-- is a "..." parameter. If so, t.In(t.NumIn() - 1) returns the parameter's
-- implicit actual type []T.
-- 
-- For concreteness, if t represents func(x int, y ... float64), then
-- 
-- 	t.NumIn() == 2
-- 	t.In(0) is the reflect.Type for "int"
-- 	t.In(1) is the reflect.Type for "[]float64"
-- 	t.IsVariadic() == true
-- 
-- IsVariadic panics if the type's Kind is not Func.
---@return boolean r1 "bool"
function Type:IsVariadic() end


---Elem
---func() reflect.Type
-- Elem returns a type's element type.
-- It panics if the type's Kind is not Array, Chan, Map, Pointer, or Slice.
---@return reflect.Type r1 "reflect.Type"
function Type:Elem() end


---Field
---func(int) reflect.StructField
-- Field returns a struct type's i'th field.
-- It panics if the type's Kind is not Struct.
-- It panics if i is not in the range [0, NumField()).
---@param i number "int"
---@return reflect.StructField r1 "reflect.StructField"
function Type:Field(i) end


---FieldByIndex
---func([]int) reflect.StructField
-- FieldByIndex returns the nested field corresponding
-- to the index sequence. It is equivalent to calling Field
-- successively for each index i.
-- It panics if the type's Kind is not Struct.
---@param index int[] "[]int"
---@return reflect.StructField r1 "reflect.StructField"
function Type:FieldByIndex(index) end


---FieldByName
---func(string) (reflect.StructField, bool)
-- FieldByName returns the struct field with the given name
-- and a boolean indicating if the field was found.
-- If the returned field is promoted from an embedded struct,
-- then Offset in the returned StructField is the offset in
-- the embedded struct.
---@param name string "string"
---@return reflect.StructField r1 "reflect.StructField"
---@return boolean r2 "bool"
function Type:FieldByName(name) end


---FieldByNameFunc
---func(func(string) bool) (reflect.StructField, bool)
-- FieldByNameFunc returns the struct field with a name
-- that satisfies the match function and a boolean indicating if
-- the field was found.
-- 
-- FieldByNameFunc considers the fields in the struct itself
-- and then the fields in any embedded structs, in breadth first order,
-- stopping at the shallowest nesting depth containing one or more
-- fields satisfying the match function. If multiple fields at that depth
-- satisfy the match function, they cancel each other
-- and FieldByNameFunc returns no match.
-- This behavior mirrors Go's handling of name lookup in
-- structs containing embedded fields.
-- 
-- If the returned field is promoted from an embedded struct,
-- then Offset in the returned StructField is the offset in
-- the embedded struct.
---@param match function "func(string) bool"
---@return reflect.StructField r1 "reflect.StructField"
---@return boolean r2 "bool"
function Type:FieldByNameFunc(match) end


---In
---func(int) reflect.Type
-- In returns the type of a function type's i'th input parameter.
-- It panics if the type's Kind is not Func.
-- It panics if i is not in the range [0, NumIn()).
---@param i number "int"
---@return reflect.Type r1 "reflect.Type"
function Type:In(i) end


---Key
---func() reflect.Type
-- Key returns a map type's key type.
-- It panics if the type's Kind is not Map.
---@return reflect.Type r1 "reflect.Type"
function Type:Key() end


---Len
---func() int
-- Len returns an array type's length.
-- It panics if the type's Kind is not Array.
---@return number r1 "int"
function Type:Len() end


---NumField
---func() int
-- NumField returns a struct type's field count.
-- It panics if the type's Kind is not Struct.
---@return number r1 "int"
function Type:NumField() end


---NumIn
---func() int
-- NumIn returns a function type's input parameter count.
-- It panics if the type's Kind is not Func.
---@return number r1 "int"
function Type:NumIn() end


---NumOut
---func() int
-- NumOut returns a function type's output parameter count.
-- It panics if the type's Kind is not Func.
---@return number r1 "int"
function Type:NumOut() end


---Out
---func(int) reflect.Type
-- Out returns the type of a function type's i'th output parameter.
-- It panics if the type's Kind is not Func.
-- It panics if i is not in the range [0, NumOut()).
---@param i number "int"
---@return reflect.Type r1 "reflect.Type"
function Type:Out(i) end


---OverflowComplex
---func(complex128) bool
-- OverflowComplex reports whether the complex128 x cannot be represented by type t.
-- It panics if t's Kind is not Complex64 or Complex128.
---@param x any "complex128"
---@return boolean r1 "bool"
function Type:OverflowComplex(x) end


---OverflowFloat
---func(float64) bool
-- OverflowFloat reports whether the float64 x cannot be represented by type t.
-- It panics if t's Kind is not Float32 or Float64.
---@param x number "float64"
---@return boolean r1 "bool"
function Type:OverflowFloat(x) end


---OverflowInt
---func(int64) bool
-- OverflowInt reports whether the int64 x cannot be represented by type t.
-- It panics if t's Kind is not Int, Int8, Int16, Int32, or Int64.
---@param x number "int64"
---@return boolean r1 "bool"
function Type:OverflowInt(x) end


---OverflowUint
---func(uint64) bool
-- OverflowUint reports whether the uint64 x cannot be represented by type t.
-- It panics if t's Kind is not Uint, Uintptr, Uint8, Uint16, Uint32, or Uint64.
---@param x number "uint64"
---@return boolean r1 "bool"
function Type:OverflowUint(x) end


---CanSeq
---func() bool
-- CanSeq reports whether a [Value] with this type can be iterated over using [Value.Seq].
---@return boolean r1 "bool"
function Type:CanSeq() end


---CanSeq2
---func() bool
-- CanSeq2 reports whether a [Value] with this type can be iterated over using [Value.Seq2].
---@return boolean r1 "bool"
function Type:CanSeq2() end


-- Value is the reflection interface to a Go value.
-- 
-- Not all methods apply to all kinds of values. Restrictions,
-- if any, are noted in the documentation for each method.
-- Use the Kind method to find out the kind of value before
-- calling kind-specific methods. Calling a method
-- inappropriate to the kind of type causes a run time panic.
-- 
-- The zero Value represents no value.
-- Its [Value.IsValid] method returns false, its Kind method returns [Invalid],
-- its String method returns "<invalid Value>", and all other methods panic.
-- Most functions and methods never return an invalid value.
-- If one does, its documentation states the conditions explicitly.
-- 
-- A Value can be used concurrently by multiple goroutines provided that
-- the underlying Go value can be used concurrently for the equivalent
-- direct operations.
-- 
-- To compare two Values, compare the results of the Interface method.
-- Using == on two Values does not compare the underlying values
-- they represent.
---@class reflect.Value
local Value = {}
reflect.Value = Value

---create Go reflect.Value
---@param value? any
---@return reflect.Value "Value" 
function Value.New(value) end

---create Go reflect.Value
---@param value? table
---@return reflect.Value "Value" 
function Value.NewFromTable(value) end

---create Go reflect.Value
---@param value? string
---@return reflect.Value "Value" 
function Value.NewFromJson(value) end

---create Go reflect.Value
---@param value? userdata
---@return reflect.Value "Value" 
function Value.NewFromUserData(value) end

---flag
---reflect.flag
-- flag holds metadata about the value.
-- 
-- The lowest five bits give the Kind of the value, mirroring typ.Kind().
-- 
-- The next set of bits are flag bits:
-- 	- flagStickyRO: obtained via unexported not embedded field, so read-only
-- 	- flagEmbedRO: obtained via unexported embedded field, so read-only
-- 	- flagIndir: val holds a pointer to the data
-- 	- flagAddr: v.CanAddr is true (implies flagIndir and ptr is non-nil)
-- 	- flagMethod: v is a method value.
-- If ifaceIndir(typ), code can assume that flagIndir is set.
-- 
-- The remaining 22+ bits give a method number for method values.
-- If flag.kind() != Func, code can assume that flagMethod is unset.
---@type number
Value.flag = nil


---Addr
---func() reflect.Value
-- Addr returns a pointer value representing the address of v.
-- It panics if [Value.CanAddr] returns false.
-- Addr is typically used to obtain a pointer to a struct field
-- or slice element in order to call a method that requires a
-- pointer receiver.
---@return reflect.Value r1 "reflect.Value"
function Value:Addr() end


---Bool
---func() bool
-- Bool returns v's underlying value.
-- It panics if v's kind is not [Bool].
---@return boolean r1 "bool"
function Value:Bool() end


---Bytes
---func() []byte
-- Bytes returns v's underlying value.
-- It panics if v's underlying value is not a slice of bytes or
-- an addressable array of bytes.
---@return string r1 "[]byte"
function Value:Bytes() end


---CanAddr
---func() bool
-- CanAddr reports whether the value's address can be obtained with [Value.Addr].
-- Such values are called addressable. A value is addressable if it is
-- an element of a slice, an element of an addressable array,
-- a field of an addressable struct, or the result of dereferencing a pointer.
-- If CanAddr returns false, calling [Value.Addr] will panic.
---@return boolean r1 "bool"
function Value:CanAddr() end


---CanSet
---func() bool
-- CanSet reports whether the value of v can be changed.
-- A [Value] can be changed only if it is addressable and was not
-- obtained by the use of unexported struct fields.
-- If CanSet returns false, calling [Value.Set] or any type-specific
-- setter (e.g., [Value.SetBool], [Value.SetInt]) will panic.
---@return boolean r1 "bool"
function Value:CanSet() end


---Call
---func([]reflect.Value) []reflect.Value
-- Call calls the function v with the input arguments in.
-- For example, if len(in) == 3, v.Call(in) represents the Go call v(in[0], in[1], in[2]).
-- Call panics if v's Kind is not [Func].
-- It returns the output results as Values.
-- As in Go, each input argument must be assignable to the
-- type of the function's corresponding input parameter.
-- If v is a variadic function, Call creates the variadic slice parameter
-- itself, copying in the corresponding values.
---@param _in reflect.Value[] "[]reflect.Value"
---@return reflect.Value[] r1 "[]reflect.Value"
function Value:Call(_in) end


---CallSlice
---func([]reflect.Value) []reflect.Value
-- CallSlice calls the variadic function v with the input arguments in,
-- assigning the slice in[len(in)-1] to v's final variadic argument.
-- For example, if len(in) == 3, v.CallSlice(in) represents the Go call v(in[0], in[1], in[2]...).
-- CallSlice panics if v's Kind is not [Func] or if v is not variadic.
-- It returns the output results as Values.
-- As in Go, each input argument must be assignable to the
-- type of the function's corresponding input parameter.
---@param _in reflect.Value[] "[]reflect.Value"
---@return reflect.Value[] r1 "[]reflect.Value"
function Value:CallSlice(_in) end


---Cap
---func() int
-- Cap returns v's capacity.
-- It panics if v's Kind is not [Array], [Chan], [Slice] or pointer to [Array].
---@return number r1 "int"
function Value:Cap() end


---Close
---func()
-- Close closes the channel v.
-- It panics if v's Kind is not [Chan] or
-- v is a receive-only channel.
function Value:Close() end


---CanComplex
---func() bool
-- CanComplex reports whether [Value.Complex] can be used without panicking.
---@return boolean r1 "bool"
function Value:CanComplex() end


---Complex
---func() complex128
-- Complex returns v's underlying value, as a complex128.
-- It panics if v's Kind is not [Complex64] or [Complex128]
---@return any r1 "complex128"
function Value:Complex() end


---Elem
---func() reflect.Value
-- Elem returns the value that the interface v contains
-- or that the pointer v points to.
-- It panics if v's Kind is not [Interface] or [Pointer].
-- It returns the zero Value if v is nil.
---@return reflect.Value r1 "reflect.Value"
function Value:Elem() end


---Field
---func(int) reflect.Value
-- Field returns the i'th field of the struct v.
-- It panics if v's Kind is not [Struct] or i is out of range.
---@param i number "int"
---@return reflect.Value r1 "reflect.Value"
function Value:Field(i) end


---FieldByIndex
---func([]int) reflect.Value
-- FieldByIndex returns the nested field corresponding to index.
-- It panics if evaluation requires stepping through a nil
-- pointer or a field that is not a struct.
---@param index int[] "[]int"
---@return reflect.Value r1 "reflect.Value"
function Value:FieldByIndex(index) end


---FieldByIndexErr
---func([]int) (reflect.Value, error)
-- FieldByIndexErr returns the nested field corresponding to index.
-- It returns an error if evaluation requires stepping through a nil
-- pointer, but panics if it must step through a field that
-- is not a struct.
---@param index int[] "[]int"
---@return reflect.Value r1 "reflect.Value"
---@return string|nil r2 "error"
function Value:FieldByIndexErr(index) end


---FieldByName
---func(string) reflect.Value
-- FieldByName returns the struct field with the given name.
-- It returns the zero Value if no field was found.
-- It panics if v's Kind is not [Struct].
---@param name string "string"
---@return reflect.Value r1 "reflect.Value"
function Value:FieldByName(name) end


---FieldByNameFunc
---func(func(string) bool) reflect.Value
-- FieldByNameFunc returns the struct field with a name
-- that satisfies the match function.
-- It panics if v's Kind is not [Struct].
-- It returns the zero Value if no field was found.
---@param match function "func(string) bool"
---@return reflect.Value r1 "reflect.Value"
function Value:FieldByNameFunc(match) end


---CanFloat
---func() bool
-- CanFloat reports whether [Value.Float] can be used without panicking.
---@return boolean r1 "bool"
function Value:CanFloat() end


---Float
---func() float64
-- Float returns v's underlying value, as a float64.
-- It panics if v's Kind is not [Float32] or [Float64]
---@return number r1 "float64"
function Value:Float() end


---Index
---func(int) reflect.Value
-- Index returns v's i'th element.
-- It panics if v's Kind is not [Array], [Slice], or [String] or i is out of range.
---@param i number "int"
---@return reflect.Value r1 "reflect.Value"
function Value:Index(i) end


---CanInt
---func() bool
-- CanInt reports whether Int can be used without panicking.
---@return boolean r1 "bool"
function Value:CanInt() end


---Int
---func() int64
-- Int returns v's underlying value, as an int64.
-- It panics if v's Kind is not [Int], [Int8], [Int16], [Int32], or [Int64].
---@return number r1 "int64"
function Value:Int() end


---CanInterface
---func() bool
-- CanInterface reports whether [Value.Interface] can be used without panicking.
---@return boolean r1 "bool"
function Value:CanInterface() end


---Interface
---func() any
-- Interface returns v's current value as an interface{}.
-- It is equivalent to:
-- 
-- 	var i interface{} = (v's underlying value)
-- 
-- It panics if the Value was obtained by accessing
-- unexported struct fields.
---@return any i "any"
function Value:Interface() end


---InterfaceData
---func() [2]uintptr
-- InterfaceData returns a pair of unspecified uintptr values.
-- It panics if v's Kind is not Interface.
-- 
-- In earlier versions of Go, this function returned the interface's
-- value as a uintptr pair. As of Go 1.4, the implementation of
-- interface values precludes any defined use of InterfaceData.
-- 
-- Deprecated: The memory representation of interface values is not
-- compatible with InterfaceData.
---@return uintptr[] r1 "[2]uintptr"
function Value:InterfaceData() end


---IsNil
---func() bool
-- IsNil reports whether its argument v is nil. The argument must be
-- a chan, func, interface, map, pointer, or slice value; if it is
-- not, IsNil panics. Note that IsNil is not always equivalent to a
-- regular comparison with nil in Go. For example, if v was created
-- by calling [ValueOf] with an uninitialized interface variable i,
-- i==nil will be true but v.IsNil will panic as v will be the zero
-- Value.
---@return boolean r1 "bool"
function Value:IsNil() end


---IsValid
---func() bool
-- IsValid reports whether v represents a value.
-- It returns false if v is the zero Value.
-- If [Value.IsValid] returns false, all other methods except String panic.
-- Most functions and methods never return an invalid Value.
-- If one does, its documentation states the conditions explicitly.
---@return boolean r1 "bool"
function Value:IsValid() end


---IsZero
---func() bool
-- IsZero reports whether v is the zero value for its type.
-- It panics if the argument is invalid.
---@return boolean r1 "bool"
function Value:IsZero() end


---SetZero
---func()
-- SetZero sets v to be the zero value of v's type.
-- It panics if [Value.CanSet] returns false.
function Value:SetZero() end


---Kind
---func() reflect.Kind
-- Kind returns v's Kind.
-- If v is the zero Value ([Value.IsValid] returns false), Kind returns Invalid.
---@return number r1 "reflect.Kind"
function Value:Kind() end


---Len
---func() int
-- Len returns v's length.
-- It panics if v's Kind is not [Array], [Chan], [Map], [Slice], [String], or pointer to [Array].
---@return number r1 "int"
function Value:Len() end


---Method
---func(int) reflect.Value
-- Method returns a function value corresponding to v's i'th method.
-- The arguments to a Call on the returned function should not include
-- a receiver; the returned function will always use v as the receiver.
-- Method panics if i is out of range or if v is a nil interface value.
---@param i number "int"
---@return reflect.Value r1 "reflect.Value"
function Value:Method(i) end


---NumMethod
---func() int
-- NumMethod returns the number of methods in the value's method set.
-- 
-- For a non-interface type, it returns the number of exported methods.
-- 
-- For an interface type, it returns the number of exported and unexported methods.
---@return number r1 "int"
function Value:NumMethod() end


---MethodByName
---func(string) reflect.Value
-- MethodByName returns a function value corresponding to the method
-- of v with the given name.
-- The arguments to a Call on the returned function should not include
-- a receiver; the returned function will always use v as the receiver.
-- It returns the zero Value if no method was found.
---@param name string "string"
---@return reflect.Value r1 "reflect.Value"
function Value:MethodByName(name) end


---NumField
---func() int
-- NumField returns the number of fields in the struct v.
-- It panics if v's Kind is not [Struct].
---@return number r1 "int"
function Value:NumField() end


---OverflowComplex
---func(complex128) bool
-- OverflowComplex reports whether the complex128 x cannot be represented by v's type.
-- It panics if v's Kind is not [Complex64] or [Complex128].
---@param x any "complex128"
---@return boolean r1 "bool"
function Value:OverflowComplex(x) end


---OverflowFloat
---func(float64) bool
-- OverflowFloat reports whether the float64 x cannot be represented by v's type.
-- It panics if v's Kind is not [Float32] or [Float64].
---@param x number "float64"
---@return boolean r1 "bool"
function Value:OverflowFloat(x) end


---OverflowInt
---func(int64) bool
-- OverflowInt reports whether the int64 x cannot be represented by v's type.
-- It panics if v's Kind is not [Int], [Int8], [Int16], [Int32], or [Int64].
---@param x number "int64"
---@return boolean r1 "bool"
function Value:OverflowInt(x) end


---OverflowUint
---func(uint64) bool
-- OverflowUint reports whether the uint64 x cannot be represented by v's type.
-- It panics if v's Kind is not [Uint], [Uintptr], [Uint8], [Uint16], [Uint32], or [Uint64].
---@param x number "uint64"
---@return boolean r1 "bool"
function Value:OverflowUint(x) end


---Pointer
---func() uintptr
-- Pointer returns v's value as a uintptr.
-- It panics if v's Kind is not [Chan], [Func], [Map], [Pointer], [Slice], [String], or [UnsafePointer].
-- 
-- If v's Kind is [Func], the returned pointer is an underlying
-- code pointer, but not necessarily enough to identify a
-- single function uniquely. The only guarantee is that the
-- result is zero if and only if v is a nil func Value.
-- 
-- If v's Kind is [Slice], the returned pointer is to the first
-- element of the slice. If the slice is nil the returned value
-- is 0.  If the slice is empty but non-nil the return value is non-zero.
-- 
-- If v's Kind is [String], the returned pointer is to the first
-- element of the underlying bytes of string.
-- 
-- It's preferred to use uintptr(Value.UnsafePointer()) to get the equivalent result.
---@return number r1 "uintptr"
function Value:Pointer() end


---Recv
---func() (reflect.Value, bool)
-- Recv receives and returns a value from the channel v.
-- It panics if v's Kind is not [Chan].
-- The receive blocks until a value is ready.
-- The boolean value ok is true if the value x corresponds to a send
-- on the channel, false if it is a zero value received because the channel is closed.
---@return reflect.Value x "reflect.Value"
---@return boolean ok "bool"
function Value:Recv() end


---Send
---func(reflect.Value)
-- Send sends x on the channel v.
-- It panics if v's kind is not [Chan] or if x's type is not the same type as v's element type.
-- As in Go, x's value must be assignable to the channel's element type.
---@param x reflect.Value "reflect.Value"
function Value:Send(x) end


---Set
---func(reflect.Value)
-- Set assigns x to the value v.
-- It panics if [Value.CanSet] returns false.
-- As in Go, x's value must be assignable to v's type and
-- must not be derived from an unexported field.
---@param x reflect.Value "reflect.Value"
function Value:Set(x) end


---SetBool
---func(bool)
-- SetBool sets v's underlying value.
-- It panics if v's Kind is not [Bool] or if [Value.CanSet] returns false.
---@param x boolean "bool"
function Value:SetBool(x) end


---SetBytes
---func([]byte)
-- SetBytes sets v's underlying value.
-- It panics if v's underlying value is not a slice of bytes
-- or if [Value.CanSet] returns false.
---@param x string "[]byte"
function Value:SetBytes(x) end


---SetComplex
---func(complex128)
-- SetComplex sets v's underlying value to x.
-- It panics if v's Kind is not [Complex64] or [Complex128],
-- or if [Value.CanSet] returns false.
---@param x any "complex128"
function Value:SetComplex(x) end


---SetFloat
---func(float64)
-- SetFloat sets v's underlying value to x.
-- It panics if v's Kind is not [Float32] or [Float64],
-- or if [Value.CanSet] returns false.
---@param x number "float64"
function Value:SetFloat(x) end


---SetInt
---func(int64)
-- SetInt sets v's underlying value to x.
-- It panics if v's Kind is not [Int], [Int8], [Int16], [Int32], or [Int64],
-- or if [Value.CanSet] returns false.
---@param x number "int64"
function Value:SetInt(x) end


---SetLen
---func(int)
-- SetLen sets v's length to n.
-- It panics if v's Kind is not [Slice], or if n is negative or
-- greater than the capacity of the slice,
-- or if [Value.CanSet] returns false.
---@param n number "int"
function Value:SetLen(n) end


---SetCap
---func(int)
-- SetCap sets v's capacity to n.
-- It panics if v's Kind is not [Slice], or if n is smaller than the length or
-- greater than the capacity of the slice,
-- or if [Value.CanSet] returns false.
---@param n number "int"
function Value:SetCap(n) end


---SetUint
---func(uint64)
-- SetUint sets v's underlying value to x.
-- It panics if v's Kind is not [Uint], [Uintptr], [Uint8], [Uint16], [Uint32], or [Uint64],
-- or if [Value.CanSet] returns false.
---@param x number "uint64"
function Value:SetUint(x) end


---SetPointer
---func(Pointer)
-- SetPointer sets the [unsafe.Pointer] value v to x.
-- It panics if v's Kind is not [UnsafePointer]
-- or if [Value.CanSet] returns false.
---@param x any "Pointer"
function Value:SetPointer(x) end


---SetString
---func(string)
-- SetString sets v's underlying value to x.
-- It panics if v's Kind is not [String] or if [Value.CanSet] returns false.
---@param x string "string"
function Value:SetString(x) end


---Slice
---func(int, int) reflect.Value
-- Slice returns v[i:j].
-- It panics if v's Kind is not [Array], [Slice] or [String], or if v is an unaddressable array,
-- or if the indexes are out of bounds.
---@param i number "int"
---@param j number "int"
---@return reflect.Value r1 "reflect.Value"
function Value:Slice(i, j) end


---Slice3
---func(int, int, int) reflect.Value
-- Slice3 is the 3-index form of the slice operation: it returns v[i:j:k].
-- It panics if v's Kind is not [Array] or [Slice], or if v is an unaddressable array,
-- or if the indexes are out of bounds.
---@param i number "int"
---@param j number "int"
---@param k number "int"
---@return reflect.Value r1 "reflect.Value"
function Value:Slice3(i, j, k) end


---String
---func() string
-- String returns the string v's underlying value, as a string.
-- String is a special case because of Go's String method convention.
-- Unlike the other getters, it does not panic if v's Kind is not [String].
-- Instead, it returns a string of the form "<T value>" where T is v's type.
-- The fmt package treats Values specially. It does not call their String
-- method implicitly but instead prints the concrete values they hold.
---@return string r1 "string"
function Value:String() end


---TryRecv
---func() (reflect.Value, bool)
-- TryRecv attempts to receive a value from the channel v but will not block.
-- It panics if v's Kind is not [Chan].
-- If the receive delivers a value, x is the transferred value and ok is true.
-- If the receive cannot finish without blocking, x is the zero Value and ok is false.
-- If the channel is closed, x is the zero value for the channel's element type and ok is false.
---@return reflect.Value x "reflect.Value"
---@return boolean ok "bool"
function Value:TryRecv() end


---TrySend
---func(reflect.Value) bool
-- TrySend attempts to send x on the channel v but will not block.
-- It panics if v's Kind is not [Chan].
-- It reports whether the value was sent.
-- As in Go, x's value must be assignable to the channel's element type.
---@param x reflect.Value "reflect.Value"
---@return boolean r1 "bool"
function Value:TrySend(x) end


---Type
---func() reflect.Type
-- Type returns v's type.
---@return reflect.Type r1 "reflect.Type"
function Value:Type() end


---CanUint
---func() bool
-- CanUint reports whether [Value.Uint] can be used without panicking.
---@return boolean r1 "bool"
function Value:CanUint() end


---Uint
---func() uint64
-- Uint returns v's underlying value, as a uint64.
-- It panics if v's Kind is not [Uint], [Uintptr], [Uint8], [Uint16], [Uint32], or [Uint64].
---@return number r1 "uint64"
function Value:Uint() end


---UnsafeAddr
---func() uintptr
-- UnsafeAddr returns a pointer to v's data, as a uintptr.
-- It panics if v is not addressable.
-- 
-- It's preferred to use uintptr(Value.Addr().UnsafePointer()) to get the equivalent result.
---@return number r1 "uintptr"
function Value:UnsafeAddr() end


---UnsafePointer
---func() Pointer
-- UnsafePointer returns v's value as a [unsafe.Pointer].
-- It panics if v's Kind is not [Chan], [Func], [Map], [Pointer], [Slice], [String] or [UnsafePointer].
-- 
-- If v's Kind is [Func], the returned pointer is an underlying
-- code pointer, but not necessarily enough to identify a
-- single function uniquely. The only guarantee is that the
-- result is zero if and only if v is a nil func Value.
-- 
-- If v's Kind is [Slice], the returned pointer is to the first
-- element of the slice. If the slice is nil the returned value
-- is nil.  If the slice is empty but non-nil the return value is non-nil.
-- 
-- If v's Kind is [String], the returned pointer is to the first
-- element of the underlying bytes of string.
---@return any r1 "Pointer"
function Value:UnsafePointer() end


---Grow
---func(int)
-- Grow increases the slice's capacity, if necessary, to guarantee space for
-- another n elements. After Grow(n), at least n elements can be appended
-- to the slice without another allocation.
-- 
-- It panics if v's Kind is not a [Slice], or if n is negative or too large to
-- allocate the memory, or if [Value.CanSet] returns false.
---@param n number "int"
function Value:Grow(n) end


---Clear
---func()
-- Clear clears the contents of a map or zeros the contents of a slice.
-- 
-- It panics if v's Kind is not [Map] or [Slice].
function Value:Clear() end


---Convert
---func(reflect.Type) reflect.Value
-- Convert returns the value v converted to type t.
-- If the usual Go conversion rules do not allow conversion
-- of the value v to type t, or if converting v to type t panics, Convert panics.
---@param t reflect.Type "reflect.Type"
---@return reflect.Value r1 "reflect.Value"
function Value:Convert(t) end


---CanConvert
---func(reflect.Type) bool
-- CanConvert reports whether the value v can be converted to type t.
-- If v.CanConvert(t) returns true then v.Convert(t) will not panic.
---@param t reflect.Type "reflect.Type"
---@return boolean r1 "bool"
function Value:CanConvert(t) end


---Comparable
---func() bool
-- Comparable reports whether the value v is comparable.
-- If the type of v is an interface, this checks the dynamic type.
-- If this reports true then v.Interface() == x will not panic for any x,
-- nor will v.Equal(u) for any Value u.
---@return boolean r1 "bool"
function Value:Comparable() end


---Equal
---func(reflect.Value) bool
-- Equal reports true if v is equal to u.
-- For two invalid values, Equal will report true.
-- For an interface value, Equal will compare the value within the interface.
-- Otherwise, If the values have different types, Equal will report false.
-- Otherwise, for arrays and structs Equal will compare each element in order,
-- and report false if it finds non-equal elements.
-- During all comparisons, if values of the same type are compared,
-- and the type is not comparable, Equal will panic.
---@param u reflect.Value "reflect.Value"
---@return boolean r1 "bool"
function Value:Equal(u) end


---Seq
---func() iter.Seq
-- Seq returns an iter.Seq[Value] that loops over the elements of v.
-- If v's kind is Func, it must be a function that has no results and
-- that takes a single argument of type func(T) bool for some type T.
-- If v's kind is Pointer, the pointer element type must have kind Array.
-- Otherwise v's kind must be Int, Int8, Int16, Int32, Int64,
-- Uint, Uint8, Uint16, Uint32, Uint64, Uintptr,
-- Array, Chan, Map, Slice, or String.
---@return iter.Seq[reflect.Value] r1 "iter.Seq"
function Value:Seq() end


---Seq2
---func() iter.Seq2
-- Seq2 returns an iter.Seq2[Value, Value] that loops over the elements of v.
-- If v's kind is Func, it must be a function that has no results and
-- that takes a single argument of type func(K, V) bool for some type K, V.
-- If v's kind is Pointer, the pointer element type must have kind Array.
-- Otherwise v's kind must be Array, Map, Slice, or String.
---@return iter.Seq2[reflect.Value, reflect.Value] r1 "iter.Seq2"
function Value:Seq2() end


-- A ValueError occurs when a Value method is invoked on
-- a [Value] that does not support it. Such cases are documented
-- in the description of each method.
---@class reflect.ValueError
local ValueError = {}
reflect.ValueError = ValueError

---create Go reflect.ValueError
---@param value? any
---@return reflect.ValueError "ValueError" 
function ValueError.New(value) end

---create Go reflect.ValueError
---@param value? table
---@return reflect.ValueError "ValueError" 
function ValueError.NewFromTable(value) end

---create Go reflect.ValueError
---@param value? string
---@return reflect.ValueError "ValueError" 
function ValueError.NewFromJson(value) end

---create Go reflect.ValueError
---@param value? userdata
---@return reflect.ValueError "ValueError" 
function ValueError.NewFromUserData(value) end

---Method
---string
---@type string
ValueError.Method = nil

---Kind
---reflect.Kind
---@type number
ValueError.Kind = nil


---Error
---func() string
---@return string r1 "string"
function ValueError:Error() end


-- Append appends the values x to a slice s and returns the resulting slice.
-- As in Go, each x's value must be assignable to the slice's element type.

---Append
---func(reflect.Value, ...reflect.Value) reflect.Value
-- Append appends the values x to a slice s and returns the resulting slice.
-- As in Go, each x's value must be assignable to the slice's element type.
---@param s reflect.Value "reflect.Value"
---@param ... reflect.Value "[]reflect.Value"
---@return reflect.Value r1 "reflect.Value"
function reflect.Append(s, ...) end


-- AppendSlice appends a slice t to a slice s and returns the resulting slice.
-- The slices s and t must have the same element type.

---AppendSlice
---func(reflect.Value, reflect.Value) reflect.Value
-- AppendSlice appends a slice t to a slice s and returns the resulting slice.
-- The slices s and t must have the same element type.
---@param s reflect.Value "reflect.Value"
---@param t reflect.Value "reflect.Value"
---@return reflect.Value r1 "reflect.Value"
function reflect.AppendSlice(s, t) end


-- ArenaNew returns a [Value] representing a pointer to a new zero value for the
-- specified type, allocating storage for it in the provided arena. That is,
-- the returned Value's Type is [PointerTo](typ).

---ArenaNew
---func(invalid type, reflect.Type) reflect.Value
-- ArenaNew returns a [Value] representing a pointer to a new zero value for the
-- specified type, allocating storage for it in the provided arena. That is,
-- the returned Value's Type is [PointerTo](typ).
---@param a nil "invalid type"
---@param typ reflect.Type "reflect.Type"
---@return reflect.Value r1 "reflect.Value"
function reflect.ArenaNew(a, typ) end


-- ArrayOf returns the array type with the given length and element type.
-- For example, if t represents int, ArrayOf(5, t) represents [5]int.
-- 
-- If the resulting type would be larger than the available address space,
-- ArrayOf panics.

---ArrayOf
---func(int, reflect.Type) reflect.Type
-- ArrayOf returns the array type with the given length and element type.
-- For example, if t represents int, ArrayOf(5, t) represents [5]int.
-- 
-- If the resulting type would be larger than the available address space,
-- ArrayOf panics.
---@param length number "int"
---@param elem reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.ArrayOf(length, elem) end


-- ChanOf returns the channel type with the given direction and element type.
-- For example, if t represents int, ChanOf(RecvDir, t) represents <-chan int.
-- 
-- The gc runtime imposes a limit of 64 kB on channel element types.
-- If t's size is equal to or exceeds this limit, ChanOf panics.

---ChanOf
---func(reflect.ChanDir, reflect.Type) reflect.Type
-- ChanOf returns the channel type with the given direction and element type.
-- For example, if t represents int, ChanOf(RecvDir, t) represents <-chan int.
-- 
-- The gc runtime imposes a limit of 64 kB on channel element types.
-- If t's size is equal to or exceeds this limit, ChanOf panics.
---@param dir number "reflect.ChanDir"
---@param t reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.ChanOf(dir, t) end


-- Copy copies the contents of src into dst until either
-- dst has been filled or src has been exhausted.
-- It returns the number of elements copied.
-- Dst and src each must have kind [Slice] or [Array], and
-- dst and src must have the same element type.
-- It dst is an [Array], it panics if [Value.CanSet] returns false.
-- 
-- As a special case, src can have kind [String] if the element type of dst is kind [Uint8].

---Copy
---func(reflect.Value, reflect.Value) int
-- Copy copies the contents of src into dst until either
-- dst has been filled or src has been exhausted.
-- It returns the number of elements copied.
-- Dst and src each must have kind [Slice] or [Array], and
-- dst and src must have the same element type.
-- It dst is an [Array], it panics if [Value.CanSet] returns false.
-- 
-- As a special case, src can have kind [String] if the element type of dst is kind [Uint8].
---@param dst reflect.Value "reflect.Value"
---@param src reflect.Value "reflect.Value"
---@return number r1 "int"
function reflect.Copy(dst, src) end


-- DeepEqual reports whether x and y are “deeply equal,” defined as follows.
-- Two values of identical type are deeply equal if one of the following cases applies.
-- Values of distinct types are never deeply equal.
-- 
-- Array values are deeply equal when their corresponding elements are deeply equal.
-- 
-- Struct values are deeply equal if their corresponding fields,
-- both exported and unexported, are deeply equal.
-- 
-- Func values are deeply equal if both are nil; otherwise they are not deeply equal.
-- 
-- Interface values are deeply equal if they hold deeply equal concrete values.
-- 
-- Map values are deeply equal when all of the following are true:
-- they are both nil or both non-nil, they have the same length,
-- and either they are the same map object or their corresponding keys
-- (matched using Go equality) map to deeply equal values.
-- 
-- Pointer values are deeply equal if they are equal using Go's == operator
-- or if they point to deeply equal values.
-- 
-- Slice values are deeply equal when all of the following are true:
-- they are both nil or both non-nil, they have the same length,
-- and either they point to the same initial entry of the same underlying array
-- (that is, &x[0] == &y[0]) or their corresponding elements (up to length) are deeply equal.
-- Note that a non-nil empty slice and a nil slice (for example, []byte{} and []byte(nil))
-- are not deeply equal.
-- 
-- Other values - numbers, bools, strings, and channels - are deeply equal
-- if they are equal using Go's == operator.
-- 
-- In general DeepEqual is a recursive relaxation of Go's == operator.
-- However, this idea is impossible to implement without some inconsistency.
-- Specifically, it is possible for a value to be unequal to itself,
-- either because it is of func type (uncomparable in general)
-- or because it is a floating-point NaN value (not equal to itself in floating-point comparison),
-- or because it is an array, struct, or interface containing
-- such a value.
-- On the other hand, pointer values are always equal to themselves,
-- even if they point at or contain such problematic values,
-- because they compare equal using Go's == operator, and that
-- is a sufficient condition to be deeply equal, regardless of content.
-- DeepEqual has been defined so that the same short-cut applies
-- to slices and maps: if x and y are the same slice or the same map,
-- they are deeply equal regardless of content.
-- 
-- As DeepEqual traverses the data values it may find a cycle. The
-- second and subsequent times that DeepEqual compares two pointer
-- values that have been compared before, it treats the values as
-- equal rather than examining the values to which they point.
-- This ensures that DeepEqual terminates.

---DeepEqual
---func(any, any) bool
-- DeepEqual reports whether x and y are “deeply equal,” defined as follows.
-- Two values of identical type are deeply equal if one of the following cases applies.
-- Values of distinct types are never deeply equal.
-- 
-- Array values are deeply equal when their corresponding elements are deeply equal.
-- 
-- Struct values are deeply equal if their corresponding fields,
-- both exported and unexported, are deeply equal.
-- 
-- Func values are deeply equal if both are nil; otherwise they are not deeply equal.
-- 
-- Interface values are deeply equal if they hold deeply equal concrete values.
-- 
-- Map values are deeply equal when all of the following are true:
-- they are both nil or both non-nil, they have the same length,
-- and either they are the same map object or their corresponding keys
-- (matched using Go equality) map to deeply equal values.
-- 
-- Pointer values are deeply equal if they are equal using Go's == operator
-- or if they point to deeply equal values.
-- 
-- Slice values are deeply equal when all of the following are true:
-- they are both nil or both non-nil, they have the same length,
-- and either they point to the same initial entry of the same underlying array
-- (that is, &x[0] == &y[0]) or their corresponding elements (up to length) are deeply equal.
-- Note that a non-nil empty slice and a nil slice (for example, []byte{} and []byte(nil))
-- are not deeply equal.
-- 
-- Other values - numbers, bools, strings, and channels - are deeply equal
-- if they are equal using Go's == operator.
-- 
-- In general DeepEqual is a recursive relaxation of Go's == operator.
-- However, this idea is impossible to implement without some inconsistency.
-- Specifically, it is possible for a value to be unequal to itself,
-- either because it is of func type (uncomparable in general)
-- or because it is a floating-point NaN value (not equal to itself in floating-point comparison),
-- or because it is an array, struct, or interface containing
-- such a value.
-- On the other hand, pointer values are always equal to themselves,
-- even if they point at or contain such problematic values,
-- because they compare equal using Go's == operator, and that
-- is a sufficient condition to be deeply equal, regardless of content.
-- DeepEqual has been defined so that the same short-cut applies
-- to slices and maps: if x and y are the same slice or the same map,
-- they are deeply equal regardless of content.
-- 
-- As DeepEqual traverses the data values it may find a cycle. The
-- second and subsequent times that DeepEqual compares two pointer
-- values that have been compared before, it treats the values as
-- equal rather than examining the values to which they point.
-- This ensures that DeepEqual terminates.
---@param x any "any"
---@param y any "any"
---@return boolean r1 "bool"
function reflect.DeepEqual(x, y) end


-- FuncOf returns the function type with the given argument and result types.
-- For example if k represents int and e represents string,
-- FuncOf([]Type{k}, []Type{e}, false) represents func(int) string.
-- 
-- The variadic argument controls whether the function is variadic. FuncOf
-- panics if the in[len(in)-1] does not represent a slice and variadic is
-- true.

---FuncOf
---func([]reflect.Type, []reflect.Type, bool) reflect.Type
-- FuncOf returns the function type with the given argument and result types.
-- For example if k represents int and e represents string,
-- FuncOf([]Type{k}, []Type{e}, false) represents func(int) string.
-- 
-- The variadic argument controls whether the function is variadic. FuncOf
-- panics if the in[len(in)-1] does not represent a slice and variadic is
-- true.
---@param _in reflect.Type[] "[]reflect.Type"
---@param out reflect.Type[] "[]reflect.Type"
---@param variadic boolean "bool"
---@return reflect.Type r1 "reflect.Type"
function reflect.FuncOf(_in, out, variadic) end


-- Indirect returns the value that v points to.
-- If v is a nil pointer, Indirect returns a zero Value.
-- If v is not a pointer, Indirect returns v.

---Indirect
---func(reflect.Value) reflect.Value
-- Indirect returns the value that v points to.
-- If v is a nil pointer, Indirect returns a zero Value.
-- If v is not a pointer, Indirect returns v.
---@param v reflect.Value "reflect.Value"
---@return reflect.Value r1 "reflect.Value"
function reflect.Indirect(v) end


-- MakeChan creates a new channel with the specified type and buffer size.

---MakeChan
---func(reflect.Type, int) reflect.Value
-- MakeChan creates a new channel with the specified type and buffer size.
---@param typ reflect.Type "reflect.Type"
---@param buffer number "int"
---@return reflect.Value r1 "reflect.Value"
function reflect.MakeChan(typ, buffer) end


-- MakeFunc returns a new function of the given [Type]
-- that wraps the function fn. When called, that new function
-- does the following:
-- 
--   - converts its arguments to a slice of Values.
--   - runs results := fn(args).
--   - returns the results as a slice of Values, one per formal result.
-- 
-- The implementation fn can assume that the argument [Value] slice
-- has the number and type of arguments given by typ.
-- If typ describes a variadic function, the final Value is itself
-- a slice representing the variadic arguments, as in the
-- body of a variadic function. The result Value slice returned by fn
-- must have the number and type of results given by typ.
-- 
-- The [Value.Call] method allows the caller to invoke a typed function
-- in terms of Values; in contrast, MakeFunc allows the caller to implement
-- a typed function in terms of Values.
-- 
-- The Examples section of the documentation includes an illustration
-- of how to use MakeFunc to build a swap function for different types.

---MakeFunc
---func(reflect.Type, func([]reflect.Value) []reflect.Value) reflect.Value
-- MakeFunc returns a new function of the given [Type]
-- that wraps the function fn. When called, that new function
-- does the following:
-- 
--   - converts its arguments to a slice of Values.
--   - runs results := fn(args).
--   - returns the results as a slice of Values, one per formal result.
-- 
-- The implementation fn can assume that the argument [Value] slice
-- has the number and type of arguments given by typ.
-- If typ describes a variadic function, the final Value is itself
-- a slice representing the variadic arguments, as in the
-- body of a variadic function. The result Value slice returned by fn
-- must have the number and type of results given by typ.
-- 
-- The [Value.Call] method allows the caller to invoke a typed function
-- in terms of Values; in contrast, MakeFunc allows the caller to implement
-- a typed function in terms of Values.
-- 
-- The Examples section of the documentation includes an illustration
-- of how to use MakeFunc to build a swap function for different types.
---@param typ reflect.Type "reflect.Type"
---@param fn function "func([]reflect.Value) []reflect.Value"
---@return reflect.Value r1 "reflect.Value"
function reflect.MakeFunc(typ, fn) end


-- MakeMap creates a new map with the specified type.

---MakeMap
---func(reflect.Type) reflect.Value
-- MakeMap creates a new map with the specified type.
---@param typ reflect.Type "reflect.Type"
---@return reflect.Value r1 "reflect.Value"
function reflect.MakeMap(typ) end


-- MakeMapWithSize creates a new map with the specified type
-- and initial space for approximately n elements.

---MakeMapWithSize
---func(reflect.Type, int) reflect.Value
-- MakeMapWithSize creates a new map with the specified type
-- and initial space for approximately n elements.
---@param typ reflect.Type "reflect.Type"
---@param n number "int"
---@return reflect.Value r1 "reflect.Value"
function reflect.MakeMapWithSize(typ, n) end


-- MakeSlice creates a new zero-initialized slice value
-- for the specified slice type, length, and capacity.

---MakeSlice
---func(reflect.Type, int, int) reflect.Value
-- MakeSlice creates a new zero-initialized slice value
-- for the specified slice type, length, and capacity.
---@param typ reflect.Type "reflect.Type"
---@param len number "int"
---@param cap number "int"
---@return reflect.Value r1 "reflect.Value"
function reflect.MakeSlice(typ, len, cap) end


-- MapOf returns the map type with the given key and element types.
-- For example, if k represents int and e represents string,
-- MapOf(k, e) represents map[int]string.
-- 
-- If the key type is not a valid map key type (that is, if it does
-- not implement Go's == operator), MapOf panics.

---MapOf
---func(reflect.Type, reflect.Type) reflect.Type
-- MapOf returns the map type with the given key and element types.
-- For example, if k represents int and e represents string,
-- MapOf(k, e) represents map[int]string.
-- 
-- If the key type is not a valid map key type (that is, if it does
-- not implement Go's == operator), MapOf panics.
---@param key reflect.Type "reflect.Type"
---@param elem reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.MapOf(key, elem) end


-- New returns a Value representing a pointer to a new zero value
-- for the specified type. That is, the returned Value's Type is [PointerTo](typ).

---New
---func(reflect.Type) reflect.Value
-- New returns a Value representing a pointer to a new zero value
-- for the specified type. That is, the returned Value's Type is [PointerTo](typ).
---@param typ reflect.Type "reflect.Type"
---@return reflect.Value r1 "reflect.Value"
function reflect.New(typ) end


-- NewAt returns a Value representing a pointer to a value of the
-- specified type, using p as that pointer.

---NewAt
---func(reflect.Type, Pointer) reflect.Value
-- NewAt returns a Value representing a pointer to a value of the
-- specified type, using p as that pointer.
---@param typ reflect.Type "reflect.Type"
---@param p any "Pointer"
---@return reflect.Value r1 "reflect.Value"
function reflect.NewAt(typ, p) end


-- PointerTo returns the pointer type with element t.
-- For example, if t represents type Foo, PointerTo(t) represents *Foo.

---PointerTo
---func(reflect.Type) reflect.Type
-- PointerTo returns the pointer type with element t.
-- For example, if t represents type Foo, PointerTo(t) represents *Foo.
---@param t reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.PointerTo(t) end


-- PtrTo returns the pointer type with element t.
-- For example, if t represents type Foo, PtrTo(t) represents *Foo.
-- 
-- PtrTo is the old spelling of [PointerTo].
-- The two functions behave identically.
-- 
-- Deprecated: Superseded by [PointerTo].

---PtrTo
---func(reflect.Type) reflect.Type
-- PtrTo returns the pointer type with element t.
-- For example, if t represents type Foo, PtrTo(t) represents *Foo.
-- 
-- PtrTo is the old spelling of [PointerTo].
-- The two functions behave identically.
-- 
-- Deprecated: Superseded by [PointerTo].
---@param t reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.PtrTo(t) end


-- Select executes a select operation described by the list of cases.
-- Like the Go select statement, it blocks until at least one of the cases
-- can proceed, makes a uniform pseudo-random choice,
-- and then executes that case. It returns the index of the chosen case
-- and, if that case was a receive operation, the value received and a
-- boolean indicating whether the value corresponds to a send on the channel
-- (as opposed to a zero value received because the channel is closed).
-- Select supports a maximum of 65536 cases.

---Select
---func([]reflect.SelectCase) (int, reflect.Value, bool)
-- Select executes a select operation described by the list of cases.
-- Like the Go select statement, it blocks until at least one of the cases
-- can proceed, makes a uniform pseudo-random choice,
-- and then executes that case. It returns the index of the chosen case
-- and, if that case was a receive operation, the value received and a
-- boolean indicating whether the value corresponds to a send on the channel
-- (as opposed to a zero value received because the channel is closed).
-- Select supports a maximum of 65536 cases.
---@param cases reflect.SelectCase[] "[]reflect.SelectCase"
---@return number chosen "int"
---@return reflect.Value recv "reflect.Value"
---@return boolean recvOK "bool"
function reflect.Select(cases) end


-- SliceAt returns a [Value] representing a slice whose underlying
-- data starts at p, with length and capacity equal to n.
-- 
-- This is like [unsafe.Slice].

---SliceAt
---func(reflect.Type, Pointer, int) reflect.Value
-- SliceAt returns a [Value] representing a slice whose underlying
-- data starts at p, with length and capacity equal to n.
-- 
-- This is like [unsafe.Slice].
---@param typ reflect.Type "reflect.Type"
---@param p any "Pointer"
---@param n number "int"
---@return reflect.Value r1 "reflect.Value"
function reflect.SliceAt(typ, p, n) end


-- SliceOf returns the slice type with element type t.
-- For example, if t represents int, SliceOf(t) represents []int.

---SliceOf
---func(reflect.Type) reflect.Type
-- SliceOf returns the slice type with element type t.
-- For example, if t represents int, SliceOf(t) represents []int.
---@param t reflect.Type "reflect.Type"
---@return reflect.Type r1 "reflect.Type"
function reflect.SliceOf(t) end


-- StructOf returns the struct type containing fields.
-- The Offset and Index fields are ignored and computed as they would be
-- by the compiler.
-- 
-- StructOf currently does not support promoted methods of embedded fields
-- and panics if passed unexported StructFields.

---StructOf
---func([]reflect.StructField) reflect.Type
-- StructOf returns the struct type containing fields.
-- The Offset and Index fields are ignored and computed as they would be
-- by the compiler.
-- 
-- StructOf currently does not support promoted methods of embedded fields
-- and panics if passed unexported StructFields.
---@param fields reflect.StructField[] "[]reflect.StructField"
---@return reflect.Type r1 "reflect.Type"
function reflect.StructOf(fields) end


-- Swapper returns a function that swaps the elements in the provided
-- slice.
-- 
-- Swapper panics if the provided interface is not a slice.

---Swapper
---func(any) func(int, int)
-- Swapper returns a function that swaps the elements in the provided
-- slice.
-- 
-- Swapper panics if the provided interface is not a slice.
---@param slice any "any"
---@return function r1 "func(int, int)"
function reflect.Swapper(slice) end


-- TypeFor returns the [Type] that represents the type argument T.

---TypeFor
---func() reflect.Type
-- TypeFor returns the [Type] that represents the type argument T.
---@return reflect.Type r1 "reflect.Type"
function reflect.TypeFor() end


-- TypeOf returns the reflection [Type] that represents the dynamic type of i.
-- If i is a nil interface value, TypeOf returns nil.

---TypeOf
---func(any) reflect.Type
-- TypeOf returns the reflection [Type] that represents the dynamic type of i.
-- If i is a nil interface value, TypeOf returns nil.
---@param i any "any"
---@return reflect.Type r1 "reflect.Type"
function reflect.TypeOf(i) end


-- ValueOf returns a new Value initialized to the concrete value
-- stored in the interface i. ValueOf(nil) returns the zero Value.

---ValueOf
---func(any) reflect.Value
-- ValueOf returns a new Value initialized to the concrete value
-- stored in the interface i. ValueOf(nil) returns the zero Value.
---@param i any "any"
---@return reflect.Value r1 "reflect.Value"
function reflect.ValueOf(i) end


-- VisibleFields returns all the visible fields in t, which must be a
-- struct type. A field is defined as visible if it's accessible
-- directly with a FieldByName call. The returned fields include fields
-- inside anonymous struct members and unexported fields. They follow
-- the same order found in the struct, with anonymous fields followed
-- immediately by their promoted fields.
-- 
-- For each element e of the returned slice, the corresponding field
-- can be retrieved from a value v of type t by calling v.FieldByIndex(e.Index).

---VisibleFields
---func(reflect.Type) []reflect.StructField
-- VisibleFields returns all the visible fields in t, which must be a
-- struct type. A field is defined as visible if it's accessible
-- directly with a FieldByName call. The returned fields include fields
-- inside anonymous struct members and unexported fields. They follow
-- the same order found in the struct, with anonymous fields followed
-- immediately by their promoted fields.
-- 
-- For each element e of the returned slice, the corresponding field
-- can be retrieved from a value v of type t by calling v.FieldByIndex(e.Index).
---@param t reflect.Type "reflect.Type"
---@return reflect.StructField[] r1 "[]reflect.StructField"
function reflect.VisibleFields(t) end


-- Zero returns a Value representing the zero value for the specified type.
-- The result is different from the zero value of the Value struct,
-- which represents no value at all.
-- For example, Zero(TypeOf(42)) returns a Value with Kind [Int] and value 0.
-- The returned value is neither addressable nor settable.

---Zero
---func(reflect.Type) reflect.Value
-- Zero returns a Value representing the zero value for the specified type.
-- The result is different from the zero value of the Value struct,
-- which represents no value at all.
-- For example, Zero(TypeOf(42)) returns a Value with Kind [Int] and value 0.
-- The returned value is neither addressable nor settable.
---@param typ reflect.Type "reflect.Type"
---@return reflect.Value r1 "reflect.Value"
function reflect.Zero(typ) end


---Array
---reflect.Kind
---@type number
reflect.Array = nil

---Bool
---reflect.Kind
---@type number
reflect.Bool = nil

---BothDir
---reflect.ChanDir
---@type number
reflect.BothDir = nil

---Chan
---reflect.Kind
---@type number
reflect.Chan = nil

---Complex128
---reflect.Kind
---@type number
reflect.Complex128 = nil

---Complex64
---reflect.Kind
---@type number
reflect.Complex64 = nil

---Float32
---reflect.Kind
---@type number
reflect.Float32 = nil

---Float64
---reflect.Kind
---@type number
reflect.Float64 = nil

---Func
---reflect.Kind
---@type number
reflect.Func = nil

---Int
---reflect.Kind
---@type number
reflect.Int = nil

---Int16
---reflect.Kind
---@type number
reflect.Int16 = nil

---Int32
---reflect.Kind
---@type number
reflect.Int32 = nil

---Int64
---reflect.Kind
---@type number
reflect.Int64 = nil

---Int8
---reflect.Kind
---@type number
reflect.Int8 = nil

---Interface
---reflect.Kind
---@type number
reflect.Interface = nil

---Invalid
---reflect.Kind
---@type number
reflect.Invalid = nil

---Map
---reflect.Kind
---@type number
reflect.Map = nil

---Pointer
---reflect.Kind
---@type number
reflect.Pointer = nil

---Ptr
---reflect.Kind
-- Ptr is the old name for the [Pointer] kind.
---@type number
reflect.Ptr = nil

---RecvDir
---reflect.ChanDir
---@type number
reflect.RecvDir = nil

---SelectDefault
---reflect.SelectDir
---@type number
reflect.SelectDefault = nil

---SelectRecv
---reflect.SelectDir
---@type number
reflect.SelectRecv = nil

---SelectSend
---reflect.SelectDir
---@type number
reflect.SelectSend = nil

---SendDir
---reflect.ChanDir
---@type number
reflect.SendDir = nil

---Slice
---reflect.Kind
---@type number
reflect.Slice = nil

---String
---reflect.Kind
---@type number
reflect.String = nil

---Struct
---reflect.Kind
---@type number
reflect.Struct = nil

---Uint
---reflect.Kind
---@type number
reflect.Uint = nil

---Uint16
---reflect.Kind
---@type number
reflect.Uint16 = nil

---Uint32
---reflect.Kind
---@type number
reflect.Uint32 = nil

---Uint64
---reflect.Kind
---@type number
reflect.Uint64 = nil

---Uint8
---reflect.Kind
---@type number
reflect.Uint8 = nil

---Uintptr
---reflect.Kind
---@type number
reflect.Uintptr = nil

---UnsafePointer
---reflect.Kind
---@type number
reflect.UnsafePointer = nil

















return reflect