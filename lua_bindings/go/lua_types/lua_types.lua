---@meta

error("DO NOT REQUIRE THIS FILE")


---@class types
types = {}

-- An Alias represents an alias type.
-- 
-- Alias types are created by alias declarations such as:
-- 
-- 	type A = int
-- 
-- The type on the right-hand side of the declaration can be accessed
-- using [Alias.Rhs]. This type may itself be an alias.
-- Call [Unalias] to obtain the first non-alias type in a chain of
-- alias type declarations.
-- 
-- Like a defined ([Named]) type, an alias type has a name.
-- Use the [Alias.Obj] method to access its [TypeName] object.
-- 
-- Historically, Alias types were not materialized so that, in the example
-- above, A's type was represented by a Basic (int), not an Alias
-- whose [Alias.Rhs] is int. But Go 1.24 allows you to declare an
-- alias type with type parameters or arguments:
-- 
-- 	type Set[K comparable] = map[K]bool
-- 	s := make(Set[String])
-- 
-- and this requires that Alias types be materialized. Use the
-- [Alias.TypeParams] and [Alias.TypeArgs] methods to access them.
-- 
-- To ease the transition, the Alias type was introduced in go1.22,
-- but the type-checker would not construct values of this type unless
-- the GODEBUG=gotypesalias=1 environment variable was provided.
-- Starting in go1.23, this variable is enabled by default.
-- This setting also causes the predeclared type "any" to be
-- represented as an Alias, not a bare [Interface].
---@class types.Alias
local Alias = {}
types.Alias = Alias

---check Type "*types.Alias"
---@param value? any
---@return boolean
function Alias.Check(value) end

---create Go "types.Alias"
---@param value? any
---@return types.Alias|any "*types.Alias"
function Alias.New(value) end

---create Go "types.Alias"
---@param value? table|any
---@return types.Alias|any "*types.Alias"
function Alias.NewFromTable(value) end

---create Go "types.Alias"
---@param value? string|any
---@return types.Alias|any "*types.Alias"
function Alias.NewFromJson(value) end

---create Go "types.Alias"
---@param value? userdata|any
---@return types.Alias|any "*types.Alias"
function Alias.NewFromUserData(value) end


---Obj
---func() *types.TypeName
-- Obj returns the type name for the declaration defining the alias type a.
-- For instantiated types, this is same as the type name of the origin type.
---@return types.TypeName|any r1 "*types.TypeName"
function Alias:Obj() end


---Origin
---func() *types.Alias
-- Origin returns the generic Alias type of which a is an instance.
-- If a is not an instance of a generic alias, Origin returns a.
---@return types.Alias|any r1 "*types.Alias"
function Alias:Origin() end


---Rhs
---func() types.Type
-- Rhs returns the type R on the right-hand side of an alias
-- declaration "type A = R", which may be another alias.
---@return types.Type|any r1 "types.Type"
function Alias:Rhs() end


---SetTypeParams
---func([]*types.TypeParam)
-- SetTypeParams sets the type parameters of the alias type a.
-- The alias a must not have type arguments.
---@param tparams types.TypeParam[]|any "[]*types.TypeParam"
function Alias:SetTypeParams(tparams) end


---String
---func() string
---@return string|any r1 "string"
function Alias:String() end


---TypeArgs
---func() *types.TypeList
-- TypeArgs returns the type arguments used to instantiate the Alias type.
-- If a is not an instance of a generic alias, the result is nil.
---@return types.TypeList|any r1 "*types.TypeList"
function Alias:TypeArgs() end


---TypeParams
---func() *types.TypeParamList
-- TypeParams returns the type parameters of the alias type a, or nil.
-- A generic Alias and its instances have the same type parameters.
---@return types.TypeParamList|any r1 "*types.TypeParamList"
function Alias:TypeParams() end


---Underlying
---func() types.Type
-- Underlying returns the [underlying type] of the alias type a, which is the
-- underlying type of the aliased type. Underlying types are never Named,
-- TypeParam, or Alias types.
-- 
-- [underlying type]: https:--go.dev/ref/spec#Underlying_types.
---@return types.Type|any r1 "types.Type"
function Alias:Underlying() end

-- An ArgumentError holds an error associated with an argument index.
---@class types.ArgumentError
local ArgumentError = {}
types.ArgumentError = ArgumentError

---check Type "*types.ArgumentError"
---@param value? any
---@return boolean
function ArgumentError.Check(value) end

---create Go "types.ArgumentError"
---@param value? any
---@return types.ArgumentError|any "*types.ArgumentError"
function ArgumentError.New(value) end

---create Go "types.ArgumentError"
---@param value? table|any
---@return types.ArgumentError|any "*types.ArgumentError"
function ArgumentError.NewFromTable(value) end

---create Go "types.ArgumentError"
---@param value? string|any
---@return types.ArgumentError|any "*types.ArgumentError"
function ArgumentError.NewFromJson(value) end

---create Go "types.ArgumentError"
---@param value? userdata|any
---@return types.ArgumentError|any "*types.ArgumentError"
function ArgumentError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
ArgumentError.Err = nil

---Index
---int
---@type number|any
ArgumentError.Index = nil


---Error
---func() string
---@return string|any r1 "string"
function ArgumentError:Error() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function ArgumentError:Unwrap() end

-- An Array represents an array type.
---@class types.Array
local Array = {}
types.Array = Array

---check Type "*types.Array"
---@param value? any
---@return boolean
function Array.Check(value) end

---create Go "types.Array"
---@param value? any
---@return types.Array|any "*types.Array"
function Array.New(value) end

---create Go "types.Array"
---@param value? table|any
---@return types.Array|any "*types.Array"
function Array.NewFromTable(value) end

---create Go "types.Array"
---@param value? string|any
---@return types.Array|any "*types.Array"
function Array.NewFromJson(value) end

---create Go "types.Array"
---@param value? userdata|any
---@return types.Array|any "*types.Array"
function Array.NewFromUserData(value) end


---Elem
---func() types.Type
-- Elem returns element type of array a.
---@return types.Type|any r1 "types.Type"
function Array:Elem() end


---Len
---func() int64
-- Len returns the length of array a.
-- A negative result indicates an unknown length.
---@return number|any r1 "int64"
function Array:Len() end


---String
---func() string
---@return string|any r1 "string"
function Array:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Array:Underlying() end

-- A Basic represents a basic type.
---@class types.Basic
local Basic = {}
types.Basic = Basic

---check Type "*types.Basic"
---@param value? any
---@return boolean
function Basic.Check(value) end

---create Go "types.Basic"
---@param value? any
---@return types.Basic|any "*types.Basic"
function Basic.New(value) end

---create Go "types.Basic"
---@param value? table|any
---@return types.Basic|any "*types.Basic"
function Basic.NewFromTable(value) end

---create Go "types.Basic"
---@param value? string|any
---@return types.Basic|any "*types.Basic"
function Basic.NewFromJson(value) end

---create Go "types.Basic"
---@param value? userdata|any
---@return types.Basic|any "*types.Basic"
function Basic.NewFromUserData(value) end


---Info
---func() types.BasicInfo
-- Info returns information about properties of basic type b.
---@return number|any r1 "types.BasicInfo"
function Basic:Info() end


---Kind
---func() types.BasicKind
-- Kind returns the kind of basic type b.
---@return number|any r1 "types.BasicKind"
function Basic:Kind() end


---Name
---func() string
-- Name returns the name of basic type b.
---@return string|any r1 "string"
function Basic:Name() end


---String
---func() string
---@return string|any r1 "string"
function Basic:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Basic:Underlying() end

-- BasicInfo is a set of flags describing properties of a basic type.
---@class types.BasicInfo
local BasicInfo = {}
types.BasicInfo = BasicInfo

---check Type "*types.BasicInfo"
---@param value? any
---@return boolean
function BasicInfo.Check(value) end

---create Go "types.BasicInfo"
---@param value? any
---@return types.BasicInfo|any "*types.BasicInfo"
function BasicInfo.New(value) end

---create Go "types.BasicInfo"
---@param value? table|any
---@return types.BasicInfo|any "*types.BasicInfo"
function BasicInfo.NewFromTable(value) end

---create Go "types.BasicInfo"
---@param value? string|any
---@return types.BasicInfo|any "*types.BasicInfo"
function BasicInfo.NewFromJson(value) end

---create Go "types.BasicInfo"
---@param value? userdata|any
---@return types.BasicInfo|any "*types.BasicInfo"
function BasicInfo.NewFromUserData(value) end

-- BasicKind describes the kind of basic type.
---@class types.BasicKind
local BasicKind = {}
types.BasicKind = BasicKind

---check Type "*types.BasicKind"
---@param value? any
---@return boolean
function BasicKind.Check(value) end

---create Go "types.BasicKind"
---@param value? any
---@return types.BasicKind|any "*types.BasicKind"
function BasicKind.New(value) end

---create Go "types.BasicKind"
---@param value? table|any
---@return types.BasicKind|any "*types.BasicKind"
function BasicKind.NewFromTable(value) end

---create Go "types.BasicKind"
---@param value? string|any
---@return types.BasicKind|any "*types.BasicKind"
function BasicKind.NewFromJson(value) end

---create Go "types.BasicKind"
---@param value? userdata|any
---@return types.BasicKind|any "*types.BasicKind"
function BasicKind.NewFromUserData(value) end

-- A Builtin represents a built-in function.
-- Builtins don't have a valid type.
---@class types.Builtin
local Builtin = {}
types.Builtin = Builtin

---check Type "*types.Builtin"
---@param value? any
---@return boolean
function Builtin.Check(value) end

---create Go "types.Builtin"
---@param value? any
---@return types.Builtin|any "*types.Builtin"
function Builtin.New(value) end

---create Go "types.Builtin"
---@param value? table|any
---@return types.Builtin|any "*types.Builtin"
function Builtin.NewFromTable(value) end

---create Go "types.Builtin"
---@param value? string|any
---@return types.Builtin|any "*types.Builtin"
function Builtin.NewFromJson(value) end

---create Go "types.Builtin"
---@param value? userdata|any
---@return types.Builtin|any "*types.Builtin"
function Builtin.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Builtin.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Builtin:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function Builtin:Id() end


---Name
---func() string
---@return string|any r1 "string"
function Builtin:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Builtin:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Builtin:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Builtin:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Builtin:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Builtin:Type() end

-- A Chan represents a channel type.
---@class types.Chan
local Chan = {}
types.Chan = Chan

---check Type "*types.Chan"
---@param value? any
---@return boolean
function Chan.Check(value) end

---create Go "types.Chan"
---@param value? any
---@return types.Chan|any "*types.Chan"
function Chan.New(value) end

---create Go "types.Chan"
---@param value? table|any
---@return types.Chan|any "*types.Chan"
function Chan.NewFromTable(value) end

---create Go "types.Chan"
---@param value? string|any
---@return types.Chan|any "*types.Chan"
function Chan.NewFromJson(value) end

---create Go "types.Chan"
---@param value? userdata|any
---@return types.Chan|any "*types.Chan"
function Chan.NewFromUserData(value) end


---Dir
---func() types.ChanDir
-- Dir returns the direction of channel c.
---@return number|any r1 "types.ChanDir"
function Chan:Dir() end


---Elem
---func() types.Type
-- Elem returns the element type of channel c.
---@return types.Type|any r1 "types.Type"
function Chan:Elem() end


---String
---func() string
---@return string|any r1 "string"
function Chan:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Chan:Underlying() end

-- A ChanDir value indicates a channel direction.
---@class types.ChanDir
local ChanDir = {}
types.ChanDir = ChanDir

---check Type "*types.ChanDir"
---@param value? any
---@return boolean
function ChanDir.Check(value) end

---create Go "types.ChanDir"
---@param value? any
---@return types.ChanDir|any "*types.ChanDir"
function ChanDir.New(value) end

---create Go "types.ChanDir"
---@param value? table|any
---@return types.ChanDir|any "*types.ChanDir"
function ChanDir.NewFromTable(value) end

---create Go "types.ChanDir"
---@param value? string|any
---@return types.ChanDir|any "*types.ChanDir"
function ChanDir.NewFromJson(value) end

---create Go "types.ChanDir"
---@param value? userdata|any
---@return types.ChanDir|any "*types.ChanDir"
function ChanDir.NewFromUserData(value) end

-- A Checker maintains the state of the type checker.
-- It must be created with [NewChecker].
---@class types.Checker
local Checker = {}
types.Checker = Checker

---check Type "*types.Checker"
---@param value? any
---@return boolean
function Checker.Check(value) end

---create Go "types.Checker"
---@param value? any
---@return types.Checker|any "*types.Checker"
function Checker.New(value) end

---create Go "types.Checker"
---@param value? table|any
---@return types.Checker|any "*types.Checker"
function Checker.NewFromTable(value) end

---create Go "types.Checker"
---@param value? string|any
---@return types.Checker|any "*types.Checker"
function Checker.NewFromJson(value) end

---create Go "types.Checker"
---@param value? userdata|any
---@return types.Checker|any "*types.Checker"
function Checker.NewFromUserData(value) end

---Info
---*types.Info
---@type types.Info|any
Checker.Info = nil

---environment
---types.environment
-- environment within which the current object is type-checked (valid only
-- for the duration of type-checking a specific object)
---@type types.environment|any
Checker.environment = nil


---Files
---func([]*ast.File) error
-- Files checks the provided files as part of the checker's package.
---@param files ast.File[]|any "[]*ast.File"
---@return string|nil|any err "error"
function Checker:Files(files) end

-- A Config specifies the configuration for type checking.
-- The zero value for Config is a ready-to-use default configuration.
---@class types.Config
local Config = {}
types.Config = Config

---check Type "*types.Config"
---@param value? any
---@return boolean
function Config.Check(value) end

---create Go "types.Config"
---@param value? any
---@return types.Config|any "*types.Config"
function Config.New(value) end

---create Go "types.Config"
---@param value? table|any
---@return types.Config|any "*types.Config"
function Config.NewFromTable(value) end

---create Go "types.Config"
---@param value? string|any
---@return types.Config|any "*types.Config"
function Config.NewFromJson(value) end

---create Go "types.Config"
---@param value? userdata|any
---@return types.Config|any "*types.Config"
function Config.NewFromUserData(value) end

---Context
---*types.Context
-- Context is the context used for resolving global identifiers. If nil, the
-- type checker will initialize this field with a newly created context.
---@type types.Context|any
Config.Context = nil

---DisableUnusedImportCheck
---bool
-- If DisableUnusedImportCheck is set, packages are not checked
-- for unused imports.
---@type boolean|any
Config.DisableUnusedImportCheck = nil

---Error
---func(error)
-- If Error != nil, it is called with each error found
-- during type checking; err has dynamic type Error.
-- Secondary errors (for instance, to enumerate all types
-- involved in an invalid recursive type declaration) have
-- error strings that start with a '\t' character.
-- If Error == nil, type-checking stops with the first
-- error found.
---@type function|any
Config.Error = nil

---FakeImportC
---bool
-- If FakeImportC is set, `import "C"` (for packages requiring Cgo)
-- declares an empty "C" package and errors are omitted for qualified
-- identifiers referring to package C (which won't find an object).
-- This feature is intended for the standard library cmd/api tool.
-- 
-- Caution: Effects may be unpredictable due to follow-on errors.
--          Do not use casually!
---@type boolean|any
Config.FakeImportC = nil

---GoVersion
---string
-- GoVersion describes the accepted Go language version. The string must
-- start with a prefix of the form "go%d.%d" (e.g. "go1.20", "go1.21rc1", or
-- "go1.21.0") or it must be empty; an empty string disables Go language
-- version checks. If the format is invalid, invoking the type checker will
-- result in an error.
---@type string|any
Config.GoVersion = nil

---IgnoreFuncBodies
---bool
-- If IgnoreFuncBodies is set, function bodies are not
-- type-checked.
---@type boolean|any
Config.IgnoreFuncBodies = nil

---Importer
---types.Importer
-- An importer is used to import packages referred to from
-- import declarations.
-- If the installed importer implements ImporterFrom, the type
-- checker calls ImportFrom instead of Import.
-- The type checker reports an error if an importer is needed
-- but none was installed.
---@type types.Importer|any
Config.Importer = nil

---Sizes
---types.Sizes
-- If Sizes != nil, it provides the sizing functions for package unsafe.
-- Otherwise SizesFor("gc", "amd64") is used instead.
---@type types.Sizes|any
Config.Sizes = nil


---Check
---func(string, *token.FileSet, []*ast.File, *types.Info) (*types.Package, error)
-- Check type-checks a package and returns the resulting package object and
-- the first error if any. Additionally, if info != nil, Check populates each
-- of the non-nil maps in the [Info] struct.
-- 
-- The package is marked as complete if no errors occurred, otherwise it is
-- incomplete. See [Config.Error] for controlling behavior in the presence of
-- errors.
-- 
-- The package is specified by a list of *ast.Files and corresponding
-- file set, and the package path the package is identified with.
-- The clean path must not be empty or dot (".").
---@param path string|any "string"
---@param fset token.FileSet|any "*token.FileSet"
---@param files ast.File[]|any "[]*ast.File"
---@param info types.Info|any "*types.Info"
---@return types.Package|any r1 "*types.Package"
---@return string|nil|any r2 "error"
function Config:Check(path, fset, files, info) end

-- A Const represents a declared constant.
---@class types.Const
local Const = {}
types.Const = Const

---check Type "*types.Const"
---@param value? any
---@return boolean
function Const.Check(value) end

---create Go "types.Const"
---@param value? any
---@return types.Const|any "*types.Const"
function Const.New(value) end

---create Go "types.Const"
---@param value? table|any
---@return types.Const|any "*types.Const"
function Const.NewFromTable(value) end

---create Go "types.Const"
---@param value? string|any
---@return types.Const|any "*types.Const"
function Const.NewFromJson(value) end

---create Go "types.Const"
---@param value? userdata|any
---@return types.Const|any "*types.Const"
function Const.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Const.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Const:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function Const:Id() end


---Name
---func() string
---@return string|any r1 "string"
function Const:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Const:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Const:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Const:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Const:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Const:Type() end


---Val
---func() constant.Value
-- Val returns the constant's value.
---@return constant.Value|any r1 "constant.Value"
function Const:Val() end

-- A Context is an opaque type checking context. It may be used to share
-- identical type instances across type-checked packages or calls to
-- Instantiate. Contexts are safe for concurrent use.
-- 
-- The use of a shared context does not guarantee that identical instances are
-- deduplicated in all cases.
---@class types.Context
local Context = {}
types.Context = Context

---check Type "*types.Context"
---@param value? any
---@return boolean
function Context.Check(value) end

---create Go "types.Context"
---@param value? any
---@return types.Context|any "*types.Context"
function Context.New(value) end

---create Go "types.Context"
---@param value? table|any
---@return types.Context|any "*types.Context"
function Context.NewFromTable(value) end

---create Go "types.Context"
---@param value? string|any
---@return types.Context|any "*types.Context"
function Context.NewFromJson(value) end

---create Go "types.Context"
---@param value? userdata|any
---@return types.Context|any "*types.Context"
function Context.NewFromUserData(value) end

-- An Error describes a type-checking error; it implements the error interface.
-- A "soft" error is an error that still permits a valid interpretation of a
-- package (such as "unused variable"); "hard" errors may lead to unpredictable
-- behavior if ignored.
---@class types.Error
local Error = {}
types.Error = Error

---check Type "*types.Error"
---@param value? any
---@return boolean
function Error.Check(value) end

---create Go "types.Error"
---@param value? any
---@return types.Error|any "*types.Error"
function Error.New(value) end

---create Go "types.Error"
---@param value? table|any
---@return types.Error|any "*types.Error"
function Error.NewFromTable(value) end

---create Go "types.Error"
---@param value? string|any
---@return types.Error|any "*types.Error"
function Error.NewFromJson(value) end

---create Go "types.Error"
---@param value? userdata|any
---@return types.Error|any "*types.Error"
function Error.NewFromUserData(value) end

---Fset
---*token.FileSet
-- file set for interpretation of Pos
---@type token.FileSet|any
Error.Fset = nil

---Msg
---string
-- error message
---@type string|any
Error.Msg = nil

---Pos
---token.Pos
-- error position
---@type number|any
Error.Pos = nil

---Soft
---bool
-- if set, error is "soft"
---@type boolean|any
Error.Soft = nil


---Error
---func() string
-- Error returns an error string formatted as follows:
-- filename:line:column: message
---@return string|any r1 "string"
function Error:Error() end

-- A Func represents a declared function, concrete method, or abstract
-- (interface) method. Its Type() is always a *Signature.
-- An abstract method may belong to many interfaces due to embedding.
---@class types.Func
local Func = {}
types.Func = Func

---check Type "*types.Func"
---@param value? any
---@return boolean
function Func.Check(value) end

---create Go "types.Func"
---@param value? any
---@return types.Func|any "*types.Func"
function Func.New(value) end

---create Go "types.Func"
---@param value? table|any
---@return types.Func|any "*types.Func"
function Func.NewFromTable(value) end

---create Go "types.Func"
---@param value? string|any
---@return types.Func|any "*types.Func"
function Func.NewFromJson(value) end

---create Go "types.Func"
---@param value? userdata|any
---@return types.Func|any "*types.Func"
function Func.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Func.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Func:Exported() end


---FullName
---func() string
-- FullName returns the package- or receiver-type-qualified name of
-- function or method obj.
---@return string|any r1 "string"
function Func:FullName() end


---Id
---func() string
---@return string|any r1 "string"
function Func:Id() end


---Name
---func() string
---@return string|any r1 "string"
function Func:Name() end


---Origin
---func() *types.Func
-- Origin returns the canonical Func for its receiver, i.e. the Func object
-- recorded in Info.Defs.
-- 
-- For synthetic functions created during instantiation (such as methods on an
-- instantiated Named type or interface methods that depend on type arguments),
-- this will be the corresponding Func on the generic (uninstantiated) type.
-- For all other Funcs Origin returns the receiver.
---@return types.Func|any r1 "*types.Func"
function Func:Origin() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Func:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Func:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Func:Pos() end


---Scope
---func() *types.Scope
-- Scope returns the scope of the function's body block.
-- The result is nil for imported or instantiated functions and methods
-- (but there is also no mechanism to get to an instantiated function).
---@return types.Scope|any r1 "*types.Scope"
function Func:Scope() end


---Signature
---func() *types.Signature
-- Signature returns the signature (type) of the function or method.
---@return types.Signature|any r1 "*types.Signature"
function Func:Signature() end


---String
---func() string
---@return string|any r1 "string"
function Func:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Func:Type() end

-- ImportMode is reserved for future use.
---@class types.ImportMode
local ImportMode = {}
types.ImportMode = ImportMode

---check Type "*types.ImportMode"
---@param value? any
---@return boolean
function ImportMode.Check(value) end

---create Go "types.ImportMode"
---@param value? any
---@return types.ImportMode|any "*types.ImportMode"
function ImportMode.New(value) end

---create Go "types.ImportMode"
---@param value? table|any
---@return types.ImportMode|any "*types.ImportMode"
function ImportMode.NewFromTable(value) end

---create Go "types.ImportMode"
---@param value? string|any
---@return types.ImportMode|any "*types.ImportMode"
function ImportMode.NewFromJson(value) end

---create Go "types.ImportMode"
---@param value? userdata|any
---@return types.ImportMode|any "*types.ImportMode"
function ImportMode.NewFromUserData(value) end

-- An Importer resolves import paths to Packages.
-- 
-- CAUTION: This interface does not support the import of locally
-- vendored packages. See https:--golang.org/s/go15vendor.
-- If possible, external implementations should implement [ImporterFrom].
---@class types.Importer
local Importer = {}
types.Importer = Importer

---check Type "types.Importer"
---@param value? any
---@return boolean
function Importer.Check(value) end

---create Go "types.Importer"
---@param value? any
---@return types.Importer|any "types.Importer"
function Importer.New(value) end

---create Go "types.Importer"
---@param value? table|any
---@return types.Importer|any "types.Importer"
function Importer.NewFromTable(value) end

---create Go "types.Importer"
---@param value? string|any
---@return types.Importer|any "types.Importer"
function Importer.NewFromJson(value) end

---create Go "types.Importer"
---@param value? userdata|any
---@return types.Importer|any "types.Importer"
function Importer.NewFromUserData(value) end


---Import
---func(string) (*types.Package, error)
-- Import returns the imported package for the given import path.
-- The semantics is like for ImporterFrom.ImportFrom except that
-- dir and mode are ignored (since they are not present).
---@param path string|any "string"
---@return types.Package|any r1 "*types.Package"
---@return string|nil|any r2 "error"
function Importer:Import(path) end

-- An ImporterFrom resolves import paths to packages; it
-- supports vendoring per https:--golang.org/s/go15vendor.
-- Use go/importer to obtain an ImporterFrom implementation.
---@class types.ImporterFrom
local ImporterFrom = {}
types.ImporterFrom = ImporterFrom

---check Type "types.ImporterFrom"
---@param value? any
---@return boolean
function ImporterFrom.Check(value) end

---create Go "types.ImporterFrom"
---@param value? any
---@return types.ImporterFrom|any "types.ImporterFrom"
function ImporterFrom.New(value) end

---create Go "types.ImporterFrom"
---@param value? table|any
---@return types.ImporterFrom|any "types.ImporterFrom"
function ImporterFrom.NewFromTable(value) end

---create Go "types.ImporterFrom"
---@param value? string|any
---@return types.ImporterFrom|any "types.ImporterFrom"
function ImporterFrom.NewFromJson(value) end

---create Go "types.ImporterFrom"
---@param value? userdata|any
---@return types.ImporterFrom|any "types.ImporterFrom"
function ImporterFrom.NewFromUserData(value) end


---Import
---func(string) (*types.Package, error)
-- Importer is present for backward-compatibility. Calling
-- Import(path) is the same as calling ImportFrom(path, "", 0);
-- i.e., locally vendored packages may not be found.
-- The types package does not call Import if an ImporterFrom
-- is present.
---@param path string|any "string"
---@return types.Package|any r1 "*types.Package"
---@return string|nil|any r2 "error"
function ImporterFrom:Import(path) end


---ImportFrom
---func(string, string, types.ImportMode) (*types.Package, error)
-- ImportFrom returns the imported package for the given import
-- path when imported by a package file located in dir.
-- If the import failed, besides returning an error, ImportFrom
-- is encouraged to cache and return a package anyway, if one
-- was created. This will reduce package inconsistencies and
-- follow-on type checker errors due to the missing package.
-- The mode value must be 0; it is reserved for future use.
-- Two calls to ImportFrom with the same path and dir must
-- return the same package.
---@param path string|any "string"
---@param dir string|any "string"
---@param mode number|any "types.ImportMode"
---@return types.Package|any r1 "*types.Package"
---@return string|nil|any r2 "error"
function ImporterFrom:ImportFrom(path, dir, mode) end

-- Info holds result type information for a type-checked package.
-- Only the information for which a map is provided is collected.
-- If the package has type errors, the collected information may
-- be incomplete.
---@class types.Info
local Info = {}
types.Info = Info

---check Type "*types.Info"
---@param value? any
---@return boolean
function Info.Check(value) end

---create Go "types.Info"
---@param value? any
---@return types.Info|any "*types.Info"
function Info.New(value) end

---create Go "types.Info"
---@param value? table|any
---@return types.Info|any "*types.Info"
function Info.NewFromTable(value) end

---create Go "types.Info"
---@param value? string|any
---@return types.Info|any "*types.Info"
function Info.NewFromJson(value) end

---create Go "types.Info"
---@param value? userdata|any
---@return types.Info|any "*types.Info"
function Info.NewFromUserData(value) end

---Defs
---map[*ast.Ident]types.Object
-- Defs maps identifiers to the objects they define (including
-- package names, dots "." of dot-imports, and blank "_" identifiers).
-- For identifiers that do not denote objects (e.g., the package name
-- in package clauses, or symbolic variables t in t := x.(type) of
-- type switch headers), the corresponding objects are nil.
-- 
-- For an embedded field, Defs returns the field *Var it defines.
-- 
-- Invariant: Defs[id] == nil || Defs[id].Pos() == id.Pos()
---@type table|any
Info.Defs = nil

---FileVersions
---map[*ast.File]string
-- FileVersions maps a file to its Go version string.
-- If the file doesn't specify a version, the reported
-- string is Config.GoVersion.
-- Version strings begin with “go”, like “go1.21”, and
-- are suitable for use with the [go/version] package.
---@type table|any
Info.FileVersions = nil

---Implicits
---map[ast.Node]types.Object
-- Implicits maps nodes to their implicitly declared objects, if any.
-- The following node and object types may appear:
-- 
--     node               declared object
-- 
--     *ast.ImportSpec    *PkgName for imports without renames
--     *ast.CaseClause    type-specific *Var for each type switch case clause (incl. default)
--     *ast.Field         anonymous parameter *Var (incl. unnamed results)
---@type table|any
Info.Implicits = nil

---InitOrder
---[]*types.Initializer
-- InitOrder is the list of package-level initializers in the order in which
-- they must be executed. Initializers referring to variables related by an
-- initialization dependency appear in topological order, the others appear
-- in source order. Variables without an initialization expression do not
-- appear in this list.
---@type types.Initializer[]|any
Info.InitOrder = nil

---Instances
---map[*ast.Ident]types.Instance
-- Instances maps identifiers denoting generic types or functions to their
-- type arguments and instantiated type.
-- 
-- For example, Instances will map the identifier for 'T' in the type
-- instantiation T[int, string] to the type arguments [int, string] and
-- resulting instantiated *Named type. Given a generic function
-- func F[A any](A), Instances will map the identifier for 'F' in the call
-- expression F(int(1)) to the inferred type arguments [int], and resulting
-- instantiated *Signature.
-- 
-- Invariant: Instantiating Uses[id].Type() with Instances[id].TypeArgs
-- results in an equivalent of Instances[id].Type.
---@type table|any
Info.Instances = nil

---Scopes
---map[ast.Node]*types.Scope
-- Scopes maps ast.Nodes to the scopes they define. Package scopes are not
-- associated with a specific node but with all files belonging to a package.
-- Thus, the package scope can be found in the type-checked Package object.
-- Scopes nest, with the Universe scope being the outermost scope, enclosing
-- the package scope, which contains (one or more) files scopes, which enclose
-- function scopes which in turn enclose statement and function literal scopes.
-- Note that even though package-level functions are declared in the package
-- scope, the function scopes are embedded in the file scope of the file
-- containing the function declaration.
-- 
-- The Scope of a function contains the declarations of any
-- type parameters, parameters, and named results, plus any
-- local declarations in the body block.
-- It is coextensive with the complete extent of the
-- function's syntax ([*ast.FuncDecl] or [*ast.FuncLit]).
-- The Scopes mapping does not contain an entry for the
-- function body ([*ast.BlockStmt]); the function's scope is
-- associated with the [*ast.FuncType].
-- 
-- The following node types may appear in Scopes:
-- 
--     *ast.File
--     *ast.FuncType
--     *ast.TypeSpec
--     *ast.BlockStmt
--     *ast.IfStmt
--     *ast.SwitchStmt
--     *ast.TypeSwitchStmt
--     *ast.CaseClause
--     *ast.CommClause
--     *ast.ForStmt
--     *ast.RangeStmt
---@type table|any
Info.Scopes = nil

---Selections
---map[*ast.SelectorExpr]*types.Selection
-- Selections maps selector expressions (excluding qualified identifiers)
-- to their corresponding selections.
---@type table|any
Info.Selections = nil

---Types
---map[ast.Expr]types.TypeAndValue
-- Types maps expressions to their types, and for constant
-- expressions, also their values. Invalid expressions are
-- omitted.
-- 
-- For (possibly parenthesized) identifiers denoting built-in
-- functions, the recorded signatures are call-site specific:
-- if the call result is not a constant, the recorded type is
-- an argument-specific signature. Otherwise, the recorded type
-- is invalid.
-- 
-- The Types map does not record the type of every identifier,
-- only those that appear where an arbitrary expression is
-- permitted. For instance:
-- - an identifier f in a selector expression x.f is found
--   only in the Selections map;
-- - an identifier z in a variable declaration 'var z int'
--   is found only in the Defs map;
-- - an identifier p denoting a package in a qualified
--   identifier p.X is found only in the Uses map.
-- 
-- Similarly, no type is recorded for the (synthetic) FuncType
-- node in a FuncDecl.Type field, since there is no corresponding
-- syntactic function type expression in the source in this case
-- Instead, the function type is found in the Defs.map entry for
-- the corresponding function declaration.
---@type table|any
Info.Types = nil

---Uses
---map[*ast.Ident]types.Object
-- Uses maps identifiers to the objects they denote.
-- 
-- For an embedded field, Uses returns the *TypeName it denotes.
-- 
-- Invariant: Uses[id].Pos() != id.Pos()
---@type table|any
Info.Uses = nil


---ObjectOf
---func(*ast.Ident) types.Object
-- ObjectOf returns the object denoted by the specified id,
-- or nil if not found.
-- 
-- If id is an embedded struct field, [Info.ObjectOf] returns the field (*[Var])
-- it defines, not the type (*[TypeName]) it uses.
-- 
-- Precondition: the Uses and Defs maps are populated.
---@param id ast.Ident|any "*ast.Ident"
---@return types.Object|any r1 "types.Object"
function Info:ObjectOf(id) end


---PkgNameOf
---func(*ast.ImportSpec) *types.PkgName
-- PkgNameOf returns the local package name defined by the import,
-- or nil if not found.
-- 
-- For dot-imports, the package name is ".".
-- 
-- Precondition: the Defs and Implicts maps are populated.
---@param imp ast.ImportSpec|any "*ast.ImportSpec"
---@return types.PkgName|any r1 "*types.PkgName"
function Info:PkgNameOf(imp) end


---TypeOf
---func(ast.Expr) types.Type
-- TypeOf returns the type of expression e, or nil if not found.
-- Precondition: the Types, Uses and Defs maps are populated.
---@param e ast.Expr|any "ast.Expr"
---@return types.Type|any r1 "types.Type"
function Info:TypeOf(e) end

-- An Initializer describes a package-level variable, or a list of variables in case
-- of a multi-valued initialization expression, and the corresponding initialization
-- expression.
---@class types.Initializer
local Initializer = {}
types.Initializer = Initializer

---check Type "*types.Initializer"
---@param value? any
---@return boolean
function Initializer.Check(value) end

---create Go "types.Initializer"
---@param value? any
---@return types.Initializer|any "*types.Initializer"
function Initializer.New(value) end

---create Go "types.Initializer"
---@param value? table|any
---@return types.Initializer|any "*types.Initializer"
function Initializer.NewFromTable(value) end

---create Go "types.Initializer"
---@param value? string|any
---@return types.Initializer|any "*types.Initializer"
function Initializer.NewFromJson(value) end

---create Go "types.Initializer"
---@param value? userdata|any
---@return types.Initializer|any "*types.Initializer"
function Initializer.NewFromUserData(value) end

---Lhs
---[]*types.Var
-- var Lhs = Rhs
---@type types.Var[]|any
Initializer.Lhs = nil

---Rhs
---ast.Expr
---@type ast.Expr|any
Initializer.Rhs = nil


---String
---func() string
---@return string|any r1 "string"
function Initializer:String() end

-- Instance reports the type arguments and instantiated type for type and
-- function instantiations. For type instantiations, [Type] will be of dynamic
-- type *[Named]. For function instantiations, [Type] will be of dynamic type
-- *Signature.
---@class types.Instance
local Instance = {}
types.Instance = Instance

---check Type "*types.Instance"
---@param value? any
---@return boolean
function Instance.Check(value) end

---create Go "types.Instance"
---@param value? any
---@return types.Instance|any "*types.Instance"
function Instance.New(value) end

---create Go "types.Instance"
---@param value? table|any
---@return types.Instance|any "*types.Instance"
function Instance.NewFromTable(value) end

---create Go "types.Instance"
---@param value? string|any
---@return types.Instance|any "*types.Instance"
function Instance.NewFromJson(value) end

---create Go "types.Instance"
---@param value? userdata|any
---@return types.Instance|any "*types.Instance"
function Instance.NewFromUserData(value) end

---Type
---types.Type
---@type types.Type|any
Instance.Type = nil

---TypeArgs
---*types.TypeList
---@type types.TypeList|any
Instance.TypeArgs = nil

-- An Interface represents an interface type.
---@class types.Interface
local Interface = {}
types.Interface = Interface

---check Type "*types.Interface"
---@param value? any
---@return boolean
function Interface.Check(value) end

---create Go "types.Interface"
---@param value? any
---@return types.Interface|any "*types.Interface"
function Interface.New(value) end

---create Go "types.Interface"
---@param value? table|any
---@return types.Interface|any "*types.Interface"
function Interface.NewFromTable(value) end

---create Go "types.Interface"
---@param value? string|any
---@return types.Interface|any "*types.Interface"
function Interface.NewFromJson(value) end

---create Go "types.Interface"
---@param value? userdata|any
---@return types.Interface|any "*types.Interface"
function Interface.NewFromUserData(value) end


---Complete
---func() *types.Interface
-- Complete computes the interface's type set. It must be called by users of
-- [NewInterfaceType] and [NewInterface] after the interface's embedded types are
-- fully defined and before using the interface type in any way other than to
-- form other types. The interface must not contain duplicate methods or a
-- panic occurs. Complete returns the receiver.
-- 
-- Interface types that have been completed are safe for concurrent use.
---@return types.Interface|any r1 "*types.Interface"
function Interface:Complete() end


---Embedded
---func(int) *types.Named
-- Embedded returns the i'th embedded defined (*[Named]) type of interface t for 0 <= i < t.NumEmbeddeds().
-- The result is nil if the i'th embedded type is not a defined type.
-- 
-- Deprecated: Use [Interface.EmbeddedType] which is not restricted to defined (*[Named]) types.
---@param i number|any "int"
---@return types.Named|any r1 "*types.Named"
function Interface:Embedded(i) end


---EmbeddedType
---func(int) types.Type
-- EmbeddedType returns the i'th embedded type of interface t for 0 <= i < t.NumEmbeddeds().
---@param i number|any "int"
---@return types.Type|any r1 "types.Type"
function Interface:EmbeddedType(i) end


---EmbeddedTypes
---func() iter.Seq
-- EmbeddedTypes returns a go1.23 iterator over the types embedded within an interface.
-- 
-- Example: for e := range t.EmbeddedTypes() { ... }
---@return iter.Seq[types.Type]|any r1 "iter.Seq"
function Interface:EmbeddedTypes() end


---Empty
---func() bool
-- Empty reports whether t is the empty interface.
---@return boolean|any r1 "bool"
function Interface:Empty() end


---ExplicitMethod
---func(int) *types.Func
-- ExplicitMethod returns the i'th explicitly declared method of interface t for 0 <= i < t.NumExplicitMethods().
-- The methods are ordered by their unique [Id].
---@param i number|any "int"
---@return types.Func|any r1 "*types.Func"
function Interface:ExplicitMethod(i) end


---ExplicitMethods
---func() iter.Seq
-- ExplicitMethods returns a go1.23 iterator over the explicit methods of
-- an interface, ordered by Id.
-- 
-- Example: for m := range t.ExplicitMethods() { ... }
---@return iter.Seq[*types.Func]|any r1 "iter.Seq"
function Interface:ExplicitMethods() end


---IsComparable
---func() bool
-- IsComparable reports whether each type in interface t's type set is comparable.
---@return boolean|any r1 "bool"
function Interface:IsComparable() end


---IsImplicit
---func() bool
-- IsImplicit reports whether the interface t is a wrapper for a type set literal.
---@return boolean|any r1 "bool"
function Interface:IsImplicit() end


---IsMethodSet
---func() bool
-- IsMethodSet reports whether the interface t is fully described by its method
-- set.
---@return boolean|any r1 "bool"
function Interface:IsMethodSet() end


---MarkImplicit
---func()
-- MarkImplicit marks the interface t as implicit, meaning this interface
-- corresponds to a constraint literal such as ~T or A|B without explicit
-- interface embedding. MarkImplicit should be called before any concurrent use
-- of implicit interfaces.
function Interface:MarkImplicit() end


---Method
---func(int) *types.Func
-- Method returns the i'th method of interface t for 0 <= i < t.NumMethods().
-- The methods are ordered by their unique Id.
---@param i number|any "int"
---@return types.Func|any r1 "*types.Func"
function Interface:Method(i) end


---Methods
---func() iter.Seq
-- Methods returns a go1.23 iterator over all the methods of an
-- interface, ordered by Id.
-- 
-- Example: for m := range t.Methods() { ... }
---@return iter.Seq[*types.Func]|any r1 "iter.Seq"
function Interface:Methods() end


---NumEmbeddeds
---func() int
-- NumEmbeddeds returns the number of embedded types in interface t.
---@return number|any r1 "int"
function Interface:NumEmbeddeds() end


---NumExplicitMethods
---func() int
-- NumExplicitMethods returns the number of explicitly declared methods of interface t.
---@return number|any r1 "int"
function Interface:NumExplicitMethods() end


---NumMethods
---func() int
-- NumMethods returns the total number of methods of interface t.
---@return number|any r1 "int"
function Interface:NumMethods() end


---String
---func() string
---@return string|any r1 "string"
function Interface:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Interface:Underlying() end

-- A Label represents a declared label.
-- Labels don't have a type.
---@class types.Label
local Label = {}
types.Label = Label

---check Type "*types.Label"
---@param value? any
---@return boolean
function Label.Check(value) end

---create Go "types.Label"
---@param value? any
---@return types.Label|any "*types.Label"
function Label.New(value) end

---create Go "types.Label"
---@param value? table|any
---@return types.Label|any "*types.Label"
function Label.NewFromTable(value) end

---create Go "types.Label"
---@param value? string|any
---@return types.Label|any "*types.Label"
function Label.NewFromJson(value) end

---create Go "types.Label"
---@param value? userdata|any
---@return types.Label|any "*types.Label"
function Label.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Label.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Label:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function Label:Id() end


---Name
---func() string
---@return string|any r1 "string"
function Label:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Label:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Label:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Label:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Label:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Label:Type() end

-- A Map represents a map type.
---@class types.Map
local Map = {}
types.Map = Map

---check Type "*types.Map"
---@param value? any
---@return boolean
function Map.Check(value) end

---create Go "types.Map"
---@param value? any
---@return types.Map|any "*types.Map"
function Map.New(value) end

---create Go "types.Map"
---@param value? table|any
---@return types.Map|any "*types.Map"
function Map.NewFromTable(value) end

---create Go "types.Map"
---@param value? string|any
---@return types.Map|any "*types.Map"
function Map.NewFromJson(value) end

---create Go "types.Map"
---@param value? userdata|any
---@return types.Map|any "*types.Map"
function Map.NewFromUserData(value) end


---Elem
---func() types.Type
-- Elem returns the element type of map m.
---@return types.Type|any r1 "types.Type"
function Map:Elem() end


---Key
---func() types.Type
-- Key returns the key type of map m.
---@return types.Type|any r1 "types.Type"
function Map:Key() end


---String
---func() string
---@return string|any r1 "string"
function Map:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Map:Underlying() end

-- A MethodSet is an ordered set of concrete or abstract (interface) methods;
-- a method is a [MethodVal] selection, and they are ordered by ascending m.Obj().Id().
-- The zero value for a MethodSet is a ready-to-use empty method set.
---@class types.MethodSet
local MethodSet = {}
types.MethodSet = MethodSet

---check Type "*types.MethodSet"
---@param value? any
---@return boolean
function MethodSet.Check(value) end

---create Go "types.MethodSet"
---@param value? any
---@return types.MethodSet|any "*types.MethodSet"
function MethodSet.New(value) end

---create Go "types.MethodSet"
---@param value? table|any
---@return types.MethodSet|any "*types.MethodSet"
function MethodSet.NewFromTable(value) end

---create Go "types.MethodSet"
---@param value? string|any
---@return types.MethodSet|any "*types.MethodSet"
function MethodSet.NewFromJson(value) end

---create Go "types.MethodSet"
---@param value? userdata|any
---@return types.MethodSet|any "*types.MethodSet"
function MethodSet.NewFromUserData(value) end


---At
---func(int) *types.Selection
-- At returns the i'th method in s for 0 <= i < s.Len().
---@param i number|any "int"
---@return types.Selection|any r1 "*types.Selection"
function MethodSet:At(i) end


---Len
---func() int
-- Len returns the number of methods in s.
---@return number|any r1 "int"
function MethodSet:Len() end


---Lookup
---func(*types.Package, string) *types.Selection
-- Lookup returns the method with matching package and name, or nil if not found.
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@return types.Selection|any r1 "*types.Selection"
function MethodSet:Lookup(pkg, name) end


---Methods
---func() iter.Seq
-- Methods returns a go1.23 iterator over the methods of a method set.
-- 
-- Example: for method := range s.Methods() { ... }
---@return iter.Seq[*types.Selection]|any r1 "iter.Seq"
function MethodSet:Methods() end


---String
---func() string
---@return string|any r1 "string"
function MethodSet:String() end

-- A Named represents a named (defined) type.
-- 
-- A declaration such as:
-- 
-- 	type S struct { ... }
-- 
-- creates a defined type whose underlying type is a struct,
-- and binds this type to the object S, a [TypeName].
-- Use [Named.Underlying] to access the underlying type.
-- Use [Named.Obj] to obtain the object S.
-- 
-- Before type aliases (Go 1.9), the spec called defined types "named types".
---@class types.Named
local Named = {}
types.Named = Named

---check Type "*types.Named"
---@param value? any
---@return boolean
function Named.Check(value) end

---create Go "types.Named"
---@param value? any
---@return types.Named|any "*types.Named"
function Named.New(value) end

---create Go "types.Named"
---@param value? table|any
---@return types.Named|any "*types.Named"
function Named.NewFromTable(value) end

---create Go "types.Named"
---@param value? string|any
---@return types.Named|any "*types.Named"
function Named.NewFromJson(value) end

---create Go "types.Named"
---@param value? userdata|any
---@return types.Named|any "*types.Named"
function Named.NewFromUserData(value) end


---AddMethod
---func(*types.Func)
-- AddMethod adds method m unless it is already in the method list.
-- The method must be in the same package as t, and t must not have
-- type arguments.
---@param m types.Func|any "*types.Func"
function Named:AddMethod(m) end


---Method
---func(int) *types.Func
-- Method returns the i'th method of named type t for 0 <= i < t.NumMethods().
-- 
-- For an ordinary or instantiated type t, the receiver base type of this
-- method is the named type t. For an uninstantiated generic type t, each
-- method receiver is instantiated with its receiver type parameters.
-- 
-- Methods are numbered deterministically: given the same list of source files
-- presented to the type checker, or the same sequence of NewMethod and AddMethod
-- calls, the mapping from method index to corresponding method remains the same.
-- But the specific ordering is not specified and must not be relied on as it may
-- change in the future.
---@param i number|any "int"
---@return types.Func|any r1 "*types.Func"
function Named:Method(i) end


---Methods
---func() iter.Seq
-- Methods returns a go1.23 iterator over the declared methods of a named type.
-- 
-- Example: for m := range t.Methods() { ... }
---@return iter.Seq[*types.Func]|any r1 "iter.Seq"
function Named:Methods() end


---NumMethods
---func() int
-- NumMethods returns the number of explicit methods defined for t.
---@return number|any r1 "int"
function Named:NumMethods() end


---Obj
---func() *types.TypeName
-- Obj returns the type name for the declaration defining the named type t. For
-- instantiated types, this is same as the type name of the origin type.
---@return types.TypeName|any r1 "*types.TypeName"
function Named:Obj() end


---Origin
---func() *types.Named
-- Origin returns the generic type from which the named type t is
-- instantiated. If t is not an instantiated type, the result is t.
---@return types.Named|any r1 "*types.Named"
function Named:Origin() end


---SetTypeParams
---func([]*types.TypeParam)
-- SetTypeParams sets the type parameters of the named type t.
-- t must not have type arguments.
---@param tparams types.TypeParam[]|any "[]*types.TypeParam"
function Named:SetTypeParams(tparams) end


---SetUnderlying
---func(types.Type)
-- SetUnderlying sets the underlying type and marks t as complete.
-- t must not have type arguments.
---@param underlying types.Type|any "types.Type"
function Named:SetUnderlying(underlying) end


---String
---func() string
---@return string|any r1 "string"
function Named:String() end


---TypeArgs
---func() *types.TypeList
-- TypeArgs returns the type arguments used to instantiate the named type t.
---@return types.TypeList|any r1 "*types.TypeList"
function Named:TypeArgs() end


---TypeParams
---func() *types.TypeParamList
-- TypeParams returns the type parameters of the named type t, or nil.
-- The result is non-nil for an (originally) generic type even if it is instantiated.
---@return types.TypeParamList|any r1 "*types.TypeParamList"
function Named:TypeParams() end


---Underlying
---func() types.Type
-- Underlying returns the [underlying type] of the named type t, resolving all
-- forwarding declarations. Underlying types are never Named, TypeParam, or
-- Alias types.
-- 
-- [underlying type]: https:--go.dev/ref/spec#Underlying_types.
---@return types.Type|any r1 "types.Type"
function Named:Underlying() end

-- Nil represents the predeclared value nil.
---@class types.Nil
local Nil = {}
types.Nil = Nil

---check Type "*types.Nil"
---@param value? any
---@return boolean
function Nil.Check(value) end

---create Go "types.Nil"
---@param value? any
---@return types.Nil|any "*types.Nil"
function Nil.New(value) end

---create Go "types.Nil"
---@param value? table|any
---@return types.Nil|any "*types.Nil"
function Nil.NewFromTable(value) end

---create Go "types.Nil"
---@param value? string|any
---@return types.Nil|any "*types.Nil"
function Nil.NewFromJson(value) end

---create Go "types.Nil"
---@param value? userdata|any
---@return types.Nil|any "*types.Nil"
function Nil.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Nil.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Nil:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function Nil:Id() end


---Name
---func() string
---@return string|any r1 "string"
function Nil:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Nil:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Nil:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Nil:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Nil:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Nil:Type() end

-- An Object is a named language entity.
-- An Object may be a constant ([Const]), type name ([TypeName]),
-- variable or struct field ([Var]), function or method ([Func]),
-- imported package ([PkgName]), label ([Label]),
-- built-in function ([Builtin]),
-- or the predeclared identifier 'nil' ([Nil]).
-- 
-- The environment, which is structured as a tree of Scopes,
-- maps each name to the unique Object that it denotes.
---@class types.Object
local Object = {}
types.Object = Object

---check Type "types.Object"
---@param value? any
---@return boolean
function Object.Check(value) end

---create Go "types.Object"
---@param value? any
---@return types.Object|any "types.Object"
function Object.New(value) end

---create Go "types.Object"
---@param value? table|any
---@return types.Object|any "types.Object"
function Object.NewFromTable(value) end

---create Go "types.Object"
---@param value? string|any
---@return types.Object|any "types.Object"
function Object.NewFromJson(value) end

---create Go "types.Object"
---@param value? userdata|any
---@return types.Object|any "types.Object"
function Object.NewFromUserData(value) end


---Exported
---func() bool
-- reports whether the name starts with a capital letter
---@return boolean|any r1 "bool"
function Object:Exported() end


---Id
---func() string
-- object name if exported, qualified name if not exported (see func Id)
---@return string|any r1 "string"
function Object:Id() end


---Name
---func() string
-- package local object name
---@return string|any r1 "string"
function Object:Name() end


---Parent
---func() *types.Scope
-- scope in which this object is declared; nil for methods and struct fields
---@return types.Scope|any r1 "*types.Scope"
function Object:Parent() end


---Pkg
---func() *types.Package
-- package to which this object belongs; nil for labels and objects in the Universe scope
---@return types.Package|any r1 "*types.Package"
function Object:Pkg() end


---Pos
---func() token.Pos
-- position of object identifier in declaration
---@return number|any r1 "token.Pos"
function Object:Pos() end


---String
---func() string
-- String returns a human-readable string of the object.
-- Use [ObjectString] to control how package names are formatted in the string.
---@return string|any r1 "string"
function Object:String() end


---Type
---func() types.Type
-- object type
---@return types.Type|any r1 "types.Type"
function Object:Type() end

-- A Package describes a Go package.
---@class types.Package
local Package = {}
types.Package = Package

---check Type "*types.Package"
---@param value? any
---@return boolean
function Package.Check(value) end

---create Go "types.Package"
---@param value? any
---@return types.Package|any "*types.Package"
function Package.New(value) end

---create Go "types.Package"
---@param value? table|any
---@return types.Package|any "*types.Package"
function Package.NewFromTable(value) end

---create Go "types.Package"
---@param value? string|any
---@return types.Package|any "*types.Package"
function Package.NewFromJson(value) end

---create Go "types.Package"
---@param value? userdata|any
---@return types.Package|any "*types.Package"
function Package.NewFromUserData(value) end


---Complete
---func() bool
-- A package is complete if its scope contains (at least) all
-- exported objects; otherwise it is incomplete.
---@return boolean|any r1 "bool"
function Package:Complete() end


---GoVersion
---func() string
-- GoVersion returns the minimum Go version required by this package.
-- If the minimum version is unknown, GoVersion returns the empty string.
-- Individual source files may specify a different minimum Go version,
-- as reported in the [go/ast.File.GoVersion] field.
---@return string|any r1 "string"
function Package:GoVersion() end


---Imports
---func() []*types.Package
-- Imports returns the list of packages directly imported by
-- pkg; the list is in source order.
-- 
-- If pkg was loaded from export data, Imports includes packages that
-- provide package-level objects referenced by pkg. This may be more or
-- less than the set of packages directly imported by pkg's source code.
-- 
-- If pkg uses cgo and the FakeImportC configuration option
-- was enabled, the imports list may contain a fake "C" package.
---@return types.Package[]|any r1 "[]*types.Package"
function Package:Imports() end


---MarkComplete
---func()
-- MarkComplete marks a package as complete.
function Package:MarkComplete() end


---Name
---func() string
-- Name returns the package name.
---@return string|any r1 "string"
function Package:Name() end


---Path
---func() string
-- Path returns the package path.
---@return string|any r1 "string"
function Package:Path() end


---Scope
---func() *types.Scope
-- Scope returns the (complete or incomplete) package scope
-- holding the objects declared at package level (TypeNames,
-- Consts, Vars, and Funcs).
-- For a nil pkg receiver, Scope returns the Universe scope.
---@return types.Scope|any r1 "*types.Scope"
function Package:Scope() end


---SetImports
---func([]*types.Package)
-- SetImports sets the list of explicitly imported packages to list.
-- It is the caller's responsibility to make sure list elements are unique.
---@param list types.Package[]|any "[]*types.Package"
function Package:SetImports(list) end


---SetName
---func(string)
-- SetName sets the package name.
---@param name string|any "string"
function Package:SetName(name) end


---String
---func() string
---@return string|any r1 "string"
function Package:String() end

-- A PkgName represents an imported Go package.
-- PkgNames don't have a type.
---@class types.PkgName
local PkgName = {}
types.PkgName = PkgName

---check Type "*types.PkgName"
---@param value? any
---@return boolean
function PkgName.Check(value) end

---create Go "types.PkgName"
---@param value? any
---@return types.PkgName|any "*types.PkgName"
function PkgName.New(value) end

---create Go "types.PkgName"
---@param value? table|any
---@return types.PkgName|any "*types.PkgName"
function PkgName.NewFromTable(value) end

---create Go "types.PkgName"
---@param value? string|any
---@return types.PkgName|any "*types.PkgName"
function PkgName.NewFromJson(value) end

---create Go "types.PkgName"
---@param value? userdata|any
---@return types.PkgName|any "*types.PkgName"
function PkgName.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
PkgName.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function PkgName:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function PkgName:Id() end


---Imported
---func() *types.Package
-- Imported returns the package that was imported.
-- It is distinct from Pkg(), which is the package containing the import statement.
---@return types.Package|any r1 "*types.Package"
function PkgName:Imported() end


---Name
---func() string
---@return string|any r1 "string"
function PkgName:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function PkgName:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function PkgName:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function PkgName:Pos() end


---String
---func() string
---@return string|any r1 "string"
function PkgName:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function PkgName:Type() end

-- A Pointer represents a pointer type.
---@class types.Pointer
local Pointer = {}
types.Pointer = Pointer

---check Type "*types.Pointer"
---@param value? any
---@return boolean
function Pointer.Check(value) end

---create Go "types.Pointer"
---@param value? any
---@return types.Pointer|any "*types.Pointer"
function Pointer.New(value) end

---create Go "types.Pointer"
---@param value? table|any
---@return types.Pointer|any "*types.Pointer"
function Pointer.NewFromTable(value) end

---create Go "types.Pointer"
---@param value? string|any
---@return types.Pointer|any "*types.Pointer"
function Pointer.NewFromJson(value) end

---create Go "types.Pointer"
---@param value? userdata|any
---@return types.Pointer|any "*types.Pointer"
function Pointer.NewFromUserData(value) end


---Elem
---func() types.Type
-- Elem returns the element type for the given pointer p.
---@return types.Type|any r1 "types.Type"
function Pointer:Elem() end


---String
---func() string
---@return string|any r1 "string"
function Pointer:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Pointer:Underlying() end

-- A Qualifier controls how named package-level objects are printed in
-- calls to [TypeString], [ObjectString], and [SelectionString].
-- 
-- These three formatting routines call the Qualifier for each
-- package-level object O, and if the Qualifier returns a non-empty
-- string p, the object is printed in the form p.O.
-- If it returns an empty string, only the object name O is printed.
-- 
-- Using a nil Qualifier is equivalent to using (*[Package]).Path: the
-- object is qualified by the import path, e.g., "encoding/json.Marshal".
---@class types.Qualifier
local Qualifier = {}
types.Qualifier = Qualifier

---check Type "types.Qualifier"
---@param value? any
---@return boolean
function Qualifier.Check(value) end

---create Go "types.Qualifier"
---@param value? any
---@return types.Qualifier|any "types.Qualifier"
function Qualifier.New(value) end

---create Go "types.Qualifier"
---@param value? table|any
---@return types.Qualifier|any "types.Qualifier"
function Qualifier.NewFromTable(value) end

---create Go "types.Qualifier"
---@param value? string|any
---@return types.Qualifier|any "types.Qualifier"
function Qualifier.NewFromJson(value) end

---create Go "types.Qualifier"
---@param value? userdata|any
---@return types.Qualifier|any "types.Qualifier"
function Qualifier.NewFromUserData(value) end

-- A Scope maintains a set of objects and links to its containing
-- (parent) and contained (children) scopes. Objects may be inserted
-- and looked up by name. The zero value for Scope is a ready-to-use
-- empty scope.
---@class types.Scope
local Scope = {}
types.Scope = Scope

---check Type "*types.Scope"
---@param value? any
---@return boolean
function Scope.Check(value) end

---create Go "types.Scope"
---@param value? any
---@return types.Scope|any "*types.Scope"
function Scope.New(value) end

---create Go "types.Scope"
---@param value? table|any
---@return types.Scope|any "*types.Scope"
function Scope.NewFromTable(value) end

---create Go "types.Scope"
---@param value? string|any
---@return types.Scope|any "*types.Scope"
function Scope.NewFromJson(value) end

---create Go "types.Scope"
---@param value? userdata|any
---@return types.Scope|any "*types.Scope"
function Scope.NewFromUserData(value) end


---Child
---func(int) *types.Scope
-- Child returns the i'th child scope for 0 <= i < NumChildren().
---@param i number|any "int"
---@return types.Scope|any r1 "*types.Scope"
function Scope:Child(i) end


---Children
---func() iter.Seq
-- Children returns a go1.23 iterator over the child scopes nested within scope s.
-- 
-- Example: for child := range scope.Children() { ... }
---@return iter.Seq[*types.Scope]|any r1 "iter.Seq"
function Scope:Children() end


---Contains
---func(token.Pos) bool
-- Contains reports whether pos is within the scope's extent.
-- The result is guaranteed to be valid only if the type-checked
-- AST has complete position information.
---@param pos number|any "token.Pos"
---@return boolean|any r1 "bool"
function Scope:Contains(pos) end


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Scope:End() end


---Innermost
---func(token.Pos) *types.Scope
-- Innermost returns the innermost (child) scope containing
-- pos. If pos is not within any scope, the result is nil.
-- The result is also nil for the Universe scope.
-- The result is guaranteed to be valid only if the type-checked
-- AST has complete position information.
---@param pos number|any "token.Pos"
---@return types.Scope|any r1 "*types.Scope"
function Scope:Innermost(pos) end


---Insert
---func(types.Object) types.Object
-- Insert attempts to insert an object obj into scope s.
-- If s already contains an alternative object alt with
-- the same name, Insert leaves s unchanged and returns alt.
-- Otherwise it inserts obj, sets the object's parent scope
-- if not already set, and returns nil.
---@param obj types.Object|any "types.Object"
---@return types.Object|any r1 "types.Object"
function Scope:Insert(obj) end


---Len
---func() int
-- Len returns the number of scope elements.
---@return number|any r1 "int"
function Scope:Len() end


---Lookup
---func(string) types.Object
-- Lookup returns the object in scope s with the given name if such an
-- object exists; otherwise the result is nil.
---@param name string|any "string"
---@return types.Object|any r1 "types.Object"
function Scope:Lookup(name) end


---LookupParent
---func(string, token.Pos) (*types.Scope, types.Object)
-- LookupParent follows the parent chain of scopes starting with s until
-- it finds a scope where Lookup(name) returns a non-nil object, and then
-- returns that scope and object. If a valid position pos is provided,
-- only objects that were declared at or before pos are considered.
-- If no such scope and object exists, the result is (nil, nil).
-- The results are guaranteed to be valid only if the type-checked
-- AST has complete position information.
-- 
-- Note that obj.Parent() may be different from the returned scope if the
-- object was inserted into the scope and already had a parent at that
-- time (see Insert). This can only happen for dot-imported objects
-- whose parent is the scope of the package that exported them.
---@param name string|any "string"
---@param pos number|any "token.Pos"
---@return types.Scope|any r1 "*types.Scope"
---@return types.Object|any r2 "types.Object"
function Scope:LookupParent(name, pos) end


---Names
---func() []string
-- Names returns the scope's element names in sorted order.
---@return string[]|any r1 "[]string"
function Scope:Names() end


---NumChildren
---func() int
-- NumChildren returns the number of scopes nested in s.
---@return number|any r1 "int"
function Scope:NumChildren() end


---Parent
---func() *types.Scope
-- Parent returns the scope's containing (parent) scope.
---@return types.Scope|any r1 "*types.Scope"
function Scope:Parent() end


---Pos
---func() token.Pos
-- Pos and End describe the scope's source code extent [pos, end).
-- The results are guaranteed to be valid only if the type-checked
-- AST has complete position information. The extent is undefined
-- for Universe and package scopes.
---@return number|any r1 "token.Pos"
function Scope:Pos() end


---String
---func() string
-- String returns a string representation of the scope, for debugging.
---@return string|any r1 "string"
function Scope:String() end


---WriteTo
---func(io.Writer, int, bool)
-- WriteTo writes a string representation of the scope to w,
-- with the scope elements sorted by name.
-- The level of indentation is controlled by n >= 0, with
-- n == 0 for no indentation.
-- If recurse is set, it also writes nested (children) scopes.
---@param w io.Writer|any "io.Writer"
---@param n number|any "int"
---@param recurse boolean|any "bool"
function Scope:WriteTo(w, n, recurse) end

-- A Selection describes a selector expression x.f.
-- For the declarations:
-- 
-- 	type T struct{ x int; E }
-- 	type E struct{}
-- 	func (e E) m() {}
-- 	var p *T
-- 
-- the following relations exist:
-- 
-- 	Selector    Kind          Recv    Obj    Type       Index     Indirect
-- 
-- 	p.x         FieldVal      T       x      int        {0}       true
-- 	p.m         MethodVal     *T      m      func()     {1, 0}    true
-- 	T.m         MethodExpr    T       m      func(T)    {1, 0}    false
---@class types.Selection
local Selection = {}
types.Selection = Selection

---check Type "*types.Selection"
---@param value? any
---@return boolean
function Selection.Check(value) end

---create Go "types.Selection"
---@param value? any
---@return types.Selection|any "*types.Selection"
function Selection.New(value) end

---create Go "types.Selection"
---@param value? table|any
---@return types.Selection|any "*types.Selection"
function Selection.NewFromTable(value) end

---create Go "types.Selection"
---@param value? string|any
---@return types.Selection|any "*types.Selection"
function Selection.NewFromJson(value) end

---create Go "types.Selection"
---@param value? userdata|any
---@return types.Selection|any "*types.Selection"
function Selection.NewFromUserData(value) end


---Index
---func() []int
-- Index describes the path from x to f in x.f.
-- The last index entry is the field or method index of the type declaring f;
-- either:
-- 
--  1. the list of declared methods of a named type; or
--  2. the list of methods of an interface type; or
--  3. the list of fields of a struct type.
-- 
-- The earlier index entries are the indices of the embedded fields implicitly
-- traversed to get from (the type of) x to f, starting at embedding depth 0.
---@return int[]|any r1 "[]int"
function Selection:Index() end


---Indirect
---func() bool
-- Indirect reports whether any pointer indirection was required to get from
-- x to f in x.f.
-- 
-- Beware: Indirect spuriously returns true (Go issue #8353) for a
-- MethodVal selection in which the receiver argument and parameter
-- both have type *T so there is no indirection.
-- Unfortunately, a fix is too risky.
---@return boolean|any r1 "bool"
function Selection:Indirect() end


---Kind
---func() types.SelectionKind
-- Kind returns the selection kind.
---@return number|any r1 "types.SelectionKind"
function Selection:Kind() end


---Obj
---func() types.Object
-- Obj returns the object denoted by x.f; a *Var for
-- a field selection, and a *Func in all other cases.
---@return types.Object|any r1 "types.Object"
function Selection:Obj() end


---Recv
---func() types.Type
-- Recv returns the type of x in x.f.
---@return types.Type|any r1 "types.Type"
function Selection:Recv() end


---String
---func() string
---@return string|any r1 "string"
function Selection:String() end


---Type
---func() types.Type
-- Type returns the type of x.f, which may be different from the type of f.
-- See Selection for more information.
---@return types.Type|any r1 "types.Type"
function Selection:Type() end

-- SelectionKind describes the kind of a selector expression x.f
-- (excluding qualified identifiers).
-- 
-- If x is a struct or *struct, a selector expression x.f may denote a
-- sequence of selection operations x.a.b.c.f. The SelectionKind
-- describes the kind of the final (explicit) operation; all the
-- previous (implicit) operations are always field selections.
-- Each element of Indices specifies an implicit field (a, b, c)
-- by its index in the struct type of the field selection operand.
-- 
-- For a FieldVal operation, the final selection refers to the field
-- specified by Selection.Obj.
-- 
-- For a MethodVal operation, the final selection refers to a method.
-- If the "pointerness" of the method's declared receiver does not
-- match that of the effective receiver after implicit field
-- selection, then an & or * operation is implicitly applied to the
-- receiver variable or value.
-- So, x.f denotes (&x.a.b.c).f when f requires a pointer receiver but
-- x.a.b.c is a non-pointer variable; and it denotes (*x.a.b.c).f when
-- f requires a non-pointer receiver but x.a.b.c is a pointer value.
-- 
-- All pointer indirections, whether due to implicit or explicit field
-- selections or * operations inserted for "pointerness", panic if
-- applied to a nil pointer, so a method call x.f() may panic even
-- before the function call.
-- 
-- By contrast, a MethodExpr operation T.f is essentially equivalent
-- to a function literal of the form:
-- 
-- 	func(x T, args) (results) { return x.f(args) }
-- 
-- Consequently, any implicit field selections and * operations
-- inserted for "pointerness" are not evaluated until the function is
-- called, so a T.f or (*T).f expression never panics.
---@class types.SelectionKind
local SelectionKind = {}
types.SelectionKind = SelectionKind

---check Type "*types.SelectionKind"
---@param value? any
---@return boolean
function SelectionKind.Check(value) end

---create Go "types.SelectionKind"
---@param value? any
---@return types.SelectionKind|any "*types.SelectionKind"
function SelectionKind.New(value) end

---create Go "types.SelectionKind"
---@param value? table|any
---@return types.SelectionKind|any "*types.SelectionKind"
function SelectionKind.NewFromTable(value) end

---create Go "types.SelectionKind"
---@param value? string|any
---@return types.SelectionKind|any "*types.SelectionKind"
function SelectionKind.NewFromJson(value) end

---create Go "types.SelectionKind"
---@param value? userdata|any
---@return types.SelectionKind|any "*types.SelectionKind"
function SelectionKind.NewFromUserData(value) end

-- A Signature represents a (non-builtin) function or method type.
-- The receiver is ignored when comparing signatures for identity.
---@class types.Signature
local Signature = {}
types.Signature = Signature

---check Type "*types.Signature"
---@param value? any
---@return boolean
function Signature.Check(value) end

---create Go "types.Signature"
---@param value? any
---@return types.Signature|any "*types.Signature"
function Signature.New(value) end

---create Go "types.Signature"
---@param value? table|any
---@return types.Signature|any "*types.Signature"
function Signature.NewFromTable(value) end

---create Go "types.Signature"
---@param value? string|any
---@return types.Signature|any "*types.Signature"
function Signature.NewFromJson(value) end

---create Go "types.Signature"
---@param value? userdata|any
---@return types.Signature|any "*types.Signature"
function Signature.NewFromUserData(value) end


---Params
---func() *types.Tuple
-- Params returns the parameters of signature s, or nil.
---@return types.Tuple|any r1 "*types.Tuple"
function Signature:Params() end


---Recv
---func() *types.Var
-- Recv returns the receiver of signature s (if a method), or nil if a
-- function. It is ignored when comparing signatures for identity.
-- 
-- For an abstract method, Recv returns the enclosing interface either
-- as a *[Named] or an *[Interface]. Due to embedding, an interface may
-- contain methods whose receiver type is a different interface.
---@return types.Var|any r1 "*types.Var"
function Signature:Recv() end


---RecvTypeParams
---func() *types.TypeParamList
-- RecvTypeParams returns the receiver type parameters of signature s, or nil.
---@return types.TypeParamList|any r1 "*types.TypeParamList"
function Signature:RecvTypeParams() end


---Results
---func() *types.Tuple
-- Results returns the results of signature s, or nil.
---@return types.Tuple|any r1 "*types.Tuple"
function Signature:Results() end


---String
---func() string
---@return string|any r1 "string"
function Signature:String() end


---TypeParams
---func() *types.TypeParamList
-- TypeParams returns the type parameters of signature s, or nil.
---@return types.TypeParamList|any r1 "*types.TypeParamList"
function Signature:TypeParams() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Signature:Underlying() end


---Variadic
---func() bool
-- Variadic reports whether the signature s is variadic.
---@return boolean|any r1 "bool"
function Signature:Variadic() end

-- Sizes defines the sizing functions for package unsafe.
---@class types.Sizes
local Sizes = {}
types.Sizes = Sizes

---check Type "types.Sizes"
---@param value? any
---@return boolean
function Sizes.Check(value) end

---create Go "types.Sizes"
---@param value? any
---@return types.Sizes|any "types.Sizes"
function Sizes.New(value) end

---create Go "types.Sizes"
---@param value? table|any
---@return types.Sizes|any "types.Sizes"
function Sizes.NewFromTable(value) end

---create Go "types.Sizes"
---@param value? string|any
---@return types.Sizes|any "types.Sizes"
function Sizes.NewFromJson(value) end

---create Go "types.Sizes"
---@param value? userdata|any
---@return types.Sizes|any "types.Sizes"
function Sizes.NewFromUserData(value) end


---Alignof
---func(types.Type) int64
-- Alignof returns the alignment of a variable of type T.
-- Alignof must implement the alignment guarantees required by the spec.
-- The result must be >= 1.
---@param T types.Type|any "types.Type"
---@return number|any r1 "int64"
function Sizes:Alignof(T) end


---Offsetsof
---func([]*types.Var) []int64
-- Offsetsof returns the offsets of the given struct fields, in bytes.
-- Offsetsof must implement the offset guarantees required by the spec.
-- A negative entry in the result indicates that the struct is too large.
---@param fields types.Var[]|any "[]*types.Var"
---@return int64[]|any r1 "[]int64"
function Sizes:Offsetsof(fields) end


---Sizeof
---func(types.Type) int64
-- Sizeof returns the size of a variable of type T.
-- Sizeof must implement the size guarantees required by the spec.
-- A negative result indicates that T is too large.
---@param T types.Type|any "types.Type"
---@return number|any r1 "int64"
function Sizes:Sizeof(T) end

-- A Slice represents a slice type.
---@class types.Slice
local Slice = {}
types.Slice = Slice

---check Type "*types.Slice"
---@param value? any
---@return boolean
function Slice.Check(value) end

---create Go "types.Slice"
---@param value? any
---@return types.Slice|any "*types.Slice"
function Slice.New(value) end

---create Go "types.Slice"
---@param value? table|any
---@return types.Slice|any "*types.Slice"
function Slice.NewFromTable(value) end

---create Go "types.Slice"
---@param value? string|any
---@return types.Slice|any "*types.Slice"
function Slice.NewFromJson(value) end

---create Go "types.Slice"
---@param value? userdata|any
---@return types.Slice|any "*types.Slice"
function Slice.NewFromUserData(value) end


---Elem
---func() types.Type
-- Elem returns the element type of slice s.
---@return types.Type|any r1 "types.Type"
function Slice:Elem() end


---String
---func() string
---@return string|any r1 "string"
function Slice:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Slice:Underlying() end

-- StdSizes is a convenience type for creating commonly used Sizes.
-- It makes the following simplifying assumptions:
-- 
--   - The size of explicitly sized basic types (int16, etc.) is the
--     specified size.
--   - The size of strings and interfaces is 2*WordSize.
--   - The size of slices is 3*WordSize.
--   - The size of an array of n elements corresponds to the size of
--     a struct of n consecutive fields of the array's element type.
--   - The size of a struct is the offset of the last field plus that
--     field's size. As with all element types, if the struct is used
--     in an array its size must first be aligned to a multiple of the
--     struct's alignment.
--   - All other types have size WordSize.
--   - Arrays and structs are aligned per spec definition; all other
--     types are naturally aligned with a maximum alignment MaxAlign.
-- 
-- *StdSizes implements Sizes.
---@class types.StdSizes
local StdSizes = {}
types.StdSizes = StdSizes

---check Type "*types.StdSizes"
---@param value? any
---@return boolean
function StdSizes.Check(value) end

---create Go "types.StdSizes"
---@param value? any
---@return types.StdSizes|any "*types.StdSizes"
function StdSizes.New(value) end

---create Go "types.StdSizes"
---@param value? table|any
---@return types.StdSizes|any "*types.StdSizes"
function StdSizes.NewFromTable(value) end

---create Go "types.StdSizes"
---@param value? string|any
---@return types.StdSizes|any "*types.StdSizes"
function StdSizes.NewFromJson(value) end

---create Go "types.StdSizes"
---@param value? userdata|any
---@return types.StdSizes|any "*types.StdSizes"
function StdSizes.NewFromUserData(value) end

---MaxAlign
---int64
-- maximum alignment in bytes - must be >= 1
---@type number|any
StdSizes.MaxAlign = nil

---WordSize
---int64
-- word size in bytes - must be >= 4 (32bits)
---@type number|any
StdSizes.WordSize = nil


---Alignof
---func(types.Type) int64
---@param T types.Type|any "types.Type"
---@return number|any result "int64"
function StdSizes:Alignof(T) end


---Offsetsof
---func([]*types.Var) []int64
---@param fields types.Var[]|any "[]*types.Var"
---@return int64[]|any r1 "[]int64"
function StdSizes:Offsetsof(fields) end


---Sizeof
---func(types.Type) int64
---@param T types.Type|any "types.Type"
---@return number|any r1 "int64"
function StdSizes:Sizeof(T) end

-- A Struct represents a struct type.
---@class types.Struct
local Struct = {}
types.Struct = Struct

---check Type "*types.Struct"
---@param value? any
---@return boolean
function Struct.Check(value) end

---create Go "types.Struct"
---@param value? any
---@return types.Struct|any "*types.Struct"
function Struct.New(value) end

---create Go "types.Struct"
---@param value? table|any
---@return types.Struct|any "*types.Struct"
function Struct.NewFromTable(value) end

---create Go "types.Struct"
---@param value? string|any
---@return types.Struct|any "*types.Struct"
function Struct.NewFromJson(value) end

---create Go "types.Struct"
---@param value? userdata|any
---@return types.Struct|any "*types.Struct"
function Struct.NewFromUserData(value) end


---Field
---func(int) *types.Var
-- Field returns the i'th field for 0 <= i < NumFields().
---@param i number|any "int"
---@return types.Var|any r1 "*types.Var"
function Struct:Field(i) end


---Fields
---func() iter.Seq
-- Fields returns a go1.23 iterator over the fields of a struct type.
-- 
-- Example: for field := range s.Fields() { ... }
---@return iter.Seq[*types.Var]|any r1 "iter.Seq"
function Struct:Fields() end


---NumFields
---func() int
-- NumFields returns the number of fields in the struct (including blank and embedded fields).
---@return number|any r1 "int"
function Struct:NumFields() end


---String
---func() string
---@return string|any r1 "string"
function Struct:String() end


---Tag
---func(int) string
-- Tag returns the i'th field tag for 0 <= i < NumFields().
---@param i number|any "int"
---@return string|any r1 "string"
function Struct:Tag(i) end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Struct:Underlying() end

-- A Term represents a term in a [Union].
---@class types.Term
local Term = {}
types.Term = Term

---check Type "*types.Term"
---@param value? any
---@return boolean
function Term.Check(value) end

---create Go "types.Term"
---@param value? any
---@return types.Term|any "*types.Term"
function Term.New(value) end

---create Go "types.Term"
---@param value? table|any
---@return types.Term|any "*types.Term"
function Term.NewFromTable(value) end

---create Go "types.Term"
---@param value? string|any
---@return types.Term|any "*types.Term"
function Term.NewFromJson(value) end

---create Go "types.Term"
---@param value? userdata|any
---@return types.Term|any "*types.Term"
function Term.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function Term:String() end


---Tilde
---func() bool
---@return boolean|any r1 "bool"
function Term:Tilde() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Term:Type() end

-- A Tuple represents an ordered list of variables; a nil *Tuple is a valid (empty) tuple.
-- Tuples are used as components of signatures and to represent the type of multiple
-- assignments; they are not first class types of Go.
---@class types.Tuple
local Tuple = {}
types.Tuple = Tuple

---check Type "*types.Tuple"
---@param value? any
---@return boolean
function Tuple.Check(value) end

---create Go "types.Tuple"
---@param value? any
---@return types.Tuple|any "*types.Tuple"
function Tuple.New(value) end

---create Go "types.Tuple"
---@param value? table|any
---@return types.Tuple|any "*types.Tuple"
function Tuple.NewFromTable(value) end

---create Go "types.Tuple"
---@param value? string|any
---@return types.Tuple|any "*types.Tuple"
function Tuple.NewFromJson(value) end

---create Go "types.Tuple"
---@param value? userdata|any
---@return types.Tuple|any "*types.Tuple"
function Tuple.NewFromUserData(value) end


---At
---func(int) *types.Var
-- At returns the i'th variable of tuple t.
---@param i number|any "int"
---@return types.Var|any r1 "*types.Var"
function Tuple:At(i) end


---Len
---func() int
-- Len returns the number variables of tuple t.
---@return number|any r1 "int"
function Tuple:Len() end


---String
---func() string
---@return string|any r1 "string"
function Tuple:String() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Tuple:Underlying() end


---Variables
---func() iter.Seq
-- Variables returns a go1.23 iterator over the variables of a tuple type.
-- 
-- Example: for v := range tuple.Variables() { ... }
---@return iter.Seq[*types.Var]|any r1 "iter.Seq"
function Tuple:Variables() end

-- A Type represents a type of Go.
-- All types implement the Type interface.
---@class types.Type
local Type = {}
types.Type = Type

---check Type "types.Type"
---@param value? any
---@return boolean
function Type.Check(value) end

---create Go "types.Type"
---@param value? any
---@return types.Type|any "types.Type"
function Type.New(value) end

---create Go "types.Type"
---@param value? table|any
---@return types.Type|any "types.Type"
function Type.NewFromTable(value) end

---create Go "types.Type"
---@param value? string|any
---@return types.Type|any "types.Type"
function Type.NewFromJson(value) end

---create Go "types.Type"
---@param value? userdata|any
---@return types.Type|any "types.Type"
function Type.NewFromUserData(value) end


---String
---func() string
-- String returns a string representation of a type.
---@return string|any r1 "string"
function Type:String() end


---Underlying
---func() types.Type
-- Underlying returns the underlying type of a type.
-- Underlying types are never Named, TypeParam, or Alias types.
-- 
-- See https:--go.dev/ref/spec#Underlying_types.
---@return types.Type|any r1 "types.Type"
function Type:Underlying() end

-- TypeAndValue reports the type and value (for constants)
-- of the corresponding expression.
---@class types.TypeAndValue
local TypeAndValue = {}
types.TypeAndValue = TypeAndValue

---check Type "*types.TypeAndValue"
---@param value? any
---@return boolean
function TypeAndValue.Check(value) end

---create Go "types.TypeAndValue"
---@param value? any
---@return types.TypeAndValue|any "*types.TypeAndValue"
function TypeAndValue.New(value) end

---create Go "types.TypeAndValue"
---@param value? table|any
---@return types.TypeAndValue|any "*types.TypeAndValue"
function TypeAndValue.NewFromTable(value) end

---create Go "types.TypeAndValue"
---@param value? string|any
---@return types.TypeAndValue|any "*types.TypeAndValue"
function TypeAndValue.NewFromJson(value) end

---create Go "types.TypeAndValue"
---@param value? userdata|any
---@return types.TypeAndValue|any "*types.TypeAndValue"
function TypeAndValue.NewFromUserData(value) end

---Type
---types.Type
---@type types.Type|any
TypeAndValue.Type = nil

---Value
---constant.Value
---@type constant.Value|any
TypeAndValue.Value = nil


---Addressable
---func() bool
-- Addressable reports whether the corresponding expression
-- is addressable (https:--golang.org/ref/spec#Address_operators).
---@return boolean|any r1 "bool"
function TypeAndValue:Addressable() end


---Assignable
---func() bool
-- Assignable reports whether the corresponding expression
-- is assignable to (provided a value of the right type).
---@return boolean|any r1 "bool"
function TypeAndValue:Assignable() end


---HasOk
---func() bool
-- HasOk reports whether the corresponding expression may be
-- used on the rhs of a comma-ok assignment.
---@return boolean|any r1 "bool"
function TypeAndValue:HasOk() end


---IsBuiltin
---func() bool
-- IsBuiltin reports whether the corresponding expression denotes
-- a (possibly parenthesized) built-in function.
---@return boolean|any r1 "bool"
function TypeAndValue:IsBuiltin() end


---IsNil
---func() bool
-- IsNil reports whether the corresponding expression denotes the
-- predeclared value nil.
---@return boolean|any r1 "bool"
function TypeAndValue:IsNil() end


---IsType
---func() bool
-- IsType reports whether the corresponding expression specifies a type.
---@return boolean|any r1 "bool"
function TypeAndValue:IsType() end


---IsValue
---func() bool
-- IsValue reports whether the corresponding expression is a value.
-- Builtins are not considered values. Constant values have a non-
-- nil Value.
---@return boolean|any r1 "bool"
function TypeAndValue:IsValue() end


---IsVoid
---func() bool
-- IsVoid reports whether the corresponding expression
-- is a function call without results.
---@return boolean|any r1 "bool"
function TypeAndValue:IsVoid() end

-- TypeList holds a list of types.
---@class types.TypeList
local TypeList = {}
types.TypeList = TypeList

---check Type "*types.TypeList"
---@param value? any
---@return boolean
function TypeList.Check(value) end

---create Go "types.TypeList"
---@param value? any
---@return types.TypeList|any "*types.TypeList"
function TypeList.New(value) end

---create Go "types.TypeList"
---@param value? table|any
---@return types.TypeList|any "*types.TypeList"
function TypeList.NewFromTable(value) end

---create Go "types.TypeList"
---@param value? string|any
---@return types.TypeList|any "*types.TypeList"
function TypeList.NewFromJson(value) end

---create Go "types.TypeList"
---@param value? userdata|any
---@return types.TypeList|any "*types.TypeList"
function TypeList.NewFromUserData(value) end


---At
---func(int) types.Type
-- At returns the i'th type in the list.
---@param i number|any "int"
---@return types.Type|any r1 "types.Type"
function TypeList:At(i) end


---Len
---func() int
-- Len returns the number of types in the list.
-- It is safe to call on a nil receiver.
---@return number|any r1 "int"
function TypeList:Len() end


---Types
---func() iter.Seq
-- Types returns a go1.23 iterator over the elements of a list of types.
-- 
-- Example: for t := range l.Types() { ... }
---@return iter.Seq[types.Type]|any r1 "iter.Seq"
function TypeList:Types() end

-- A TypeName is an [Object] that represents a type with a name:
-- a defined type ([Named]),
-- an alias type ([Alias]),
-- a type parameter ([TypeParam]),
-- or a predeclared type such as int or error.
---@class types.TypeName
local TypeName = {}
types.TypeName = TypeName

---check Type "*types.TypeName"
---@param value? any
---@return boolean
function TypeName.Check(value) end

---create Go "types.TypeName"
---@param value? any
---@return types.TypeName|any "*types.TypeName"
function TypeName.New(value) end

---create Go "types.TypeName"
---@param value? table|any
---@return types.TypeName|any "*types.TypeName"
function TypeName.NewFromTable(value) end

---create Go "types.TypeName"
---@param value? string|any
---@return types.TypeName|any "*types.TypeName"
function TypeName.NewFromJson(value) end

---create Go "types.TypeName"
---@param value? userdata|any
---@return types.TypeName|any "*types.TypeName"
function TypeName.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
TypeName.object = nil


---Exported
---func() bool
---@return boolean|any r1 "bool"
function TypeName:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function TypeName:Id() end


---IsAlias
---func() bool
-- IsAlias reports whether obj is an alias name for a type.
---@return boolean|any r1 "bool"
function TypeName:IsAlias() end


---Name
---func() string
---@return string|any r1 "string"
function TypeName:Name() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function TypeName:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function TypeName:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeName:Pos() end


---String
---func() string
---@return string|any r1 "string"
function TypeName:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function TypeName:Type() end

-- A TypeParam represents the type of a type parameter in a generic declaration.
-- 
-- A TypeParam has a name; use the [TypeParam.Obj] method to access
-- its [TypeName] object.
---@class types.TypeParam
local TypeParam = {}
types.TypeParam = TypeParam

---check Type "*types.TypeParam"
---@param value? any
---@return boolean
function TypeParam.Check(value) end

---create Go "types.TypeParam"
---@param value? any
---@return types.TypeParam|any "*types.TypeParam"
function TypeParam.New(value) end

---create Go "types.TypeParam"
---@param value? table|any
---@return types.TypeParam|any "*types.TypeParam"
function TypeParam.NewFromTable(value) end

---create Go "types.TypeParam"
---@param value? string|any
---@return types.TypeParam|any "*types.TypeParam"
function TypeParam.NewFromJson(value) end

---create Go "types.TypeParam"
---@param value? userdata|any
---@return types.TypeParam|any "*types.TypeParam"
function TypeParam.NewFromUserData(value) end


---Constraint
---func() types.Type
-- Constraint returns the type constraint specified for t.
---@return types.Type|any r1 "types.Type"
function TypeParam:Constraint() end


---Index
---func() int
-- Index returns the index of the type param within its param list, or -1 if
-- the type parameter has not yet been bound to a type.
---@return number|any r1 "int"
function TypeParam:Index() end


---Obj
---func() *types.TypeName
-- Obj returns the type name for the type parameter t.
---@return types.TypeName|any r1 "*types.TypeName"
function TypeParam:Obj() end


---SetConstraint
---func(types.Type)
-- SetConstraint sets the type constraint for t.
-- 
-- It must be called by users of NewTypeParam after the bound's underlying is
-- fully defined, and before using the type parameter in any way other than to
-- form other types. Once SetConstraint returns the receiver, t is safe for
-- concurrent use.
---@param bound types.Type|any "types.Type"
function TypeParam:SetConstraint(bound) end


---String
---func() string
---@return string|any r1 "string"
function TypeParam:String() end


---Underlying
---func() types.Type
-- Underlying returns the [underlying type] of the type parameter t, which is
-- the underlying type of its constraint. This type is always an interface.
-- 
-- [underlying type]: https:--go.dev/ref/spec#Underlying_types.
---@return types.Type|any r1 "types.Type"
function TypeParam:Underlying() end

-- TypeParamList holds a list of type parameters.
---@class types.TypeParamList
local TypeParamList = {}
types.TypeParamList = TypeParamList

---check Type "*types.TypeParamList"
---@param value? any
---@return boolean
function TypeParamList.Check(value) end

---create Go "types.TypeParamList"
---@param value? any
---@return types.TypeParamList|any "*types.TypeParamList"
function TypeParamList.New(value) end

---create Go "types.TypeParamList"
---@param value? table|any
---@return types.TypeParamList|any "*types.TypeParamList"
function TypeParamList.NewFromTable(value) end

---create Go "types.TypeParamList"
---@param value? string|any
---@return types.TypeParamList|any "*types.TypeParamList"
function TypeParamList.NewFromJson(value) end

---create Go "types.TypeParamList"
---@param value? userdata|any
---@return types.TypeParamList|any "*types.TypeParamList"
function TypeParamList.NewFromUserData(value) end


---At
---func(int) *types.TypeParam
-- At returns the i'th type parameter in the list.
---@param i number|any "int"
---@return types.TypeParam|any r1 "*types.TypeParam"
function TypeParamList:At(i) end


---Len
---func() int
-- Len returns the number of type parameters in the list.
-- It is safe to call on a nil receiver.
---@return number|any r1 "int"
function TypeParamList:Len() end


---TypeParams
---func() iter.Seq
-- TypeParams returns a go1.23 iterator over a list of type parameters.
-- 
-- Example: for tparam := range l.TypeParams() { ... }
---@return iter.Seq[*types.TypeParam]|any r1 "iter.Seq"
function TypeParamList:TypeParams() end

-- A Union represents a union of terms embedded in an interface.
---@class types.Union
local Union = {}
types.Union = Union

---check Type "*types.Union"
---@param value? any
---@return boolean
function Union.Check(value) end

---create Go "types.Union"
---@param value? any
---@return types.Union|any "*types.Union"
function Union.New(value) end

---create Go "types.Union"
---@param value? table|any
---@return types.Union|any "*types.Union"
function Union.NewFromTable(value) end

---create Go "types.Union"
---@param value? string|any
---@return types.Union|any "*types.Union"
function Union.NewFromJson(value) end

---create Go "types.Union"
---@param value? userdata|any
---@return types.Union|any "*types.Union"
function Union.NewFromUserData(value) end


---Len
---func() int
---@return number|any r1 "int"
function Union:Len() end


---String
---func() string
---@return string|any r1 "string"
function Union:String() end


---Term
---func(int) *types.Term
---@param i number|any "int"
---@return types.Term|any r1 "*types.Term"
function Union:Term(i) end


---Terms
---func() iter.Seq
-- Terms returns a go1.23 iterator over the terms of a union.
-- 
-- Example: for term := range union.Terms() { ... }
---@return iter.Seq[*types.Term]|any r1 "iter.Seq"
function Union:Terms() end


---Underlying
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Union:Underlying() end

-- A Variable represents a declared variable (including function parameters and results, and struct fields).
---@class types.Var
local Var = {}
types.Var = Var

---check Type "*types.Var"
---@param value? any
---@return boolean
function Var.Check(value) end

---create Go "types.Var"
---@param value? any
---@return types.Var|any "*types.Var"
function Var.New(value) end

---create Go "types.Var"
---@param value? table|any
---@return types.Var|any "*types.Var"
function Var.NewFromTable(value) end

---create Go "types.Var"
---@param value? string|any
---@return types.Var|any "*types.Var"
function Var.NewFromJson(value) end

---create Go "types.Var"
---@param value? userdata|any
---@return types.Var|any "*types.Var"
function Var.NewFromUserData(value) end

---object
---types.object
---@type types.object|any
Var.object = nil


---Anonymous
---func() bool
-- Anonymous reports whether the variable is an embedded field.
-- Same as Embedded; only present for backward-compatibility.
---@return boolean|any r1 "bool"
function Var:Anonymous() end


---Embedded
---func() bool
-- Embedded reports whether the variable is an embedded field.
---@return boolean|any r1 "bool"
function Var:Embedded() end


---Exported
---func() bool
---@return boolean|any r1 "bool"
function Var:Exported() end


---Id
---func() string
---@return string|any r1 "string"
function Var:Id() end


---IsField
---func() bool
-- IsField reports whether the variable is a struct field.
---@return boolean|any r1 "bool"
function Var:IsField() end


---Name
---func() string
---@return string|any r1 "string"
function Var:Name() end


---Origin
---func() *types.Var
-- Origin returns the canonical Var for its receiver, i.e. the Var object
-- recorded in Info.Defs.
-- 
-- For synthetic Vars created during instantiation (such as struct fields or
-- function parameters that depend on type arguments), this will be the
-- corresponding Var on the generic (uninstantiated) type. For all other Vars
-- Origin returns the receiver.
---@return types.Var|any r1 "*types.Var"
function Var:Origin() end


---Parent
---func() *types.Scope
---@return types.Scope|any r1 "*types.Scope"
function Var:Parent() end


---Pkg
---func() *types.Package
---@return types.Package|any r1 "*types.Package"
function Var:Pkg() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Var:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Var:String() end


---Type
---func() types.Type
---@return types.Type|any r1 "types.Type"
function Var:Type() end


-- AssertableTo reports whether a value of type V can be asserted to have type T.
-- 
-- The behavior of AssertableTo is unspecified in three cases:
--   - if T is Typ[Invalid]
--   - if V is a generalized interface; i.e., an interface that may only be used
--     as a type constraint in Go code
--   - if T is an uninstantiated generic type

---AssertableTo
---func(*types.Interface, types.Type) bool
-- AssertableTo reports whether a value of type V can be asserted to have type T.
-- 
-- The behavior of AssertableTo is unspecified in three cases:
--   - if T is Typ[Invalid]
--   - if V is a generalized interface; i.e., an interface that may only be used
--     as a type constraint in Go code
--   - if T is an uninstantiated generic type
---@param V types.Interface|any "*types.Interface"
---@param T types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.AssertableTo(V, T) end


-- AssignableTo reports whether a value of type V is assignable to a variable
-- of type T.
-- 
-- The behavior of AssignableTo is unspecified if V or T is Typ[Invalid] or an
-- uninstantiated generic type.

---AssignableTo
---func(types.Type, types.Type) bool
-- AssignableTo reports whether a value of type V is assignable to a variable
-- of type T.
-- 
-- The behavior of AssignableTo is unspecified if V or T is Typ[Invalid] or an
-- uninstantiated generic type.
---@param V types.Type|any "types.Type"
---@param T types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.AssignableTo(V, T) end


-- CheckExpr type checks the expression expr as if it had appeared at position
-- pos of package pkg. [Type] information about the expression is recorded in
-- info. The expression may be an identifier denoting an uninstantiated generic
-- function or type.
-- 
-- If pkg == nil, the [Universe] scope is used and the provided
-- position pos is ignored. If pkg != nil, and pos is invalid,
-- the package scope is used. Otherwise, pos must belong to the
-- package.
-- 
-- An error is returned if pos is not within the package or
-- if the node cannot be type-checked.
-- 
-- Note: [Eval] and CheckExpr should not be used instead of running Check
-- to compute types and values, but in addition to Check, as these
-- functions ignore the context in which an expression is used (e.g., an
-- assignment). Thus, top-level untyped constants will return an
-- untyped type rather than the respective context-specific type.

---CheckExpr
---func(*token.FileSet, *types.Package, token.Pos, ast.Expr, *types.Info) error
-- CheckExpr type checks the expression expr as if it had appeared at position
-- pos of package pkg. [Type] information about the expression is recorded in
-- info. The expression may be an identifier denoting an uninstantiated generic
-- function or type.
-- 
-- If pkg == nil, the [Universe] scope is used and the provided
-- position pos is ignored. If pkg != nil, and pos is invalid,
-- the package scope is used. Otherwise, pos must belong to the
-- package.
-- 
-- An error is returned if pos is not within the package or
-- if the node cannot be type-checked.
-- 
-- Note: [Eval] and CheckExpr should not be used instead of running Check
-- to compute types and values, but in addition to Check, as these
-- functions ignore the context in which an expression is used (e.g., an
-- assignment). Thus, top-level untyped constants will return an
-- untyped type rather than the respective context-specific type.
---@param fset token.FileSet|any "*token.FileSet"
---@param pkg types.Package|any "*types.Package"
---@param pos number|any "token.Pos"
---@param expr ast.Expr|any "ast.Expr"
---@param info types.Info|any "*types.Info"
---@return string|nil|any err "error"
function types.CheckExpr(fset, pkg, pos, expr, info) end


-- Comparable reports whether values of type T are comparable.

---Comparable
---func(types.Type) bool
-- Comparable reports whether values of type T are comparable.
---@param T types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.Comparable(T) end


-- ConvertibleTo reports whether a value of type V is convertible to a value of
-- type T.
-- 
-- The behavior of ConvertibleTo is unspecified if V or T is Typ[Invalid] or an
-- uninstantiated generic type.

---ConvertibleTo
---func(types.Type, types.Type) bool
-- ConvertibleTo reports whether a value of type V is convertible to a value of
-- type T.
-- 
-- The behavior of ConvertibleTo is unspecified if V or T is Typ[Invalid] or an
-- uninstantiated generic type.
---@param V types.Type|any "types.Type"
---@param T types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.ConvertibleTo(V, T) end


-- DefPredeclaredTestFuncs defines the assert and trace built-ins.
-- These built-ins are intended for debugging and testing of this
-- package only.

---DefPredeclaredTestFuncs
---func()
-- DefPredeclaredTestFuncs defines the assert and trace built-ins.
-- These built-ins are intended for debugging and testing of this
-- package only.
function types.DefPredeclaredTestFuncs() end


-- Default returns the default "typed" type for an "untyped" type;
-- it returns the incoming type for all other types. The default type
-- for untyped nil is untyped nil.

---Default
---func(types.Type) types.Type
-- Default returns the default "typed" type for an "untyped" type;
-- it returns the incoming type for all other types. The default type
-- for untyped nil is untyped nil.
---@param t types.Type|any "types.Type"
---@return types.Type|any r1 "types.Type"
function types.Default(t) end


-- Eval returns the type and, if constant, the value for the
-- expression expr, evaluated at position pos of package pkg,
-- which must have been derived from type-checking an AST with
-- complete position information relative to the provided file
-- set.
-- 
-- The meaning of the parameters fset, pkg, and pos is the
-- same as in [CheckExpr]. An error is returned if expr cannot
-- be parsed successfully, or the resulting expr AST cannot be
-- type-checked.

---Eval
---func(*token.FileSet, *types.Package, token.Pos, string) (types.TypeAndValue, error)
-- Eval returns the type and, if constant, the value for the
-- expression expr, evaluated at position pos of package pkg,
-- which must have been derived from type-checking an AST with
-- complete position information relative to the provided file
-- set.
-- 
-- The meaning of the parameters fset, pkg, and pos is the
-- same as in [CheckExpr]. An error is returned if expr cannot
-- be parsed successfully, or the resulting expr AST cannot be
-- type-checked.
---@param fset token.FileSet|any "*token.FileSet"
---@param pkg types.Package|any "*types.Package"
---@param pos number|any "token.Pos"
---@param expr string|any "string"
---@return types.TypeAndValue|any _ "types.TypeAndValue"
---@return string|nil|any err "error"
function types.Eval(fset, pkg, pos, expr) end


-- ExprString returns the (possibly shortened) string representation for x.
-- Shortened representations are suitable for user interfaces but may not
-- necessarily follow Go syntax.

---ExprString
---func(ast.Expr) string
-- ExprString returns the (possibly shortened) string representation for x.
-- Shortened representations are suitable for user interfaces but may not
-- necessarily follow Go syntax.
---@param x ast.Expr|any "ast.Expr"
---@return string|any r1 "string"
function types.ExprString(x) end


-- Id returns name if it is exported, otherwise it
-- returns the name qualified with the package path.

---Id
---func(*types.Package, string) string
-- Id returns name if it is exported, otherwise it
-- returns the name qualified with the package path.
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@return string|any r1 "string"
function types.Id(pkg, name) end


-- Identical reports whether x and y are identical types.
-- Receivers of [Signature] types are ignored.
-- 
-- Predicates such as [Identical], [Implements], and
-- [Satisfies] assume that both operands belong to a
-- consistent collection of symbols ([Object] values).
-- For example, two [Named] types can be identical only if their
-- [Named.Obj] methods return the same [TypeName] symbol.
-- A collection of symbols is consistent if, for each logical
-- package whose path is P, the creation of those symbols
-- involved at most one call to [NewPackage](P, ...).
-- To ensure consistency, use a single [Importer] for
-- all loaded packages and their dependencies.
-- For more information, see https:--github.com/golang/go/issues/57497.

---Identical
---func(types.Type, types.Type) bool
-- Identical reports whether x and y are identical types.
-- Receivers of [Signature] types are ignored.
-- 
-- Predicates such as [Identical], [Implements], and
-- [Satisfies] assume that both operands belong to a
-- consistent collection of symbols ([Object] values).
-- For example, two [Named] types can be identical only if their
-- [Named.Obj] methods return the same [TypeName] symbol.
-- A collection of symbols is consistent if, for each logical
-- package whose path is P, the creation of those symbols
-- involved at most one call to [NewPackage](P, ...).
-- To ensure consistency, use a single [Importer] for
-- all loaded packages and their dependencies.
-- For more information, see https:--github.com/golang/go/issues/57497.
---@param x types.Type|any "types.Type"
---@param y types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.Identical(x, y) end


-- IdenticalIgnoreTags reports whether x and y are identical types if tags are ignored.
-- Receivers of [Signature] types are ignored.

---IdenticalIgnoreTags
---func(types.Type, types.Type) bool
-- IdenticalIgnoreTags reports whether x and y are identical types if tags are ignored.
-- Receivers of [Signature] types are ignored.
---@param x types.Type|any "types.Type"
---@param y types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.IdenticalIgnoreTags(x, y) end


-- Implements reports whether type V implements interface T.
-- 
-- The behavior of Implements is unspecified if V is Typ[Invalid] or an uninstantiated
-- generic type.

---Implements
---func(types.Type, *types.Interface) bool
-- Implements reports whether type V implements interface T.
-- 
-- The behavior of Implements is unspecified if V is Typ[Invalid] or an uninstantiated
-- generic type.
---@param V types.Type|any "types.Type"
---@param T types.Interface|any "*types.Interface"
---@return boolean|any r1 "bool"
function types.Implements(V, T) end


-- Instantiate instantiates the type orig with the given type arguments targs.
-- orig must be an *Alias, *Named, or *Signature type. If there is no error,
-- the resulting Type is an instantiated type of the same kind (*Alias, *Named
-- or *Signature, respectively).
-- 
-- Methods attached to a *Named type are also instantiated, and associated with
-- a new *Func that has the same position as the original method, but nil function
-- scope.
-- 
-- If ctxt is non-nil, it may be used to de-duplicate the instance against
-- previous instances with the same identity. As a special case, generic
-- *Signature origin types are only considered identical if they are pointer
-- equivalent, so that instantiating distinct (but possibly identical)
-- signatures will yield different instances. The use of a shared context does
-- not guarantee that identical instances are deduplicated in all cases.
-- 
-- If validate is set, Instantiate verifies that the number of type arguments
-- and parameters match, and that the type arguments satisfy their respective
-- type constraints. If verification fails, the resulting error may wrap an
-- *ArgumentError indicating which type argument did not satisfy its type parameter
-- constraint, and why.
-- 
-- If validate is not set, Instantiate does not verify the type argument count
-- or whether the type arguments satisfy their constraints. Instantiate is
-- guaranteed to not return an error, but may panic. Specifically, for
-- *Signature types, Instantiate will panic immediately if the type argument
-- count is incorrect; for *Named types, a panic may occur later inside the
-- *Named API.

---Instantiate
---func(*types.Context, types.Type, []types.Type, bool) (types.Type, error)
-- Instantiate instantiates the type orig with the given type arguments targs.
-- orig must be an *Alias, *Named, or *Signature type. If there is no error,
-- the resulting Type is an instantiated type of the same kind (*Alias, *Named
-- or *Signature, respectively).
-- 
-- Methods attached to a *Named type are also instantiated, and associated with
-- a new *Func that has the same position as the original method, but nil function
-- scope.
-- 
-- If ctxt is non-nil, it may be used to de-duplicate the instance against
-- previous instances with the same identity. As a special case, generic
-- *Signature origin types are only considered identical if they are pointer
-- equivalent, so that instantiating distinct (but possibly identical)
-- signatures will yield different instances. The use of a shared context does
-- not guarantee that identical instances are deduplicated in all cases.
-- 
-- If validate is set, Instantiate verifies that the number of type arguments
-- and parameters match, and that the type arguments satisfy their respective
-- type constraints. If verification fails, the resulting error may wrap an
-- *ArgumentError indicating which type argument did not satisfy its type parameter
-- constraint, and why.
-- 
-- If validate is not set, Instantiate does not verify the type argument count
-- or whether the type arguments satisfy their constraints. Instantiate is
-- guaranteed to not return an error, but may panic. Specifically, for
-- *Signature types, Instantiate will panic immediately if the type argument
-- count is incorrect; for *Named types, a panic may occur later inside the
-- *Named API.
---@param ctxt types.Context|any "*types.Context"
---@param orig types.Type|any "types.Type"
---@param targs types.Type[]|any "[]types.Type"
---@param validate boolean|any "bool"
---@return types.Type|any r1 "types.Type"
---@return string|nil|any r2 "error"
function types.Instantiate(ctxt, orig, targs, validate) end


-- IsInterface reports whether t is an interface type.

---IsInterface
---func(types.Type) bool
-- IsInterface reports whether t is an interface type.
---@param t types.Type|any "types.Type"
---@return boolean|any r1 "bool"
function types.IsInterface(t) end


-- LookupFieldOrMethod looks up a field or method with given package and name
-- in T and returns the corresponding *Var or *Func, an index sequence, and a
-- bool indicating if there were any pointer indirections on the path to the
-- field or method. If addressable is set, T is the type of an addressable
-- variable (only matters for method lookups). T must not be nil.
-- 
-- The last index entry is the field or method index in the (possibly embedded)
-- type where the entry was found, either:
-- 
--  1. the list of declared methods of a named type; or
--  2. the list of all methods (method set) of an interface type; or
--  3. the list of fields of a struct type.
-- 
-- The earlier index entries are the indices of the embedded struct fields
-- traversed to get to the found entry, starting at depth 0.
-- 
-- If no entry is found, a nil object is returned. In this case, the returned
-- index and indirect values have the following meaning:
-- 
--   - If index != nil, the index sequence points to an ambiguous entry
--     (the same name appeared more than once at the same embedding level).
-- 
--   - If indirect is set, a method with a pointer receiver type was found
--     but there was no pointer on the path from the actual receiver type to
--     the method's formal receiver base type, nor was the receiver addressable.

---LookupFieldOrMethod
---func(types.Type, bool, *types.Package, string) (types.Object, []int, bool)
-- LookupFieldOrMethod looks up a field or method with given package and name
-- in T and returns the corresponding *Var or *Func, an index sequence, and a
-- bool indicating if there were any pointer indirections on the path to the
-- field or method. If addressable is set, T is the type of an addressable
-- variable (only matters for method lookups). T must not be nil.
-- 
-- The last index entry is the field or method index in the (possibly embedded)
-- type where the entry was found, either:
-- 
--  1. the list of declared methods of a named type; or
--  2. the list of all methods (method set) of an interface type; or
--  3. the list of fields of a struct type.
-- 
-- The earlier index entries are the indices of the embedded struct fields
-- traversed to get to the found entry, starting at depth 0.
-- 
-- If no entry is found, a nil object is returned. In this case, the returned
-- index and indirect values have the following meaning:
-- 
--   - If index != nil, the index sequence points to an ambiguous entry
--     (the same name appeared more than once at the same embedding level).
-- 
--   - If indirect is set, a method with a pointer receiver type was found
--     but there was no pointer on the path from the actual receiver type to
--     the method's formal receiver base type, nor was the receiver addressable.
---@param T types.Type|any "types.Type"
---@param addressable boolean|any "bool"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@return types.Object|any obj "types.Object"
---@return int[]|any index "[]int"
---@return boolean|any indirect "bool"
function types.LookupFieldOrMethod(T, addressable, pkg, name) end


-- MissingMethod returns (nil, false) if V implements T, otherwise it
-- returns a missing method required by T and whether it is missing or
-- just has the wrong type: either a pointer receiver or wrong signature.
-- 
-- For non-interface types V, or if static is set, V implements T if all
-- methods of T are present in V. Otherwise (V is an interface and static
-- is not set), MissingMethod only checks that methods of T which are also
-- present in V have matching types (e.g., for a type assertion x.(T) where
-- x is of interface type V).

---MissingMethod
---func(types.Type, *types.Interface, bool) (*types.Func, bool)
-- MissingMethod returns (nil, false) if V implements T, otherwise it
-- returns a missing method required by T and whether it is missing or
-- just has the wrong type: either a pointer receiver or wrong signature.
-- 
-- For non-interface types V, or if static is set, V implements T if all
-- methods of T are present in V. Otherwise (V is an interface and static
-- is not set), MissingMethod only checks that methods of T which are also
-- present in V have matching types (e.g., for a type assertion x.(T) where
-- x is of interface type V).
---@param V types.Type|any "types.Type"
---@param T types.Interface|any "*types.Interface"
---@param static boolean|any "bool"
---@return types.Func|any method "*types.Func"
---@return boolean|any wrongType "bool"
function types.MissingMethod(V, T, static) end


-- NewAlias creates a new Alias type with the given type name and rhs.
-- rhs must not be nil.

---NewAlias
---func(*types.TypeName, types.Type) *types.Alias
-- NewAlias creates a new Alias type with the given type name and rhs.
-- rhs must not be nil.
---@param obj types.TypeName|any "*types.TypeName"
---@param rhs types.Type|any "types.Type"
---@return types.Alias|any r1 "*types.Alias"
function types.NewAlias(obj, rhs) end


-- NewArray returns a new array type for the given element type and length.
-- A negative length indicates an unknown length.

---NewArray
---func(types.Type, int64) *types.Array
-- NewArray returns a new array type for the given element type and length.
-- A negative length indicates an unknown length.
---@param elem types.Type|any "types.Type"
---@param len number|any "int64"
---@return types.Array|any r1 "*types.Array"
function types.NewArray(elem, len) end


-- NewChan returns a new channel type for the given direction and element type.

---NewChan
---func(types.ChanDir, types.Type) *types.Chan
-- NewChan returns a new channel type for the given direction and element type.
---@param dir number|any "types.ChanDir"
---@param elem types.Type|any "types.Type"
---@return types.Chan|any r1 "*types.Chan"
function types.NewChan(dir, elem) end


-- NewChecker returns a new [Checker] instance for a given package.
-- [Package] files may be added incrementally via checker.Files.

---NewChecker
---func(*types.Config, *token.FileSet, *types.Package, *types.Info) *types.Checker
-- NewChecker returns a new [Checker] instance for a given package.
-- [Package] files may be added incrementally via checker.Files.
---@param conf types.Config|any "*types.Config"
---@param fset token.FileSet|any "*token.FileSet"
---@param pkg types.Package|any "*types.Package"
---@param info types.Info|any "*types.Info"
---@return types.Checker|any r1 "*types.Checker"
function types.NewChecker(conf, fset, pkg, info) end


-- NewConst returns a new constant with value val.
-- The remaining arguments set the attributes found with all Objects.

---NewConst
---func(token.Pos, *types.Package, string, types.Type, constant.Value) *types.Const
-- NewConst returns a new constant with value val.
-- The remaining arguments set the attributes found with all Objects.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param typ types.Type|any "types.Type"
---@param val constant.Value|any "constant.Value"
---@return types.Const|any r1 "*types.Const"
function types.NewConst(pos, pkg, name, typ, val) end


-- NewContext creates a new Context.

---NewContext
---func() *types.Context
-- NewContext creates a new Context.
---@return types.Context|any r1 "*types.Context"
function types.NewContext() end


-- NewField returns a new variable representing a struct field.
-- For embedded fields, the name is the unqualified type name
-- under which the field is accessible.

---NewField
---func(token.Pos, *types.Package, string, types.Type, bool) *types.Var
-- NewField returns a new variable representing a struct field.
-- For embedded fields, the name is the unqualified type name
-- under which the field is accessible.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param typ types.Type|any "types.Type"
---@param embedded boolean|any "bool"
---@return types.Var|any r1 "*types.Var"
function types.NewField(pos, pkg, name, typ, embedded) end


-- NewFunc returns a new function with the given signature, representing
-- the function's type.

---NewFunc
---func(token.Pos, *types.Package, string, *types.Signature) *types.Func
-- NewFunc returns a new function with the given signature, representing
-- the function's type.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param sig types.Signature|any "*types.Signature"
---@return types.Func|any r1 "*types.Func"
function types.NewFunc(pos, pkg, name, sig) end


-- NewInterface returns a new interface for the given methods and embedded types.
-- NewInterface takes ownership of the provided methods and may modify their types
-- by setting missing receivers.
-- 
-- Deprecated: Use NewInterfaceType instead which allows arbitrary embedded types.

---NewInterface
---func([]*types.Func, []*types.Named) *types.Interface
-- NewInterface returns a new interface for the given methods and embedded types.
-- NewInterface takes ownership of the provided methods and may modify their types
-- by setting missing receivers.
-- 
-- Deprecated: Use NewInterfaceType instead which allows arbitrary embedded types.
---@param methods types.Func[]|any "[]*types.Func"
---@param embeddeds types.Named[]|any "[]*types.Named"
---@return types.Interface|any r1 "*types.Interface"
function types.NewInterface(methods, embeddeds) end


-- NewInterfaceType returns a new interface for the given methods and embedded
-- types. NewInterfaceType takes ownership of the provided methods and may
-- modify their types by setting missing receivers.
-- 
-- To avoid race conditions, the interface's type set should be computed before
-- concurrent use of the interface, by explicitly calling Complete.

---NewInterfaceType
---func([]*types.Func, []types.Type) *types.Interface
-- NewInterfaceType returns a new interface for the given methods and embedded
-- types. NewInterfaceType takes ownership of the provided methods and may
-- modify their types by setting missing receivers.
-- 
-- To avoid race conditions, the interface's type set should be computed before
-- concurrent use of the interface, by explicitly calling Complete.
---@param methods types.Func[]|any "[]*types.Func"
---@param embeddeds types.Type[]|any "[]types.Type"
---@return types.Interface|any r1 "*types.Interface"
function types.NewInterfaceType(methods, embeddeds) end


-- NewLabel returns a new label.

---NewLabel
---func(token.Pos, *types.Package, string) *types.Label
-- NewLabel returns a new label.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@return types.Label|any r1 "*types.Label"
function types.NewLabel(pos, pkg, name) end


-- NewMap returns a new map for the given key and element types.

---NewMap
---func(types.Type, types.Type) *types.Map
-- NewMap returns a new map for the given key and element types.
---@param key types.Type|any "types.Type"
---@param elem types.Type|any "types.Type"
---@return types.Map|any r1 "*types.Map"
function types.NewMap(key, elem) end


-- NewMethodSet returns the method set for the given type T.
-- It always returns a non-nil method set, even if it is empty.

---NewMethodSet
---func(types.Type) *types.MethodSet
-- NewMethodSet returns the method set for the given type T.
-- It always returns a non-nil method set, even if it is empty.
---@param T types.Type|any "types.Type"
---@return types.MethodSet|any r1 "*types.MethodSet"
function types.NewMethodSet(T) end


-- NewNamed returns a new named type for the given type name, underlying type, and associated methods.
-- If the given type name obj doesn't have a type yet, its type is set to the returned named type.
-- The underlying type must not be a *Named.

---NewNamed
---func(*types.TypeName, types.Type, []*types.Func) *types.Named
-- NewNamed returns a new named type for the given type name, underlying type, and associated methods.
-- If the given type name obj doesn't have a type yet, its type is set to the returned named type.
-- The underlying type must not be a *Named.
---@param obj types.TypeName|any "*types.TypeName"
---@param underlying types.Type|any "types.Type"
---@param methods types.Func[]|any "[]*types.Func"
---@return types.Named|any r1 "*types.Named"
function types.NewNamed(obj, underlying, methods) end


-- NewPackage returns a new Package for the given package path and name.
-- The package is not complete and contains no explicit imports.

---NewPackage
---func(string, string) *types.Package
-- NewPackage returns a new Package for the given package path and name.
-- The package is not complete and contains no explicit imports.
---@param path string|any "string"
---@param name string|any "string"
---@return types.Package|any r1 "*types.Package"
function types.NewPackage(path, name) end


-- NewParam returns a new variable representing a function parameter.

---NewParam
---func(token.Pos, *types.Package, string, types.Type) *types.Var
-- NewParam returns a new variable representing a function parameter.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param typ types.Type|any "types.Type"
---@return types.Var|any r1 "*types.Var"
function types.NewParam(pos, pkg, name, typ) end


-- NewPkgName returns a new PkgName object representing an imported package.
-- The remaining arguments set the attributes found with all Objects.

---NewPkgName
---func(token.Pos, *types.Package, string, *types.Package) *types.PkgName
-- NewPkgName returns a new PkgName object representing an imported package.
-- The remaining arguments set the attributes found with all Objects.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param imported types.Package|any "*types.Package"
---@return types.PkgName|any r1 "*types.PkgName"
function types.NewPkgName(pos, pkg, name, imported) end


-- NewPointer returns a new pointer type for the given element (base) type.

---NewPointer
---func(types.Type) *types.Pointer
-- NewPointer returns a new pointer type for the given element (base) type.
---@param elem types.Type|any "types.Type"
---@return types.Pointer|any r1 "*types.Pointer"
function types.NewPointer(elem) end


-- NewScope returns a new, empty scope contained in the given parent
-- scope, if any. The comment is for debugging only.

---NewScope
---func(*types.Scope, token.Pos, token.Pos, string) *types.Scope
-- NewScope returns a new, empty scope contained in the given parent
-- scope, if any. The comment is for debugging only.
---@param parent types.Scope|any "*types.Scope"
---@param pos number|any "token.Pos"
---@param _end number|any "token.Pos"
---@param comment string|any "string"
---@return types.Scope|any r1 "*types.Scope"
function types.NewScope(parent, pos, _end, comment) end


-- NewSignature returns a new function type for the given receiver, parameters,
-- and results, either of which may be nil. If variadic is set, the function
-- is variadic, it must have at least one parameter, and the last parameter
-- must be of unnamed slice type.
-- 
-- Deprecated: Use [NewSignatureType] instead which allows for type parameters.

---NewSignature
---func(*types.Var, *types.Tuple, *types.Tuple, bool) *types.Signature
-- NewSignature returns a new function type for the given receiver, parameters,
-- and results, either of which may be nil. If variadic is set, the function
-- is variadic, it must have at least one parameter, and the last parameter
-- must be of unnamed slice type.
-- 
-- Deprecated: Use [NewSignatureType] instead which allows for type parameters.
---@param recv types.Var|any "*types.Var"
---@param params types.Tuple|any "*types.Tuple"
---@param results types.Tuple|any "*types.Tuple"
---@param variadic boolean|any "bool"
---@return types.Signature|any r1 "*types.Signature"
function types.NewSignature(recv, params, results, variadic) end


-- NewSignatureType creates a new function type for the given receiver,
-- receiver type parameters, type parameters, parameters, and results. If
-- variadic is set, params must hold at least one parameter and the last
-- parameter's core type must be of unnamed slice or bytestring type.
-- If recv is non-nil, typeParams must be empty. If recvTypeParams is
-- non-empty, recv must be non-nil.

---NewSignatureType
---func(*types.Var, []*types.TypeParam, []*types.TypeParam, *types.Tuple, *types.Tuple, bool) *types.Signature
-- NewSignatureType creates a new function type for the given receiver,
-- receiver type parameters, type parameters, parameters, and results. If
-- variadic is set, params must hold at least one parameter and the last
-- parameter's core type must be of unnamed slice or bytestring type.
-- If recv is non-nil, typeParams must be empty. If recvTypeParams is
-- non-empty, recv must be non-nil.
---@param recv types.Var|any "*types.Var"
---@param recvTypeParams types.TypeParam[]|any "[]*types.TypeParam"
---@param typeParams types.TypeParam[]|any "[]*types.TypeParam"
---@param params types.Tuple|any "*types.Tuple"
---@param results types.Tuple|any "*types.Tuple"
---@param variadic boolean|any "bool"
---@return types.Signature|any r1 "*types.Signature"
function types.NewSignatureType(recv, recvTypeParams, typeParams, params, results, variadic) end


-- NewSlice returns a new slice type for the given element type.

---NewSlice
---func(types.Type) *types.Slice
-- NewSlice returns a new slice type for the given element type.
---@param elem types.Type|any "types.Type"
---@return types.Slice|any r1 "*types.Slice"
function types.NewSlice(elem) end


-- NewStruct returns a new struct with the given fields and corresponding field tags.
-- If a field with index i has a tag, tags[i] must be that tag, but len(tags) may be
-- only as long as required to hold the tag with the largest index i. Consequently,
-- if no field has a tag, tags may be nil.

---NewStruct
---func([]*types.Var, []string) *types.Struct
-- NewStruct returns a new struct with the given fields and corresponding field tags.
-- If a field with index i has a tag, tags[i] must be that tag, but len(tags) may be
-- only as long as required to hold the tag with the largest index i. Consequently,
-- if no field has a tag, tags may be nil.
---@param fields types.Var[]|any "[]*types.Var"
---@param tags string[]|any "[]string"
---@return types.Struct|any r1 "*types.Struct"
function types.NewStruct(fields, tags) end


-- NewTerm returns a new union term.

---NewTerm
---func(bool, types.Type) *types.Term
-- NewTerm returns a new union term.
---@param tilde boolean|any "bool"
---@param typ types.Type|any "types.Type"
---@return types.Term|any r1 "*types.Term"
function types.NewTerm(tilde, typ) end


-- NewTuple returns a new tuple for the given variables.

---NewTuple
---func(...*types.Var) *types.Tuple
-- NewTuple returns a new tuple for the given variables.
---@param ... types.Var|any "[]*types.Var"
---@return types.Tuple|any r1 "*types.Tuple"
function types.NewTuple(...) end


-- NewTypeName returns a new type name denoting the given typ.
-- The remaining arguments set the attributes found with all Objects.
-- 
-- The typ argument may be a defined (Named) type or an alias type.
-- It may also be nil such that the returned TypeName can be used as
-- argument for NewNamed, which will set the TypeName's type as a side-
-- effect.

---NewTypeName
---func(token.Pos, *types.Package, string, types.Type) *types.TypeName
-- NewTypeName returns a new type name denoting the given typ.
-- The remaining arguments set the attributes found with all Objects.
-- 
-- The typ argument may be a defined (Named) type or an alias type.
-- It may also be nil such that the returned TypeName can be used as
-- argument for NewNamed, which will set the TypeName's type as a side-
-- effect.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param typ types.Type|any "types.Type"
---@return types.TypeName|any r1 "*types.TypeName"
function types.NewTypeName(pos, pkg, name, typ) end


-- NewTypeParam returns a new TypeParam. Type parameters may be set on a Named
-- type by calling SetTypeParams. Setting a type parameter on more than one type
-- will result in a panic.
-- 
-- The constraint argument can be nil, and set later via SetConstraint. If the
-- constraint is non-nil, it must be fully defined.

---NewTypeParam
---func(*types.TypeName, types.Type) *types.TypeParam
-- NewTypeParam returns a new TypeParam. Type parameters may be set on a Named
-- type by calling SetTypeParams. Setting a type parameter on more than one type
-- will result in a panic.
-- 
-- The constraint argument can be nil, and set later via SetConstraint. If the
-- constraint is non-nil, it must be fully defined.
---@param obj types.TypeName|any "*types.TypeName"
---@param constraint types.Type|any "types.Type"
---@return types.TypeParam|any r1 "*types.TypeParam"
function types.NewTypeParam(obj, constraint) end


-- NewUnion returns a new [Union] type with the given terms.
-- It is an error to create an empty union; they are syntactically not possible.

---NewUnion
---func([]*types.Term) *types.Union
-- NewUnion returns a new [Union] type with the given terms.
-- It is an error to create an empty union; they are syntactically not possible.
---@param terms types.Term[]|any "[]*types.Term"
---@return types.Union|any r1 "*types.Union"
function types.NewUnion(terms) end


-- NewVar returns a new variable.
-- The arguments set the attributes found with all Objects.

---NewVar
---func(token.Pos, *types.Package, string, types.Type) *types.Var
-- NewVar returns a new variable.
-- The arguments set the attributes found with all Objects.
---@param pos number|any "token.Pos"
---@param pkg types.Package|any "*types.Package"
---@param name string|any "string"
---@param typ types.Type|any "types.Type"
---@return types.Var|any r1 "*types.Var"
function types.NewVar(pos, pkg, name, typ) end


-- ObjectString returns the string form of obj.
-- The Qualifier controls the printing of
-- package-level objects, and may be nil.

---ObjectString
---func(types.Object, types.Qualifier) string
-- ObjectString returns the string form of obj.
-- The Qualifier controls the printing of
-- package-level objects, and may be nil.
---@param obj types.Object|any "types.Object"
---@param qf types.Qualifier|any "types.Qualifier"
---@return string|any r1 "string"
function types.ObjectString(obj, qf) end


-- RelativeTo returns a [Qualifier] that fully qualifies members of
-- all packages other than pkg.

---RelativeTo
---func(*types.Package) types.Qualifier
-- RelativeTo returns a [Qualifier] that fully qualifies members of
-- all packages other than pkg.
---@param pkg types.Package|any "*types.Package"
---@return types.Qualifier|any r1 "types.Qualifier"
function types.RelativeTo(pkg) end


-- Satisfies reports whether type V satisfies the constraint T.
-- 
-- The behavior of Satisfies is unspecified if V is Typ[Invalid] or an uninstantiated
-- generic type.

---Satisfies
---func(types.Type, *types.Interface) bool
-- Satisfies reports whether type V satisfies the constraint T.
-- 
-- The behavior of Satisfies is unspecified if V is Typ[Invalid] or an uninstantiated
-- generic type.
---@param V types.Type|any "types.Type"
---@param T types.Interface|any "*types.Interface"
---@return boolean|any r1 "bool"
function types.Satisfies(V, T) end


-- SelectionString returns the string form of s.
-- The Qualifier controls the printing of
-- package-level objects, and may be nil.
-- 
-- Examples:
-- 
-- 	"field (T) f int"
-- 	"method (T) f(X) Y"
-- 	"method expr (T) f(X) Y"

---SelectionString
---func(*types.Selection, types.Qualifier) string
-- SelectionString returns the string form of s.
-- The Qualifier controls the printing of
-- package-level objects, and may be nil.
-- 
-- Examples:
-- 
-- 	"field (T) f int"
-- 	"method (T) f(X) Y"
-- 	"method expr (T) f(X) Y"
---@param s types.Selection|any "*types.Selection"
---@param qf types.Qualifier|any "types.Qualifier"
---@return string|any r1 "string"
function types.SelectionString(s, qf) end


-- SizesFor returns the Sizes used by a compiler for an architecture.
-- The result is nil if a compiler/architecture pair is not known.
-- 
-- Supported architectures for compiler "gc":
-- "386", "amd64", "amd64p32", "arm", "arm64", "loong64", "mips", "mipsle",
-- "mips64", "mips64le", "ppc64", "ppc64le", "riscv64", "s390x", "sparc64", "wasm".

---SizesFor
---func(string, string) types.Sizes
-- SizesFor returns the Sizes used by a compiler for an architecture.
-- The result is nil if a compiler/architecture pair is not known.
-- 
-- Supported architectures for compiler "gc":
-- "386", "amd64", "amd64p32", "arm", "arm64", "loong64", "mips", "mipsle",
-- "mips64", "mips64le", "ppc64", "ppc64le", "riscv64", "s390x", "sparc64", "wasm".
---@param compiler string|any "string"
---@param arch string|any "string"
---@return types.Sizes|any r1 "types.Sizes"
function types.SizesFor(compiler, arch) end


-- TypeString returns the string representation of typ.
-- The [Qualifier] controls the printing of
-- package-level objects, and may be nil.

---TypeString
---func(types.Type, types.Qualifier) string
-- TypeString returns the string representation of typ.
-- The [Qualifier] controls the printing of
-- package-level objects, and may be nil.
---@param typ types.Type|any "types.Type"
---@param qf types.Qualifier|any "types.Qualifier"
---@return string|any r1 "string"
function types.TypeString(typ, qf) end


-- Unalias returns t if it is not an alias type;
-- otherwise it follows t's alias chain until it
-- reaches a non-alias type which is then returned.
-- Consequently, the result is never an alias type.

---Unalias
---func(types.Type) types.Type
-- Unalias returns t if it is not an alias type;
-- otherwise it follows t's alias chain until it
-- reaches a non-alias type which is then returned.
-- Consequently, the result is never an alias type.
---@param t types.Type|any "types.Type"
---@return types.Type|any r1 "types.Type"
function types.Unalias(t) end


-- WriteExpr writes the (possibly shortened) string representation for x to buf.
-- Shortened representations are suitable for user interfaces but may not
-- necessarily follow Go syntax.

---WriteExpr
---func(*bytes.Buffer, ast.Expr)
-- WriteExpr writes the (possibly shortened) string representation for x to buf.
-- Shortened representations are suitable for user interfaces but may not
-- necessarily follow Go syntax.
---@param buf bytes.Buffer|any "*bytes.Buffer"
---@param x ast.Expr|any "ast.Expr"
function types.WriteExpr(buf, x) end


-- WriteSignature writes the representation of the signature sig to buf,
-- without a leading "func" keyword. The [Qualifier] controls the printing
-- of package-level objects, and may be nil.

---WriteSignature
---func(*bytes.Buffer, *types.Signature, types.Qualifier)
-- WriteSignature writes the representation of the signature sig to buf,
-- without a leading "func" keyword. The [Qualifier] controls the printing
-- of package-level objects, and may be nil.
---@param buf bytes.Buffer|any "*bytes.Buffer"
---@param sig types.Signature|any "*types.Signature"
---@param qf types.Qualifier|any "types.Qualifier"
function types.WriteSignature(buf, sig, qf) end


-- WriteType writes the string representation of typ to buf.
-- The [Qualifier] controls the printing of
-- package-level objects, and may be nil.

---WriteType
---func(*bytes.Buffer, types.Type, types.Qualifier)
-- WriteType writes the string representation of typ to buf.
-- The [Qualifier] controls the printing of
-- package-level objects, and may be nil.
---@param buf bytes.Buffer|any "*bytes.Buffer"
---@param typ types.Type|any "types.Type"
---@param qf types.Qualifier|any "types.Qualifier"
function types.WriteType(buf, typ, qf) end


---Typ
---[]*types.Basic
-- Typ contains the predeclared *Basic types indexed by their
-- corresponding BasicKind.
-- 
-- The *Basic type for Typ[Byte] will have the name "uint8".
-- Use Universe.Lookup("byte").Type() to obtain the specific
-- alias basic type named "byte" (and analogous for "rune").
---@type types.Basic[]|any
types.Typ = nil

---Universe
---*types.Scope
-- The Universe scope contains all predeclared objects of Go.
-- It is the outermost scope of any chain of nested scopes.
---@type types.Scope|any
types.Universe = nil

---Unsafe
---*types.Package
-- The Unsafe package is the package returned by an importer
-- for the import path "unsafe".
---@type types.Package|any
types.Unsafe = nil

---Bool
---types.BasicKind
-- predeclared types
---@type number|any
types.Bool = nil

---Byte
---types.BasicKind
-- aliases
---@type number|any
types.Byte = nil

---Complex128
---types.BasicKind
---@type number|any
types.Complex128 = nil

---Complex64
---types.BasicKind
---@type number|any
types.Complex64 = nil

---FieldVal
---types.SelectionKind
---@type number|any
types.FieldVal = nil

---Float32
---types.BasicKind
---@type number|any
types.Float32 = nil

---Float64
---types.BasicKind
---@type number|any
types.Float64 = nil

---Int
---types.BasicKind
---@type number|any
types.Int = nil

---Int16
---types.BasicKind
---@type number|any
types.Int16 = nil

---Int32
---types.BasicKind
---@type number|any
types.Int32 = nil

---Int64
---types.BasicKind
---@type number|any
types.Int64 = nil

---Int8
---types.BasicKind
---@type number|any
types.Int8 = nil

---Invalid
---types.BasicKind
---@type number|any
types.Invalid = nil

---IsBoolean
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsBoolean = nil

---IsComplex
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsComplex = nil

---IsConstType
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsConstType = nil

---IsFloat
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsFloat = nil

---IsInteger
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsInteger = nil

---IsNumeric
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsNumeric = nil

---IsOrdered
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsOrdered = nil

---IsString
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsString = nil

---IsUnsigned
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsUnsigned = nil

---IsUntyped
---types.BasicInfo
-- Properties of basic types.
---@type number|any
types.IsUntyped = nil

---MethodExpr
---types.SelectionKind
---@type number|any
types.MethodExpr = nil

---MethodVal
---types.SelectionKind
---@type number|any
types.MethodVal = nil

---RecvOnly
---types.ChanDir
-- The direction of a channel is indicated by one of these constants.
---@type number|any
types.RecvOnly = nil

---Rune
---types.BasicKind
---@type number|any
types.Rune = nil

---SendOnly
---types.ChanDir
-- The direction of a channel is indicated by one of these constants.
---@type number|any
types.SendOnly = nil

---SendRecv
---types.ChanDir
-- The direction of a channel is indicated by one of these constants.
---@type number|any
types.SendRecv = nil

---String
---types.BasicKind
---@type number|any
types.String = nil

---Uint
---types.BasicKind
---@type number|any
types.Uint = nil

---Uint16
---types.BasicKind
---@type number|any
types.Uint16 = nil

---Uint32
---types.BasicKind
---@type number|any
types.Uint32 = nil

---Uint64
---types.BasicKind
---@type number|any
types.Uint64 = nil

---Uint8
---types.BasicKind
---@type number|any
types.Uint8 = nil

---Uintptr
---types.BasicKind
---@type number|any
types.Uintptr = nil

---UnsafePointer
---types.BasicKind
---@type number|any
types.UnsafePointer = nil

---UntypedBool
---types.BasicKind
-- types for untyped values
---@type number|any
types.UntypedBool = nil

---UntypedComplex
---types.BasicKind
---@type number|any
types.UntypedComplex = nil

---UntypedFloat
---types.BasicKind
---@type number|any
types.UntypedFloat = nil

---UntypedInt
---types.BasicKind
---@type number|any
types.UntypedInt = nil

---UntypedNil
---types.BasicKind
---@type number|any
types.UntypedNil = nil

---UntypedRune
---types.BasicKind
---@type number|any
types.UntypedRune = nil

---UntypedString
---types.BasicKind
---@type number|any
types.UntypedString = nil


return types