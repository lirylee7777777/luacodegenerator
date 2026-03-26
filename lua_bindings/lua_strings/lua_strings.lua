---@meta

error("DO NOT REQUIRE THIS FILE")


---@class strings
strings = {}

-- A Builder is used to efficiently build a string using [Builder.Write] methods.
-- It minimizes memory copying. The zero value is ready to use.
-- Do not copy a non-zero Builder.
---@class strings.Builder
local Builder = {}
strings.Builder = Builder

---check Type "*strings.Builder"
---@param value? any
---@return boolean
function Builder.Check(value) end

---create Go "strings.Builder"
---@param value? any
---@return strings.Builder|any "*strings.Builder"
function Builder.New(value) end

---create Go "strings.Builder"
---@param value? table|any
---@return strings.Builder|any "*strings.Builder"
function Builder.NewFromTable(value) end

---create Go "strings.Builder"
---@param value? string|any
---@return strings.Builder|any "*strings.Builder"
function Builder.NewFromJson(value) end

---create Go "strings.Builder"
---@param value? userdata|any
---@return strings.Builder|any "*strings.Builder"
function Builder.NewFromUserData(value) end


---Cap
---func() int
-- Cap returns the capacity of the builder's underlying byte slice. It is the
-- total space allocated for the string being built and includes any bytes
-- already written.
---@return number|any r1 "int"
function Builder:Cap() end


---Grow
---func(int)
-- Grow grows b's capacity, if necessary, to guarantee space for
-- another n bytes. After Grow(n), at least n bytes can be written to b
-- without another allocation. If n is negative, Grow panics.
---@param n number|any "int"
function Builder:Grow(n) end


---Len
---func() int
-- Len returns the number of accumulated bytes; b.Len() == len(b.String()).
---@return number|any r1 "int"
function Builder:Len() end


---Reset
---func()
-- Reset resets the [Builder] to be empty.
function Builder:Reset() end


---String
---func() string
-- String returns the accumulated string.
---@return string|any r1 "string"
function Builder:String() end


---Write
---func([]byte) (int, error)
-- Write appends the contents of p to b's buffer.
-- Write always returns len(p), nil.
---@param p string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function Builder:Write(p) end


---WriteByte
---func(byte) error
-- WriteByte appends the byte c to b's buffer.
-- The returned error is always nil.
---@param c number|any "byte"
---@return string|nil|any r1 "error"
function Builder:WriteByte(c) end


---WriteRune
---func(rune) (int, error)
-- WriteRune appends the UTF-8 encoding of Unicode code point r to b's buffer.
-- It returns the length of r and a nil error.
---@param r number|any "rune"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function Builder:WriteRune(r) end


---WriteString
---func(string) (int, error)
-- WriteString appends the contents of s to b's buffer.
-- It returns the length of s and a nil error.
---@param s string|any "string"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function Builder:WriteString(s) end

-- A Reader implements the [io.Reader], [io.ReaderAt], [io.ByteReader], [io.ByteScanner],
-- [io.RuneReader], [io.RuneScanner], [io.Seeker], and [io.WriterTo] interfaces by reading
-- from a string.
-- The zero value for Reader operates like a Reader of an empty string.
---@class strings.Reader
local Reader = {}
strings.Reader = Reader

---check Type "*strings.Reader"
---@param value? any
---@return boolean
function Reader.Check(value) end

---create Go "strings.Reader"
---@param value? any
---@return strings.Reader|any "*strings.Reader"
function Reader.New(value) end

---create Go "strings.Reader"
---@param value? table|any
---@return strings.Reader|any "*strings.Reader"
function Reader.NewFromTable(value) end

---create Go "strings.Reader"
---@param value? string|any
---@return strings.Reader|any "*strings.Reader"
function Reader.NewFromJson(value) end

---create Go "strings.Reader"
---@param value? userdata|any
---@return strings.Reader|any "*strings.Reader"
function Reader.NewFromUserData(value) end


---Len
---func() int
-- Len returns the number of bytes of the unread portion of the
-- string.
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
---func(string)
-- Reset resets the [Reader] to be reading from s.
---@param s string|any "string"
function Reader:Reset(s) end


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
-- Size returns the original length of the underlying string.
-- Size is the number of bytes available for reading via [Reader.ReadAt].
-- The returned value is always the same and is not affected by calls
-- to any other method.
---@return number|any r1 "int64"
function Reader:Size() end


---UnreadByte
---func() error
-- UnreadByte implements the [io.ByteScanner] interface.
---@return string|nil|any r1 "error"
function Reader:UnreadByte() end


---UnreadRune
---func() error
-- UnreadRune implements the [io.RuneScanner] interface.
---@return string|nil|any r1 "error"
function Reader:UnreadRune() end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo implements the [io.WriterTo] interface.
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function Reader:WriteTo(w) end

-- Replacer replaces a list of strings with replacements.
-- It is safe for concurrent use by multiple goroutines.
---@class strings.Replacer
local Replacer = {}
strings.Replacer = Replacer

---check Type "*strings.Replacer"
---@param value? any
---@return boolean
function Replacer.Check(value) end

---create Go "strings.Replacer"
---@param value? any
---@return strings.Replacer|any "*strings.Replacer"
function Replacer.New(value) end

---create Go "strings.Replacer"
---@param value? table|any
---@return strings.Replacer|any "*strings.Replacer"
function Replacer.NewFromTable(value) end

---create Go "strings.Replacer"
---@param value? string|any
---@return strings.Replacer|any "*strings.Replacer"
function Replacer.NewFromJson(value) end

---create Go "strings.Replacer"
---@param value? userdata|any
---@return strings.Replacer|any "*strings.Replacer"
function Replacer.NewFromUserData(value) end


---Replace
---func(string) string
-- Replace returns a copy of s with all replacements performed.
---@param s string|any "string"
---@return string|any r1 "string"
function Replacer:Replace(s) end


---WriteString
---func(io.Writer, string) (int, error)
-- WriteString writes s to w with all replacements performed.
---@param w io.Writer|any "io.Writer"
---@param s string|any "string"
---@return number|any n "int"
---@return string|nil|any err "error"
function Replacer:WriteString(w, s) end


-- Clone returns a fresh copy of s.
-- It guarantees to make a copy of s into a new allocation,
-- which can be important when retaining only a small substring
-- of a much larger string. Using Clone can help such programs
-- use less memory. Of course, since using Clone makes a copy,
-- overuse of Clone can make programs use more memory.
-- Clone should typically be used only rarely, and only when
-- profiling indicates that it is needed.
-- For strings of length zero the string "" will be returned
-- and no allocation is made.

---Clone
---func(string) string
-- Clone returns a fresh copy of s.
-- It guarantees to make a copy of s into a new allocation,
-- which can be important when retaining only a small substring
-- of a much larger string. Using Clone can help such programs
-- use less memory. Of course, since using Clone makes a copy,
-- overuse of Clone can make programs use more memory.
-- Clone should typically be used only rarely, and only when
-- profiling indicates that it is needed.
-- For strings of length zero the string "" will be returned
-- and no allocation is made.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.Clone(s) end


-- Compare returns an integer comparing two strings lexicographically.
-- The result will be 0 if a == b, -1 if a < b, and +1 if a > b.
-- 
-- Use Compare when you need to perform a three-way comparison (with
-- [slices.SortFunc], for example). It is usually clearer and always faster
-- to use the built-in string comparison operators ==, <, >, and so on.

---Compare
---func(string, string) int
-- Compare returns an integer comparing two strings lexicographically.
-- The result will be 0 if a == b, -1 if a < b, and +1 if a > b.
-- 
-- Use Compare when you need to perform a three-way comparison (with
-- [slices.SortFunc], for example). It is usually clearer and always faster
-- to use the built-in string comparison operators ==, <, >, and so on.
---@param a string|any "string"
---@param b string|any "string"
---@return number|any r1 "int"
function strings.Compare(a, b) end


-- Contains reports whether substr is within s.

---Contains
---func(string, string) bool
-- Contains reports whether substr is within s.
---@param s string|any "string"
---@param substr string|any "string"
---@return boolean|any r1 "bool"
function strings.Contains(s, substr) end


-- ContainsAny reports whether any Unicode code points in chars are within s.

---ContainsAny
---func(string, string) bool
-- ContainsAny reports whether any Unicode code points in chars are within s.
---@param s string|any "string"
---@param chars string|any "string"
---@return boolean|any r1 "bool"
function strings.ContainsAny(s, chars) end


-- ContainsFunc reports whether any Unicode code points r within s satisfy f(r).

---ContainsFunc
---func(string, func(rune) bool) bool
-- ContainsFunc reports whether any Unicode code points r within s satisfy f(r).
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return boolean|any r1 "bool"
function strings.ContainsFunc(s, f) end


-- ContainsRune reports whether the Unicode code point r is within s.

---ContainsRune
---func(string, rune) bool
-- ContainsRune reports whether the Unicode code point r is within s.
---@param s string|any "string"
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function strings.ContainsRune(s, r) end


-- Count counts the number of non-overlapping instances of substr in s.
-- If substr is an empty string, Count returns 1 + the number of Unicode code points in s.

---Count
---func(string, string) int
-- Count counts the number of non-overlapping instances of substr in s.
-- If substr is an empty string, Count returns 1 + the number of Unicode code points in s.
---@param s string|any "string"
---@param substr string|any "string"
---@return number|any r1 "int"
function strings.Count(s, substr) end


-- Cut slices s around the first instance of sep,
-- returning the text before and after sep.
-- The found result reports whether sep appears in s.
-- If sep does not appear in s, cut returns s, "", false.

---Cut
---func(string, string) (string, string, bool)
-- Cut slices s around the first instance of sep,
-- returning the text before and after sep.
-- The found result reports whether sep appears in s.
-- If sep does not appear in s, cut returns s, "", false.
---@param s string|any "string"
---@param sep string|any "string"
---@return string|any before "string"
---@return string|any after "string"
---@return boolean|any found "bool"
function strings.Cut(s, sep) end


-- CutPrefix returns s without the provided leading prefix string
-- and reports whether it found the prefix.
-- If s doesn't start with prefix, CutPrefix returns s, false.
-- If prefix is the empty string, CutPrefix returns s, true.

---CutPrefix
---func(string, string) (string, bool)
-- CutPrefix returns s without the provided leading prefix string
-- and reports whether it found the prefix.
-- If s doesn't start with prefix, CutPrefix returns s, false.
-- If prefix is the empty string, CutPrefix returns s, true.
---@param s string|any "string"
---@param prefix string|any "string"
---@return string|any after "string"
---@return boolean|any found "bool"
function strings.CutPrefix(s, prefix) end


-- CutSuffix returns s without the provided ending suffix string
-- and reports whether it found the suffix.
-- If s doesn't end with suffix, CutSuffix returns s, false.
-- If suffix is the empty string, CutSuffix returns s, true.

---CutSuffix
---func(string, string) (string, bool)
-- CutSuffix returns s without the provided ending suffix string
-- and reports whether it found the suffix.
-- If s doesn't end with suffix, CutSuffix returns s, false.
-- If suffix is the empty string, CutSuffix returns s, true.
---@param s string|any "string"
---@param suffix string|any "string"
---@return string|any before "string"
---@return boolean|any found "bool"
function strings.CutSuffix(s, suffix) end


-- EqualFold reports whether s and t, interpreted as UTF-8 strings,
-- are equal under simple Unicode case-folding, which is a more general
-- form of case-insensitivity.

---EqualFold
---func(string, string) bool
-- EqualFold reports whether s and t, interpreted as UTF-8 strings,
-- are equal under simple Unicode case-folding, which is a more general
-- form of case-insensitivity.
---@param s string|any "string"
---@param t string|any "string"
---@return boolean|any r1 "bool"
function strings.EqualFold(s, t) end


-- Fields splits the string s around each instance of one or more consecutive white space
-- characters, as defined by [unicode.IsSpace], returning a slice of substrings of s or an
-- empty slice if s contains only white space.

---Fields
---func(string) []string
-- Fields splits the string s around each instance of one or more consecutive white space
-- characters, as defined by [unicode.IsSpace], returning a slice of substrings of s or an
-- empty slice if s contains only white space.
---@param s string|any "string"
---@return string[]|any r1 "[]string"
function strings.Fields(s) end


-- FieldsFunc splits the string s at each run of Unicode code points c satisfying f(c)
-- and returns an array of slices of s. If all code points in s satisfy f(c) or the
-- string is empty, an empty slice is returned.
-- 
-- FieldsFunc makes no guarantees about the order in which it calls f(c)
-- and assumes that f always returns the same value for a given c.

---FieldsFunc
---func(string, func(rune) bool) []string
-- FieldsFunc splits the string s at each run of Unicode code points c satisfying f(c)
-- and returns an array of slices of s. If all code points in s satisfy f(c) or the
-- string is empty, an empty slice is returned.
-- 
-- FieldsFunc makes no guarantees about the order in which it calls f(c)
-- and assumes that f always returns the same value for a given c.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return string[]|any r1 "[]string"
function strings.FieldsFunc(s, f) end


-- FieldsFuncSeq returns an iterator over substrings of s split around runs of
-- Unicode code points satisfying f(c).
-- The iterator yields the same strings that would be returned by [FieldsFunc](s),
-- but without constructing the slice.

---FieldsFuncSeq
---func(string, func(rune) bool) iter.Seq
-- FieldsFuncSeq returns an iterator over substrings of s split around runs of
-- Unicode code points satisfying f(c).
-- The iterator yields the same strings that would be returned by [FieldsFunc](s),
-- but without constructing the slice.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return iter.Seq[string]|any r1 "iter.Seq"
function strings.FieldsFuncSeq(s, f) end


-- FieldsSeq returns an iterator over substrings of s split around runs of
-- whitespace characters, as defined by [unicode.IsSpace].
-- The iterator yields the same strings that would be returned by [Fields](s),
-- but without constructing the slice.

---FieldsSeq
---func(string) iter.Seq
-- FieldsSeq returns an iterator over substrings of s split around runs of
-- whitespace characters, as defined by [unicode.IsSpace].
-- The iterator yields the same strings that would be returned by [Fields](s),
-- but without constructing the slice.
---@param s string|any "string"
---@return iter.Seq[string]|any r1 "iter.Seq"
function strings.FieldsSeq(s) end


-- HasPrefix reports whether the string s begins with prefix.

---HasPrefix
---func(string, string) bool
-- HasPrefix reports whether the string s begins with prefix.
---@param s string|any "string"
---@param prefix string|any "string"
---@return boolean|any r1 "bool"
function strings.HasPrefix(s, prefix) end


-- HasSuffix reports whether the string s ends with suffix.

---HasSuffix
---func(string, string) bool
-- HasSuffix reports whether the string s ends with suffix.
---@param s string|any "string"
---@param suffix string|any "string"
---@return boolean|any r1 "bool"
function strings.HasSuffix(s, suffix) end


-- Index returns the index of the first instance of substr in s, or -1 if substr is not present in s.

---Index
---func(string, string) int
-- Index returns the index of the first instance of substr in s, or -1 if substr is not present in s.
---@param s string|any "string"
---@param substr string|any "string"
---@return number|any r1 "int"
function strings.Index(s, substr) end


-- IndexAny returns the index of the first instance of any Unicode code point
-- from chars in s, or -1 if no Unicode code point from chars is present in s.

---IndexAny
---func(string, string) int
-- IndexAny returns the index of the first instance of any Unicode code point
-- from chars in s, or -1 if no Unicode code point from chars is present in s.
---@param s string|any "string"
---@param chars string|any "string"
---@return number|any r1 "int"
function strings.IndexAny(s, chars) end


-- IndexByte returns the index of the first instance of c in s, or -1 if c is not present in s.

---IndexByte
---func(string, byte) int
-- IndexByte returns the index of the first instance of c in s, or -1 if c is not present in s.
---@param s string|any "string"
---@param c number|any "byte"
---@return number|any r1 "int"
function strings.IndexByte(s, c) end


-- IndexFunc returns the index into s of the first Unicode
-- code point satisfying f(c), or -1 if none do.

---IndexFunc
---func(string, func(rune) bool) int
-- IndexFunc returns the index into s of the first Unicode
-- code point satisfying f(c), or -1 if none do.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return number|any r1 "int"
function strings.IndexFunc(s, f) end


-- IndexRune returns the index of the first instance of the Unicode code point
-- r, or -1 if rune is not present in s.
-- If r is [utf8.RuneError], it returns the first instance of any
-- invalid UTF-8 byte sequence.

---IndexRune
---func(string, rune) int
-- IndexRune returns the index of the first instance of the Unicode code point
-- r, or -1 if rune is not present in s.
-- If r is [utf8.RuneError], it returns the first instance of any
-- invalid UTF-8 byte sequence.
---@param s string|any "string"
---@param r number|any "rune"
---@return number|any r1 "int"
function strings.IndexRune(s, r) end


-- Join concatenates the elements of its first argument to create a single string. The separator
-- string sep is placed between elements in the resulting string.

---Join
---func([]string, string) string
-- Join concatenates the elements of its first argument to create a single string. The separator
-- string sep is placed between elements in the resulting string.
---@param elems string[]|any "[]string"
---@param sep string|any "string"
---@return string|any r1 "string"
function strings.Join(elems, sep) end


-- LastIndex returns the index of the last instance of substr in s, or -1 if substr is not present in s.

---LastIndex
---func(string, string) int
-- LastIndex returns the index of the last instance of substr in s, or -1 if substr is not present in s.
---@param s string|any "string"
---@param substr string|any "string"
---@return number|any r1 "int"
function strings.LastIndex(s, substr) end


-- LastIndexAny returns the index of the last instance of any Unicode code
-- point from chars in s, or -1 if no Unicode code point from chars is
-- present in s.

---LastIndexAny
---func(string, string) int
-- LastIndexAny returns the index of the last instance of any Unicode code
-- point from chars in s, or -1 if no Unicode code point from chars is
-- present in s.
---@param s string|any "string"
---@param chars string|any "string"
---@return number|any r1 "int"
function strings.LastIndexAny(s, chars) end


-- LastIndexByte returns the index of the last instance of c in s, or -1 if c is not present in s.

---LastIndexByte
---func(string, byte) int
-- LastIndexByte returns the index of the last instance of c in s, or -1 if c is not present in s.
---@param s string|any "string"
---@param c number|any "byte"
---@return number|any r1 "int"
function strings.LastIndexByte(s, c) end


-- LastIndexFunc returns the index into s of the last
-- Unicode code point satisfying f(c), or -1 if none do.

---LastIndexFunc
---func(string, func(rune) bool) int
-- LastIndexFunc returns the index into s of the last
-- Unicode code point satisfying f(c), or -1 if none do.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return number|any r1 "int"
function strings.LastIndexFunc(s, f) end


-- Lines returns an iterator over the newline-terminated lines in the string s.
-- The lines yielded by the iterator include their terminating newlines.
-- If s is empty, the iterator yields no lines at all.
-- If s does not end in a newline, the final yielded line will not end in a newline.
-- It returns a single-use iterator.

---Lines
---func(string) iter.Seq
-- Lines returns an iterator over the newline-terminated lines in the string s.
-- The lines yielded by the iterator include their terminating newlines.
-- If s is empty, the iterator yields no lines at all.
-- If s does not end in a newline, the final yielded line will not end in a newline.
-- It returns a single-use iterator.
---@param s string|any "string"
---@return iter.Seq[string]|any r1 "iter.Seq"
function strings.Lines(s) end


-- Map returns a copy of the string s with all its characters modified
-- according to the mapping function. If mapping returns a negative value, the character is
-- dropped from the string with no replacement.

---Map
---func(func(rune) rune, string) string
-- Map returns a copy of the string s with all its characters modified
-- according to the mapping function. If mapping returns a negative value, the character is
-- dropped from the string with no replacement.
---@param mapping function|any "func(rune) rune"
---@param s string|any "string"
---@return string|any r1 "string"
function strings.Map(mapping, s) end


-- NewReader returns a new [Reader] reading from s.
-- It is similar to [bytes.NewBufferString] but more efficient and non-writable.

---NewReader
---func(string) *strings.Reader
-- NewReader returns a new [Reader] reading from s.
-- It is similar to [bytes.NewBufferString] but more efficient and non-writable.
---@param s string|any "string"
---@return strings.Reader|any r1 "*strings.Reader"
function strings.NewReader(s) end


-- NewReplacer returns a new [Replacer] from a list of old, new string
-- pairs. Replacements are performed in the order they appear in the
-- target string, without overlapping matches. The old string
-- comparisons are done in argument order.
-- 
-- NewReplacer panics if given an odd number of arguments.

---NewReplacer
---func(...string) *strings.Replacer
-- NewReplacer returns a new [Replacer] from a list of old, new string
-- pairs. Replacements are performed in the order they appear in the
-- target string, without overlapping matches. The old string
-- comparisons are done in argument order.
-- 
-- NewReplacer panics if given an odd number of arguments.
---@param ... string|any "[]string"
---@return strings.Replacer|any r1 "*strings.Replacer"
function strings.NewReplacer(...) end


-- Repeat returns a new string consisting of count copies of the string s.
-- 
-- It panics if count is negative or if the result of (len(s) * count)
-- overflows.

---Repeat
---func(string, int) string
-- Repeat returns a new string consisting of count copies of the string s.
-- 
-- It panics if count is negative or if the result of (len(s) * count)
-- overflows.
---@param s string|any "string"
---@param count number|any "int"
---@return string|any r1 "string"
function strings.Repeat(s, count) end


-- Replace returns a copy of the string s with the first n
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the string
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune string.
-- If n < 0, there is no limit on the number of replacements.

---Replace
---func(string, string, string, int) string
-- Replace returns a copy of the string s with the first n
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the string
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune string.
-- If n < 0, there is no limit on the number of replacements.
---@param s string|any "string"
---@param old string|any "string"
---@param new string|any "string"
---@param n number|any "int"
---@return string|any r1 "string"
function strings.Replace(s, old, new, n) end


-- ReplaceAll returns a copy of the string s with all
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the string
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune string.

---ReplaceAll
---func(string, string, string) string
-- ReplaceAll returns a copy of the string s with all
-- non-overlapping instances of old replaced by new.
-- If old is empty, it matches at the beginning of the string
-- and after each UTF-8 sequence, yielding up to k+1 replacements
-- for a k-rune string.
---@param s string|any "string"
---@param old string|any "string"
---@param new string|any "string"
---@return string|any r1 "string"
function strings.ReplaceAll(s, old, new) end


-- Split slices s into all substrings separated by sep and returns a slice of
-- the substrings between those separators.
-- 
-- If s does not contain sep and sep is not empty, Split returns a
-- slice of length 1 whose only element is s.
-- 
-- If sep is empty, Split splits after each UTF-8 sequence. If both s
-- and sep are empty, Split returns an empty slice.
-- 
-- It is equivalent to [SplitN] with a count of -1.
-- 
-- To split around the first instance of a separator, see [Cut].

---Split
---func(string, string) []string
-- Split slices s into all substrings separated by sep and returns a slice of
-- the substrings between those separators.
-- 
-- If s does not contain sep and sep is not empty, Split returns a
-- slice of length 1 whose only element is s.
-- 
-- If sep is empty, Split splits after each UTF-8 sequence. If both s
-- and sep are empty, Split returns an empty slice.
-- 
-- It is equivalent to [SplitN] with a count of -1.
-- 
-- To split around the first instance of a separator, see [Cut].
---@param s string|any "string"
---@param sep string|any "string"
---@return string[]|any r1 "[]string"
function strings.Split(s, sep) end


-- SplitAfter slices s into all substrings after each instance of sep and
-- returns a slice of those substrings.
-- 
-- If s does not contain sep and sep is not empty, SplitAfter returns
-- a slice of length 1 whose only element is s.
-- 
-- If sep is empty, SplitAfter splits after each UTF-8 sequence. If
-- both s and sep are empty, SplitAfter returns an empty slice.
-- 
-- It is equivalent to [SplitAfterN] with a count of -1.

---SplitAfter
---func(string, string) []string
-- SplitAfter slices s into all substrings after each instance of sep and
-- returns a slice of those substrings.
-- 
-- If s does not contain sep and sep is not empty, SplitAfter returns
-- a slice of length 1 whose only element is s.
-- 
-- If sep is empty, SplitAfter splits after each UTF-8 sequence. If
-- both s and sep are empty, SplitAfter returns an empty slice.
-- 
-- It is equivalent to [SplitAfterN] with a count of -1.
---@param s string|any "string"
---@param sep string|any "string"
---@return string[]|any r1 "[]string"
function strings.SplitAfter(s, sep) end


-- SplitAfterN slices s into substrings after each instance of sep and
-- returns a slice of those substrings.
-- 
-- The count determines the number of substrings to return:
--   - n > 0: at most n substrings; the last substring will be the unsplit remainder;
--   - n == 0: the result is nil (zero substrings);
--   - n < 0: all substrings.
-- 
-- Edge cases for s and sep (for example, empty strings) are handled
-- as described in the documentation for [SplitAfter].

---SplitAfterN
---func(string, string, int) []string
-- SplitAfterN slices s into substrings after each instance of sep and
-- returns a slice of those substrings.
-- 
-- The count determines the number of substrings to return:
--   - n > 0: at most n substrings; the last substring will be the unsplit remainder;
--   - n == 0: the result is nil (zero substrings);
--   - n < 0: all substrings.
-- 
-- Edge cases for s and sep (for example, empty strings) are handled
-- as described in the documentation for [SplitAfter].
---@param s string|any "string"
---@param sep string|any "string"
---@param n number|any "int"
---@return string[]|any r1 "[]string"
function strings.SplitAfterN(s, sep, n) end


-- SplitAfterSeq returns an iterator over substrings of s split after each instance of sep.
-- The iterator yields the same strings that would be returned by [SplitAfter](s, sep),
-- but without constructing the slice.
-- It returns a single-use iterator.

---SplitAfterSeq
---func(string, string) iter.Seq
-- SplitAfterSeq returns an iterator over substrings of s split after each instance of sep.
-- The iterator yields the same strings that would be returned by [SplitAfter](s, sep),
-- but without constructing the slice.
-- It returns a single-use iterator.
---@param s string|any "string"
---@param sep string|any "string"
---@return iter.Seq[string]|any r1 "iter.Seq"
function strings.SplitAfterSeq(s, sep) end


-- SplitN slices s into substrings separated by sep and returns a slice of
-- the substrings between those separators.
-- 
-- The count determines the number of substrings to return:
--   - n > 0: at most n substrings; the last substring will be the unsplit remainder;
--   - n == 0: the result is nil (zero substrings);
--   - n < 0: all substrings.
-- 
-- Edge cases for s and sep (for example, empty strings) are handled
-- as described in the documentation for [Split].
-- 
-- To split around the first instance of a separator, see [Cut].

---SplitN
---func(string, string, int) []string
-- SplitN slices s into substrings separated by sep and returns a slice of
-- the substrings between those separators.
-- 
-- The count determines the number of substrings to return:
--   - n > 0: at most n substrings; the last substring will be the unsplit remainder;
--   - n == 0: the result is nil (zero substrings);
--   - n < 0: all substrings.
-- 
-- Edge cases for s and sep (for example, empty strings) are handled
-- as described in the documentation for [Split].
-- 
-- To split around the first instance of a separator, see [Cut].
---@param s string|any "string"
---@param sep string|any "string"
---@param n number|any "int"
---@return string[]|any r1 "[]string"
function strings.SplitN(s, sep, n) end


-- SplitSeq returns an iterator over all substrings of s separated by sep.
-- The iterator yields the same strings that would be returned by [Split](s, sep),
-- but without constructing the slice.
-- It returns a single-use iterator.

---SplitSeq
---func(string, string) iter.Seq
-- SplitSeq returns an iterator over all substrings of s separated by sep.
-- The iterator yields the same strings that would be returned by [Split](s, sep),
-- but without constructing the slice.
-- It returns a single-use iterator.
---@param s string|any "string"
---@param sep string|any "string"
---@return iter.Seq[string]|any r1 "iter.Seq"
function strings.SplitSeq(s, sep) end


-- Title returns a copy of the string s with all Unicode letters that begin words
-- mapped to their Unicode title case.
-- 
-- Deprecated: The rule Title uses for word boundaries does not handle Unicode
-- punctuation properly. Use golang.org/x/text/cases instead.

---Title
---func(string) string
-- Title returns a copy of the string s with all Unicode letters that begin words
-- mapped to their Unicode title case.
-- 
-- Deprecated: The rule Title uses for word boundaries does not handle Unicode
-- punctuation properly. Use golang.org/x/text/cases instead.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.Title(s) end


-- ToLower returns s with all Unicode letters mapped to their lower case.

---ToLower
---func(string) string
-- ToLower returns s with all Unicode letters mapped to their lower case.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToLower(s) end


-- ToLowerSpecial returns a copy of the string s with all Unicode letters mapped to their
-- lower case using the case mapping specified by c.

---ToLowerSpecial
---func(unicode.SpecialCase, string) string
-- ToLowerSpecial returns a copy of the string s with all Unicode letters mapped to their
-- lower case using the case mapping specified by c.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToLowerSpecial(c, s) end


-- ToTitle returns a copy of the string s with all Unicode letters mapped to
-- their Unicode title case.

---ToTitle
---func(string) string
-- ToTitle returns a copy of the string s with all Unicode letters mapped to
-- their Unicode title case.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToTitle(s) end


-- ToTitleSpecial returns a copy of the string s with all Unicode letters mapped to their
-- Unicode title case, giving priority to the special casing rules.

---ToTitleSpecial
---func(unicode.SpecialCase, string) string
-- ToTitleSpecial returns a copy of the string s with all Unicode letters mapped to their
-- Unicode title case, giving priority to the special casing rules.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToTitleSpecial(c, s) end


-- ToUpper returns s with all Unicode letters mapped to their upper case.

---ToUpper
---func(string) string
-- ToUpper returns s with all Unicode letters mapped to their upper case.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToUpper(s) end


-- ToUpperSpecial returns a copy of the string s with all Unicode letters mapped to their
-- upper case using the case mapping specified by c.

---ToUpperSpecial
---func(unicode.SpecialCase, string) string
-- ToUpperSpecial returns a copy of the string s with all Unicode letters mapped to their
-- upper case using the case mapping specified by c.
---@param c unicode.SpecialCase|any "unicode.SpecialCase"
---@param s string|any "string"
---@return string|any r1 "string"
function strings.ToUpperSpecial(c, s) end


-- ToValidUTF8 returns a copy of the string s with each run of invalid UTF-8 byte sequences
-- replaced by the replacement string, which may be empty.

---ToValidUTF8
---func(string, string) string
-- ToValidUTF8 returns a copy of the string s with each run of invalid UTF-8 byte sequences
-- replaced by the replacement string, which may be empty.
---@param s string|any "string"
---@param replacement string|any "string"
---@return string|any r1 "string"
function strings.ToValidUTF8(s, replacement) end


-- Trim returns a slice of the string s with all leading and
-- trailing Unicode code points contained in cutset removed.

---Trim
---func(string, string) string
-- Trim returns a slice of the string s with all leading and
-- trailing Unicode code points contained in cutset removed.
---@param s string|any "string"
---@param cutset string|any "string"
---@return string|any r1 "string"
function strings.Trim(s, cutset) end


-- TrimFunc returns a slice of the string s with all leading
-- and trailing Unicode code points c satisfying f(c) removed.

---TrimFunc
---func(string, func(rune) bool) string
-- TrimFunc returns a slice of the string s with all leading
-- and trailing Unicode code points c satisfying f(c) removed.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return string|any r1 "string"
function strings.TrimFunc(s, f) end


-- TrimLeft returns a slice of the string s with all leading
-- Unicode code points contained in cutset removed.
-- 
-- To remove a prefix, use [TrimPrefix] instead.

---TrimLeft
---func(string, string) string
-- TrimLeft returns a slice of the string s with all leading
-- Unicode code points contained in cutset removed.
-- 
-- To remove a prefix, use [TrimPrefix] instead.
---@param s string|any "string"
---@param cutset string|any "string"
---@return string|any r1 "string"
function strings.TrimLeft(s, cutset) end


-- TrimLeftFunc returns a slice of the string s with all leading
-- Unicode code points c satisfying f(c) removed.

---TrimLeftFunc
---func(string, func(rune) bool) string
-- TrimLeftFunc returns a slice of the string s with all leading
-- Unicode code points c satisfying f(c) removed.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return string|any r1 "string"
function strings.TrimLeftFunc(s, f) end


-- TrimPrefix returns s without the provided leading prefix string.
-- If s doesn't start with prefix, s is returned unchanged.

---TrimPrefix
---func(string, string) string
-- TrimPrefix returns s without the provided leading prefix string.
-- If s doesn't start with prefix, s is returned unchanged.
---@param s string|any "string"
---@param prefix string|any "string"
---@return string|any r1 "string"
function strings.TrimPrefix(s, prefix) end


-- TrimRight returns a slice of the string s, with all trailing
-- Unicode code points contained in cutset removed.
-- 
-- To remove a suffix, use [TrimSuffix] instead.

---TrimRight
---func(string, string) string
-- TrimRight returns a slice of the string s, with all trailing
-- Unicode code points contained in cutset removed.
-- 
-- To remove a suffix, use [TrimSuffix] instead.
---@param s string|any "string"
---@param cutset string|any "string"
---@return string|any r1 "string"
function strings.TrimRight(s, cutset) end


-- TrimRightFunc returns a slice of the string s with all trailing
-- Unicode code points c satisfying f(c) removed.

---TrimRightFunc
---func(string, func(rune) bool) string
-- TrimRightFunc returns a slice of the string s with all trailing
-- Unicode code points c satisfying f(c) removed.
---@param s string|any "string"
---@param f function|any "func(rune) bool"
---@return string|any r1 "string"
function strings.TrimRightFunc(s, f) end


-- TrimSpace returns a slice of the string s, with all leading
-- and trailing white space removed, as defined by Unicode.

---TrimSpace
---func(string) string
-- TrimSpace returns a slice of the string s, with all leading
-- and trailing white space removed, as defined by Unicode.
---@param s string|any "string"
---@return string|any r1 "string"
function strings.TrimSpace(s) end


-- TrimSuffix returns s without the provided trailing suffix string.
-- If s doesn't end with suffix, s is returned unchanged.

---TrimSuffix
---func(string, string) string
-- TrimSuffix returns s without the provided trailing suffix string.
-- If s doesn't end with suffix, s is returned unchanged.
---@param s string|any "string"
---@param suffix string|any "string"
---@return string|any r1 "string"
function strings.TrimSuffix(s, suffix) end



return strings