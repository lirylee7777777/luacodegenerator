---@meta

error("DO NOT REQUIRE THIS FILE")


---@class fmt
fmt = {}

-- Formatter is implemented by any value that has a Format method.
-- The implementation controls how [State] and rune are interpreted,
-- and may call [Sprint] or [Fprint](f) etc. to generate its output.
---@class fmt.Formatter
local Formatter = {}
fmt.Formatter = Formatter

---check Type "fmt.Formatter"
---@param value? any
---@return boolean
function Formatter.Check(value) end

---create Go "fmt.Formatter"
---@param value? any
---@return fmt.Formatter|any "fmt.Formatter"
function Formatter.New(value) end

---create Go "fmt.Formatter"
---@param value? table|any
---@return fmt.Formatter|any "fmt.Formatter"
function Formatter.NewFromTable(value) end

---create Go "fmt.Formatter"
---@param value? string|any
---@return fmt.Formatter|any "fmt.Formatter"
function Formatter.NewFromJson(value) end

---create Go "fmt.Formatter"
---@param value? userdata|any
---@return fmt.Formatter|any "fmt.Formatter"
function Formatter.NewFromUserData(value) end


---Format
---func(fmt.State, rune)
---@param f fmt.State|any "fmt.State"
---@param verb number|any "rune"
function Formatter:Format(f, verb) end

-- GoStringer is implemented by any value that has a GoString method,
-- which defines the Go syntax for that value.
-- The GoString method is used to print values passed as an operand
-- to a %#v format.
---@class fmt.GoStringer
local GoStringer = {}
fmt.GoStringer = GoStringer

---check Type "fmt.GoStringer"
---@param value? any
---@return boolean
function GoStringer.Check(value) end

---create Go "fmt.GoStringer"
---@param value? any
---@return fmt.GoStringer|any "fmt.GoStringer"
function GoStringer.New(value) end

---create Go "fmt.GoStringer"
---@param value? table|any
---@return fmt.GoStringer|any "fmt.GoStringer"
function GoStringer.NewFromTable(value) end

---create Go "fmt.GoStringer"
---@param value? string|any
---@return fmt.GoStringer|any "fmt.GoStringer"
function GoStringer.NewFromJson(value) end

---create Go "fmt.GoStringer"
---@param value? userdata|any
---@return fmt.GoStringer|any "fmt.GoStringer"
function GoStringer.NewFromUserData(value) end


---GoString
---func() string
---@return string|any r1 "string"
function GoStringer:GoString() end

-- ScanState represents the scanner state passed to custom scanners.
-- Scanners may do rune-at-a-time scanning or ask the ScanState
-- to discover the next space-delimited token.
---@class fmt.ScanState
local ScanState = {}
fmt.ScanState = ScanState

---check Type "fmt.ScanState"
---@param value? any
---@return boolean
function ScanState.Check(value) end

---create Go "fmt.ScanState"
---@param value? any
---@return fmt.ScanState|any "fmt.ScanState"
function ScanState.New(value) end

---create Go "fmt.ScanState"
---@param value? table|any
---@return fmt.ScanState|any "fmt.ScanState"
function ScanState.NewFromTable(value) end

---create Go "fmt.ScanState"
---@param value? string|any
---@return fmt.ScanState|any "fmt.ScanState"
function ScanState.NewFromJson(value) end

---create Go "fmt.ScanState"
---@param value? userdata|any
---@return fmt.ScanState|any "fmt.ScanState"
function ScanState.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
-- Because ReadRune is implemented by the interface, Read should never be
-- called by the scanning routines and a valid implementation of
-- ScanState may choose always to return an error from Read.
---@param buf string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ScanState:Read(buf) end


---ReadRune
---func() (rune, int, error)
-- ReadRune reads the next rune (Unicode code point) from the input.
-- If invoked during Scanln, Fscanln, or Sscanln, ReadRune() will
-- return EOF after returning the first '\n' or when reading beyond
-- the specified width.
---@return number|any r "rune"
---@return number|any size "int"
---@return string|nil|any err "error"
function ScanState:ReadRune() end


---SkipSpace
---func()
-- SkipSpace skips space in the input. Newlines are treated appropriately
-- for the operation being performed; see the package documentation
-- for more information.
function ScanState:SkipSpace() end


---Token
---func(bool, func(rune) bool) ([]byte, error)
-- Token skips space in the input if skipSpace is true, then returns the
-- run of Unicode code points c satisfying f(c).  If f is nil,
-- !unicode.IsSpace(c) is used; that is, the token will hold non-space
-- characters. Newlines are treated appropriately for the operation being
-- performed; see the package documentation for more information.
-- The returned slice points to shared data that may be overwritten
-- by the next call to Token, a call to a Scan function using the ScanState
-- as input, or when the calling Scan method returns.
---@param skipSpace boolean|any "bool"
---@param f function|any "func(rune) bool"
---@return string|any token "[]byte"
---@return string|nil|any err "error"
function ScanState:Token(skipSpace, f) end


---UnreadRune
---func() error
-- UnreadRune causes the next call to ReadRune to return the same rune.
---@return string|nil|any r1 "error"
function ScanState:UnreadRune() end


---Width
---func() (int, bool)
-- Width returns the value of the width option and whether it has been set.
-- The unit is Unicode code points.
---@return number|any wid "int"
---@return boolean|any ok "bool"
function ScanState:Width() end

-- Scanner is implemented by any value that has a Scan method, which scans
-- the input for the representation of a value and stores the result in the
-- receiver, which must be a pointer to be useful. The Scan method is called
-- for any argument to [Scan], [Scanf], or [Scanln] that implements it.
---@class fmt.Scanner
local Scanner = {}
fmt.Scanner = Scanner

---check Type "fmt.Scanner"
---@param value? any
---@return boolean
function Scanner.Check(value) end

---create Go "fmt.Scanner"
---@param value? any
---@return fmt.Scanner|any "fmt.Scanner"
function Scanner.New(value) end

---create Go "fmt.Scanner"
---@param value? table|any
---@return fmt.Scanner|any "fmt.Scanner"
function Scanner.NewFromTable(value) end

---create Go "fmt.Scanner"
---@param value? string|any
---@return fmt.Scanner|any "fmt.Scanner"
function Scanner.NewFromJson(value) end

---create Go "fmt.Scanner"
---@param value? userdata|any
---@return fmt.Scanner|any "fmt.Scanner"
function Scanner.NewFromUserData(value) end


---Scan
---func(fmt.ScanState, rune) error
---@param state fmt.ScanState|any "fmt.ScanState"
---@param verb number|any "rune"
---@return string|nil|any r1 "error"
function Scanner:Scan(state, verb) end

-- State represents the printer state passed to custom formatters.
-- It provides access to the [io.Writer] interface plus information about
-- the flags and options for the operand's format specifier.
---@class fmt.State
local State = {}
fmt.State = State

---check Type "fmt.State"
---@param value? any
---@return boolean
function State.Check(value) end

---create Go "fmt.State"
---@param value? any
---@return fmt.State|any "fmt.State"
function State.New(value) end

---create Go "fmt.State"
---@param value? table|any
---@return fmt.State|any "fmt.State"
function State.NewFromTable(value) end

---create Go "fmt.State"
---@param value? string|any
---@return fmt.State|any "fmt.State"
function State.NewFromJson(value) end

---create Go "fmt.State"
---@param value? userdata|any
---@return fmt.State|any "fmt.State"
function State.NewFromUserData(value) end


---Flag
---func(int) bool
-- Flag reports whether the flag c, a character, has been set.
---@param c number|any "int"
---@return boolean|any r1 "bool"
function State:Flag(c) end


---Precision
---func() (int, bool)
-- Precision returns the value of the precision option and whether it has been set.
---@return number|any prec "int"
---@return boolean|any ok "bool"
function State:Precision() end


---Width
---func() (int, bool)
-- Width returns the value of the width option and whether it has been set.
---@return number|any wid "int"
---@return boolean|any ok "bool"
function State:Width() end


---Write
---func([]byte) (int, error)
-- Write is the function to call to emit formatted output to be printed.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function State:Write(b) end

-- Stringer is implemented by any value that has a String method,
-- which defines the “native” format for that value.
-- The String method is used to print values passed as an operand
-- to any format that accepts a string or to an unformatted printer
-- such as [Print].
---@class fmt.Stringer
local Stringer = {}
fmt.Stringer = Stringer

---check Type "fmt.Stringer"
---@param value? any
---@return boolean
function Stringer.Check(value) end

---create Go "fmt.Stringer"
---@param value? any
---@return fmt.Stringer|any "fmt.Stringer"
function Stringer.New(value) end

---create Go "fmt.Stringer"
---@param value? table|any
---@return fmt.Stringer|any "fmt.Stringer"
function Stringer.NewFromTable(value) end

---create Go "fmt.Stringer"
---@param value? string|any
---@return fmt.Stringer|any "fmt.Stringer"
function Stringer.NewFromJson(value) end

---create Go "fmt.Stringer"
---@param value? userdata|any
---@return fmt.Stringer|any "fmt.Stringer"
function Stringer.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function Stringer:String() end


-- Append formats using the default formats for its operands, appends the result to
-- the byte slice, and returns the updated slice.

---Append
---func([]byte, ...any) []byte
-- Append formats using the default formats for its operands, appends the result to
-- the byte slice, and returns the updated slice.
---@param b string|any "[]byte"
---@param ... any|any "[]any"
---@return string|any r1 "[]byte"
function fmt.Append(b, ...) end


-- Appendf formats according to a format specifier, appends the result to the byte
-- slice, and returns the updated slice.

---Appendf
---func([]byte, string, ...any) []byte
-- Appendf formats according to a format specifier, appends the result to the byte
-- slice, and returns the updated slice.
---@param b string|any "[]byte"
---@param format string|any "string"
---@param ... any|any "[]any"
---@return string|any r1 "[]byte"
function fmt.Appendf(b, format, ...) end


-- Appendln formats using the default formats for its operands, appends the result
-- to the byte slice, and returns the updated slice. Spaces are always added
-- between operands and a newline is appended.

---Appendln
---func([]byte, ...any) []byte
-- Appendln formats using the default formats for its operands, appends the result
-- to the byte slice, and returns the updated slice. Spaces are always added
-- between operands and a newline is appended.
---@param b string|any "[]byte"
---@param ... any|any "[]any"
---@return string|any r1 "[]byte"
function fmt.Appendln(b, ...) end


-- Errorf formats according to a format specifier and returns the string as a
-- value that satisfies error.
-- 
-- If the format specifier includes a %w verb with an error operand,
-- the returned error will implement an Unwrap method returning the operand.
-- If there is more than one %w verb, the returned error will implement an
-- Unwrap method returning a []error containing all the %w operands in the
-- order they appear in the arguments.
-- It is invalid to supply the %w verb with an operand that does not implement
-- the error interface. The %w verb is otherwise a synonym for %v.

---Errorf
---func(string, ...any) error
-- Errorf formats according to a format specifier and returns the string as a
-- value that satisfies error.
-- 
-- If the format specifier includes a %w verb with an error operand,
-- the returned error will implement an Unwrap method returning the operand.
-- If there is more than one %w verb, the returned error will implement an
-- Unwrap method returning a []error containing all the %w operands in the
-- order they appear in the arguments.
-- It is invalid to supply the %w verb with an operand that does not implement
-- the error interface. The %w verb is otherwise a synonym for %v.
---@param format string|any "string"
---@param ... any|any "[]any"
---@return string|nil|any r1 "error"
function fmt.Errorf(format, ...) end


-- FormatString returns a string representing the fully qualified formatting
-- directive captured by the [State], followed by the argument verb. ([State] does not
-- itself contain the verb.) The result has a leading percent sign followed by any
-- flags, the width, and the precision. Missing flags, width, and precision are
-- omitted. This function allows a [Formatter] to reconstruct the original
-- directive triggering the call to Format.

---FormatString
---func(fmt.State, rune) string
-- FormatString returns a string representing the fully qualified formatting
-- directive captured by the [State], followed by the argument verb. ([State] does not
-- itself contain the verb.) The result has a leading percent sign followed by any
-- flags, the width, and the precision. Missing flags, width, and precision are
-- omitted. This function allows a [Formatter] to reconstruct the original
-- directive triggering the call to Format.
---@param state fmt.State|any "fmt.State"
---@param verb number|any "rune"
---@return string|any r1 "string"
function fmt.FormatString(state, verb) end


-- Fprint formats using the default formats for its operands and writes to w.
-- Spaces are added between operands when neither is a string.
-- It returns the number of bytes written and any write error encountered.

---Fprint
---func(io.Writer, ...any) (int, error)
-- Fprint formats using the default formats for its operands and writes to w.
-- Spaces are added between operands when neither is a string.
-- It returns the number of bytes written and any write error encountered.
---@param w io.Writer|any "io.Writer"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fprint(w, ...) end


-- Fprintf formats according to a format specifier and writes to w.
-- It returns the number of bytes written and any write error encountered.

---Fprintf
---func(io.Writer, string, ...any) (int, error)
-- Fprintf formats according to a format specifier and writes to w.
-- It returns the number of bytes written and any write error encountered.
---@param w io.Writer|any "io.Writer"
---@param format string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fprintf(w, format, ...) end


-- Fprintln formats using the default formats for its operands and writes to w.
-- Spaces are always added between operands and a newline is appended.
-- It returns the number of bytes written and any write error encountered.

---Fprintln
---func(io.Writer, ...any) (int, error)
-- Fprintln formats using the default formats for its operands and writes to w.
-- Spaces are always added between operands and a newline is appended.
-- It returns the number of bytes written and any write error encountered.
---@param w io.Writer|any "io.Writer"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fprintln(w, ...) end


-- Fscan scans text read from r, storing successive space-separated
-- values into successive arguments. Newlines count as space. It
-- returns the number of items successfully scanned. If that is less
-- than the number of arguments, err will report why.

---Fscan
---func(io.Reader, ...any) (int, error)
-- Fscan scans text read from r, storing successive space-separated
-- values into successive arguments. Newlines count as space. It
-- returns the number of items successfully scanned. If that is less
-- than the number of arguments, err will report why.
---@param r io.Reader|any "io.Reader"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fscan(r, ...) end


-- Fscanf scans text read from r, storing successive space-separated
-- values into successive arguments as determined by the format. It
-- returns the number of items successfully parsed.
-- Newlines in the input must match newlines in the format.

---Fscanf
---func(io.Reader, string, ...any) (int, error)
-- Fscanf scans text read from r, storing successive space-separated
-- values into successive arguments as determined by the format. It
-- returns the number of items successfully parsed.
-- Newlines in the input must match newlines in the format.
---@param r io.Reader|any "io.Reader"
---@param format string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fscanf(r, format, ...) end


-- Fscanln is similar to [Fscan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.

---Fscanln
---func(io.Reader, ...any) (int, error)
-- Fscanln is similar to [Fscan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.
---@param r io.Reader|any "io.Reader"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Fscanln(r, ...) end


-- Print formats using the default formats for its operands and writes to standard output.
-- Spaces are added between operands when neither is a string.
-- It returns the number of bytes written and any write error encountered.

---Print
---func(...any) (int, error)
-- Print formats using the default formats for its operands and writes to standard output.
-- Spaces are added between operands when neither is a string.
-- It returns the number of bytes written and any write error encountered.
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Print(...) end


-- Printf formats according to a format specifier and writes to standard output.
-- It returns the number of bytes written and any write error encountered.

---Printf
---func(string, ...any) (int, error)
-- Printf formats according to a format specifier and writes to standard output.
-- It returns the number of bytes written and any write error encountered.
---@param format string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Printf(format, ...) end


-- Println formats using the default formats for its operands and writes to standard output.
-- Spaces are always added between operands and a newline is appended.
-- It returns the number of bytes written and any write error encountered.

---Println
---func(...any) (int, error)
-- Println formats using the default formats for its operands and writes to standard output.
-- Spaces are always added between operands and a newline is appended.
-- It returns the number of bytes written and any write error encountered.
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Println(...) end


-- Scan scans text read from standard input, storing successive
-- space-separated values into successive arguments. Newlines count
-- as space. It returns the number of items successfully scanned.
-- If that is less than the number of arguments, err will report why.

---Scan
---func(...any) (int, error)
-- Scan scans text read from standard input, storing successive
-- space-separated values into successive arguments. Newlines count
-- as space. It returns the number of items successfully scanned.
-- If that is less than the number of arguments, err will report why.
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Scan(...) end


-- Scanf scans text read from standard input, storing successive
-- space-separated values into successive arguments as determined by
-- the format. It returns the number of items successfully scanned.
-- If that is less than the number of arguments, err will report why.
-- Newlines in the input must match newlines in the format.
-- The one exception: the verb %c always scans the next rune in the
-- input, even if it is a space (or tab etc.) or newline.

---Scanf
---func(string, ...any) (int, error)
-- Scanf scans text read from standard input, storing successive
-- space-separated values into successive arguments as determined by
-- the format. It returns the number of items successfully scanned.
-- If that is less than the number of arguments, err will report why.
-- Newlines in the input must match newlines in the format.
-- The one exception: the verb %c always scans the next rune in the
-- input, even if it is a space (or tab etc.) or newline.
---@param format string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Scanf(format, ...) end


-- Scanln is similar to [Scan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.

---Scanln
---func(...any) (int, error)
-- Scanln is similar to [Scan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Scanln(...) end


-- Sprint formats using the default formats for its operands and returns the resulting string.
-- Spaces are added between operands when neither is a string.

---Sprint
---func(...any) string
-- Sprint formats using the default formats for its operands and returns the resulting string.
-- Spaces are added between operands when neither is a string.
---@param ... any|any "[]any"
---@return string|any r1 "string"
function fmt.Sprint(...) end


-- Sprintf formats according to a format specifier and returns the resulting string.

---Sprintf
---func(string, ...any) string
-- Sprintf formats according to a format specifier and returns the resulting string.
---@param format string|any "string"
---@param ... any|any "[]any"
---@return string|any r1 "string"
function fmt.Sprintf(format, ...) end


-- Sprintln formats using the default formats for its operands and returns the resulting string.
-- Spaces are always added between operands and a newline is appended.

---Sprintln
---func(...any) string
-- Sprintln formats using the default formats for its operands and returns the resulting string.
-- Spaces are always added between operands and a newline is appended.
---@param ... any|any "[]any"
---@return string|any r1 "string"
function fmt.Sprintln(...) end


-- Sscan scans the argument string, storing successive space-separated
-- values into successive arguments. Newlines count as space. It
-- returns the number of items successfully scanned. If that is less
-- than the number of arguments, err will report why.

---Sscan
---func(string, ...any) (int, error)
-- Sscan scans the argument string, storing successive space-separated
-- values into successive arguments. Newlines count as space. It
-- returns the number of items successfully scanned. If that is less
-- than the number of arguments, err will report why.
---@param str string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Sscan(str, ...) end


-- Sscanf scans the argument string, storing successive space-separated
-- values into successive arguments as determined by the format. It
-- returns the number of items successfully parsed.
-- Newlines in the input must match newlines in the format.

---Sscanf
---func(string, string, ...any) (int, error)
-- Sscanf scans the argument string, storing successive space-separated
-- values into successive arguments as determined by the format. It
-- returns the number of items successfully parsed.
-- Newlines in the input must match newlines in the format.
---@param str string|any "string"
---@param format string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Sscanf(str, format, ...) end


-- Sscanln is similar to [Sscan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.

---Sscanln
---func(string, ...any) (int, error)
-- Sscanln is similar to [Sscan], but stops scanning at a newline and
-- after the final item there must be a newline or EOF.
---@param str string|any "string"
---@param ... any|any "[]any"
---@return number|any n "int"
---@return string|nil|any err "error"
function fmt.Sscanln(str, ...) end



return fmt