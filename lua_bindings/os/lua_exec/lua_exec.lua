---@meta

error("DO NOT REQUIRE THIS FILE")


---@class exec
exec = {}

-- Cmd represents an external command being prepared or run.
-- 
-- A Cmd cannot be reused after calling its [Cmd.Run], [Cmd.Output] or [Cmd.CombinedOutput]
-- methods.
---@class exec.Cmd
local Cmd = {}
exec.Cmd = Cmd

---check Type "*exec.Cmd"
---@param value? any
---@return boolean
function Cmd.Check(value) end

---create Go "exec.Cmd"
---@param value? any
---@return exec.Cmd|any "*exec.Cmd"
function Cmd.New(value) end

---create Go "exec.Cmd"
---@param value? table|any
---@return exec.Cmd|any "*exec.Cmd"
function Cmd.NewFromTable(value) end

---create Go "exec.Cmd"
---@param value? string|any
---@return exec.Cmd|any "*exec.Cmd"
function Cmd.NewFromJson(value) end

---create Go "exec.Cmd"
---@param value? userdata|any
---@return exec.Cmd|any "*exec.Cmd"
function Cmd.NewFromUserData(value) end

---Args
---[]string
-- Args holds command line arguments, including the command as Args[0].
-- If the Args field is empty or nil, Run uses {Path}.
-- 
-- In typical use, both Path and Args are set by calling Command.
---@type string[]|any
Cmd.Args = nil

---Cancel
---func() error
-- If Cancel is non-nil, the command must have been created with
-- CommandContext and Cancel will be called when the command's
-- Context is done. By default, CommandContext sets Cancel to
-- call the Kill method on the command's Process.
-- 
-- Typically a custom Cancel will send a signal to the command's
-- Process, but it may instead take other actions to initiate cancellation,
-- such as closing a stdin or stdout pipe or sending a shutdown request on a
-- network socket.
-- 
-- If the command exits with a success status after Cancel is
-- called, and Cancel does not return an error equivalent to
-- os.ErrProcessDone, then Wait and similar methods will return a non-nil
-- error: either an error wrapping the one returned by Cancel,
-- or the error from the Context.
-- (If the command exits with a non-success status, or Cancel
-- returns an error that wraps os.ErrProcessDone, Wait and similar methods
-- continue to return the command's usual exit status.)
-- 
-- If Cancel is set to nil, nothing will happen immediately when the command's
-- Context is done, but a nonzero WaitDelay will still take effect. That may
-- be useful, for example, to work around deadlocks in commands that do not
-- support shutdown signals but are expected to always finish quickly.
-- 
-- Cancel will not be called if Start returns a non-nil error.
---@type function|any
Cmd.Cancel = nil

---Dir
---string
-- Dir specifies the working directory of the command.
-- If Dir is the empty string, Run runs the command in the
-- calling process's current directory.
-- 
-- On Unix systems, the value of Dir also determines the
-- child process's PWD environment variable if not otherwise
-- specified. A Unix process represents its working directory
-- not by name but as an implicit reference to a node in the
-- file tree. So, if the child process obtains its working
-- directory by calling a function such as C's getcwd, which
-- computes the canonical name by walking up the file tree, it
-- will not recover the original value of Dir if that value
-- was an alias involving symbolic links. However, if the
-- child process calls Go's [os.Getwd] or GNU C's
-- get_current_dir_name, and the value of PWD is an alias for
-- the current directory, those functions will return the
-- value of PWD, which matches the value of Dir.
---@type string|any
Cmd.Dir = nil

---Env
---[]string
-- Env specifies the environment of the process.
-- Each entry is of the form "key=value".
-- If Env is nil, the new process uses the current process's
-- environment.
-- If Env contains duplicate environment keys, only the last
-- value in the slice for each duplicate key is used.
-- As a special case on Windows, SYSTEMROOT is always added if
-- missing and not explicitly set to the empty string.
-- 
-- See also the Dir field, which may set PWD in the environment.
---@type string[]|any
Cmd.Env = nil

---Err
---error
-- LookPath error, if any.
---@type string|nil|any
Cmd.Err = nil

---ExtraFiles
---[]*os.File
-- ExtraFiles specifies additional open files to be inherited by the
-- new process. It does not include standard input, standard output, or
-- standard error. If non-nil, entry i becomes file descriptor 3+i.
-- 
-- ExtraFiles is not supported on Windows.
---@type os.File[]|any
Cmd.ExtraFiles = nil

---Path
---string
-- Path is the path of the command to run.
-- 
-- This is the only field that must be set to a non-zero
-- value. If Path is relative, it is evaluated relative
-- to Dir.
---@type string|any
Cmd.Path = nil

---Process
---*os.Process
-- Process is the underlying process, once started.
---@type os.Process|any
Cmd.Process = nil

---ProcessState
---*os.ProcessState
-- ProcessState contains information about an exited process.
-- If the process was started successfully, Wait or Run will
-- populate its ProcessState when the command completes.
---@type os.ProcessState|any
Cmd.ProcessState = nil

---Stderr
---io.Writer
---@type io.Writer|any
Cmd.Stderr = nil

---Stdin
---io.Reader
-- Stdin specifies the process's standard input.
-- 
-- If Stdin is nil, the process reads from the null device (os.DevNull).
-- 
-- If Stdin is an *os.File, the process's standard input is connected
-- directly to that file.
-- 
-- Otherwise, during the execution of the command a separate
-- goroutine reads from Stdin and delivers that data to the command
-- over a pipe. In this case, Wait does not complete until the goroutine
-- stops copying, either because it has reached the end of Stdin
-- (EOF or a read error), or because writing to the pipe returned an error,
-- or because a nonzero WaitDelay was set and expired.
---@type io.Reader|any
Cmd.Stdin = nil

---Stdout
---io.Writer
-- Stdout and Stderr specify the process's standard output and error.
-- 
-- If either is nil, Run connects the corresponding file descriptor
-- to the null device (os.DevNull).
-- 
-- If either is an *os.File, the corresponding output from the process
-- is connected directly to that file.
-- 
-- Otherwise, during the execution of the command a separate goroutine
-- reads from the process over a pipe and delivers that data to the
-- corresponding Writer. In this case, Wait does not complete until the
-- goroutine reaches EOF or encounters an error or a nonzero WaitDelay
-- expires.
-- 
-- If Stdout and Stderr are the same writer, and have a type that can
-- be compared with ==, at most one goroutine at a time will call Write.
---@type io.Writer|any
Cmd.Stdout = nil

---SysProcAttr
---*syscall.SysProcAttr
-- SysProcAttr holds optional, operating system-specific attributes.
-- Run passes it to os.StartProcess as the os.ProcAttr's Sys field.
---@type syscall.SysProcAttr|any
Cmd.SysProcAttr = nil

---WaitDelay
---time.Duration
-- If WaitDelay is non-zero, it bounds the time spent waiting on two sources
-- of unexpected delay in Wait: a child process that fails to exit after the
-- associated Context is canceled, and a child process that exits but leaves
-- its I/O pipes unclosed.
-- 
-- The WaitDelay timer starts when either the associated Context is done or a
-- call to Wait observes that the child process has exited, whichever occurs
-- first. When the delay has elapsed, the command shuts down the child process
-- and/or its I/O pipes.
-- 
-- If the child process has failed to exit — perhaps because it ignored or
-- failed to receive a shutdown signal from a Cancel function, or because no
-- Cancel function was set — then it will be terminated using os.Process.Kill.
-- 
-- Then, if the I/O pipes communicating with the child process are still open,
-- those pipes are closed in order to unblock any goroutines currently blocked
-- on Read or Write calls.
-- 
-- If pipes are closed due to WaitDelay, no Cancel call has occurred,
-- and the command has otherwise exited with a successful status, Wait and
-- similar methods will return ErrWaitDelay instead of nil.
-- 
-- If WaitDelay is zero (the default), I/O pipes will be read until EOF,
-- which might not occur until orphaned subprocesses of the command have
-- also closed their descriptors for the pipes.
---@type number|any
Cmd.WaitDelay = nil


---CombinedOutput
---func() ([]byte, error)
-- CombinedOutput runs the command and returns its combined standard
-- output and standard error.
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function Cmd:CombinedOutput() end


---Environ
---func() []string
-- Environ returns a copy of the environment in which the command would be run
-- as it is currently configured.
---@return string[]|any r1 "[]string"
function Cmd:Environ() end


---Output
---func() ([]byte, error)
-- Output runs the command and returns its standard output.
-- Any returned error will usually be of type [*ExitError].
-- If c.Stderr was nil and the returned error is of type
-- [*ExitError], Output populates the Stderr field of the
-- returned error.
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function Cmd:Output() end


---Run
---func() error
-- Run starts the specified command and waits for it to complete.
-- 
-- The returned error is nil if the command runs, has no problems
-- copying stdin, stdout, and stderr, and exits with a zero exit
-- status.
-- 
-- If the command starts but does not complete successfully, the error is of
-- type [*ExitError]. Other error types may be returned for other situations.
-- 
-- If the calling goroutine has locked the operating system thread
-- with [runtime.LockOSThread] and modified any inheritable OS-level
-- thread state (for example, Linux or Plan 9 name spaces), the new
-- process will inherit the caller's thread state.
---@return string|nil|any r1 "error"
function Cmd:Run() end


---Start
---func() error
-- Start starts the specified command but does not wait for it to complete.
-- 
-- If Start returns successfully, the c.Process field will be set.
-- 
-- After a successful call to Start the [Cmd.Wait] method must be called in
-- order to release associated system resources.
---@return string|nil|any r1 "error"
function Cmd:Start() end


---StderrPipe
---func() (io.ReadCloser, error)
-- StderrPipe returns a pipe that will be connected to the command's
-- standard error when the command starts.
-- 
-- [Cmd.Wait] will close the pipe after seeing the command exit, so most callers
-- need not close the pipe themselves. It is thus incorrect to call Wait
-- before all reads from the pipe have completed.
-- For the same reason, it is incorrect to use [Cmd.Run] when using StderrPipe.
-- See the StdoutPipe example for idiomatic usage.
---@return io.ReadCloser|any r1 "io.ReadCloser"
---@return string|nil|any r2 "error"
function Cmd:StderrPipe() end


---StdinPipe
---func() (io.WriteCloser, error)
-- StdinPipe returns a pipe that will be connected to the command's
-- standard input when the command starts.
-- The pipe will be closed automatically after [Cmd.Wait] sees the command exit.
-- A caller need only call Close to force the pipe to close sooner.
-- For example, if the command being run will not exit until standard input
-- is closed, the caller must close the pipe.
---@return io.WriteCloser|any r1 "io.WriteCloser"
---@return string|nil|any r2 "error"
function Cmd:StdinPipe() end


---StdoutPipe
---func() (io.ReadCloser, error)
-- StdoutPipe returns a pipe that will be connected to the command's
-- standard output when the command starts.
-- 
-- [Cmd.Wait] will close the pipe after seeing the command exit, so most callers
-- need not close the pipe themselves. It is thus incorrect to call Wait
-- before all reads from the pipe have completed.
-- For the same reason, it is incorrect to call [Cmd.Run] when using StdoutPipe.
-- See the example for idiomatic usage.
---@return io.ReadCloser|any r1 "io.ReadCloser"
---@return string|nil|any r2 "error"
function Cmd:StdoutPipe() end


---String
---func() string
-- String returns a human-readable description of c.
-- It is intended only for debugging.
-- In particular, it is not suitable for use as input to a shell.
-- The output of String may vary across Go releases.
---@return string|any r1 "string"
function Cmd:String() end


---Wait
---func() error
-- Wait waits for the command to exit and waits for any copying to
-- stdin or copying from stdout or stderr to complete.
-- 
-- The command must have been started by [Cmd.Start].
-- 
-- The returned error is nil if the command runs, has no problems
-- copying stdin, stdout, and stderr, and exits with a zero exit
-- status.
-- 
-- If the command fails to run or doesn't complete successfully, the
-- error is of type [*ExitError]. Other error types may be
-- returned for I/O problems.
-- 
-- If any of c.Stdin, c.Stdout or c.Stderr are not an [*os.File], Wait also waits
-- for the respective I/O loop copying to or from the process to complete.
-- 
-- Wait releases any resources associated with the [Cmd].
---@return string|nil|any r1 "error"
function Cmd:Wait() end

-- Error is returned by [LookPath] when it fails to classify a file as an
-- executable.
---@class exec.Error
local Error = {}
exec.Error = Error

---check Type "*exec.Error"
---@param value? any
---@return boolean
function Error.Check(value) end

---create Go "exec.Error"
---@param value? any
---@return exec.Error|any "*exec.Error"
function Error.New(value) end

---create Go "exec.Error"
---@param value? table|any
---@return exec.Error|any "*exec.Error"
function Error.NewFromTable(value) end

---create Go "exec.Error"
---@param value? string|any
---@return exec.Error|any "*exec.Error"
function Error.NewFromJson(value) end

---create Go "exec.Error"
---@param value? userdata|any
---@return exec.Error|any "*exec.Error"
function Error.NewFromUserData(value) end

---Err
---error
-- Err is the underlying error.
---@type string|nil|any
Error.Err = nil

---Name
---string
-- Name is the file name for which the error occurred.
---@type string|any
Error.Name = nil


---Error
---func() string
---@return string|any r1 "string"
function Error:Error() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function Error:Unwrap() end

-- An ExitError reports an unsuccessful exit by a command.
---@class exec.ExitError
local ExitError = {}
exec.ExitError = ExitError

---check Type "*exec.ExitError"
---@param value? any
---@return boolean
function ExitError.Check(value) end

---create Go "exec.ExitError"
---@param value? any
---@return exec.ExitError|any "*exec.ExitError"
function ExitError.New(value) end

---create Go "exec.ExitError"
---@param value? table|any
---@return exec.ExitError|any "*exec.ExitError"
function ExitError.NewFromTable(value) end

---create Go "exec.ExitError"
---@param value? string|any
---@return exec.ExitError|any "*exec.ExitError"
function ExitError.NewFromJson(value) end

---create Go "exec.ExitError"
---@param value? userdata|any
---@return exec.ExitError|any "*exec.ExitError"
function ExitError.NewFromUserData(value) end

---ProcessState
---*os.ProcessState
---@type os.ProcessState|any
ExitError.ProcessState = nil

---Stderr
---[]byte
-- Stderr holds a subset of the standard error output from the
-- Cmd.Output method if standard error was not otherwise being
-- collected.
-- 
-- If the error output is long, Stderr may contain only a prefix
-- and suffix of the output, with the middle replaced with
-- text about the number of omitted bytes.
-- 
-- Stderr is provided for debugging, for inclusion in error messages.
-- Users with other needs should redirect Cmd.Stderr as needed.
---@type string|any
ExitError.Stderr = nil


---Error
---func() string
---@return string|any r1 "string"
function ExitError:Error() end


-- Command returns the [Cmd] struct to execute the named program with
-- the given arguments.
-- 
-- It sets only the Path and Args in the returned structure.
-- 
-- If name contains no path separators, Command uses [LookPath] to
-- resolve name to a complete path if possible. Otherwise it uses name
-- directly as Path.
-- 
-- The returned Cmd's Args field is constructed from the command name
-- followed by the elements of arg, so arg should not include the
-- command name itself. For example, Command("echo", "hello").
-- Args[0] is always name, not the possibly resolved Path.
-- 
-- On Windows, processes receive the whole command line as a single string
-- and do their own parsing. Command combines and quotes Args into a command
-- line string with an algorithm compatible with applications using
-- CommandLineToArgvW (which is the most common way). Notable exceptions are
-- msiexec.exe and cmd.exe (and thus, all batch files), which have a different
-- unquoting algorithm. In these or other similar cases, you can do the
-- quoting yourself and provide the full command line in SysProcAttr.CmdLine,
-- leaving Args empty.

---Command
---func(string, ...string) *exec.Cmd
-- Command returns the [Cmd] struct to execute the named program with
-- the given arguments.
-- 
-- It sets only the Path and Args in the returned structure.
-- 
-- If name contains no path separators, Command uses [LookPath] to
-- resolve name to a complete path if possible. Otherwise it uses name
-- directly as Path.
-- 
-- The returned Cmd's Args field is constructed from the command name
-- followed by the elements of arg, so arg should not include the
-- command name itself. For example, Command("echo", "hello").
-- Args[0] is always name, not the possibly resolved Path.
-- 
-- On Windows, processes receive the whole command line as a single string
-- and do their own parsing. Command combines and quotes Args into a command
-- line string with an algorithm compatible with applications using
-- CommandLineToArgvW (which is the most common way). Notable exceptions are
-- msiexec.exe and cmd.exe (and thus, all batch files), which have a different
-- unquoting algorithm. In these or other similar cases, you can do the
-- quoting yourself and provide the full command line in SysProcAttr.CmdLine,
-- leaving Args empty.
---@param name string|any "string"
---@param ... string|any "[]string"
---@return exec.Cmd|any r1 "*exec.Cmd"
function exec.Command(name, ...) end


-- CommandContext is like [Command] but includes a context.
-- 
-- The provided context is used to interrupt the process
-- (by calling cmd.Cancel or [os.Process.Kill])
-- if the context becomes done before the command completes on its own.
-- 
-- CommandContext sets the command's Cancel function to invoke the Kill method
-- on its Process, and leaves its WaitDelay unset. The caller may change the
-- cancellation behavior by modifying those fields before starting the command.

---CommandContext
---func(context.Context, string, ...string) *exec.Cmd
-- CommandContext is like [Command] but includes a context.
-- 
-- The provided context is used to interrupt the process
-- (by calling cmd.Cancel or [os.Process.Kill])
-- if the context becomes done before the command completes on its own.
-- 
-- CommandContext sets the command's Cancel function to invoke the Kill method
-- on its Process, and leaves its WaitDelay unset. The caller may change the
-- cancellation behavior by modifying those fields before starting the command.
---@param ctx context.Context|any "context.Context"
---@param name string|any "string"
---@param ... string|any "[]string"
---@return exec.Cmd|any r1 "*exec.Cmd"
function exec.CommandContext(ctx, name, ...) end


-- LookPath searches for an executable named file in the
-- directories named by the path environment variable.
-- If file begins with "/", "#", "./", or "../", it is tried
-- directly and the path is not consulted.
-- On success, the result is an absolute path.
-- 
-- In older versions of Go, LookPath could return a path relative to the current directory.
-- As of Go 1.19, LookPath will instead return that path along with an error satisfying
-- [errors.Is](err, [ErrDot]). See the package documentation for more details.

---LookPath
---func(string) (string, error)
-- LookPath searches for an executable named file in the
-- directories named by the path environment variable.
-- If file begins with "/", "#", "./", or "../", it is tried
-- directly and the path is not consulted.
-- On success, the result is an absolute path.
-- 
-- In older versions of Go, LookPath could return a path relative to the current directory.
-- As of Go 1.19, LookPath will instead return that path along with an error satisfying
-- [errors.Is](err, [ErrDot]). See the package documentation for more details.
---@param file string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function exec.LookPath(file) end


---ErrDot
---error
-- ErrDot indicates that a path lookup resolved to an executable
-- in the current directory due to ‘.’ being in the path, either
-- implicitly or explicitly. See the package documentation for details.
-- 
-- Note that functions in this package do not return ErrDot directly.
-- Code should use errors.Is(err, ErrDot), not err == ErrDot,
-- to test whether a returned error err is due to this condition.
---@type string|nil|any
exec.ErrDot = nil

---ErrNotFound
---error
-- ErrNotFound is the error resulting if a path search failed to find an executable file.
---@type string|nil|any
exec.ErrNotFound = nil

---ErrWaitDelay
---error
-- ErrWaitDelay is returned by [Cmd.Wait] if the process exits with a
-- successful status code but its output pipes are not closed before the
-- command's WaitDelay expires.
---@type string|nil|any
exec.ErrWaitDelay = nil


return exec