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

---create Go unicode.CaseRange
---@param value? any
---@return unicode.CaseRange "CaseRange" 
function CaseRange.New(value) end

---create Go unicode.CaseRange
---@param value? table
---@return unicode.CaseRange "CaseRange" 
function CaseRange.NewFromTable(value) end

---create Go unicode.CaseRange
---@param value? string
---@return unicode.CaseRange "CaseRange" 
function CaseRange.NewFromJson(value) end

---create Go unicode.CaseRange
---@param value? userdata
---@return unicode.CaseRange "CaseRange" 
function CaseRange.NewFromUserData(value) end

---Lo
---uint32
---@type number
CaseRange.Lo = nil

---Hi
---uint32
---@type number
CaseRange.Hi = nil

---Delta
---unicode.d
---@type unicode.d
CaseRange.Delta = nil


-- Range16 represents of a range of 16-bit Unicode code points. The range runs from Lo to Hi
-- inclusive and has the specified stride.
---@class unicode.Range16
local Range16 = {}
unicode.Range16 = Range16

---create Go unicode.Range16
---@param value? any
---@return unicode.Range16 "Range16" 
function Range16.New(value) end

---create Go unicode.Range16
---@param value? table
---@return unicode.Range16 "Range16" 
function Range16.NewFromTable(value) end

---create Go unicode.Range16
---@param value? string
---@return unicode.Range16 "Range16" 
function Range16.NewFromJson(value) end

---create Go unicode.Range16
---@param value? userdata
---@return unicode.Range16 "Range16" 
function Range16.NewFromUserData(value) end

---Lo
---uint16
---@type number
Range16.Lo = nil

---Hi
---uint16
---@type number
Range16.Hi = nil

---Stride
---uint16
---@type number
Range16.Stride = nil


-- Range32 represents of a range of Unicode code points and is used when one or
-- more of the values will not fit in 16 bits. The range runs from Lo to Hi
-- inclusive and has the specified stride. Lo and Hi must always be >= 1<<16.
---@class unicode.Range32
local Range32 = {}
unicode.Range32 = Range32

---create Go unicode.Range32
---@param value? any
---@return unicode.Range32 "Range32" 
function Range32.New(value) end

---create Go unicode.Range32
---@param value? table
---@return unicode.Range32 "Range32" 
function Range32.NewFromTable(value) end

---create Go unicode.Range32
---@param value? string
---@return unicode.Range32 "Range32" 
function Range32.NewFromJson(value) end

---create Go unicode.Range32
---@param value? userdata
---@return unicode.Range32 "Range32" 
function Range32.NewFromUserData(value) end

---Lo
---uint32
---@type number
Range32.Lo = nil

---Hi
---uint32
---@type number
Range32.Hi = nil

---Stride
---uint32
---@type number
Range32.Stride = nil


-- RangeTable defines a set of Unicode code points by listing the ranges of
-- code points within the set. The ranges are listed in two slices
-- to save space: a slice of 16-bit ranges and a slice of 32-bit ranges.
-- The two slices must be in sorted order and non-overlapping.
-- Also, R32 should contain only values >= 0x10000 (1<<16).
---@class unicode.RangeTable
local RangeTable = {}
unicode.RangeTable = RangeTable

---create Go unicode.RangeTable
---@param value? any
---@return unicode.RangeTable "RangeTable" 
function RangeTable.New(value) end

---create Go unicode.RangeTable
---@param value? table
---@return unicode.RangeTable "RangeTable" 
function RangeTable.NewFromTable(value) end

---create Go unicode.RangeTable
---@param value? string
---@return unicode.RangeTable "RangeTable" 
function RangeTable.NewFromJson(value) end

---create Go unicode.RangeTable
---@param value? userdata
---@return unicode.RangeTable "RangeTable" 
function RangeTable.NewFromUserData(value) end

---R16
---[]unicode.Range16
---@type unicode.Range16[]
RangeTable.R16 = nil

---R32
---[]unicode.Range32
---@type unicode.Range32[]
RangeTable.R32 = nil

---LatinOffset
---int
-- number of entries in R16 with Hi <= MaxLatin1
---@type number
RangeTable.LatinOffset = nil


-- SpecialCase represents language-specific case mappings such as Turkish.
-- Methods of SpecialCase customize (by overriding) the standard mappings.
---@class unicode.SpecialCase
local SpecialCase = {}
unicode.SpecialCase = SpecialCase

---create Go unicode.SpecialCase
---@param value? any
---@return unicode.SpecialCase "SpecialCase" 
function SpecialCase.New(value) end

---create Go unicode.SpecialCase
---@param value? table
---@return unicode.SpecialCase "SpecialCase" 
function SpecialCase.NewFromTable(value) end

---create Go unicode.SpecialCase
---@param value? string
---@return unicode.SpecialCase "SpecialCase" 
function SpecialCase.NewFromJson(value) end

---create Go unicode.SpecialCase
---@param value? userdata
---@return unicode.SpecialCase "SpecialCase" 
function SpecialCase.NewFromUserData(value) end


---ToUpper
---func(rune) rune
-- ToUpper maps the rune to upper case giving priority to the special mapping.
---@param r number "rune"
---@return number r1 "rune"
function SpecialCase:ToUpper(r) end


---ToTitle
---func(rune) rune
-- ToTitle maps the rune to title case giving priority to the special mapping.
---@param r number "rune"
---@return number r1 "rune"
function SpecialCase:ToTitle(r) end


---ToLower
---func(rune) rune
-- ToLower maps the rune to lower case giving priority to the special mapping.
---@param r number "rune"
---@return number r1 "rune"
function SpecialCase:ToLower(r) end


-- In reports whether the rune is a member of one of the ranges.

---In
---func(rune, ...*unicode.RangeTable) bool
-- In reports whether the rune is a member of one of the ranges.
---@param r number "rune"
---@param ... unicode.RangeTable "[]*unicode.RangeTable"
---@return boolean r1 "bool"
function unicode.In(r, ...) end


-- Is reports whether the rune is in the specified table of ranges.

---Is
---func(*unicode.RangeTable, rune) bool
-- Is reports whether the rune is in the specified table of ranges.
---@param rangeTab unicode.RangeTable "*unicode.RangeTable"
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.Is(rangeTab, r) end


-- IsControl reports whether the rune is a control character.
-- The [C] ([Other]) Unicode category includes more code points
-- such as surrogates; use [Is](C, r) to test for them.

---IsControl
---func(rune) bool
-- IsControl reports whether the rune is a control character.
-- The [C] ([Other]) Unicode category includes more code points
-- such as surrogates; use [Is](C, r) to test for them.
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsControl(r) end


-- IsDigit reports whether the rune is a decimal digit.

---IsDigit
---func(rune) bool
-- IsDigit reports whether the rune is a decimal digit.
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsDigit(r) end


-- IsGraphic reports whether the rune is defined as a Graphic by Unicode.
-- Such characters include letters, marks, numbers, punctuation, symbols, and
-- spaces, from categories [L], [M], [N], [P], [S], [Zs].

---IsGraphic
---func(rune) bool
-- IsGraphic reports whether the rune is defined as a Graphic by Unicode.
-- Such characters include letters, marks, numbers, punctuation, symbols, and
-- spaces, from categories [L], [M], [N], [P], [S], [Zs].
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsGraphic(r) end


-- IsLetter reports whether the rune is a letter (category [L]).

---IsLetter
---func(rune) bool
-- IsLetter reports whether the rune is a letter (category [L]).
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsLetter(r) end


-- IsLower reports whether the rune is a lower case letter.

---IsLower
---func(rune) bool
-- IsLower reports whether the rune is a lower case letter.
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsLower(r) end


-- IsMark reports whether the rune is a mark character (category [M]).

---IsMark
---func(rune) bool
-- IsMark reports whether the rune is a mark character (category [M]).
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsMark(r) end


-- IsNumber reports whether the rune is a number (category [N]).

---IsNumber
---func(rune) bool
-- IsNumber reports whether the rune is a number (category [N]).
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsNumber(r) end


-- IsOneOf reports whether the rune is a member of one of the ranges.
-- The function "In" provides a nicer signature and should be used in preference to IsOneOf.

---IsOneOf
---func([]*unicode.RangeTable, rune) bool
-- IsOneOf reports whether the rune is a member of one of the ranges.
-- The function "In" provides a nicer signature and should be used in preference to IsOneOf.
---@param ranges unicode.RangeTable[] "[]*unicode.RangeTable"
---@param r number "rune"
---@return boolean r1 "bool"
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
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsPrint(r) end


-- IsPunct reports whether the rune is a Unicode punctuation character
-- (category [P]).

---IsPunct
---func(rune) bool
-- IsPunct reports whether the rune is a Unicode punctuation character
-- (category [P]).
---@param r number "rune"
---@return boolean r1 "bool"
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
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsSpace(r) end


-- IsSymbol reports whether the rune is a symbolic character.

---IsSymbol
---func(rune) bool
-- IsSymbol reports whether the rune is a symbolic character.
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsSymbol(r) end


-- IsTitle reports whether the rune is a title case letter.

---IsTitle
---func(rune) bool
-- IsTitle reports whether the rune is a title case letter.
---@param r number "rune"
---@return boolean r1 "bool"
function unicode.IsTitle(r) end


-- IsUpper reports whether the rune is an upper case letter.

---IsUpper
---func(rune) bool
-- IsUpper reports whether the rune is an upper case letter.
---@param r number "rune"
---@return boolean r1 "bool"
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
---@param r number "rune"
---@return number r1 "rune"
function unicode.SimpleFold(r) end


-- To maps the rune to the specified case: [UpperCase], [LowerCase], or [TitleCase].

---To
---func(int, rune) rune
-- To maps the rune to the specified case: [UpperCase], [LowerCase], or [TitleCase].
---@param _case number "int"
---@param r number "rune"
---@return number r1 "rune"
function unicode.To(_case, r) end


-- ToLower maps the rune to lower case.

---ToLower
---func(rune) rune
-- ToLower maps the rune to lower case.
---@param r number "rune"
---@return number r1 "rune"
function unicode.ToLower(r) end


-- ToTitle maps the rune to title case.

---ToTitle
---func(rune) rune
-- ToTitle maps the rune to title case.
---@param r number "rune"
---@return number r1 "rune"
function unicode.ToTitle(r) end


-- ToUpper maps the rune to upper case.

---ToUpper
---func(rune) rune
-- ToUpper maps the rune to upper case.
---@param r number "rune"
---@return number r1 "rune"
function unicode.ToUpper(r) end


---ASCII_Hex_Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.ASCII_Hex_Digit = nil

---Adlam
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Adlam = nil

---Ahom
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ahom = nil

---Anatolian_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Anatolian_Hieroglyphs = nil

---Arabic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Arabic = nil

---Armenian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Armenian = nil

---Avestan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Avestan = nil

---AzeriCase
---unicode.SpecialCase
---@type unicode.SpecialCase
unicode.AzeriCase = nil

---Balinese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Balinese = nil

---Bamum
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bamum = nil

---Bassa_Vah
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bassa_Vah = nil

---Batak
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Batak = nil

---Bengali
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bengali = nil

---Bhaiksuki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bhaiksuki = nil

---Bidi_Control
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bidi_Control = nil

---Bopomofo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Bopomofo = nil

---Brahmi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Brahmi = nil

---Braille
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Braille = nil

---Buginese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Buginese = nil

---Buhid
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Buhid = nil

---C
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.C = nil

---Canadian_Aboriginal
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Canadian_Aboriginal = nil

---Carian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Carian = nil

---CaseRanges
---[]unicode.CaseRange
-- CaseRanges is the table describing case mappings for all letters with
-- non-self mappings.
---@type unicode.CaseRange[]
unicode.CaseRanges = nil

---Categories
---map[string]*unicode.RangeTable
-- Categories is the set of Unicode category tables.
---@type table
unicode.Categories = nil

---Caucasian_Albanian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Caucasian_Albanian = nil

---Cc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cc = nil

---Cf
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cf = nil

---Chakma
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Chakma = nil

---Cham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cham = nil

---Cherokee
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cherokee = nil

---Chorasmian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Chorasmian = nil

---Co
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Co = nil

---Common
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Common = nil

---Coptic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Coptic = nil

---Cs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cs = nil

---Cuneiform
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cuneiform = nil

---Cypriot
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cypriot = nil

---Cypro_Minoan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cypro_Minoan = nil

---Cyrillic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Cyrillic = nil

---Dash
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Dash = nil

---Deprecated
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Deprecated = nil

---Deseret
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Deseret = nil

---Devanagari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Devanagari = nil

---Diacritic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Diacritic = nil

---Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Digit = nil

---Dives_Akuru
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Dives_Akuru = nil

---Dogra
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Dogra = nil

---Duployan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Duployan = nil

---Egyptian_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Egyptian_Hieroglyphs = nil

---Elbasan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Elbasan = nil

---Elymaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Elymaic = nil

---Ethiopic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ethiopic = nil

---Extender
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Extender = nil

---FoldCategory
---map[string]*unicode.RangeTable
-- FoldCategory maps a category name to a table of
-- code points outside the category that are equivalent under
-- simple case folding to code points inside the category.
-- If there is no entry for a category name, there are no such points.
---@type table
unicode.FoldCategory = nil

---FoldScript
---map[string]*unicode.RangeTable
-- FoldScript maps a script name to a table of
-- code points outside the script that are equivalent under
-- simple case folding to code points inside the script.
-- If there is no entry for a script name, there are no such points.
---@type table
unicode.FoldScript = nil

---Georgian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Georgian = nil

---Glagolitic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Glagolitic = nil

---Gothic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Gothic = nil

---Grantha
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Grantha = nil

---GraphicRanges
---[]*unicode.RangeTable
-- GraphicRanges defines the set of graphic characters according to Unicode.
---@type unicode.RangeTable[]
unicode.GraphicRanges = nil

---Greek
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Greek = nil

---Gujarati
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Gujarati = nil

---Gunjala_Gondi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Gunjala_Gondi = nil

---Gurmukhi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Gurmukhi = nil

---Han
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Han = nil

---Hangul
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hangul = nil

---Hanifi_Rohingya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hanifi_Rohingya = nil

---Hanunoo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hanunoo = nil

---Hatran
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hatran = nil

---Hebrew
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hebrew = nil

---Hex_Digit
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hex_Digit = nil

---Hiragana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hiragana = nil

---Hyphen
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Hyphen = nil

---IDS_Binary_Operator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.IDS_Binary_Operator = nil

---IDS_Trinary_Operator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.IDS_Trinary_Operator = nil

---Ideographic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ideographic = nil

---Imperial_Aramaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Imperial_Aramaic = nil

---Inherited
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Inherited = nil

---Inscriptional_Pahlavi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Inscriptional_Pahlavi = nil

---Inscriptional_Parthian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Inscriptional_Parthian = nil

---Javanese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Javanese = nil

---Join_Control
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Join_Control = nil

---Kaithi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Kaithi = nil

---Kannada
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Kannada = nil

---Katakana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Katakana = nil

---Kawi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Kawi = nil

---Kayah_Li
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Kayah_Li = nil

---Kharoshthi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Kharoshthi = nil

---Khitan_Small_Script
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Khitan_Small_Script = nil

---Khmer
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Khmer = nil

---Khojki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Khojki = nil

---Khudawadi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Khudawadi = nil

---L
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.L = nil

---Lao
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lao = nil

---Latin
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Latin = nil

---Lepcha
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lepcha = nil

---Letter
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Letter = nil

---Limbu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Limbu = nil

---Linear_A
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Linear_A = nil

---Linear_B
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Linear_B = nil

---Lisu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lisu = nil

---Ll
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ll = nil

---Lm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lm = nil

---Lo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lo = nil

---Logical_Order_Exception
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Logical_Order_Exception = nil

---Lower
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lower = nil

---Lt
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lt = nil

---Lu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lu = nil

---Lycian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lycian = nil

---Lydian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Lydian = nil

---M
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.M = nil

---Mahajani
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mahajani = nil

---Makasar
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Makasar = nil

---Malayalam
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Malayalam = nil

---Mandaic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mandaic = nil

---Manichaean
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Manichaean = nil

---Marchen
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Marchen = nil

---Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mark = nil

---Masaram_Gondi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Masaram_Gondi = nil

---Mc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mc = nil

---Me
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Me = nil

---Medefaidrin
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Medefaidrin = nil

---Meetei_Mayek
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Meetei_Mayek = nil

---Mende_Kikakui
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mende_Kikakui = nil

---Meroitic_Cursive
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Meroitic_Cursive = nil

---Meroitic_Hieroglyphs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Meroitic_Hieroglyphs = nil

---Miao
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Miao = nil

---Mn
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mn = nil

---Modi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Modi = nil

---Mongolian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mongolian = nil

---Mro
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Mro = nil

---Multani
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Multani = nil

---Myanmar
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Myanmar = nil

---N
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.N = nil

---Nabataean
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nabataean = nil

---Nag_Mundari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nag_Mundari = nil

---Nandinagari
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nandinagari = nil

---Nd
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nd = nil

---New_Tai_Lue
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.New_Tai_Lue = nil

---Newa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Newa = nil

---Nko
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nko = nil

---Nl
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nl = nil

---No
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.No = nil

---Noncharacter_Code_Point
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Noncharacter_Code_Point = nil

---Number
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Number = nil

---Nushu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nushu = nil

---Nyiakeng_Puachue_Hmong
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Nyiakeng_Puachue_Hmong = nil

---Ogham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ogham = nil

---Ol_Chiki
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ol_Chiki = nil

---Old_Hungarian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Hungarian = nil

---Old_Italic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Italic = nil

---Old_North_Arabian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_North_Arabian = nil

---Old_Permic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Permic = nil

---Old_Persian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Persian = nil

---Old_Sogdian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Sogdian = nil

---Old_South_Arabian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_South_Arabian = nil

---Old_Turkic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Turkic = nil

---Old_Uyghur
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Old_Uyghur = nil

---Oriya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Oriya = nil

---Osage
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Osage = nil

---Osmanya
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Osmanya = nil

---Other
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other = nil

---Other_Alphabetic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Alphabetic = nil

---Other_Default_Ignorable_Code_Point
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Default_Ignorable_Code_Point = nil

---Other_Grapheme_Extend
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Grapheme_Extend = nil

---Other_ID_Continue
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_ID_Continue = nil

---Other_ID_Start
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_ID_Start = nil

---Other_Lowercase
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Lowercase = nil

---Other_Math
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Math = nil

---Other_Uppercase
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Other_Uppercase = nil

---P
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.P = nil

---Pahawh_Hmong
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pahawh_Hmong = nil

---Palmyrene
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Palmyrene = nil

---Pattern_Syntax
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pattern_Syntax = nil

---Pattern_White_Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pattern_White_Space = nil

---Pau_Cin_Hau
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pau_Cin_Hau = nil

---Pc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pc = nil

---Pd
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pd = nil

---Pe
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pe = nil

---Pf
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pf = nil

---Phags_Pa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Phags_Pa = nil

---Phoenician
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Phoenician = nil

---Pi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Pi = nil

---Po
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Po = nil

---Prepended_Concatenation_Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Prepended_Concatenation_Mark = nil

---PrintRanges
---[]*unicode.RangeTable
-- PrintRanges defines the set of printable characters according to Go.
-- ASCII space, U+0020, is handled separately.
---@type unicode.RangeTable[]
unicode.PrintRanges = nil

---Properties
---map[string]*unicode.RangeTable
-- Properties is the set of Unicode property tables.
---@type table
unicode.Properties = nil

---Ps
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ps = nil

---Psalter_Pahlavi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Psalter_Pahlavi = nil

---Punct
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Punct = nil

---Quotation_Mark
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Quotation_Mark = nil

---Radical
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Radical = nil

---Regional_Indicator
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Regional_Indicator = nil

---Rejang
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Rejang = nil

---Runic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Runic = nil

---S
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.S = nil

---STerm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.STerm = nil

---Samaritan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Samaritan = nil

---Saurashtra
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Saurashtra = nil

---Sc
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sc = nil

---Scripts
---map[string]*unicode.RangeTable
-- Scripts is the set of Unicode script tables.
---@type table
unicode.Scripts = nil

---Sentence_Terminal
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sentence_Terminal = nil

---Sharada
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sharada = nil

---Shavian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Shavian = nil

---Siddham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Siddham = nil

---SignWriting
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.SignWriting = nil

---Sinhala
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sinhala = nil

---Sk
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sk = nil

---Sm
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sm = nil

---So
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.So = nil

---Soft_Dotted
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Soft_Dotted = nil

---Sogdian
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sogdian = nil

---Sora_Sompeng
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sora_Sompeng = nil

---Soyombo
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Soyombo = nil

---Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Space = nil

---Sundanese
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Sundanese = nil

---Syloti_Nagri
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Syloti_Nagri = nil

---Symbol
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Symbol = nil

---Syriac
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Syriac = nil

---Tagalog
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tagalog = nil

---Tagbanwa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tagbanwa = nil

---Tai_Le
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tai_Le = nil

---Tai_Tham
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tai_Tham = nil

---Tai_Viet
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tai_Viet = nil

---Takri
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Takri = nil

---Tamil
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tamil = nil

---Tangsa
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tangsa = nil

---Tangut
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tangut = nil

---Telugu
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Telugu = nil

---Terminal_Punctuation
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Terminal_Punctuation = nil

---Thaana
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Thaana = nil

---Thai
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Thai = nil

---Tibetan
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tibetan = nil

---Tifinagh
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tifinagh = nil

---Tirhuta
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Tirhuta = nil

---Title
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Title = nil

---Toto
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Toto = nil

---TurkishCase
---unicode.SpecialCase
---@type unicode.SpecialCase
unicode.TurkishCase = nil

---Ugaritic
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Ugaritic = nil

---Unified_Ideograph
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Unified_Ideograph = nil

---Upper
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Upper = nil

---Vai
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Vai = nil

---Variation_Selector
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Variation_Selector = nil

---Vithkuqi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Vithkuqi = nil

---Wancho
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Wancho = nil

---Warang_Citi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Warang_Citi = nil

---White_Space
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.White_Space = nil

---Yezidi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Yezidi = nil

---Yi
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Yi = nil

---Z
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Z = nil

---Zanabazar_Square
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Zanabazar_Square = nil

---Zl
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Zl = nil

---Zp
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Zp = nil

---Zs
---*unicode.RangeTable
-- These variables have type *RangeTable.
---@type unicode.RangeTable
unicode.Zs = nil

---LowerCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number
unicode.LowerCase = nil

---MaxASCII
---untyped rune
---@type number
unicode.MaxASCII = nil

---MaxCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number
unicode.MaxCase = nil

---MaxLatin1
---untyped rune
---@type number
unicode.MaxLatin1 = nil

---MaxRune
---untyped rune
---@type number
unicode.MaxRune = nil

---ReplacementChar
---untyped rune
---@type number
unicode.ReplacementChar = nil

---TitleCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number
unicode.TitleCase = nil

---UpperCase
---untyped int
-- Indices into the Delta arrays inside CaseRanges for case mapping.
---@type number
unicode.UpperCase = nil

---UpperLower
---untyped rune
-- If the Delta field of a [CaseRange] is UpperLower, it means
-- this CaseRange represents a sequence of the form (say)
-- [Upper] [Lower] [Upper] [Lower].
---@type number
unicode.UpperLower = nil

---Version
---untyped string
-- Version is the Unicode edition from which the tables are derived.
---@type string
unicode.Version = nil









return unicode