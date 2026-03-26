---@meta

error("DO NOT REQUIRE THIS FILE")


---@class log
log = {}

-- A Logger represents an active logging object that generates lines of
-- output to an [io.Writer]. Each logging operation makes a single call to
-- the Writer's Write method. A Logger can be used simultaneously from
-- multiple goroutines; it guarantees to serialize access to the Writer.
---@class log.Logger
local Logger = {}
log.Logger = Logger

---check Type "*log.Logger"
---@param value? any
---@return boolean
function Logger.Check(value) end

---create Go "log.Logger"
---@param value? any
---@return log.Logger|any "*log.Logger"
function Logger.New(value) end

---create Go "log.Logger"
---@param value? table|any
---@return log.Logger|any "*log.Logger"
function Logger.NewFromTable(value) end

---create Go "log.Logger"
---@param value? string|any
---@return log.Logger|any "*log.Logger"
function Logger.NewFromJson(value) end

---create Go "log.Logger"
---@param value? userdata|any
---@return log.Logger|any "*log.Logger"
function Logger.NewFromUserData(value) end


---Fatal
---func(...any)
-- Fatal is equivalent to l.Print() followed by a call to [os.Exit](1).
---@param ... any|any "[]any"
function Logger:Fatal(...) end


---Fatalf
---func(string, ...any)
-- Fatalf is equivalent to l.Printf() followed by a call to [os.Exit](1).
---@param format string|any "string"
---@param ... any|any "[]any"
function Logger:Fatalf(format, ...) end


---Fatalln
---func(...any)
-- Fatalln is equivalent to l.Println() followed by a call to [os.Exit](1).
---@param ... any|any "[]any"
function Logger:Fatalln(...) end


---Flags
---func() int
-- Flags returns the output flags for the logger.
-- The flag bits are [Ldate], [Ltime], and so on.
---@return number|any r1 "int"
function Logger:Flags() end


---Output
---func(int, string) error
-- Output writes the output for a logging event. The string s contains
-- the text to print after the prefix specified by the flags of the
-- Logger. A newline is appended if the last character of s is not
-- already a newline. Calldepth is used to recover the PC and is
-- provided for generality, although at the moment on all pre-defined
-- paths it will be 2.
---@param calldepth number|any "int"
---@param s string|any "string"
---@return string|nil|any r1 "error"
function Logger:Output(calldepth, s) end


---Panic
---func(...any)
-- Panic is equivalent to l.Print() followed by a call to panic().
---@param ... any|any "[]any"
function Logger:Panic(...) end


---Panicf
---func(string, ...any)
-- Panicf is equivalent to l.Printf() followed by a call to panic().
---@param format string|any "string"
---@param ... any|any "[]any"
function Logger:Panicf(format, ...) end


---Panicln
---func(...any)
-- Panicln is equivalent to l.Println() followed by a call to panic().
---@param ... any|any "[]any"
function Logger:Panicln(...) end


---Prefix
---func() string
-- Prefix returns the output prefix for the logger.
---@return string|any r1 "string"
function Logger:Prefix() end


---Print
---func(...any)
-- Print calls l.Output to print to the logger.
-- Arguments are handled in the manner of [fmt.Print].
---@param ... any|any "[]any"
function Logger:Print(...) end


---Printf
---func(string, ...any)
-- Printf calls l.Output to print to the logger.
-- Arguments are handled in the manner of [fmt.Printf].
---@param format string|any "string"
---@param ... any|any "[]any"
function Logger:Printf(format, ...) end


---Println
---func(...any)
-- Println calls l.Output to print to the logger.
-- Arguments are handled in the manner of [fmt.Println].
---@param ... any|any "[]any"
function Logger:Println(...) end


---SetFlags
---func(int)
-- SetFlags sets the output flags for the logger.
-- The flag bits are [Ldate], [Ltime], and so on.
---@param flag number|any "int"
function Logger:SetFlags(flag) end


---SetOutput
---func(io.Writer)
-- SetOutput sets the output destination for the logger.
---@param w io.Writer|any "io.Writer"
function Logger:SetOutput(w) end


---SetPrefix
---func(string)
-- SetPrefix sets the output prefix for the logger.
---@param prefix string|any "string"
function Logger:SetPrefix(prefix) end


---Writer
---func() io.Writer
-- Writer returns the output destination for the logger.
---@return io.Writer|any r1 "io.Writer"
function Logger:Writer() end


-- Default returns the standard logger used by the package-level output functions.

---Default
---func() *log.Logger
-- Default returns the standard logger used by the package-level output functions.
---@return log.Logger|any r1 "*log.Logger"
function log.Default() end


-- Fatal is equivalent to [Print] followed by a call to [os.Exit](1).

---Fatal
---func(...any)
-- Fatal is equivalent to [Print] followed by a call to [os.Exit](1).
---@param ... any|any "[]any"
function log.Fatal(...) end


-- Fatalf is equivalent to [Printf] followed by a call to [os.Exit](1).

---Fatalf
---func(string, ...any)
-- Fatalf is equivalent to [Printf] followed by a call to [os.Exit](1).
---@param format string|any "string"
---@param ... any|any "[]any"
function log.Fatalf(format, ...) end


-- Fatalln is equivalent to [Println] followed by a call to [os.Exit](1).

---Fatalln
---func(...any)
-- Fatalln is equivalent to [Println] followed by a call to [os.Exit](1).
---@param ... any|any "[]any"
function log.Fatalln(...) end


-- Flags returns the output flags for the standard logger.
-- The flag bits are [Ldate], [Ltime], and so on.

---Flags
---func() int
-- Flags returns the output flags for the standard logger.
-- The flag bits are [Ldate], [Ltime], and so on.
---@return number|any r1 "int"
function log.Flags() end


-- New creates a new [Logger]. The out variable sets the
-- destination to which log data will be written.
-- The prefix appears at the beginning of each generated log line, or
-- after the log header if the [Lmsgprefix] flag is provided.
-- The flag argument defines the logging properties.

---New
---func(io.Writer, string, int) *log.Logger
-- New creates a new [Logger]. The out variable sets the
-- destination to which log data will be written.
-- The prefix appears at the beginning of each generated log line, or
-- after the log header if the [Lmsgprefix] flag is provided.
-- The flag argument defines the logging properties.
---@param out io.Writer|any "io.Writer"
---@param prefix string|any "string"
---@param flag number|any "int"
---@return log.Logger|any r1 "*log.Logger"
function log.New(out, prefix, flag) end


-- Output writes the output for a logging event. The string s contains
-- the text to print after the prefix specified by the flags of the
-- Logger. A newline is appended if the last character of s is not
-- already a newline. Calldepth is the count of the number of
-- frames to skip when computing the file name and line number
-- if [Llongfile] or [Lshortfile] is set; a value of 1 will print the details
-- for the caller of Output.

---Output
---func(int, string) error
-- Output writes the output for a logging event. The string s contains
-- the text to print after the prefix specified by the flags of the
-- Logger. A newline is appended if the last character of s is not
-- already a newline. Calldepth is the count of the number of
-- frames to skip when computing the file name and line number
-- if [Llongfile] or [Lshortfile] is set; a value of 1 will print the details
-- for the caller of Output.
---@param calldepth number|any "int"
---@param s string|any "string"
---@return string|nil|any r1 "error"
function log.Output(calldepth, s) end


-- Panic is equivalent to [Print] followed by a call to panic().

---Panic
---func(...any)
-- Panic is equivalent to [Print] followed by a call to panic().
---@param ... any|any "[]any"
function log.Panic(...) end


-- Panicf is equivalent to [Printf] followed by a call to panic().

---Panicf
---func(string, ...any)
-- Panicf is equivalent to [Printf] followed by a call to panic().
---@param format string|any "string"
---@param ... any|any "[]any"
function log.Panicf(format, ...) end


-- Panicln is equivalent to [Println] followed by a call to panic().

---Panicln
---func(...any)
-- Panicln is equivalent to [Println] followed by a call to panic().
---@param ... any|any "[]any"
function log.Panicln(...) end


-- Prefix returns the output prefix for the standard logger.

---Prefix
---func() string
-- Prefix returns the output prefix for the standard logger.
---@return string|any r1 "string"
function log.Prefix() end


-- Print calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Print].

---Print
---func(...any)
-- Print calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Print].
---@param ... any|any "[]any"
function log.Print(...) end


-- Printf calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Printf].

---Printf
---func(string, ...any)
-- Printf calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Printf].
---@param format string|any "string"
---@param ... any|any "[]any"
function log.Printf(format, ...) end


-- Println calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Println].

---Println
---func(...any)
-- Println calls Output to print to the standard logger.
-- Arguments are handled in the manner of [fmt.Println].
---@param ... any|any "[]any"
function log.Println(...) end


-- SetFlags sets the output flags for the standard logger.
-- The flag bits are [Ldate], [Ltime], and so on.

---SetFlags
---func(int)
-- SetFlags sets the output flags for the standard logger.
-- The flag bits are [Ldate], [Ltime], and so on.
---@param flag number|any "int"
function log.SetFlags(flag) end


-- SetOutput sets the output destination for the standard logger.

---SetOutput
---func(io.Writer)
-- SetOutput sets the output destination for the standard logger.
---@param w io.Writer|any "io.Writer"
function log.SetOutput(w) end


-- SetPrefix sets the output prefix for the standard logger.

---SetPrefix
---func(string)
-- SetPrefix sets the output prefix for the standard logger.
---@param prefix string|any "string"
function log.SetPrefix(prefix) end


-- Writer returns the output destination for the standard logger.

---Writer
---func() io.Writer
-- Writer returns the output destination for the standard logger.
---@return io.Writer|any r1 "io.Writer"
function log.Writer() end


---LUTC
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.LUTC = nil

---Ldate
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Ldate = nil

---Llongfile
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Llongfile = nil

---Lmicroseconds
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Lmicroseconds = nil

---Lmsgprefix
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Lmsgprefix = nil

---Lshortfile
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Lshortfile = nil

---LstdFlags
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.LstdFlags = nil

---Ltime
---untyped int
-- These flags define which text to prefix to each log entry generated by the [Logger].
-- Bits are or'ed together to control what's printed.
-- With the exception of the Lmsgprefix flag, there is no
-- control over the order they appear (the order listed here)
-- or the format they present (as described in the comments).
-- The prefix is followed by a colon only when Llongfile or Lshortfile
-- is specified.
-- For example, flags Ldate | Ltime (or LstdFlags) produce,
-- 
-- 	2009/01/23 01:23:23 message
-- 
-- while flags Ldate | Ltime | Lmicroseconds | Llongfile produce,
-- 
-- 	2009/01/23 01:23:23.123123 /a/b/c/d.go:23: message
---@type number|any
log.Ltime = nil


return log