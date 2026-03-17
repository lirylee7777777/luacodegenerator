---@meta

error("DO NOT REQUIRE THIS FILE")


---@class regexp
regexp = {}


-- Regexp is the representation of a compiled regular expression.
-- A Regexp is safe for concurrent use by multiple goroutines,
-- except for configuration methods, such as [Regexp.Longest].
---@class regexp.Regexp
local Regexp = {}
regexp.Regexp = Regexp

---create Go regexp.Regexp
---@param value? any
---@return regexp.Regexp "Regexp" 
function Regexp.New(value) end

---create Go regexp.Regexp
---@param value? table
---@return regexp.Regexp "Regexp" 
function Regexp.NewFromTable(value) end

---create Go regexp.Regexp
---@param value? string
---@return regexp.Regexp "Regexp" 
function Regexp.NewFromJson(value) end

---create Go regexp.Regexp
---@param value? userdata
---@return regexp.Regexp "Regexp" 
function Regexp.NewFromUserData(value) end


---String
---func() string
-- String returns the source text used to compile the regular expression.
---@return string r1 "string"
function Regexp:String() end


---Copy
---func() *regexp.Regexp
-- Copy returns a new [Regexp] object copied from re.
-- Calling [Regexp.Longest] on one copy does not affect another.
-- 
-- Deprecated: In earlier releases, when using a [Regexp] in multiple goroutines,
-- giving each goroutine its own copy helped to avoid lock contention.
-- As of Go 1.12, using Copy is no longer necessary to avoid lock contention.
-- Copy may still be appropriate if the reason for its use is to make
-- two copies with different [Regexp.Longest] settings.
---@return regexp.Regexp r1 "*regexp.Regexp"
function Regexp:Copy() end


---Longest
---func()
-- Longest makes future searches prefer the leftmost-longest match.
-- That is, when matching against text, the regexp returns a match that
-- begins as early as possible in the input (leftmost), and among those
-- it chooses a match that is as long as possible.
-- This method modifies the [Regexp] and may not be called concurrently
-- with any other methods.
function Regexp:Longest() end


---NumSubexp
---func() int
-- NumSubexp returns the number of parenthesized subexpressions in this [Regexp].
---@return number r1 "int"
function Regexp:NumSubexp() end


---SubexpNames
---func() []string
-- SubexpNames returns the names of the parenthesized subexpressions
-- in this [Regexp]. The name for the first sub-expression is names[1],
-- so that if m is a match slice, the name for m[i] is SubexpNames()[i].
-- Since the Regexp as a whole cannot be named, names[0] is always
-- the empty string. The slice should not be modified.
---@return string[] r1 "[]string"
function Regexp:SubexpNames() end


---SubexpIndex
---func(string) int
-- SubexpIndex returns the index of the first subexpression with the given name,
-- or -1 if there is no subexpression with that name.
-- 
-- Note that multiple subexpressions can be written using the same name, as in
-- (?P<bob>a+)(?P<bob>b+), which declares two subexpressions named "bob".
-- In this case, SubexpIndex returns the index of the leftmost such subexpression
-- in the regular expression.
---@param name string "string"
---@return number r1 "int"
function Regexp:SubexpIndex(name) end


---LiteralPrefix
---func() (string, bool)
-- LiteralPrefix returns a literal string that must begin any match
-- of the regular expression re. It returns the boolean true if the
-- literal string comprises the entire regular expression.
---@return string prefix "string"
---@return boolean complete "bool"
function Regexp:LiteralPrefix() end


---MatchReader
---func(io.RuneReader) bool
-- MatchReader reports whether the text returned by the [io.RuneReader]
-- contains any match of the regular expression re.
---@param r io.RuneReader "io.RuneReader"
---@return boolean r1 "bool"
function Regexp:MatchReader(r) end


---MatchString
---func(string) bool
-- MatchString reports whether the string s
-- contains any match of the regular expression re.
---@param s string "string"
---@return boolean r1 "bool"
function Regexp:MatchString(s) end


---Match
---func([]byte) bool
-- Match reports whether the byte slice b
-- contains any match of the regular expression re.
---@param b string "[]byte"
---@return boolean r1 "bool"
function Regexp:Match(b) end


---ReplaceAllString
---func(string, string) string
-- ReplaceAllString returns a copy of src, replacing matches of the [Regexp]
-- with the replacement string repl.
-- Inside repl, $ signs are interpreted as in [Regexp.Expand].
---@param src string "string"
---@param repl string "string"
---@return string r1 "string"
function Regexp:ReplaceAllString(src, repl) end


---ReplaceAllLiteralString
---func(string, string) string
-- ReplaceAllLiteralString returns a copy of src, replacing matches of the [Regexp]
-- with the replacement string repl. The replacement repl is substituted directly,
-- without using [Regexp.Expand].
---@param src string "string"
---@param repl string "string"
---@return string r1 "string"
function Regexp:ReplaceAllLiteralString(src, repl) end


---ReplaceAllStringFunc
---func(string, func(string) string) string
-- ReplaceAllStringFunc returns a copy of src in which all matches of the
-- [Regexp] have been replaced by the return value of function repl applied
-- to the matched substring. The replacement returned by repl is substituted
-- directly, without using [Regexp.Expand].
---@param src string "string"
---@param repl function "func(string) string"
---@return string r1 "string"
function Regexp:ReplaceAllStringFunc(src, repl) end


---ReplaceAll
---func([]byte, []byte) []byte
-- ReplaceAll returns a copy of src, replacing matches of the [Regexp]
-- with the replacement text repl.
-- Inside repl, $ signs are interpreted as in [Regexp.Expand].
---@param src string "[]byte"
---@param repl string "[]byte"
---@return string r1 "[]byte"
function Regexp:ReplaceAll(src, repl) end


---ReplaceAllLiteral
---func([]byte, []byte) []byte
-- ReplaceAllLiteral returns a copy of src, replacing matches of the [Regexp]
-- with the replacement bytes repl. The replacement repl is substituted directly,
-- without using [Regexp.Expand].
---@param src string "[]byte"
---@param repl string "[]byte"
---@return string r1 "[]byte"
function Regexp:ReplaceAllLiteral(src, repl) end


---ReplaceAllFunc
---func([]byte, func([]byte) []byte) []byte
-- ReplaceAllFunc returns a copy of src in which all matches of the
-- [Regexp] have been replaced by the return value of function repl applied
-- to the matched byte slice. The replacement returned by repl is substituted
-- directly, without using [Regexp.Expand].
---@param src string "[]byte"
---@param repl function "func([]byte) []byte"
---@return string r1 "[]byte"
function Regexp:ReplaceAllFunc(src, repl) end


---Find
---func([]byte) []byte
-- Find returns a slice holding the text of the leftmost match in b of the regular expression.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@return string r1 "[]byte"
function Regexp:Find(b) end


---FindIndex
---func([]byte) []int
-- FindIndex returns a two-element slice of integers defining the location of
-- the leftmost match in b of the regular expression. The match itself is at
-- b[loc[0]:loc[1]].
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@return int[] loc "[]int"
function Regexp:FindIndex(b) end


---FindString
---func(string) string
-- FindString returns a string holding the text of the leftmost match in s of the regular
-- expression. If there is no match, the return value is an empty string,
-- but it will also be empty if the regular expression successfully matches
-- an empty string. Use [Regexp.FindStringIndex] or [Regexp.FindStringSubmatch] if it is
-- necessary to distinguish these cases.
---@param s string "string"
---@return string r1 "string"
function Regexp:FindString(s) end


---FindStringIndex
---func(string) []int
-- FindStringIndex returns a two-element slice of integers defining the
-- location of the leftmost match in s of the regular expression. The match
-- itself is at s[loc[0]:loc[1]].
-- A return value of nil indicates no match.
---@param s string "string"
---@return int[] loc "[]int"
function Regexp:FindStringIndex(s) end


---FindReaderIndex
---func(io.RuneReader) []int
-- FindReaderIndex returns a two-element slice of integers defining the
-- location of the leftmost match of the regular expression in text read from
-- the [io.RuneReader]. The match text was found in the input stream at
-- byte offset loc[0] through loc[1]-1.
-- A return value of nil indicates no match.
---@param r io.RuneReader "io.RuneReader"
---@return int[] loc "[]int"
function Regexp:FindReaderIndex(r) end


---FindSubmatch
---func([]byte) [][]byte
-- FindSubmatch returns a slice of slices holding the text of the leftmost
-- match of the regular expression in b and the matches, if any, of its
-- subexpressions, as defined by the 'Submatch' descriptions in the package
-- comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@return []byte[] r1 "[][]byte"
function Regexp:FindSubmatch(b) end


---Expand
---func([]byte, []byte, []byte, []int) []byte
-- Expand appends template to dst and returns the result; during the
-- append, Expand replaces variables in the template with corresponding
-- matches drawn from src. The match slice should have been returned by
-- [Regexp.FindSubmatchIndex].
-- 
-- In the template, a variable is denoted by a substring of the form
-- $name or ${name}, where name is a non-empty sequence of letters,
-- digits, and underscores. A purely numeric name like $1 refers to
-- the submatch with the corresponding index; other names refer to
-- capturing parentheses named with the (?P<name>...) syntax. A
-- reference to an out of range or unmatched index or a name that is not
-- present in the regular expression is replaced with an empty slice.
-- 
-- In the $name form, name is taken to be as long as possible: $1x is
-- equivalent to ${1x}, not ${1}x, and, $10 is equivalent to ${10}, not ${1}0.
-- 
-- To insert a literal $ in the output, use $$ in the template.
---@param dst string "[]byte"
---@param template string "[]byte"
---@param src string "[]byte"
---@param match int[] "[]int"
---@return string r1 "[]byte"
function Regexp:Expand(dst, template, src, match) end


---ExpandString
---func([]byte, string, string, []int) []byte
-- ExpandString is like [Regexp.Expand] but the template and source are strings.
-- It appends to and returns a byte slice in order to give the calling
-- code control over allocation.
---@param dst string "[]byte"
---@param template string "string"
---@param src string "string"
---@param match int[] "[]int"
---@return string r1 "[]byte"
function Regexp:ExpandString(dst, template, src, match) end


---FindSubmatchIndex
---func([]byte) []int
-- FindSubmatchIndex returns a slice holding the index pairs identifying the
-- leftmost match of the regular expression in b and the matches, if any, of
-- its subexpressions, as defined by the 'Submatch' and 'Index' descriptions
-- in the package comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@return int[] r1 "[]int"
function Regexp:FindSubmatchIndex(b) end


---FindStringSubmatch
---func(string) []string
-- FindStringSubmatch returns a slice of strings holding the text of the
-- leftmost match of the regular expression in s and the matches, if any, of
-- its subexpressions, as defined by the 'Submatch' description in the
-- package comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@return string[] r1 "[]string"
function Regexp:FindStringSubmatch(s) end


---FindStringSubmatchIndex
---func(string) []int
-- FindStringSubmatchIndex returns a slice holding the index pairs
-- identifying the leftmost match of the regular expression in s and the
-- matches, if any, of its subexpressions, as defined by the 'Submatch' and
-- 'Index' descriptions in the package comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@return int[] r1 "[]int"
function Regexp:FindStringSubmatchIndex(s) end


---FindReaderSubmatchIndex
---func(io.RuneReader) []int
-- FindReaderSubmatchIndex returns a slice holding the index pairs
-- identifying the leftmost match of the regular expression of text read by
-- the [io.RuneReader], and the matches, if any, of its subexpressions, as defined
-- by the 'Submatch' and 'Index' descriptions in the package comment. A
-- return value of nil indicates no match.
---@param r io.RuneReader "io.RuneReader"
---@return int[] r1 "[]int"
function Regexp:FindReaderSubmatchIndex(r) end


---FindAll
---func([]byte, int) [][]byte
-- FindAll is the 'All' version of [Regexp.Find]; it returns a slice of all successive
-- matches of the expression, as defined by the 'All' description in the
-- package comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@param n number "int"
---@return []byte[] r1 "[][]byte"
function Regexp:FindAll(b, n) end


---FindAllIndex
---func([]byte, int) [][]int
-- FindAllIndex is the 'All' version of [Regexp.FindIndex]; it returns a slice of all
-- successive matches of the expression, as defined by the 'All' description
-- in the package comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@param n number "int"
---@return []int[] r1 "[][]int"
function Regexp:FindAllIndex(b, n) end


---FindAllString
---func(string, int) []string
-- FindAllString is the 'All' version of [Regexp.FindString]; it returns a slice of all
-- successive matches of the expression, as defined by the 'All' description
-- in the package comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@param n number "int"
---@return string[] r1 "[]string"
function Regexp:FindAllString(s, n) end


---FindAllStringIndex
---func(string, int) [][]int
-- FindAllStringIndex is the 'All' version of [Regexp.FindStringIndex]; it returns a
-- slice of all successive matches of the expression, as defined by the 'All'
-- description in the package comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@param n number "int"
---@return []int[] r1 "[][]int"
function Regexp:FindAllStringIndex(s, n) end


---FindAllSubmatch
---func([]byte, int) [][][]byte
-- FindAllSubmatch is the 'All' version of [Regexp.FindSubmatch]; it returns a slice
-- of all successive matches of the expression, as defined by the 'All'
-- description in the package comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@param n number "int"
---@return [][]byte[] r1 "[][][]byte"
function Regexp:FindAllSubmatch(b, n) end


---FindAllSubmatchIndex
---func([]byte, int) [][]int
-- FindAllSubmatchIndex is the 'All' version of [Regexp.FindSubmatchIndex]; it returns
-- a slice of all successive matches of the expression, as defined by the
-- 'All' description in the package comment.
-- A return value of nil indicates no match.
---@param b string "[]byte"
---@param n number "int"
---@return []int[] r1 "[][]int"
function Regexp:FindAllSubmatchIndex(b, n) end


---FindAllStringSubmatch
---func(string, int) [][]string
-- FindAllStringSubmatch is the 'All' version of [Regexp.FindStringSubmatch]; it
-- returns a slice of all successive matches of the expression, as defined by
-- the 'All' description in the package comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@param n number "int"
---@return []string[] r1 "[][]string"
function Regexp:FindAllStringSubmatch(s, n) end


---FindAllStringSubmatchIndex
---func(string, int) [][]int
-- FindAllStringSubmatchIndex is the 'All' version of
-- [Regexp.FindStringSubmatchIndex]; it returns a slice of all successive matches of
-- the expression, as defined by the 'All' description in the package
-- comment.
-- A return value of nil indicates no match.
---@param s string "string"
---@param n number "int"
---@return []int[] r1 "[][]int"
function Regexp:FindAllStringSubmatchIndex(s, n) end


---Split
---func(string, int) []string
-- Split slices s into substrings separated by the expression and returns a slice of
-- the substrings between those expression matches.
-- 
-- The slice returned by this method consists of all the substrings of s
-- not contained in the slice returned by [Regexp.FindAllString]. When called on an expression
-- that contains no metacharacters, it is equivalent to [strings.SplitN].
-- 
-- Example:
-- 
-- 	s := regexp.MustCompile("a*").Split("abaabaccadaaae", 5)
-- 	-- s: ["", "b", "b", "c", "cadaaae"]
-- 
-- The count determines the number of substrings to return:
--   - n > 0: at most n substrings; the last substring will be the unsplit remainder;
--   - n == 0: the result is nil (zero substrings);
--   - n < 0: all substrings.
---@param s string "string"
---@param n number "int"
---@return string[] r1 "[]string"
function Regexp:Split(s, n) end


---AppendText
---func([]byte) ([]byte, error)
-- AppendText implements [encoding.TextAppender]. The output
-- matches that of calling the [Regexp.String] method.
-- 
-- Note that the output is lossy in some cases: This method does not indicate
-- POSIX regular expressions (i.e. those compiled by calling [CompilePOSIX]), or
-- those for which the [Regexp.Longest] method has been called.
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Regexp:AppendText(b) end


---MarshalText
---func() ([]byte, error)
-- MarshalText implements [encoding.TextMarshaler]. The output
-- matches that of calling the [Regexp.AppendText] method.
-- 
-- See [Regexp.AppendText] for more information.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Regexp:MarshalText() end


---UnmarshalText
---func([]byte) error
-- UnmarshalText implements [encoding.TextUnmarshaler] by calling
-- [Compile] on the encoded value.
---@param text string "[]byte"
---@return string|nil r1 "error"
function Regexp:UnmarshalText(text) end


-- Compile parses a regular expression and returns, if successful,
-- a [Regexp] object that can be used to match against text.
-- 
-- When matching against text, the regexp returns a match that
-- begins as early as possible in the input (leftmost), and among those
-- it chooses the one that a backtracking search would have found first.
-- This so-called leftmost-first matching is the same semantics
-- that Perl, Python, and other implementations use, although this
-- package implements it without the expense of backtracking.
-- For POSIX leftmost-longest matching, see [CompilePOSIX].

---Compile
---func(string) (*regexp.Regexp, error)
-- Compile parses a regular expression and returns, if successful,
-- a [Regexp] object that can be used to match against text.
-- 
-- When matching against text, the regexp returns a match that
-- begins as early as possible in the input (leftmost), and among those
-- it chooses the one that a backtracking search would have found first.
-- This so-called leftmost-first matching is the same semantics
-- that Perl, Python, and other implementations use, although this
-- package implements it without the expense of backtracking.
-- For POSIX leftmost-longest matching, see [CompilePOSIX].
---@param expr string "string"
---@return regexp.Regexp r1 "*regexp.Regexp"
---@return string|nil r2 "error"
function regexp.Compile(expr) end


-- CompilePOSIX is like [Compile] but restricts the regular expression
-- to POSIX ERE (egrep) syntax and changes the match semantics to
-- leftmost-longest.
-- 
-- That is, when matching against text, the regexp returns a match that
-- begins as early as possible in the input (leftmost), and among those
-- it chooses a match that is as long as possible.
-- This so-called leftmost-longest matching is the same semantics
-- that early regular expression implementations used and that POSIX
-- specifies.
-- 
-- However, there can be multiple leftmost-longest matches, with different
-- submatch choices, and here this package diverges from POSIX.
-- Among the possible leftmost-longest matches, this package chooses
-- the one that a backtracking search would have found first, while POSIX
-- specifies that the match be chosen to maximize the length of the first
-- subexpression, then the second, and so on from left to right.
-- The POSIX rule is computationally prohibitive and not even well-defined.
-- See https:--swtch.com/~rsc/regexp/regexp2.html#posix for details.

---CompilePOSIX
---func(string) (*regexp.Regexp, error)
-- CompilePOSIX is like [Compile] but restricts the regular expression
-- to POSIX ERE (egrep) syntax and changes the match semantics to
-- leftmost-longest.
-- 
-- That is, when matching against text, the regexp returns a match that
-- begins as early as possible in the input (leftmost), and among those
-- it chooses a match that is as long as possible.
-- This so-called leftmost-longest matching is the same semantics
-- that early regular expression implementations used and that POSIX
-- specifies.
-- 
-- However, there can be multiple leftmost-longest matches, with different
-- submatch choices, and here this package diverges from POSIX.
-- Among the possible leftmost-longest matches, this package chooses
-- the one that a backtracking search would have found first, while POSIX
-- specifies that the match be chosen to maximize the length of the first
-- subexpression, then the second, and so on from left to right.
-- The POSIX rule is computationally prohibitive and not even well-defined.
-- See https:--swtch.com/~rsc/regexp/regexp2.html#posix for details.
---@param expr string "string"
---@return regexp.Regexp r1 "*regexp.Regexp"
---@return string|nil r2 "error"
function regexp.CompilePOSIX(expr) end


-- Match reports whether the byte slice b
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.

---Match
---func(string, []byte) (bool, error)
-- Match reports whether the byte slice b
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.
---@param pattern string "string"
---@param b string "[]byte"
---@return boolean matched "bool"
---@return string|nil err "error"
function regexp.Match(pattern, b) end


-- MatchReader reports whether the text returned by the [io.RuneReader]
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.

---MatchReader
---func(string, io.RuneReader) (bool, error)
-- MatchReader reports whether the text returned by the [io.RuneReader]
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.
---@param pattern string "string"
---@param r io.RuneReader "io.RuneReader"
---@return boolean matched "bool"
---@return string|nil err "error"
function regexp.MatchReader(pattern, r) end


-- MatchString reports whether the string s
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.

---MatchString
---func(string, string) (bool, error)
-- MatchString reports whether the string s
-- contains any match of the regular expression pattern.
-- More complicated queries need to use [Compile] and the full [Regexp] interface.
---@param pattern string "string"
---@param s string "string"
---@return boolean matched "bool"
---@return string|nil err "error"
function regexp.MatchString(pattern, s) end


-- MustCompile is like [Compile] but panics if the expression cannot be parsed.
-- It simplifies safe initialization of global variables holding compiled regular
-- expressions.

---MustCompile
---func(string) *regexp.Regexp
-- MustCompile is like [Compile] but panics if the expression cannot be parsed.
-- It simplifies safe initialization of global variables holding compiled regular
-- expressions.
---@param str string "string"
---@return regexp.Regexp r1 "*regexp.Regexp"
function regexp.MustCompile(str) end


-- MustCompilePOSIX is like [CompilePOSIX] but panics if the expression cannot be parsed.
-- It simplifies safe initialization of global variables holding compiled regular
-- expressions.

---MustCompilePOSIX
---func(string) *regexp.Regexp
-- MustCompilePOSIX is like [CompilePOSIX] but panics if the expression cannot be parsed.
-- It simplifies safe initialization of global variables holding compiled regular
-- expressions.
---@param str string "string"
---@return regexp.Regexp r1 "*regexp.Regexp"
function regexp.MustCompilePOSIX(str) end


-- QuoteMeta returns a string that escapes all regular expression metacharacters
-- inside the argument text; the returned string is a regular expression matching
-- the literal text.

---QuoteMeta
---func(string) string
-- QuoteMeta returns a string that escapes all regular expression metacharacters
-- inside the argument text; the returned string is a regular expression matching
-- the literal text.
---@param s string "string"
---@return string r1 "string"
function regexp.QuoteMeta(s) end






return regexp