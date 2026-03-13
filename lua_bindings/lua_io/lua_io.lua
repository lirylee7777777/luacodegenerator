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


---ReadByte
---func() (byte, error)
---@return number r1 "byte"
---@return string|nil r2 "error"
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


---UnreadByte
---func() error
---@return string|nil r1 "error"
function ByteScanner:UnreadByte() end


-- ByteWriter is the interface that wraps the WriteByte method.
---@class io.ByteWriter
local ByteWriter = {}
io.ByteWriter = ByteWriter


---WriteByte
---func(byte) error
---@param c number "byte"
---@return string|nil r1 "error"
function ByteWriter:WriteByte(c) end


-- Closer is the interface that wraps the basic Close method.
-- 
-- The behavior of Close after the first call is undefined.
-- Specific implementations may document their own behavior.
---@class io.Closer
local Closer = {}
io.Closer = Closer


---Close
---func() error
---@return string|nil r1 "error"
function Closer:Close() end


-- A LimitedReader reads from R but limits the amount of
-- data returned to just N bytes. Each call to Read
-- updates N to reflect the new amount remaining.
-- Read returns EOF when N <= 0 or when the underlying R returns EOF.
---@class io.LimitedReader
local LimitedReader = {}
io.LimitedReader = LimitedReader

---R
---io.Reader
-- underlying reader
---@type io.Reader
LimitedReader.R = nil

---N
---int64
-- max bytes remaining
---@type number
LimitedReader.N = nil


---Read
---func([]byte) (int, error)
---@param p string "[]byte"
---@return number n "int"
---@return string|nil err "error"
function LimitedReader:Read(p) end


-- An OffsetWriter maps writes at offset base to offset base+off in the underlying writer.
---@class io.OffsetWriter
local OffsetWriter = {}
io.OffsetWriter = OffsetWriter


---Write
---func([]byte) (int, error)
---@param p string "[]byte"
---@return number n "int"
---@return string|nil err "error"
function OffsetWriter:Write(p) end


---WriteAt
---func([]byte, int64) (int, error)
---@param p string "[]byte"
---@param off number "int64"
---@return number n "int"
---@return string|nil err "error"
function OffsetWriter:WriteAt(p, off) end


---Seek
---func(int64, int) (int64, error)
---@param offset number "int64"
---@param whence number "int"
---@return number r1 "int64"
---@return string|nil r2 "error"
function OffsetWriter:Seek(offset, whence) end


-- A PipeReader is the read half of a pipe.
---@class io.PipeReader
local PipeReader = {}
io.PipeReader = PipeReader

---pipe
---io.pipe
---@type io.pipe
PipeReader.pipe = nil


---Read
---func([]byte) (int, error)
-- Read implements the standard Read interface:
-- it reads data from the pipe, blocking until a writer
-- arrives or the write end is closed.
-- If the write end is closed with an error, that error is
-- returned as err; otherwise err is EOF.
---@param data string "[]byte"
---@return number n "int"
---@return string|nil err "error"
function PipeReader:Read(data) end


---Close
---func() error
-- Close closes the reader; subsequent writes to the
-- write half of the pipe will return the error [ErrClosedPipe].
---@return string|nil r1 "error"
function PipeReader:Close() end


---CloseWithError
---func(error) error
-- CloseWithError closes the reader; subsequent writes
-- to the write half of the pipe will return the error err.
-- 
-- CloseWithError never overwrites the previous error if it exists
-- and always returns nil.
---@param err string|nil "error"
---@return string|nil r1 "error"
function PipeReader:CloseWithError(err) end


-- A PipeWriter is the write half of a pipe.
---@class io.PipeWriter
local PipeWriter = {}
io.PipeWriter = PipeWriter


---Write
---func([]byte) (int, error)
-- Write implements the standard Write interface:
-- it writes data to the pipe, blocking until one or more readers
-- have consumed all the data or the read end is closed.
-- If the read end is closed with an error, that err is
-- returned as err; otherwise err is [ErrClosedPipe].
---@param data string "[]byte"
---@return number n "int"
---@return string|nil err "error"
function PipeWriter:Write(data) end


---Close
---func() error
-- Close closes the writer; subsequent reads from the
-- read half of the pipe will return no bytes and EOF.
---@return string|nil r1 "error"
function PipeWriter:Close() end


---CloseWithError
---func(error) error
-- CloseWithError closes the writer; subsequent reads from the
-- read half of the pipe will return no bytes and the error err,
-- or EOF if err is nil.
-- 
-- CloseWithError never overwrites the previous error if it exists
-- and always returns nil.
---@param err string|nil "error"
---@return string|nil r1 "error"
function PipeWriter:CloseWithError(err) end


-- ReadCloser is the interface that groups the basic Read and Close methods.
---@class io.ReadCloser
local ReadCloser = {}
io.ReadCloser = ReadCloser


-- ReadSeekCloser is the interface that groups the basic Read, Seek and Close
-- methods.
---@class io.ReadSeekCloser
local ReadSeekCloser = {}
io.ReadSeekCloser = ReadSeekCloser


-- ReadSeeker is the interface that groups the basic Read and Seek methods.
---@class io.ReadSeeker
local ReadSeeker = {}
io.ReadSeeker = ReadSeeker


-- ReadWriteCloser is the interface that groups the basic Read, Write and Close methods.
---@class io.ReadWriteCloser
local ReadWriteCloser = {}
io.ReadWriteCloser = ReadWriteCloser


-- ReadWriteSeeker is the interface that groups the basic Read, Write and Seek methods.
---@class io.ReadWriteSeeker
local ReadWriteSeeker = {}
io.ReadWriteSeeker = ReadWriteSeeker


-- ReadWriter is the interface that groups the basic Read and Write methods.
---@class io.ReadWriter
local ReadWriter = {}
io.ReadWriter = ReadWriter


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


---Read
---func([]byte) (int, error)
---@param p string "[]byte"
---@return number n "int"
---@return string|nil err "error"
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


---ReadAt
---func([]byte, int64) (int, error)
---@param p string "[]byte"
---@param off number "int64"
---@return number n "int"
---@return string|nil err "error"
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


---ReadFrom
---func(io.Reader) (int64, error)
---@param r io.Reader "io.Reader"
---@return number n "int64"
---@return string|nil err "error"
function ReaderFrom:ReadFrom(r) end


-- RuneReader is the interface that wraps the ReadRune method.
-- 
-- ReadRune reads a single encoded Unicode character
-- and returns the rune and its size in bytes. If no character is
-- available, err will be set.
---@class io.RuneReader
local RuneReader = {}
io.RuneReader = RuneReader


---ReadRune
---func() (rune, int, error)
---@return number r "rune"
---@return number size "int"
---@return string|nil err "error"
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


---UnreadRune
---func() error
---@return string|nil r1 "error"
function RuneScanner:UnreadRune() end


-- SectionReader implements Read, Seek, and ReadAt on a section
-- of an underlying [ReaderAt].
---@class io.SectionReader
local SectionReader = {}
io.SectionReader = SectionReader


---Read
---func([]byte) (int, error)
---@param p string "[]byte"
---@return number n "int"
---@return string|nil err "error"
function SectionReader:Read(p) end


---Seek
---func(int64, int) (int64, error)
---@param offset number "int64"
---@param whence number "int"
---@return number r1 "int64"
---@return string|nil r2 "error"
function SectionReader:Seek(offset, whence) end


---ReadAt
---func([]byte, int64) (int, error)
---@param p string "[]byte"
---@param off number "int64"
---@return number n "int"
---@return string|nil err "error"
function SectionReader:ReadAt(p, off) end


---Size
---func() int64
-- Size returns the size of the section in bytes.
---@return number r1 "int64"
function SectionReader:Size() end


---Outer
---func() (io.ReaderAt, int64, int64)
-- Outer returns the underlying [ReaderAt] and offsets for the section.
-- 
-- The returned values are the same that were passed to [NewSectionReader]
-- when the [SectionReader] was created.
---@return io.ReaderAt r "io.ReaderAt"
---@return number off "int64"
---@return number n "int64"
function SectionReader:Outer() end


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


---Seek
---func(int64, int) (int64, error)
---@param offset number "int64"
---@param whence number "int"
---@return number r1 "int64"
---@return string|nil r2 "error"
function Seeker:Seek(offset, whence) end


-- StringWriter is the interface that wraps the WriteString method.
---@class io.StringWriter
local StringWriter = {}
io.StringWriter = StringWriter


---WriteString
---func(string) (int, error)
---@param s string "string"
---@return number n "int"
---@return string|nil err "error"
function StringWriter:WriteString(s) end


-- WriteCloser is the interface that groups the basic Write and Close methods.
---@class io.WriteCloser
local WriteCloser = {}
io.WriteCloser = WriteCloser


-- WriteSeeker is the interface that groups the basic Write and Seek methods.
---@class io.WriteSeeker
local WriteSeeker = {}
io.WriteSeeker = WriteSeeker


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


---Write
---func([]byte) (int, error)
---@param p string "[]byte"
---@return number n "int"
---@return string|nil err "error"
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


---WriteAt
---func([]byte, int64) (int, error)
---@param p string "[]byte"
---@param off number "int64"
---@return number n "int"
---@return string|nil err "error"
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


---WriteTo
---func(io.Writer) (int64, error)
---@param w io.Writer "io.Writer"
---@return number n "int64"
---@return string|nil err "error"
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
---@param dst io.Writer "io.Writer"
---@param src io.Reader "io.Reader"
---@return number written "int64"
---@return string|nil err "error"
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
---@param dst io.Writer "io.Writer"
---@param src io.Reader "io.Reader"
---@param buf string "[]byte"
---@return number written "int64"
---@return string|nil err "error"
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
---@param dst io.Writer "io.Writer"
---@param src io.Reader "io.Reader"
---@param n number "int64"
---@return number written "int64"
---@return string|nil err "error"
function io.CopyN(dst, src, n) end


-- LimitReader returns a Reader that reads from r
-- but stops with EOF after n bytes.
-- The underlying implementation is a *LimitedReader.

---LimitReader
---func(io.Reader, int64) io.Reader
-- LimitReader returns a Reader that reads from r
-- but stops with EOF after n bytes.
-- The underlying implementation is a *LimitedReader.
---@param r io.Reader "io.Reader"
---@param n number "int64"
---@return io.Reader r1 "io.Reader"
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
---@param ... io.Reader "[]io.Reader"
---@return io.Reader r1 "io.Reader"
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
---@param ... io.Writer "[]io.Writer"
---@return io.Writer r1 "io.Writer"
function io.MultiWriter(...) end


-- NewOffsetWriter returns an [OffsetWriter] that writes to w
-- starting at offset off.

---NewOffsetWriter
---func(io.WriterAt, int64) *io.OffsetWriter
-- NewOffsetWriter returns an [OffsetWriter] that writes to w
-- starting at offset off.
---@param w io.WriterAt "io.WriterAt"
---@param off number "int64"
---@return io.OffsetWriter r1 "*io.OffsetWriter"
function io.NewOffsetWriter(w, off) end


-- NewSectionReader returns a [SectionReader] that reads from r
-- starting at offset off and stops with EOF after n bytes.

---NewSectionReader
---func(io.ReaderAt, int64, int64) *io.SectionReader
-- NewSectionReader returns a [SectionReader] that reads from r
-- starting at offset off and stops with EOF after n bytes.
---@param r io.ReaderAt "io.ReaderAt"
---@param off number "int64"
---@param n number "int64"
---@return io.SectionReader r1 "*io.SectionReader"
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
---@param r io.Reader "io.Reader"
---@return io.ReadCloser r1 "io.ReadCloser"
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
---@return io.PipeReader r1 "*io.PipeReader"
---@return io.PipeWriter r2 "*io.PipeWriter"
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
---@param r io.Reader "io.Reader"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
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
---@param r io.Reader "io.Reader"
---@param buf string "[]byte"
---@param min number "int"
---@return number n "int"
---@return string|nil err "error"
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
---@param r io.Reader "io.Reader"
---@param buf string "[]byte"
---@return number n "int"
---@return string|nil err "error"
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
---@param r io.Reader "io.Reader"
---@param w io.Writer "io.Writer"
---@return io.Reader r1 "io.Reader"
function io.TeeReader(r, w) end


-- WriteString writes the contents of the string s to w, which accepts a slice of bytes.
-- If w implements [StringWriter], [StringWriter.WriteString] is invoked directly.
-- Otherwise, [Writer.Write] is called exactly once.

---WriteString
---func(io.Writer, string) (int, error)
-- WriteString writes the contents of the string s to w, which accepts a slice of bytes.
-- If w implements [StringWriter], [StringWriter.WriteString] is invoked directly.
-- Otherwise, [Writer.Write] is called exactly once.
---@param w io.Writer "io.Writer"
---@param s string "string"
---@return number n "int"
---@return string|nil err "error"
function io.WriteString(w, s) end


---Discard
---io.Writer
-- Discard is a [Writer] on which all Write calls succeed
-- without doing anything.
---@type io.Writer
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
---@type string|nil
io.EOF = nil

---ErrClosedPipe
---error
-- ErrClosedPipe is the error used for read or write operations on a closed pipe.
---@type string|nil
io.ErrClosedPipe = nil

---ErrNoProgress
---error
-- ErrNoProgress is returned by some clients of a [Reader] when
-- many calls to Read have failed to return any data or error,
-- usually the sign of a broken [Reader] implementation.
---@type string|nil
io.ErrNoProgress = nil

---ErrShortBuffer
---error
-- ErrShortBuffer means that a read required a longer buffer than was provided.
---@type string|nil
io.ErrShortBuffer = nil

---ErrShortWrite
---error
-- ErrShortWrite means that a write accepted fewer bytes than requested
-- but failed to return an explicit error.
---@type string|nil
io.ErrShortWrite = nil

---ErrUnexpectedEOF
---error
-- ErrUnexpectedEOF means that EOF was encountered in the
-- middle of reading a fixed-size block or data structure.
---@type string|nil
io.ErrUnexpectedEOF = nil

---SeekCurrent
---untyped int
-- Seek whence values.
---@type number
io.SeekCurrent = nil

---SeekEnd
---untyped int
-- Seek whence values.
---@type number
io.SeekEnd = nil

---SeekStart
---untyped int
-- Seek whence values.
---@type number
io.SeekStart = nil



---@class io.GoTypeCreator
local GoTypeCreator = {}
io.GoTypeCreator = GoTypeCreator


---create Go io.ByteReader
---@param value? table|string|io.ByteReader|userdata|nil
---@return io.ByteReader "ByteReader" 
function GoTypeCreator.NewByteReader(value) end

---create Go io.ByteScanner
---@param value? table|string|io.ByteScanner|userdata|nil
---@return io.ByteScanner "ByteScanner" 
function GoTypeCreator.NewByteScanner(value) end

---create Go io.ByteWriter
---@param value? table|string|io.ByteWriter|userdata|nil
---@return io.ByteWriter "ByteWriter" 
function GoTypeCreator.NewByteWriter(value) end

---create Go io.Closer
---@param value? table|string|io.Closer|userdata|nil
---@return io.Closer "Closer" 
function GoTypeCreator.NewCloser(value) end

---create Go io.LimitedReader
---@param value? table|string|io.LimitedReader|userdata|nil
---@return io.LimitedReader "LimitedReader" 
function GoTypeCreator.NewLimitedReader(value) end

---create Go io.OffsetWriter
---@param value? table|string|io.OffsetWriter|userdata|nil
---@return io.OffsetWriter "OffsetWriter" 
function GoTypeCreator.NewOffsetWriter(value) end

---create Go io.PipeReader
---@param value? table|string|io.PipeReader|userdata|nil
---@return io.PipeReader "PipeReader" 
function GoTypeCreator.NewPipeReader(value) end

---create Go io.PipeWriter
---@param value? table|string|io.PipeWriter|userdata|nil
---@return io.PipeWriter "PipeWriter" 
function GoTypeCreator.NewPipeWriter(value) end

---create Go io.ReadCloser
---@param value? table|string|io.ReadCloser|userdata|nil
---@return io.ReadCloser "ReadCloser" 
function GoTypeCreator.NewReadCloser(value) end

---create Go io.ReadSeekCloser
---@param value? table|string|io.ReadSeekCloser|userdata|nil
---@return io.ReadSeekCloser "ReadSeekCloser" 
function GoTypeCreator.NewReadSeekCloser(value) end

---create Go io.ReadSeeker
---@param value? table|string|io.ReadSeeker|userdata|nil
---@return io.ReadSeeker "ReadSeeker" 
function GoTypeCreator.NewReadSeeker(value) end

---create Go io.ReadWriteCloser
---@param value? table|string|io.ReadWriteCloser|userdata|nil
---@return io.ReadWriteCloser "ReadWriteCloser" 
function GoTypeCreator.NewReadWriteCloser(value) end

---create Go io.ReadWriteSeeker
---@param value? table|string|io.ReadWriteSeeker|userdata|nil
---@return io.ReadWriteSeeker "ReadWriteSeeker" 
function GoTypeCreator.NewReadWriteSeeker(value) end

---create Go io.ReadWriter
---@param value? table|string|io.ReadWriter|userdata|nil
---@return io.ReadWriter "ReadWriter" 
function GoTypeCreator.NewReadWriter(value) end

---create Go io.Reader
---@param value? table|string|io.Reader|userdata|nil
---@return io.Reader "Reader" 
function GoTypeCreator.NewReader(value) end

---create Go io.ReaderAt
---@param value? table|string|io.ReaderAt|userdata|nil
---@return io.ReaderAt "ReaderAt" 
function GoTypeCreator.NewReaderAt(value) end

---create Go io.ReaderFrom
---@param value? table|string|io.ReaderFrom|userdata|nil
---@return io.ReaderFrom "ReaderFrom" 
function GoTypeCreator.NewReaderFrom(value) end

---create Go io.RuneReader
---@param value? table|string|io.RuneReader|userdata|nil
---@return io.RuneReader "RuneReader" 
function GoTypeCreator.NewRuneReader(value) end

---create Go io.RuneScanner
---@param value? table|string|io.RuneScanner|userdata|nil
---@return io.RuneScanner "RuneScanner" 
function GoTypeCreator.NewRuneScanner(value) end

---create Go io.SectionReader
---@param value? table|string|io.SectionReader|userdata|nil
---@return io.SectionReader "SectionReader" 
function GoTypeCreator.NewSectionReader(value) end

---create Go io.Seeker
---@param value? table|string|io.Seeker|userdata|nil
---@return io.Seeker "Seeker" 
function GoTypeCreator.NewSeeker(value) end

---create Go io.StringWriter
---@param value? table|string|io.StringWriter|userdata|nil
---@return io.StringWriter "StringWriter" 
function GoTypeCreator.NewStringWriter(value) end

---create Go io.WriteCloser
---@param value? table|string|io.WriteCloser|userdata|nil
---@return io.WriteCloser "WriteCloser" 
function GoTypeCreator.NewWriteCloser(value) end

---create Go io.WriteSeeker
---@param value? table|string|io.WriteSeeker|userdata|nil
---@return io.WriteSeeker "WriteSeeker" 
function GoTypeCreator.NewWriteSeeker(value) end

---create Go io.Writer
---@param value? table|string|io.Writer|userdata|nil
---@return io.Writer "Writer" 
function GoTypeCreator.NewWriter(value) end

---create Go io.WriterAt
---@param value? table|string|io.WriterAt|userdata|nil
---@return io.WriterAt "WriterAt" 
function GoTypeCreator.NewWriterAt(value) end

---create Go io.WriterTo
---@param value? table|string|io.WriterTo|userdata|nil
---@return io.WriterTo "WriterTo" 
function GoTypeCreator.NewWriterTo(value) end


return io