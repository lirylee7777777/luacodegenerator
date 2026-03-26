---@meta

error("DO NOT REQUIRE THIS FILE")


---@class token
token = {}

-- A File is a handle for a file belonging to a [FileSet].
-- A File has a name, size, and line offset table.
---@class token.File
local File = {}
token.File = File

---check Type "*token.File"
---@param value? any
---@return boolean
function File.Check(value) end

---create Go "token.File"
---@param value? any
---@return token.File|any "*token.File"
function File.New(value) end

---create Go "token.File"
---@param value? table|any
---@return token.File|any "*token.File"
function File.NewFromTable(value) end

---create Go "token.File"
---@param value? string|any
---@return token.File|any "*token.File"
function File.NewFromJson(value) end

---create Go "token.File"
---@param value? userdata|any
---@return token.File|any "*token.File"
function File.NewFromUserData(value) end


---AddLine
---func(int)
-- AddLine adds the line offset for a new line.
-- The line offset must be larger than the offset for the previous line
-- and smaller than the file size; otherwise the line offset is ignored.
---@param offset number|any "int"
function File:AddLine(offset) end


---AddLineColumnInfo
---func(int, string, int, int)
-- AddLineColumnInfo adds alternative file, line, and column number
-- information for a given file offset. The offset must be larger
-- than the offset for the previously added alternative line info
-- and smaller than the file size; otherwise the information is
-- ignored.
-- 
-- AddLineColumnInfo is typically used to register alternative position
-- information for line directives such as --line filename:line:column.
---@param offset number|any "int"
---@param filename string|any "string"
---@param line number|any "int"
---@param column number|any "int"
function File:AddLineColumnInfo(offset, filename, line, column) end


---AddLineInfo
---func(int, string, int)
-- AddLineInfo is like [File.AddLineColumnInfo] with a column = 1 argument.
-- It is here for backward-compatibility for code prior to Go 1.11.
---@param offset number|any "int"
---@param filename string|any "string"
---@param line number|any "int"
function File:AddLineInfo(offset, filename, line) end


---Base
---func() int
-- Base returns the base offset of file f as registered with AddFile.
---@return number|any r1 "int"
function File:Base() end


---Line
---func(token.Pos) int
-- Line returns the line number for the given file position p;
-- p must be a [Pos] value in that file or [NoPos].
---@param p number|any "token.Pos"
---@return number|any r1 "int"
function File:Line(p) end


---LineCount
---func() int
-- LineCount returns the number of lines in file f.
---@return number|any r1 "int"
function File:LineCount() end


---LineStart
---func(int) token.Pos
-- LineStart returns the [Pos] value of the start of the specified line.
-- It ignores any alternative positions set using [File.AddLineColumnInfo].
-- LineStart panics if the 1-based line number is invalid.
---@param line number|any "int"
---@return number|any r1 "token.Pos"
function File:LineStart(line) end


---Lines
---func() []int
-- Lines returns the effective line offset table of the form described by [File.SetLines].
-- Callers must not mutate the result.
---@return int[]|any r1 "[]int"
function File:Lines() end


---MergeLine
---func(int)
-- MergeLine merges a line with the following line. It is akin to replacing
-- the newline character at the end of the line with a space (to not change the
-- remaining offsets). To obtain the line number, consult e.g. [Position.Line].
-- MergeLine will panic if given an invalid line number.
---@param line number|any "int"
function File:MergeLine(line) end


---Name
---func() string
-- Name returns the file name of file f as registered with AddFile.
---@return string|any r1 "string"
function File:Name() end


---Offset
---func(token.Pos) int
-- Offset returns the offset for the given file position p.
-- 
-- If p is before the file's start position (or if p is NoPos),
-- the result is 0; if p is past the file's end position,
-- the result is the file size (see also go.dev/issue/57490).
-- 
-- The following invariant, though not true for offset values
-- in general, holds for the result offset:
-- f.Offset(f.Pos(offset)) == offset
---@param p number|any "token.Pos"
---@return number|any r1 "int"
function File:Offset(p) end


---Pos
---func(int) token.Pos
-- Pos returns the Pos value for the given file offset.
-- 
-- If offset is negative, the result is the file's start
-- position; if the offset is too large, the result is
-- the file's end position (see also go.dev/issue/57490).
-- 
-- The following invariant, though not true for Pos values
-- in general, holds for the result p:
-- f.Pos(f.Offset(p)) == p.
---@param offset number|any "int"
---@return number|any r1 "token.Pos"
function File:Pos(offset) end


---Position
---func(token.Pos) token.Position
-- Position returns the Position value for the given file position p.
-- If p is out of bounds, it is adjusted to match the File.Offset behavior.
-- Calling f.Position(p) is equivalent to calling f.PositionFor(p, true).
---@param p number|any "token.Pos"
---@return token.Position|any pos "token.Position"
function File:Position(p) end


---PositionFor
---func(token.Pos, bool) token.Position
-- PositionFor returns the Position value for the given file position p.
-- If p is out of bounds, it is adjusted to match the File.Offset behavior.
-- If adjusted is set, the position may be adjusted by position-altering
-- --line comments; otherwise those comments are ignored.
-- p must be a Pos value in f or NoPos.
---@param p number|any "token.Pos"
---@param adjusted boolean|any "bool"
---@return token.Position|any pos "token.Position"
function File:PositionFor(p, adjusted) end


---SetLines
---func([]int) bool
-- SetLines sets the line offsets for a file and reports whether it succeeded.
-- The line offsets are the offsets of the first character of each line;
-- for instance for the content "ab\nc\n" the line offsets are {0, 3}.
-- An empty file has an empty line offset table.
-- Each line offset must be larger than the offset for the previous line
-- and smaller than the file size; otherwise SetLines fails and returns
-- false.
-- Callers must not mutate the provided slice after SetLines returns.
---@param lines int[]|any "[]int"
---@return boolean|any r1 "bool"
function File:SetLines(lines) end


---SetLinesForContent
---func([]byte)
-- SetLinesForContent sets the line offsets for the given file content.
-- It ignores position-altering --line comments.
---@param content string|any "[]byte"
function File:SetLinesForContent(content) end


---Size
---func() int
-- Size returns the size of file f as registered with AddFile.
---@return number|any r1 "int"
function File:Size() end

-- A FileSet represents a set of source files.
-- Methods of file sets are synchronized; multiple goroutines
-- may invoke them concurrently.
-- 
-- The byte offsets for each file in a file set are mapped into
-- distinct (integer) intervals, one interval [base, base+size]
-- per file. [FileSet.Base] represents the first byte in the file, and size
-- is the corresponding file size. A [Pos] value is a value in such
-- an interval. By determining the interval a [Pos] value belongs
-- to, the file, its file base, and thus the byte offset (position)
-- the [Pos] value is representing can be computed.
-- 
-- When adding a new file, a file base must be provided. That can
-- be any integer value that is past the end of any interval of any
-- file already in the file set. For convenience, [FileSet.Base] provides
-- such a value, which is simply the end of the Pos interval of the most
-- recently added file, plus one. Unless there is a need to extend an
-- interval later, using the [FileSet.Base] should be used as argument
-- for [FileSet.AddFile].
-- 
-- A [File] may be removed from a FileSet when it is no longer needed.
-- This may reduce memory usage in a long-running application.
---@class token.FileSet
local FileSet = {}
token.FileSet = FileSet

---check Type "*token.FileSet"
---@param value? any
---@return boolean
function FileSet.Check(value) end

---create Go "token.FileSet"
---@param value? any
---@return token.FileSet|any "*token.FileSet"
function FileSet.New(value) end

---create Go "token.FileSet"
---@param value? table|any
---@return token.FileSet|any "*token.FileSet"
function FileSet.NewFromTable(value) end

---create Go "token.FileSet"
---@param value? string|any
---@return token.FileSet|any "*token.FileSet"
function FileSet.NewFromJson(value) end

---create Go "token.FileSet"
---@param value? userdata|any
---@return token.FileSet|any "*token.FileSet"
function FileSet.NewFromUserData(value) end


---AddFile
---func(string, int, int) *token.File
-- AddFile adds a new file with a given filename, base offset, and file size
-- to the file set s and returns the file. Multiple files may have the same
-- name. The base offset must not be smaller than the [FileSet.Base], and
-- size must not be negative. As a special case, if a negative base is provided,
-- the current value of the [FileSet.Base] is used instead.
-- 
-- Adding the file will set the file set's [FileSet.Base] value to base + size + 1
-- as the minimum base value for the next file. The following relationship
-- exists between a [Pos] value p for a given file offset offs:
-- 
-- 	int(p) = base + offs
-- 
-- with offs in the range [0, size] and thus p in the range [base, base+size].
-- For convenience, [File.Pos] may be used to create file-specific position
-- values from a file offset.
---@param filename string|any "string"
---@param base number|any "int"
---@param size number|any "int"
---@return token.File|any r1 "*token.File"
function FileSet:AddFile(filename, base, size) end


---Base
---func() int
-- Base returns the minimum base offset that must be provided to
-- [FileSet.AddFile] when adding the next file.
---@return number|any r1 "int"
function FileSet:Base() end


---File
---func(token.Pos) *token.File
-- File returns the file that contains the position p.
-- If no such file is found (for instance for p == [NoPos]),
-- the result is nil.
---@param p number|any "token.Pos"
---@return token.File|any f "*token.File"
function FileSet:File(p) end


---Iterate
---func(func(*token.File) bool)
-- Iterate calls f for the files in the file set in the order they were added
-- until f returns false.
---@param f function|any "func(*token.File) bool"
function FileSet:Iterate(f) end


---Position
---func(token.Pos) token.Position
-- Position converts a [Pos] p in the fileset into a Position value.
-- Calling s.Position(p) is equivalent to calling s.PositionFor(p, true).
---@param p number|any "token.Pos"
---@return token.Position|any pos "token.Position"
function FileSet:Position(p) end


---PositionFor
---func(token.Pos, bool) token.Position
-- PositionFor converts a [Pos] p in the fileset into a [Position] value.
-- If adjusted is set, the position may be adjusted by position-altering
-- --line comments; otherwise those comments are ignored.
-- p must be a [Pos] value in s or [NoPos].
---@param p number|any "token.Pos"
---@param adjusted boolean|any "bool"
---@return token.Position|any pos "token.Position"
function FileSet:PositionFor(p, adjusted) end


---Read
---func(func(any) error) error
-- Read calls decode to deserialize a file set into s; s must not be nil.
---@param decode function|any "func(any) error"
---@return string|nil|any r1 "error"
function FileSet:Read(decode) end


---RemoveFile
---func(*token.File)
-- RemoveFile removes a file from the [FileSet] so that subsequent
-- queries for its [Pos] interval yield a negative result.
-- This reduces the memory usage of a long-lived [FileSet] that
-- encounters an unbounded stream of files.
-- 
-- Removing a file that does not belong to the set has no effect.
---@param file token.File|any "*token.File"
function FileSet:RemoveFile(file) end


---Write
---func(func(any) error) error
-- Write calls encode to serialize the file set s.
---@param encode function|any "func(any) error"
---@return string|nil|any r1 "error"
function FileSet:Write(encode) end

-- Pos is a compact encoding of a source position within a file set.
-- It can be converted into a [Position] for a more convenient, but much
-- larger, representation.
-- 
-- The Pos value for a given file is a number in the range [base, base+size],
-- where base and size are specified when a file is added to the file set.
-- The difference between a Pos value and the corresponding file base
-- corresponds to the byte offset of that position (represented by the Pos value)
-- from the beginning of the file. Thus, the file base offset is the Pos value
-- representing the first byte in the file.
-- 
-- To create the Pos value for a specific source offset (measured in bytes),
-- first add the respective file to the current file set using [FileSet.AddFile]
-- and then call [File.Pos](offset) for that file. Given a Pos value p
-- for a specific file set fset, the corresponding [Position] value is
-- obtained by calling fset.Position(p).
-- 
-- Pos values can be compared directly with the usual comparison operators:
-- If two Pos values p and q are in the same file, comparing p and q is
-- equivalent to comparing the respective source file offsets. If p and q
-- are in different files, p < q is true if the file implied by p was added
-- to the respective file set before the file implied by q.
---@class token.Pos
local Pos = {}
token.Pos = Pos

---check Type "*token.Pos"
---@param value? any
---@return boolean
function Pos.Check(value) end

---create Go "token.Pos"
---@param value? any
---@return token.Pos|any "*token.Pos"
function Pos.New(value) end

---create Go "token.Pos"
---@param value? table|any
---@return token.Pos|any "*token.Pos"
function Pos.NewFromTable(value) end

---create Go "token.Pos"
---@param value? string|any
---@return token.Pos|any "*token.Pos"
function Pos.NewFromJson(value) end

---create Go "token.Pos"
---@param value? userdata|any
---@return token.Pos|any "*token.Pos"
function Pos.NewFromUserData(value) end


---IsValid
---func() bool
-- IsValid reports whether the position is valid.
---@return boolean|any r1 "bool"
function Pos:IsValid() end

-- Position describes an arbitrary source position
-- including the file, line, and column location.
-- A Position is valid if the line number is > 0.
---@class token.Position
local Position = {}
token.Position = Position

---check Type "*token.Position"
---@param value? any
---@return boolean
function Position.Check(value) end

---create Go "token.Position"
---@param value? any
---@return token.Position|any "*token.Position"
function Position.New(value) end

---create Go "token.Position"
---@param value? table|any
---@return token.Position|any "*token.Position"
function Position.NewFromTable(value) end

---create Go "token.Position"
---@param value? string|any
---@return token.Position|any "*token.Position"
function Position.NewFromJson(value) end

---create Go "token.Position"
---@param value? userdata|any
---@return token.Position|any "*token.Position"
function Position.NewFromUserData(value) end

---Column
---int
-- column number, starting at 1 (byte count)
---@type number|any
Position.Column = nil

---Filename
---string
-- filename, if any
---@type string|any
Position.Filename = nil

---Line
---int
-- line number, starting at 1
---@type number|any
Position.Line = nil

---Offset
---int
-- offset, starting at 0
---@type number|any
Position.Offset = nil


---IsValid
---func() bool
-- IsValid reports whether the position is valid.
---@return boolean|any r1 "bool"
function Position:IsValid() end


---String
---func() string
-- String returns a string in one of several forms:
-- 
-- 	file:line:column    valid position with file name
-- 	file:line           valid position with file name but no column (column == 0)
-- 	line:column         valid position without file name
-- 	line                valid position without file name and no column (column == 0)
-- 	file                invalid position with file name
-- 	-                   invalid position without file name
---@return string|any r1 "string"
function Position:String() end

-- Token is the set of lexical tokens of the Go programming language.
---@class token.Token
local Token = {}
token.Token = Token

---check Type "*token.Token"
---@param value? any
---@return boolean
function Token.Check(value) end

---create Go "token.Token"
---@param value? any
---@return token.Token|any "*token.Token"
function Token.New(value) end

---create Go "token.Token"
---@param value? table|any
---@return token.Token|any "*token.Token"
function Token.NewFromTable(value) end

---create Go "token.Token"
---@param value? string|any
---@return token.Token|any "*token.Token"
function Token.NewFromJson(value) end

---create Go "token.Token"
---@param value? userdata|any
---@return token.Token|any "*token.Token"
function Token.NewFromUserData(value) end


---IsKeyword
---func() bool
-- IsKeyword returns true for tokens corresponding to keywords;
-- it returns false otherwise.
---@return boolean|any r1 "bool"
function Token:IsKeyword() end


---IsLiteral
---func() bool
-- IsLiteral returns true for tokens corresponding to identifiers
-- and basic type literals; it returns false otherwise.
---@return boolean|any r1 "bool"
function Token:IsLiteral() end


---IsOperator
---func() bool
-- IsOperator returns true for tokens corresponding to operators and
-- delimiters; it returns false otherwise.
---@return boolean|any r1 "bool"
function Token:IsOperator() end


---Precedence
---func() int
-- Precedence returns the operator precedence of the binary
-- operator op. If op is not a binary operator, the result
-- is LowestPrecedence.
---@return number|any r1 "int"
function Token:Precedence() end


---String
---func() string
-- String returns the string corresponding to the token tok.
-- For operators, delimiters, and keywords the string is the actual
-- token character sequence (e.g., for the token [ADD], the string is
-- "+"). For all other tokens the string corresponds to the token
-- constant name (e.g. for the token [IDENT], the string is "IDENT").
---@return string|any r1 "string"
function Token:String() end


-- IsExported reports whether name starts with an upper-case letter.

---IsExported
---func(string) bool
-- IsExported reports whether name starts with an upper-case letter.
---@param name string|any "string"
---@return boolean|any r1 "bool"
function token.IsExported(name) end


-- IsIdentifier reports whether name is a Go identifier, that is, a non-empty
-- string made up of letters, digits, and underscores, where the first character
-- is not a digit. Keywords are not identifiers.

---IsIdentifier
---func(string) bool
-- IsIdentifier reports whether name is a Go identifier, that is, a non-empty
-- string made up of letters, digits, and underscores, where the first character
-- is not a digit. Keywords are not identifiers.
---@param name string|any "string"
---@return boolean|any r1 "bool"
function token.IsIdentifier(name) end


-- IsKeyword reports whether name is a Go keyword, such as "func" or "return".

---IsKeyword
---func(string) bool
-- IsKeyword reports whether name is a Go keyword, such as "func" or "return".
---@param name string|any "string"
---@return boolean|any r1 "bool"
function token.IsKeyword(name) end


-- Lookup maps an identifier to its keyword token or [IDENT] (if not a keyword).

---Lookup
---func(string) token.Token
-- Lookup maps an identifier to its keyword token or [IDENT] (if not a keyword).
---@param ident string|any "string"
---@return number|any r1 "token.Token"
function token.Lookup(ident) end


-- NewFileSet creates a new file set.

---NewFileSet
---func() *token.FileSet
-- NewFileSet creates a new file set.
---@return token.FileSet|any r1 "*token.FileSet"
function token.NewFileSet() end


---ADD
---token.Token
-- Operators and delimiters
---@type number|any
token.ADD = nil

---ADD_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.ADD_ASSIGN = nil

---AND
---token.Token
-- The list of tokens.
---@type number|any
token.AND = nil

---AND_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.AND_ASSIGN = nil

---AND_NOT
---token.Token
-- The list of tokens.
---@type number|any
token.AND_NOT = nil

---AND_NOT_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.AND_NOT_ASSIGN = nil

---ARROW
---token.Token
-- The list of tokens.
---@type number|any
token.ARROW = nil

---ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.ASSIGN = nil

---BREAK
---token.Token
-- Keywords
---@type number|any
token.BREAK = nil

---CASE
---token.Token
-- The list of tokens.
---@type number|any
token.CASE = nil

---CHAN
---token.Token
-- The list of tokens.
---@type number|any
token.CHAN = nil

---CHAR
---token.Token
-- The list of tokens.
---@type number|any
token.CHAR = nil

---COLON
---token.Token
-- The list of tokens.
---@type number|any
token.COLON = nil

---COMMA
---token.Token
-- The list of tokens.
---@type number|any
token.COMMA = nil

---COMMENT
---token.Token
-- The list of tokens.
---@type number|any
token.COMMENT = nil

---CONST
---token.Token
-- The list of tokens.
---@type number|any
token.CONST = nil

---CONTINUE
---token.Token
-- The list of tokens.
---@type number|any
token.CONTINUE = nil

---DEC
---token.Token
-- The list of tokens.
---@type number|any
token.DEC = nil

---DEFAULT
---token.Token
-- The list of tokens.
---@type number|any
token.DEFAULT = nil

---DEFER
---token.Token
-- The list of tokens.
---@type number|any
token.DEFER = nil

---DEFINE
---token.Token
-- The list of tokens.
---@type number|any
token.DEFINE = nil

---ELLIPSIS
---token.Token
-- The list of tokens.
---@type number|any
token.ELLIPSIS = nil

---ELSE
---token.Token
-- The list of tokens.
---@type number|any
token.ELSE = nil

---EOF
---token.Token
-- The list of tokens.
---@type number|any
token.EOF = nil

---EQL
---token.Token
-- The list of tokens.
---@type number|any
token.EQL = nil

---FALLTHROUGH
---token.Token
-- The list of tokens.
---@type number|any
token.FALLTHROUGH = nil

---FLOAT
---token.Token
-- The list of tokens.
---@type number|any
token.FLOAT = nil

---FOR
---token.Token
-- The list of tokens.
---@type number|any
token.FOR = nil

---FUNC
---token.Token
-- The list of tokens.
---@type number|any
token.FUNC = nil

---GEQ
---token.Token
-- The list of tokens.
---@type number|any
token.GEQ = nil

---GO
---token.Token
-- The list of tokens.
---@type number|any
token.GO = nil

---GOTO
---token.Token
-- The list of tokens.
---@type number|any
token.GOTO = nil

---GTR
---token.Token
-- The list of tokens.
---@type number|any
token.GTR = nil

---HighestPrec
---untyped int
-- A set of constants for precedence-based expression parsing.
-- Non-operators have lowest precedence, followed by operators
-- starting with precedence 1 up to unary operators. The highest
-- precedence serves as "catch-all" precedence for selector,
-- indexing, and other operator and delimiter tokens.
---@type number|any
token.HighestPrec = nil

---IDENT
---token.Token
-- Identifiers and basic type literals
-- (these tokens stand for classes of literals)
---@type number|any
token.IDENT = nil

---IF
---token.Token
-- The list of tokens.
---@type number|any
token.IF = nil

---ILLEGAL
---token.Token
-- Special tokens
---@type number|any
token.ILLEGAL = nil

---IMAG
---token.Token
-- The list of tokens.
---@type number|any
token.IMAG = nil

---IMPORT
---token.Token
-- The list of tokens.
---@type number|any
token.IMPORT = nil

---INC
---token.Token
-- The list of tokens.
---@type number|any
token.INC = nil

---INT
---token.Token
-- The list of tokens.
---@type number|any
token.INT = nil

---INTERFACE
---token.Token
-- The list of tokens.
---@type number|any
token.INTERFACE = nil

---LAND
---token.Token
-- The list of tokens.
---@type number|any
token.LAND = nil

---LBRACE
---token.Token
-- The list of tokens.
---@type number|any
token.LBRACE = nil

---LBRACK
---token.Token
-- The list of tokens.
---@type number|any
token.LBRACK = nil

---LEQ
---token.Token
-- The list of tokens.
---@type number|any
token.LEQ = nil

---LOR
---token.Token
-- The list of tokens.
---@type number|any
token.LOR = nil

---LPAREN
---token.Token
-- The list of tokens.
---@type number|any
token.LPAREN = nil

---LSS
---token.Token
-- The list of tokens.
---@type number|any
token.LSS = nil

---LowestPrec
---untyped int
-- A set of constants for precedence-based expression parsing.
-- Non-operators have lowest precedence, followed by operators
-- starting with precedence 1 up to unary operators. The highest
-- precedence serves as "catch-all" precedence for selector,
-- indexing, and other operator and delimiter tokens.
---@type number|any
token.LowestPrec = nil

---MAP
---token.Token
-- The list of tokens.
---@type number|any
token.MAP = nil

---MUL
---token.Token
-- The list of tokens.
---@type number|any
token.MUL = nil

---MUL_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.MUL_ASSIGN = nil

---NEQ
---token.Token
-- The list of tokens.
---@type number|any
token.NEQ = nil

---NOT
---token.Token
-- The list of tokens.
---@type number|any
token.NOT = nil

---NoPos
---token.Pos
-- The zero value for [Pos] is NoPos; there is no file and line information
-- associated with it, and NoPos.IsValid() is false. NoPos is always
-- smaller than any other [Pos] value. The corresponding [Position] value
-- for NoPos is the zero value for [Position].
---@type number|any
token.NoPos = nil

---OR
---token.Token
-- The list of tokens.
---@type number|any
token.OR = nil

---OR_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.OR_ASSIGN = nil

---PACKAGE
---token.Token
-- The list of tokens.
---@type number|any
token.PACKAGE = nil

---PERIOD
---token.Token
-- The list of tokens.
---@type number|any
token.PERIOD = nil

---QUO
---token.Token
-- The list of tokens.
---@type number|any
token.QUO = nil

---QUO_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.QUO_ASSIGN = nil

---RANGE
---token.Token
-- The list of tokens.
---@type number|any
token.RANGE = nil

---RBRACE
---token.Token
-- The list of tokens.
---@type number|any
token.RBRACE = nil

---RBRACK
---token.Token
-- The list of tokens.
---@type number|any
token.RBRACK = nil

---REM
---token.Token
-- The list of tokens.
---@type number|any
token.REM = nil

---REM_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.REM_ASSIGN = nil

---RETURN
---token.Token
-- The list of tokens.
---@type number|any
token.RETURN = nil

---RPAREN
---token.Token
-- The list of tokens.
---@type number|any
token.RPAREN = nil

---SELECT
---token.Token
-- The list of tokens.
---@type number|any
token.SELECT = nil

---SEMICOLON
---token.Token
-- The list of tokens.
---@type number|any
token.SEMICOLON = nil

---SHL
---token.Token
-- The list of tokens.
---@type number|any
token.SHL = nil

---SHL_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.SHL_ASSIGN = nil

---SHR
---token.Token
-- The list of tokens.
---@type number|any
token.SHR = nil

---SHR_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.SHR_ASSIGN = nil

---STRING
---token.Token
-- The list of tokens.
---@type number|any
token.STRING = nil

---STRUCT
---token.Token
-- The list of tokens.
---@type number|any
token.STRUCT = nil

---SUB
---token.Token
-- The list of tokens.
---@type number|any
token.SUB = nil

---SUB_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.SUB_ASSIGN = nil

---SWITCH
---token.Token
-- The list of tokens.
---@type number|any
token.SWITCH = nil

---TILDE
---token.Token
-- additional tokens, handled in an ad-hoc manner
---@type number|any
token.TILDE = nil

---TYPE
---token.Token
-- The list of tokens.
---@type number|any
token.TYPE = nil

---UnaryPrec
---untyped int
-- A set of constants for precedence-based expression parsing.
-- Non-operators have lowest precedence, followed by operators
-- starting with precedence 1 up to unary operators. The highest
-- precedence serves as "catch-all" precedence for selector,
-- indexing, and other operator and delimiter tokens.
---@type number|any
token.UnaryPrec = nil

---VAR
---token.Token
-- The list of tokens.
---@type number|any
token.VAR = nil

---XOR
---token.Token
-- The list of tokens.
---@type number|any
token.XOR = nil

---XOR_ASSIGN
---token.Token
-- The list of tokens.
---@type number|any
token.XOR_ASSIGN = nil


return token