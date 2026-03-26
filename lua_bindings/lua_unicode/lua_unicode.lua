---@meta

error("DO NOT REQUIRE THIS FILE")


---@class unicode
unicode = {}

-- CaseRange represents a range of Unicode code points for simple (one
-- code point to one code point) case conversion.
-- The range runs from Lo to Hi inclusive, with a fixed stride of 1. Deltas
-- are the number to add to the code point to reach the code point for a
-- different case for that character. They may be negative. If zero, it
-- means the character is in the corresponding case. There is a special
-- case representing sequences of alternating corresponding Upper and Lower
-- pairs. It appears with a fixed Delta of
-- 
-- 	{UpperLower, UpperLower, UpperLower}
-- 
-- The constant UpperLower has an otherwise impossible delta value.
---@class unicode.CaseRange
local CaseRange = {}
unicode.CaseRange = CaseRange

---check Type "*unicode.CaseRange"
---@param value? any
---@return boolean
function CaseRange.Check(value) end

---create Go "unicode.CaseRange"
---@param value? any
---@return unicode.CaseRange|any "*unicode.CaseRange"
function CaseRange.New(value) end

---create Go "unicode.CaseRange"
---@param value? table|any
---@return unicode.CaseRange|any "*unicode.CaseRange"
function CaseRange.NewFromTable(value) end

---create Go "unicode.CaseRange"
---@param value? string|any
---@return unicode.CaseRange|any "*unicode.CaseRange"
function CaseRange.NewFromJson(value) end

---create Go "unicode.CaseRange"
---@param value? userdata|any
---@return unicode.CaseRange|any "*unicode.CaseRange"
function CaseRange.NewFromUserData(value) end

---Delta
---unicode.d
---@type unicode.d|any
CaseRange.Delta = nil

---Hi
---uint32
---@type number|any
CaseRange.Hi = nil

---Lo
---uint32
---@type number|any
CaseRange.Lo = nil

-- Range16 represents of a range of 16-bit Unicode code points. The range runs from Lo to Hi
-- inclusive and has the specified stride.
---@class unicode.Range16
local Range16 = {}
unicode.Range16 = Range16

---check Type "*unicode.Range16"
---@param value? any
---@return boolean
function Range16.Check(value) end

---create Go "unicode.Range16"
---@param value? any
---@return unicode.Range16|any "*unicode.Range16"
function Range16.New(value) end

---create Go "unicode.Range16"
---@param value? table|any
---@return unicode.Range16|any "*unicode.Range16"
function Range16.NewFromTable(value) end

---create Go "unicode.Range16"
---@param value? string|any
---@return unicode.Range16|any "*unicode.Range16"
function Range16.NewFromJson(value) end

---create Go "unicode.Range16"
---@param value? userdata|any
---@return unicode.Range16|any "*unicode.Range16"
function Range16.NewFromUserData(value) end

---Hi
---uint16
---@type number|any
Range16.Hi = nil

---Lo
---uint16
---@type number|any
Range16.Lo = nil

---Stride
---uint16
---@type number|any
Range16.Stride = nil

-- Range32 represents of a range of Unicode code points and is used when one or
-- more of the values will not fit in 16 bits. The range runs from Lo to Hi
-- inclusive and has the specified stride. Lo and Hi must always be >= 1<<16.
---@class unicode.Range32
local Range32 = {}
unicode.Range32 = Range32

---check Type "*unicode.Range32"
---@param value? any
---@return boolean
function Range32.Check(value) end

---create Go "unicode.Range32"
---@param value? any
---@return unicode.Range32|any "*unicode.Range32"
function Range32.New(value) end

---create Go "unicode.Range32"
---@param value? table|any
---@return unicode.Range32|any "*unicode.Range32"
function Range32.NewFromTable(value) end

---create Go "unicode.Range32"
---@param value? string|any
---@return unicode.Range32|any "*unicode.Range32"
function Range32.NewFromJson(value) end

---create Go "unicode.Range32"
---@param value? userdata|any
---@return unicode.Range32|any "*unicode.Range32"
function Range32.NewFromUserData(value) end

---Hi
---uint32
---@type number|any
Range32.Hi = nil

---Lo
---uint32
---@type number|any
Range32.Lo = nil

---Stride
---uint32
---@type number|any
Range32.Stride = nil

-- RangeTable defines a set of Unicode code points by listing the ranges of
-- code points within the set. The ranges are listed in two slices
-- to save space: a slice of 16-bit ranges and a slice of 32-bit ranges.
-- The two slices must be in sorted order and non-overlapping.
-- Also, R32 should contain only values >= 0x10000 (1<<16).
---@class unicode.RangeTable
local RangeTable = {}
unicode.RangeTable = RangeTable

---check Type "*unicode.RangeTable"
---@param value? any
---@return boolean
function RangeTable.Check(value) end

---create Go "unicode.RangeTable"
---@param value? any
---@return unicode.RangeTable|any "*unicode.RangeTable"
function RangeTable.New(value) end

---create Go "unicode.RangeTable"
---@param value? table|any
---@return unicode.RangeTable|any "*unicode.RangeTable"
function RangeTable.NewFromTable(value) end

---create Go "unicode.RangeTable"
---@param value? string|any
---@return unicode.RangeTable|any "*unicode.RangeTable"
function RangeTable.NewFromJson(value) end

---create Go "unicode.RangeTable"
---@param value? userdata|any
---@return unicode.RangeTable|any "*unicode.RangeTable"
function RangeTable.NewFromUserData(value) end

---LatinOffset
---int
-- number of entries in R16 with Hi <= MaxLatin1
---@type number|any
RangeTable.LatinOffset = nil

---R16
---[]unicode.Range16
---@type unicode.Range16[]|any
RangeTable.R16 = nil

---R32
---[]unicode.Range32
---@type unicode.Range32[]|any
RangeTable.R32 = nil

-- SpecialCase represents language-specific case mappings such as Turkish.
-- Methods of SpecialCase customize (by overriding) the standard mappings.
---@class unicode.SpecialCase
local SpecialCase = {}
unicode.SpecialCase = SpecialCase

---check Type "unicode.SpecialCase"
---@param value? any
---@return boolean
function SpecialCase.Check(value) end

---create Go "unicode.SpecialCase"
---@param value? any
---@return unicode.SpecialCase|any "unicode.SpecialCase"
function SpecialCase.New(value) end

---create Go "unicode.SpecialCase"
---@param value? table|any
---@return unicode.SpecialCase|any "unicode.SpecialCase"
function SpecialCase.NewFromTable(value) end

---create Go "unicode.SpecialCase"
---@param value? string|any
---@return unicode.SpecialCase|any "unicode.SpecialCase"
function SpecialCase.NewFromJson(value) end

---create Go "unicode.SpecialCase"
---@param value? userdata|any
---@return unicode.SpecialCase|any "unicode.SpecialCase"
function SpecialCase.NewFromUserData(value) end


---ToLower
---func(rune) rune
-- ToLower maps the rune to lower case giving priority to the special mapping.
---@param r number|any "rune"
---@return number|any r1 "rune"
function SpecialCase:ToLower(r) end


---ToTitle
---func(rune) rune
-- ToTitle maps the rune to title case giving priority to the special mapping.
---@param r number|any "rune"
---@return number|any r1 "rune"
function SpecialCase:ToTitle(r) end


---ToUpper
---func(rune) rune
-- ToUpper maps the rune to upper case giving priority to the special mapping.
---@param r number|any "rune"
---@return number|any r1 "rune"
function SpecialCase:ToUpper(r) end


-- In reports whether the rune is a member of one of the ranges.

---In
---func(rune, ...*unicode.RangeTable) bool
-- In reports whether the rune is a member of one of the ranges.
---@param r number|any "rune"
---@param ... unicode.RangeTable|any "[]*unicode.RangeTable"
---@return boolean|any r1 "bool"
function unicode.In(r, ...) end


-- Is reports whether the rune is in the specified table of ranges.

---Is
---func(*unicode.RangeTable, rune) bool
-- Is reports whether the rune is in the specified table of ranges.
---@param rangeTab unicode.RangeTable|any "*unicode.RangeTable"
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.Is(rangeTab, r) end


-- IsControl reports whether the rune is a control character.
-- The [C] ([Other]) Unicode category includes more code points
-- such as surrogates; use [Is](C, r) to test for them.

---IsControl
---func(rune) bool
-- IsControl reports whether the rune is a control character.
-- The [C] ([Other]) Unicode category includes more code points
-- such as surrogates; use [Is](C, r) to test for them.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsControl(r) end


-- IsDigit reports whether the rune is a decimal digit.

---IsDigit
---func(rune) bool
-- IsDigit reports whether the rune is a decimal digit.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsDigit(r) end


-- IsGraphic reports whether the rune is defined as a Graphic by Unicode.
-- Such characters include letters, marks, numbers, punctuation, symbols, and
-- spaces, from categories [L], [M], [N], [P], [S], [Zs].

---IsGraphic
---func(rune) bool
-- IsGraphic reports whether the rune is defined as a Graphic by Unicode.
-- Such characters include letters, marks, numbers, punctuation, symbols, and
-- spaces, from categories [L], [M], [N], [P], [S], [Zs].
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsGraphic(r) end


-- IsLetter reports whether the rune is a letter (category [L]).

---IsLetter
---func(rune) bool
-- IsLetter reports whether the rune is a letter (category [L]).
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsLetter(r) end


-- IsLower reports whether the rune is a lower case letter.

---IsLower
---func(rune) bool
-- IsLower reports whether the rune is a lower case letter.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsLower(r) end


-- IsMark reports whether the rune is a mark character (category [M]).

---IsMark
---func(rune) bool
-- IsMark reports whether the rune is a mark character (category [M]).
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsMark(r) end


-- IsNumber reports whether the rune is a number (category [N]).

---IsNumber
---func(rune) bool
-- IsNumber reports whether the rune is a number (category [N]).
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsNumber(r) end


-- IsOneOf reports whether the rune is a member of one of the ranges.
-- The function "In" provides a nicer signature and should be used in preference to IsOneOf.

---IsOneOf
---func([]*unicode.RangeTable, rune) bool
-- IsOneOf reports whether the rune is a member of one of the ranges.
-- The function "In" provides a nicer signature and should be used in preference to IsOneOf.
---@param ranges unicode.RangeTable[]|any "[]*unicode.RangeTable"
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsOneOf(ranges, r) end


-- IsPrint reports whether the rune is defined as printable by Go. Such
-- characters include letters, marks, numbers, punctuation, symbols, and the
-- ASCII space character, from categories [L], [M], [N], [P], [S] and the ASCII space
-- character. This categorization is the same as [IsGraphic] except that the
-- only spacing character is ASCII space, U+0020.

---IsPrint
---func(rune) bool
-- IsPrint reports whether the rune is defined as printable by Go. Such
-- characters include letters, marks, numbers, punctuation, symbols, and the
-- ASCII space character, from categories [L], [M], [N], [P], [S] and the ASCII space
-- character. This categorization is the same as [IsGraphic] except that the
-- only spacing character is ASCII space, U+0020.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsPrint(r) end


-- IsPunct reports whether the rune is a Unicode punctuation character
-- (category [P]).

---IsPunct
---func(rune) bool
-- IsPunct reports whether the rune is a Unicode punctuation character
-- (category [P]).
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsPunct(r) end


-- IsSpace reports whether the rune is a space character as defined
-- by Unicode's White Space property; in the Latin-1 space
-- this is
-- 
-- 	'\t', '\n', '\v', '\f', '\r', ' ', U+0085 (NEL), U+00A0 (NBSP).
-- 
-- Other definitions of spacing characters are set by category
-- Z and property [Pattern_White_Space].

---IsSpace
---func(rune) bool
-- IsSpace reports whether the rune is a space character as defined
-- by Unicode's White Space property; in the Latin-1 space
-- this is
-- 
-- 	'\t', '\n', '\v', '\f', '\r', ' ', U+0085 (NEL), U+00A0 (NBSP).
-- 
-- Other definitions of spacing characters are set by category
-- Z and property [Pattern_White_Space].
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsSpace(r) end


-- IsSymbol reports whether the rune is a symbolic character.

---IsSymbol
---func(rune) bool
-- IsSymbol reports whether the rune is a symbolic character.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsSymbol(r) end


-- IsTitle reports whether the rune is a title case letter.

---IsTitle
---func(rune) bool
-- IsTitle reports whether the rune is a title case letter.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsTitle(r) end


-- IsUpper reports whether the rune is an upper case letter.

---IsUpper
---func(rune) bool
-- IsUpper reports whether the rune is an upper case letter.
---@param r number|any "rune"
---@return boolean|any r1 "bool"
function unicode.IsUpper(r) end


-- SimpleFold iterates over Unicode code points equivalent under
-- the Unicode-defined simple case folding. Among the code points
-- equivalent to rune (including rune itself), SimpleFold returns the
-- smallest rune > r if one exists, or else the smallest rune >= 0.
-- If r is not a valid Unicode code point, SimpleFold(r) returns r.
-- 
-- For example:
-- 
-- 	SimpleFold('A') = 'a'
-- 	SimpleFold('a') = 'A'
-- 
-- 	SimpleFold('K') = 'k'
-- 	SimpleFold('k') = '\u212A' (Kelvin symbol, K)
-- 	SimpleFold('\u212A') = 'K'
-- 
-- 	SimpleFold('1') = '1'
-- 
-- 	SimpleFold(-2) = -2

---SimpleFold
---func(rune) rune
-- SimpleFold iterates over Unicode code points equivalent under
-- the Unicode-defined simple case folding. Among the code points
-- equivalent to rune (including rune itself), SimpleFold returns the
-- smallest rune > r if one exists, or else the smallest rune >= 0.
-- If r is not a valid Unicode code point, SimpleFold(r) returns r.
-- 
-- For example:
-- 
-- 	SimpleFold('A') = 'a'
-- 	SimpleFold('a') = 'A'
-- 
-- 	SimpleFold('K') = 'k'
-- 	SimpleFold('k') = '\u212A' (Kelvin symbol, K)
-- 	SimpleFold('\u212A') = 'K'
-- 
-- 	SimpleFold('1') = '1'
-- 
-- 	SimpleFold(-2) = -2
---@param r number|any "rune"
---@return number|any r1 "rune"
function unicode.SimpleFold(r) end


-- To maps the rune to the specified case: [UpperCase], [LowerCase], or [TitleCase].

---To
---func(int, rune) rune
-- To maps the rune to the specified case: [UpperCase], [LowerCase], or [TitleCase].
---@param _case number|any "int"
---@param r number|any "rune"
---@return number|any r1 "rune"
function unicode.To(_case, r) end


-- ToLower maps the rune to lower case.

---ToLower
---func(rune) rune
-- ToLower maps the rune to lower case.
---@param r number|any "rune"
---@return number|any r1 "rune"
function unicode.ToLower(r) end


-- ToTitle maps the rune to title case.

---ToTitle
---func(rune) rune
-- ToTitle maps the rune to title case.
---@param r number|any "rune"
---@return number|any r1 "rune"
function unicode.ToTitle(r) end


-- ToUpper maps the rune to upper case.

---ToUpper
---func(rune) rune
-- ToUpper maps the rune to upper case.
---@param r number|any "rune"
---@return number|any r1 "rune"
function unicode.ToUpper(r) end


---ASCII_Hex_Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.ASCII_Hex_Digit = nil

---Adlam
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Adlam = nil

---Ahom
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ahom = nil

---Anatolian_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Anatolian_Hieroglyphs = nil

---Arabic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Arabic = nil

---Armenian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Armenian = nil

---Avestan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Avestan = nil

---AzeriCase
---unicode.SpecialCase
---@type unicode.SpecialCase|any
unicode.AzeriCase = nil

---Balinese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Balinese = nil

---Bamum
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bamum = nil

---Bassa_Vah
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bassa_Vah = nil

---Batak
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Batak = nil

---Bengali
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bengali = nil

---Bhaiksuki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bhaiksuki = nil

---Bidi_Control
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bidi_Control = nil

---Bopomofo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Bopomofo = nil

---Brahmi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Brahmi = nil

---Braille
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Braille = nil

---Buginese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Buginese = nil

---Buhid
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Buhid = nil

---C
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.C = nil

---Canadian_Aboriginal
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Canadian_Aboriginal = nil

---Carian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Carian = nil

---CaseRanges
---[]unicode.CaseRange
-- CaseRanges is the table describing case mappings for all letters with
-- non-self mappings.
---@type unicode.CaseRange[]|any
unicode.CaseRanges = nil

---Categories
---map[string]*unicode.RangeTable
-- Categories is the set of Unicode category tables.
---@type table|any
unicode.Categories = nil

---Caucasian_Albanian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Caucasian_Albanian = nil

---Cc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cc = nil

---Cf
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cf = nil

---Chakma
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Chakma = nil

---Cham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cham = nil

---Cherokee
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cherokee = nil

---Chorasmian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Chorasmian = nil

---Co
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Co = nil

---Common
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Common = nil

---Coptic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Coptic = nil

---Cs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cs = nil

---Cuneiform
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cuneiform = nil

---Cypriot
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cypriot = nil

---Cypro_Minoan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cypro_Minoan = nil

---Cyrillic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Cyrillic = nil

---Dash
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Dash = nil

---Deprecated
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Deprecated = nil

---Deseret
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Deseret = nil

---Devanagari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Devanagari = nil

---Diacritic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Diacritic = nil

---Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Digit = nil

---Dives_Akuru
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Dives_Akuru = nil

---Dogra
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Dogra = nil

---Duployan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Duployan = nil

---Egyptian_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Egyptian_Hieroglyphs = nil

---Elbasan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Elbasan = nil

---Elymaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Elymaic = nil

---Ethiopic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ethiopic = nil

---Extender
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Extender = nil

---FoldCategory
---map[string]*unicode.RangeTable
-- FoldCategory maps a category name to a table of
-- code points outside the category that are equivalent under
-- simple case folding to code points inside the category.
-- If there is no entry for a category name, there are no such points.
---@type table|any
unicode.FoldCategory = nil

---FoldScript
---map[string]*unicode.RangeTable
-- FoldScript maps a script name to a table of
-- code points outside the script that are equivalent under
-- simple case folding to code points inside the script.
-- If there is no entry for a script name, there are no such points.
---@type table|any
unicode.FoldScript = nil

---Georgian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Georgian = nil

---Glagolitic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Glagolitic = nil

---Gothic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Gothic = nil

---Grantha
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Grantha = nil

---GraphicRanges
---[]*unicode.RangeTable
-- GraphicRanges defines the set of graphic characters according to Unicode.
---@type unicode.RangeTable[]|any
unicode.GraphicRanges = nil

---Greek
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Greek = nil

---Gujarati
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Gujarati = nil

---Gunjala_Gondi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Gunjala_Gondi = nil

---Gurmukhi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Gurmukhi = nil

---Han
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Han = nil

---Hangul
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hangul = nil

---Hanifi_Rohingya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hanifi_Rohingya = nil

---Hanunoo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hanunoo = nil

---Hatran
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hatran = nil

---Hebrew
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hebrew = nil

---Hex_Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hex_Digit = nil

---Hiragana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hiragana = nil

---Hyphen
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Hyphen = nil

---IDS_Binary_Operator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.IDS_Binary_Operator = nil

---IDS_Trinary_Operator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.IDS_Trinary_Operator = nil

---Ideographic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ideographic = nil

---Imperial_Aramaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Imperial_Aramaic = nil

---Inherited
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Inherited = nil

---Inscriptional_Pahlavi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Inscriptional_Pahlavi = nil

---Inscriptional_Parthian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Inscriptional_Parthian = nil

---Javanese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Javanese = nil

---Join_Control
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Join_Control = nil

---Kaithi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Kaithi = nil

---Kannada
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Kannada = nil

---Katakana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Katakana = nil

---Kawi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Kawi = nil

---Kayah_Li
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Kayah_Li = nil

---Kharoshthi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Kharoshthi = nil

---Khitan_Small_Script
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Khitan_Small_Script = nil

---Khmer
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Khmer = nil

---Khojki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Khojki = nil

---Khudawadi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Khudawadi = nil

---L
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.L = nil

---Lao
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lao = nil

---Latin
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Latin = nil

---Lepcha
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lepcha = nil

---Letter
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Letter = nil

---Limbu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Limbu = nil

---Linear_A
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Linear_A = nil

---Linear_B
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Linear_B = nil

---Lisu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lisu = nil

---Ll
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ll = nil

---Lm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lm = nil

---Lo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lo = nil

---Logical_Order_Exception
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Logical_Order_Exception = nil

---Lower
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lower = nil

---Lt
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lt = nil

---Lu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lu = nil

---Lycian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lycian = nil

---Lydian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Lydian = nil

---M
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.M = nil

---Mahajani
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mahajani = nil

---Makasar
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Makasar = nil

---Malayalam
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Malayalam = nil

---Mandaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mandaic = nil

---Manichaean
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Manichaean = nil

---Marchen
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Marchen = nil

---Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mark = nil

---Masaram_Gondi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Masaram_Gondi = nil

---Mc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mc = nil

---Me
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Me = nil

---Medefaidrin
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Medefaidrin = nil

---Meetei_Mayek
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Meetei_Mayek = nil

---Mende_Kikakui
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mende_Kikakui = nil

---Meroitic_Cursive
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Meroitic_Cursive = nil

---Meroitic_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Meroitic_Hieroglyphs = nil

---Miao
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Miao = nil

---Mn
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mn = nil

---Modi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Modi = nil

---Mongolian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mongolian = nil

---Mro
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Mro = nil

---Multani
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Multani = nil

---Myanmar
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Myanmar = nil

---N
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.N = nil

---Nabataean
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nabataean = nil

---Nag_Mundari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nag_Mundari = nil

---Nandinagari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nandinagari = nil

---Nd
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nd = nil

---New_Tai_Lue
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.New_Tai_Lue = nil

---Newa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Newa = nil

---Nko
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nko = nil

---Nl
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nl = nil

---No
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.No = nil

---Noncharacter_Code_Point
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Noncharacter_Code_Point = nil

---Number
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Number = nil

---Nushu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nushu = nil

---Nyiakeng_Puachue_Hmong
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Nyiakeng_Puachue_Hmong = nil

---Ogham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ogham = nil

---Ol_Chiki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ol_Chiki = nil

---Old_Hungarian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Hungarian = nil

---Old_Italic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Italic = nil

---Old_North_Arabian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_North_Arabian = nil

---Old_Permic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Permic = nil

---Old_Persian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Persian = nil

---Old_Sogdian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Sogdian = nil

---Old_South_Arabian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_South_Arabian = nil

---Old_Turkic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Turkic = nil

---Old_Uyghur
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Old_Uyghur = nil

---Oriya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Oriya = nil

---Osage
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Osage = nil

---Osmanya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Osmanya = nil

---Other
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other = nil

---Other_Alphabetic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Alphabetic = nil

---Other_Default_Ignorable_Code_Point
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Default_Ignorable_Code_Point = nil

---Other_Grapheme_Extend
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Grapheme_Extend = nil

---Other_ID_Continue
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_ID_Continue = nil

---Other_ID_Start
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_ID_Start = nil

---Other_Lowercase
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Lowercase = nil

---Other_Math
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Math = nil

---Other_Uppercase
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Other_Uppercase = nil

---P
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.P = nil

---Pahawh_Hmong
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pahawh_Hmong = nil

---Palmyrene
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Palmyrene = nil

---Pattern_Syntax
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pattern_Syntax = nil

---Pattern_White_Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pattern_White_Space = nil

---Pau_Cin_Hau
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pau_Cin_Hau = nil

---Pc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pc = nil

---Pd
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pd = nil

---Pe
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pe = nil

---Pf
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pf = nil

---Phags_Pa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Phags_Pa = nil

---Phoenician
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Phoenician = nil

---Pi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Pi = nil

---Po
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Po = nil

---Prepended_Concatenation_Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Prepended_Concatenation_Mark = nil

---PrintRanges
---[]*unicode.RangeTable
-- PrintRanges defines the set of printable characters according to Go.
-- ASCII space, U+0020, is handled separately.
---@type unicode.RangeTable[]|any
unicode.PrintRanges = nil

---Properties
---map[string]*unicode.RangeTable
-- Properties is the set of Unicode property tables.
---@type table|any
unicode.Properties = nil

---Ps
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ps = nil

---Psalter_Pahlavi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Psalter_Pahlavi = nil

---Punct
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Punct = nil

---Quotation_Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Quotation_Mark = nil

---Radical
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Radical = nil

---Regional_Indicator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Regional_Indicator = nil

---Rejang
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Rejang = nil

---Runic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Runic = nil

---S
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.S = nil

---STerm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.STerm = nil

---Samaritan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Samaritan = nil

---Saurashtra
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Saurashtra = nil

---Sc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sc = nil

---Scripts
---map[string]*unicode.RangeTable
-- Scripts is the set of Unicode script tables.
---@type table|any
unicode.Scripts = nil

---Sentence_Terminal
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sentence_Terminal = nil

---Sharada
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sharada = nil

---Shavian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Shavian = nil

---Siddham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Siddham = nil

---SignWriting
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.SignWriting = nil

---Sinhala
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sinhala = nil

---Sk
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sk = nil

---Sm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sm = nil

---So
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.So = nil

---Soft_Dotted
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Soft_Dotted = nil

---Sogdian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sogdian = nil

---Sora_Sompeng
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sora_Sompeng = nil

---Soyombo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Soyombo = nil

---Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Space = nil

---Sundanese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Sundanese = nil

---Syloti_Nagri
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Syloti_Nagri = nil

---Symbol
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Symbol = nil

---Syriac
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Syriac = nil

---Tagalog
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tagalog = nil

---Tagbanwa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tagbanwa = nil

---Tai_Le
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tai_Le = nil

---Tai_Tham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tai_Tham = nil

---Tai_Viet
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tai_Viet = nil

---Takri
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Takri = nil

---Tamil
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tamil = nil

---Tangsa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tangsa = nil

---Tangut
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tangut = nil

---Telugu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Telugu = nil

---Terminal_Punctuation
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Terminal_Punctuation = nil

---Thaana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Thaana = nil

---Thai
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Thai = nil

---Tibetan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tibetan = nil

---Tifinagh
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tifinagh = nil

---Tirhuta
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Tirhuta = nil

---Title
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Title = nil

---Toto
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Toto = nil

---TurkishCase
---unicode.SpecialCase
---@type unicode.SpecialCase|any
unicode.TurkishCase = nil

---Ugaritic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Ugaritic = nil

---Unified_Ideograph
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Unified_Ideograph = nil

---Upper
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Upper = nil

---Vai
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Vai = nil

---Variation_Selector
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Variation_Selector = nil

---Vithkuqi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Vithkuqi = nil

---Wancho
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Wancho = nil

---Warang_Citi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Warang_Citi = nil

---White_Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.White_Space = nil

---Yezidi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Yezidi = nil

---Yi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Yi = nil

---Z
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Z = nil

---Zanabazar_Square
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Zanabazar_Square = nil

---Zl
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Zl = nil

---Zp
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Zp = nil

---Zs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable|any
unicode.Zs = nil

---LowerCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number|any
unicode.LowerCase = nil

---MaxASCII
---untyped rune
---@type number|any
unicode.MaxASCII = nil

---MaxCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number|any
unicode.MaxCase = nil

---MaxLatin1
---untyped rune
---@type number|any
unicode.MaxLatin1 = nil

---MaxRune
---untyped rune
---@type number|any
unicode.MaxRune = nil

---ReplacementChar
---untyped rune
---@type number|any
unicode.ReplacementChar = nil

---TitleCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number|any
unicode.TitleCase = nil

---UpperCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number|any
unicode.UpperCase = nil

---UpperLower
---untyped rune
-- If the Delta field of a [CaseRange] is UpperLower, it means
-- this CaseRange represents a sequence of the form (say)
-- [Upper] [Lower] [Upper] [Lower].
---@type number|any
unicode.UpperLower = nil

---Version
---untyped string
-- Version is the Unicode edition from which the tables are derived.
---@type string|any
unicode.Version = nil


return unicode