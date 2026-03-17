---@meta

error("DO NOT REQUIRE THIS FILE")


---@class json
json = {}


-- A Decoder reads and decodes JSON values from an input stream.
---@class json.Decoder
local Decoder = {}
json.Decoder = Decoder

---create Go json.Decoder
---@param value? any
---@return json.Decoder "Decoder" 
function Decoder.New(value) end

---create Go json.Decoder
---@param value? table
---@return json.Decoder "Decoder" 
function Decoder.NewFromTable(value) end

---create Go json.Decoder
---@param value? string
---@return json.Decoder "Decoder" 
function Decoder.NewFromJson(value) end

---create Go json.Decoder
---@param value? userdata
---@return json.Decoder "Decoder" 
function Decoder.NewFromUserData(value) end


---UseNumber
---func()
-- UseNumber causes the Decoder to unmarshal a number into an
-- interface value as a [Number] instead of as a float64.
function Decoder:UseNumber() end


---DisallowUnknownFields
---func()
-- DisallowUnknownFields causes the Decoder to return an error when the destination
-- is a struct and the input contains object keys which do not match any
-- non-ignored, exported fields in the destination.
function Decoder:DisallowUnknownFields() end


---Decode
---func(any) error
-- Decode reads the next JSON-encoded value from its
-- input and stores it in the value pointed to by v.
-- 
-- See the documentation for [Unmarshal] for details about
-- the conversion of JSON into a Go value.
---@param v any "any"
---@return string|nil r1 "error"
function Decoder:Decode(v) end


---Buffered
---func() io.Reader
-- Buffered returns a reader of the data remaining in the Decoder's
-- buffer. The reader is valid until the next call to [Decoder.Decode].
---@return io.Reader r1 "io.Reader"
function Decoder:Buffered() end


---Token
---func() (json.Token, error)
-- Token returns the next JSON token in the input stream.
-- At the end of the input stream, Token returns nil, [io.EOF].
-- 
-- Token guarantees that the delimiters [ ] { } it returns are
-- properly nested and matched: if Token encounters an unexpected
-- delimiter in the input, it will return an error.
-- 
-- The input stream consists of basic JSON values—bool, string,
-- number, and null—along with delimiters [ ] { } of type [Delim]
-- to mark the start and end of arrays and objects.
-- Commas and colons are elided.
---@return json.Token r1 "json.Token"
---@return string|nil r2 "error"
function Decoder:Token() end


---More
---func() bool
-- More reports whether there is another element in the
-- current array or object being parsed.
---@return boolean r1 "bool"
function Decoder:More() end


---InputOffset
---func() int64
-- InputOffset returns the input stream byte offset of the current decoder position.
-- The offset gives the location of the end of the most recently returned token
-- and the beginning of the next token.
---@return number r1 "int64"
function Decoder:InputOffset() end


-- A Delim is a JSON array or object delimiter, one of [ ] { or }.
---@class json.Delim
local Delim = {}
json.Delim = Delim

---create Go json.Delim
---@param value? any
---@return json.Delim "Delim" 
function Delim.New(value) end

---create Go json.Delim
---@param value? table
---@return json.Delim "Delim" 
function Delim.NewFromTable(value) end

---create Go json.Delim
---@param value? string
---@return json.Delim "Delim" 
function Delim.NewFromJson(value) end

---create Go json.Delim
---@param value? userdata
---@return json.Delim "Delim" 
function Delim.NewFromUserData(value) end


---String
---func() string
---@return string r1 "string"
function Delim:String() end


-- An Encoder writes JSON values to an output stream.
---@class json.Encoder
local Encoder = {}
json.Encoder = Encoder

---create Go json.Encoder
---@param value? any
---@return json.Encoder "Encoder" 
function Encoder.New(value) end

---create Go json.Encoder
---@param value? table
---@return json.Encoder "Encoder" 
function Encoder.NewFromTable(value) end

---create Go json.Encoder
---@param value? string
---@return json.Encoder "Encoder" 
function Encoder.NewFromJson(value) end

---create Go json.Encoder
---@param value? userdata
---@return json.Encoder "Encoder" 
function Encoder.NewFromUserData(value) end


---Encode
---func(any) error
-- Encode writes the JSON encoding of v to the stream,
-- with insignificant space characters elided,
-- followed by a newline character.
-- 
-- See the documentation for [Marshal] for details about the
-- conversion of Go values to JSON.
---@param v any "any"
---@return string|nil r1 "error"
function Encoder:Encode(v) end


---SetIndent
---func(string, string)
-- SetIndent instructs the encoder to format each subsequent encoded
-- value as if indented by the package-level function Indent(dst, src, prefix, indent).
-- Calling SetIndent("", "") disables indentation.
---@param prefix string "string"
---@param indent string "string"
function Encoder:SetIndent(prefix, indent) end


---SetEscapeHTML
---func(bool)
-- SetEscapeHTML specifies whether problematic HTML characters
-- should be escaped inside JSON quoted strings.
-- The default behavior is to escape &, <, and > to \u0026, \u003c, and \u003e
-- to avoid certain safety problems that can arise when embedding JSON in HTML.
-- 
-- In non-HTML settings where the escaping interferes with the readability
-- of the output, SetEscapeHTML(false) disables this behavior.
---@param on boolean "bool"
function Encoder:SetEscapeHTML(on) end


-- Before Go 1.2, an InvalidUTF8Error was returned by [Marshal] when
-- attempting to encode a string value with invalid UTF-8 sequences.
-- As of Go 1.2, [Marshal] instead coerces the string to valid UTF-8 by
-- replacing invalid bytes with the Unicode replacement rune U+FFFD.
-- 
-- Deprecated: No longer used; kept for compatibility.
---@class json.InvalidUTF8Error
local InvalidUTF8Error = {}
json.InvalidUTF8Error = InvalidUTF8Error

---create Go json.InvalidUTF8Error
---@param value? any
---@return json.InvalidUTF8Error "InvalidUTF8Error" 
function InvalidUTF8Error.New(value) end

---create Go json.InvalidUTF8Error
---@param value? table
---@return json.InvalidUTF8Error "InvalidUTF8Error" 
function InvalidUTF8Error.NewFromTable(value) end

---create Go json.InvalidUTF8Error
---@param value? string
---@return json.InvalidUTF8Error "InvalidUTF8Error" 
function InvalidUTF8Error.NewFromJson(value) end

---create Go json.InvalidUTF8Error
---@param value? userdata
---@return json.InvalidUTF8Error "InvalidUTF8Error" 
function InvalidUTF8Error.NewFromUserData(value) end

---S
---string
-- the whole string value that caused the error
---@type string
InvalidUTF8Error.S = nil


---Error
---func() string
---@return string r1 "string"
function InvalidUTF8Error:Error() end


-- An InvalidUnmarshalError describes an invalid argument passed to [Unmarshal].
-- (The argument to [Unmarshal] must be a non-nil pointer.)
---@class json.InvalidUnmarshalError
local InvalidUnmarshalError = {}
json.InvalidUnmarshalError = InvalidUnmarshalError

---create Go json.InvalidUnmarshalError
---@param value? any
---@return json.InvalidUnmarshalError "InvalidUnmarshalError" 
function InvalidUnmarshalError.New(value) end

---create Go json.InvalidUnmarshalError
---@param value? table
---@return json.InvalidUnmarshalError "InvalidUnmarshalError" 
function InvalidUnmarshalError.NewFromTable(value) end

---create Go json.InvalidUnmarshalError
---@param value? string
---@return json.InvalidUnmarshalError "InvalidUnmarshalError" 
function InvalidUnmarshalError.NewFromJson(value) end

---create Go json.InvalidUnmarshalError
---@param value? userdata
---@return json.InvalidUnmarshalError "InvalidUnmarshalError" 
function InvalidUnmarshalError.NewFromUserData(value) end

---Type
---reflect.Type
---@type reflect.Type
InvalidUnmarshalError.Type = nil


---Error
---func() string
---@return string r1 "string"
function InvalidUnmarshalError:Error() end


-- Marshaler is the interface implemented by types that
-- can marshal themselves into valid JSON.
---@class json.Marshaler
local Marshaler = {}
json.Marshaler = Marshaler

---create Go json.Marshaler
---@param value? any
---@return json.Marshaler "Marshaler" 
function Marshaler.New(value) end

---create Go json.Marshaler
---@param value? table
---@return json.Marshaler "Marshaler" 
function Marshaler.NewFromTable(value) end

---create Go json.Marshaler
---@param value? string
---@return json.Marshaler "Marshaler" 
function Marshaler.NewFromJson(value) end

---create Go json.Marshaler
---@param value? userdata
---@return json.Marshaler "Marshaler" 
function Marshaler.NewFromUserData(value) end


---MarshalJSON
---func() ([]byte, error)
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Marshaler:MarshalJSON() end


-- A MarshalerError represents an error from calling a
-- [Marshaler.MarshalJSON] or [encoding.TextMarshaler.MarshalText] method.
---@class json.MarshalerError
local MarshalerError = {}
json.MarshalerError = MarshalerError

---create Go json.MarshalerError
---@param value? any
---@return json.MarshalerError "MarshalerError" 
function MarshalerError.New(value) end

---create Go json.MarshalerError
---@param value? table
---@return json.MarshalerError "MarshalerError" 
function MarshalerError.NewFromTable(value) end

---create Go json.MarshalerError
---@param value? string
---@return json.MarshalerError "MarshalerError" 
function MarshalerError.NewFromJson(value) end

---create Go json.MarshalerError
---@param value? userdata
---@return json.MarshalerError "MarshalerError" 
function MarshalerError.NewFromUserData(value) end

---Type
---reflect.Type
---@type reflect.Type
MarshalerError.Type = nil

---Err
---error
---@type string|nil
MarshalerError.Err = nil


---Error
---func() string
---@return string r1 "string"
function MarshalerError:Error() end


---Unwrap
---func() error
-- Unwrap returns the underlying error.
---@return string|nil r1 "error"
function MarshalerError:Unwrap() end


-- A Number represents a JSON number literal.
---@class json.Number
local Number = {}
json.Number = Number

---create Go json.Number
---@param value? any
---@return json.Number "Number" 
function Number.New(value) end

---create Go json.Number
---@param value? table
---@return json.Number "Number" 
function Number.NewFromTable(value) end

---create Go json.Number
---@param value? string
---@return json.Number "Number" 
function Number.NewFromJson(value) end

---create Go json.Number
---@param value? userdata
---@return json.Number "Number" 
function Number.NewFromUserData(value) end


---String
---func() string
-- String returns the literal text of the number.
---@return string r1 "string"
function Number:String() end


---Float64
---func() (float64, error)
-- Float64 returns the number as a float64.
---@return number r1 "float64"
---@return string|nil r2 "error"
function Number:Float64() end


---Int64
---func() (int64, error)
-- Int64 returns the number as an int64.
---@return number r1 "int64"
---@return string|nil r2 "error"
function Number:Int64() end


-- RawMessage is a raw encoded JSON value.
-- It implements [Marshaler] and [Unmarshaler] and can
-- be used to delay JSON decoding or precompute a JSON encoding.
---@class json.RawMessage
local RawMessage = {}
json.RawMessage = RawMessage

---create Go json.RawMessage
---@param value? any
---@return json.RawMessage "RawMessage" 
function RawMessage.New(value) end

---create Go json.RawMessage
---@param value? table
---@return json.RawMessage "RawMessage" 
function RawMessage.NewFromTable(value) end

---create Go json.RawMessage
---@param value? string
---@return json.RawMessage "RawMessage" 
function RawMessage.NewFromJson(value) end

---create Go json.RawMessage
---@param value? userdata
---@return json.RawMessage "RawMessage" 
function RawMessage.NewFromUserData(value) end


---MarshalJSON
---func() ([]byte, error)
-- MarshalJSON returns m as the JSON encoding of m.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function RawMessage:MarshalJSON() end


---UnmarshalJSON
---func([]byte) error
-- UnmarshalJSON sets *m to a copy of data.
---@param data string "[]byte"
---@return string|nil r1 "error"
function RawMessage:UnmarshalJSON(data) end


-- A SyntaxError is a description of a JSON syntax error.
-- [Unmarshal] will return a SyntaxError if the JSON can't be parsed.
---@class json.SyntaxError
local SyntaxError = {}
json.SyntaxError = SyntaxError

---create Go json.SyntaxError
---@param value? any
---@return json.SyntaxError "SyntaxError" 
function SyntaxError.New(value) end

---create Go json.SyntaxError
---@param value? table
---@return json.SyntaxError "SyntaxError" 
function SyntaxError.NewFromTable(value) end

---create Go json.SyntaxError
---@param value? string
---@return json.SyntaxError "SyntaxError" 
function SyntaxError.NewFromJson(value) end

---create Go json.SyntaxError
---@param value? userdata
---@return json.SyntaxError "SyntaxError" 
function SyntaxError.NewFromUserData(value) end

---Offset
---int64
-- error occurred after reading Offset bytes
---@type number
SyntaxError.Offset = nil


---Error
---func() string
---@return string r1 "string"
function SyntaxError:Error() end


-- A Token holds a value of one of these types:
-- 
--   - [Delim], for the four JSON delimiters [ ] { }
--   - bool, for JSON booleans
--   - float64, for JSON numbers
--   - [Number], for JSON numbers
--   - string, for JSON string literals
--   - nil, for JSON null
---@class json.Token
local Token = {}
json.Token = Token

---create Go json.Token
---@param value? any
---@return json.Token "Token" 
function Token.New(value) end

---create Go json.Token
---@param value? table
---@return json.Token "Token" 
function Token.NewFromTable(value) end

---create Go json.Token
---@param value? string
---@return json.Token "Token" 
function Token.NewFromJson(value) end

---create Go json.Token
---@param value? userdata
---@return json.Token "Token" 
function Token.NewFromUserData(value) end


-- An UnmarshalFieldError describes a JSON object key that
-- led to an unexported (and therefore unwritable) struct field.
-- 
-- Deprecated: No longer used; kept for compatibility.
---@class json.UnmarshalFieldError
local UnmarshalFieldError = {}
json.UnmarshalFieldError = UnmarshalFieldError

---create Go json.UnmarshalFieldError
---@param value? any
---@return json.UnmarshalFieldError "UnmarshalFieldError" 
function UnmarshalFieldError.New(value) end

---create Go json.UnmarshalFieldError
---@param value? table
---@return json.UnmarshalFieldError "UnmarshalFieldError" 
function UnmarshalFieldError.NewFromTable(value) end

---create Go json.UnmarshalFieldError
---@param value? string
---@return json.UnmarshalFieldError "UnmarshalFieldError" 
function UnmarshalFieldError.NewFromJson(value) end

---create Go json.UnmarshalFieldError
---@param value? userdata
---@return json.UnmarshalFieldError "UnmarshalFieldError" 
function UnmarshalFieldError.NewFromUserData(value) end

---Key
---string
---@type string
UnmarshalFieldError.Key = nil

---Type
---reflect.Type
---@type reflect.Type
UnmarshalFieldError.Type = nil

---Field
---reflect.StructField
---@type reflect.StructField
UnmarshalFieldError.Field = nil


---Error
---func() string
---@return string r1 "string"
function UnmarshalFieldError:Error() end


-- An UnmarshalTypeError describes a JSON value that was
-- not appropriate for a value of a specific Go type.
---@class json.UnmarshalTypeError
local UnmarshalTypeError = {}
json.UnmarshalTypeError = UnmarshalTypeError

---create Go json.UnmarshalTypeError
---@param value? any
---@return json.UnmarshalTypeError "UnmarshalTypeError" 
function UnmarshalTypeError.New(value) end

---create Go json.UnmarshalTypeError
---@param value? table
---@return json.UnmarshalTypeError "UnmarshalTypeError" 
function UnmarshalTypeError.NewFromTable(value) end

---create Go json.UnmarshalTypeError
---@param value? string
---@return json.UnmarshalTypeError "UnmarshalTypeError" 
function UnmarshalTypeError.NewFromJson(value) end

---create Go json.UnmarshalTypeError
---@param value? userdata
---@return json.UnmarshalTypeError "UnmarshalTypeError" 
function UnmarshalTypeError.NewFromUserData(value) end

---Value
---string
-- description of JSON value - "bool", "array", "number -5"
---@type string
UnmarshalTypeError.Value = nil

---Type
---reflect.Type
-- type of Go value it could not be assigned to
---@type reflect.Type
UnmarshalTypeError.Type = nil

---Offset
---int64
-- error occurred after reading Offset bytes
---@type number
UnmarshalTypeError.Offset = nil

---Struct
---string
-- name of the struct type containing the field
---@type string
UnmarshalTypeError.Struct = nil

---Field
---string
-- the full path from root node to the field, include embedded struct
---@type string
UnmarshalTypeError.Field = nil


---Error
---func() string
---@return string r1 "string"
function UnmarshalTypeError:Error() end


-- Unmarshaler is the interface implemented by types
-- that can unmarshal a JSON description of themselves.
-- The input can be assumed to be a valid encoding of
-- a JSON value. UnmarshalJSON must copy the JSON data
-- if it wishes to retain the data after returning.
---@class json.Unmarshaler
local Unmarshaler = {}
json.Unmarshaler = Unmarshaler

---create Go json.Unmarshaler
---@param value? any
---@return json.Unmarshaler "Unmarshaler" 
function Unmarshaler.New(value) end

---create Go json.Unmarshaler
---@param value? table
---@return json.Unmarshaler "Unmarshaler" 
function Unmarshaler.NewFromTable(value) end

---create Go json.Unmarshaler
---@param value? string
---@return json.Unmarshaler "Unmarshaler" 
function Unmarshaler.NewFromJson(value) end

---create Go json.Unmarshaler
---@param value? userdata
---@return json.Unmarshaler "Unmarshaler" 
function Unmarshaler.NewFromUserData(value) end


---UnmarshalJSON
---func([]byte) error
---@param a1 string "[]byte"
---@return string|nil r1 "error"
function Unmarshaler:UnmarshalJSON(a1) end


-- An UnsupportedTypeError is returned by [Marshal] when attempting
-- to encode an unsupported value type.
---@class json.UnsupportedTypeError
local UnsupportedTypeError = {}
json.UnsupportedTypeError = UnsupportedTypeError

---create Go json.UnsupportedTypeError
---@param value? any
---@return json.UnsupportedTypeError "UnsupportedTypeError" 
function UnsupportedTypeError.New(value) end

---create Go json.UnsupportedTypeError
---@param value? table
---@return json.UnsupportedTypeError "UnsupportedTypeError" 
function UnsupportedTypeError.NewFromTable(value) end

---create Go json.UnsupportedTypeError
---@param value? string
---@return json.UnsupportedTypeError "UnsupportedTypeError" 
function UnsupportedTypeError.NewFromJson(value) end

---create Go json.UnsupportedTypeError
---@param value? userdata
---@return json.UnsupportedTypeError "UnsupportedTypeError" 
function UnsupportedTypeError.NewFromUserData(value) end

---Type
---reflect.Type
---@type reflect.Type
UnsupportedTypeError.Type = nil


---Error
---func() string
---@return string r1 "string"
function UnsupportedTypeError:Error() end


-- An UnsupportedValueError is returned by [Marshal] when attempting
-- to encode an unsupported value.
---@class json.UnsupportedValueError
local UnsupportedValueError = {}
json.UnsupportedValueError = UnsupportedValueError

---create Go json.UnsupportedValueError
---@param value? any
---@return json.UnsupportedValueError "UnsupportedValueError" 
function UnsupportedValueError.New(value) end

---create Go json.UnsupportedValueError
---@param value? table
---@return json.UnsupportedValueError "UnsupportedValueError" 
function UnsupportedValueError.NewFromTable(value) end

---create Go json.UnsupportedValueError
---@param value? string
---@return json.UnsupportedValueError "UnsupportedValueError" 
function UnsupportedValueError.NewFromJson(value) end

---create Go json.UnsupportedValueError
---@param value? userdata
---@return json.UnsupportedValueError "UnsupportedValueError" 
function UnsupportedValueError.NewFromUserData(value) end

---Value
---reflect.Value
---@type reflect.Value
UnsupportedValueError.Value = nil

---Str
---string
---@type string
UnsupportedValueError.Str = nil


---Error
---func() string
---@return string r1 "string"
function UnsupportedValueError:Error() end


-- Compact appends to dst the JSON-encoded src with
-- insignificant space characters elided.

---Compact
---func(*bytes.Buffer, []byte) error
-- Compact appends to dst the JSON-encoded src with
-- insignificant space characters elided.
---@param dst bytes.Buffer "*bytes.Buffer"
---@param src string "[]byte"
---@return string|nil r1 "error"
function json.Compact(dst, src) end


-- HTMLEscape appends to dst the JSON-encoded src with <, >, &, U+2028 and U+2029
-- characters inside string literals changed to \u003c, \u003e, \u0026, \u2028, \u2029
-- so that the JSON will be safe to embed inside HTML <script> tags.
-- For historical reasons, web browsers don't honor standard HTML
-- escaping within <script> tags, so an alternative JSON encoding must be used.

---HTMLEscape
---func(*bytes.Buffer, []byte)
-- HTMLEscape appends to dst the JSON-encoded src with <, >, &, U+2028 and U+2029
-- characters inside string literals changed to \u003c, \u003e, \u0026, \u2028, \u2029
-- so that the JSON will be safe to embed inside HTML <script> tags.
-- For historical reasons, web browsers don't honor standard HTML
-- escaping within <script> tags, so an alternative JSON encoding must be used.
---@param dst bytes.Buffer "*bytes.Buffer"
---@param src string "[]byte"
function json.HTMLEscape(dst, src) end


-- Indent appends to dst an indented form of the JSON-encoded src.
-- Each element in a JSON object or array begins on a new,
-- indented line beginning with prefix followed by one or more
-- copies of indent according to the indentation nesting.
-- The data appended to dst does not begin with the prefix nor
-- any indentation, to make it easier to embed inside other formatted JSON data.
-- Although leading space characters (space, tab, carriage return, newline)
-- at the beginning of src are dropped, trailing space characters
-- at the end of src are preserved and copied to dst.
-- For example, if src has no trailing spaces, neither will dst;
-- if src ends in a trailing newline, so will dst.

---Indent
---func(*bytes.Buffer, []byte, string, string) error
-- Indent appends to dst an indented form of the JSON-encoded src.
-- Each element in a JSON object or array begins on a new,
-- indented line beginning with prefix followed by one or more
-- copies of indent according to the indentation nesting.
-- The data appended to dst does not begin with the prefix nor
-- any indentation, to make it easier to embed inside other formatted JSON data.
-- Although leading space characters (space, tab, carriage return, newline)
-- at the beginning of src are dropped, trailing space characters
-- at the end of src are preserved and copied to dst.
-- For example, if src has no trailing spaces, neither will dst;
-- if src ends in a trailing newline, so will dst.
---@param dst bytes.Buffer "*bytes.Buffer"
---@param src string "[]byte"
---@param prefix string "string"
---@param indent string "string"
---@return string|nil r1 "error"
function json.Indent(dst, src, prefix, indent) end


-- Marshal returns the JSON encoding of v.
-- 
-- Marshal traverses the value v recursively.
-- If an encountered value implements [Marshaler]
-- and is not a nil pointer, Marshal calls [Marshaler.MarshalJSON]
-- to produce JSON. If no [Marshaler.MarshalJSON] method is present but the
-- value implements [encoding.TextMarshaler] instead, Marshal calls
-- [encoding.TextMarshaler.MarshalText] and encodes the result as a JSON string.
-- The nil pointer exception is not strictly necessary
-- but mimics a similar, necessary exception in the behavior of
-- [Unmarshaler.UnmarshalJSON].
-- 
-- Otherwise, Marshal uses the following type-dependent default encodings:
-- 
-- Boolean values encode as JSON booleans.
-- 
-- Floating point, integer, and [Number] values encode as JSON numbers.
-- NaN and +/-Inf values will return an [UnsupportedValueError].
-- 
-- String values encode as JSON strings coerced to valid UTF-8,
-- replacing invalid bytes with the Unicode replacement rune.
-- So that the JSON will be safe to embed inside HTML <script> tags,
-- the string is encoded using [HTMLEscape],
-- which replaces "<", ">", "&", U+2028, and U+2029 are escaped
-- to "\u003c","\u003e", "\u0026", "\u2028", and "\u2029".
-- This replacement can be disabled when using an [Encoder],
-- by calling [Encoder.SetEscapeHTML](false).
-- 
-- Array and slice values encode as JSON arrays, except that
-- []byte encodes as a base64-encoded string, and a nil slice
-- encodes as the null JSON value.
-- 
-- Struct values encode as JSON objects.
-- Each exported struct field becomes a member of the object, using the
-- field name as the object key, unless the field is omitted for one of the
-- reasons given below.
-- 
-- The encoding of each struct field can be customized by the format string
-- stored under the "json" key in the struct field's tag.
-- The format string gives the name of the field, possibly followed by a
-- comma-separated list of options. The name may be empty in order to
-- specify options without overriding the default field name.
-- 
-- The "omitempty" option specifies that the field should be omitted
-- from the encoding if the field has an empty value, defined as
-- false, 0, a nil pointer, a nil interface value, and any array,
-- slice, map, or string of length zero.
-- 
-- As a special case, if the field tag is "-", the field is always omitted.
-- Note that a field with name "-" can still be generated using the tag "-,".
-- 
-- Examples of struct field tags and their meanings:
-- 
-- 	-- Field appears in JSON as key "myName".
-- 	Field int `json:"myName"`
-- 
-- 	-- Field appears in JSON as key "myName" and
-- 	-- the field is omitted from the object if its value is empty,
-- 	-- as defined above.
-- 	Field int `json:"myName,omitempty"`
-- 
-- 	-- Field appears in JSON as key "Field" (the default), but
-- 	-- the field is skipped if empty.
-- 	-- Note the leading comma.
-- 	Field int `json:",omitempty"`
-- 
-- 	-- Field is ignored by this package.
-- 	Field int `json:"-"`
-- 
-- 	-- Field appears in JSON as key "-".
-- 	Field int `json:"-,"`
-- 
-- The "omitzero" option specifies that the field should be omitted
-- from the encoding if the field has a zero value, according to rules:
-- 
-- 1) If the field type has an "IsZero() bool" method, that will be used to
-- determine whether the value is zero.
-- 
-- 2) Otherwise, the value is zero if it is the zero value for its type.
-- 
-- If both "omitempty" and "omitzero" are specified, the field will be omitted
-- if the value is either empty or zero (or both).
-- 
-- The "string" option signals that a field is stored as JSON inside a
-- JSON-encoded string. It applies only to fields of string, floating point,
-- integer, or boolean types. This extra level of encoding is sometimes used
-- when communicating with JavaScript programs:
-- 
-- 	Int64String int64 `json:",string"`
-- 
-- The key name will be used if it's a non-empty string consisting of
-- only Unicode letters, digits, and ASCII punctuation except quotation
-- marks, backslash, and comma.
-- 
-- Embedded struct fields are usually marshaled as if their inner exported fields
-- were fields in the outer struct, subject to the usual Go visibility rules amended
-- as described in the next paragraph.
-- An anonymous struct field with a name given in its JSON tag is treated as
-- having that name, rather than being anonymous.
-- An anonymous struct field of interface type is treated the same as having
-- that type as its name, rather than being anonymous.
-- 
-- The Go visibility rules for struct fields are amended for JSON when
-- deciding which field to marshal or unmarshal. If there are
-- multiple fields at the same level, and that level is the least
-- nested (and would therefore be the nesting level selected by the
-- usual Go rules), the following extra rules apply:
-- 
-- 1) Of those fields, if any are JSON-tagged, only tagged fields are considered,
-- even if there are multiple untagged fields that would otherwise conflict.
-- 
-- 2) If there is exactly one field (tagged or not according to the first rule), that is selected.
-- 
-- 3) Otherwise there are multiple fields, and all are ignored; no error occurs.
-- 
-- Handling of anonymous struct fields is new in Go 1.1.
-- Prior to Go 1.1, anonymous struct fields were ignored. To force ignoring of
-- an anonymous struct field in both current and earlier versions, give the field
-- a JSON tag of "-".
-- 
-- Map values encode as JSON objects. The map's key type must either be a
-- string, an integer type, or implement [encoding.TextMarshaler]. The map keys
-- are sorted and used as JSON object keys by applying the following rules,
-- subject to the UTF-8 coercion described for string values above:
--   - keys of any string type are used directly
--   - keys that implement [encoding.TextMarshaler] are marshaled
--   - integer keys are converted to strings
-- 
-- Pointer values encode as the value pointed to.
-- A nil pointer encodes as the null JSON value.
-- 
-- Interface values encode as the value contained in the interface.
-- A nil interface value encodes as the null JSON value.
-- 
-- Channel, complex, and function values cannot be encoded in JSON.
-- Attempting to encode such a value causes Marshal to return
-- an [UnsupportedTypeError].
-- 
-- JSON cannot represent cyclic data structures and Marshal does not
-- handle them. Passing cyclic structures to Marshal will result in
-- an error.

---Marshal
---func(any) ([]byte, error)
-- Marshal returns the JSON encoding of v.
-- 
-- Marshal traverses the value v recursively.
-- If an encountered value implements [Marshaler]
-- and is not a nil pointer, Marshal calls [Marshaler.MarshalJSON]
-- to produce JSON. If no [Marshaler.MarshalJSON] method is present but the
-- value implements [encoding.TextMarshaler] instead, Marshal calls
-- [encoding.TextMarshaler.MarshalText] and encodes the result as a JSON string.
-- The nil pointer exception is not strictly necessary
-- but mimics a similar, necessary exception in the behavior of
-- [Unmarshaler.UnmarshalJSON].
-- 
-- Otherwise, Marshal uses the following type-dependent default encodings:
-- 
-- Boolean values encode as JSON booleans.
-- 
-- Floating point, integer, and [Number] values encode as JSON numbers.
-- NaN and +/-Inf values will return an [UnsupportedValueError].
-- 
-- String values encode as JSON strings coerced to valid UTF-8,
-- replacing invalid bytes with the Unicode replacement rune.
-- So that the JSON will be safe to embed inside HTML <script> tags,
-- the string is encoded using [HTMLEscape],
-- which replaces "<", ">", "&", U+2028, and U+2029 are escaped
-- to "\u003c","\u003e", "\u0026", "\u2028", and "\u2029".
-- This replacement can be disabled when using an [Encoder],
-- by calling [Encoder.SetEscapeHTML](false).
-- 
-- Array and slice values encode as JSON arrays, except that
-- []byte encodes as a base64-encoded string, and a nil slice
-- encodes as the null JSON value.
-- 
-- Struct values encode as JSON objects.
-- Each exported struct field becomes a member of the object, using the
-- field name as the object key, unless the field is omitted for one of the
-- reasons given below.
-- 
-- The encoding of each struct field can be customized by the format string
-- stored under the "json" key in the struct field's tag.
-- The format string gives the name of the field, possibly followed by a
-- comma-separated list of options. The name may be empty in order to
-- specify options without overriding the default field name.
-- 
-- The "omitempty" option specifies that the field should be omitted
-- from the encoding if the field has an empty value, defined as
-- false, 0, a nil pointer, a nil interface value, and any array,
-- slice, map, or string of length zero.
-- 
-- As a special case, if the field tag is "-", the field is always omitted.
-- Note that a field with name "-" can still be generated using the tag "-,".
-- 
-- Examples of struct field tags and their meanings:
-- 
-- 	-- Field appears in JSON as key "myName".
-- 	Field int `json:"myName"`
-- 
-- 	-- Field appears in JSON as key "myName" and
-- 	-- the field is omitted from the object if its value is empty,
-- 	-- as defined above.
-- 	Field int `json:"myName,omitempty"`
-- 
-- 	-- Field appears in JSON as key "Field" (the default), but
-- 	-- the field is skipped if empty.
-- 	-- Note the leading comma.
-- 	Field int `json:",omitempty"`
-- 
-- 	-- Field is ignored by this package.
-- 	Field int `json:"-"`
-- 
-- 	-- Field appears in JSON as key "-".
-- 	Field int `json:"-,"`
-- 
-- The "omitzero" option specifies that the field should be omitted
-- from the encoding if the field has a zero value, according to rules:
-- 
-- 1) If the field type has an "IsZero() bool" method, that will be used to
-- determine whether the value is zero.
-- 
-- 2) Otherwise, the value is zero if it is the zero value for its type.
-- 
-- If both "omitempty" and "omitzero" are specified, the field will be omitted
-- if the value is either empty or zero (or both).
-- 
-- The "string" option signals that a field is stored as JSON inside a
-- JSON-encoded string. It applies only to fields of string, floating point,
-- integer, or boolean types. This extra level of encoding is sometimes used
-- when communicating with JavaScript programs:
-- 
-- 	Int64String int64 `json:",string"`
-- 
-- The key name will be used if it's a non-empty string consisting of
-- only Unicode letters, digits, and ASCII punctuation except quotation
-- marks, backslash, and comma.
-- 
-- Embedded struct fields are usually marshaled as if their inner exported fields
-- were fields in the outer struct, subject to the usual Go visibility rules amended
-- as described in the next paragraph.
-- An anonymous struct field with a name given in its JSON tag is treated as
-- having that name, rather than being anonymous.
-- An anonymous struct field of interface type is treated the same as having
-- that type as its name, rather than being anonymous.
-- 
-- The Go visibility rules for struct fields are amended for JSON when
-- deciding which field to marshal or unmarshal. If there are
-- multiple fields at the same level, and that level is the least
-- nested (and would therefore be the nesting level selected by the
-- usual Go rules), the following extra rules apply:
-- 
-- 1) Of those fields, if any are JSON-tagged, only tagged fields are considered,
-- even if there are multiple untagged fields that would otherwise conflict.
-- 
-- 2) If there is exactly one field (tagged or not according to the first rule), that is selected.
-- 
-- 3) Otherwise there are multiple fields, and all are ignored; no error occurs.
-- 
-- Handling of anonymous struct fields is new in Go 1.1.
-- Prior to Go 1.1, anonymous struct fields were ignored. To force ignoring of
-- an anonymous struct field in both current and earlier versions, give the field
-- a JSON tag of "-".
-- 
-- Map values encode as JSON objects. The map's key type must either be a
-- string, an integer type, or implement [encoding.TextMarshaler]. The map keys
-- are sorted and used as JSON object keys by applying the following rules,
-- subject to the UTF-8 coercion described for string values above:
--   - keys of any string type are used directly
--   - keys that implement [encoding.TextMarshaler] are marshaled
--   - integer keys are converted to strings
-- 
-- Pointer values encode as the value pointed to.
-- A nil pointer encodes as the null JSON value.
-- 
-- Interface values encode as the value contained in the interface.
-- A nil interface value encodes as the null JSON value.
-- 
-- Channel, complex, and function values cannot be encoded in JSON.
-- Attempting to encode such a value causes Marshal to return
-- an [UnsupportedTypeError].
-- 
-- JSON cannot represent cyclic data structures and Marshal does not
-- handle them. Passing cyclic structures to Marshal will result in
-- an error.
---@param v any "any"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function json.Marshal(v) end


-- MarshalIndent is like [Marshal] but applies [Indent] to format the output.
-- Each JSON element in the output will begin on a new line beginning with prefix
-- followed by one or more copies of indent according to the indentation nesting.

---MarshalIndent
---func(any, string, string) ([]byte, error)
-- MarshalIndent is like [Marshal] but applies [Indent] to format the output.
-- Each JSON element in the output will begin on a new line beginning with prefix
-- followed by one or more copies of indent according to the indentation nesting.
---@param v any "any"
---@param prefix string "string"
---@param indent string "string"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function json.MarshalIndent(v, prefix, indent) end


-- NewDecoder returns a new decoder that reads from r.
-- 
-- The decoder introduces its own buffering and may
-- read data from r beyond the JSON values requested.

---NewDecoder
---func(io.Reader) *json.Decoder
-- NewDecoder returns a new decoder that reads from r.
-- 
-- The decoder introduces its own buffering and may
-- read data from r beyond the JSON values requested.
---@param r io.Reader "io.Reader"
---@return json.Decoder r1 "*json.Decoder"
function json.NewDecoder(r) end


-- NewEncoder returns a new encoder that writes to w.

---NewEncoder
---func(io.Writer) *json.Encoder
-- NewEncoder returns a new encoder that writes to w.
---@param w io.Writer "io.Writer"
---@return json.Encoder r1 "*json.Encoder"
function json.NewEncoder(w) end


-- Unmarshal parses the JSON-encoded data and stores the result
-- in the value pointed to by v. If v is nil or not a pointer,
-- Unmarshal returns an [InvalidUnmarshalError].
-- 
-- Unmarshal uses the inverse of the encodings that
-- [Marshal] uses, allocating maps, slices, and pointers as necessary,
-- with the following additional rules:
-- 
-- To unmarshal JSON into a pointer, Unmarshal first handles the case of
-- the JSON being the JSON literal null. In that case, Unmarshal sets
-- the pointer to nil. Otherwise, Unmarshal unmarshals the JSON into
-- the value pointed at by the pointer. If the pointer is nil, Unmarshal
-- allocates a new value for it to point to.
-- 
-- To unmarshal JSON into a value implementing [Unmarshaler],
-- Unmarshal calls that value's [Unmarshaler.UnmarshalJSON] method, including
-- when the input is a JSON null.
-- Otherwise, if the value implements [encoding.TextUnmarshaler]
-- and the input is a JSON quoted string, Unmarshal calls
-- [encoding.TextUnmarshaler.UnmarshalText] with the unquoted form of the string.
-- 
-- To unmarshal JSON into a struct, Unmarshal matches incoming object
-- keys to the keys used by [Marshal] (either the struct field name or its tag),
-- preferring an exact match but also accepting a case-insensitive match. By
-- default, object keys which don't have a corresponding struct field are
-- ignored (see [Decoder.DisallowUnknownFields] for an alternative).
-- 
-- To unmarshal JSON into an interface value,
-- Unmarshal stores one of these in the interface value:
-- 
--   - bool, for JSON booleans
--   - float64, for JSON numbers
--   - string, for JSON strings
--   - []any, for JSON arrays
--   - map[string]any, for JSON objects
--   - nil for JSON null
-- 
-- To unmarshal a JSON array into a slice, Unmarshal resets the slice length
-- to zero and then appends each element to the slice.
-- As a special case, to unmarshal an empty JSON array into a slice,
-- Unmarshal replaces the slice with a new empty slice.
-- 
-- To unmarshal a JSON array into a Go array, Unmarshal decodes
-- JSON array elements into corresponding Go array elements.
-- If the Go array is smaller than the JSON array,
-- the additional JSON array elements are discarded.
-- If the JSON array is smaller than the Go array,
-- the additional Go array elements are set to zero values.
-- 
-- To unmarshal a JSON object into a map, Unmarshal first establishes a map to
-- use. If the map is nil, Unmarshal allocates a new map. Otherwise Unmarshal
-- reuses the existing map, keeping existing entries. Unmarshal then stores
-- key-value pairs from the JSON object into the map. The map's key type must
-- either be any string type, an integer, or implement [encoding.TextUnmarshaler].
-- 
-- If the JSON-encoded data contain a syntax error, Unmarshal returns a [SyntaxError].
-- 
-- If a JSON value is not appropriate for a given target type,
-- or if a JSON number overflows the target type, Unmarshal
-- skips that field and completes the unmarshaling as best it can.
-- If no more serious errors are encountered, Unmarshal returns
-- an [UnmarshalTypeError] describing the earliest such error. In any
-- case, it's not guaranteed that all the remaining fields following
-- the problematic one will be unmarshaled into the target object.
-- 
-- The JSON null value unmarshals into an interface, map, pointer, or slice
-- by setting that Go value to nil. Because null is often used in JSON to mean
-- “not present,” unmarshaling a JSON null into any other Go type has no effect
-- on the value and produces no error.
-- 
-- When unmarshaling quoted strings, invalid UTF-8 or
-- invalid UTF-16 surrogate pairs are not treated as an error.
-- Instead, they are replaced by the Unicode replacement
-- character U+FFFD.

---Unmarshal
---func([]byte, any) error
-- Unmarshal parses the JSON-encoded data and stores the result
-- in the value pointed to by v. If v is nil or not a pointer,
-- Unmarshal returns an [InvalidUnmarshalError].
-- 
-- Unmarshal uses the inverse of the encodings that
-- [Marshal] uses, allocating maps, slices, and pointers as necessary,
-- with the following additional rules:
-- 
-- To unmarshal JSON into a pointer, Unmarshal first handles the case of
-- the JSON being the JSON literal null. In that case, Unmarshal sets
-- the pointer to nil. Otherwise, Unmarshal unmarshals the JSON into
-- the value pointed at by the pointer. If the pointer is nil, Unmarshal
-- allocates a new value for it to point to.
-- 
-- To unmarshal JSON into a value implementing [Unmarshaler],
-- Unmarshal calls that value's [Unmarshaler.UnmarshalJSON] method, including
-- when the input is a JSON null.
-- Otherwise, if the value implements [encoding.TextUnmarshaler]
-- and the input is a JSON quoted string, Unmarshal calls
-- [encoding.TextUnmarshaler.UnmarshalText] with the unquoted form of the string.
-- 
-- To unmarshal JSON into a struct, Unmarshal matches incoming object
-- keys to the keys used by [Marshal] (either the struct field name or its tag),
-- preferring an exact match but also accepting a case-insensitive match. By
-- default, object keys which don't have a corresponding struct field are
-- ignored (see [Decoder.DisallowUnknownFields] for an alternative).
-- 
-- To unmarshal JSON into an interface value,
-- Unmarshal stores one of these in the interface value:
-- 
--   - bool, for JSON booleans
--   - float64, for JSON numbers
--   - string, for JSON strings
--   - []any, for JSON arrays
--   - map[string]any, for JSON objects
--   - nil for JSON null
-- 
-- To unmarshal a JSON array into a slice, Unmarshal resets the slice length
-- to zero and then appends each element to the slice.
-- As a special case, to unmarshal an empty JSON array into a slice,
-- Unmarshal replaces the slice with a new empty slice.
-- 
-- To unmarshal a JSON array into a Go array, Unmarshal decodes
-- JSON array elements into corresponding Go array elements.
-- If the Go array is smaller than the JSON array,
-- the additional JSON array elements are discarded.
-- If the JSON array is smaller than the Go array,
-- the additional Go array elements are set to zero values.
-- 
-- To unmarshal a JSON object into a map, Unmarshal first establishes a map to
-- use. If the map is nil, Unmarshal allocates a new map. Otherwise Unmarshal
-- reuses the existing map, keeping existing entries. Unmarshal then stores
-- key-value pairs from the JSON object into the map. The map's key type must
-- either be any string type, an integer, or implement [encoding.TextUnmarshaler].
-- 
-- If the JSON-encoded data contain a syntax error, Unmarshal returns a [SyntaxError].
-- 
-- If a JSON value is not appropriate for a given target type,
-- or if a JSON number overflows the target type, Unmarshal
-- skips that field and completes the unmarshaling as best it can.
-- If no more serious errors are encountered, Unmarshal returns
-- an [UnmarshalTypeError] describing the earliest such error. In any
-- case, it's not guaranteed that all the remaining fields following
-- the problematic one will be unmarshaled into the target object.
-- 
-- The JSON null value unmarshals into an interface, map, pointer, or slice
-- by setting that Go value to nil. Because null is often used in JSON to mean
-- “not present,” unmarshaling a JSON null into any other Go type has no effect
-- on the value and produces no error.
-- 
-- When unmarshaling quoted strings, invalid UTF-8 or
-- invalid UTF-16 surrogate pairs are not treated as an error.
-- Instead, they are replaced by the Unicode replacement
-- character U+FFFD.
---@param data string "[]byte"
---@param v any "any"
---@return string|nil r1 "error"
function json.Unmarshal(data, v) end


-- Valid reports whether data is a valid JSON encoding.

---Valid
---func([]byte) bool
-- Valid reports whether data is a valid JSON encoding.
---@param data string "[]byte"
---@return boolean r1 "bool"
function json.Valid(data) end





















return json