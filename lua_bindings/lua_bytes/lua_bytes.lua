---@meta

error("DO NOT REQUIRE THIS FILE")


---@class bytes
bytes = {}

-- A Buffer is a variable-sized buffer of bytes with [Buffer.Read] and [Buffer.Write] methods.
-- The zero value for Buffer is an empty buffer ready to use.
---@class bytes.Buffer
local Buffer = {}
bytes.Buffer = Buffer

---check Type "*bytes.Buffer"
---@param value? any
---@return boolean
function Buffer.Check(value) end

---create Go "bytes.Buffer"
---@param value? any
---@return bytes.Buffer|any "*bytes.Buffer"
function Buffer.New(value) end

---create Go "bytes.Buffer"
---@param value? table|any
---@return bytes.Buffer|any "*bytes.Buffer"
function Buffer.NewFromTable(value) end

---create Go "bytes.Buffer"
---@param value? string|any
---@return bytes.Buffer|any "*bytes.Buffer"
function Buffer.NewFromJson(value) end

---create Go "bytes.Buffer"
---@param value? userdata|any
---@return bytes.Buffer|any "*bytes.Buffer"
function Buffer.NewFromUserData(value) end


---Available
---func() int
-- Available returns how many bytes are unused in the buffer.
---@return number|any r1 "int"
function Buffer:Available() end


---AvailableBuffer
---func() []byte
-- AvailableBuffer returns an empty buffer with b.Available() capacity.
-- This buffer is intended to be appended to and
-- passed to an immediately succeeding [Buffer.Write] call.
-- The buffer is only valid until the next write operation on b.
---@return string|any r1 "[]byte"
function Buffer:AvailableBuffer() end


---Bytes
---func() []byte
-- Bytes returns a slice of length b.Len() holding the unread portion of the buffer.
-- The slice is valid for use only until the next buffer modification (that is,
-- only until the next call to a method like [Buffer.Read], [Buffer.Write], [Buffer.Reset], or [Buffer.Truncate]).
-- The slice aliases the buffer content at least until the next buffer modification,
-- so immediate changes to the slice will affect the result of future reads.
---@return string|any r1 "[]byte"
function Buffer:Bytes() end


---Cap
---func() int
-- Cap returns the capacity of the buffer's underlying byte slice, that is, the
-- total space allocated for the buffer's data.
---@return number|any r1 "int"
function Buffer:Cap() end


---Grow
---func(int)
-- Grow grows the buffer's capacity, if necessary, to guarantee space for
-- another n bytes. After Grow(n), at least n bytes can be written to the
-- buffer without another allocation.
-- If n is negative, Grow will panic.
-- If the buffer can't grow it will panic with [ErrTooLarge].
---@param n number|any "int"
function Buffer:Grow(n) end


---Len
---func() int
-- Len returns the number of bytes of the unread portion of the buffer;
-- b.Len() == len(b.Bytes()).
---@return number|any r1 "int"
function Buffer:Len() end


---Next
---func(int) []byte
-- Next returns a slice containing the next n bytes from the buffer,
-- advancing the buffer as if the bytes had been returned by [Buffer.Read].
-- If there are fewer than n bytes in the buffer, Next returns the entire buffer.
-- The slice is only valid until the next call to a read or write method.
---@param n number|any "int"
---@return string|any r1 "[]byte"
function Buffer:Next(n) end


---Read
---func([]byte) (int, error)
-- Read reads the next len(p) bytes from the buffer or until the buffer
-- is drained. The return value n is the number of bytes read. If the
-- buffer has no data to return, err is [io.EOF] (unless len(p) is zero);
-- otherwise it is nil.
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Buffer:Read(p) end


---ReadByte
---func() (byte, error)
-- ReadByte reads and returns the next byte from the buffer.
-- If no byte is available, it returns error [io.EOF].
---@return number|any r1 "byte"
---@return string|nil|any r2 "error"
function Buffer:ReadByte() end


---ReadBytes
---func(byte) ([]byte, error)
-- ReadBytes reads until the first occurrence of delim in the input,
-- returning a slice containing the data up to and including the delimiter.
-- If ReadBytes encounters an error before finding a delimiter,
-- it returns the data read before the error and the error itself (often [io.EOF]).
-- ReadBytes returns err != nil if and only if the returned data does not end in
-- delim.
---@param delim number|any "byte"
---@return string|any line "[]byte"
---@return string|nil|any err "error"
function Buffer:ReadBytes(delim) end


---ReadFrom
---func(io.Reader) (int64, error)
-- ReadFrom reads data from r until EOF and appends it to the buffer, growing
-- the buffer as needed. The return value n is the number of bytes read. Any
-- error except io.EOF encountered during the read is also returned. If the
-- buffer becomes too large, ReadFrom will panic with [ErrTooLarge].
---@param r io.Reader|any "io.Reader"
---@return number|any n "int64"
---@return string|nil|any err "error"
function Buffer:ReadFrom(r) end


---ReadRune
---func() (rune, int, error)
-- ReadRune reads and returns the next UTF-8-encoded
-- Unicode code point from the buffer.
-- If no bytes are available, the error returned is io.EOF.
-- If the bytes are an erroneous UTF-8 encoding, it
-- consumes one byte and returns U+FFFD, 1.
---@return number|any r "rune"
---@return number|any size "int"
---@return string|nil|any err "error"
function Buffer:ReadRune() end


---ReadString
---func(byte) (string, error)
-- ReadString reads until the first occurrence of delim in the input,
-- returning a string containing the data up to and including the delimiter.
-- If ReadString encounters an error before finding a delimiter,
-- it returns the data read before the error and the error itself (often [io.EOF]).
-- ReadString returns err != nil if and only if the returned data does not end
-- in delim.
---@param delim number|any "byte"
---@return string|any line "string"
---@return string|nil|any err "error"
function Buffer:ReadString(delim) end


---Reset
---func()
-- Reset resets the buffer to be empty,
-- but it retains the underlying storage for use by future writes.
-- Reset is the same as [Buffer.Truncate](0).
function Buffer:Reset() end


---String
---func() string
-- String returns the contents of the unread portion of the buffer
-- as a string. If the [Buffer] is a nil pointer, it returns "<nil>".
-- 
-- To build strings more efficiently, see the [strings.Builder] type.
---@return string|any r1 "string"
function Buffer:String() end


---Truncate
---func(int)
-- Truncate discards all but the first n unread bytes from the buffer
-- but continues to use the same allocated storage.
-- It panics if n is negative or greater than the length of the buffer.
---@param n number|any "int"
function Buffer:Truncate(n) end


---UnreadByte
---func() error
-- UnreadByte unreads the last byte returned by the most recent successful
-- read operation that read at least one byte. If a write has happened since
-- the last read, if the last read returned an error, or if the read read zero
-- bytes, UnreadByte returns an error.
---@return string|nil|any r1 "error"
function Buffer:UnreadByte() end


---UnreadRune
---func() error
-- UnreadRune unreads the last rune returned by [Buffer.ReadRune].
-- If the most recent read or write operation on the buffer was
-- not a successful [Buffer.ReadRune], UnreadRune returns an error.  (In this regard
-- it is stricter than [Buffer.UnreadByte], which will unread the last byte
-- from any read operation.)
---@return string|nil|any r1 "error"
function Buffer:UnreadRune() end


---Write
---func([]byte) (int, error)
-- Write appends the contents of p to the buffer, growing the buffer as
-- needed. The return value n is the length of p; err is always nil. If the
-- buffer becomes too large, Write will panic with [ErrTooLarge].
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Buffer:Write(p) end


---WriteByte
---func(byte) error
-- WriteByte appends the byte c to the buffer, growing the buffer as needed.
-- The returned error is always nil, but is included to match [bufio.Writer]'s
-- WriteByte. If the buffer becomes too large, WriteByte will panic with
-- [ErrTooLarge].
---@param c number|any "byte"
---@return string|nil|any r1 "error"
function Buffer:WriteByte(c) end


---WriteRune
---func(rune) (int, error)
-- WriteRune appends the UTF-8 encoding of Unicode code point r to the
-- buffer, returning its length and an error, which is always nil but is
-- included to match [bufio.Writer]'s WriteRune. The buffer is grown as needed;
-- if it becomes too large, WriteRune will panic with [ErrTooLarge].
---@param r number|any "rune"
---@return number|any n "int"
---@return string|nil|any err "error"
function Buffer:WriteRune(r) end


---WriteString
---func(string) (int, error)
-- WriteString appends the contents of s to the buffer, growing the buffer as
-- needed. The return value n is the length of s; err is always nil. If the
-- buffer becomes too large, WriteString will panic with [ErrTooLarge].
---@param s string|any "string"
---@return number|any n "int"
---@return string|nil|any err "error"
function Buffer:WriteString(s) end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo writes data to w until the buffer is drained or an error occurs.
-- The return value n is the number of bytes written; it always fits into an
-- int, but it is int64 to match the [io.WriterTo] interface. Any error
-- encountered during the write is also returned.
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function Buffer:WriteTo(w) end

-- A Reader implements the [io.Reader], [io.ReaderAt], [io.WriterTo], [io.Seeker],
-- [io.ByteScanner], and [io.RuneScanner] interfaces by reading from
-- a byte slice.
-- Unlike a [Buffer], a Reader is read-only and supports seeking.
-- The zero value for Reader operates like a Reader of an empty slice.
---@class bytes.Reader
local Reader = {}
bytes.Reader = Reader

---check Type "*bytes.Reader"
---@param value? any
---@return boolean
function Reader.Check(value) end

---create Go "bytes.Reader"
---@param value? any
---@return bytes.Reader|any "*bytes.Reader"
function Reader.New(value) end

---create Go "bytes.Reader"
---@param value? table|any
---@return bytes.Reader|any "*bytes.Reader"
function Reader.NewFromTable(value) end

---create Go "bytes.Reader"
---@param value? string|any
---@return bytes.Reader|any "*bytes.Reader"
function Reader.NewFromJson(value) end

---create Go "bytes.Reader"
---@param value? userdata|any
---@return bytes.Reader|any "*bytes.Reader"
function Reader.NewFromUserData(value) end


---Len
---func() int
-- Len returns the number of bytes of the unread portion of the
-- slice.
---@return number|any r1 "int"
function Reader:Len() end


---Read
---func([]byte) (int, error)
-- Read implements the [io.Reader] interface.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Reader:Read(b) end


---ReadAt
---func([]byte, int64) (int, error)
-- ReadAt implements the [io.ReaderAt] interface.
---@param b string|any "[]byte"
---@param off number|any "int64"
---@return number|any n "int"
---@return string|nil|any err "error"
function Reader:ReadAt(b, off) end


---ReadByte
---func() (byte, error)
-- ReadByte implements the [io.ByteReader] interface.
---@return number|any r1 "byte"
---@return string|nil|any r2 "error"
function Reader:ReadByte() end


---ReadRune
---func() (rune, int, error)
-- ReadRune implements the [io.RuneReader] interface.
---@return number|any ch "rune"
---@return number|any size "int"
---@return string|nil|any err "error"
function Reader:ReadRune() end


---Reset
---func([]byte)
-- Reset resets the [Reader] to be reading from b.
---@param b string|any "[]byte"
function Reader:Reset(b) end


---Seek
---func(int64, int) (int64, error)
-- Seek implements the [io.Seeker] interface.
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function Reader:Seek(offset, whence) end


---Size
---func() int64
-- Size returns the original length of the underlying byte slice.
-- Size is the number of bytes available for reading via [Reader.ReadAt].
-- The result is unaffected by any method calls except [Reader.Reset].
---@return number|any r1 "int64"
function Reader:Size() end


---UnreadByte
---func() error
-- UnreadByte complements [Reader.ReadByte] in implementing the [io.ByteScanner] interface.
---@return string|nil|any r1 "error"
function Reader:UnreadByte() end


---UnreadRune
---func() error
-- UnreadRune complements [Reader.ReadRune] in implementing the [io.RuneScanner] interface.
---@return string|nil|any r1 "error"
function Reader:UnreadRune() end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo implements the [io.WriterTo] interface.
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function Reader:WriteTo(w) end


-- Clone returns a copy of b[:len(b)].
-- The result may have additional unused capacity.
-- Clone(nil) returns nil.

---Clone
---func([]byte) []byte
-- Clone returns a copy of b[:len(b)].
-- The result may have additional unused capacity.
-- Clone(nil) returns nil.
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.Clone(b) end


-- Compare returns an integer comparing two byte slices lexicographically.
-- The result will be 0 if a == b, -1 if a < b, and +1 if a > b.
-- A nil argument is equivalent to an empty slice.

---Compare
---func([]byte, []byte) int
-- Compare returns an integer comparing two byte slices lexicographically.
-- The result will be 0 if a == b, -1 if a < b, and +1 if a > b.
-- A nil argument is equivalent to an empty slice.
---@param a string|any "[]byte"
---@param b string|any "[]byte"
---@return number|any r1 "int"
function bytes.Compare(a, b) end


-- Contains reports whether subslice is within b.

---Contains
---func([]byte, []byte) bool
-- Contains reports whether subslice is within b.
---@param b string|any "[]byte"
---@param subslice string|any "[]byte"
---@return boolean|any r1 "bool"
function bytes.Contains(b, subslice) end


-- ContainsAny reports whether any of the UTF-8-encoded code points in chars are within b.

---ContainsAny
---func([]byte, string) bool
-- ContainsAny reports whether any of the UTF-8-encoded code points in chars are within b.
---@param b string|any "[]byte"
---@param chars string|any "string"
---@return boolean|any r1 "bool"
function bytes.ContainsAny(b, chars) end


-- ContainsFunc reports whether any of the UTF-8-encoded code points r within b satisfy f(r).

---ContainsFunc
---func([]byte, func(rune) bool) bool
-- ContainsFunc reports whether any of the UTF-8-encoded code points r within b satisfy f(r).
---@param b string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return boolean|any r1 "bool"
function bytes.ContainsFunc(b, f) end


-- ContainsRune reports whether the rune is contained in the UTF-8-encoded byte slice b.

---ContainsRune
---func([]byte, rune) bool
-- ContainsRune reports whether the rune is contained in the UTF-8-encoded byte slice b.
---@param b string|any "[]byte"
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function bytes.ContainsRune(b, r) end


-- Count counts the number of non-overlapping instances of sep in s.
-- If sep is an empty slice, Count returns 1 + the number of UTF-8-encoded code points in s.

---Count
---func([]byte, []byte) int
-- Count counts the number of non-overlapping instances of sep in s.
-- If sep is an empty slice, Count returns 1 + the number of UTF-8-encoded code points in s.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return number|any r1 "int"
function bytes.Count(s, sep) end


-- Cut slices s around the first instance of sep,
-- returning the text before and after sep.
-- The found result reports whether sep appears in s.
-- If sep does not appear in s, cut returns s, nil, false.
-- 
-- Cut returns slices of the original slice s, not copies.

---Cut
---func([]byte, []byte) ([]byte, []byte, bool)
-- Cut slices s around the first instance of sep,
-- returning the text before and after sep.
-- The found result reports whether sep appears in s.
-- If sep does not appear in s, cut returns s, nil, false.
-- 
-- Cut returns slices of the original slice s, not copies.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return string|any before "[]byte"
---@return string|any after "[]byte"
---@return boolean|any found "bool"
function bytes.Cut(s, sep) end


-- CutPrefix returns s without the provided leading prefix byte slice
-- and reports whether it found the prefix.
-- If s doesn't start with prefix, CutPrefix returns s, false.
-- If prefix is the empty byte slice, CutPrefix returns s, true.
-- 
-- CutPrefix returns slices of the original slice s, not copies.

---CutPrefix
---func([]byte, []byte) ([]byte, bool)
-- CutPrefix returns s without the provided leading prefix byte slice
-- and reports whether it found the prefix.
-- If s doesn't start with prefix, CutPrefix returns s, false.
-- If prefix is the empty byte slice, CutPrefix returns s, true.
-- 
-- CutPrefix returns slices of the original slice s, not copies.
---@param s string|any "[]byte"
---@param prefix string|any "[]byte"
---@return string|any after "[]byte"
---@return boolean|any found "bool"
function bytes.CutPrefix(s, prefix) end


-- CutSuffix returns s without the provided ending suffix byte slice
-- and reports whether it found the suffix.
-- If s doesn't end with suffix, CutSuffix returns s, false.
-- If suffix is the empty byte slice, CutSuffix returns s, true.
-- 
-- CutSuffix returns slices of the original slice s, not copies.

---CutSuffix
---func([]byte, []byte) ([]byte, bool)
-- CutSuffix returns s without the provided ending suffix byte slice
-- and reports whether it found the suffix.
-- If s doesn't end with suffix, CutSuffix returns s, false.
-- If suffix is the empty byte slice, CutSuffix returns s, true.
-- 
-- CutSuffix returns slices of the original slice s, not copies.
---@param s string|any "[]byte"
---@param suffix string|any "[]byte"
---@return string|any before "[]byte"
---@return boolean|any found "bool"
function bytes.CutSuffix(s, suffix) end


-- Equal reports whether a and b
-- are the same length and contain the same bytes.
-- A nil argument is equivalent to an empty slice.

---Equal
---func([]byte, []byte) bool
-- Equal reports whether a and b
-- are the same length and contain the same bytes.
-- A nil argument is equivalent to an empty slice.
---@param a string|any "[]byte"
---@param b string|any "[]byte"
---@return boolean|any r1 "bool"
function bytes.Equal(a, b) end


-- EqualFold reports whether s and t, interpreted as UTF-8 strings,
-- are equal under simple Unicode case-folding, which is a more general
-- form of case-insensitivity.

---EqualFold
---func([]byte, []byte) bool
-- EqualFold reports whether s and t, interpreted as UTF-8 strings,
-- are equal under simple Unicode case-folding, which is a more general
-- form of case-insensitivity.
---@param s string|any "[]byte"
---@param t string|any "[]byte"
---@return boolean|any r1 "bool"
function bytes.EqualFold(s, t) end


-- Fields interprets s as a sequence of UTF-8-encoded code points.
-- It splits the slice s around each instance of one or more consecutive white space
-- characters, as defined by [unicode.IsSpace], returning a slice of subslices of s or an
-- empty slice if s contains only white space.

---Fields
---func([]byte) [][]byte
-- Fields interprets s as a sequence of UTF-8-encoded code points.
-- It splits the slice s around each instance of one or more consecutive white space
-- characters, as defined by [unicode.IsSpace], returning a slice of subslices of s or an
-- empty slice if s contains only white space.
---@param s string|any "[]byte"
---@return []byte[]|any r1 "[][]byte"
function bytes.Fields(s) end


-- FieldsFunc interprets s as a sequence of UTF-8-encoded code points.
-- It splits the slice s at each run of code points c satisfying f(c) and
-- returns a slice of subslices of s. If all code points in s satisfy f(c), or
-- len(s) == 0, an empty slice is returned.
-- 
-- FieldsFunc makes no guarantees about the order in which it calls f(c)
-- and assumes that f always returns the same value for a given c.

---FieldsFunc
---func([]byte, func(rune) bool) [][]byte
-- FieldsFunc interprets s as a sequence of UTF-8-encoded code points.
-- It splits the slice s at each run of code points c satisfying f(c) and
-- returns a slice of subslices of s. If all code points in s satisfy f(c), or
-- len(s) == 0, an empty slice is returned.
-- 
-- FieldsFunc makes no guarantees about the order in which it calls f(c)
-- and assumes that f always returns the same value for a given c.
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return []byte[]|any r1 "[][]byte"
function bytes.FieldsFunc(s, f) end


-- FieldsFuncSeq returns an iterator over subslices of s split around runs of
-- Unicode code points satisfying f(c).
-- The iterator yields the same subslices that would be returned by [FieldsFunc](s),
-- but without constructing a new slice containing the subslices.

---FieldsFuncSeq
---func([]byte, func(rune) bool) iter.Seq
-- FieldsFuncSeq returns an iterator over subslices of s split around runs of
-- Unicode code points satisfying f(c).
-- The iterator yields the same subslices that would be returned by [FieldsFunc](s),
-- but without constructing a new slice containing the subslices.
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return iter.Seq[[]byte]|any r1 "iter.Seq"
function bytes.FieldsFuncSeq(s, f) end


-- FieldsSeq returns an iterator over subslices of s split around runs of
-- whitespace characters, as defined by [unicode.IsSpace].
-- The iterator yields the same subslices that would be returned by [Fields](s),
-- but without constructing a new slice containing the subslices.

---FieldsSeq
---func([]byte) iter.Seq
-- FieldsSeq returns an iterator over subslices of s split around runs of
-- whitespace characters, as defined by [unicode.IsSpace].
-- The iterator yields the same subslices that would be returned by [Fields](s),
-- but without constructing a new slice containing the subslices.
---@param s string|any "[]byte"
---@return iter.Seq[[]byte]|any r1 "iter.Seq"
function bytes.FieldsSeq(s) end


-- HasPrefix reports whether the byte slice s begins with prefix.

---HasPrefix
---func([]byte, []byte) bool
-- HasPrefix reports whether the byte slice s begins with prefix.
---@param s string|any "[]byte"
---@param prefix string|any "[]byte"
---@return boolean|any r1 "bool"
function bytes.HasPrefix(s, prefix) end


-- HasSuffix reports whether the byte slice s ends with suffix.

---HasSuffix
---func([]byte, []byte) bool
-- HasSuffix reports whether the byte slice s ends with suffix.
---@param s string|any "[]byte"
---@param suffix string|any "[]byte"
---@return boolean|any r1 "bool"
function bytes.HasSuffix(s, suffix) end


-- Index returns the index of the first instance of sep in s, or -1 if sep is not present in s.

---Index
---func([]byte, []byte) int
-- Index returns the index of the first instance of sep in s, or -1 if sep is not present in s.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return number|any r1 "int"
function bytes.Index(s, sep) end


-- IndexAny interprets s as a sequence of UTF-8-encoded Unicode code points.
-- It returns the byte index of the first occurrence in s of any of the Unicode
-- code points in chars. It returns -1 if chars is empty or if there is no code
-- point in common.

---IndexAny
---func([]byte, string) int
-- IndexAny interprets s as a sequence of UTF-8-encoded Unicode code points.
-- It returns the byte index of the first occurrence in s of any of the Unicode
-- code points in chars. It returns -1 if chars is empty or if there is no code
-- point in common.
---@param s string|any "[]byte"
---@param chars string|any "string"
---@return number|any r1 "int"
function bytes.IndexAny(s, chars) end


-- IndexByte returns the index of the first instance of c in b, or -1 if c is not present in b.

---IndexByte
---func([]byte, byte) int
-- IndexByte returns the index of the first instance of c in b, or -1 if c is not present in b.
---@param b string|any "[]byte"
---@param c number|any "byte"
---@return number|any r1 "int"
function bytes.IndexByte(b, c) end


-- IndexFunc interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index in s of the first Unicode
-- code point satisfying f(c), or -1 if none do.

---IndexFunc
---func([]byte, func(rune) bool) int
-- IndexFunc interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index in s of the first Unicode
-- code point satisfying f(c), or -1 if none do.
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return number|any r1 "int"
function bytes.IndexFunc(s, f) end


-- IndexRune interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index of the first occurrence in s of the given rune.
-- It returns -1 if rune is not present in s.
-- If r is [utf8.RuneError], it returns the first instance of any
-- invalid UTF-8 byte sequence.

---IndexRune
---func([]byte, rune) int
-- IndexRune interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index of the first occurrence in s of the given rune.
-- It returns -1 if rune is not present in s.
-- If r is [utf8.RuneError], it returns the first instance of any
-- invalid UTF-8 byte sequence.
---@param s string|any "[]byte"
---@param r number|any "rune"
---@return number|any r1 "int"
function bytes.IndexRune(s, r) end


-- Join concatenates the elements of s to create a new byte slice. The separator
-- sep is placed between elements in the resulting slice.

---Join
---func([][]byte, []byte) []byte
-- Join concatenates the elements of s to create a new byte slice. The separator
-- sep is placed between elements in the resulting slice.
---@param s []byte[]|any "[][]byte"
---@param sep string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.Join(s, sep) end


-- LastIndex returns the index of the last instance of sep in s, or -1 if sep is not present in s.

---LastIndex
---func([]byte, []byte) int
-- LastIndex returns the index of the last instance of sep in s, or -1 if sep is not present in s.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return number|any r1 "int"
function bytes.LastIndex(s, sep) end


-- LastIndexAny interprets s as a sequence of UTF-8-encoded Unicode code
-- points. It returns the byte index of the last occurrence in s of any of
-- the Unicode code points in chars. It returns -1 if chars is empty or if
-- there is no code point in common.

---LastIndexAny
---func([]byte, string) int
-- LastIndexAny interprets s as a sequence of UTF-8-encoded Unicode code
-- points. It returns the byte index of the last occurrence in s of any of
-- the Unicode code points in chars. It returns -1 if chars is empty or if
-- there is no code point in common.
---@param s string|any "[]byte"
---@param chars string|any "string"
---@return number|any r1 "int"
function bytes.LastIndexAny(s, chars) end


-- LastIndexByte returns the index of the last instance of c in s, or -1 if c is not present in s.

---LastIndexByte
---func([]byte, byte) int
-- LastIndexByte returns the index of the last instance of c in s, or -1 if c is not present in s.
---@param s string|any "[]byte"
---@param c number|any "byte"
---@return number|any r1 "int"
function bytes.LastIndexByte(s, c) end


-- LastIndexFunc interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index in s of the last Unicode
-- code point satisfying f(c), or -1 if none do.

---LastIndexFunc
---func([]byte, func(rune) bool) int
-- LastIndexFunc interprets s as a sequence of UTF-8-encoded code points.
-- It returns the byte index in s of the last Unicode
-- code point satisfying f(c), or -1 if none do.
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return number|any r1 "int"
function bytes.LastIndexFunc(s, f) end


-- Lines returns an iterator over the newline-terminated lines in the byte slice s.
-- The lines yielded by the iterator include their terminating newlines.
-- If s is empty, the iterator yields no lines at all.
-- If s does not end in a newline, the final yielded line will not end in a newline.
-- It returns a single-use iterator.

---Lines
---func([]byte) iter.Seq
-- Lines returns an iterator over the newline-terminated lines in the byte slice s.
-- The lines yielded by the iterator include their terminating newlines.
-- If s is empty, the iterator yields no lines at all.
-- If s does not end in a newline, the final yielded line will not end in a newline.
-- It returns a single-use iterator.
---@param s string|any "[]byte"
---@return iter.Seq[[]byte]|any r1 "iter.Seq"
function bytes.Lines(s) end


-- Map returns a copy of the byte slice s with all its characters modified
-- according to the mapping function. If mapping returns a negative value, the character is
-- dropped from the byte slice with no replacement. The characters in s and the
-- output are interpreted as UTF-8-encoded code points.

---Map
---func(func(rune) rune, []byte) []byte
-- Map returns a copy of the byte slice s with all its characters modified
-- according to the mapping function. If mapping returns a negative value, the character is
-- dropped from the byte slice with no replacement. The characters in s and the
-- output are interpreted as UTF-8-encoded code points.
---@param mapping function|any "func(rune) rune"
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.Map(mapping, s) end


-- NewBuffer creates and initializes a new [Buffer] using buf as its
-- initial contents. The new [Buffer] takes ownership of buf, and the
-- caller should not use buf after this call. NewBuffer is intended to
-- prepare a [Buffer] to read existing data. It can also be used to set
-- the initial size of the internal buffer for writing. To do that,
-- buf should have the desired capacity but a length of zero.
-- 
-- In most cases, new([Buffer]) (or just declaring a [Buffer] variable) is
-- sufficient to initialize a [Buffer].

---NewBuffer
---func([]byte) *bytes.Buffer
-- NewBuffer creates and initializes a new [Buffer] using buf as its
-- initial contents. The new [Buffer] takes ownership of buf, and the
-- caller should not use buf after this call. NewBuffer is intended to
-- prepare a [Buffer] to read existing data. It can also be used to set
-- the initial size of the internal buffer for writing. To do that,
-- buf should have the desired capacity but a length of zero.
-- 
-- In most cases, new([Buffer]) (or just declaring a [Buffer] variable) is
-- sufficient to initialize a [Buffer].
---@param buf string|any "[]byte"
---@return bytes.Buffer|any r1 "*bytes.Buffer"
function bytes.NewBuffer(buf) end


-- NewBufferString creates and initializes a new [Buffer] using string s as its
-- initial contents. It is intended to prepare a buffer to read an existing
-- string.
-- 
-- In most cases, new([Buffer]) (or just declaring a [Buffer] variable) is
-- sufficient to initialize a [Buffer].

---NewBufferString
---func(string) *bytes.Buffer
-- NewBufferString creates and initializes a new [Buffer] using string s as its
-- initial contents. It is intended to prepare a buffer to read an existing
-- string.
-- 
-- In most cases, new([Buffer]) (or just declaring a [Buffer] variable) is
-- sufficient to initialize a [Buffer].
---@param s string|any "string"
---@return bytes.Buffer|any r1 "*bytes.Buffer"
function bytes.NewBufferString(s) end


-- NewReader returns a new [Reader] reading from b.

---NewReader
---func([]byte) *bytes.Reader
-- NewReader returns a new [Reader] reading from b.
---@param b string|any "[]byte"
---@return bytes.Reader|any r1 "*bytes.Reader"
function bytes.NewReader(b) end


-- Repeat returns a new byte slice consisting of count copies of b.
-- 
-- It panics if count is negative or if the result of (len(b) * count)
-- overflows.

---Repeat
---func([]byte, int) []byte
-- Repeat returns a new byte slice consisting of count copies of b.
-- 
-- It panics if count is negative or if the result of (len(b) * count)
-- overflows.
---@param b string|any "[]byte"
---@param count number|any "int"
---@return string|any r1 "[]byte"
function bytes.Repeat(b, count) end


-- Replace returns a copy of the slice s with the first n
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the slice
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune slice.
-- If n < 0, there is no limit on the number of replacements.

---Replace
---func([]byte, []byte, []byte, int) []byte
-- Replace returns a copy of the slice s with the first n
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the slice
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune slice.
-- If n < 0, there is no limit on the number of replacements.
---@param s string|any "[]byte"
---@param old string|any "[]byte"
---@param new string|any "[]byte"
---@param n number|any "int"
---@return string|any r1 "[]byte"
function bytes.Replace(s, old, new, n) end


-- ReplaceAll returns a copy of the slice s with all
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the slice
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune slice.

---ReplaceAll
---func([]byte, []byte, []byte) []byte
-- ReplaceAll returns a copy of the slice s with all
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the slice
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune slice.
---@param s string|any "[]byte"
---@param old string|any "[]byte"
---@param new string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ReplaceAll(s, old, new) end


-- Runes interprets s as a sequence of UTF-8-encoded code points.
-- It returns a slice of runes (Unicode code points) equivalent to s.

---Runes
---func([]byte) []rune
-- Runes interprets s as a sequence of UTF-8-encoded code points.
-- It returns a slice of runes (Unicode code points) equivalent to s.
---@param s string|any "[]byte"
---@return rune[]|any r1 "[]rune"
function bytes.Runes(s) end


-- Split slices s into all subslices separated by sep and returns a slice of
-- the subslices between those separators.
-- If sep is empty, Split splits after each UTF-8 sequence.
-- It is equivalent to SplitN with a count of -1.
-- 
-- To split around the first instance of a separator, see [Cut].

---Split
---func([]byte, []byte) [][]byte
-- Split slices s into all subslices separated by sep and returns a slice of
-- the subslices between those separators.
-- If sep is empty, Split splits after each UTF-8 sequence.
-- It is equivalent to SplitN with a count of -1.
-- 
-- To split around the first instance of a separator, see [Cut].
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return []byte[]|any r1 "[][]byte"
function bytes.Split(s, sep) end


-- SplitAfter slices s into all subslices after each instance of sep and
-- returns a slice of those subslices.
-- If sep is empty, SplitAfter splits after each UTF-8 sequence.
-- It is equivalent to SplitAfterN with a count of -1.

---SplitAfter
---func([]byte, []byte) [][]byte
-- SplitAfter slices s into all subslices after each instance of sep and
-- returns a slice of those subslices.
-- If sep is empty, SplitAfter splits after each UTF-8 sequence.
-- It is equivalent to SplitAfterN with a count of -1.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return []byte[]|any r1 "[][]byte"
function bytes.SplitAfter(s, sep) end


-- SplitAfterN slices s into subslices after each instance of sep and
-- returns a slice of those subslices.
-- If sep is empty, SplitAfterN splits after each UTF-8 sequence.
-- The count determines the number of subslices to return:
--   - n > 0: at most n subslices; the last subslice will be the unsplit remainder;
--   - n == 0: the result is nil (zero subslices);
--   - n < 0: all subslices.

---SplitAfterN
---func([]byte, []byte, int) [][]byte
-- SplitAfterN slices s into subslices after each instance of sep and
-- returns a slice of those subslices.
-- If sep is empty, SplitAfterN splits after each UTF-8 sequence.
-- The count determines the number of subslices to return:
--   - n > 0: at most n subslices; the last subslice will be the unsplit remainder;
--   - n == 0: the result is nil (zero subslices);
--   - n < 0: all subslices.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@param n number|any "int"
---@return []byte[]|any r1 "[][]byte"
function bytes.SplitAfterN(s, sep, n) end


-- SplitAfterSeq returns an iterator over subslices of s split after each instance of sep.
-- The iterator yields the same subslices that would be returned by [SplitAfter](s, sep),
-- but without constructing a new slice containing the subslices.
-- It returns a single-use iterator.

---SplitAfterSeq
---func([]byte, []byte) iter.Seq
-- SplitAfterSeq returns an iterator over subslices of s split after each instance of sep.
-- The iterator yields the same subslices that would be returned by [SplitAfter](s, sep),
-- but without constructing a new slice containing the subslices.
-- It returns a single-use iterator.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return iter.Seq[[]byte]|any r1 "iter.Seq"
function bytes.SplitAfterSeq(s, sep) end


-- SplitN slices s into subslices separated by sep and returns a slice of
-- the subslices between those separators.
-- If sep is empty, SplitN splits after each UTF-8 sequence.
-- The count determines the number of subslices to return:
--   - n > 0: at most n subslices; the last subslice will be the unsplit remainder;
--   - n == 0: the result is nil (zero subslices);
--   - n < 0: all subslices.
-- 
-- To split around the first instance of a separator, see [Cut].

---SplitN
---func([]byte, []byte, int) [][]byte
-- SplitN slices s into subslices separated by sep and returns a slice of
-- the subslices between those separators.
-- If sep is empty, SplitN splits after each UTF-8 sequence.
-- The count determines the number of subslices to return:
--   - n > 0: at most n subslices; the last subslice will be the unsplit remainder;
--   - n == 0: the result is nil (zero subslices);
--   - n < 0: all subslices.
-- 
-- To split around the first instance of a separator, see [Cut].
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@param n number|any "int"
---@return []byte[]|any r1 "[][]byte"
function bytes.SplitN(s, sep, n) end


-- SplitSeq returns an iterator over all subslices of s separated by sep.
-- The iterator yields the same subslices that would be returned by [Split](s, sep),
-- but without constructing a new slice containing the subslices.
-- It returns a single-use iterator.

---SplitSeq
---func([]byte, []byte) iter.Seq
-- SplitSeq returns an iterator over all subslices of s separated by sep.
-- The iterator yields the same subslices that would be returned by [Split](s, sep),
-- but without constructing a new slice containing the subslices.
-- It returns a single-use iterator.
---@param s string|any "[]byte"
---@param sep string|any "[]byte"
---@return iter.Seq[[]byte]|any r1 "iter.Seq"
function bytes.SplitSeq(s, sep) end


-- Title treats s as UTF-8-encoded bytes and returns a copy with all Unicode letters that begin
-- words mapped to their title case.
-- 
-- Deprecated: The rule Title uses for word boundaries does not handle Unicode
-- punctuation properly. Use golang.org/x/text/cases instead.

---Title
---func([]byte) []byte
-- Title treats s as UTF-8-encoded bytes and returns a copy with all Unicode letters that begin
-- words mapped to their title case.
-- 
-- Deprecated: The rule Title uses for word boundaries does not handle Unicode
-- punctuation properly. Use golang.org/x/text/cases instead.
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.Title(s) end


-- ToLower returns a copy of the byte slice s with all Unicode letters mapped to
-- their lower case.

---ToLower
---func([]byte) []byte
-- ToLower returns a copy of the byte slice s with all Unicode letters mapped to
-- their lower case.
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToLower(s) end


-- ToLowerSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- lower case, giving priority to the special casing rules.

---ToLowerSpecial
---func(unicode.SpecialCase, []byte) []byte
-- ToLowerSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- lower case, giving priority to the special casing rules.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToLowerSpecial(c, s) end


-- ToTitle treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their title case.

---ToTitle
---func([]byte) []byte
-- ToTitle treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their title case.
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToTitle(s) end


-- ToTitleSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- title case, giving priority to the special casing rules.

---ToTitleSpecial
---func(unicode.SpecialCase, []byte) []byte
-- ToTitleSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- title case, giving priority to the special casing rules.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToTitleSpecial(c, s) end


-- ToUpper returns a copy of the byte slice s with all Unicode letters mapped to
-- their upper case.

---ToUpper
---func([]byte) []byte
-- ToUpper returns a copy of the byte slice s with all Unicode letters mapped to
-- their upper case.
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToUpper(s) end


-- ToUpperSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- upper case, giving priority to the special casing rules.

---ToUpperSpecial
---func(unicode.SpecialCase, []byte) []byte
-- ToUpperSpecial treats s as UTF-8-encoded bytes and returns a copy with all the Unicode letters mapped to their
-- upper case, giving priority to the special casing rules.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToUpperSpecial(c, s) end


-- ToValidUTF8 treats s as UTF-8-encoded bytes and returns a copy with each run of bytes
-- representing invalid UTF-8 replaced with the bytes in replacement, which may be empty.

---ToValidUTF8
---func([]byte, []byte) []byte
-- ToValidUTF8 treats s as UTF-8-encoded bytes and returns a copy with each run of bytes
-- representing invalid UTF-8 replaced with the bytes in replacement, which may be empty.
---@param s string|any "[]byte"
---@param replacement string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.ToValidUTF8(s, replacement) end


-- Trim returns a subslice of s by slicing off all leading and
-- trailing UTF-8-encoded code points contained in cutset.

---Trim
---func([]byte, string) []byte
-- Trim returns a subslice of s by slicing off all leading and
-- trailing UTF-8-encoded code points contained in cutset.
---@param s string|any "[]byte"
---@param cutset string|any "string"
---@return string|any r1 "[]byte"
function bytes.Trim(s, cutset) end


-- TrimFunc returns a subslice of s by slicing off all leading and trailing
-- UTF-8-encoded code points c that satisfy f(c).

---TrimFunc
---func([]byte, func(rune) bool) []byte
-- TrimFunc returns a subslice of s by slicing off all leading and trailing
-- UTF-8-encoded code points c that satisfy f(c).
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return string|any r1 "[]byte"
function bytes.TrimFunc(s, f) end


-- TrimLeft returns a subslice of s by slicing off all leading
-- UTF-8-encoded code points contained in cutset.

---TrimLeft
---func([]byte, string) []byte
-- TrimLeft returns a subslice of s by slicing off all leading
-- UTF-8-encoded code points contained in cutset.
---@param s string|any "[]byte"
---@param cutset string|any "string"
---@return string|any r1 "[]byte"
function bytes.TrimLeft(s, cutset) end


-- TrimLeftFunc treats s as UTF-8-encoded bytes and returns a subslice of s by slicing off
-- all leading UTF-8-encoded code points c that satisfy f(c).

---TrimLeftFunc
---func([]byte, func(rune) bool) []byte
-- TrimLeftFunc treats s as UTF-8-encoded bytes and returns a subslice of s by slicing off
-- all leading UTF-8-encoded code points c that satisfy f(c).
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return string|any r1 "[]byte"
function bytes.TrimLeftFunc(s, f) end


-- TrimPrefix returns s without the provided leading prefix string.
-- If s doesn't start with prefix, s is returned unchanged.

---TrimPrefix
---func([]byte, []byte) []byte
-- TrimPrefix returns s without the provided leading prefix string.
-- If s doesn't start with prefix, s is returned unchanged.
---@param s string|any "[]byte"
---@param prefix string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.TrimPrefix(s, prefix) end


-- TrimRight returns a subslice of s by slicing off all trailing
-- UTF-8-encoded code points that are contained in cutset.

---TrimRight
---func([]byte, string) []byte
-- TrimRight returns a subslice of s by slicing off all trailing
-- UTF-8-encoded code points that are contained in cutset.
---@param s string|any "[]byte"
---@param cutset string|any "string"
---@return string|any r1 "[]byte"
function bytes.TrimRight(s, cutset) end


-- TrimRightFunc returns a subslice of s by slicing off all trailing
-- UTF-8-encoded code points c that satisfy f(c).

---TrimRightFunc
---func([]byte, func(rune) bool) []byte
-- TrimRightFunc returns a subslice of s by slicing off all trailing
-- UTF-8-encoded code points c that satisfy f(c).
---@param s string|any "[]byte"
---@param f function|any "func(rune) bool"
---@return string|any r1 "[]byte"
function bytes.TrimRightFunc(s, f) end


-- TrimSpace returns a subslice of s by slicing off all leading and
-- trailing white space, as defined by Unicode.

---TrimSpace
---func([]byte) []byte
-- TrimSpace returns a subslice of s by slicing off all leading and
-- trailing white space, as defined by Unicode.
---@param s string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.TrimSpace(s) end


-- TrimSuffix returns s without the provided trailing suffix string.
-- If s doesn't end with suffix, s is returned unchanged.

---TrimSuffix
---func([]byte, []byte) []byte
-- TrimSuffix returns s without the provided trailing suffix string.
-- If s doesn't end with suffix, s is returned unchanged.
---@param s string|any "[]byte"
---@param suffix string|any "[]byte"
---@return string|any r1 "[]byte"
function bytes.TrimSuffix(s, suffix) end


---ErrTooLarge
---error
-- ErrTooLarge is passed to panic if memory cannot be allocated to store data in a buffer.
---@type string|nil|any
bytes.ErrTooLarge = nil

---MinRead
---untyped int
-- MinRead is the minimum slice size passed to a [Buffer.Read] call by
-- [Buffer.ReadFrom]. As long as the [Buffer] has at least MinRead bytes beyond
-- what is required to hold the contents of r, [Buffer.ReadFrom] will not grow the
-- underlying buffer.
---@type number|any
bytes.MinRead = nil


return bytes