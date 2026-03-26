---@meta

error("DO NOT REQUIRE THIS FILE")


---@class os
os = {}

-- A DirEntry is an entry read from a directory
-- (using the [ReadDir] function or a [File.ReadDir] method).
---@class os.DirEntry
local DirEntry = {}
os.DirEntry = DirEntry

---check Type "os.DirEntry"
---@param value? any
---@return boolean
function DirEntry.Check(value) end

---create Go "os.DirEntry"
---@param value? any
---@return os.DirEntry|any "os.DirEntry"
function DirEntry.New(value) end

---create Go "os.DirEntry"
---@param value? table|any
---@return os.DirEntry|any "os.DirEntry"
function DirEntry.NewFromTable(value) end

---create Go "os.DirEntry"
---@param value? string|any
---@return os.DirEntry|any "os.DirEntry"
function DirEntry.NewFromJson(value) end

---create Go "os.DirEntry"
---@param value? userdata|any
---@return os.DirEntry|any "os.DirEntry"
function DirEntry.NewFromUserData(value) end


---Info
---func() (fs.FileInfo, error)
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function DirEntry:Info() end


---IsDir
---func() bool
---@return boolean|any r1 "bool"
function DirEntry:IsDir() end


---Name
---func() string
---@return string|any r1 "string"
function DirEntry:Name() end


---Type
---func() fs.FileMode
---@return number|any r1 "fs.FileMode"
function DirEntry:Type() end

-- File represents an open file descriptor.
-- 
-- The methods of File are safe for concurrent use.
---@class os.File
local File = {}
os.File = File

---check Type "*os.File"
---@param value? any
---@return boolean
function File.Check(value) end

---create Go "os.File"
---@param value? any
---@return os.File|any "*os.File"
function File.New(value) end

---create Go "os.File"
---@param value? table|any
---@return os.File|any "*os.File"
function File.NewFromTable(value) end

---create Go "os.File"
---@param value? string|any
---@return os.File|any "*os.File"
function File.NewFromJson(value) end

---create Go "os.File"
---@param value? userdata|any
---@return os.File|any "*os.File"
function File.NewFromUserData(value) end

---file
---*os.file
-- os specific
---@type os.file|any
File.file = nil


---Chdir
---func() error
-- Chdir changes the current working directory to the file,
-- which must be a directory.
-- If there is an error, it will be of type *PathError.
---@return string|nil|any r1 "error"
function File:Chdir() end


---Chmod
---func(fs.FileMode) error
-- Chmod changes the mode of the file to mode.
-- If there is an error, it will be of type *PathError.
---@param mode os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function File:Chmod(mode) end


---Chown
---func(int, int) error
-- Chown changes the numeric uid and gid of the named file.
-- If there is an error, it will be of type *PathError.
---@param uid number|any "int"
---@param gid number|any "int"
---@return string|nil|any r1 "error"
function File:Chown(uid, gid) end


---Close
---func() error
-- Close closes the File, rendering it unusable for I/O.
-- On files that support SetDeadline, any pending I/O operations will
-- be canceled and return immediately with an ErrClosed error.
-- Close will return an error if it has already been called.
---@return string|nil|any r1 "error"
function File:Close() end


---Fd
---func() uintptr
-- Fd returns the integer Plan 9 file descriptor referencing the open file.
-- If f is closed, the file descriptor becomes invalid.
-- If f is garbage collected, a finalizer may close the file descriptor,
-- making it invalid; see [runtime.SetFinalizer] for more information on when
-- a finalizer might be run. On Unix systems this will cause the [File.SetDeadline]
-- methods to stop working.
-- 
-- As an alternative, see the f.SyscallConn method.
---@return number|any r1 "uintptr"
function File:Fd() end


---Name
---func() string
-- Name returns the name of the file as presented to Open.
-- 
-- It is safe to call Name after [Close].
---@return string|any r1 "string"
function File:Name() end


---Read
---func([]byte) (int, error)
-- Read reads up to len(b) bytes from the File and stores them in b.
-- It returns the number of bytes read and any error encountered.
-- At end of file, Read returns 0, io.EOF.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:Read(b) end


---ReadAt
---func([]byte, int64) (int, error)
-- ReadAt reads len(b) bytes from the File starting at byte offset off.
-- It returns the number of bytes read and the error, if any.
-- ReadAt always returns a non-nil error when n < len(b).
-- At end of file, that error is io.EOF.
---@param b string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:ReadAt(b, off) end


---ReadDir
---func(int) ([]fs.DirEntry, error)
-- ReadDir reads the contents of the directory associated with the file f
-- and returns a slice of [DirEntry] values in directory order.
-- Subsequent calls on the same file will yield later DirEntry records in the directory.
-- 
-- If n > 0, ReadDir returns at most n DirEntry records.
-- In this case, if ReadDir returns an empty slice, it will return an error explaining why.
-- At the end of a directory, the error is [io.EOF].
-- 
-- If n <= 0, ReadDir returns all the DirEntry records remaining in the directory.
-- When it succeeds, it returns a nil error (not io.EOF).
---@param n number|any "int"
---@return os.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function File:ReadDir(n) end


---ReadFrom
---func(io.Reader) (int64, error)
-- ReadFrom implements io.ReaderFrom.
---@param r io.Reader|any "io.Reader"
---@return number|any n "int64"
---@return string|nil|any err "error"
function File:ReadFrom(r) end


---Readdir
---func(int) ([]fs.FileInfo, error)
-- Readdir reads the contents of the directory associated with file and
-- returns a slice of up to n [FileInfo] values, as would be returned
-- by [Lstat], in directory order. Subsequent calls on the same file will yield
-- further FileInfos.
-- 
-- If n > 0, Readdir returns at most n FileInfo structures. In this case, if
-- Readdir returns an empty slice, it will return a non-nil error
-- explaining why. At the end of a directory, the error is [io.EOF].
-- 
-- If n <= 0, Readdir returns all the FileInfo from the directory in
-- a single slice. In this case, if Readdir succeeds (reads all
-- the way to the end of the directory), it returns the slice and a
-- nil error. If it encounters an error before the end of the
-- directory, Readdir returns the FileInfo read until that point
-- and a non-nil error.
-- 
-- Most clients are better served by the more efficient ReadDir method.
---@param n number|any "int"
---@return os.FileInfo[]|any r1 "[]fs.FileInfo"
---@return string|nil|any r2 "error"
function File:Readdir(n) end


---Readdirnames
---func(int) ([]string, error)
-- Readdirnames reads the contents of the directory associated with file
-- and returns a slice of up to n names of files in the directory,
-- in directory order. Subsequent calls on the same file will yield
-- further names.
-- 
-- If n > 0, Readdirnames returns at most n names. In this case, if
-- Readdirnames returns an empty slice, it will return a non-nil error
-- explaining why. At the end of a directory, the error is [io.EOF].
-- 
-- If n <= 0, Readdirnames returns all the names from the directory in
-- a single slice. In this case, if Readdirnames succeeds (reads all
-- the way to the end of the directory), it returns the slice and a
-- nil error. If it encounters an error before the end of the
-- directory, Readdirnames returns the names read until that point and
-- a non-nil error.
---@param n number|any "int"
---@return string[]|any names "[]string"
---@return string|nil|any err "error"
function File:Readdirnames(n) end


---Seek
---func(int64, int) (int64, error)
-- Seek sets the offset for the next Read or Write on file to offset, interpreted
-- according to whence: 0 means relative to the origin of the file, 1 means
-- relative to the current offset, and 2 means relative to the end.
-- It returns the new offset and an error, if any.
-- The behavior of Seek on a file opened with O_APPEND is not specified.
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any ret "int64"
---@return string|nil|any err "error"
function File:Seek(offset, whence) end


---SetDeadline
---func(time.Time) error
-- SetDeadline sets the read and write deadlines for a File.
-- It is equivalent to calling both SetReadDeadline and SetWriteDeadline.
-- 
-- Only some kinds of files support setting a deadline. Calls to SetDeadline
-- for files that do not support deadlines will return ErrNoDeadline.
-- On most systems ordinary files do not support deadlines, but pipes do.
-- 
-- A deadline is an absolute time after which I/O operations fail with an
-- error instead of blocking. The deadline applies to all future and pending
-- I/O, not just the immediately following call to Read or Write.
-- After a deadline has been exceeded, the connection can be refreshed
-- by setting a deadline in the future.
-- 
-- If the deadline is exceeded a call to Read or Write or to other I/O
-- methods will return an error that wraps ErrDeadlineExceeded.
-- This can be tested using errors.Is(err, os.ErrDeadlineExceeded).
-- That error implements the Timeout method, and calling the Timeout
-- method will return true, but there are other possible errors for which
-- the Timeout will return true even if the deadline has not been exceeded.
-- 
-- An idle timeout can be implemented by repeatedly extending
-- the deadline after successful Read or Write calls.
-- 
-- A zero value for t means I/O operations will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function File:SetDeadline(t) end


---SetReadDeadline
---func(time.Time) error
-- SetReadDeadline sets the deadline for future Read calls and any
-- currently-blocked Read call.
-- A zero value for t means Read will not time out.
-- Not all files support setting deadlines; see SetDeadline.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function File:SetReadDeadline(t) end


---SetWriteDeadline
---func(time.Time) error
-- SetWriteDeadline sets the deadline for any future Write calls and any
-- currently-blocked Write call.
-- Even if Write times out, it may return n > 0, indicating that
-- some of the data was successfully written.
-- A zero value for t means Write will not time out.
-- Not all files support setting deadlines; see SetDeadline.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function File:SetWriteDeadline(t) end


---Stat
---func() (fs.FileInfo, error)
-- Stat returns the FileInfo structure describing file.
-- If there is an error, it will be of type *PathError.
---@return os.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function File:Stat() end


---Sync
---func() error
-- Sync commits the current contents of the file to stable storage.
-- Typically, this means flushing the file system's in-memory copy
-- of recently written data to disk.
---@return string|nil|any r1 "error"
function File:Sync() end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw file.
-- This implements the syscall.Conn interface.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function File:SyscallConn() end


---Truncate
---func(int64) error
-- Truncate changes the size of the file.
-- It does not change the I/O offset.
-- If there is an error, it will be of type *PathError.
---@param size number|any "int64"
---@return string|nil|any r1 "error"
function File:Truncate(size) end


---Write
---func([]byte) (int, error)
-- Write writes len(b) bytes from b to the File.
-- It returns the number of bytes written and an error, if any.
-- Write returns a non-nil error when n != len(b).
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:Write(b) end


---WriteAt
---func([]byte, int64) (int, error)
-- WriteAt writes len(b) bytes to the File starting at byte offset off.
-- It returns the number of bytes written and an error, if any.
-- WriteAt returns a non-nil error when n != len(b).
-- 
-- If file was opened with the O_APPEND flag, WriteAt returns an error.
---@param b string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:WriteAt(b, off) end


---WriteString
---func(string) (int, error)
-- WriteString is like Write, but writes the contents of string s rather than
-- a slice of bytes.
---@param s string|any "string"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:WriteString(s) end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo implements io.WriterTo.
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function File:WriteTo(w) end

-- A FileInfo describes a file and is returned by [Stat] and [Lstat].
---@class os.FileInfo
local FileInfo = {}
os.FileInfo = FileInfo

---check Type "os.FileInfo"
---@param value? any
---@return boolean
function FileInfo.Check(value) end

---create Go "os.FileInfo"
---@param value? any
---@return os.FileInfo|any "os.FileInfo"
function FileInfo.New(value) end

---create Go "os.FileInfo"
---@param value? table|any
---@return os.FileInfo|any "os.FileInfo"
function FileInfo.NewFromTable(value) end

---create Go "os.FileInfo"
---@param value? string|any
---@return os.FileInfo|any "os.FileInfo"
function FileInfo.NewFromJson(value) end

---create Go "os.FileInfo"
---@param value? userdata|any
---@return os.FileInfo|any "os.FileInfo"
function FileInfo.NewFromUserData(value) end


---IsDir
---func() bool
---@return boolean|any r1 "bool"
function FileInfo:IsDir() end


---ModTime
---func() time.Time
---@return time.Time|any r1 "time.Time"
function FileInfo:ModTime() end


---Mode
---func() fs.FileMode
---@return number|any r1 "fs.FileMode"
function FileInfo:Mode() end


---Name
---func() string
---@return string|any r1 "string"
function FileInfo:Name() end


---Size
---func() int64
---@return number|any r1 "int64"
function FileInfo:Size() end


---Sys
---func() any
---@return any|any r1 "any"
function FileInfo:Sys() end

-- A FileMode represents a file's mode and permission bits.
-- The bits have the same definition on all systems, so that
-- information about files can be moved from one system
-- to another portably. Not all bits apply to all systems.
-- The only required bit is [ModeDir] for directories.
---@class os.FileMode
local FileMode = {}
os.FileMode = FileMode

---check Type "*os.FileMode"
---@param value? any
---@return boolean
function FileMode.Check(value) end

---create Go "os.FileMode"
---@param value? any
---@return os.FileMode|any "*os.FileMode"
function FileMode.New(value) end

---create Go "os.FileMode"
---@param value? table|any
---@return os.FileMode|any "*os.FileMode"
function FileMode.NewFromTable(value) end

---create Go "os.FileMode"
---@param value? string|any
---@return os.FileMode|any "*os.FileMode"
function FileMode.NewFromJson(value) end

---create Go "os.FileMode"
---@param value? userdata|any
---@return os.FileMode|any "*os.FileMode"
function FileMode.NewFromUserData(value) end

-- LinkError records an error during a link or symlink or rename
-- system call and the paths that caused it.
---@class os.LinkError
local LinkError = {}
os.LinkError = LinkError

---check Type "*os.LinkError"
---@param value? any
---@return boolean
function LinkError.Check(value) end

---create Go "os.LinkError"
---@param value? any
---@return os.LinkError|any "*os.LinkError"
function LinkError.New(value) end

---create Go "os.LinkError"
---@param value? table|any
---@return os.LinkError|any "*os.LinkError"
function LinkError.NewFromTable(value) end

---create Go "os.LinkError"
---@param value? string|any
---@return os.LinkError|any "*os.LinkError"
function LinkError.NewFromJson(value) end

---create Go "os.LinkError"
---@param value? userdata|any
---@return os.LinkError|any "*os.LinkError"
function LinkError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
LinkError.Err = nil

---New
---string
---@type string|any
LinkError.New = nil

---Old
---string
---@type string|any
LinkError.Old = nil

---Op
---string
---@type string|any
LinkError.Op = nil


---Error
---func() string
---@return string|any r1 "string"
function LinkError:Error() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function LinkError:Unwrap() end

-- PathError records an error and the operation and file path that caused it.
---@class os.PathError
local PathError = {}
os.PathError = PathError

---check Type "*os.PathError"
---@param value? any
---@return boolean
function PathError.Check(value) end

---create Go "os.PathError"
---@param value? any
---@return os.PathError|any "*os.PathError"
function PathError.New(value) end

---create Go "os.PathError"
---@param value? table|any
---@return os.PathError|any "*os.PathError"
function PathError.NewFromTable(value) end

---create Go "os.PathError"
---@param value? string|any
---@return os.PathError|any "*os.PathError"
function PathError.NewFromJson(value) end

---create Go "os.PathError"
---@param value? userdata|any
---@return os.PathError|any "*os.PathError"
function PathError.NewFromUserData(value) end

-- ProcAttr holds the attributes that will be applied to a new process
-- started by StartProcess.
---@class os.ProcAttr
local ProcAttr = {}
os.ProcAttr = ProcAttr

---check Type "*os.ProcAttr"
---@param value? any
---@return boolean
function ProcAttr.Check(value) end

---create Go "os.ProcAttr"
---@param value? any
---@return os.ProcAttr|any "*os.ProcAttr"
function ProcAttr.New(value) end

---create Go "os.ProcAttr"
---@param value? table|any
---@return os.ProcAttr|any "*os.ProcAttr"
function ProcAttr.NewFromTable(value) end

---create Go "os.ProcAttr"
---@param value? string|any
---@return os.ProcAttr|any "*os.ProcAttr"
function ProcAttr.NewFromJson(value) end

---create Go "os.ProcAttr"
---@param value? userdata|any
---@return os.ProcAttr|any "*os.ProcAttr"
function ProcAttr.NewFromUserData(value) end

---Dir
---string
-- If Dir is non-empty, the child changes into the directory before
-- creating the process.
---@type string|any
ProcAttr.Dir = nil

---Env
---[]string
-- If Env is non-nil, it gives the environment variables for the
-- new process in the form returned by Environ.
-- If it is nil, the result of Environ will be used.
---@type string[]|any
ProcAttr.Env = nil

---Files
---[]*os.File
-- Files specifies the open files inherited by the new process. The
-- first three entries correspond to standard input, standard output, and
-- standard error. An implementation may support additional entries,
-- depending on the underlying operating system. A nil entry corresponds
-- to that file being closed when the process starts.
-- On Unix systems, StartProcess will change these File values
-- to blocking mode, which means that SetDeadline will stop working
-- and calling Close will not interrupt a Read or Write.
---@type os.File[]|any
ProcAttr.Files = nil

---Sys
---*syscall.SysProcAttr
-- Operating system-specific process creation attributes.
-- Note that setting this field means that your program
-- may not execute properly or even compile on some
-- operating systems.
---@type syscall.SysProcAttr|any
ProcAttr.Sys = nil

-- Process stores the information about a process created by [StartProcess].
---@class os.Process
local Process = {}
os.Process = Process

---check Type "*os.Process"
---@param value? any
---@return boolean
function Process.Check(value) end

---create Go "os.Process"
---@param value? any
---@return os.Process|any "*os.Process"
function Process.New(value) end

---create Go "os.Process"
---@param value? table|any
---@return os.Process|any "*os.Process"
function Process.NewFromTable(value) end

---create Go "os.Process"
---@param value? string|any
---@return os.Process|any "*os.Process"
function Process.NewFromJson(value) end

---create Go "os.Process"
---@param value? userdata|any
---@return os.Process|any "*os.Process"
function Process.NewFromUserData(value) end

---Pid
---int
---@type number|any
Process.Pid = nil


---Kill
---func() error
-- Kill causes the [Process] to exit immediately. Kill does not wait until
-- the Process has actually exited. This only kills the Process itself,
-- not any other processes it may have started.
---@return string|nil|any r1 "error"
function Process:Kill() end


---Release
---func() error
-- Release releases any resources associated with the [Process] p,
-- rendering it unusable in the future.
-- Release only needs to be called if [Process.Wait] is not.
---@return string|nil|any r1 "error"
function Process:Release() end


---Signal
---func(os.Signal) error
-- Signal sends a signal to the [Process].
-- Sending [Interrupt] on Windows is not implemented.
---@param sig os.Signal|any "os.Signal"
---@return string|nil|any r1 "error"
function Process:Signal(sig) end


---Wait
---func() (*os.ProcessState, error)
-- Wait waits for the [Process] to exit, and then returns a
-- ProcessState describing its status and an error, if any.
-- Wait releases any resources associated with the Process.
-- On most operating systems, the Process must be a child
-- of the current process or an error will be returned.
---@return os.ProcessState|any r1 "*os.ProcessState"
---@return string|nil|any r2 "error"
function Process:Wait() end

-- ProcessState stores information about a process, as reported by Wait.
---@class os.ProcessState
local ProcessState = {}
os.ProcessState = ProcessState

---check Type "*os.ProcessState"
---@param value? any
---@return boolean
function ProcessState.Check(value) end

---create Go "os.ProcessState"
---@param value? any
---@return os.ProcessState|any "*os.ProcessState"
function ProcessState.New(value) end

---create Go "os.ProcessState"
---@param value? table|any
---@return os.ProcessState|any "*os.ProcessState"
function ProcessState.NewFromTable(value) end

---create Go "os.ProcessState"
---@param value? string|any
---@return os.ProcessState|any "*os.ProcessState"
function ProcessState.NewFromJson(value) end

---create Go "os.ProcessState"
---@param value? userdata|any
---@return os.ProcessState|any "*os.ProcessState"
function ProcessState.NewFromUserData(value) end


---ExitCode
---func() int
-- ExitCode returns the exit code of the exited process, or -1
-- if the process hasn't exited or was terminated by a signal.
---@return number|any r1 "int"
function ProcessState:ExitCode() end


---Exited
---func() bool
-- Exited reports whether the program has exited.
-- On Unix systems this reports true if the program exited due to calling exit,
-- but false if the program terminated due to a signal.
---@return boolean|any r1 "bool"
function ProcessState:Exited() end


---Pid
---func() int
-- Pid returns the process id of the exited process.
---@return number|any r1 "int"
function ProcessState:Pid() end


---String
---func() string
---@return string|any r1 "string"
function ProcessState:String() end


---Success
---func() bool
-- Success reports whether the program exited successfully,
-- such as with exit status 0 on Unix.
---@return boolean|any r1 "bool"
function ProcessState:Success() end


---Sys
---func() any
-- Sys returns system-dependent exit information about
-- the process. Convert it to the appropriate underlying
-- type, such as [syscall.WaitStatus] on Unix, to access its contents.
---@return any|any r1 "any"
function ProcessState:Sys() end


---SysUsage
---func() any
-- SysUsage returns system-dependent resource usage information about
-- the exited process. Convert it to the appropriate underlying
-- type, such as [*syscall.Rusage] on Unix, to access its contents.
-- (On Unix, *syscall.Rusage matches struct rusage as defined in the
-- getrusage(2) manual page.)
---@return any|any r1 "any"
function ProcessState:SysUsage() end


---SystemTime
---func() time.Duration
-- SystemTime returns the system CPU time of the exited process and its children.
---@return number|any r1 "time.Duration"
function ProcessState:SystemTime() end


---UserTime
---func() time.Duration
-- UserTime returns the user CPU time of the exited process and its children.
---@return number|any r1 "time.Duration"
function ProcessState:UserTime() end

-- Root may be used to only access files within a single directory tree.
-- 
-- Methods on Root can only access files and directories beneath a root directory.
-- If any component of a file name passed to a method of Root references a location
-- outside the root, the method returns an error.
-- File names may reference the directory itself (.).
-- 
-- Methods on Root will follow symbolic links, but symbolic links may not
-- reference a location outside the root.
-- Symbolic links must not be absolute.
-- 
-- Methods on Root do not prohibit traversal of filesystem boundaries,
-- Linux bind mounts, /proc special files, or access to Unix device files.
-- 
-- Methods on Root are safe to be used from multiple goroutines simultaneously.
-- 
-- On most platforms, creating a Root opens a file descriptor or handle referencing
-- the directory. If the directory is moved, methods on Root reference the original
-- directory in its new location.
-- 
-- Root's behavior differs on some platforms:
-- 
--   - When GOOS=windows, file names may not reference Windows reserved device names
--     such as NUL and COM1.
--   - When GOOS=js, Root is vulnerable to TOCTOU (time-of-check-time-of-use)
--     attacks in symlink validation, and cannot ensure that operations will not
--     escape the root.
--   - When GOOS=plan9 or GOOS=js, Root does not track directories across renames.
--     On these platforms, a Root references a directory name, not a file descriptor.
---@class os.Root
local Root = {}
os.Root = Root

---check Type "*os.Root"
---@param value? any
---@return boolean
function Root.Check(value) end

---create Go "os.Root"
---@param value? any
---@return os.Root|any "*os.Root"
function Root.New(value) end

---create Go "os.Root"
---@param value? table|any
---@return os.Root|any "*os.Root"
function Root.NewFromTable(value) end

---create Go "os.Root"
---@param value? string|any
---@return os.Root|any "*os.Root"
function Root.NewFromJson(value) end

---create Go "os.Root"
---@param value? userdata|any
---@return os.Root|any "*os.Root"
function Root.NewFromUserData(value) end


---Close
---func() error
-- Close closes the Root.
-- After Close is called, methods on Root return errors.
---@return string|nil|any r1 "error"
function Root:Close() end


---Create
---func(string) (*os.File, error)
-- Create creates or truncates the named file in the root.
-- See [Create] for more details.
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function Root:Create(name) end


---FS
---func() fs.FS
-- FS returns a file system (an fs.FS) for the tree of files in the root.
-- 
-- The result implements [io/fs.StatFS], [io/fs.ReadFileFS] and
-- [io/fs.ReadDirFS].
---@return fs.FS|any r1 "fs.FS"
function Root:FS() end


---Lstat
---func(string) (fs.FileInfo, error)
-- Lstat returns a [FileInfo] describing the named file in the root.
-- If the file is a symbolic link, the returned FileInfo
-- describes the symbolic link.
-- See [Lstat] for more details.
---@param name string|any "string"
---@return os.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function Root:Lstat(name) end


---Mkdir
---func(string, fs.FileMode) error
-- Mkdir creates a new directory in the root
-- with the specified name and permission bits (before umask).
-- See [Mkdir] for more details.
-- 
-- If perm contains bits other than the nine least-significant bits (0o777),
-- OpenFile returns an error.
---@param name string|any "string"
---@param perm os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function Root:Mkdir(name, perm) end


---Name
---func() string
-- Name returns the name of the directory presented to OpenRoot.
-- 
-- It is safe to call Name after [Close].
---@return string|any r1 "string"
function Root:Name() end


---Open
---func(string) (*os.File, error)
-- Open opens the named file in the root for reading.
-- See [Open] for more details.
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function Root:Open(name) end


---OpenFile
---func(string, int, fs.FileMode) (*os.File, error)
-- OpenFile opens the named file in the root.
-- See [OpenFile] for more details.
-- 
-- If perm contains bits other than the nine least-significant bits (0o777),
-- OpenFile returns an error.
---@param name string|any "string"
---@param flag number|any "int"
---@param perm os.FileMode|any "fs.FileMode"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function Root:OpenFile(name, flag, perm) end


---OpenRoot
---func(string) (*os.Root, error)
-- OpenRoot opens the named directory in the root.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@return os.Root|any r1 "*os.Root"
---@return string|nil|any r2 "error"
function Root:OpenRoot(name) end


---Remove
---func(string) error
-- Remove removes the named file or (empty) directory in the root.
-- See [Remove] for more details.
---@param name string|any "string"
---@return string|nil|any r1 "error"
function Root:Remove(name) end


---Stat
---func(string) (fs.FileInfo, error)
-- Stat returns a [FileInfo] describing the named file in the root.
-- See [Stat] for more details.
---@param name string|any "string"
---@return os.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function Root:Stat(name) end

-- A Signal represents an operating system signal.
-- The usual underlying implementation is operating system-dependent:
-- on Unix it is syscall.Signal.
---@class os.Signal
local Signal = {}
os.Signal = Signal

---check Type "os.Signal"
---@param value? any
---@return boolean
function Signal.Check(value) end

---create Go "os.Signal"
---@param value? any
---@return os.Signal|any "os.Signal"
function Signal.New(value) end

---create Go "os.Signal"
---@param value? table|any
---@return os.Signal|any "os.Signal"
function Signal.NewFromTable(value) end

---create Go "os.Signal"
---@param value? string|any
---@return os.Signal|any "os.Signal"
function Signal.NewFromJson(value) end

---create Go "os.Signal"
---@param value? userdata|any
---@return os.Signal|any "os.Signal"
function Signal.NewFromUserData(value) end


---Signal
---func()
-- to distinguish from other Stringers
function Signal:Signal() end


---String
---func() string
---@return string|any r1 "string"
function Signal:String() end

-- SyscallError records an error from a specific system call.
---@class os.SyscallError
local SyscallError = {}
os.SyscallError = SyscallError

---check Type "*os.SyscallError"
---@param value? any
---@return boolean
function SyscallError.Check(value) end

---create Go "os.SyscallError"
---@param value? any
---@return os.SyscallError|any "*os.SyscallError"
function SyscallError.New(value) end

---create Go "os.SyscallError"
---@param value? table|any
---@return os.SyscallError|any "*os.SyscallError"
function SyscallError.NewFromTable(value) end

---create Go "os.SyscallError"
---@param value? string|any
---@return os.SyscallError|any "*os.SyscallError"
function SyscallError.NewFromJson(value) end

---create Go "os.SyscallError"
---@param value? userdata|any
---@return os.SyscallError|any "*os.SyscallError"
function SyscallError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
SyscallError.Err = nil

---Syscall
---string
---@type string|any
SyscallError.Syscall = nil


---Error
---func() string
---@return string|any r1 "string"
function SyscallError:Error() end


---Timeout
---func() bool
-- Timeout reports whether this error represents a timeout.
---@return boolean|any r1 "bool"
function SyscallError:Timeout() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function SyscallError:Unwrap() end


-- Chdir changes the current working directory to the named directory.
-- If there is an error, it will be of type *PathError.

---Chdir
---func(string) error
-- Chdir changes the current working directory to the named directory.
-- If there is an error, it will be of type *PathError.
---@param dir string|any "string"
---@return string|nil|any r1 "error"
function os.Chdir(dir) end


-- Chmod changes the mode of the named file to mode.
-- If the file is a symbolic link, it changes the mode of the link's target.
-- If there is an error, it will be of type *PathError.
-- 
-- A different subset of the mode bits are used, depending on the
-- operating system.
-- 
-- On Unix, the mode's permission bits, ModeSetuid, ModeSetgid, and
-- ModeSticky are used.
-- 
-- On Windows, only the 0o200 bit (owner writable) of mode is used; it
-- controls whether the file's read-only attribute is set or cleared.
-- The other bits are currently unused. For compatibility with Go 1.12
-- and earlier, use a non-zero mode. Use mode 0o400 for a read-only
-- file and 0o600 for a readable+writable file.
-- 
-- On Plan 9, the mode's permission bits, ModeAppend, ModeExclusive,
-- and ModeTemporary are used.

---Chmod
---func(string, fs.FileMode) error
-- Chmod changes the mode of the named file to mode.
-- If the file is a symbolic link, it changes the mode of the link's target.
-- If there is an error, it will be of type *PathError.
-- 
-- A different subset of the mode bits are used, depending on the
-- operating system.
-- 
-- On Unix, the mode's permission bits, ModeSetuid, ModeSetgid, and
-- ModeSticky are used.
-- 
-- On Windows, only the 0o200 bit (owner writable) of mode is used; it
-- controls whether the file's read-only attribute is set or cleared.
-- The other bits are currently unused. For compatibility with Go 1.12
-- and earlier, use a non-zero mode. Use mode 0o400 for a read-only
-- file and 0o600 for a readable+writable file.
-- 
-- On Plan 9, the mode's permission bits, ModeAppend, ModeExclusive,
-- and ModeTemporary are used.
---@param name string|any "string"
---@param mode os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function os.Chmod(name, mode) end


-- Chown changes the numeric uid and gid of the named file.
-- If the file is a symbolic link, it changes the uid and gid of the link's target.
-- A uid or gid of -1 means to not change that value.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows or Plan 9, Chown always returns the [syscall.EWINDOWS] or
-- EPLAN9 error, wrapped in *PathError.

---Chown
---func(string, int, int) error
-- Chown changes the numeric uid and gid of the named file.
-- If the file is a symbolic link, it changes the uid and gid of the link's target.
-- A uid or gid of -1 means to not change that value.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows or Plan 9, Chown always returns the [syscall.EWINDOWS] or
-- EPLAN9 error, wrapped in *PathError.
---@param name string|any "string"
---@param uid number|any "int"
---@param gid number|any "int"
---@return string|nil|any r1 "error"
function os.Chown(name, uid, gid) end


-- Chtimes changes the access and modification times of the named
-- file, similar to the Unix utime() or utimes() functions.
-- A zero [time.Time] value will leave the corresponding file time unchanged.
-- 
-- The underlying filesystem may truncate or round the values to a
-- less precise time unit.
-- If there is an error, it will be of type [*PathError].

---Chtimes
---func(string, time.Time, time.Time) error
-- Chtimes changes the access and modification times of the named
-- file, similar to the Unix utime() or utimes() functions.
-- A zero [time.Time] value will leave the corresponding file time unchanged.
-- 
-- The underlying filesystem may truncate or round the values to a
-- less precise time unit.
-- If there is an error, it will be of type [*PathError].
---@param name string|any "string"
---@param atime time.Time|any "time.Time"
---@param mtime time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function os.Chtimes(name, atime, mtime) end


-- Clearenv deletes all environment variables.

---Clearenv
---func()
-- Clearenv deletes all environment variables.
function os.Clearenv() end


-- CopyFS copies the file system fsys into the directory dir,
-- creating dir if necessary.
-- 
-- Files are created with mode 0o666 plus any execute permissions
-- from the source, and directories are created with mode 0o777
-- (before umask).
-- 
-- CopyFS will not overwrite existing files. If a file name in fsys
-- already exists in the destination, CopyFS will return an error
-- such that errors.Is(err, fs.ErrExist) will be true.
-- 
-- Symbolic links in fsys are not supported. A *PathError with Err set
-- to ErrInvalid is returned when copying from a symbolic link.
-- 
-- Symbolic links in dir are followed.
-- 
-- New files added to fsys (including if dir is a subdirectory of fsys)
-- while CopyFS is running are not guaranteed to be copied.
-- 
-- Copying stops at and returns the first error encountered.

---CopyFS
---func(string, fs.FS) error
-- CopyFS copies the file system fsys into the directory dir,
-- creating dir if necessary.
-- 
-- Files are created with mode 0o666 plus any execute permissions
-- from the source, and directories are created with mode 0o777
-- (before umask).
-- 
-- CopyFS will not overwrite existing files. If a file name in fsys
-- already exists in the destination, CopyFS will return an error
-- such that errors.Is(err, fs.ErrExist) will be true.
-- 
-- Symbolic links in fsys are not supported. A *PathError with Err set
-- to ErrInvalid is returned when copying from a symbolic link.
-- 
-- Symbolic links in dir are followed.
-- 
-- New files added to fsys (including if dir is a subdirectory of fsys)
-- while CopyFS is running are not guaranteed to be copied.
-- 
-- Copying stops at and returns the first error encountered.
---@param dir string|any "string"
---@param fsys fs.FS|any "fs.FS"
---@return string|nil|any r1 "error"
function os.CopyFS(dir, fsys) end


-- Create creates or truncates the named file. If the file already exists,
-- it is truncated. If the file does not exist, it is created with mode 0o666
-- (before umask). If successful, methods on the returned File can
-- be used for I/O; the associated file descriptor has mode O_RDWR.
-- The directory containing the file must already exist.
-- If there is an error, it will be of type *PathError.

---Create
---func(string) (*os.File, error)
-- Create creates or truncates the named file. If the file already exists,
-- it is truncated. If the file does not exist, it is created with mode 0o666
-- (before umask). If successful, methods on the returned File can
-- be used for I/O; the associated file descriptor has mode O_RDWR.
-- The directory containing the file must already exist.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function os.Create(name) end


-- CreateTemp creates a new temporary file in the directory dir,
-- opens the file for reading and writing, and returns the resulting file.
-- The filename is generated by taking pattern and adding a random string to the end.
-- If pattern includes a "*", the random string replaces the last "*".
-- The file is created with mode 0o600 (before umask).
-- If dir is the empty string, CreateTemp uses the default directory for temporary files, as returned by [TempDir].
-- Multiple programs or goroutines calling CreateTemp simultaneously will not choose the same file.
-- The caller can use the file's Name method to find the pathname of the file.
-- It is the caller's responsibility to remove the file when it is no longer needed.

---CreateTemp
---func(string, string) (*os.File, error)
-- CreateTemp creates a new temporary file in the directory dir,
-- opens the file for reading and writing, and returns the resulting file.
-- The filename is generated by taking pattern and adding a random string to the end.
-- If pattern includes a "*", the random string replaces the last "*".
-- The file is created with mode 0o600 (before umask).
-- If dir is the empty string, CreateTemp uses the default directory for temporary files, as returned by [TempDir].
-- Multiple programs or goroutines calling CreateTemp simultaneously will not choose the same file.
-- The caller can use the file's Name method to find the pathname of the file.
-- It is the caller's responsibility to remove the file when it is no longer needed.
---@param dir string|any "string"
---@param pattern string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function os.CreateTemp(dir, pattern) end


-- DirFS returns a file system (an fs.FS) for the tree of files rooted at the directory dir.
-- 
-- Note that DirFS("/prefix") only guarantees that the Open calls it makes to the
-- operating system will begin with "/prefix": DirFS("/prefix").Open("file") is the
-- same as os.Open("/prefix/file"). So if /prefix/file is a symbolic link pointing outside
-- the /prefix tree, then using DirFS does not stop the access any more than using
-- os.Open does. Additionally, the root of the fs.FS returned for a relative path,
-- DirFS("prefix"), will be affected by later calls to Chdir. DirFS is therefore not
-- a general substitute for a chroot-style security mechanism when the directory tree
-- contains arbitrary content.
-- 
-- Use [Root.FS] to obtain a fs.FS that prevents escapes from the tree via symbolic links.
-- 
-- The directory dir must not be "".
-- 
-- The result implements [io/fs.StatFS], [io/fs.ReadFileFS] and
-- [io/fs.ReadDirFS].

---DirFS
---func(string) fs.FS
-- DirFS returns a file system (an fs.FS) for the tree of files rooted at the directory dir.
-- 
-- Note that DirFS("/prefix") only guarantees that the Open calls it makes to the
-- operating system will begin with "/prefix": DirFS("/prefix").Open("file") is the
-- same as os.Open("/prefix/file"). So if /prefix/file is a symbolic link pointing outside
-- the /prefix tree, then using DirFS does not stop the access any more than using
-- os.Open does. Additionally, the root of the fs.FS returned for a relative path,
-- DirFS("prefix"), will be affected by later calls to Chdir. DirFS is therefore not
-- a general substitute for a chroot-style security mechanism when the directory tree
-- contains arbitrary content.
-- 
-- Use [Root.FS] to obtain a fs.FS that prevents escapes from the tree via symbolic links.
-- 
-- The directory dir must not be "".
-- 
-- The result implements [io/fs.StatFS], [io/fs.ReadFileFS] and
-- [io/fs.ReadDirFS].
---@param dir string|any "string"
---@return fs.FS|any r1 "fs.FS"
function os.DirFS(dir) end


-- Environ returns a copy of strings representing the environment,
-- in the form "key=value".

---Environ
---func() []string
-- Environ returns a copy of strings representing the environment,
-- in the form "key=value".
---@return string[]|any r1 "[]string"
function os.Environ() end


-- Executable returns the path name for the executable that started
-- the current process. There is no guarantee that the path is still
-- pointing to the correct executable. If a symlink was used to start
-- the process, depending on the operating system, the result might
-- be the symlink or the path it pointed to. If a stable result is
-- needed, [path/filepath.EvalSymlinks] might help.
-- 
-- Executable returns an absolute path unless an error occurred.
-- 
-- The main use case is finding resources located relative to an
-- executable.

---Executable
---func() (string, error)
-- Executable returns the path name for the executable that started
-- the current process. There is no guarantee that the path is still
-- pointing to the correct executable. If a symlink was used to start
-- the process, depending on the operating system, the result might
-- be the symlink or the path it pointed to. If a stable result is
-- needed, [path/filepath.EvalSymlinks] might help.
-- 
-- Executable returns an absolute path unless an error occurred.
-- 
-- The main use case is finding resources located relative to an
-- executable.
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.Executable() end


-- Exit causes the current program to exit with the given status code.
-- Conventionally, code zero indicates success, non-zero an error.
-- The program terminates immediately; deferred functions are not run.
-- 
-- For portability, the status code should be in the range [0, 125].

---Exit
---func(int)
-- Exit causes the current program to exit with the given status code.
-- Conventionally, code zero indicates success, non-zero an error.
-- The program terminates immediately; deferred functions are not run.
-- 
-- For portability, the status code should be in the range [0, 125].
---@param code number|any "int"
function os.Exit(code) end


-- Expand replaces ${var} or $var in the string based on the mapping function.
-- For example, [os.ExpandEnv](s) is equivalent to [os.Expand](s, [os.Getenv]).

---Expand
---func(string, func(string) string) string
-- Expand replaces ${var} or $var in the string based on the mapping function.
-- For example, [os.ExpandEnv](s) is equivalent to [os.Expand](s, [os.Getenv]).
---@param s string|any "string"
---@param mapping function|any "func(string) string"
---@return string|any r1 "string"
function os.Expand(s, mapping) end


-- ExpandEnv replaces ${var} or $var in the string according to the values
-- of the current environment variables. References to undefined
-- variables are replaced by the empty string.

---ExpandEnv
---func(string) string
-- ExpandEnv replaces ${var} or $var in the string according to the values
-- of the current environment variables. References to undefined
-- variables are replaced by the empty string.
---@param s string|any "string"
---@return string|any r1 "string"
function os.ExpandEnv(s) end


-- FindProcess looks for a running process by its pid.
-- 
-- The [Process] it returns can be used to obtain information
-- about the underlying operating system process.
-- 
-- On Unix systems, FindProcess always succeeds and returns a Process
-- for the given pid, regardless of whether the process exists. To test whether
-- the process actually exists, see whether p.Signal(syscall.Signal(0)) reports
-- an error.

---FindProcess
---func(int) (*os.Process, error)
-- FindProcess looks for a running process by its pid.
-- 
-- The [Process] it returns can be used to obtain information
-- about the underlying operating system process.
-- 
-- On Unix systems, FindProcess always succeeds and returns a Process
-- for the given pid, regardless of whether the process exists. To test whether
-- the process actually exists, see whether p.Signal(syscall.Signal(0)) reports
-- an error.
---@param pid number|any "int"
---@return os.Process|any r1 "*os.Process"
---@return string|nil|any r2 "error"
function os.FindProcess(pid) end


-- Getegid returns the numeric effective group id of the caller.
-- 
-- On Windows, it returns -1.

---Getegid
---func() int
-- Getegid returns the numeric effective group id of the caller.
-- 
-- On Windows, it returns -1.
---@return number|any r1 "int"
function os.Getegid() end


-- Getenv retrieves the value of the environment variable named by the key.
-- It returns the value, which will be empty if the variable is not present.
-- To distinguish between an empty value and an unset value, use [LookupEnv].

---Getenv
---func(string) string
-- Getenv retrieves the value of the environment variable named by the key.
-- It returns the value, which will be empty if the variable is not present.
-- To distinguish between an empty value and an unset value, use [LookupEnv].
---@param key string|any "string"
---@return string|any r1 "string"
function os.Getenv(key) end


-- Geteuid returns the numeric effective user id of the caller.
-- 
-- On Windows, it returns -1.

---Geteuid
---func() int
-- Geteuid returns the numeric effective user id of the caller.
-- 
-- On Windows, it returns -1.
---@return number|any r1 "int"
function os.Geteuid() end


-- Getgid returns the numeric group id of the caller.
-- 
-- On Windows, it returns -1.

---Getgid
---func() int
-- Getgid returns the numeric group id of the caller.
-- 
-- On Windows, it returns -1.
---@return number|any r1 "int"
function os.Getgid() end


-- Getgroups returns a list of the numeric ids of groups that the caller belongs to.
-- 
-- On Windows, it returns [syscall.EWINDOWS]. See the [os/user] package
-- for a possible alternative.

---Getgroups
---func() ([]int, error)
-- Getgroups returns a list of the numeric ids of groups that the caller belongs to.
-- 
-- On Windows, it returns [syscall.EWINDOWS]. See the [os/user] package
-- for a possible alternative.
---@return int[]|any r1 "[]int"
---@return string|nil|any r2 "error"
function os.Getgroups() end


-- Getpagesize returns the underlying system's memory page size.

---Getpagesize
---func() int
-- Getpagesize returns the underlying system's memory page size.
---@return number|any r1 "int"
function os.Getpagesize() end


-- Getpid returns the process id of the caller.

---Getpid
---func() int
-- Getpid returns the process id of the caller.
---@return number|any r1 "int"
function os.Getpid() end


-- Getppid returns the process id of the caller's parent.

---Getppid
---func() int
-- Getppid returns the process id of the caller's parent.
---@return number|any r1 "int"
function os.Getppid() end


-- Getuid returns the numeric user id of the caller.
-- 
-- On Windows, it returns -1.

---Getuid
---func() int
-- Getuid returns the numeric user id of the caller.
-- 
-- On Windows, it returns -1.
---@return number|any r1 "int"
function os.Getuid() end


-- Getwd returns an absolute path name corresponding to the
-- current directory. If the current directory can be
-- reached via multiple paths (due to symbolic links),
-- Getwd may return any one of them.
-- 
-- On Unix platforms, if the environment variable PWD
-- provides an absolute name, and it is a name of the
-- current directory, it is returned.

---Getwd
---func() (string, error)
-- Getwd returns an absolute path name corresponding to the
-- current directory. If the current directory can be
-- reached via multiple paths (due to symbolic links),
-- Getwd may return any one of them.
-- 
-- On Unix platforms, if the environment variable PWD
-- provides an absolute name, and it is a name of the
-- current directory, it is returned.
---@return string|any dir "string"
---@return string|nil|any err "error"
function os.Getwd() end


-- Hostname returns the host name reported by the kernel.

---Hostname
---func() (string, error)
-- Hostname returns the host name reported by the kernel.
---@return string|any name "string"
---@return string|nil|any err "error"
function os.Hostname() end


-- IsExist returns a boolean indicating whether its argument is known to report
-- that a file or directory already exists. It is satisfied by [ErrExist] as
-- well as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrExist).

---IsExist
---func(error) bool
-- IsExist returns a boolean indicating whether its argument is known to report
-- that a file or directory already exists. It is satisfied by [ErrExist] as
-- well as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrExist).
---@param err string|nil|any "error"
---@return boolean|any r1 "bool"
function os.IsExist(err) end


-- IsNotExist returns a boolean indicating whether its argument is known to
-- report that a file or directory does not exist. It is satisfied by
-- [ErrNotExist] as well as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrNotExist).

---IsNotExist
---func(error) bool
-- IsNotExist returns a boolean indicating whether its argument is known to
-- report that a file or directory does not exist. It is satisfied by
-- [ErrNotExist] as well as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrNotExist).
---@param err string|nil|any "error"
---@return boolean|any r1 "bool"
function os.IsNotExist(err) end


-- IsPathSeparator reports whether c is a directory separator character.

---IsPathSeparator
---func(uint8) bool
-- IsPathSeparator reports whether c is a directory separator character.
---@param c number|any "uint8"
---@return boolean|any r1 "bool"
function os.IsPathSeparator(c) end


-- IsPermission returns a boolean indicating whether its argument is known to
-- report that permission is denied. It is satisfied by [ErrPermission] as well
-- as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrPermission).

---IsPermission
---func(error) bool
-- IsPermission returns a boolean indicating whether its argument is known to
-- report that permission is denied. It is satisfied by [ErrPermission] as well
-- as some syscall errors.
-- 
-- This function predates [errors.Is]. It only supports errors returned by
-- the os package. New code should use errors.Is(err, fs.ErrPermission).
---@param err string|nil|any "error"
---@return boolean|any r1 "bool"
function os.IsPermission(err) end


-- IsTimeout returns a boolean indicating whether its argument is known
-- to report that a timeout occurred.
-- 
-- This function predates [errors.Is], and the notion of whether an
-- error indicates a timeout can be ambiguous. For example, the Unix
-- error EWOULDBLOCK sometimes indicates a timeout and sometimes does not.
-- New code should use errors.Is with a value appropriate to the call
-- returning the error, such as [os.ErrDeadlineExceeded].

---IsTimeout
---func(error) bool
-- IsTimeout returns a boolean indicating whether its argument is known
-- to report that a timeout occurred.
-- 
-- This function predates [errors.Is], and the notion of whether an
-- error indicates a timeout can be ambiguous. For example, the Unix
-- error EWOULDBLOCK sometimes indicates a timeout and sometimes does not.
-- New code should use errors.Is with a value appropriate to the call
-- returning the error, such as [os.ErrDeadlineExceeded].
---@param err string|nil|any "error"
---@return boolean|any r1 "bool"
function os.IsTimeout(err) end


-- Lchown changes the numeric uid and gid of the named file.
-- If the file is a symbolic link, it changes the uid and gid of the link itself.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows, it always returns the [syscall.EWINDOWS] error, wrapped
-- in *PathError.

---Lchown
---func(string, int, int) error
-- Lchown changes the numeric uid and gid of the named file.
-- If the file is a symbolic link, it changes the uid and gid of the link itself.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows, it always returns the [syscall.EWINDOWS] error, wrapped
-- in *PathError.
---@param name string|any "string"
---@param uid number|any "int"
---@param gid number|any "int"
---@return string|nil|any r1 "error"
function os.Lchown(name, uid, gid) end


-- Link creates newname as a hard link to the oldname file.
-- If there is an error, it will be of type *LinkError.

---Link
---func(string, string) error
-- Link creates newname as a hard link to the oldname file.
-- If there is an error, it will be of type *LinkError.
---@param oldname string|any "string"
---@param newname string|any "string"
---@return string|nil|any r1 "error"
function os.Link(oldname, newname) end


-- LookupEnv retrieves the value of the environment variable named
-- by the key. If the variable is present in the environment the
-- value (which may be empty) is returned and the boolean is true.
-- Otherwise the returned value will be empty and the boolean will
-- be false.

---LookupEnv
---func(string) (string, bool)
-- LookupEnv retrieves the value of the environment variable named
-- by the key. If the variable is present in the environment the
-- value (which may be empty) is returned and the boolean is true.
-- Otherwise the returned value will be empty and the boolean will
-- be false.
---@param key string|any "string"
---@return string|any r1 "string"
---@return boolean|any r2 "bool"
function os.LookupEnv(key) end


-- Lstat returns a [FileInfo] describing the named file.
-- If the file is a symbolic link, the returned FileInfo
-- describes the symbolic link. Lstat makes no attempt to follow the link.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows, if the file is a reparse point that is a surrogate for another
-- named entity (such as a symbolic link or mounted folder), the returned
-- FileInfo describes the reparse point, and makes no attempt to resolve it.

---Lstat
---func(string) (fs.FileInfo, error)
-- Lstat returns a [FileInfo] describing the named file.
-- If the file is a symbolic link, the returned FileInfo
-- describes the symbolic link. Lstat makes no attempt to follow the link.
-- If there is an error, it will be of type [*PathError].
-- 
-- On Windows, if the file is a reparse point that is a surrogate for another
-- named entity (such as a symbolic link or mounted folder), the returned
-- FileInfo describes the reparse point, and makes no attempt to resolve it.
---@param name string|any "string"
---@return os.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function os.Lstat(name) end


-- Mkdir creates a new directory with the specified name and permission
-- bits (before umask).
-- If there is an error, it will be of type *PathError.

---Mkdir
---func(string, fs.FileMode) error
-- Mkdir creates a new directory with the specified name and permission
-- bits (before umask).
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@param perm os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function os.Mkdir(name, perm) end


-- MkdirAll creates a directory named path,
-- along with any necessary parents, and returns nil,
-- or else returns an error.
-- The permission bits perm (before umask) are used for all
-- directories that MkdirAll creates.
-- If path is already a directory, MkdirAll does nothing
-- and returns nil.

---MkdirAll
---func(string, fs.FileMode) error
-- MkdirAll creates a directory named path,
-- along with any necessary parents, and returns nil,
-- or else returns an error.
-- The permission bits perm (before umask) are used for all
-- directories that MkdirAll creates.
-- If path is already a directory, MkdirAll does nothing
-- and returns nil.
---@param path string|any "string"
---@param perm os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function os.MkdirAll(path, perm) end


-- MkdirTemp creates a new temporary directory in the directory dir
-- and returns the pathname of the new directory.
-- The new directory's name is generated by adding a random string to the end of pattern.
-- If pattern includes a "*", the random string replaces the last "*" instead.
-- The directory is created with mode 0o700 (before umask).
-- If dir is the empty string, MkdirTemp uses the default directory for temporary files, as returned by TempDir.
-- Multiple programs or goroutines calling MkdirTemp simultaneously will not choose the same directory.
-- It is the caller's responsibility to remove the directory when it is no longer needed.

---MkdirTemp
---func(string, string) (string, error)
-- MkdirTemp creates a new temporary directory in the directory dir
-- and returns the pathname of the new directory.
-- The new directory's name is generated by adding a random string to the end of pattern.
-- If pattern includes a "*", the random string replaces the last "*" instead.
-- The directory is created with mode 0o700 (before umask).
-- If dir is the empty string, MkdirTemp uses the default directory for temporary files, as returned by TempDir.
-- Multiple programs or goroutines calling MkdirTemp simultaneously will not choose the same directory.
-- It is the caller's responsibility to remove the directory when it is no longer needed.
---@param dir string|any "string"
---@param pattern string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.MkdirTemp(dir, pattern) end


-- NewFile returns a new File with the given file descriptor and
-- name. The returned value will be nil if fd is not a valid file
-- descriptor. On Unix systems, if the file descriptor is in
-- non-blocking mode, NewFile will attempt to return a pollable File
-- (one for which the SetDeadline methods work).
-- 
-- After passing it to NewFile, fd may become invalid under the same
-- conditions described in the comments of the Fd method, and the same
-- constraints apply.

---NewFile
---func(uintptr, string) *os.File
-- NewFile returns a new File with the given file descriptor and
-- name. The returned value will be nil if fd is not a valid file
-- descriptor. On Unix systems, if the file descriptor is in
-- non-blocking mode, NewFile will attempt to return a pollable File
-- (one for which the SetDeadline methods work).
-- 
-- After passing it to NewFile, fd may become invalid under the same
-- conditions described in the comments of the Fd method, and the same
-- constraints apply.
---@param fd number|any "uintptr"
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
function os.NewFile(fd, name) end


-- NewSyscallError returns, as an error, a new [SyscallError]
-- with the given system call name and error details.
-- As a convenience, if err is nil, NewSyscallError returns nil.

---NewSyscallError
---func(string, error) error
-- NewSyscallError returns, as an error, a new [SyscallError]
-- with the given system call name and error details.
-- As a convenience, if err is nil, NewSyscallError returns nil.
---@param syscall string|any "string"
---@param err string|nil|any "error"
---@return string|nil|any r1 "error"
function os.NewSyscallError(syscall, err) end


-- Open opens the named file for reading. If successful, methods on
-- the returned file can be used for reading; the associated file
-- descriptor has mode O_RDONLY.
-- If there is an error, it will be of type *PathError.

---Open
---func(string) (*os.File, error)
-- Open opens the named file for reading. If successful, methods on
-- the returned file can be used for reading; the associated file
-- descriptor has mode O_RDONLY.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function os.Open(name) end


-- OpenFile is the generalized open call; most users will use Open
-- or Create instead. It opens the named file with specified flag
-- (O_RDONLY etc.). If the file does not exist, and the O_CREATE flag
-- is passed, it is created with mode perm (before umask);
-- the containing directory must exist. If successful,
-- methods on the returned File can be used for I/O.
-- If there is an error, it will be of type *PathError.

---OpenFile
---func(string, int, fs.FileMode) (*os.File, error)
-- OpenFile is the generalized open call; most users will use Open
-- or Create instead. It opens the named file with specified flag
-- (O_RDONLY etc.). If the file does not exist, and the O_CREATE flag
-- is passed, it is created with mode perm (before umask);
-- the containing directory must exist. If successful,
-- methods on the returned File can be used for I/O.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@param flag number|any "int"
---@param perm os.FileMode|any "fs.FileMode"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function os.OpenFile(name, flag, perm) end


-- OpenInRoot opens the file name in the directory dir.
-- It is equivalent to OpenRoot(dir) followed by opening the file in the root.
-- 
-- OpenInRoot returns an error if any component of the name
-- references a location outside of dir.
-- 
-- See [Root] for details and limitations.

---OpenInRoot
---func(string, string) (*os.File, error)
-- OpenInRoot opens the file name in the directory dir.
-- It is equivalent to OpenRoot(dir) followed by opening the file in the root.
-- 
-- OpenInRoot returns an error if any component of the name
-- references a location outside of dir.
-- 
-- See [Root] for details and limitations.
---@param dir string|any "string"
---@param name string|any "string"
---@return os.File|any r1 "*os.File"
---@return string|nil|any r2 "error"
function os.OpenInRoot(dir, name) end


-- OpenRoot opens the named directory.
-- If there is an error, it will be of type *PathError.

---OpenRoot
---func(string) (*os.Root, error)
-- OpenRoot opens the named directory.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@return os.Root|any r1 "*os.Root"
---@return string|nil|any r2 "error"
function os.OpenRoot(name) end


-- Pipe returns a connected pair of Files; reads from r return bytes written to w.
-- It returns the files and an error, if any.

---Pipe
---func() (*os.File, *os.File, error)
-- Pipe returns a connected pair of Files; reads from r return bytes written to w.
-- It returns the files and an error, if any.
---@return os.File|any r "*os.File"
---@return os.File|any w "*os.File"
---@return string|nil|any err "error"
function os.Pipe() end


-- ReadDir reads the named directory,
-- returning all its directory entries sorted by filename.
-- If an error occurs reading the directory,
-- ReadDir returns the entries it was able to read before the error,
-- along with the error.

---ReadDir
---func(string) ([]fs.DirEntry, error)
-- ReadDir reads the named directory,
-- returning all its directory entries sorted by filename.
-- If an error occurs reading the directory,
-- ReadDir returns the entries it was able to read before the error,
-- along with the error.
---@param name string|any "string"
---@return os.DirEntry[]|any r1 "[]fs.DirEntry"
---@return string|nil|any r2 "error"
function os.ReadDir(name) end


-- ReadFile reads the named file and returns the contents.
-- A successful call returns err == nil, not err == EOF.
-- Because ReadFile reads the whole file, it does not treat an EOF from Read
-- as an error to be reported.

---ReadFile
---func(string) ([]byte, error)
-- ReadFile reads the named file and returns the contents.
-- A successful call returns err == nil, not err == EOF.
-- Because ReadFile reads the whole file, it does not treat an EOF from Read
-- as an error to be reported.
---@param name string|any "string"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function os.ReadFile(name) end


-- Readlink returns the destination of the named symbolic link.
-- If there is an error, it will be of type *PathError.
-- 
-- If the link destination is relative, Readlink returns the relative path
-- without resolving it to an absolute one.

---Readlink
---func(string) (string, error)
-- Readlink returns the destination of the named symbolic link.
-- If there is an error, it will be of type *PathError.
-- 
-- If the link destination is relative, Readlink returns the relative path
-- without resolving it to an absolute one.
---@param name string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.Readlink(name) end


-- Remove removes the named file or (empty) directory.
-- If there is an error, it will be of type *PathError.

---Remove
---func(string) error
-- Remove removes the named file or (empty) directory.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@return string|nil|any r1 "error"
function os.Remove(name) end


-- RemoveAll removes path and any children it contains.
-- It removes everything it can but returns the first error
-- it encounters. If the path does not exist, RemoveAll
-- returns nil (no error).
-- If there is an error, it will be of type [*PathError].

---RemoveAll
---func(string) error
-- RemoveAll removes path and any children it contains.
-- It removes everything it can but returns the first error
-- it encounters. If the path does not exist, RemoveAll
-- returns nil (no error).
-- If there is an error, it will be of type [*PathError].
---@param path string|any "string"
---@return string|nil|any r1 "error"
function os.RemoveAll(path) end


-- Rename renames (moves) oldpath to newpath.
-- If newpath already exists and is not a directory, Rename replaces it.
-- If newpath already exists and is a directory, Rename returns an error.
-- OS-specific restrictions may apply when oldpath and newpath are in different directories.
-- Even within the same directory, on non-Unix platforms Rename is not an atomic operation.
-- If there is an error, it will be of type *LinkError.

---Rename
---func(string, string) error
-- Rename renames (moves) oldpath to newpath.
-- If newpath already exists and is not a directory, Rename replaces it.
-- If newpath already exists and is a directory, Rename returns an error.
-- OS-specific restrictions may apply when oldpath and newpath are in different directories.
-- Even within the same directory, on non-Unix platforms Rename is not an atomic operation.
-- If there is an error, it will be of type *LinkError.
---@param oldpath string|any "string"
---@param newpath string|any "string"
---@return string|nil|any r1 "error"
function os.Rename(oldpath, newpath) end


-- SameFile reports whether fi1 and fi2 describe the same file.
-- For example, on Unix this means that the device and inode fields
-- of the two underlying structures are identical; on other systems
-- the decision may be based on the path names.
-- SameFile only applies to results returned by this package's [Stat].
-- It returns false in other cases.

---SameFile
---func(fs.FileInfo, fs.FileInfo) bool
-- SameFile reports whether fi1 and fi2 describe the same file.
-- For example, on Unix this means that the device and inode fields
-- of the two underlying structures are identical; on other systems
-- the decision may be based on the path names.
-- SameFile only applies to results returned by this package's [Stat].
-- It returns false in other cases.
---@param fi1 os.FileInfo|any "fs.FileInfo"
---@param fi2 os.FileInfo|any "fs.FileInfo"
---@return boolean|any r1 "bool"
function os.SameFile(fi1, fi2) end


-- Setenv sets the value of the environment variable named by the key.
-- It returns an error, if any.

---Setenv
---func(string, string) error
-- Setenv sets the value of the environment variable named by the key.
-- It returns an error, if any.
---@param key string|any "string"
---@param value string|any "string"
---@return string|nil|any r1 "error"
function os.Setenv(key, value) end


-- StartProcess starts a new process with the program, arguments and attributes
-- specified by name, argv and attr. The argv slice will become [os.Args] in the
-- new process, so it normally starts with the program name.
-- 
-- If the calling goroutine has locked the operating system thread
-- with [runtime.LockOSThread] and modified any inheritable OS-level
-- thread state (for example, Linux or Plan 9 name spaces), the new
-- process will inherit the caller's thread state.
-- 
-- StartProcess is a low-level interface. The [os/exec] package provides
-- higher-level interfaces.
-- 
-- If there is an error, it will be of type [*PathError].

---StartProcess
---func(string, []string, *os.ProcAttr) (*os.Process, error)
-- StartProcess starts a new process with the program, arguments and attributes
-- specified by name, argv and attr. The argv slice will become [os.Args] in the
-- new process, so it normally starts with the program name.
-- 
-- If the calling goroutine has locked the operating system thread
-- with [runtime.LockOSThread] and modified any inheritable OS-level
-- thread state (for example, Linux or Plan 9 name spaces), the new
-- process will inherit the caller's thread state.
-- 
-- StartProcess is a low-level interface. The [os/exec] package provides
-- higher-level interfaces.
-- 
-- If there is an error, it will be of type [*PathError].
---@param name string|any "string"
---@param argv string[]|any "[]string"
---@param attr os.ProcAttr|any "*os.ProcAttr"
---@return os.Process|any r1 "*os.Process"
---@return string|nil|any r2 "error"
function os.StartProcess(name, argv, attr) end


-- Stat returns a [FileInfo] describing the named file.
-- If there is an error, it will be of type [*PathError].

---Stat
---func(string) (fs.FileInfo, error)
-- Stat returns a [FileInfo] describing the named file.
-- If there is an error, it will be of type [*PathError].
---@param name string|any "string"
---@return os.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function os.Stat(name) end


-- Symlink creates newname as a symbolic link to oldname.
-- On Windows, a symlink to a non-existent oldname creates a file symlink;
-- if oldname is later created as a directory the symlink will not work.
-- If there is an error, it will be of type *LinkError.

---Symlink
---func(string, string) error
-- Symlink creates newname as a symbolic link to oldname.
-- On Windows, a symlink to a non-existent oldname creates a file symlink;
-- if oldname is later created as a directory the symlink will not work.
-- If there is an error, it will be of type *LinkError.
---@param oldname string|any "string"
---@param newname string|any "string"
---@return string|nil|any r1 "error"
function os.Symlink(oldname, newname) end


-- TempDir returns the default directory to use for temporary files.
-- 
-- On Unix systems, it returns $TMPDIR if non-empty, else /tmp.
-- On Windows, it uses GetTempPath, returning the first non-empty
-- value from %TMP%, %TEMP%, %USERPROFILE%, or the Windows directory.
-- On Plan 9, it returns /tmp.
-- 
-- The directory is neither guaranteed to exist nor have accessible
-- permissions.

---TempDir
---func() string
-- TempDir returns the default directory to use for temporary files.
-- 
-- On Unix systems, it returns $TMPDIR if non-empty, else /tmp.
-- On Windows, it uses GetTempPath, returning the first non-empty
-- value from %TMP%, %TEMP%, %USERPROFILE%, or the Windows directory.
-- On Plan 9, it returns /tmp.
-- 
-- The directory is neither guaranteed to exist nor have accessible
-- permissions.
---@return string|any r1 "string"
function os.TempDir() end


-- Truncate changes the size of the named file.
-- If the file is a symbolic link, it changes the size of the link's target.
-- If there is an error, it will be of type *PathError.

---Truncate
---func(string, int64) error
-- Truncate changes the size of the named file.
-- If the file is a symbolic link, it changes the size of the link's target.
-- If there is an error, it will be of type *PathError.
---@param name string|any "string"
---@param size number|any "int64"
---@return string|nil|any r1 "error"
function os.Truncate(name, size) end


-- Unsetenv unsets a single environment variable.

---Unsetenv
---func(string) error
-- Unsetenv unsets a single environment variable.
---@param key string|any "string"
---@return string|nil|any r1 "error"
function os.Unsetenv(key) end


-- UserCacheDir returns the default root directory to use for user-specific
-- cached data. Users should create their own application-specific subdirectory
-- within this one and use that.
-- 
-- On Unix systems, it returns $XDG_CACHE_HOME as specified by
-- https:--specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html if
-- non-empty, else $HOME/.cache.
-- On Darwin, it returns $HOME/Library/Caches.
-- On Windows, it returns %LocalAppData%.
-- On Plan 9, it returns $home/lib/cache.
-- 
-- If the location cannot be determined (for example, $HOME is not defined) or
-- the path in $XDG_CACHE_HOME is relative, then it will return an error.

---UserCacheDir
---func() (string, error)
-- UserCacheDir returns the default root directory to use for user-specific
-- cached data. Users should create their own application-specific subdirectory
-- within this one and use that.
-- 
-- On Unix systems, it returns $XDG_CACHE_HOME as specified by
-- https:--specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html if
-- non-empty, else $HOME/.cache.
-- On Darwin, it returns $HOME/Library/Caches.
-- On Windows, it returns %LocalAppData%.
-- On Plan 9, it returns $home/lib/cache.
-- 
-- If the location cannot be determined (for example, $HOME is not defined) or
-- the path in $XDG_CACHE_HOME is relative, then it will return an error.
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.UserCacheDir() end


-- UserConfigDir returns the default root directory to use for user-specific
-- configuration data. Users should create their own application-specific
-- subdirectory within this one and use that.
-- 
-- On Unix systems, it returns $XDG_CONFIG_HOME as specified by
-- https:--specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html if
-- non-empty, else $HOME/.config.
-- On Darwin, it returns $HOME/Library/Application Support.
-- On Windows, it returns %AppData%.
-- On Plan 9, it returns $home/lib.
-- 
-- If the location cannot be determined (for example, $HOME is not defined) or
-- the path in $XDG_CONFIG_HOME is relative, then it will return an error.

---UserConfigDir
---func() (string, error)
-- UserConfigDir returns the default root directory to use for user-specific
-- configuration data. Users should create their own application-specific
-- subdirectory within this one and use that.
-- 
-- On Unix systems, it returns $XDG_CONFIG_HOME as specified by
-- https:--specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html if
-- non-empty, else $HOME/.config.
-- On Darwin, it returns $HOME/Library/Application Support.
-- On Windows, it returns %AppData%.
-- On Plan 9, it returns $home/lib.
-- 
-- If the location cannot be determined (for example, $HOME is not defined) or
-- the path in $XDG_CONFIG_HOME is relative, then it will return an error.
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.UserConfigDir() end


-- UserHomeDir returns the current user's home directory.
-- 
-- On Unix, including macOS, it returns the $HOME environment variable.
-- On Windows, it returns %USERPROFILE%.
-- On Plan 9, it returns the $home environment variable.
-- 
-- If the expected variable is not set in the environment, UserHomeDir
-- returns either a platform-specific default value or a non-nil error.

---UserHomeDir
---func() (string, error)
-- UserHomeDir returns the current user's home directory.
-- 
-- On Unix, including macOS, it returns the $HOME environment variable.
-- On Windows, it returns %USERPROFILE%.
-- On Plan 9, it returns the $home environment variable.
-- 
-- If the expected variable is not set in the environment, UserHomeDir
-- returns either a platform-specific default value or a non-nil error.
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function os.UserHomeDir() end


-- WriteFile writes data to the named file, creating it if necessary.
-- If the file does not exist, WriteFile creates it with permissions perm (before umask);
-- otherwise WriteFile truncates it before writing, without changing permissions.
-- Since WriteFile requires multiple system calls to complete, a failure mid-operation
-- can leave the file in a partially written state.

---WriteFile
---func(string, []byte, fs.FileMode) error
-- WriteFile writes data to the named file, creating it if necessary.
-- If the file does not exist, WriteFile creates it with permissions perm (before umask);
-- otherwise WriteFile truncates it before writing, without changing permissions.
-- Since WriteFile requires multiple system calls to complete, a failure mid-operation
-- can leave the file in a partially written state.
---@param name string|any "string"
---@param data string|any "[]byte"
---@param perm os.FileMode|any "fs.FileMode"
---@return string|nil|any r1 "error"
function os.WriteFile(name, data, perm) end


---Args
---[]string
-- Args hold the command-line arguments, starting with the program name.
---@type string[]|any
os.Args = nil

---ErrClosed
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrClosed = nil

---ErrDeadlineExceeded
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrDeadlineExceeded = nil

---ErrExist
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrExist = nil

---ErrInvalid
---error
-- ErrInvalid indicates an invalid argument.
-- Methods on File will return this error when the receiver is nil.
---@type string|nil|any
os.ErrInvalid = nil

---ErrNoDeadline
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrNoDeadline = nil

---ErrNotExist
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrNotExist = nil

---ErrPermission
---error
-- Portable analogs of some common system call errors.
-- 
-- Errors returned from this package may be tested against these errors
-- with [errors.Is].
---@type string|nil|any
os.ErrPermission = nil

---ErrProcessDone
---error
-- ErrProcessDone indicates a [Process] has finished.
---@type string|nil|any
os.ErrProcessDone = nil

---Interrupt
---os.Signal
-- The only signal values guaranteed to be present in the os package on all
-- systems are os.Interrupt (send the process an interrupt) and os.Kill (force
-- the process to exit). On Windows, sending os.Interrupt to a process with
-- os.Process.Signal is not implemented; it will return an error instead of
-- sending a signal.
---@type os.Signal|any
os.Interrupt = nil

---Kill
---os.Signal
-- The only signal values guaranteed to be present in the os package on all
-- systems are os.Interrupt (send the process an interrupt) and os.Kill (force
-- the process to exit). On Windows, sending os.Interrupt to a process with
-- os.Process.Signal is not implemented; it will return an error instead of
-- sending a signal.
---@type os.Signal|any
os.Kill = nil

---Stderr
---*os.File
-- Stdin, Stdout, and Stderr are open Files pointing to the standard input,
-- standard output, and standard error file descriptors.
-- 
-- Note that the Go runtime writes to standard error for panics and crashes;
-- closing Stderr may cause those messages to go elsewhere, perhaps
-- to a file opened later.
---@type os.File|any
os.Stderr = nil

---Stdin
---*os.File
-- Stdin, Stdout, and Stderr are open Files pointing to the standard input,
-- standard output, and standard error file descriptors.
-- 
-- Note that the Go runtime writes to standard error for panics and crashes;
-- closing Stderr may cause those messages to go elsewhere, perhaps
-- to a file opened later.
---@type os.File|any
os.Stdin = nil

---Stdout
---*os.File
-- Stdin, Stdout, and Stderr are open Files pointing to the standard input,
-- standard output, and standard error file descriptors.
-- 
-- Note that the Go runtime writes to standard error for panics and crashes;
-- closing Stderr may cause those messages to go elsewhere, perhaps
-- to a file opened later.
---@type os.File|any
os.Stdout = nil

---DevNull
---untyped string
-- DevNull is the name of the operating system's “null device.”
-- On Unix-like systems, it is "/dev/null"; on Windows, "NUL".
---@type string|any
os.DevNull = nil

---ModeAppend
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeAppend = nil

---ModeCharDevice
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeCharDevice = nil

---ModeDevice
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeDevice = nil

---ModeDir
---fs.FileMode
-- The single letters are the abbreviations
-- used by the String method's formatting.
---@type number|any
os.ModeDir = nil

---ModeExclusive
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeExclusive = nil

---ModeIrregular
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeIrregular = nil

---ModeNamedPipe
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeNamedPipe = nil

---ModePerm
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModePerm = nil

---ModeSetgid
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeSetgid = nil

---ModeSetuid
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeSetuid = nil

---ModeSocket
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeSocket = nil

---ModeSticky
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeSticky = nil

---ModeSymlink
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeSymlink = nil

---ModeTemporary
---fs.FileMode
-- The defined file mode bits are the most significant bits of the [FileMode].
-- The nine least-significant bits are the standard Unix rwxrwxrwx permissions.
-- The values of these bits should be considered part of the public API and
-- may be used in wire protocols or disk representations: they must not be
-- changed, although new bits might be added.
---@type number|any
os.ModeTemporary = nil

---ModeType
---fs.FileMode
-- Mask for the type bits. For regular files, none will be set.
---@type number|any
os.ModeType = nil

---O_APPEND
---int
-- The remaining values may be or'ed in to control behavior.
---@type number|any
os.O_APPEND = nil

---O_CREATE
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_CREATE = nil

---O_EXCL
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_EXCL = nil

---O_RDONLY
---int
-- Exactly one of O_RDONLY, O_WRONLY, or O_RDWR must be specified.
---@type number|any
os.O_RDONLY = nil

---O_RDWR
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_RDWR = nil

---O_SYNC
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_SYNC = nil

---O_TRUNC
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_TRUNC = nil

---O_WRONLY
---int
-- Flags to OpenFile wrapping those of the underlying system. Not all
-- flags may be implemented on a given system.
---@type number|any
os.O_WRONLY = nil

---PathListSeparator
---untyped rune
---@type number|any
os.PathListSeparator = nil

---PathSeparator
---untyped rune
---@type number|any
os.PathSeparator = nil

---SEEK_CUR
---int
-- Seek whence values.
-- 
-- Deprecated: Use io.SeekStart, io.SeekCurrent, and io.SeekEnd.
---@type number|any
os.SEEK_CUR = nil

---SEEK_END
---int
-- Seek whence values.
-- 
-- Deprecated: Use io.SeekStart, io.SeekCurrent, and io.SeekEnd.
---@type number|any
os.SEEK_END = nil

---SEEK_SET
---int
-- Seek whence values.
-- 
-- Deprecated: Use io.SeekStart, io.SeekCurrent, and io.SeekEnd.
---@type number|any
os.SEEK_SET = nil


return os