---@meta

error("DO NOT REQUIRE THIS FILE")


---@class parser
parser = {}

-- A Mode value is a set of flags (or 0).
-- They control the amount of source code parsed and other optional
-- parser functionality.
---@class parser.Mode
local Mode = {}
parser.Mode = Mode

---check Type "*parser.Mode"
---@param value? any
---@return boolean
function Mode.Check(value) end

---create Go "parser.Mode"
---@param value? any
---@return parser.Mode|any "*parser.Mode"
function Mode.New(value) end

---create Go "parser.Mode"
---@param value? table|any
---@return parser.Mode|any "*parser.Mode"
function Mode.NewFromTable(value) end

---create Go "parser.Mode"
---@param value? string|any
---@return parser.Mode|any "*parser.Mode"
function Mode.NewFromJson(value) end

---create Go "parser.Mode"
---@param value? userdata|any
---@return parser.Mode|any "*parser.Mode"
function Mode.NewFromUserData(value) end


-- ParseDir calls [ParseFile] for all files with names ending in ".go" in the
-- directory specified by path and returns a map of package name -> package
-- AST with all the packages found.
-- 
-- If filter != nil, only the files with [fs.FileInfo] entries passing through
-- the filter (and ending in ".go") are considered. The mode bits are passed
-- to [ParseFile] unchanged. Position information is recorded in fset, which
-- must not be nil.
-- 
-- If the directory couldn't be read, a nil map and the respective error are
-- returned. If a parse error occurred, a non-nil but incomplete map and the
-- first error encountered are returned.

---ParseDir
---func(*token.FileSet, string, func(fs.FileInfo) bool, parser.Mode) (map[string]*ast.Package, error)
-- ParseDir calls [ParseFile] for all files with names ending in ".go" in the
-- directory specified by path and returns a map of package name -> package
-- AST with all the packages found.
-- 
-- If filter != nil, only the files with [fs.FileInfo] entries passing through
-- the filter (and ending in ".go") are considered. The mode bits are passed
-- to [ParseFile] unchanged. Position information is recorded in fset, which
-- must not be nil.
-- 
-- If the directory couldn't be read, a nil map and the respective error are
-- returned. If a parse error occurred, a non-nil but incomplete map and the
-- first error encountered are returned.
---@param fset token.FileSet|any "*token.FileSet"
---@param path string|any "string"
---@param filter function|any "func(fs.FileInfo) bool"
---@param mode number|any "parser.Mode"
---@return table|any pkgs "map[string]*ast.Package"
---@return string|nil|any first "error"
function parser.ParseDir(fset, path, filter, mode) end


-- ParseExpr is a convenience function for obtaining the AST of an expression x.
-- The position information recorded in the AST is undefined. The filename used
-- in error messages is the empty string.
-- 
-- If syntax errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors are
-- returned via a scanner.ErrorList which is sorted by source position.

---ParseExpr
---func(string) (ast.Expr, error)
-- ParseExpr is a convenience function for obtaining the AST of an expression x.
-- The position information recorded in the AST is undefined. The filename used
-- in error messages is the empty string.
-- 
-- If syntax errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors are
-- returned via a scanner.ErrorList which is sorted by source position.
---@param x string|any "string"
---@return ast.Expr|any r1 "ast.Expr"
---@return string|nil|any r2 "error"
function parser.ParseExpr(x) end


-- ParseExprFrom is a convenience function for parsing an expression.
-- The arguments have the same meaning as for [ParseFile], but the source must
-- be a valid Go (type or value) expression. Specifically, fset must not
-- be nil.
-- 
-- If the source couldn't be read, the returned AST is nil and the error
-- indicates the specific failure. If the source was read but syntax
-- errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors
-- are returned via a scanner.ErrorList which is sorted by source position.

---ParseExprFrom
---func(*token.FileSet, string, any, parser.Mode) (ast.Expr, error)
-- ParseExprFrom is a convenience function for parsing an expression.
-- The arguments have the same meaning as for [ParseFile], but the source must
-- be a valid Go (type or value) expression. Specifically, fset must not
-- be nil.
-- 
-- If the source couldn't be read, the returned AST is nil and the error
-- indicates the specific failure. If the source was read but syntax
-- errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors
-- are returned via a scanner.ErrorList which is sorted by source position.
---@param fset token.FileSet|any "*token.FileSet"
---@param filename string|any "string"
---@param src any|any "any"
---@param mode number|any "parser.Mode"
---@return ast.Expr|any expr "ast.Expr"
---@return string|nil|any err "error"
function parser.ParseExprFrom(fset, filename, src, mode) end


-- ParseFile parses the source code of a single Go source file and returns
-- the corresponding [ast.File] node. The source code may be provided via
-- the filename of the source file, or via the src parameter.
-- 
-- If src != nil, ParseFile parses the source from src and the filename is
-- only used when recording position information. The type of the argument
-- for the src parameter must be string, []byte, or [io.Reader].
-- If src == nil, ParseFile parses the file specified by filename.
-- 
-- The mode parameter controls the amount of source text parsed and
-- other optional parser functionality. If the [SkipObjectResolution]
-- mode bit is set (recommended), the object resolution phase of
-- parsing will be skipped, causing File.Scope, File.Unresolved, and
-- all Ident.Obj fields to be nil. Those fields are deprecated; see
-- [ast.Object] for details.
-- 
-- Position information is recorded in the file set fset, which must not be
-- nil.
-- 
-- If the source couldn't be read, the returned AST is nil and the error
-- indicates the specific failure. If the source was read but syntax
-- errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors
-- are returned via a scanner.ErrorList which is sorted by source position.

---ParseFile
---func(*token.FileSet, string, any, parser.Mode) (*ast.File, error)
-- ParseFile parses the source code of a single Go source file and returns
-- the corresponding [ast.File] node. The source code may be provided via
-- the filename of the source file, or via the src parameter.
-- 
-- If src != nil, ParseFile parses the source from src and the filename is
-- only used when recording position information. The type of the argument
-- for the src parameter must be string, []byte, or [io.Reader].
-- If src == nil, ParseFile parses the file specified by filename.
-- 
-- The mode parameter controls the amount of source text parsed and
-- other optional parser functionality. If the [SkipObjectResolution]
-- mode bit is set (recommended), the object resolution phase of
-- parsing will be skipped, causing File.Scope, File.Unresolved, and
-- all Ident.Obj fields to be nil. Those fields are deprecated; see
-- [ast.Object] for details.
-- 
-- Position information is recorded in the file set fset, which must not be
-- nil.
-- 
-- If the source couldn't be read, the returned AST is nil and the error
-- indicates the specific failure. If the source was read but syntax
-- errors were found, the result is a partial AST (with [ast.Bad]* nodes
-- representing the fragments of erroneous source code). Multiple errors
-- are returned via a scanner.ErrorList which is sorted by source position.
---@param fset token.FileSet|any "*token.FileSet"
---@param filename string|any "string"
---@param src any|any "any"
---@param mode number|any "parser.Mode"
---@return ast.File|any f "*ast.File"
---@return string|nil|any err "error"
function parser.ParseFile(fset, filename, src, mode) end


---AllErrors
---parser.Mode
---@type number|any
parser.AllErrors = nil

---DeclarationErrors
---parser.Mode
---@type number|any
parser.DeclarationErrors = nil

---ImportsOnly
---parser.Mode
---@type number|any
parser.ImportsOnly = nil

---PackageClauseOnly
---parser.Mode
---@type number|any
parser.PackageClauseOnly = nil

---ParseComments
---parser.Mode
---@type number|any
parser.ParseComments = nil

---SkipObjectResolution
---parser.Mode
---@type number|any
parser.SkipObjectResolution = nil

---SpuriousErrors
---parser.Mode
---@type number|any
parser.SpuriousErrors = nil

---Trace
---parser.Mode
---@type number|any
parser.Trace = nil


return parser