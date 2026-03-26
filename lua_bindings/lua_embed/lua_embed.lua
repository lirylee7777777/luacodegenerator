---@meta

error("DO NOT REQUIRE THIS FILE")


---@class embed
embed = {}

-- An FS is a read-only collection of files, usually initialized with a --go:embed directive.
-- When declared without a --go:embed directive, an FS is an empty file system.
-- 
-- An FS is a read-only value, so it is safe to use from multiple goroutines
-- simultaneously and also safe to assign values of type FS to each other.
-- 
-- FS implements fs.FS, so it can be used with any package that understands
-- file system interfaces, including net/http, text/template, and html/template.
-- 
-- See the package documentation for more details about initializing an FS.
---@class embed.FS
local FS = {}
embed.FS = FS

---check Type "*embed.FS"
---@param value? any
---@return boolean
function FS.Check(value) end

---create Go "embed.FS"
---@param value? any
---@return embed.FS|any "*embed.FS"
function FS.New(value) end

---create Go "embed.FS"
---@param value? table|any
---@return embed.FS|any "*embed.FS"
function FS.NewFromTable(value) end

---create Go "embed.FS"
---@param value? string|any
---@return embed.FS|any "*embed.FS"
function FS.NewFromJson(value) end

---create Go "embed.FS"
---@param value? userdata|any
---@return embed.FS|any "*embed.FS"
function FS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
-- Open opens the named file for reading and returns it as an [fs.File].
-- 
-- The returned file implements [io.Seeker] and [io.ReaderAt] when the file is not a directory.
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function FS:Open(name) end


---ReadDir
---func(string) ([]fs.DirEntry, error)
-- ReadDir reads and returns the entire named directory.
---@param name string|any "string"
---@return fs.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function FS:ReadDir(name) end


---ReadFile
---func(string) ([]byte, error)
-- ReadFile reads and returns the content of the named file.
---@param name string|any "string"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function FS:ReadFile(name) end



return embed