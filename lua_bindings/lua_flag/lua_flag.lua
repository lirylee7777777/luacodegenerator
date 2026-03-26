---@meta

error("DO NOT REQUIRE THIS FILE")


---@class flag
flag = {}

-- ErrorHandling defines how [FlagSet.Parse] behaves if the parse fails.
---@class flag.ErrorHandling
local ErrorHandling = {}
flag.ErrorHandling = ErrorHandling

---check Type "*flag.ErrorHandling"
---@param value? any
---@return boolean
function ErrorHandling.Check(value) end

---create Go "flag.ErrorHandling"
---@param value? any
---@return flag.ErrorHandling|any "*flag.ErrorHandling"
function ErrorHandling.New(value) end

---create Go "flag.ErrorHandling"
---@param value? table|any
---@return flag.ErrorHandling|any "*flag.ErrorHandling"
function ErrorHandling.NewFromTable(value) end

---create Go "flag.ErrorHandling"
---@param value? string|any
---@return flag.ErrorHandling|any "*flag.ErrorHandling"
function ErrorHandling.NewFromJson(value) end

---create Go "flag.ErrorHandling"
---@param value? userdata|any
---@return flag.ErrorHandling|any "*flag.ErrorHandling"
function ErrorHandling.NewFromUserData(value) end

-- A Flag represents the state of a flag.
---@class flag.Flag
local Flag = {}
flag.Flag = Flag

---check Type "*flag.Flag"
---@param value? any
---@return boolean
function Flag.Check(value) end

---create Go "flag.Flag"
---@param value? any
---@return flag.Flag|any "*flag.Flag"
function Flag.New(value) end

---create Go "flag.Flag"
---@param value? table|any
---@return flag.Flag|any "*flag.Flag"
function Flag.NewFromTable(value) end

---create Go "flag.Flag"
---@param value? string|any
---@return flag.Flag|any "*flag.Flag"
function Flag.NewFromJson(value) end

---create Go "flag.Flag"
---@param value? userdata|any
---@return flag.Flag|any "*flag.Flag"
function Flag.NewFromUserData(value) end

---DefValue
---string
-- default value (as text); for usage message
---@type string|any
Flag.DefValue = nil

---Name
---string
-- name as it appears on command line
---@type string|any
Flag.Name = nil

---Usage
---string
-- help message
---@type string|any
Flag.Usage = nil

---Value
---flag.Value
-- value as set
---@type flag.Value|any
Flag.Value = nil

-- A FlagSet represents a set of defined flags. The zero value of a FlagSet
-- has no name and has [ContinueOnError] error handling.
-- 
-- [Flag] names must be unique within a FlagSet. An attempt to define a flag whose
-- name is already in use will cause a panic.
---@class flag.FlagSet
local FlagSet = {}
flag.FlagSet = FlagSet

---check Type "*flag.FlagSet"
---@param value? any
---@return boolean
function FlagSet.Check(value) end

---create Go "flag.FlagSet"
---@param value? any
---@return flag.FlagSet|any "*flag.FlagSet"
function FlagSet.New(value) end

---create Go "flag.FlagSet"
---@param value? table|any
---@return flag.FlagSet|any "*flag.FlagSet"
function FlagSet.NewFromTable(value) end

---create Go "flag.FlagSet"
---@param value? string|any
---@return flag.FlagSet|any "*flag.FlagSet"
function FlagSet.NewFromJson(value) end

---create Go "flag.FlagSet"
---@param value? userdata|any
---@return flag.FlagSet|any "*flag.FlagSet"
function FlagSet.NewFromUserData(value) end

---Usage
---func()
-- Usage is the function called when an error occurs while parsing flags.
-- The field is a function (not a method) that may be changed to point to
-- a custom error handler. What happens after Usage is called depends
-- on the ErrorHandling setting; for the command line, this defaults
-- to ExitOnError, which exits the program after calling Usage.
---@type function|any
FlagSet.Usage = nil


---Arg
---func(int) string
-- Arg returns the i'th argument. Arg(0) is the first remaining argument
-- after flags have been processed. Arg returns an empty string if the
-- requested element does not exist.
---@param i number|any "int"
---@return string|any r1 "string"
function FlagSet:Arg(i) end


---Args
---func() []string
-- Args returns the non-flag arguments.
---@return string[]|any r1 "[]string"
function FlagSet:Args() end


---Bool
---func(string, bool, string) *bool
-- Bool defines a bool flag with specified name, default value, and usage string.
-- The return value is the address of a bool variable that stores the value of the flag.
---@param name string|any "string"
---@param value boolean|any "bool"
---@param usage string|any "string"
---@return userdata|any r1 "*bool"
function FlagSet:Bool(name, value, usage) end


---BoolFunc
---func(string, string, func(string) error)
-- BoolFunc defines a flag with the specified name and usage string without requiring values.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.
---@param name string|any "string"
---@param usage string|any "string"
---@param fn function|any "func(string) error"
function FlagSet:BoolFunc(name, usage, fn) end


---BoolVar
---func(*bool, string, bool, string)
-- BoolVar defines a bool flag with specified name, default value, and usage string.
-- The argument p points to a bool variable in which to store the value of the flag.
---@param p userdata|any "*bool"
---@param name string|any "string"
---@param value boolean|any "bool"
---@param usage string|any "string"
function FlagSet:BoolVar(p, name, value, usage) end


---Duration
---func(string, time.Duration, string) *time.Duration
-- Duration defines a time.Duration flag with specified name, default value, and usage string.
-- The return value is the address of a time.Duration variable that stores the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.
---@param name string|any "string"
---@param value number|any "time.Duration"
---@param usage string|any "string"
---@return time.Duration|any r1 "*time.Duration"
function FlagSet:Duration(name, value, usage) end


---DurationVar
---func(*time.Duration, string, time.Duration, string)
-- DurationVar defines a time.Duration flag with specified name, default value, and usage string.
-- The argument p points to a time.Duration variable in which to store the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.
---@param p time.Duration|any "*time.Duration"
---@param name string|any "string"
---@param value number|any "time.Duration"
---@param usage string|any "string"
function FlagSet:DurationVar(p, name, value, usage) end


---ErrorHandling
---func() flag.ErrorHandling
-- ErrorHandling returns the error handling behavior of the flag set.
---@return number|any r1 "flag.ErrorHandling"
function FlagSet:ErrorHandling() end


---Float64
---func(string, float64, string) *float64
-- Float64 defines a float64 flag with specified name, default value, and usage string.
-- The return value is the address of a float64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "float64"
---@param usage string|any "string"
---@return userdata|any r1 "*float64"
function FlagSet:Float64(name, value, usage) end


---Float64Var
---func(*float64, string, float64, string)
-- Float64Var defines a float64 flag with specified name, default value, and usage string.
-- The argument p points to a float64 variable in which to store the value of the flag.
---@param p userdata|any "*float64"
---@param name string|any "string"
---@param value number|any "float64"
---@param usage string|any "string"
function FlagSet:Float64Var(p, name, value, usage) end


---Func
---func(string, string, func(string) error)
-- Func defines a flag with the specified name and usage string.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.
---@param name string|any "string"
---@param usage string|any "string"
---@param fn function|any "func(string) error"
function FlagSet:Func(name, usage, fn) end


---Init
---func(string, flag.ErrorHandling)
-- Init sets the name and error handling property for a flag set.
-- By default, the zero [FlagSet] uses an empty name and the
-- [ContinueOnError] error handling policy.
---@param name string|any "string"
---@param errorHandling number|any "flag.ErrorHandling"
function FlagSet:Init(name, errorHandling) end


---Int
---func(string, int, string) *int
-- Int defines an int flag with specified name, default value, and usage string.
-- The return value is the address of an int variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "int"
---@param usage string|any "string"
---@return userdata|any r1 "*int"
function FlagSet:Int(name, value, usage) end


---Int64
---func(string, int64, string) *int64
-- Int64 defines an int64 flag with specified name, default value, and usage string.
-- The return value is the address of an int64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "int64"
---@param usage string|any "string"
---@return userdata|any r1 "*int64"
function FlagSet:Int64(name, value, usage) end


---Int64Var
---func(*int64, string, int64, string)
-- Int64Var defines an int64 flag with specified name, default value, and usage string.
-- The argument p points to an int64 variable in which to store the value of the flag.
---@param p userdata|any "*int64"
---@param name string|any "string"
---@param value number|any "int64"
---@param usage string|any "string"
function FlagSet:Int64Var(p, name, value, usage) end


---IntVar
---func(*int, string, int, string)
-- IntVar defines an int flag with specified name, default value, and usage string.
-- The argument p points to an int variable in which to store the value of the flag.
---@param p userdata|any "*int"
---@param name string|any "string"
---@param value number|any "int"
---@param usage string|any "string"
function FlagSet:IntVar(p, name, value, usage) end


---Lookup
---func(string) *flag.Flag
-- Lookup returns the [Flag] structure of the named flag, returning nil if none exists.
---@param name string|any "string"
---@return flag.Flag|any r1 "*flag.Flag"
function FlagSet:Lookup(name) end


---NArg
---func() int
-- NArg is the number of arguments remaining after flags have been processed.
---@return number|any r1 "int"
function FlagSet:NArg() end


---NFlag
---func() int
-- NFlag returns the number of flags that have been set.
---@return number|any r1 "int"
function FlagSet:NFlag() end


---Name
---func() string
-- Name returns the name of the flag set.
---@return string|any r1 "string"
function FlagSet:Name() end


---Output
---func() io.Writer
-- Output returns the destination for usage and error messages. [os.Stderr] is returned if
-- output was not set or was set to nil.
---@return io.Writer|any r1 "io.Writer"
function FlagSet:Output() end


---Parse
---func([]string) error
-- Parse parses flag definitions from the argument list, which should not
-- include the command name. Must be called after all flags in the [FlagSet]
-- are defined and before flags are accessed by the program.
-- The return value will be [ErrHelp] if -help or -h were set but not defined.
---@param arguments string[]|any "[]string"
---@return string|nil|any r1 "error"
function FlagSet:Parse(arguments) end


---Parsed
---func() bool
-- Parsed reports whether f.Parse has been called.
---@return boolean|any r1 "bool"
function FlagSet:Parsed() end


---PrintDefaults
---func()
-- PrintDefaults prints, to standard error unless configured otherwise, the
-- default values of all defined command-line flags in the set. See the
-- documentation for the global function PrintDefaults for more information.
function FlagSet:PrintDefaults() end


---Set
---func(string, string) error
-- Set sets the value of the named flag.
---@param name string|any "string"
---@param value string|any "string"
---@return string|nil|any r1 "error"
function FlagSet:Set(name, value) end


---SetOutput
---func(io.Writer)
-- SetOutput sets the destination for usage and error messages.
-- If output is nil, [os.Stderr] is used.
---@param output io.Writer|any "io.Writer"
function FlagSet:SetOutput(output) end


---String
---func(string, string, string) *string
-- String defines a string flag with specified name, default value, and usage string.
-- The return value is the address of a string variable that stores the value of the flag.
---@param name string|any "string"
---@param value string|any "string"
---@param usage string|any "string"
---@return userdata|any r1 "*string"
function FlagSet:String(name, value, usage) end


---StringVar
---func(*string, string, string, string)
-- StringVar defines a string flag with specified name, default value, and usage string.
-- The argument p points to a string variable in which to store the value of the flag.
---@param p userdata|any "*string"
---@param name string|any "string"
---@param value string|any "string"
---@param usage string|any "string"
function FlagSet:StringVar(p, name, value, usage) end


---TextVar
---func(encoding.TextUnmarshaler, string, encoding.TextMarshaler, string)
-- TextVar defines a flag with a specified name, default value, and usage string.
-- The argument p must be a pointer to a variable that will hold the value
-- of the flag, and p must implement encoding.TextUnmarshaler.
-- If the flag is used, the flag value will be passed to p's UnmarshalText method.
-- The type of the default value must be the same as the type of p.
---@param p encoding.TextUnmarshaler|any "encoding.TextUnmarshaler"
---@param name string|any "string"
---@param value encoding.TextMarshaler|any "encoding.TextMarshaler"
---@param usage string|any "string"
function FlagSet:TextVar(p, name, value, usage) end


---Uint
---func(string, uint, string) *uint
-- Uint defines a uint flag with specified name, default value, and usage string.
-- The return value is the address of a uint variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "uint"
---@param usage string|any "string"
---@return userdata|any r1 "*uint"
function FlagSet:Uint(name, value, usage) end


---Uint64
---func(string, uint64, string) *uint64
-- Uint64 defines a uint64 flag with specified name, default value, and usage string.
-- The return value is the address of a uint64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "uint64"
---@param usage string|any "string"
---@return userdata|any r1 "*uint64"
function FlagSet:Uint64(name, value, usage) end


---Uint64Var
---func(*uint64, string, uint64, string)
-- Uint64Var defines a uint64 flag with specified name, default value, and usage string.
-- The argument p points to a uint64 variable in which to store the value of the flag.
---@param p userdata|any "*uint64"
---@param name string|any "string"
---@param value number|any "uint64"
---@param usage string|any "string"
function FlagSet:Uint64Var(p, name, value, usage) end


---UintVar
---func(*uint, string, uint, string)
-- UintVar defines a uint flag with specified name, default value, and usage string.
-- The argument p points to a uint variable in which to store the value of the flag.
---@param p userdata|any "*uint"
---@param name string|any "string"
---@param value number|any "uint"
---@param usage string|any "string"
function FlagSet:UintVar(p, name, value, usage) end


---Var
---func(flag.Value, string, string)
-- Var defines a flag with the specified name and usage string. The type and
-- value of the flag are represented by the first argument, of type [Value], which
-- typically holds a user-defined implementation of [Value]. For instance, the
-- caller could create a flag that turns a comma-separated string into a slice
-- of strings by giving the slice the methods of [Value]; in particular, [Set] would
-- decompose the comma-separated string into the slice.
---@param value flag.Value|any "flag.Value"
---@param name string|any "string"
---@param usage string|any "string"
function FlagSet:Var(value, name, usage) end


---Visit
---func(func(*flag.Flag))
-- Visit visits the flags in lexicographical order, calling fn for each.
-- It visits only those flags that have been set.
---@param fn function|any "func(*flag.Flag)"
function FlagSet:Visit(fn) end


---VisitAll
---func(func(*flag.Flag))
-- VisitAll visits the flags in lexicographical order, calling fn for each.
-- It visits all flags, even those not set.
---@param fn function|any "func(*flag.Flag)"
function FlagSet:VisitAll(fn) end

-- Getter is an interface that allows the contents of a [Value] to be retrieved.
-- It wraps the [Value] interface, rather than being part of it, because it
-- appeared after Go 1 and its compatibility rules. All [Value] types provided
-- by this package satisfy the [Getter] interface, except the type used by [Func].
---@class flag.Getter
local Getter = {}
flag.Getter = Getter

---check Type "flag.Getter"
---@param value? any
---@return boolean
function Getter.Check(value) end

---create Go "flag.Getter"
---@param value? any
---@return flag.Getter|any "flag.Getter"
function Getter.New(value) end

---create Go "flag.Getter"
---@param value? table|any
---@return flag.Getter|any "flag.Getter"
function Getter.NewFromTable(value) end

---create Go "flag.Getter"
---@param value? string|any
---@return flag.Getter|any "flag.Getter"
function Getter.NewFromJson(value) end

---create Go "flag.Getter"
---@param value? userdata|any
---@return flag.Getter|any "flag.Getter"
function Getter.NewFromUserData(value) end


---Get
---func() any
---@return any|any r1 "any"
function Getter:Get() end


---Set
---func(string) error
---@param a1 string|any "string"
---@return string|nil|any r1 "error"
function Getter:Set(a1) end


---String
---func() string
---@return string|any r1 "string"
function Getter:String() end

-- Value is the interface to the dynamic value stored in a flag.
-- (The default value is represented as a string.)
-- 
-- If a Value has an IsBoolFlag() bool method returning true,
-- the command-line parser makes -name equivalent to -name=true
-- rather than using the next command-line argument.
-- 
-- Set is called once, in command line order, for each flag present.
-- The flag package may call the [String] method with a zero-valued receiver,
-- such as a nil pointer.
---@class flag.Value
local Value = {}
flag.Value = Value

---check Type "flag.Value"
---@param value? any
---@return boolean
function Value.Check(value) end

---create Go "flag.Value"
---@param value? any
---@return flag.Value|any "flag.Value"
function Value.New(value) end

---create Go "flag.Value"
---@param value? table|any
---@return flag.Value|any "flag.Value"
function Value.NewFromTable(value) end

---create Go "flag.Value"
---@param value? string|any
---@return flag.Value|any "flag.Value"
function Value.NewFromJson(value) end

---create Go "flag.Value"
---@param value? userdata|any
---@return flag.Value|any "flag.Value"
function Value.NewFromUserData(value) end


---Set
---func(string) error
---@param a1 string|any "string"
---@return string|nil|any r1 "error"
function Value:Set(a1) end


---String
---func() string
---@return string|any r1 "string"
function Value:String() end


-- Arg returns the i'th command-line argument. Arg(0) is the first remaining argument
-- after flags have been processed. Arg returns an empty string if the
-- requested element does not exist.

---Arg
---func(int) string
-- Arg returns the i'th command-line argument. Arg(0) is the first remaining argument
-- after flags have been processed. Arg returns an empty string if the
-- requested element does not exist.
---@param i number|any "int"
---@return string|any r1 "string"
function flag.Arg(i) end


-- Args returns the non-flag command-line arguments.

---Args
---func() []string
-- Args returns the non-flag command-line arguments.
---@return string[]|any r1 "[]string"
function flag.Args() end


-- Bool defines a bool flag with specified name, default value, and usage string.
-- The return value is the address of a bool variable that stores the value of the flag.

---Bool
---func(string, bool, string) *bool
-- Bool defines a bool flag with specified name, default value, and usage string.
-- The return value is the address of a bool variable that stores the value of the flag.
---@param name string|any "string"
---@param value boolean|any "bool"
---@param usage string|any "string"
---@return userdata|any r1 "*bool"
function flag.Bool(name, value, usage) end


-- BoolFunc defines a flag with the specified name and usage string without requiring values.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.

---BoolFunc
---func(string, string, func(string) error)
-- BoolFunc defines a flag with the specified name and usage string without requiring values.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.
---@param name string|any "string"
---@param usage string|any "string"
---@param fn function|any "func(string) error"
function flag.BoolFunc(name, usage, fn) end


-- BoolVar defines a bool flag with specified name, default value, and usage string.
-- The argument p points to a bool variable in which to store the value of the flag.

---BoolVar
---func(*bool, string, bool, string)
-- BoolVar defines a bool flag with specified name, default value, and usage string.
-- The argument p points to a bool variable in which to store the value of the flag.
---@param p userdata|any "*bool"
---@param name string|any "string"
---@param value boolean|any "bool"
---@param usage string|any "string"
function flag.BoolVar(p, name, value, usage) end


-- Duration defines a time.Duration flag with specified name, default value, and usage string.
-- The return value is the address of a time.Duration variable that stores the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.

---Duration
---func(string, time.Duration, string) *time.Duration
-- Duration defines a time.Duration flag with specified name, default value, and usage string.
-- The return value is the address of a time.Duration variable that stores the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.
---@param name string|any "string"
---@param value number|any "time.Duration"
---@param usage string|any "string"
---@return time.Duration|any r1 "*time.Duration"
function flag.Duration(name, value, usage) end


-- DurationVar defines a time.Duration flag with specified name, default value, and usage string.
-- The argument p points to a time.Duration variable in which to store the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.

---DurationVar
---func(*time.Duration, string, time.Duration, string)
-- DurationVar defines a time.Duration flag with specified name, default value, and usage string.
-- The argument p points to a time.Duration variable in which to store the value of the flag.
-- The flag accepts a value acceptable to time.ParseDuration.
---@param p time.Duration|any "*time.Duration"
---@param name string|any "string"
---@param value number|any "time.Duration"
---@param usage string|any "string"
function flag.DurationVar(p, name, value, usage) end


-- Float64 defines a float64 flag with specified name, default value, and usage string.
-- The return value is the address of a float64 variable that stores the value of the flag.

---Float64
---func(string, float64, string) *float64
-- Float64 defines a float64 flag with specified name, default value, and usage string.
-- The return value is the address of a float64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "float64"
---@param usage string|any "string"
---@return userdata|any r1 "*float64"
function flag.Float64(name, value, usage) end


-- Float64Var defines a float64 flag with specified name, default value, and usage string.
-- The argument p points to a float64 variable in which to store the value of the flag.

---Float64Var
---func(*float64, string, float64, string)
-- Float64Var defines a float64 flag with specified name, default value, and usage string.
-- The argument p points to a float64 variable in which to store the value of the flag.
---@param p userdata|any "*float64"
---@param name string|any "string"
---@param value number|any "float64"
---@param usage string|any "string"
function flag.Float64Var(p, name, value, usage) end


-- Func defines a flag with the specified name and usage string.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.

---Func
---func(string, string, func(string) error)
-- Func defines a flag with the specified name and usage string.
-- Each time the flag is seen, fn is called with the value of the flag.
-- If fn returns a non-nil error, it will be treated as a flag value parsing error.
---@param name string|any "string"
---@param usage string|any "string"
---@param fn function|any "func(string) error"
function flag.Func(name, usage, fn) end


-- Int defines an int flag with specified name, default value, and usage string.
-- The return value is the address of an int variable that stores the value of the flag.

---Int
---func(string, int, string) *int
-- Int defines an int flag with specified name, default value, and usage string.
-- The return value is the address of an int variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "int"
---@param usage string|any "string"
---@return userdata|any r1 "*int"
function flag.Int(name, value, usage) end


-- Int64 defines an int64 flag with specified name, default value, and usage string.
-- The return value is the address of an int64 variable that stores the value of the flag.

---Int64
---func(string, int64, string) *int64
-- Int64 defines an int64 flag with specified name, default value, and usage string.
-- The return value is the address of an int64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "int64"
---@param usage string|any "string"
---@return userdata|any r1 "*int64"
function flag.Int64(name, value, usage) end


-- Int64Var defines an int64 flag with specified name, default value, and usage string.
-- The argument p points to an int64 variable in which to store the value of the flag.

---Int64Var
---func(*int64, string, int64, string)
-- Int64Var defines an int64 flag with specified name, default value, and usage string.
-- The argument p points to an int64 variable in which to store the value of the flag.
---@param p userdata|any "*int64"
---@param name string|any "string"
---@param value number|any "int64"
---@param usage string|any "string"
function flag.Int64Var(p, name, value, usage) end


-- IntVar defines an int flag with specified name, default value, and usage string.
-- The argument p points to an int variable in which to store the value of the flag.

---IntVar
---func(*int, string, int, string)
-- IntVar defines an int flag with specified name, default value, and usage string.
-- The argument p points to an int variable in which to store the value of the flag.
---@param p userdata|any "*int"
---@param name string|any "string"
---@param value number|any "int"
---@param usage string|any "string"
function flag.IntVar(p, name, value, usage) end


-- Lookup returns the [Flag] structure of the named command-line flag,
-- returning nil if none exists.

---Lookup
---func(string) *flag.Flag
-- Lookup returns the [Flag] structure of the named command-line flag,
-- returning nil if none exists.
---@param name string|any "string"
---@return flag.Flag|any r1 "*flag.Flag"
function flag.Lookup(name) end


-- NArg is the number of arguments remaining after flags have been processed.

---NArg
---func() int
-- NArg is the number of arguments remaining after flags have been processed.
---@return number|any r1 "int"
function flag.NArg() end


-- NFlag returns the number of command-line flags that have been set.

---NFlag
---func() int
-- NFlag returns the number of command-line flags that have been set.
---@return number|any r1 "int"
function flag.NFlag() end


-- NewFlagSet returns a new, empty flag set with the specified name and
-- error handling property. If the name is not empty, it will be printed
-- in the default usage message and in error messages.

---NewFlagSet
---func(string, flag.ErrorHandling) *flag.FlagSet
-- NewFlagSet returns a new, empty flag set with the specified name and
-- error handling property. If the name is not empty, it will be printed
-- in the default usage message and in error messages.
---@param name string|any "string"
---@param errorHandling number|any "flag.ErrorHandling"
---@return flag.FlagSet|any r1 "*flag.FlagSet"
function flag.NewFlagSet(name, errorHandling) end


-- Parse parses the command-line flags from [os.Args][1:]. Must be called
-- after all flags are defined and before flags are accessed by the program.

---Parse
---func()
-- Parse parses the command-line flags from [os.Args][1:]. Must be called
-- after all flags are defined and before flags are accessed by the program.
function flag.Parse() end


-- Parsed reports whether the command-line flags have been parsed.

---Parsed
---func() bool
-- Parsed reports whether the command-line flags have been parsed.
---@return boolean|any r1 "bool"
function flag.Parsed() end


-- PrintDefaults prints, to standard error unless configured otherwise,
-- a usage message showing the default settings of all defined
-- command-line flags.
-- For an integer valued flag x, the default output has the form
-- 
-- 	-x int
-- 		usage-message-for-x (default 7)
-- 
-- The usage message will appear on a separate line for anything but
-- a bool flag with a one-byte name. For bool flags, the type is
-- omitted and if the flag name is one byte the usage message appears
-- on the same line. The parenthetical default is omitted if the
-- default is the zero value for the type. The listed type, here int,
-- can be changed by placing a back-quoted name in the flag's usage
-- string; the first such item in the message is taken to be a parameter
-- name to show in the message and the back quotes are stripped from
-- the message when displayed. For instance, given
-- 
-- 	flag.String("I", "", "search `directory` for include files")
-- 
-- the output will be
-- 
-- 	-I directory
-- 		search directory for include files.
-- 
-- To change the destination for flag messages, call [CommandLine].SetOutput.

---PrintDefaults
---func()
-- PrintDefaults prints, to standard error unless configured otherwise,
-- a usage message showing the default settings of all defined
-- command-line flags.
-- For an integer valued flag x, the default output has the form
-- 
-- 	-x int
-- 		usage-message-for-x (default 7)
-- 
-- The usage message will appear on a separate line for anything but
-- a bool flag with a one-byte name. For bool flags, the type is
-- omitted and if the flag name is one byte the usage message appears
-- on the same line. The parenthetical default is omitted if the
-- default is the zero value for the type. The listed type, here int,
-- can be changed by placing a back-quoted name in the flag's usage
-- string; the first such item in the message is taken to be a parameter
-- name to show in the message and the back quotes are stripped from
-- the message when displayed. For instance, given
-- 
-- 	flag.String("I", "", "search `directory` for include files")
-- 
-- the output will be
-- 
-- 	-I directory
-- 		search directory for include files.
-- 
-- To change the destination for flag messages, call [CommandLine].SetOutput.
function flag.PrintDefaults() end


-- Set sets the value of the named command-line flag.

---Set
---func(string, string) error
-- Set sets the value of the named command-line flag.
---@param name string|any "string"
---@param value string|any "string"
---@return string|nil|any r1 "error"
function flag.Set(name, value) end


-- String defines a string flag with specified name, default value, and usage string.
-- The return value is the address of a string variable that stores the value of the flag.

---String
---func(string, string, string) *string
-- String defines a string flag with specified name, default value, and usage string.
-- The return value is the address of a string variable that stores the value of the flag.
---@param name string|any "string"
---@param value string|any "string"
---@param usage string|any "string"
---@return userdata|any r1 "*string"
function flag.String(name, value, usage) end


-- StringVar defines a string flag with specified name, default value, and usage string.
-- The argument p points to a string variable in which to store the value of the flag.

---StringVar
---func(*string, string, string, string)
-- StringVar defines a string flag with specified name, default value, and usage string.
-- The argument p points to a string variable in which to store the value of the flag.
---@param p userdata|any "*string"
---@param name string|any "string"
---@param value string|any "string"
---@param usage string|any "string"
function flag.StringVar(p, name, value, usage) end


-- TextVar defines a flag with a specified name, default value, and usage string.
-- The argument p must be a pointer to a variable that will hold the value
-- of the flag, and p must implement encoding.TextUnmarshaler.
-- If the flag is used, the flag value will be passed to p's UnmarshalText method.
-- The type of the default value must be the same as the type of p.

---TextVar
---func(encoding.TextUnmarshaler, string, encoding.TextMarshaler, string)
-- TextVar defines a flag with a specified name, default value, and usage string.
-- The argument p must be a pointer to a variable that will hold the value
-- of the flag, and p must implement encoding.TextUnmarshaler.
-- If the flag is used, the flag value will be passed to p's UnmarshalText method.
-- The type of the default value must be the same as the type of p.
---@param p encoding.TextUnmarshaler|any "encoding.TextUnmarshaler"
---@param name string|any "string"
---@param value encoding.TextMarshaler|any "encoding.TextMarshaler"
---@param usage string|any "string"
function flag.TextVar(p, name, value, usage) end


-- Uint defines a uint flag with specified name, default value, and usage string.
-- The return value is the address of a uint variable that stores the value of the flag.

---Uint
---func(string, uint, string) *uint
-- Uint defines a uint flag with specified name, default value, and usage string.
-- The return value is the address of a uint variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "uint"
---@param usage string|any "string"
---@return userdata|any r1 "*uint"
function flag.Uint(name, value, usage) end


-- Uint64 defines a uint64 flag with specified name, default value, and usage string.
-- The return value is the address of a uint64 variable that stores the value of the flag.

---Uint64
---func(string, uint64, string) *uint64
-- Uint64 defines a uint64 flag with specified name, default value, and usage string.
-- The return value is the address of a uint64 variable that stores the value of the flag.
---@param name string|any "string"
---@param value number|any "uint64"
---@param usage string|any "string"
---@return userdata|any r1 "*uint64"
function flag.Uint64(name, value, usage) end


-- Uint64Var defines a uint64 flag with specified name, default value, and usage string.
-- The argument p points to a uint64 variable in which to store the value of the flag.

---Uint64Var
---func(*uint64, string, uint64, string)
-- Uint64Var defines a uint64 flag with specified name, default value, and usage string.
-- The argument p points to a uint64 variable in which to store the value of the flag.
---@param p userdata|any "*uint64"
---@param name string|any "string"
---@param value number|any "uint64"
---@param usage string|any "string"
function flag.Uint64Var(p, name, value, usage) end


-- UintVar defines a uint flag with specified name, default value, and usage string.
-- The argument p points to a uint variable in which to store the value of the flag.

---UintVar
---func(*uint, string, uint, string)
-- UintVar defines a uint flag with specified name, default value, and usage string.
-- The argument p points to a uint variable in which to store the value of the flag.
---@param p userdata|any "*uint"
---@param name string|any "string"
---@param value number|any "uint"
---@param usage string|any "string"
function flag.UintVar(p, name, value, usage) end


-- UnquoteUsage extracts a back-quoted name from the usage
-- string for a flag and returns it and the un-quoted usage.
-- Given "a `name` to show" it returns ("name", "a name to show").
-- If there are no back quotes, the name is an educated guess of the
-- type of the flag's value, or the empty string if the flag is boolean.

---UnquoteUsage
---func(*flag.Flag) (string, string)
-- UnquoteUsage extracts a back-quoted name from the usage
-- string for a flag and returns it and the un-quoted usage.
-- Given "a `name` to show" it returns ("name", "a name to show").
-- If there are no back quotes, the name is an educated guess of the
-- type of the flag's value, or the empty string if the flag is boolean.
---@param flag flag.Flag|any "*flag.Flag"
---@return string|any name "string"
---@return string|any usage "string"
function flag.UnquoteUsage(flag) end


-- Var defines a flag with the specified name and usage string. The type and
-- value of the flag are represented by the first argument, of type [Value], which
-- typically holds a user-defined implementation of [Value]. For instance, the
-- caller could create a flag that turns a comma-separated string into a slice
-- of strings by giving the slice the methods of [Value]; in particular, [Set] would
-- decompose the comma-separated string into the slice.

---Var
---func(flag.Value, string, string)
-- Var defines a flag with the specified name and usage string. The type and
-- value of the flag are represented by the first argument, of type [Value], which
-- typically holds a user-defined implementation of [Value]. For instance, the
-- caller could create a flag that turns a comma-separated string into a slice
-- of strings by giving the slice the methods of [Value]; in particular, [Set] would
-- decompose the comma-separated string into the slice.
---@param value flag.Value|any "flag.Value"
---@param name string|any "string"
---@param usage string|any "string"
function flag.Var(value, name, usage) end


-- Visit visits the command-line flags in lexicographical order, calling fn
-- for each. It visits only those flags that have been set.

---Visit
---func(func(*flag.Flag))
-- Visit visits the command-line flags in lexicographical order, calling fn
-- for each. It visits only those flags that have been set.
---@param fn function|any "func(*flag.Flag)"
function flag.Visit(fn) end


-- VisitAll visits the command-line flags in lexicographical order, calling
-- fn for each. It visits all flags, even those not set.

---VisitAll
---func(func(*flag.Flag))
-- VisitAll visits the command-line flags in lexicographical order, calling
-- fn for each. It visits all flags, even those not set.
---@param fn function|any "func(*flag.Flag)"
function flag.VisitAll(fn) end


---CommandLine
---*flag.FlagSet
-- CommandLine is the default set of command-line flags, parsed from [os.Args].
-- The top-level functions such as [BoolVar], [Arg], and so on are wrappers for the
-- methods of CommandLine.
---@type flag.FlagSet|any
flag.CommandLine = nil

---ErrHelp
---error
-- ErrHelp is the error returned if the -help or -h flag is invoked
-- but no such flag is defined.
---@type string|nil|any
flag.ErrHelp = nil

---Usage
---func()
-- Usage prints a usage message documenting all defined command-line flags
-- to [CommandLine]'s output, which by default is [os.Stderr].
-- It is called when an error occurs while parsing flags.
-- The function is a variable that may be changed to point to a custom function.
-- By default it prints a simple header and calls [PrintDefaults]; for details about the
-- format of the output and how to control it, see the documentation for [PrintDefaults].
-- Custom usage functions may choose to exit the program; by default exiting
-- happens anyway as the command line's error handling strategy is set to
-- [ExitOnError].
---@type function|any
flag.Usage = nil

---ContinueOnError
---flag.ErrorHandling
-- These constants cause [FlagSet.Parse] to behave as described if the parse fails.
---@type number|any
flag.ContinueOnError = nil

---ExitOnError
---flag.ErrorHandling
-- These constants cause [FlagSet.Parse] to behave as described if the parse fails.
---@type number|any
flag.ExitOnError = nil

---PanicOnError
---flag.ErrorHandling
-- These constants cause [FlagSet.Parse] to behave as described if the parse fails.
---@type number|any
flag.PanicOnError = nil


return flag