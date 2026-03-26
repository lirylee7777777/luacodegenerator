---@meta

error("DO NOT REQUIRE THIS FILE")


---@class io
io = {}

-- ByteReader is the interface that wraps the ReadByte method.
-- 
-- ReadByte reads and returns the next byte from the input or
-- any error encountered. If ReadByte returns an error, no input
-- byte was consumed, and the returned byte value is undefined.
-- 
-- ReadByte provides an efficient interface for byte-at-time
-- processing. A [Reader] that does not implement  ByteReader
-- can be wrapped using bufio.NewReader to add this method.
---@class io.ByteReader
local ByteReader = {}
io.ByteReader = ByteReader

---check Type "io.ByteReader"
---@param value? any
---@return boolean
function ByteReader.Check(value) end

---create Go "io.ByteReader"
---@param value? any
---@return io.ByteReader|any "io.ByteReader"
function ByteReader.New(value) end

---create Go "io.ByteReader"
---@param value? table|any
---@return io.ByteReader|any "io.ByteReader"
function ByteReader.NewFromTable(value) end

---create Go "io.ByteReader"
---@param value? string|any
---@return io.ByteReader|any "io.ByteReader"
function ByteReader.NewFromJson(value) end

---create Go "io.ByteReader"
---@param value? userdata|any
---@return io.ByteReader|any "io.ByteReader"
function ByteReader.NewFromUserData(value) end


---ReadByte
---func() (byte, error)
---@return number|any r1 "byte"
---@return string|nil|any r2 "error"
function ByteReader:ReadByte() end

-- ByteScanner is the interface that adds the UnreadByte method to the
-- basic ReadByte method.
-- 
-- UnreadByte causes the next call to ReadByte to return the last byte read.
-- If the last operation was not a successful call to ReadByte, UnreadByte may
-- return an error, unread the last byte read (or the byte prior to the
-- last-unread byte), or (in implementations that support the [Seeker] interface)
-- seek to one byte before the current offset.
---@class io.ByteScanner
local ByteScanner = {}
io.ByteScanner = ByteScanner

---check Type "io.ByteScanner"
---@param value? any
---@return boolean
function ByteScanner.Check(value) end

---create Go "io.ByteScanner"
---@param value? any
---@return io.ByteScanner|any "io.ByteScanner"
function ByteScanner.New(value) end

---create Go "io.ByteScanner"
---@param value? table|any
---@return io.ByteScanner|any "io.ByteScanner"
function ByteScanner.NewFromTable(value) end

---create Go "io.ByteScanner"
---@param value? string|any
---@return io.ByteScanner|any "io.ByteScanner"
function ByteScanner.NewFromJson(value) end

---create Go "io.ByteScanner"
---@param value? userdata|any
---@return io.ByteScanner|any "io.ByteScanner"
function ByteScanner.NewFromUserData(value) end


---ReadByte
---func() (byte, error)
---@return number|any r1 "byte"
---@return string|nil|any r2 "error"
function ByteScanner:ReadByte() end


---UnreadByte
---func() error
---@return string|nil|any r1 "error"
function ByteScanner:UnreadByte() end

-- ByteWriter is the interface that wraps the WriteByte method.
---@class io.ByteWriter
local ByteWriter = {}
io.ByteWriter = ByteWriter

---check Type "io.ByteWriter"
---@param value? any
---@return boolean
function ByteWriter.Check(value) end

---create Go "io.ByteWriter"
---@param value? any
---@return io.ByteWriter|any "io.ByteWriter"
function ByteWriter.New(value) end

---create Go "io.ByteWriter"
---@param value? table|any
---@return io.ByteWriter|any "io.ByteWriter"
function ByteWriter.NewFromTable(value) end

---create Go "io.ByteWriter"
---@param value? string|any
---@return io.ByteWriter|any "io.ByteWriter"
function ByteWriter.NewFromJson(value) end

---create Go "io.ByteWriter"
---@param value? userdata|any
---@return io.ByteWriter|any "io.ByteWriter"
function ByteWriter.NewFromUserData(value) end


---WriteByte
---func(byte) error
---@param c number|any "byte"
---@return string|nil|any r1 "error"
function ByteWriter:WriteByte(c) end

-- Closer is the interface that wraps the basic Close method.
-- 
-- The behavior of Close after the first call is undefined.
-- Specific implementations may document their own behavior.
---@class io.Closer
local Closer = {}
io.Closer = Closer

---check Type "io.Closer"
---@param value? any
---@return boolean
function Closer.Check(value) end

---create Go "io.Closer"
---@param value? any
---@return io.Closer|any "io.Closer"
function Closer.New(value) end

---create Go "io.Closer"
---@param value? table|any
---@return io.Closer|any "io.Closer"
function Closer.NewFromTable(value) end

---create Go "io.Closer"
---@param value? string|any
---@return io.Closer|any "io.Closer"
function Closer.NewFromJson(value) end

---create Go "io.Closer"
---@param value? userdata|any
---@return io.Closer|any "io.Closer"
function Closer.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function Closer:Close() end

-- A LimitedReader reads from R but limits the amount of
-- data returned to just N bytes. Each call to Read
-- updates N to reflect the new amount remaining.
-- Read returns EOF when N <= 0 or when the underlying R returns EOF.
---@class io.LimitedReader
local LimitedReader = {}
io.LimitedReader = LimitedReader

---check Type "*io.LimitedReader"
---@param value? any
---@return boolean
function LimitedReader.Check(value) end

---create Go "io.LimitedReader"
---@param value? any
---@return io.LimitedReader|any "*io.LimitedReader"
function LimitedReader.New(value) end

---create Go "io.LimitedReader"
---@param value? table|any
---@return io.LimitedReader|any "*io.LimitedReader"
function LimitedReader.NewFromTable(value) end

---create Go "io.LimitedReader"
---@param value? string|any
---@return io.LimitedReader|any "*io.LimitedReader"
function LimitedReader.NewFromJson(value) end

---create Go "io.LimitedReader"
---@param value? userdata|any
---@return io.LimitedReader|any "*io.LimitedReader"
function LimitedReader.NewFromUserData(value) end

---N
---int64
-- max bytes remaining
---@type number|any
LimitedReader.N = nil

---R
---io.Reader
-- underlying reader
---@type io.Reader|any
LimitedReader.R = nil


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function LimitedReader:Read(p) end

-- An OffsetWriter maps writes at offset base to offset base+off in the underlying writer.
---@class io.OffsetWriter
local OffsetWriter = {}
io.OffsetWriter = OffsetWriter

---check Type "*io.OffsetWriter"
---@param value? any
---@return boolean
function OffsetWriter.Check(value) end

---create Go "io.OffsetWriter"
---@param value? any
---@return io.OffsetWriter|any "*io.OffsetWriter"
function OffsetWriter.New(value) end

---create Go "io.OffsetWriter"
---@param value? table|any
---@return io.OffsetWriter|any "*io.OffsetWriter"
function OffsetWriter.NewFromTable(value) end

---create Go "io.OffsetWriter"
---@param value? string|any
---@return io.OffsetWriter|any "*io.OffsetWriter"
function OffsetWriter.NewFromJson(value) end

---create Go "io.OffsetWriter"
---@param value? userdata|any
---@return io.OffsetWriter|any "*io.OffsetWriter"
function OffsetWriter.NewFromUserData(value) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function OffsetWriter:Seek(offset, whence) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function OffsetWriter:Write(p) end


---WriteAt
---func([]byte, int64) (int, error)
---@param p string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function OffsetWriter:WriteAt(p, off) end

-- A PipeReader is the read half of a pipe.
---@class io.PipeReader
local PipeReader = {}
io.PipeReader = PipeReader

---check Type "*io.PipeReader"
---@param value? any
---@return boolean
function PipeReader.Check(value) end

---create Go "io.PipeReader"
---@param value? any
---@return io.PipeReader|any "*io.PipeReader"
function PipeReader.New(value) end

---create Go "io.PipeReader"
---@param value? table|any
---@return io.PipeReader|any "*io.PipeReader"
function PipeReader.NewFromTable(value) end

---create Go "io.PipeReader"
---@param value? string|any
---@return io.PipeReader|any "*io.PipeReader"
function PipeReader.NewFromJson(value) end

---create Go "io.PipeReader"
---@param value? userdata|any
---@return io.PipeReader|any "*io.PipeReader"
function PipeReader.NewFromUserData(value) end

---pipe
---io.pipe
---@type io.pipe|any
PipeReader.pipe = nil


---Close
---func() error
-- Close closes the reader; subsequent writes to the
-- write half of the pipe will return the error [ErrClosedPipe].
---@return string|nil|any r1 "error"
function PipeReader:Close() end


---CloseWithError
---func(error) error
-- CloseWithError closes the reader; subsequent writes
-- to the write half of the pipe will return the error err.
-- 
-- CloseWithError never overwrites the previous error if it exists
-- and always returns nil.
---@param err string|nil|any "error"
---@return string|nil|any r1 "error"
function PipeReader:CloseWithError(err) end


---Read
---func([]byte) (int, error)
-- Read implements the standard Read interface:
-- it reads data from the pipe, blocking until a writer
-- arrives or the write end is closed.
-- If the write end is closed with an error, that error is
-- returned as err; otherwise err is EOF.
---@param data string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function PipeReader:Read(data) end

-- A PipeWriter is the write half of a pipe.
---@class io.PipeWriter
local PipeWriter = {}
io.PipeWriter = PipeWriter

---check Type "*io.PipeWriter"
---@param value? any
---@return boolean
function PipeWriter.Check(value) end

---create Go "io.PipeWriter"
---@param value? any
---@return io.PipeWriter|any "*io.PipeWriter"
function PipeWriter.New(value) end

---create Go "io.PipeWriter"
---@param value? table|any
---@return io.PipeWriter|any "*io.PipeWriter"
function PipeWriter.NewFromTable(value) end

---create Go "io.PipeWriter"
---@param value? string|any
---@return io.PipeWriter|any "*io.PipeWriter"
function PipeWriter.NewFromJson(value) end

---create Go "io.PipeWriter"
---@param value? userdata|any
---@return io.PipeWriter|any "*io.PipeWriter"
function PipeWriter.NewFromUserData(value) end


---Close
---func() error
-- Close closes the writer; subsequent reads from the
-- read half of the pipe will return no bytes and EOF.
---@return string|nil|any r1 "error"
function PipeWriter:Close() end


---CloseWithError
---func(error) error
-- CloseWithError closes the writer; subsequent reads from the
-- read half of the pipe will return no bytes and the error err,
-- or EOF if err is nil.
-- 
-- CloseWithError never overwrites the previous error if it exists
-- and always returns nil.
---@param err string|nil|any "error"
---@return string|nil|any r1 "error"
function PipeWriter:CloseWithError(err) end


---Write
---func([]byte) (int, error)
-- Write implements the standard Write interface:
-- it writes data to the pipe, blocking until one or more readers
-- have consumed all the data or the read end is closed.
-- If the read end is closed with an error, that err is
-- returned as err; otherwise err is [ErrClosedPipe].
---@param data string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function PipeWriter:Write(data) end

-- ReadCloser is the interface that groups the basic Read and Close methods.
---@class io.ReadCloser
local ReadCloser = {}
io.ReadCloser = ReadCloser

---check Type "io.ReadCloser"
---@param value? any
---@return boolean
function ReadCloser.Check(value) end

---create Go "io.ReadCloser"
---@param value? any
---@return io.ReadCloser|any "io.ReadCloser"
function ReadCloser.New(value) end

---create Go "io.ReadCloser"
---@param value? table|any
---@return io.ReadCloser|any "io.ReadCloser"
function ReadCloser.NewFromTable(value) end

---create Go "io.ReadCloser"
---@param value? string|any
---@return io.ReadCloser|any "io.ReadCloser"
function ReadCloser.NewFromJson(value) end

---create Go "io.ReadCloser"
---@param value? userdata|any
---@return io.ReadCloser|any "io.ReadCloser"
function ReadCloser.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function ReadCloser:Close() end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadCloser:Read(p) end

-- ReadSeekCloser is the interface that groups the basic Read, Seek and Close
-- methods.
---@class io.ReadSeekCloser
local ReadSeekCloser = {}
io.ReadSeekCloser = ReadSeekCloser

---check Type "io.ReadSeekCloser"
---@param value? any
---@return boolean
function ReadSeekCloser.Check(value) end

---create Go "io.ReadSeekCloser"
---@param value? any
---@return io.ReadSeekCloser|any "io.ReadSeekCloser"
function ReadSeekCloser.New(value) end

---create Go "io.ReadSeekCloser"
---@param value? table|any
---@return io.ReadSeekCloser|any "io.ReadSeekCloser"
function ReadSeekCloser.NewFromTable(value) end

---create Go "io.ReadSeekCloser"
---@param value? string|any
---@return io.ReadSeekCloser|any "io.ReadSeekCloser"
function ReadSeekCloser.NewFromJson(value) end

---create Go "io.ReadSeekCloser"
---@param value? userdata|any
---@return io.ReadSeekCloser|any "io.ReadSeekCloser"
function ReadSeekCloser.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function ReadSeekCloser:Close() end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadSeekCloser:Read(p) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function ReadSeekCloser:Seek(offset, whence) end

-- ReadSeeker is the interface that groups the basic Read and Seek methods.
---@class io.ReadSeeker
local ReadSeeker = {}
io.ReadSeeker = ReadSeeker

---check Type "io.ReadSeeker"
---@param value? any
---@return boolean
function ReadSeeker.Check(value) end

---create Go "io.ReadSeeker"
---@param value? any
---@return io.ReadSeeker|any "io.ReadSeeker"
function ReadSeeker.New(value) end

---create Go "io.ReadSeeker"
---@param value? table|any
---@return io.ReadSeeker|any "io.ReadSeeker"
function ReadSeeker.NewFromTable(value) end

---create Go "io.ReadSeeker"
---@param value? string|any
---@return io.ReadSeeker|any "io.ReadSeeker"
function ReadSeeker.NewFromJson(value) end

---create Go "io.ReadSeeker"
---@param value? userdata|any
---@return io.ReadSeeker|any "io.ReadSeeker"
function ReadSeeker.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadSeeker:Read(p) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function ReadSeeker:Seek(offset, whence) end

-- ReadWriteCloser is the interface that groups the basic Read, Write and Close methods.
---@class io.ReadWriteCloser
local ReadWriteCloser = {}
io.ReadWriteCloser = ReadWriteCloser

---check Type "io.ReadWriteCloser"
---@param value? any
---@return boolean
function ReadWriteCloser.Check(value) end

---create Go "io.ReadWriteCloser"
---@param value? any
---@return io.ReadWriteCloser|any "io.ReadWriteCloser"
function ReadWriteCloser.New(value) end

---create Go "io.ReadWriteCloser"
---@param value? table|any
---@return io.ReadWriteCloser|any "io.ReadWriteCloser"
function ReadWriteCloser.NewFromTable(value) end

---create Go "io.ReadWriteCloser"
---@param value? string|any
---@return io.ReadWriteCloser|any "io.ReadWriteCloser"
function ReadWriteCloser.NewFromJson(value) end

---create Go "io.ReadWriteCloser"
---@param value? userdata|any
---@return io.ReadWriteCloser|any "io.ReadWriteCloser"
function ReadWriteCloser.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function ReadWriteCloser:Close() end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriteCloser:Read(p) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriteCloser:Write(p) end

-- ReadWriteSeeker is the interface that groups the basic Read, Write and Seek methods.
---@class io.ReadWriteSeeker
local ReadWriteSeeker = {}
io.ReadWriteSeeker = ReadWriteSeeker

---check Type "io.ReadWriteSeeker"
---@param value? any
---@return boolean
function ReadWriteSeeker.Check(value) end

---create Go "io.ReadWriteSeeker"
---@param value? any
---@return io.ReadWriteSeeker|any "io.ReadWriteSeeker"
function ReadWriteSeeker.New(value) end

---create Go "io.ReadWriteSeeker"
---@param value? table|any
---@return io.ReadWriteSeeker|any "io.ReadWriteSeeker"
function ReadWriteSeeker.NewFromTable(value) end

---create Go "io.ReadWriteSeeker"
---@param value? string|any
---@return io.ReadWriteSeeker|any "io.ReadWriteSeeker"
function ReadWriteSeeker.NewFromJson(value) end

---create Go "io.ReadWriteSeeker"
---@param value? userdata|any
---@return io.ReadWriteSeeker|any "io.ReadWriteSeeker"
function ReadWriteSeeker.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriteSeeker:Read(p) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function ReadWriteSeeker:Seek(offset, whence) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriteSeeker:Write(p) end

-- ReadWriter is the interface that groups the basic Read and Write methods.
---@class io.ReadWriter
local ReadWriter = {}
io.ReadWriter = ReadWriter

---check Type "io.ReadWriter"
---@param value? any
---@return boolean
function ReadWriter.Check(value) end

---create Go "io.ReadWriter"
---@param value? any
---@return io.ReadWriter|any "io.ReadWriter"
function ReadWriter.New(value) end

---create Go "io.ReadWriter"
---@param value? table|any
---@return io.ReadWriter|any "io.ReadWriter"
function ReadWriter.NewFromTable(value) end

---create Go "io.ReadWriter"
---@param value? string|any
---@return io.ReadWriter|any "io.ReadWriter"
function ReadWriter.NewFromJson(value) end

---create Go "io.ReadWriter"
---@param value? userdata|any
---@return io.ReadWriter|any "io.ReadWriter"
function ReadWriter.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriter:Read(p) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReadWriter:Write(p) end

-- Reader is the interface that wraps the basic Read method.
-- 
-- Read reads up to len(p) bytes into p. It returns the number of bytes
-- read (0 <= n <= len(p)) and any error encountered. Even if Read
-- returns n < len(p), it may use all of p as scratch space during the call.
-- If some data is available but not len(p) bytes, Read conventionally
-- returns what is available instead of waiting for more.
-- 
-- When Read encounters an error or end-of-file condition after
-- successfully reading n > 0 bytes, it returns the number of
-- bytes read. It may return the (non-nil) error from the same call
-- or return the error (and n == 0) from a subsequent call.
-- An instance of this general case is that a Reader returning
-- a non-zero number of bytes at the end of the input stream may
-- return either err == EOF or err == nil. The next Read should
-- return 0, EOF.
-- 
-- Callers should always process the n > 0 bytes returned before
-- considering the error err. Doing so correctly handles I/O errors
-- that happen after reading some bytes and also both of the
-- allowed EOF behaviors.
-- 
-- If len(p) == 0, Read should always return n == 0. It may return a
-- non-nil error if some error condition is known, such as EOF.
-- 
-- Implementations of Read are discouraged from returning a
-- zero byte count with a nil error, except when len(p) == 0.
-- Callers should treat a return of 0 and nil as indicating that
-- nothing happened; in particular it does not indicate EOF.
-- 
-- Implementations must not retain p.
---@class io.Reader
local Reader = {}
io.Reader = Reader

---check Type "io.Reader"
---@param value? any
---@return boolean
function Reader.Check(value) end

---create Go "io.Reader"
---@param value? any
---@return io.Reader|any "io.Reader"
function Reader.New(value) end

---create Go "io.Reader"
---@param value? table|any
---@return io.Reader|any "io.Reader"
function Reader.NewFromTable(value) end

---create Go "io.Reader"
---@param value? string|any
---@return io.Reader|any "io.Reader"
function Reader.NewFromJson(value) end

---create Go "io.Reader"
---@param value? userdata|any
---@return io.Reader|any "io.Reader"
function Reader.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Reader:Read(p) end

-- ReaderAt is the interface that wraps the basic ReadAt method.
-- 
-- ReadAt reads len(p) bytes into p starting at offset off in the
-- underlying input source. It returns the number of bytes
-- read (0 <= n <= len(p)) and any error encountered.
-- 
-- When ReadAt returns n < len(p), it returns a non-nil error
-- explaining why more bytes were not returned. In this respect,
-- ReadAt is stricter than Read.
-- 
-- Even if ReadAt returns n < len(p), it may use all of p as scratch
-- space during the call. If some data is available but not len(p) bytes,
-- ReadAt blocks until either all the data is available or an error occurs.
-- In this respect ReadAt is different from Read.
-- 
-- If the n = len(p) bytes returned by ReadAt are at the end of the
-- input source, ReadAt may return either err == EOF or err == nil.
-- 
-- If ReadAt is reading from an input source with a seek offset,
-- ReadAt should not affect nor be affected by the underlying
-- seek offset.
-- 
-- Clients of ReadAt can execute parallel ReadAt calls on the
-- same input source.
-- 
-- Implementations must not retain p.
---@class io.ReaderAt
local ReaderAt = {}
io.ReaderAt = ReaderAt

---check Type "io.ReaderAt"
---@param value? any
---@return boolean
function ReaderAt.Check(value) end

---create Go "io.ReaderAt"
---@param value? any
---@return io.ReaderAt|any "io.ReaderAt"
function ReaderAt.New(value) end

---create Go "io.ReaderAt"
---@param value? table|any
---@return io.ReaderAt|any "io.ReaderAt"
function ReaderAt.NewFromTable(value) end

---create Go "io.ReaderAt"
---@param value? string|any
---@return io.ReaderAt|any "io.ReaderAt"
function ReaderAt.NewFromJson(value) end

---create Go "io.ReaderAt"
---@param value? userdata|any
---@return io.ReaderAt|any "io.ReaderAt"
function ReaderAt.NewFromUserData(value) end


---ReadAt
---func([]byte, int64) (int, error)
---@param p string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function ReaderAt:ReadAt(p, off) end

-- ReaderFrom is the interface that wraps the ReadFrom method.
-- 
-- ReadFrom reads data from r until EOF or error.
-- The return value n is the number of bytes read.
-- Any error except EOF encountered during the read is also returned.
-- 
-- The [Copy] function uses [ReaderFrom] if available.
---@class io.ReaderFrom
local ReaderFrom = {}
io.ReaderFrom = ReaderFrom

---check Type "io.ReaderFrom"
---@param value? any
---@return boolean
function ReaderFrom.Check(value) end

---create Go "io.ReaderFrom"
---@param value? any
---@return io.ReaderFrom|any "io.ReaderFrom"
function ReaderFrom.New(value) end

---create Go "io.ReaderFrom"
---@param value? table|any
---@return io.ReaderFrom|any "io.ReaderFrom"
function ReaderFrom.NewFromTable(value) end

---create Go "io.ReaderFrom"
---@param value? string|any
---@return io.ReaderFrom|any "io.ReaderFrom"
function ReaderFrom.NewFromJson(value) end

---create Go "io.ReaderFrom"
---@param value? userdata|any
---@return io.ReaderFrom|any "io.ReaderFrom"
function ReaderFrom.NewFromUserData(value) end


---ReadFrom
---func(io.Reader) (int64, error)
---@param r io.Reader|any "io.Reader"
---@return number|any n "int64"
---@return string|nil|any err "error"
function ReaderFrom:ReadFrom(r) end

-- RuneReader is the interface that wraps the ReadRune method.
-- 
-- ReadRune reads a single encoded Unicode character
-- and returns the rune and its size in bytes. If no character is
-- available, err will be set.
---@class io.RuneReader
local RuneReader = {}
io.RuneReader = RuneReader

---check Type "io.RuneReader"
---@param value? any
---@return boolean
function RuneReader.Check(value) end

---create Go "io.RuneReader"
---@param value? any
---@return io.RuneReader|any "io.RuneReader"
function RuneReader.New(value) end

---create Go "io.RuneReader"
---@param value? table|any
---@return io.RuneReader|any "io.RuneReader"
function RuneReader.NewFromTable(value) end

---create Go "io.RuneReader"
---@param value? string|any
---@return io.RuneReader|any "io.RuneReader"
function RuneReader.NewFromJson(value) end

---create Go "io.RuneReader"
---@param value? userdata|any
---@return io.RuneReader|any "io.RuneReader"
function RuneReader.NewFromUserData(value) end


---ReadRune
---func() (rune, int, error)
---@return number|any r "rune"
---@return number|any size "int"
---@return string|nil|any err "error"
function RuneReader:ReadRune() end

-- RuneScanner is the interface that adds the UnreadRune method to the
-- basic ReadRune method.
-- 
-- UnreadRune causes the next call to ReadRune to return the last rune read.
-- If the last operation was not a successful call to ReadRune, UnreadRune may
-- return an error, unread the last rune read (or the rune prior to the
-- last-unread rune), or (in implementations that support the [Seeker] interface)
-- seek to the start of the rune before the current offset.
---@class io.RuneScanner
local RuneScanner = {}
io.RuneScanner = RuneScanner

---check Type "io.RuneScanner"
---@param value? any
---@return boolean
function RuneScanner.Check(value) end

---create Go "io.RuneScanner"
---@param value? any
---@return io.RuneScanner|any "io.RuneScanner"
function RuneScanner.New(value) end

---create Go "io.RuneScanner"
---@param value? table|any
---@return io.RuneScanner|any "io.RuneScanner"
function RuneScanner.NewFromTable(value) end

---create Go "io.RuneScanner"
---@param value? string|any
---@return io.RuneScanner|any "io.RuneScanner"
function RuneScanner.NewFromJson(value) end

---create Go "io.RuneScanner"
---@param value? userdata|any
---@return io.RuneScanner|any "io.RuneScanner"
function RuneScanner.NewFromUserData(value) end


---ReadRune
---func() (rune, int, error)
---@return number|any r "rune"
---@return number|any size "int"
---@return string|nil|any err "error"
function RuneScanner:ReadRune() end


---UnreadRune
---func() error
---@return string|nil|any r1 "error"
function RuneScanner:UnreadRune() end

-- SectionReader implements Read, Seek, and ReadAt on a section
-- of an underlying [ReaderAt].
---@class io.SectionReader
local SectionReader = {}
io.SectionReader = SectionReader

---check Type "*io.SectionReader"
---@param value? any
---@return boolean
function SectionReader.Check(value) end

---create Go "io.SectionReader"
---@param value? any
---@return io.SectionReader|any "*io.SectionReader"
function SectionReader.New(value) end

---create Go "io.SectionReader"
---@param value? table|any
---@return io.SectionReader|any "*io.SectionReader"
function SectionReader.NewFromTable(value) end

---create Go "io.SectionReader"
---@param value? string|any
---@return io.SectionReader|any "*io.SectionReader"
function SectionReader.NewFromJson(value) end

---create Go "io.SectionReader"
---@param value? userdata|any
---@return io.SectionReader|any "*io.SectionReader"
function SectionReader.NewFromUserData(value) end


---Outer
---func() (io.ReaderAt, int64, int64)
-- Outer returns the underlying [ReaderAt] and offsets for the section.
-- 
-- The returned values are the same that were passed to [NewSectionReader]
-- when the [SectionReader] was created.
---@return io.ReaderAt|any r "io.ReaderAt"
---@return number|any off "int64"
---@return number|any n "int64"
function SectionReader:Outer() end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function SectionReader:Read(p) end


---ReadAt
---func([]byte, int64) (int, error)
---@param p string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function SectionReader:ReadAt(p, off) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function SectionReader:Seek(offset, whence) end


---Size
---func() int64
-- Size returns the size of the section in bytes.
---@return number|any r1 "int64"
function SectionReader:Size() end

-- Seeker is the interface that wraps the basic Seek method.
-- 
-- Seek sets the offset for the next Read or Write to offset,
-- interpreted according to whence:
-- [SeekStart] means relative to the start of the file,
-- [SeekCurrent] means relative to the current offset, and
-- [SeekEnd] means relative to the end
-- (for example, offset = -2 specifies the penultimate byte of the file).
-- Seek returns the new offset relative to the start of the
-- file or an error, if any.
-- 
-- Seeking to an offset before the start of the file is an error.
-- Seeking to any positive offset may be allowed, but if the new offset exceeds
-- the size of the underlying object the behavior of subsequent I/O operations
-- is implementation-dependent.
---@class io.Seeker
local Seeker = {}
io.Seeker = Seeker

---check Type "io.Seeker"
---@param value? any
---@return boolean
function Seeker.Check(value) end

---create Go "io.Seeker"
---@param value? any
---@return io.Seeker|any "io.Seeker"
function Seeker.New(value) end

---create Go "io.Seeker"
---@param value? table|any
---@return io.Seeker|any "io.Seeker"
function Seeker.NewFromTable(value) end

---create Go "io.Seeker"
---@param value? string|any
---@return io.Seeker|any "io.Seeker"
function Seeker.NewFromJson(value) end

---create Go "io.Seeker"
---@param value? userdata|any
---@return io.Seeker|any "io.Seeker"
function Seeker.NewFromUserData(value) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function Seeker:Seek(offset, whence) end

-- StringWriter is the interface that wraps the WriteString method.
---@class io.StringWriter
local StringWriter = {}
io.StringWriter = StringWriter

---check Type "io.StringWriter"
---@param value? any
---@return boolean
function StringWriter.Check(value) end

---create Go "io.StringWriter"
---@param value? any
---@return io.StringWriter|any "io.StringWriter"
function StringWriter.New(value) end

---create Go "io.StringWriter"
---@param value? table|any
---@return io.StringWriter|any "io.StringWriter"
function StringWriter.NewFromTable(value) end

---create Go "io.StringWriter"
---@param value? string|any
---@return io.StringWriter|any "io.StringWriter"
function StringWriter.NewFromJson(value) end

---create Go "io.StringWriter"
---@param value? userdata|any
---@return io.StringWriter|any "io.StringWriter"
function StringWriter.NewFromUserData(value) end


---WriteString
---func(string) (int, error)
---@param s string|any "string"
---@return number|any n "int"
---@return string|nil|any err "error"
function StringWriter:WriteString(s) end

-- WriteCloser is the interface that groups the basic Write and Close methods.
---@class io.WriteCloser
local WriteCloser = {}
io.WriteCloser = WriteCloser

---check Type "io.WriteCloser"
---@param value? any
---@return boolean
function WriteCloser.Check(value) end

---create Go "io.WriteCloser"
---@param value? any
---@return io.WriteCloser|any "io.WriteCloser"
function WriteCloser.New(value) end

---create Go "io.WriteCloser"
---@param value? table|any
---@return io.WriteCloser|any "io.WriteCloser"
function WriteCloser.NewFromTable(value) end

---create Go "io.WriteCloser"
---@param value? string|any
---@return io.WriteCloser|any "io.WriteCloser"
function WriteCloser.NewFromJson(value) end

---create Go "io.WriteCloser"
---@param value? userdata|any
---@return io.WriteCloser|any "io.WriteCloser"
function WriteCloser.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function WriteCloser:Close() end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function WriteCloser:Write(p) end

-- WriteSeeker is the interface that groups the basic Write and Seek methods.
---@class io.WriteSeeker
local WriteSeeker = {}
io.WriteSeeker = WriteSeeker

---check Type "io.WriteSeeker"
---@param value? any
---@return boolean
function WriteSeeker.Check(value) end

---create Go "io.WriteSeeker"
---@param value? any
---@return io.WriteSeeker|any "io.WriteSeeker"
function WriteSeeker.New(value) end

---create Go "io.WriteSeeker"
---@param value? table|any
---@return io.WriteSeeker|any "io.WriteSeeker"
function WriteSeeker.NewFromTable(value) end

---create Go "io.WriteSeeker"
---@param value? string|any
---@return io.WriteSeeker|any "io.WriteSeeker"
function WriteSeeker.NewFromJson(value) end

---create Go "io.WriteSeeker"
---@param value? userdata|any
---@return io.WriteSeeker|any "io.WriteSeeker"
function WriteSeeker.NewFromUserData(value) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function WriteSeeker:Seek(offset, whence) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function WriteSeeker:Write(p) end

-- Writer is the interface that wraps the basic Write method.
-- 
-- Write writes len(p) bytes from p to the underlying data stream.
-- It returns the number of bytes written from p (0 <= n <= len(p))
-- and any error encountered that caused the write to stop early.
-- Write must return a non-nil error if it returns n < len(p).
-- Write must not modify the slice data, even temporarily.
-- 
-- Implementations must not retain p.
---@class io.Writer
local Writer = {}
io.Writer = Writer

---check Type "io.Writer"
---@param value? any
---@return boolean
function Writer.Check(value) end

---create Go "io.Writer"
---@param value? any
---@return io.Writer|any "io.Writer"
function Writer.New(value) end

---create Go "io.Writer"
---@param value? table|any
---@return io.Writer|any "io.Writer"
function Writer.NewFromTable(value) end

---create Go "io.Writer"
---@param value? string|any
---@return io.Writer|any "io.Writer"
function Writer.NewFromJson(value) end

---create Go "io.Writer"
---@param value? userdata|any
---@return io.Writer|any "io.Writer"
function Writer.NewFromUserData(value) end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Writer:Write(p) end

-- WriterAt is the interface that wraps the basic WriteAt method.
-- 
-- WriteAt writes len(p) bytes from p to the underlying data stream
-- at offset off. It returns the number of bytes written from p (0 <= n <= len(p))
-- and any error encountered that caused the write to stop early.
-- WriteAt must return a non-nil error if it returns n < len(p).
-- 
-- If WriteAt is writing to a destination with a seek offset,
-- WriteAt should not affect nor be affected by the underlying
-- seek offset.
-- 
-- Clients of WriteAt can execute parallel WriteAt calls on the same
-- destination if the ranges do not overlap.
-- 
-- Implementations must not retain p.
---@class io.WriterAt
local WriterAt = {}
io.WriterAt = WriterAt

---check Type "io.WriterAt"
---@param value? any
---@return boolean
function WriterAt.Check(value) end

---create Go "io.WriterAt"
---@param value? any
---@return io.WriterAt|any "io.WriterAt"
function WriterAt.New(value) end

---create Go "io.WriterAt"
---@param value? table|any
---@return io.WriterAt|any "io.WriterAt"
function WriterAt.NewFromTable(value) end

---create Go "io.WriterAt"
---@param value? string|any
---@return io.WriterAt|any "io.WriterAt"
function WriterAt.NewFromJson(value) end

---create Go "io.WriterAt"
---@param value? userdata|any
---@return io.WriterAt|any "io.WriterAt"
function WriterAt.NewFromUserData(value) end


---WriteAt
---func([]byte, int64) (int, error)
---@param p string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function WriterAt:WriteAt(p, off) end

-- WriterTo is the interface that wraps the WriteTo method.
-- 
-- WriteTo writes data to w until there's no more data to write or
-- when an error occurs. The return value n is the number of bytes
-- written. Any error encountered during the write is also returned.
-- 
-- The Copy function uses WriterTo if available.
---@class io.WriterTo
local WriterTo = {}
io.WriterTo = WriterTo

---check Type "io.WriterTo"
---@param value? any
---@return boolean
function WriterTo.Check(value) end

---create Go "io.WriterTo"
---@param value? any
---@return io.WriterTo|any "io.WriterTo"
function WriterTo.New(value) end

---create Go "io.WriterTo"
---@param value? table|any
---@return io.WriterTo|any "io.WriterTo"
function WriterTo.NewFromTable(value) end

---create Go "io.WriterTo"
---@param value? string|any
---@return io.WriterTo|any "io.WriterTo"
function WriterTo.NewFromJson(value) end

---create Go "io.WriterTo"
---@param value? userdata|any
---@return io.WriterTo|any "io.WriterTo"
function WriterTo.NewFromUserData(value) end


---WriteTo
---func(io.Writer) (int64, error)
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function WriterTo:WriteTo(w) end


-- Copy copies from src to dst until either EOF is reached
-- on src or an error occurs. It returns the number of bytes
-- copied and the first error encountered while copying, if any.
-- 
-- A successful Copy returns err == nil, not err == EOF.
-- Because Copy is defined to read from src until EOF, it does
-- not treat an EOF from Read as an error to be reported.
-- 
-- If src implements [WriterTo],
-- the copy is implemented by calling src.WriteTo(dst).
-- Otherwise, if dst implements [ReaderFrom],
-- the copy is implemented by calling dst.ReadFrom(src).

---Copy
---func(io.Writer, io.Reader) (int64, error)
-- Copy copies from src to dst until either EOF is reached
-- on src or an error occurs. It returns the number of bytes
-- copied and the first error encountered while copying, if any.
-- 
-- A successful Copy returns err == nil, not err == EOF.
-- Because Copy is defined to read from src until EOF, it does
-- not treat an EOF from Read as an error to be reported.
-- 
-- If src implements [WriterTo],
-- the copy is implemented by calling src.WriteTo(dst).
-- Otherwise, if dst implements [ReaderFrom],
-- the copy is implemented by calling dst.ReadFrom(src).
---@param dst io.Writer|any "io.Writer"
---@param src io.Reader|any "io.Reader"
---@return number|any written "int64"
---@return string|nil|any err "error"
function io.Copy(dst, src) end


-- CopyBuffer is identical to Copy except that it stages through the
-- provided buffer (if one is required) rather than allocating a
-- temporary one. If buf is nil, one is allocated; otherwise if it has
-- zero length, CopyBuffer panics.
-- 
-- If either src implements [WriterTo] or dst implements [ReaderFrom],
-- buf will not be used to perform the copy.

---CopyBuffer
---func(io.Writer, io.Reader, []byte) (int64, error)
-- CopyBuffer is identical to Copy except that it stages through the
-- provided buffer (if one is required) rather than allocating a
-- temporary one. If buf is nil, one is allocated; otherwise if it has
-- zero length, CopyBuffer panics.
-- 
-- If either src implements [WriterTo] or dst implements [ReaderFrom],
-- buf will not be used to perform the copy.
---@param dst io.Writer|any "io.Writer"
---@param src io.Reader|any "io.Reader"
---@param buf string|any "[]byte"
---@return number|any written "int64"
---@return string|nil|any err "error"
function io.CopyBuffer(dst, src, buf) end


-- CopyN copies n bytes (or until an error) from src to dst.
-- It returns the number of bytes copied and the earliest
-- error encountered while copying.
-- On return, written == n if and only if err == nil.
-- 
-- If dst implements [ReaderFrom], the copy is implemented using it.

---CopyN
---func(io.Writer, io.Reader, int64) (int64, error)
-- CopyN copies n bytes (or until an error) from src to dst.
-- It returns the number of bytes copied and the earliest
-- error encountered while copying.
-- On return, written == n if and only if err == nil.
-- 
-- If dst implements [ReaderFrom], the copy is implemented using it.
---@param dst io.Writer|any "io.Writer"
---@param src io.Reader|any "io.Reader"
---@param n number|any "int64"
---@return number|any written "int64"
---@return string|nil|any err "error"
function io.CopyN(dst, src, n) end


-- LimitReader returns a Reader that reads from r
-- but stops with EOF after n bytes.
-- The underlying implementation is a *LimitedReader.

---LimitReader
---func(io.Reader, int64) io.Reader
-- LimitReader returns a Reader that reads from r
-- but stops with EOF after n bytes.
-- The underlying implementation is a *LimitedReader.
---@param r io.Reader|any "io.Reader"
---@param n number|any "int64"
---@return io.Reader|any r1 "io.Reader"
function io.LimitReader(r, n) end


-- MultiReader returns a Reader that's the logical concatenation of
-- the provided input readers. They're read sequentially. Once all
-- inputs have returned EOF, Read will return EOF.  If any of the readers
-- return a non-nil, non-EOF error, Read will return that error.

---MultiReader
---func(...io.Reader) io.Reader
-- MultiReader returns a Reader that's the logical concatenation of
-- the provided input readers. They're read sequentially. Once all
-- inputs have returned EOF, Read will return EOF.  If any of the readers
-- return a non-nil, non-EOF error, Read will return that error.
---@param ... io.Reader|any "[]io.Reader"
---@return io.Reader|any r1 "io.Reader"
function io.MultiReader(...) end


-- MultiWriter creates a writer that duplicates its writes to all the
-- provided writers, similar to the Unix tee(1) command.
-- 
-- Each write is written to each listed writer, one at a time.
-- If a listed writer returns an error, that overall write operation
-- stops and returns the error; it does not continue down the list.

---MultiWriter
---func(...io.Writer) io.Writer
-- MultiWriter creates a writer that duplicates its writes to all the
-- provided writers, similar to the Unix tee(1) command.
-- 
-- Each write is written to each listed writer, one at a time.
-- If a listed writer returns an error, that overall write operation
-- stops and returns the error; it does not continue down the list.
---@param ... io.Writer|any "[]io.Writer"
---@return io.Writer|any r1 "io.Writer"
function io.MultiWriter(...) end


-- NewOffsetWriter returns an [OffsetWriter] that writes to w
-- starting at offset off.

---NewOffsetWriter
---func(io.WriterAt, int64) *io.OffsetWriter
-- NewOffsetWriter returns an [OffsetWriter] that writes to w
-- starting at offset off.
---@param w io.WriterAt|any "io.WriterAt"
---@param off number|any "int64"
---@return io.OffsetWriter|any r1 "*io.OffsetWriter"
function io.NewOffsetWriter(w, off) end


-- NewSectionReader returns a [SectionReader] that reads from r
-- starting at offset off and stops with EOF after n bytes.

---NewSectionReader
---func(io.ReaderAt, int64, int64) *io.SectionReader
-- NewSectionReader returns a [SectionReader] that reads from r
-- starting at offset off and stops with EOF after n bytes.
---@param r io.ReaderAt|any "io.ReaderAt"
---@param off number|any "int64"
---@param n number|any "int64"
---@return io.SectionReader|any r1 "*io.SectionReader"
function io.NewSectionReader(r, off, n) end


-- NopCloser returns a [ReadCloser] with a no-op Close method wrapping
-- the provided [Reader] r.
-- If r implements [WriterTo], the returned [ReadCloser] will implement [WriterTo]
-- by forwarding calls to r.

---NopCloser
---func(io.Reader) io.ReadCloser
-- NopCloser returns a [ReadCloser] with a no-op Close method wrapping
-- the provided [Reader] r.
-- If r implements [WriterTo], the returned [ReadCloser] will implement [WriterTo]
-- by forwarding calls to r.
---@param r io.Reader|any "io.Reader"
---@return io.ReadCloser|any r1 "io.ReadCloser"
function io.NopCloser(r) end


-- Pipe creates a synchronous in-memory pipe.
-- It can be used to connect code expecting an [io.Reader]
-- with code expecting an [io.Writer].
-- 
-- Reads and Writes on the pipe are matched one to one
-- except when multiple Reads are needed to consume a single Write.
-- That is, each Write to the [PipeWriter] blocks until it has satisfied
-- one or more Reads from the [PipeReader] that fully consume
-- the written data.
-- The data is copied directly from the Write to the corresponding
-- Read (or Reads); there is no internal buffering.
-- 
-- It is safe to call Read and Write in parallel with each other or with Close.
-- Parallel calls to Read and parallel calls to Write are also safe:
-- the individual calls will be gated sequentially.

---Pipe
---func() (*io.PipeReader, *io.PipeWriter)
-- Pipe creates a synchronous in-memory pipe.
-- It can be used to connect code expecting an [io.Reader]
-- with code expecting an [io.Writer].
-- 
-- Reads and Writes on the pipe are matched one to one
-- except when multiple Reads are needed to consume a single Write.
-- That is, each Write to the [PipeWriter] blocks until it has satisfied
-- one or more Reads from the [PipeReader] that fully consume
-- the written data.
-- The data is copied directly from the Write to the corresponding
-- Read (or Reads); there is no internal buffering.
-- 
-- It is safe to call Read and Write in parallel with each other or with Close.
-- Parallel calls to Read and parallel calls to Write are also safe:
-- the individual calls will be gated sequentially.
---@return io.PipeReader|any r1 "*io.PipeReader"
---@return io.PipeWriter|any r2 "*io.PipeWriter"
function io.Pipe() end


-- ReadAll reads from r until an error or EOF and returns the data it read.
-- A successful call returns err == nil, not err == EOF. Because ReadAll is
-- defined to read from src until EOF, it does not treat an EOF from Read
-- as an error to be reported.

---ReadAll
---func(io.Reader) ([]byte, error)
-- ReadAll reads from r until an error or EOF and returns the data it read.
-- A successful call returns err == nil, not err == EOF. Because ReadAll is
-- defined to read from src until EOF, it does not treat an EOF from Read
-- as an error to be reported.
---@param r io.Reader|any "io.Reader"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function io.ReadAll(r) end


-- ReadAtLeast reads from r into buf until it has read at least min bytes.
-- It returns the number of bytes copied and an error if fewer bytes were read.
-- The error is EOF only if no bytes were read.
-- If an EOF happens after reading fewer than min bytes,
-- ReadAtLeast returns [ErrUnexpectedEOF].
-- If min is greater than the length of buf, ReadAtLeast returns [ErrShortBuffer].
-- On return, n >= min if and only if err == nil.
-- If r returns an error having read at least min bytes, the error is dropped.

---ReadAtLeast
---func(io.Reader, []byte, int) (int, error)
-- ReadAtLeast reads from r into buf until it has read at least min bytes.
-- It returns the number of bytes copied and an error if fewer bytes were read.
-- The error is EOF only if no bytes were read.
-- If an EOF happens after reading fewer than min bytes,
-- ReadAtLeast returns [ErrUnexpectedEOF].
-- If min is greater than the length of buf, ReadAtLeast returns [ErrShortBuffer].
-- On return, n >= min if and only if err == nil.
-- If r returns an error having read at least min bytes, the error is dropped.
---@param r io.Reader|any "io.Reader"
---@param buf string|any "[]byte"
---@param min number|any "int"
---@return number|any n "int"
---@return string|nil|any err "error"
function io.ReadAtLeast(r, buf, min) end


-- ReadFull reads exactly len(buf) bytes from r into buf.
-- It returns the number of bytes copied and an error if fewer bytes were read.
-- The error is EOF only if no bytes were read.
-- If an EOF happens after reading some but not all the bytes,
-- ReadFull returns [ErrUnexpectedEOF].
-- On return, n == len(buf) if and only if err == nil.
-- If r returns an error having read at least len(buf) bytes, the error is dropped.

---ReadFull
---func(io.Reader, []byte) (int, error)
-- ReadFull reads exactly len(buf) bytes from r into buf.
-- It returns the number of bytes copied and an error if fewer bytes were read.
-- The error is EOF only if no bytes were read.
-- If an EOF happens after reading some but not all the bytes,
-- ReadFull returns [ErrUnexpectedEOF].
-- On return, n == len(buf) if and only if err == nil.
-- If r returns an error having read at least len(buf) bytes, the error is dropped.
---@param r io.Reader|any "io.Reader"
---@param buf string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function io.ReadFull(r, buf) end


-- TeeReader returns a [Reader] that writes to w what it reads from r.
-- All reads from r performed through it are matched with
-- corresponding writes to w. There is no internal buffering -
-- the write must complete before the read completes.
-- Any error encountered while writing is reported as a read error.

---TeeReader
---func(io.Reader, io.Writer) io.Reader
-- TeeReader returns a [Reader] that writes to w what it reads from r.
-- All reads from r performed through it are matched with
-- corresponding writes to w. There is no internal buffering -
-- the write must complete before the read completes.
-- Any error encountered while writing is reported as a read error.
---@param r io.Reader|any "io.Reader"
---@param w io.Writer|any "io.Writer"
---@return io.Reader|any r1 "io.Reader"
function io.TeeReader(r, w) end


-- WriteString writes the contents of the string s to w, which accepts a slice of bytes.
-- If w implements [StringWriter], [StringWriter.WriteString] is invoked directly.
-- Otherwise, [Writer.Write] is called exactly once.

---WriteString
---func(io.Writer, string) (int, error)
-- WriteString writes the contents of the string s to w, which accepts a slice of bytes.
-- If w implements [StringWriter], [StringWriter.WriteString] is invoked directly.
-- Otherwise, [Writer.Write] is called exactly once.
---@param w io.Writer|any "io.Writer"
---@param s string|any "string"
---@return number|any n "int"
---@return string|nil|any err "error"
function io.WriteString(w, s) end


---Discard
---io.Writer
-- Discard is a [Writer] on which all Write calls succeed
-- without doing anything.
---@type io.Writer|any
io.Discard = nil

---EOF
---error
-- EOF is the error returned by Read when no more input is available.
-- (Read must return EOF itself, not an error wrapping EOF,
-- because callers will test for EOF using ==.)
-- Functions should return EOF only to signal a graceful end of input.
-- If the EOF occurs unexpectedly in a structured data stream,
-- the appropriate error is either [ErrUnexpectedEOF] or some other error
-- giving more detail.
---@type string|nil|any
io.EOF = nil

---ErrClosedPipe
---error
-- ErrClosedPipe is the error used for read or write operations on a closed pipe.
---@type string|nil|any
io.ErrClosedPipe = nil

---ErrNoProgress
---error
-- ErrNoProgress is returned by some clients of a [Reader] when
-- many calls to Read have failed to return any data or error,
-- usually the sign of a broken [Reader] implementation.
---@type string|nil|any
io.ErrNoProgress = nil

---ErrShortBuffer
---error
-- ErrShortBuffer means that a read required a longer buffer than was provided.
---@type string|nil|any
io.ErrShortBuffer = nil

---ErrShortWrite
---error
-- ErrShortWrite means that a write accepted fewer bytes than requested
-- but failed to return an explicit error.
---@type string|nil|any
io.ErrShortWrite = nil

---ErrUnexpectedEOF
---error
-- ErrUnexpectedEOF means that EOF was encountered in the
-- middle of reading a fixed-size block or data structure.
---@type string|nil|any
io.ErrUnexpectedEOF = nil

---SeekCurrent
---untyped int
-- Seek whence values.
---@type number|any
io.SeekCurrent = nil

---SeekEnd
---untyped int
-- Seek whence values.
---@type number|any
io.SeekEnd = nil

---SeekStart
---untyped int
-- Seek whence values.
---@type number|any
io.SeekStart = nil


return io