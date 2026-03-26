---@meta

error("DO NOT REQUIRE THIS FILE")


---@class importer
importer = {}

-- A Lookup function returns a reader to access package data for
-- a given import path, or an error if no matching package is found.
---@class importer.Lookup
local Lookup = {}
importer.Lookup = Lookup

---check Type "importer.Lookup"
---@param value? any
---@return boolean
function Lookup.Check(value) end

---create Go "importer.Lookup"
---@param value? any
---@return importer.Lookup|any "importer.Lookup"
function Lookup.New(value) end

---create Go "importer.Lookup"
---@param value? table|any
---@return importer.Lookup|any "importer.Lookup"
function Lookup.NewFromTable(value) end

---create Go "importer.Lookup"
---@param value? string|any
---@return importer.Lookup|any "importer.Lookup"
function Lookup.NewFromJson(value) end

---create Go "importer.Lookup"
---@param value? userdata|any
---@return importer.Lookup|any "importer.Lookup"
function Lookup.NewFromUserData(value) end


-- Default returns an Importer for the compiler that built the running binary.
-- If available, the result implements [types.ImporterFrom].
-- 
-- Default may be convenient for use in the simplest of cases, but
-- most clients should instead use [ForCompiler], which accepts a
-- [token.FileSet] from the caller; without it, all position
-- information derived from the Importer will be incorrect and
-- misleading. See also the package documentation.

---Default
---func() types.Importer
-- Default returns an Importer for the compiler that built the running binary.
-- If available, the result implements [types.ImporterFrom].
-- 
-- Default may be convenient for use in the simplest of cases, but
-- most clients should instead use [ForCompiler], which accepts a
-- [token.FileSet] from the caller; without it, all position
-- information derived from the Importer will be incorrect and
-- misleading. See also the package documentation.
---@return types.Importer|any r1 "types.Importer"
function importer.Default() end


-- For calls [ForCompiler] with a new FileSet.
-- 
-- Deprecated: Use [ForCompiler], which populates a FileSet
-- with the positions of objects created by the importer.

---For
---func(string, importer.Lookup) types.Importer
-- For calls [ForCompiler] with a new FileSet.
-- 
-- Deprecated: Use [ForCompiler], which populates a FileSet
-- with the positions of objects created by the importer.
---@param compiler string|any "string"
---@param lookup importer.Lookup|any "importer.Lookup"
---@return types.Importer|any r1 "types.Importer"
function importer.For(compiler, lookup) end


-- ForCompiler returns an Importer for importing from installed packages
-- for the compilers "gc" and "gccgo", or for importing directly
-- from the source if the compiler argument is "source". In this
-- latter case, importing may fail under circumstances where the
-- exported API is not entirely defined in pure Go source code
-- (if the package API depends on cgo-defined entities, the type
-- checker won't have access to those).
-- 
-- The lookup function is called each time the resulting importer needs
-- to resolve an import path. In this mode the importer can only be
-- invoked with canonical import paths (not relative or absolute ones);
-- it is assumed that the translation to canonical import paths is being
-- done by the client of the importer.
-- 
-- A lookup function must be provided for correct module-aware operation.
-- Deprecated: If lookup is nil, for backwards-compatibility, the importer
-- will attempt to resolve imports in the $GOPATH workspace.

---ForCompiler
---func(*token.FileSet, string, importer.Lookup) types.Importer
-- ForCompiler returns an Importer for importing from installed packages
-- for the compilers "gc" and "gccgo", or for importing directly
-- from the source if the compiler argument is "source". In this
-- latter case, importing may fail under circumstances where the
-- exported API is not entirely defined in pure Go source code
-- (if the package API depends on cgo-defined entities, the type
-- checker won't have access to those).
-- 
-- The lookup function is called each time the resulting importer needs
-- to resolve an import path. In this mode the importer can only be
-- invoked with canonical import paths (not relative or absolute ones);
-- it is assumed that the translation to canonical import paths is being
-- done by the client of the importer.
-- 
-- A lookup function must be provided for correct module-aware operation.
-- Deprecated: If lookup is nil, for backwards-compatibility, the importer
-- will attempt to resolve imports in the $GOPATH workspace.
---@param fset token.FileSet|any "*token.FileSet"
---@param compiler string|any "string"
---@param lookup importer.Lookup|any "importer.Lookup"
---@return types.Importer|any r1 "types.Importer"
function importer.ForCompiler(fset, compiler, lookup) end



return importer