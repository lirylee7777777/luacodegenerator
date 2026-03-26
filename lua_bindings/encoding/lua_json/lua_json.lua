---@meta

error("DO NOT REQUIRE THIS FILE")


---@class json
json = {}

-- A Decoder reads and decodes JSON values from an input stream.
---@class json.Decoder
local Decoder = {}
json.Decoder = Decoder

---check Type "*json.Decoder"
---@param value? any
---@return boolean
function Decoder.Check(value) end

---create Go "json.Decoder"
---@param value? any
---@return json.Decoder|any "*json.Decoder"
function Decoder.New(value) end

---create Go "json.Decoder"
---@param value? table|any
---@return json.Decoder|any "*json.Decoder"
function Decoder.NewFromTable(value) end

---create Go "json.Decoder"
---@param value? string|any
---@return json.Decoder|any "*json.Decoder"
function Decoder.NewFromJson(value) end

---create Go "json.Decoder"
---@param value? userdata|any
---@return json.Decoder|any "*json.Decoder"
function Decoder.NewFromUserData(value) end


---Buffered
---func() io.Reader
-- Buffered returns a reader of the data remaining in the Decoder's
-- buffer. The reader is valid until the next call to [Decoder.Decode].
---@return io.Reader|any r1 "io.Reader"
function Decoder:Buffered() end


---Decode
---func(any) error
-- Decode reads the next JSON-encoded value from its
-- input and stores it in the value pointed to by v.
-- 
-- See the documentation for [Unmarshal] for details about
-- the conversion of JSON into a Go value.
---@param v any|any "any"
---@return string|nil|any r1 "error"
function Decoder:Decode(v) end


---DisallowUnknownFields
---func()
-- DisallowUnknownFields causes the Decoder to return an error when the destination
-- is a struct and the input contains object keys which do not match any
-- non-ignored, exported fields in the destination.
function Decoder:DisallowUnknownFields() end


---InputOffset
---func() int64
-- InputOffset returns the input stream byte offset of the current decoder position.
-- The offset gives the location of the end of the most recently returned token
-- and the beginning of the next token.
---@return number|any r1 "int64"
function Decoder:InputOffset() end


---More
---func() bool
-- More reports whether there is another element in the
-- current array or object being parsed.
---@return boolean|any r1 "bool"
function Decoder:More() end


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
---@return json.Token|any r1 "json.Token"
---@return string|nil|any r2 "error"
function Decoder:Token() end


---UseNumber
---func()
-- UseNumber causes the Decoder to unmarshal a number into an
-- interface value as a [Number] instead of as a float64.
function Decoder:UseNumber() end

-- A Delim is a JSON array or object delimiter, one of [ ] { or }.
---@class json.Delim
local Delim = {}
json.Delim = Delim

---check Type "*json.Delim"
---@param value? any
---@return boolean
function Delim.Check(value) end

---create Go "json.Delim"
---@param value? any
---@return json.Delim|any "*json.Delim"
function Delim.New(value) end

---create Go "json.Delim"
---@param value? table|any
---@return json.Delim|any "*json.Delim"
function Delim.NewFromTable(value) end

---create Go "json.Delim"
---@param value? string|any
---@return json.Delim|any "*json.Delim"
function Delim.NewFromJson(value) end

---create Go "json.Delim"
---@param value? userdata|any
---@return json.Delim|any "*json.Delim"
function Delim.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function Delim:String() end

-- An Encoder writes JSON values to an output stream.
---@class json.Encoder
local Encoder = {}
json.Encoder = Encoder

---check Type "*json.Encoder"
---@param value? any
---@return boolean
function Encoder.Check(value) end

---create Go "json.Encoder"
---@param value? any
---@return json.Encoder|any "*json.Encoder"
function Encoder.New(value) end

---create Go "json.Encoder"
---@param value? table|any
---@return json.Encoder|any "*json.Encoder"
function Encoder.NewFromTable(value) end

---create Go "json.Encoder"
---@param value? string|any
---@return json.Encoder|any "*json.Encoder"
function Encoder.NewFromJson(value) end

---create Go "json.Encoder"
---@param value? userdata|any
---@return json.Encoder|any "*json.Encoder"
function Encoder.NewFromUserData(value) end


---Encode
---func(any) error
-- Encode writes the JSON encoding of v to the stream,
-- with insignificant space characters elided,
-- followed by a newline character.
-- 
-- See the documentation for [Marshal] for details about the
-- conversion of Go values to JSON.
---@param v any|any "any"
---@return string|nil|any r1 "error"
function Encoder:Encode(v) end


---SetEscapeHTML
---func(bool)
-- SetEscapeHTML specifies whether problematic HTML characters
-- should be escaped inside JSON quoted strings.
-- The default behavior is to escape &, <, and > to \u0026, \u003c, and \u003e
-- to avoid certain safety problems that can arise when embedding JSON in HTML.
-- 
-- In non-HTML settings where the escaping interferes with the readability
-- of the output, SetEscapeHTML(false) disables this behavior.
---@param on boolean|any "bool"
function Encoder:SetEscapeHTML(on) end


---SetIndent
---func(string, string)
-- SetIndent instructs the encoder to format each subsequent encoded
-- value as if indented by the package-level function Indent(dst, src, prefix, indent).
-- Calling SetIndent("", "") disables indentation.
---@param prefix string|any "string"
---@param indent string|any "string"
function Encoder:SetIndent(prefix, indent) end

-- Before Go 1.2, an InvalidUTF8Error was returned by [Marshal] when
-- attempting to encode a string value with invalid UTF-8 sequences.
-- As of Go 1.2, [Marshal] instead coerces the string to valid UTF-8 by
-- replacing invalid bytes with the Unicode replacement rune U+FFFD.
-- 
-- Deprecated: No longer used; kept for compatibility.
---@class json.InvalidUTF8Error
local InvalidUTF8Error = {}
json.InvalidUTF8Error = InvalidUTF8Error

---check Type "*json.InvalidUTF8Error"
---@param value? any
---@return boolean
function InvalidUTF8Error.Check(value) end

---create Go "json.InvalidUTF8Error"
---@param value? any
---@return json.InvalidUTF8Error|any "*json.InvalidUTF8Error"
function InvalidUTF8Error.New(value) end

---create Go "json.InvalidUTF8Error"
---@param value? table|any
---@return json.InvalidUTF8Error|any "*json.InvalidUTF8Error"
function InvalidUTF8Error.NewFromTable(value) end

---create Go "json.InvalidUTF8Error"
---@param value? string|any
---@return json.InvalidUTF8Error|any "*json.InvalidUTF8Error"
function InvalidUTF8Error.NewFromJson(value) end

---create Go "json.InvalidUTF8Error"
---@param value? userdata|any
---@return json.InvalidUTF8Error|any "*json.InvalidUTF8Error"
function InvalidUTF8Error.NewFromUserData(value) end

---S
---string
-- the whole string value that caused the error
---@type string|any
InvalidUTF8Error.S = nil


---Error
---func() string
---@return string|any r1 "string"
function InvalidUTF8Error:Error() end

-- An InvalidUnmarshalError describes an invalid argument passed to [Unmarshal].
-- (The argument to [Unmarshal] must be a non-nil pointer.)
---@class json.InvalidUnmarshalError
local InvalidUnmarshalError = {}
json.InvalidUnmarshalError = InvalidUnmarshalError

---check Type "*json.InvalidUnmarshalError"
---@param value? any
---@return boolean
function InvalidUnmarshalError.Check(value) end

---create Go "json.InvalidUnmarshalError"
---@param value? any
---@return json.InvalidUnmarshalError|any "*json.InvalidUnmarshalError"
function InvalidUnmarshalError.New(value) end

---create Go "json.InvalidUnmarshalError"
---@param value? table|any
---@return json.InvalidUnmarshalError|any "*json.InvalidUnmarshalError"
function InvalidUnmarshalError.NewFromTable(value) end

---create Go "json.InvalidUnmarshalError"
---@param value? string|any
---@return json.InvalidUnmarshalError|any "*json.InvalidUnmarshalError"
function InvalidUnmarshalError.NewFromJson(value) end

---create Go "json.InvalidUnmarshalError"
---@param value? userdata|any
---@return json.InvalidUnmarshalError|any "*json.InvalidUnmarshalError"
function InvalidUnmarshalError.NewFromUserData(value) end

---Type
---reflect.Type
---@type reflect.Type|any
InvalidUnmarshalError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function InvalidUnmarshalError:Error() end

-- Marshaler is the interface implemented by types that
-- can marshal themselves into valid JSON.
---@class json.Marshaler
local Marshaler = {}
json.Marshaler = Marshaler

---check Type "json.Marshaler"
---@param value? any
---@return boolean
function Marshaler.Check(value) end

---create Go "json.Marshaler"
---@param value? any
---@return json.Marshaler|any "json.Marshaler"
function Marshaler.New(value) end

---create Go "json.Marshaler"
---@param value? table|any
---@return json.Marshaler|any "json.Marshaler"
function Marshaler.NewFromTable(value) end

---create Go "json.Marshaler"
---@param value? string|any
---@return json.Marshaler|any "json.Marshaler"
function Marshaler.NewFromJson(value) end

---create Go "json.Marshaler"
---@param value? userdata|any
---@return json.Marshaler|any "json.Marshaler"
function Marshaler.NewFromUserData(value) end


---MarshalJSON
---func() ([]byte, error)
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function Marshaler:MarshalJSON() end

-- A MarshalerError represents an error from calling a
-- [Marshaler.MarshalJSON] or [encoding.TextMarshaler.MarshalText] method.
---@class json.MarshalerError
local MarshalerError = {}
json.MarshalerError = MarshalerError

---check Type "*json.MarshalerError"
---@param value? any
---@return boolean
function MarshalerError.Check(value) end

---create Go "json.MarshalerError"
---@param value? any
---@return json.MarshalerError|any "*json.MarshalerError"
function MarshalerError.New(value) end

---create Go "json.MarshalerError"
---@param value? table|any
---@return json.MarshalerError|any "*json.MarshalerError"
function MarshalerError.NewFromTable(value) end

---create Go "json.MarshalerError"
---@param value? string|any
---@return json.MarshalerError|any "*json.MarshalerError"
function MarshalerError.NewFromJson(value) end

---create Go "json.MarshalerError"
---@param value? userdata|any
---@return json.MarshalerError|any "*json.MarshalerError"
function MarshalerError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
MarshalerError.Err = nil

---Type
---reflect.Type
---@type reflect.Type|any
MarshalerError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function MarshalerError:Error() end


---Unwrap
---func() error
-- Unwrap returns the underlying error.
---@return string|nil|any r1 "error"
function MarshalerError:Unwrap() end

-- A Number represents a JSON number literal.
---@class json.Number
local Number = {}
json.Number = Number

---check Type "*json.Number"
---@param value? any
---@return boolean
function Number.Check(value) end

---create Go "json.Number"
---@param value? any
---@return json.Number|any "*json.Number"
function Number.New(value) end

---create Go "json.Number"
---@param value? table|any
---@return json.Number|any "*json.Number"
function Number.NewFromTable(value) end

---create Go "json.Number"
---@param value? string|any
---@return json.Number|any "*json.Number"
function Number.NewFromJson(value) end

---create Go "json.Number"
---@param value? userdata|any
---@return json.Number|any "*json.Number"
function Number.NewFromUserData(value) end


---Float64
---func() (float64, error)
-- Float64 returns the number as a float64.
---@return number|any r1 "float64"
---@return string|nil|any r2 "error"
function Number:Float64() end


---Int64
---func() (int64, error)
-- Int64 returns the number as an int64.
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function Number:Int64() end


---String
---func() string
-- String returns the literal text of the number.
---@return string|any r1 "string"
function Number:String() end

-- RawMessage is a raw encoded JSON value.
-- It implements [Marshaler] and [Unmarshaler] and can
-- be used to delay JSON decoding or precompute a JSON encoding.
---@class json.RawMessage
local RawMessage = {}
json.RawMessage = RawMessage

---check Type "json.RawMessage"
---@param value? any
---@return boolean
function RawMessage.Check(value) end

---create Go "json.RawMessage"
---@param value? any
---@return json.RawMessage|any "json.RawMessage"
function RawMessage.New(value) end

---create Go "json.RawMessage"
---@param value? table|any
---@return json.RawMessage|any "json.RawMessage"
function RawMessage.NewFromTable(value) end

---create Go "json.RawMessage"
---@param value? string|any
---@return json.RawMessage|any "json.RawMessage"
function RawMessage.NewFromJson(value) end

---create Go "json.RawMessage"
---@param value? userdata|any
---@return json.RawMessage|any "json.RawMessage"
function RawMessage.NewFromUserData(value) end


---MarshalJSON
---func() ([]byte, error)
-- MarshalJSON returns m as the JSON encoding of m.
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function RawMessage:MarshalJSON() end


---UnmarshalJSON
---func([]byte) error
-- UnmarshalJSON sets *m to a copy of data.
---@param data string|any "[]byte"
---@return string|nil|any r1 "error"
function RawMessage:UnmarshalJSON(data) end

-- A SyntaxError is a description of a JSON syntax error.
-- [Unmarshal] will return a SyntaxError if the JSON can't be parsed.
---@class json.SyntaxError
local SyntaxError = {}
json.SyntaxError = SyntaxError

---check Type "*json.SyntaxError"
---@param value? any
---@return boolean
function SyntaxError.Check(value) end

---create Go "json.SyntaxError"
---@param value? any
---@return json.SyntaxError|any "*json.SyntaxError"
function SyntaxError.New(value) end

---create Go "json.SyntaxError"
---@param value? table|any
---@return json.SyntaxError|any "*json.SyntaxError"
function SyntaxError.NewFromTable(value) end

---create Go "json.SyntaxError"
---@param value? string|any
---@return json.SyntaxError|any "*json.SyntaxError"
function SyntaxError.NewFromJson(value) end

---create Go "json.SyntaxError"
---@param value? userdata|any
---@return json.SyntaxError|any "*json.SyntaxError"
function SyntaxError.NewFromUserData(value) end

---Offset
---int64
-- error occurred after reading Offset bytes
---@type number|any
SyntaxError.Offset = nil


---Error
---func() string
---@return string|any r1 "string"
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

---check Type "json.Token"
---@param value? any
---@return boolean
function Token.Check(value) end

---create Go "json.Token"
---@param value? any
---@return json.Token|any "json.Token"
function Token.New(value) end

---create Go "json.Token"
---@param value? table|any
---@return json.Token|any "json.Token"
function Token.NewFromTable(value) end

---create Go "json.Token"
---@param value? string|any
---@return json.Token|any "json.Token"
function Token.NewFromJson(value) end

---create Go "json.Token"
---@param value? userdata|any
---@return json.Token|any "json.Token"
function Token.NewFromUserData(value) end

-- An UnmarshalFieldError describes a JSON object key that
-- led to an unexported (and therefore unwritable) struct field.
-- 
-- Deprecated: No longer used; kept for compatibility.
---@class json.UnmarshalFieldError
local UnmarshalFieldError = {}
json.UnmarshalFieldError = UnmarshalFieldError

---check Type "*json.UnmarshalFieldError"
---@param value? any
---@return boolean
function UnmarshalFieldError.Check(value) end

---create Go "json.UnmarshalFieldError"
---@param value? any
---@return json.UnmarshalFieldError|any "*json.UnmarshalFieldError"
function UnmarshalFieldError.New(value) end

---create Go "json.UnmarshalFieldError"
---@param value? table|any
---@return json.UnmarshalFieldError|any "*json.UnmarshalFieldError"
function UnmarshalFieldError.NewFromTable(value) end

---create Go "json.UnmarshalFieldError"
---@param value? string|any
---@return json.UnmarshalFieldError|any "*json.UnmarshalFieldError"
function UnmarshalFieldError.NewFromJson(value) end

---create Go "json.UnmarshalFieldError"
---@param value? userdata|any
---@return json.UnmarshalFieldError|any "*json.UnmarshalFieldError"
function UnmarshalFieldError.NewFromUserData(value) end

---Field
---reflect.StructField
---@type reflect.StructField|any
UnmarshalFieldError.Field = nil

---Key
---string
---@type string|any
UnmarshalFieldError.Key = nil

---Type
---reflect.Type
---@type reflect.Type|any
UnmarshalFieldError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function UnmarshalFieldError:Error() end

-- An UnmarshalTypeError describes a JSON value that was
-- not appropriate for a value of a specific Go type.
---@class json.UnmarshalTypeError
local UnmarshalTypeError = {}
json.UnmarshalTypeError = UnmarshalTypeError

---check Type "*json.UnmarshalTypeError"
---@param value? any
---@return boolean
function UnmarshalTypeError.Check(value) end

---create Go "json.UnmarshalTypeError"
---@param value? any
---@return json.UnmarshalTypeError|any "*json.UnmarshalTypeError"
function UnmarshalTypeError.New(value) end

---create Go "json.UnmarshalTypeError"
---@param value? table|any
---@return json.UnmarshalTypeError|any "*json.UnmarshalTypeError"
function UnmarshalTypeError.NewFromTable(value) end

---create Go "json.UnmarshalTypeError"
---@param value? string|any
---@return json.UnmarshalTypeError|any "*json.UnmarshalTypeError"
function UnmarshalTypeError.NewFromJson(value) end

---create Go "json.UnmarshalTypeError"
---@param value? userdata|any
---@return json.UnmarshalTypeError|any "*json.UnmarshalTypeError"
function UnmarshalTypeError.NewFromUserData(value) end

---Field
---string
-- the full path from root node to the field, include embedded struct
---@type string|any
UnmarshalTypeError.Field = nil

---Offset
---int64
-- error occurred after reading Offset bytes
---@type number|any
UnmarshalTypeError.Offset = nil

---Struct
---string
-- name of the struct type containing the field
---@type string|any
UnmarshalTypeError.Struct = nil

---Type
---reflect.Type
-- type of Go value it could not be assigned to
---@type reflect.Type|any
UnmarshalTypeError.Type = nil

---Value
---string
-- description of JSON value - "bool", "array", "number -5"
---@type string|any
UnmarshalTypeError.Value = nil


---Error
---func() string
---@return string|any r1 "string"
function UnmarshalTypeError:Error() end

-- Unmarshaler is the interface implemented by types
-- that can unmarshal a JSON description of themselves.
-- The input can be assumed to be a valid encoding of
-- a JSON value. UnmarshalJSON must copy the JSON data
-- if it wishes to retain the data after returning.
---@class json.Unmarshaler
local Unmarshaler = {}
json.Unmarshaler = Unmarshaler

---check Type "json.Unmarshaler"
---@param value? any
---@return boolean
function Unmarshaler.Check(value) end

---create Go "json.Unmarshaler"
---@param value? any
---@return json.Unmarshaler|any "json.Unmarshaler"
function Unmarshaler.New(value) end

---create Go "json.Unmarshaler"
---@param value? table|any
---@return json.Unmarshaler|any "json.Unmarshaler"
function Unmarshaler.NewFromTable(value) end

---create Go "json.Unmarshaler"
---@param value? string|any
---@return json.Unmarshaler|any "json.Unmarshaler"
function Unmarshaler.NewFromJson(value) end

---create Go "json.Unmarshaler"
---@param value? userdata|any
---@return json.Unmarshaler|any "json.Unmarshaler"
function Unmarshaler.NewFromUserData(value) end


---UnmarshalJSON
---func([]byte) error
---@param a1 string|any "[]byte"
---@return string|nil|any r1 "error"
function Unmarshaler:UnmarshalJSON(a1) end

-- An UnsupportedTypeError is returned by [Marshal] when attempting
-- to encode an unsupported value type.
---@class json.UnsupportedTypeError
local UnsupportedTypeError = {}
json.UnsupportedTypeError = UnsupportedTypeError

---check Type "*json.UnsupportedTypeError"
---@param value? any
---@return boolean
function UnsupportedTypeError.Check(value) end

---create Go "json.UnsupportedTypeError"
---@param value? any
---@return json.UnsupportedTypeError|any "*json.UnsupportedTypeError"
function UnsupportedTypeError.New(value) end

---create Go "json.UnsupportedTypeError"
---@param value? table|any
---@return json.UnsupportedTypeError|any "*json.UnsupportedTypeError"
function UnsupportedTypeError.NewFromTable(value) end

---create Go "json.UnsupportedTypeError"
---@param value? string|any
---@return json.UnsupportedTypeError|any "*json.UnsupportedTypeError"
function UnsupportedTypeError.NewFromJson(value) end

---create Go "json.UnsupportedTypeError"
---@param value? userdata|any
---@return json.UnsupportedTypeError|any "*json.UnsupportedTypeError"
function UnsupportedTypeError.NewFromUserData(value) end

---Type
---reflect.Type
---@type reflect.Type|any
UnsupportedTypeError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function UnsupportedTypeError:Error() end

-- An UnsupportedValueError is returned by [Marshal] when attempting
-- to encode an unsupported value.
---@class json.UnsupportedValueError
local UnsupportedValueError = {}
json.UnsupportedValueError = UnsupportedValueError

---check Type "*json.UnsupportedValueError"
---@param value? any
---@return boolean
function UnsupportedValueError.Check(value) end

---create Go "json.UnsupportedValueError"
---@param value? any
---@return json.UnsupportedValueError|any "*json.UnsupportedValueError"
function UnsupportedValueError.New(value) end

---create Go "json.UnsupportedValueError"
---@param value? table|any
---@return json.UnsupportedValueError|any "*json.UnsupportedValueError"
function UnsupportedValueError.NewFromTable(value) end

---create Go "json.UnsupportedValueError"
---@param value? string|any
---@return json.UnsupportedValueError|any "*json.UnsupportedValueError"
function UnsupportedValueError.NewFromJson(value) end

---create Go "json.UnsupportedValueError"
---@param value? userdata|any
---@return json.UnsupportedValueError|any "*json.UnsupportedValueError"
function UnsupportedValueError.NewFromUserData(value) end

---Str
---string
---@type string|any
UnsupportedValueError.Str = nil

---Value
---reflect.Value
---@type reflect.Value|any
UnsupportedValueError.Value = nil


---Error
---func() string
---@return string|any r1 "string"
function UnsupportedValueError:Error() end


-- Compact appends to dst the JSON-encoded src with
-- insignificant space characters elided.

---Compact
---func(*bytes.Buffer, []byte) error
-- Compact appends to dst the JSON-encoded src with
-- insignificant space characters elided.
---@param dst bytes.Buffer|any "*bytes.Buffer"
---@param src string|any "[]byte"
---@return string|nil|any r1 "error"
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
---@param dst bytes.Buffer|any "*bytes.Buffer"
---@param src string|any "[]byte"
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
---@param dst bytes.Buffer|any "*bytes.Buffer"
---@param src string|any "[]byte"
---@param prefix string|any "string"
---@param indent string|any "string"
---@return string|nil|any r1 "error"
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
---@param v any|any "any"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function json.Marshal(v) end


-- MarshalIndent is like [Marshal] but applies [Indent] to format the output.
-- Each JSON element in the output will begin on a new line beginning with prefix
-- followed by one or more copies of indent according to the indentation nesting.

---MarshalIndent
---func(any, string, string) ([]byte, error)
-- MarshalIndent is like [Marshal] but applies [Indent] to format the output.
-- Each JSON element in the output will begin on a new line beginning with prefix
-- followed by one or more copies of indent according to the indentation nesting.
---@param v any|any "any"
---@param prefix string|any "string"
---@param indent string|any "string"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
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
---@param r io.Reader|any "io.Reader"
---@return json.Decoder|any r1 "*json.Decoder"
function json.NewDecoder(r) end


-- NewEncoder returns a new encoder that writes to w.

---NewEncoder
---func(io.Writer) *json.Encoder
-- NewEncoder returns a new encoder that writes to w.
---@param w io.Writer|any "io.Writer"
---@return json.Encoder|any r1 "*json.Encoder"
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
---@param data string|any "[]byte"
---@param v any|any "any"
---@return string|nil|any r1 "error"
function json.Unmarshal(data, v) end


-- Valid reports whether data is a valid JSON encoding.

---Valid
---func([]byte) bool
-- Valid reports whether data is a valid JSON encoding.
---@param data string|any "[]byte"
---@return boolean|any r1 "bool"
function json.Valid(data) end



return json