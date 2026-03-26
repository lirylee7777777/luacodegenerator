---@meta

error("DO NOT REQUIRE THIS FILE")


---@class fs
fs = {}

-- A DirEntry is an entry read from a directory
-- (using the [ReadDir] function or a [ReadDirFile]'s ReadDir method).
---@class fs.DirEntry
local DirEntry = {}
fs.DirEntry = DirEntry

---check Type "fs.DirEntry"
---@param value? any
---@return boolean
function DirEntry.Check(value) end

---create Go "fs.DirEntry"
---@param value? any
---@return fs.DirEntry|any "fs.DirEntry"
function DirEntry.New(value) end

---create Go "fs.DirEntry"
---@param value? table|any
---@return fs.DirEntry|any "fs.DirEntry"
function DirEntry.NewFromTable(value) end

---create Go "fs.DirEntry"
---@param value? string|any
---@return fs.DirEntry|any "fs.DirEntry"
function DirEntry.NewFromJson(value) end

---create Go "fs.DirEntry"
---@param value? userdata|any
---@return fs.DirEntry|any "fs.DirEntry"
function DirEntry.NewFromUserData(value) end


---Info
---func() (fs.FileInfo, error)
-- Info returns the FileInfo for the file or subdirectory described by the entry.
-- The returned FileInfo may be from the time of the original directory read
-- or from the time of the call to Info. If the file has been removed or renamed
-- since the directory read, Info may return an error satisfying errors.Is(err, ErrNotExist).
-- If the entry denotes a symbolic link, Info reports the information about the link itself,
-- not the link's target.
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function DirEntry:Info() end


---IsDir
---func() bool
-- IsDir reports whether the entry describes a directory.
---@return boolean|any r1 "bool"
function DirEntry:IsDir() end


---Name
---func() string
-- Name returns the name of the file (or subdirectory) described by the entry.
-- This name is only the final element of the path (the base name), not the entire path.
-- For example, Name would return "hello.go" not "home/gopher/hello.go".
---@return string|any r1 "string"
function DirEntry:Name() end


---Type
---func() fs.FileMode
-- Type returns the type bits for the entry.
-- The type bits are a subset of the usual FileMode bits, those returned by the FileMode.Type method.
---@return number|any r1 "fs.FileMode"
function DirEntry:Type() end

-- An FS provides access to a hierarchical file system.
-- 
-- The FS interface is the minimum implementation required of the file system.
-- A file system may implement additional interfaces,
-- such as [ReadFileFS], to provide additional or optimized functionality.
-- 
-- [testing/fstest.TestFS] may be used to test implementations of an FS for
-- correctness.
---@class fs.FS
local FS = {}
fs.FS = FS

---check Type "fs.FS"
---@param value? any
---@return boolean
function FS.Check(value) end

---create Go "fs.FS"
---@param value? any
---@return fs.FS|any "fs.FS"
function FS.New(value) end

---create Go "fs.FS"
---@param value? table|any
---@return fs.FS|any "fs.FS"
function FS.NewFromTable(value) end

---create Go "fs.FS"
---@param value? string|any
---@return fs.FS|any "fs.FS"
function FS.NewFromJson(value) end

---create Go "fs.FS"
---@param value? userdata|any
---@return fs.FS|any "fs.FS"
function FS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
-- Open opens the named file.
-- [File.Close] must be called to release any associated resources.
-- 
-- When Open returns an error, it should be of type *PathError
-- with the Op field set to "open", the Path field set to name,
-- and the Err field describing the problem.
-- 
-- Open should reject attempts to open names that do not satisfy
-- ValidPath(name), returning a *PathError with Err set to
-- ErrInvalid or ErrNotExist.
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function FS:Open(name) end

-- A File provides access to a single file.
-- The File interface is the minimum implementation required of the file.
-- Directory files should also implement [ReadDirFile].
-- A file may implement [io.ReaderAt] or [io.Seeker] as optimizations.
---@class fs.File
local File = {}
fs.File = File

---check Type "fs.File"
---@param value? any
---@return boolean
function File.Check(value) end

---create Go "fs.File"
---@param value? any
---@return fs.File|any "fs.File"
function File.New(value) end

---create Go "fs.File"
---@param value? table|any
---@return fs.File|any "fs.File"
function File.NewFromTable(value) end

---create Go "fs.File"
---@param value? string|any
---@return fs.File|any "fs.File"
function File.NewFromJson(value) end

---create Go "fs.File"
---@param value? userdata|any
---@return fs.File|any "fs.File"
function File.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function File:Close() end


---Read
---func([]byte) (int, error)
---@param a1 string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function File:Read(a1) end


---Stat
---func() (fs.FileInfo, error)
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function File:Stat() end

-- A FileInfo describes a file and is returned by [Stat].
---@class fs.FileInfo
local FileInfo = {}
fs.FileInfo = FileInfo

---check Type "fs.FileInfo"
---@param value? any
---@return boolean
function FileInfo.Check(value) end

---create Go "fs.FileInfo"
---@param value? any
---@return fs.FileInfo|any "fs.FileInfo"
function FileInfo.New(value) end

---create Go "fs.FileInfo"
---@param value? table|any
---@return fs.FileInfo|any "fs.FileInfo"
function FileInfo.NewFromTable(value) end

---create Go "fs.FileInfo"
---@param value? string|any
---@return fs.FileInfo|any "fs.FileInfo"
function FileInfo.NewFromJson(value) end

---create Go "fs.FileInfo"
---@param value? userdata|any
---@return fs.FileInfo|any "fs.FileInfo"
function FileInfo.NewFromUserData(value) end


---IsDir
---func() bool
-- abbreviation for Mode().IsDir()
---@return boolean|any r1 "bool"
function FileInfo:IsDir() end


---ModTime
---func() time.Time
-- modification time
---@return time.Time|any r1 "time.Time"
function FileInfo:ModTime() end


---Mode
---func() fs.FileMode
-- file mode bits
---@return number|any r1 "fs.FileMode"
function FileInfo:Mode() end


---Name
---func() string
-- base name of the file
---@return string|any r1 "string"
function FileInfo:Name() end


---Size
---func() int64
-- length in bytes for regular files; system-dependent for others
---@return number|any r1 "int64"
function FileInfo:Size() end


---Sys
---func() any
-- underlying data source (can return nil)
---@return any|any r1 "any"
function FileInfo:Sys() end

-- A FileMode represents a file's mode and permission bits.
-- The bits have the same definition on all systems, so that
-- information about files can be moved from one system
-- to another portably. Not all bits apply to all systems.
-- The only required bit is [ModeDir] for directories.
---@class fs.FileMode
local FileMode = {}
fs.FileMode = FileMode

---check Type "*fs.FileMode"
---@param value? any
---@return boolean
function FileMode.Check(value) end

---create Go "fs.FileMode"
---@param value? any
---@return fs.FileMode|any "*fs.FileMode"
function FileMode.New(value) end

---create Go "fs.FileMode"
---@param value? table|any
---@return fs.FileMode|any "*fs.FileMode"
function FileMode.NewFromTable(value) end

---create Go "fs.FileMode"
---@param value? string|any
---@return fs.FileMode|any "*fs.FileMode"
function FileMode.NewFromJson(value) end

---create Go "fs.FileMode"
---@param value? userdata|any
---@return fs.FileMode|any "*fs.FileMode"
function FileMode.NewFromUserData(value) end


---IsDir
---func() bool
-- IsDir reports whether m describes a directory.
-- That is, it tests for the [ModeDir] bit being set in m.
---@return boolean|any r1 "bool"
function FileMode:IsDir() end


---IsRegular
---func() bool
-- IsRegular reports whether m describes a regular file.
-- That is, it tests that no mode type bits are set.
---@return boolean|any r1 "bool"
function FileMode:IsRegular() end


---Perm
---func() fs.FileMode
-- Perm returns the Unix permission bits in m (m & [ModePerm]).
---@return number|any r1 "fs.FileMode"
function FileMode:Perm() end


---String
---func() string
---@return string|any r1 "string"
function FileMode:String() end


---Type
---func() fs.FileMode
-- Type returns type bits in m (m & [ModeType]).
---@return number|any r1 "fs.FileMode"
function FileMode:Type() end

-- A GlobFS is a file system with a Glob method.
---@class fs.GlobFS
local GlobFS = {}
fs.GlobFS = GlobFS

---check Type "fs.GlobFS"
---@param value? any
---@return boolean
function GlobFS.Check(value) end

---create Go "fs.GlobFS"
---@param value? any
---@return fs.GlobFS|any "fs.GlobFS"
function GlobFS.New(value) end

---create Go "fs.GlobFS"
---@param value? table|any
---@return fs.GlobFS|any "fs.GlobFS"
function GlobFS.NewFromTable(value) end

---create Go "fs.GlobFS"
---@param value? string|any
---@return fs.GlobFS|any "fs.GlobFS"
function GlobFS.NewFromJson(value) end

---create Go "fs.GlobFS"
---@param value? userdata|any
---@return fs.GlobFS|any "fs.GlobFS"
function GlobFS.NewFromUserData(value) end


---Glob
---func(string) ([]string, error)
-- Glob returns the names of all files matching pattern,
-- providing an implementation of the top-level
-- Glob function.
---@param pattern string|any "string"
---@return string[]|any r1 "[]string"
---@return string|nil|any r2 "error"
function GlobFS:Glob(pattern) end


---Open
---func(string) (fs.File, error)
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function GlobFS:Open(name) end

-- PathError records an error and the operation and file path that caused it.
---@class fs.PathError
local PathError = {}
fs.PathError = PathError

---check Type "*fs.PathError"
---@param value? any
---@return boolean
function PathError.Check(value) end

---create Go "fs.PathError"
---@param value? any
---@return fs.PathError|any "*fs.PathError"
function PathError.New(value) end

---create Go "fs.PathError"
---@param value? table|any
---@return fs.PathError|any "*fs.PathError"
function PathError.NewFromTable(value) end

---create Go "fs.PathError"
---@param value? string|any
---@return fs.PathError|any "*fs.PathError"
function PathError.NewFromJson(value) end

---create Go "fs.PathError"
---@param value? userdata|any
---@return fs.PathError|any "*fs.PathError"
function PathError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
PathError.Err = nil

---Op
---string
---@type string|any
PathError.Op = nil

---Path
---string
---@type string|any
PathError.Path = nil


---Error
---func() string
---@return string|any r1 "string"
function PathError:Error() end


---Timeout
---func() bool
-- Timeout reports whether this error represents a timeout.
---@return boolean|any r1 "bool"
function PathError:Timeout() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function PathError:Unwrap() end

-- ReadDirFS is the interface implemented by a file system
-- that provides an optimized implementation of [ReadDir].
---@class fs.ReadDirFS
local ReadDirFS = {}
fs.ReadDirFS = ReadDirFS

---check Type "fs.ReadDirFS"
---@param value? any
---@return boolean
function ReadDirFS.Check(value) end

---create Go "fs.ReadDirFS"
---@param value? any
---@return fs.ReadDirFS|any "fs.ReadDirFS"
function ReadDirFS.New(value) end

---create Go "fs.ReadDirFS"
---@param value? table|any
---@return fs.ReadDirFS|any "fs.ReadDirFS"
function ReadDirFS.NewFromTable(value) end

---create Go "fs.ReadDirFS"
---@param value? string|any
---@return fs.ReadDirFS|any "fs.ReadDirFS"
function ReadDirFS.NewFromJson(value) end

---create Go "fs.ReadDirFS"
---@param value? userdata|any
---@return fs.ReadDirFS|any "fs.ReadDirFS"
function ReadDirFS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function ReadDirFS:Open(name) end


---ReadDir
---func(string) ([]fs.DirEntry, error)
-- ReadDir reads the named directory
-- and returns a list of directory entries sorted by filename.
---@param name string|any "string"
---@return fs.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function ReadDirFS:ReadDir(name) end

-- A ReadDirFile is a directory file whose entries can be read with the ReadDir method.
-- Every directory file should implement this interface.
-- (It is permissible for any file to implement this interface,
-- but if so ReadDir should return an error for non-directories.)
---@class fs.ReadDirFile
local ReadDirFile = {}
fs.ReadDirFile = ReadDirFile

---check Type "fs.ReadDirFile"
---@param value? any
---@return boolean
function ReadDirFile.Check(value) end

---create Go "fs.ReadDirFile"
---@param value? any
---@return fs.ReadDirFile|any "fs.ReadDirFile"
function ReadDirFile.New(value) end

---create Go "fs.ReadDirFile"
---@param value? table|any
---@return fs.ReadDirFile|any "fs.ReadDirFile"
function ReadDirFile.NewFromTable(value) end

---create Go "fs.ReadDirFile"
---@param value? string|any
---@return fs.ReadDirFile|any "fs.ReadDirFile"
function ReadDirFile.NewFromJson(value) end

---create Go "fs.ReadDirFile"
---@param value? userdata|any
---@return fs.ReadDirFile|any "fs.ReadDirFile"
function ReadDirFile.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function ReadDirFile:Close() end


---Read
---func([]byte) (int, error)
---@param a1 string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function ReadDirFile:Read(a1) end


---ReadDir
---func(int) ([]fs.DirEntry, error)
-- ReadDir reads the contents of the directory and returns
-- a slice of up to n DirEntry values in directory order.
-- Subsequent calls on the same file will yield further DirEntry values.
-- 
-- If n > 0, ReadDir returns at most n DirEntry structures.
-- In this case, if ReadDir returns an empty slice, it will return
-- a non-nil error explaining why.
-- At the end of a directory, the error is io.EOF.
-- (ReadDir must return io.EOF itself, not an error wrapping io.EOF.)
-- 
-- If n <= 0, ReadDir returns all the DirEntry values from the directory
-- in a single slice. In this case, if ReadDir succeeds (reads all the way
-- to the end of the directory), it returns the slice and a nil error.
-- If it encounters an error before the end of the directory,
-- ReadDir returns the DirEntry list read until that point and a non-nil error.
---@param n number|any "int"
---@return fs.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function ReadDirFile:ReadDir(n) end


---Stat
---func() (fs.FileInfo, error)
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function ReadDirFile:Stat() end

-- ReadFileFS is the interface implemented by a file system
-- that provides an optimized implementation of [ReadFile].
---@class fs.ReadFileFS
local ReadFileFS = {}
fs.ReadFileFS = ReadFileFS

---check Type "fs.ReadFileFS"
---@param value? any
---@return boolean
function ReadFileFS.Check(value) end

---create Go "fs.ReadFileFS"
---@param value? any
---@return fs.ReadFileFS|any "fs.ReadFileFS"
function ReadFileFS.New(value) end

---create Go "fs.ReadFileFS"
---@param value? table|any
---@return fs.ReadFileFS|any "fs.ReadFileFS"
function ReadFileFS.NewFromTable(value) end

---create Go "fs.ReadFileFS"
---@param value? string|any
---@return fs.ReadFileFS|any "fs.ReadFileFS"
function ReadFileFS.NewFromJson(value) end

---create Go "fs.ReadFileFS"
---@param value? userdata|any
---@return fs.ReadFileFS|any "fs.ReadFileFS"
function ReadFileFS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function ReadFileFS:Open(name) end


---ReadFile
---func(string) ([]byte, error)
-- ReadFile reads the named file and returns its contents.
-- A successful call returns a nil error, not io.EOF.
-- (Because ReadFile reads the whole file, the expected EOF
-- from the final Read is not treated as an error to be reported.)
-- 
-- The caller is permitted to modify the returned byte slice.
-- This method should return a copy of the underlying data.
---@param name string|any "string"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function ReadFileFS:ReadFile(name) end

-- A StatFS is a file system with a Stat method.
---@class fs.StatFS
local StatFS = {}
fs.StatFS = StatFS

---check Type "fs.StatFS"
---@param value? any
---@return boolean
function StatFS.Check(value) end

---create Go "fs.StatFS"
---@param value? any
---@return fs.StatFS|any "fs.StatFS"
function StatFS.New(value) end

---create Go "fs.StatFS"
---@param value? table|any
---@return fs.StatFS|any "fs.StatFS"
function StatFS.NewFromTable(value) end

---create Go "fs.StatFS"
---@param value? string|any
---@return fs.StatFS|any "fs.StatFS"
function StatFS.NewFromJson(value) end

---create Go "fs.StatFS"
---@param value? userdata|any
---@return fs.StatFS|any "fs.StatFS"
function StatFS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function StatFS:Open(name) end


---Stat
---func(string) (fs.FileInfo, error)
-- Stat returns a FileInfo describing the file.
-- If there is an error, it should be of type *PathError.
---@param name string|any "string"
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function StatFS:Stat(name) end

-- A SubFS is a file system with a Sub method.
---@class fs.SubFS
local SubFS = {}
fs.SubFS = SubFS

---check Type "fs.SubFS"
---@param value? any
---@return boolean
function SubFS.Check(value) end

---create Go "fs.SubFS"
---@param value? any
---@return fs.SubFS|any "fs.SubFS"
function SubFS.New(value) end

---create Go "fs.SubFS"
---@param value? table|any
---@return fs.SubFS|any "fs.SubFS"
function SubFS.NewFromTable(value) end

---create Go "fs.SubFS"
---@param value? string|any
---@return fs.SubFS|any "fs.SubFS"
function SubFS.NewFromJson(value) end

---create Go "fs.SubFS"
---@param value? userdata|any
---@return fs.SubFS|any "fs.SubFS"
function SubFS.NewFromUserData(value) end


---Open
---func(string) (fs.File, error)
---@param name string|any "string"
---@return fs.File|any r1 "fs.File"
---@return string|nil|any r2 "error"
function SubFS:Open(name) end


---Sub
---func(string) (fs.FS, error)
-- Sub returns an FS corresponding to the subtree rooted at dir.
---@param dir string|any "string"
---@return fs.FS|any r1 "fs.FS"
---@return string|nil|any r2 "error"
function SubFS:Sub(dir) end

-- WalkDirFunc is the type of the function called by [WalkDir] to visit
-- each file or directory.
-- 
-- The path argument contains the argument to [WalkDir] as a prefix.
-- That is, if WalkDir is called with root argument "dir" and finds a file
-- named "a" in that directory, the walk function will be called with
-- argument "dir/a".
-- 
-- The d argument is the [DirEntry] for the named path.
-- 
-- The error result returned by the function controls how [WalkDir]
-- continues. If the function returns the special value [SkipDir], WalkDir
-- skips the current directory (path if d.IsDir() is true, otherwise
-- path's parent directory). If the function returns the special value
-- [SkipAll], WalkDir skips all remaining files and directories. Otherwise,
-- if the function returns a non-nil error, WalkDir stops entirely and
-- returns that error.
-- 
-- The err argument reports an error related to path, signaling that
-- [WalkDir] will not walk into that directory. The function can decide how
-- to handle that error; as described earlier, returning the error will
-- cause WalkDir to stop walking the entire tree.
-- 
-- [WalkDir] calls the function with a non-nil err argument in two cases.
-- 
-- First, if the initial [Stat] on the root directory fails, WalkDir
-- calls the function with path set to root, d set to nil, and err set to
-- the error from [fs.Stat].
-- 
-- Second, if a directory's ReadDir method (see [ReadDirFile]) fails, WalkDir calls the
-- function with path set to the directory's path, d set to an
-- [DirEntry] describing the directory, and err set to the error from
-- ReadDir. In this second case, the function is called twice with the
-- path of the directory: the first call is before the directory read is
-- attempted and has err set to nil, giving the function a chance to
-- return [SkipDir] or [SkipAll] and avoid the ReadDir entirely. The second call
-- is after a failed ReadDir and reports the error from ReadDir.
-- (If ReadDir succeeds, there is no second call.)
-- 
-- The differences between WalkDirFunc compared to [path/filepath.WalkFunc] are:
-- 
--   - The second argument has type [DirEntry] instead of [FileInfo].
--   - The function is called before reading a directory, to allow [SkipDir]
--     or [SkipAll] to bypass the directory read entirely or skip all remaining
--     files and directories respectively.
--   - If a directory read fails, the function is called a second time
--     for that directory to report the error.
---@class fs.WalkDirFunc
local WalkDirFunc = {}
fs.WalkDirFunc = WalkDirFunc

---check Type "fs.WalkDirFunc"
---@param value? any
---@return boolean
function WalkDirFunc.Check(value) end

---create Go "fs.WalkDirFunc"
---@param value? any
---@return fs.WalkDirFunc|any "fs.WalkDirFunc"
function WalkDirFunc.New(value) end

---create Go "fs.WalkDirFunc"
---@param value? table|any
---@return fs.WalkDirFunc|any "fs.WalkDirFunc"
function WalkDirFunc.NewFromTable(value) end

---create Go "fs.WalkDirFunc"
---@param value? string|any
---@return fs.WalkDirFunc|any "fs.WalkDirFunc"
function WalkDirFunc.NewFromJson(value) end

---create Go "fs.WalkDirFunc"
---@param value? userdata|any
---@return fs.WalkDirFunc|any "fs.WalkDirFunc"
function WalkDirFunc.NewFromUserData(value) end


-- FileInfoToDirEntry returns a [DirEntry] that returns information from info.
-- If info is nil, FileInfoToDirEntry returns nil.

---FileInfoToDirEntry
---func(fs.FileInfo) fs.DirEntry
-- FileInfoToDirEntry returns a [DirEntry] that returns information from info.
-- If info is nil, FileInfoToDirEntry returns nil.
---@param info fs.FileInfo|any "fs.FileInfo"
---@return fs.DirEntry|any r1 "fs.DirEntry"
function fs.FileInfoToDirEntry(info) end


-- FormatDirEntry returns a formatted version of dir for human readability.
-- Implementations of [DirEntry] can call this from a String method.
-- The outputs for a directory named subdir and a file named hello.go are:
-- 
-- 	d subdir/
-- 	- hello.go

---FormatDirEntry
---func(fs.DirEntry) string
-- FormatDirEntry returns a formatted version of dir for human readability.
-- Implementations of [DirEntry] can call this from a String method.
-- The outputs for a directory named subdir and a file named hello.go are:
-- 
-- 	d subdir/
-- 	- hello.go
---@param dir fs.DirEntry|any "fs.DirEntry"
---@return string|any r1 "string"
function fs.FormatDirEntry(dir) end


-- FormatFileInfo returns a formatted version of info for human readability.
-- Implementations of [FileInfo] can call this from a String method.
-- The output for a file named "hello.go", 100 bytes, mode 0o644, created
-- January 1, 1970 at noon is
-- 
-- 	-rw-r--r-- 100 1970-01-01 12:00:00 hello.go

---FormatFileInfo
---func(fs.FileInfo) string
-- FormatFileInfo returns a formatted version of info for human readability.
-- Implementations of [FileInfo] can call this from a String method.
-- The output for a file named "hello.go", 100 bytes, mode 0o644, created
-- January 1, 1970 at noon is
-- 
-- 	-rw-r--r-- 100 1970-01-01 12:00:00 hello.go
---@param info fs.FileInfo|any "fs.FileInfo"
---@return string|any r1 "string"
function fs.FormatFileInfo(info) end


-- Glob returns the names of all files matching pattern or nil
-- if there is no matching file. The syntax of patterns is the same
-- as in [path.Match]. The pattern may describe hierarchical names such as
-- usr/*/bin/ed.
-- 
-- Glob ignores file system errors such as I/O errors reading directories.
-- The only possible returned error is [path.ErrBadPattern], reporting that
-- the pattern is malformed.
-- 
-- If fs implements [GlobFS], Glob calls fs.Glob.
-- Otherwise, Glob uses [ReadDir] to traverse the directory tree
-- and look for matches for the pattern.

---Glob
---func(fs.FS, string) ([]string, error)
-- Glob returns the names of all files matching pattern or nil
-- if there is no matching file. The syntax of patterns is the same
-- as in [path.Match]. The pattern may describe hierarchical names such as
-- usr/*/bin/ed.
-- 
-- Glob ignores file system errors such as I/O errors reading directories.
-- The only possible returned error is [path.ErrBadPattern], reporting that
-- the pattern is malformed.
-- 
-- If fs implements [GlobFS], Glob calls fs.Glob.
-- Otherwise, Glob uses [ReadDir] to traverse the directory tree
-- and look for matches for the pattern.
---@param fsys fs.FS|any "fs.FS"
---@param pattern string|any "string"
---@return string[]|any matches "[]string"
---@return string|nil|any err "error"
function fs.Glob(fsys, pattern) end


-- ReadDir reads the named directory
-- and returns a list of directory entries sorted by filename.
-- 
-- If fs implements [ReadDirFS], ReadDir calls fs.ReadDir.
-- Otherwise ReadDir calls fs.Open and uses ReadDir and Close
-- on the returned file.

---ReadDir
---func(fs.FS, string) ([]fs.DirEntry, error)
-- ReadDir reads the named directory
-- and returns a list of directory entries sorted by filename.
-- 
-- If fs implements [ReadDirFS], ReadDir calls fs.ReadDir.
-- Otherwise ReadDir calls fs.Open and uses ReadDir and Close
-- on the returned file.
---@param fsys fs.FS|any "fs.FS"
---@param name string|any "string"
---@return fs.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function fs.ReadDir(fsys, name) end


-- ReadFile reads the named file from the file system fs and returns its contents.
-- A successful call returns a nil error, not [io.EOF].
-- (Because ReadFile reads the whole file, the expected EOF
-- from the final Read is not treated as an error to be reported.)
-- 
-- If fs implements [ReadFileFS], ReadFile calls fs.ReadFile.
-- Otherwise ReadFile calls fs.Open and uses Read and Close
-- on the returned [File].

---ReadFile
---func(fs.FS, string) ([]byte, error)
-- ReadFile reads the named file from the file system fs and returns its contents.
-- A successful call returns a nil error, not [io.EOF].
-- (Because ReadFile reads the whole file, the expected EOF
-- from the final Read is not treated as an error to be reported.)
-- 
-- If fs implements [ReadFileFS], ReadFile calls fs.ReadFile.
-- Otherwise ReadFile calls fs.Open and uses Read and Close
-- on the returned [File].
---@param fsys fs.FS|any "fs.FS"
---@param name string|any "string"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function fs.ReadFile(fsys, name) end


-- Stat returns a [FileInfo] describing the named file from the file system.
-- 
-- If fs implements [StatFS], Stat calls fs.Stat.
-- Otherwise, Stat opens the [File] to stat it.

---Stat
---func(fs.FS, string) (fs.FileInfo, error)
-- Stat returns a [FileInfo] describing the named file from the file system.
-- 
-- If fs implements [StatFS], Stat calls fs.Stat.
-- Otherwise, Stat opens the [File] to stat it.
---@param fsys fs.FS|any "fs.FS"
---@param name string|any "string"
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function fs.Stat(fsys, name) end


-- Sub returns an [FS] corresponding to the subtree rooted at fsys's dir.
-- 
-- If dir is ".", Sub returns fsys unchanged.
-- Otherwise, if fs implements [SubFS], Sub returns fsys.Sub(dir).
-- Otherwise, Sub returns a new [FS] implementation sub that,
-- in effect, implements sub.Open(name) as fsys.Open(path.Join(dir, name)).
-- The implementation also translates calls to ReadDir, ReadFile, and Glob appropriately.
-- 
-- Note that Sub(os.DirFS("/"), "prefix") is equivalent to os.DirFS("/prefix")
-- and that neither of them guarantees to avoid operating system
-- accesses outside "/prefix", because the implementation of [os.DirFS]
-- does not check for symbolic links inside "/prefix" that point to
-- other directories. That is, [os.DirFS] is not a general substitute for a
-- chroot-style security mechanism, and Sub does not change that fact.

---Sub
---func(fs.FS, string) (fs.FS, error)
-- Sub returns an [FS] corresponding to the subtree rooted at fsys's dir.
-- 
-- If dir is ".", Sub returns fsys unchanged.
-- Otherwise, if fs implements [SubFS], Sub returns fsys.Sub(dir).
-- Otherwise, Sub returns a new [FS] implementation sub that,
-- in effect, implements sub.Open(name) as fsys.Open(path.Join(dir, name)).
-- The implementation also translates calls to ReadDir, ReadFile, and Glob appropriately.
-- 
-- Note that Sub(os.DirFS("/"), "prefix") is equivalent to os.DirFS("/prefix")
-- and that neither of them guarantees to avoid operating system
-- accesses outside "/prefix", because the implementation of [os.DirFS]
-- does not check for symbolic links inside "/prefix" that point to
-- other directories. That is, [os.DirFS] is not a general substitute for a
-- chroot-style security mechanism, and Sub does not change that fact.
---@param fsys fs.FS|any "fs.FS"
---@param dir string|any "string"
---@return fs.FS|any r1 "fs.FS"
---@return string|nil|any r2 "error"
function fs.Sub(fsys, dir) end


-- ValidPath reports whether the given path name
-- is valid for use in a call to Open.
-- 
-- Path names passed to open are UTF-8-encoded,
-- unrooted, slash-separated sequences of path elements, like “x/y/z”.
-- Path names must not contain an element that is “.” or “..” or the empty string,
-- except for the special case that the name "." may be used for the root directory.
-- Paths must not start or end with a slash: “/x” and “x/” are invalid.
-- 
-- Note that paths are slash-separated on all systems, even Windows.
-- Paths containing other characters such as backslash and colon
-- are accepted as valid, but those characters must never be
-- interpreted by an [FS] implementation as path element separators.

---ValidPath
---func(string) bool
-- ValidPath reports whether the given path name
-- is valid for use in a call to Open.
-- 
-- Path names passed to open are UTF-8-encoded,
-- unrooted, slash-separated sequences of path elements, like “x/y/z”.
-- Path names must not contain an element that is “.” or “..” or the empty string,
-- except for the special case that the name "." may be used for the root directory.
-- Paths must not start or end with a slash: “/x” and “x/” are invalid.
-- 
-- Note that paths are slash-separated on all systems, even Windows.
-- Paths containing other characters such as backslash and colon
-- are accepted as valid, but those characters must never be
-- interpreted by an [FS] implementation as path element separators.
---@param name string|any "string"
---@return boolean|any r1 "bool"
function fs.ValidPath(name) end


-- WalkDir walks the file tree rooted at root, calling fn for each file or
-- directory in the tree, including root.
-- 
-- All errors that arise visiting files and directories are filtered by fn:
-- see the [fs.WalkDirFunc] documentation for details.
-- 
-- The files are walked in lexical order, which makes the output deterministic
-- but requires WalkDir to read an entire directory into memory before proceeding
-- to walk that directory.
-- 
-- WalkDir does not follow symbolic links found in directories,
-- but if root itself is a symbolic link, its target will be walked.

---WalkDir
---func(fs.FS, string, fs.WalkDirFunc) error
-- WalkDir walks the file tree rooted at root, calling fn for each file or
-- directory in the tree, including root.
-- 
-- All errors that arise visiting files and directories are filtered by fn:
-- see the [fs.WalkDirFunc] documentation for details.
-- 
-- The files are walked in lexical order, which makes the output deterministic
-- but requires WalkDir to read an entire directory into memory before proceeding
-- to walk that directory.
-- 
-- WalkDir does not follow symbolic links found in directories,
-- but if root itself is a symbolic link, its target will be walked.
---@param fsys fs.FS|any "fs.FS"
---@param root string|any "string"
---@param fn fs.WalkDirFunc|any "fs.WalkDirFunc"
---@return string|nil|any r1 "error"
function fs.WalkDir(fsys, root, fn) end


---ErrClosed
---error
-- Generic file system errors.
-- Errors returned by file systems can be tested against these errors
-- using [errors.Is].
---@type string|nil|any
fs.ErrClosed = nil

---ErrExist
---error
-- Generic file system errors.
-- Errors returned by file systems can be tested against these errors
-- using [errors.Is].
---@type string|nil|any
fs.ErrExist = nil

---ErrInvalid
---error
-- Generic file system errors.
-- Errors returned by file systems can be tested against these errors
-- using [errors.Is].
---@type string|nil|any
fs.ErrInvalid = nil

---ErrNotExist
---error
-- Generic file system errors.
-- Errors returned by file systems can be tested against these errors
-- using [errors.Is].
---@type string|nil|any
fs.ErrNotExist = nil

---ErrPermission
---error
-- Generic file system errors.
-- Errors returned by file systems can be tested against these errors
-- using [errors.Is].
---@type string|nil|any
fs.ErrPermission = nil

---SkipAll
---error
-- SkipAll is used as a return value from [WalkDirFunc] to indicate that
-- all remaining files and directories are to be skipped. It is not returned
-- as an error by any function.
---@type string|nil|any
fs.SkipAll = nil

---SkipDir
---error
-- SkipDir is used as a return value from [WalkDirFunc] to indicate that
-- the directory named in the call is to be skipped. It is not returned
-- as an error by any function.
---@type string|nil|any
fs.SkipDir = nil

---ModeAppend
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeAppend = nil

---ModeCharDevice
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeCharDevice = nil

---ModeDevice
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeDevice = nil

---ModeDir
---fs.FileMode
-- The single letters are the abbreviations
-- used by the String method's formatting.
---@type number|any
fs.ModeDir = nil

---ModeExclusive
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeExclusive = nil

---ModeIrregular
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeIrregular = nil

---ModeNamedPipe
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeNamedPipe = nil

---ModePerm
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModePerm = nil

---ModeSetgid
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeSetgid = nil

---ModeSetuid
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeSetuid = nil

---ModeSocket
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeSocket = nil

---ModeSticky
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeSticky = nil

---ModeSymlink
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeSymlink = nil

---ModeTemporary
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
fs.ModeTemporary = nil

---ModeType
---fs.FileMode
-- Mask for the type bits. For regular files, none will be set.
---@type number|any
fs.ModeType = nil


return fs