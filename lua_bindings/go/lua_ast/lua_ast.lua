---@meta

error("DO NOT REQUIRE THIS FILE")


---@class ast
ast = {}

-- An ArrayType node represents an array or slice type.
---@class ast.ArrayType
local ArrayType = {}
ast.ArrayType = ArrayType

---check Type "*ast.ArrayType"
---@param value? any
---@return boolean
function ArrayType.Check(value) end

---create Go "ast.ArrayType"
---@param value? any
---@return ast.ArrayType|any "*ast.ArrayType"
function ArrayType.New(value) end

---create Go "ast.ArrayType"
---@param value? table|any
---@return ast.ArrayType|any "*ast.ArrayType"
function ArrayType.NewFromTable(value) end

---create Go "ast.ArrayType"
---@param value? string|any
---@return ast.ArrayType|any "*ast.ArrayType"
function ArrayType.NewFromJson(value) end

---create Go "ast.ArrayType"
---@param value? userdata|any
---@return ast.ArrayType|any "*ast.ArrayType"
function ArrayType.NewFromUserData(value) end

---Elt
---ast.Expr
-- element type
---@type ast.Expr|any
ArrayType.Elt = nil

---Lbrack
---token.Pos
-- position of "["
---@type number|any
ArrayType.Lbrack = nil

---Len
---ast.Expr
-- Ellipsis node for [...]T array types, nil for slice types
---@type ast.Expr|any
ArrayType.Len = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ArrayType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ArrayType:Pos() end

-- An AssignStmt node represents an assignment or
-- a short variable declaration.
---@class ast.AssignStmt
local AssignStmt = {}
ast.AssignStmt = AssignStmt

---check Type "*ast.AssignStmt"
---@param value? any
---@return boolean
function AssignStmt.Check(value) end

---create Go "ast.AssignStmt"
---@param value? any
---@return ast.AssignStmt|any "*ast.AssignStmt"
function AssignStmt.New(value) end

---create Go "ast.AssignStmt"
---@param value? table|any
---@return ast.AssignStmt|any "*ast.AssignStmt"
function AssignStmt.NewFromTable(value) end

---create Go "ast.AssignStmt"
---@param value? string|any
---@return ast.AssignStmt|any "*ast.AssignStmt"
function AssignStmt.NewFromJson(value) end

---create Go "ast.AssignStmt"
---@param value? userdata|any
---@return ast.AssignStmt|any "*ast.AssignStmt"
function AssignStmt.NewFromUserData(value) end

---Lhs
---[]ast.Expr
---@type ast.Expr[]|any
AssignStmt.Lhs = nil

---Rhs
---[]ast.Expr
---@type ast.Expr[]|any
AssignStmt.Rhs = nil

---Tok
---token.Token
-- assignment token, DEFINE
---@type number|any
AssignStmt.Tok = nil

---TokPos
---token.Pos
-- position of Tok
---@type number|any
AssignStmt.TokPos = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function AssignStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function AssignStmt:Pos() end

-- A BadDecl node is a placeholder for a declaration containing
-- syntax errors for which a correct declaration node cannot be
-- created.
---@class ast.BadDecl
local BadDecl = {}
ast.BadDecl = BadDecl

---check Type "*ast.BadDecl"
---@param value? any
---@return boolean
function BadDecl.Check(value) end

---create Go "ast.BadDecl"
---@param value? any
---@return ast.BadDecl|any "*ast.BadDecl"
function BadDecl.New(value) end

---create Go "ast.BadDecl"
---@param value? table|any
---@return ast.BadDecl|any "*ast.BadDecl"
function BadDecl.NewFromTable(value) end

---create Go "ast.BadDecl"
---@param value? string|any
---@return ast.BadDecl|any "*ast.BadDecl"
function BadDecl.NewFromJson(value) end

---create Go "ast.BadDecl"
---@param value? userdata|any
---@return ast.BadDecl|any "*ast.BadDecl"
function BadDecl.NewFromUserData(value) end

---From
---token.Pos
-- position range of bad declaration
---@type number|any
BadDecl.From = nil

---To
---token.Pos
-- position range of bad declaration
---@type number|any
BadDecl.To = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadDecl:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadDecl:Pos() end

-- A BadExpr node is a placeholder for an expression containing
-- syntax errors for which a correct expression node cannot be
-- created.
---@class ast.BadExpr
local BadExpr = {}
ast.BadExpr = BadExpr

---check Type "*ast.BadExpr"
---@param value? any
---@return boolean
function BadExpr.Check(value) end

---create Go "ast.BadExpr"
---@param value? any
---@return ast.BadExpr|any "*ast.BadExpr"
function BadExpr.New(value) end

---create Go "ast.BadExpr"
---@param value? table|any
---@return ast.BadExpr|any "*ast.BadExpr"
function BadExpr.NewFromTable(value) end

---create Go "ast.BadExpr"
---@param value? string|any
---@return ast.BadExpr|any "*ast.BadExpr"
function BadExpr.NewFromJson(value) end

---create Go "ast.BadExpr"
---@param value? userdata|any
---@return ast.BadExpr|any "*ast.BadExpr"
function BadExpr.NewFromUserData(value) end

---From
---token.Pos
-- position range of bad expression
---@type number|any
BadExpr.From = nil

---To
---token.Pos
-- position range of bad expression
---@type number|any
BadExpr.To = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadExpr:Pos() end

-- A BadStmt node is a placeholder for statements containing
-- syntax errors for which no correct statement nodes can be
-- created.
---@class ast.BadStmt
local BadStmt = {}
ast.BadStmt = BadStmt

---check Type "*ast.BadStmt"
---@param value? any
---@return boolean
function BadStmt.Check(value) end

---create Go "ast.BadStmt"
---@param value? any
---@return ast.BadStmt|any "*ast.BadStmt"
function BadStmt.New(value) end

---create Go "ast.BadStmt"
---@param value? table|any
---@return ast.BadStmt|any "*ast.BadStmt"
function BadStmt.NewFromTable(value) end

---create Go "ast.BadStmt"
---@param value? string|any
---@return ast.BadStmt|any "*ast.BadStmt"
function BadStmt.NewFromJson(value) end

---create Go "ast.BadStmt"
---@param value? userdata|any
---@return ast.BadStmt|any "*ast.BadStmt"
function BadStmt.NewFromUserData(value) end

---From
---token.Pos
-- position range of bad statement
---@type number|any
BadStmt.From = nil

---To
---token.Pos
-- position range of bad statement
---@type number|any
BadStmt.To = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BadStmt:Pos() end

-- A BasicLit node represents a literal of basic type.
-- 
-- Note that for the CHAR and STRING kinds, the literal is stored
-- with its quotes. For example, for a double-quoted STRING, the
-- first and the last rune in the Value field will be ". The
-- [strconv.Unquote] and [strconv.UnquoteChar] functions can be
-- used to unquote STRING and CHAR values, respectively.
-- 
-- For raw string literals (Kind == token.STRING && Value[0] == '`'),
-- the Value field contains the string text without carriage returns (\r) that
-- may have been present in the source. Because the end position is
-- computed using len(Value), the position reported by [BasicLit.End] does not match the
-- true source end position for raw string literals containing carriage returns.
---@class ast.BasicLit
local BasicLit = {}
ast.BasicLit = BasicLit

---check Type "*ast.BasicLit"
---@param value? any
---@return boolean
function BasicLit.Check(value) end

---create Go "ast.BasicLit"
---@param value? any
---@return ast.BasicLit|any "*ast.BasicLit"
function BasicLit.New(value) end

---create Go "ast.BasicLit"
---@param value? table|any
---@return ast.BasicLit|any "*ast.BasicLit"
function BasicLit.NewFromTable(value) end

---create Go "ast.BasicLit"
---@param value? string|any
---@return ast.BasicLit|any "*ast.BasicLit"
function BasicLit.NewFromJson(value) end

---create Go "ast.BasicLit"
---@param value? userdata|any
---@return ast.BasicLit|any "*ast.BasicLit"
function BasicLit.NewFromUserData(value) end

---Kind
---token.Token
-- token.INT, token.FLOAT, token.IMAG, token.CHAR, or token.STRING
---@type number|any
BasicLit.Kind = nil

---Value
---string
-- literal string; e.g. 42, 0x7f, 3.14, 1e-9, 2.4i, 'a', '\x7f', "foo" or `\m\n\o`
---@type string|any
BasicLit.Value = nil

---ValuePos
---token.Pos
-- literal position
---@type number|any
BasicLit.ValuePos = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BasicLit:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BasicLit:Pos() end

-- A BinaryExpr node represents a binary expression.
---@class ast.BinaryExpr
local BinaryExpr = {}
ast.BinaryExpr = BinaryExpr

---check Type "*ast.BinaryExpr"
---@param value? any
---@return boolean
function BinaryExpr.Check(value) end

---create Go "ast.BinaryExpr"
---@param value? any
---@return ast.BinaryExpr|any "*ast.BinaryExpr"
function BinaryExpr.New(value) end

---create Go "ast.BinaryExpr"
---@param value? table|any
---@return ast.BinaryExpr|any "*ast.BinaryExpr"
function BinaryExpr.NewFromTable(value) end

---create Go "ast.BinaryExpr"
---@param value? string|any
---@return ast.BinaryExpr|any "*ast.BinaryExpr"
function BinaryExpr.NewFromJson(value) end

---create Go "ast.BinaryExpr"
---@param value? userdata|any
---@return ast.BinaryExpr|any "*ast.BinaryExpr"
function BinaryExpr.NewFromUserData(value) end

---Op
---token.Token
-- operator
---@type number|any
BinaryExpr.Op = nil

---OpPos
---token.Pos
-- position of Op
---@type number|any
BinaryExpr.OpPos = nil

---X
---ast.Expr
-- left operand
---@type ast.Expr|any
BinaryExpr.X = nil

---Y
---ast.Expr
-- right operand
---@type ast.Expr|any
BinaryExpr.Y = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BinaryExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BinaryExpr:Pos() end

-- A BlockStmt node represents a braced statement list.
---@class ast.BlockStmt
local BlockStmt = {}
ast.BlockStmt = BlockStmt

---check Type "*ast.BlockStmt"
---@param value? any
---@return boolean
function BlockStmt.Check(value) end

---create Go "ast.BlockStmt"
---@param value? any
---@return ast.BlockStmt|any "*ast.BlockStmt"
function BlockStmt.New(value) end

---create Go "ast.BlockStmt"
---@param value? table|any
---@return ast.BlockStmt|any "*ast.BlockStmt"
function BlockStmt.NewFromTable(value) end

---create Go "ast.BlockStmt"
---@param value? string|any
---@return ast.BlockStmt|any "*ast.BlockStmt"
function BlockStmt.NewFromJson(value) end

---create Go "ast.BlockStmt"
---@param value? userdata|any
---@return ast.BlockStmt|any "*ast.BlockStmt"
function BlockStmt.NewFromUserData(value) end

---Lbrace
---token.Pos
-- position of "{"
---@type number|any
BlockStmt.Lbrace = nil

---List
---[]ast.Stmt
---@type ast.Stmt[]|any
BlockStmt.List = nil

---Rbrace
---token.Pos
-- position of "}", if any (may be absent due to syntax error)
---@type number|any
BlockStmt.Rbrace = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BlockStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BlockStmt:Pos() end

-- A BranchStmt node represents a break, continue, goto,
-- or fallthrough statement.
---@class ast.BranchStmt
local BranchStmt = {}
ast.BranchStmt = BranchStmt

---check Type "*ast.BranchStmt"
---@param value? any
---@return boolean
function BranchStmt.Check(value) end

---create Go "ast.BranchStmt"
---@param value? any
---@return ast.BranchStmt|any "*ast.BranchStmt"
function BranchStmt.New(value) end

---create Go "ast.BranchStmt"
---@param value? table|any
---@return ast.BranchStmt|any "*ast.BranchStmt"
function BranchStmt.NewFromTable(value) end

---create Go "ast.BranchStmt"
---@param value? string|any
---@return ast.BranchStmt|any "*ast.BranchStmt"
function BranchStmt.NewFromJson(value) end

---create Go "ast.BranchStmt"
---@param value? userdata|any
---@return ast.BranchStmt|any "*ast.BranchStmt"
function BranchStmt.NewFromUserData(value) end

---Label
---*ast.Ident
-- label name; or nil
---@type ast.Ident|any
BranchStmt.Label = nil

---Tok
---token.Token
-- keyword token (BREAK, CONTINUE, GOTO, FALLTHROUGH)
---@type number|any
BranchStmt.Tok = nil

---TokPos
---token.Pos
-- position of Tok
---@type number|any
BranchStmt.TokPos = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function BranchStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function BranchStmt:Pos() end

-- A CallExpr node represents an expression followed by an argument list.
---@class ast.CallExpr
local CallExpr = {}
ast.CallExpr = CallExpr

---check Type "*ast.CallExpr"
---@param value? any
---@return boolean
function CallExpr.Check(value) end

---create Go "ast.CallExpr"
---@param value? any
---@return ast.CallExpr|any "*ast.CallExpr"
function CallExpr.New(value) end

---create Go "ast.CallExpr"
---@param value? table|any
---@return ast.CallExpr|any "*ast.CallExpr"
function CallExpr.NewFromTable(value) end

---create Go "ast.CallExpr"
---@param value? string|any
---@return ast.CallExpr|any "*ast.CallExpr"
function CallExpr.NewFromJson(value) end

---create Go "ast.CallExpr"
---@param value? userdata|any
---@return ast.CallExpr|any "*ast.CallExpr"
function CallExpr.NewFromUserData(value) end

---Args
---[]ast.Expr
-- function arguments; or nil
---@type ast.Expr[]|any
CallExpr.Args = nil

---Ellipsis
---token.Pos
-- position of "..." (token.NoPos if there is no "...")
---@type number|any
CallExpr.Ellipsis = nil

---Fun
---ast.Expr
-- function expression
---@type ast.Expr|any
CallExpr.Fun = nil

---Lparen
---token.Pos
-- position of "("
---@type number|any
CallExpr.Lparen = nil

---Rparen
---token.Pos
-- position of ")"
---@type number|any
CallExpr.Rparen = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function CallExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function CallExpr:Pos() end

-- A CaseClause represents a case of an expression or type switch statement.
---@class ast.CaseClause
local CaseClause = {}
ast.CaseClause = CaseClause

---check Type "*ast.CaseClause"
---@param value? any
---@return boolean
function CaseClause.Check(value) end

---create Go "ast.CaseClause"
---@param value? any
---@return ast.CaseClause|any "*ast.CaseClause"
function CaseClause.New(value) end

---create Go "ast.CaseClause"
---@param value? table|any
---@return ast.CaseClause|any "*ast.CaseClause"
function CaseClause.NewFromTable(value) end

---create Go "ast.CaseClause"
---@param value? string|any
---@return ast.CaseClause|any "*ast.CaseClause"
function CaseClause.NewFromJson(value) end

---create Go "ast.CaseClause"
---@param value? userdata|any
---@return ast.CaseClause|any "*ast.CaseClause"
function CaseClause.NewFromUserData(value) end

---Body
---[]ast.Stmt
-- statement list; or nil
---@type ast.Stmt[]|any
CaseClause.Body = nil

---Case
---token.Pos
-- position of "case" or "default" keyword
---@type number|any
CaseClause.Case = nil

---Colon
---token.Pos
-- position of ":"
---@type number|any
CaseClause.Colon = nil

---List
---[]ast.Expr
-- list of expressions or types; nil means default case
---@type ast.Expr[]|any
CaseClause.List = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function CaseClause:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function CaseClause:Pos() end

-- The direction of a channel type is indicated by a bit
-- mask including one or both of the following constants.
---@class ast.ChanDir
local ChanDir = {}
ast.ChanDir = ChanDir

---check Type "*ast.ChanDir"
---@param value? any
---@return boolean
function ChanDir.Check(value) end

---create Go "ast.ChanDir"
---@param value? any
---@return ast.ChanDir|any "*ast.ChanDir"
function ChanDir.New(value) end

---create Go "ast.ChanDir"
---@param value? table|any
---@return ast.ChanDir|any "*ast.ChanDir"
function ChanDir.NewFromTable(value) end

---create Go "ast.ChanDir"
---@param value? string|any
---@return ast.ChanDir|any "*ast.ChanDir"
function ChanDir.NewFromJson(value) end

---create Go "ast.ChanDir"
---@param value? userdata|any
---@return ast.ChanDir|any "*ast.ChanDir"
function ChanDir.NewFromUserData(value) end

-- A ChanType node represents a channel type.
---@class ast.ChanType
local ChanType = {}
ast.ChanType = ChanType

---check Type "*ast.ChanType"
---@param value? any
---@return boolean
function ChanType.Check(value) end

---create Go "ast.ChanType"
---@param value? any
---@return ast.ChanType|any "*ast.ChanType"
function ChanType.New(value) end

---create Go "ast.ChanType"
---@param value? table|any
---@return ast.ChanType|any "*ast.ChanType"
function ChanType.NewFromTable(value) end

---create Go "ast.ChanType"
---@param value? string|any
---@return ast.ChanType|any "*ast.ChanType"
function ChanType.NewFromJson(value) end

---create Go "ast.ChanType"
---@param value? userdata|any
---@return ast.ChanType|any "*ast.ChanType"
function ChanType.NewFromUserData(value) end

---Arrow
---token.Pos
-- position of "<-" (token.NoPos if there is no "<-")
---@type number|any
ChanType.Arrow = nil

---Begin
---token.Pos
-- position of "chan" keyword or "<-" (whichever comes first)
---@type number|any
ChanType.Begin = nil

---Dir
---ast.ChanDir
-- channel direction
---@type number|any
ChanType.Dir = nil

---Value
---ast.Expr
-- value type
---@type ast.Expr|any
ChanType.Value = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ChanType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ChanType:Pos() end

-- A CommClause node represents a case of a select statement.
---@class ast.CommClause
local CommClause = {}
ast.CommClause = CommClause

---check Type "*ast.CommClause"
---@param value? any
---@return boolean
function CommClause.Check(value) end

---create Go "ast.CommClause"
---@param value? any
---@return ast.CommClause|any "*ast.CommClause"
function CommClause.New(value) end

---create Go "ast.CommClause"
---@param value? table|any
---@return ast.CommClause|any "*ast.CommClause"
function CommClause.NewFromTable(value) end

---create Go "ast.CommClause"
---@param value? string|any
---@return ast.CommClause|any "*ast.CommClause"
function CommClause.NewFromJson(value) end

---create Go "ast.CommClause"
---@param value? userdata|any
---@return ast.CommClause|any "*ast.CommClause"
function CommClause.NewFromUserData(value) end

---Body
---[]ast.Stmt
-- statement list; or nil
---@type ast.Stmt[]|any
CommClause.Body = nil

---Case
---token.Pos
-- position of "case" or "default" keyword
---@type number|any
CommClause.Case = nil

---Colon
---token.Pos
-- position of ":"
---@type number|any
CommClause.Colon = nil

---Comm
---ast.Stmt
-- send or receive statement; nil means default case
---@type ast.Stmt|any
CommClause.Comm = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function CommClause:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function CommClause:Pos() end

-- A Comment node represents a single ---style or /*-style comment.
-- 
-- The Text field contains the comment text without carriage returns (\r) that
-- may have been present in the source. Because a comment's end position is
-- computed using len(Text), the position reported by [Comment.End] does not match the
-- true source end position for comments containing carriage returns.
---@class ast.Comment
local Comment = {}
ast.Comment = Comment

---check Type "*ast.Comment"
---@param value? any
---@return boolean
function Comment.Check(value) end

---create Go "ast.Comment"
---@param value? any
---@return ast.Comment|any "*ast.Comment"
function Comment.New(value) end

---create Go "ast.Comment"
---@param value? table|any
---@return ast.Comment|any "*ast.Comment"
function Comment.NewFromTable(value) end

---create Go "ast.Comment"
---@param value? string|any
---@return ast.Comment|any "*ast.Comment"
function Comment.NewFromJson(value) end

---create Go "ast.Comment"
---@param value? userdata|any
---@return ast.Comment|any "*ast.Comment"
function Comment.NewFromUserData(value) end

---Slash
---token.Pos
-- position of "/" starting the comment
---@type number|any
Comment.Slash = nil

---Text
---string
-- comment text (excluding '\n' for ---style comments)
---@type string|any
Comment.Text = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Comment:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Comment:Pos() end

-- A CommentGroup represents a sequence of comments
-- with no other tokens and no empty lines between.
---@class ast.CommentGroup
local CommentGroup = {}
ast.CommentGroup = CommentGroup

---check Type "*ast.CommentGroup"
---@param value? any
---@return boolean
function CommentGroup.Check(value) end

---create Go "ast.CommentGroup"
---@param value? any
---@return ast.CommentGroup|any "*ast.CommentGroup"
function CommentGroup.New(value) end

---create Go "ast.CommentGroup"
---@param value? table|any
---@return ast.CommentGroup|any "*ast.CommentGroup"
function CommentGroup.NewFromTable(value) end

---create Go "ast.CommentGroup"
---@param value? string|any
---@return ast.CommentGroup|any "*ast.CommentGroup"
function CommentGroup.NewFromJson(value) end

---create Go "ast.CommentGroup"
---@param value? userdata|any
---@return ast.CommentGroup|any "*ast.CommentGroup"
function CommentGroup.NewFromUserData(value) end

---List
---[]*ast.Comment
-- len(List) > 0
---@type ast.Comment[]|any
CommentGroup.List = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function CommentGroup:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function CommentGroup:Pos() end


---Text
---func() string
-- Text returns the text of the comment.
-- Comment markers (--, /*, and */), the first space of a line comment, and
-- leading and trailing empty lines are removed.
-- Comment directives like "--line" and "--go:noinline" are also removed.
-- Multiple empty lines are reduced to one, and trailing space on lines is trimmed.
-- Unless the result is empty, it is newline-terminated.
---@return string|any r1 "string"
function CommentGroup:Text() end

-- A CommentMap maps an AST node to a list of comment groups
-- associated with it. See [NewCommentMap] for a description of
-- the association.
---@class ast.CommentMap
local CommentMap = {}
ast.CommentMap = CommentMap

---check Type "ast.CommentMap"
---@param value? any
---@return boolean
function CommentMap.Check(value) end

---create Go "ast.CommentMap"
---@param value? any
---@return ast.CommentMap|any "ast.CommentMap"
function CommentMap.New(value) end

---create Go "ast.CommentMap"
---@param value? table|any
---@return ast.CommentMap|any "ast.CommentMap"
function CommentMap.NewFromTable(value) end

---create Go "ast.CommentMap"
---@param value? string|any
---@return ast.CommentMap|any "ast.CommentMap"
function CommentMap.NewFromJson(value) end

---create Go "ast.CommentMap"
---@param value? userdata|any
---@return ast.CommentMap|any "ast.CommentMap"
function CommentMap.NewFromUserData(value) end


---Comments
---func() []*ast.CommentGroup
-- Comments returns the list of comment groups in the comment map.
-- The result is sorted in source order.
---@return ast.CommentGroup[]|any r1 "[]*ast.CommentGroup"
function CommentMap:Comments() end


---Filter
---func(ast.Node) ast.CommentMap
-- Filter returns a new comment map consisting of only those
-- entries of cmap for which a corresponding node exists in
-- the AST specified by node.
---@param node ast.Node|any "ast.Node"
---@return ast.CommentMap|any r1 "ast.CommentMap"
function CommentMap:Filter(node) end


---String
---func() string
---@return string|any r1 "string"
function CommentMap:String() end


---Update
---func(ast.Node, ast.Node) ast.Node
-- Update replaces an old node in the comment map with the new node
-- and returns the new node. Comments that were associated with the
-- old node are associated with the new node.
---@param old ast.Node|any "ast.Node"
---@param new ast.Node|any "ast.Node"
---@return ast.Node|any r1 "ast.Node"
function CommentMap:Update(old, new) end

-- A CompositeLit node represents a composite literal.
---@class ast.CompositeLit
local CompositeLit = {}
ast.CompositeLit = CompositeLit

---check Type "*ast.CompositeLit"
---@param value? any
---@return boolean
function CompositeLit.Check(value) end

---create Go "ast.CompositeLit"
---@param value? any
---@return ast.CompositeLit|any "*ast.CompositeLit"
function CompositeLit.New(value) end

---create Go "ast.CompositeLit"
---@param value? table|any
---@return ast.CompositeLit|any "*ast.CompositeLit"
function CompositeLit.NewFromTable(value) end

---create Go "ast.CompositeLit"
---@param value? string|any
---@return ast.CompositeLit|any "*ast.CompositeLit"
function CompositeLit.NewFromJson(value) end

---create Go "ast.CompositeLit"
---@param value? userdata|any
---@return ast.CompositeLit|any "*ast.CompositeLit"
function CompositeLit.NewFromUserData(value) end

---Elts
---[]ast.Expr
-- list of composite elements; or nil
---@type ast.Expr[]|any
CompositeLit.Elts = nil

---Incomplete
---bool
-- true if (source) expressions are missing in the Elts list
---@type boolean|any
CompositeLit.Incomplete = nil

---Lbrace
---token.Pos
-- position of "{"
---@type number|any
CompositeLit.Lbrace = nil

---Rbrace
---token.Pos
-- position of "}"
---@type number|any
CompositeLit.Rbrace = nil

---Type
---ast.Expr
-- literal type; or nil
---@type ast.Expr|any
CompositeLit.Type = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function CompositeLit:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function CompositeLit:Pos() end

-- All declaration nodes implement the Decl interface.
---@class ast.Decl
local Decl = {}
ast.Decl = Decl

---check Type "ast.Decl"
---@param value? any
---@return boolean
function Decl.Check(value) end

---create Go "ast.Decl"
---@param value? any
---@return ast.Decl|any "ast.Decl"
function Decl.New(value) end

---create Go "ast.Decl"
---@param value? table|any
---@return ast.Decl|any "ast.Decl"
function Decl.NewFromTable(value) end

---create Go "ast.Decl"
---@param value? string|any
---@return ast.Decl|any "ast.Decl"
function Decl.NewFromJson(value) end

---create Go "ast.Decl"
---@param value? userdata|any
---@return ast.Decl|any "ast.Decl"
function Decl.NewFromUserData(value) end


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Decl:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Decl:Pos() end

-- A DeclStmt node represents a declaration in a statement list.
---@class ast.DeclStmt
local DeclStmt = {}
ast.DeclStmt = DeclStmt

---check Type "*ast.DeclStmt"
---@param value? any
---@return boolean
function DeclStmt.Check(value) end

---create Go "ast.DeclStmt"
---@param value? any
---@return ast.DeclStmt|any "*ast.DeclStmt"
function DeclStmt.New(value) end

---create Go "ast.DeclStmt"
---@param value? table|any
---@return ast.DeclStmt|any "*ast.DeclStmt"
function DeclStmt.NewFromTable(value) end

---create Go "ast.DeclStmt"
---@param value? string|any
---@return ast.DeclStmt|any "*ast.DeclStmt"
function DeclStmt.NewFromJson(value) end

---create Go "ast.DeclStmt"
---@param value? userdata|any
---@return ast.DeclStmt|any "*ast.DeclStmt"
function DeclStmt.NewFromUserData(value) end

---Decl
---ast.Decl
-- *GenDecl with CONST, TYPE, or VAR token
---@type ast.Decl|any
DeclStmt.Decl = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function DeclStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function DeclStmt:Pos() end

-- A DeferStmt node represents a defer statement.
---@class ast.DeferStmt
local DeferStmt = {}
ast.DeferStmt = DeferStmt

---check Type "*ast.DeferStmt"
---@param value? any
---@return boolean
function DeferStmt.Check(value) end

---create Go "ast.DeferStmt"
---@param value? any
---@return ast.DeferStmt|any "*ast.DeferStmt"
function DeferStmt.New(value) end

---create Go "ast.DeferStmt"
---@param value? table|any
---@return ast.DeferStmt|any "*ast.DeferStmt"
function DeferStmt.NewFromTable(value) end

---create Go "ast.DeferStmt"
---@param value? string|any
---@return ast.DeferStmt|any "*ast.DeferStmt"
function DeferStmt.NewFromJson(value) end

---create Go "ast.DeferStmt"
---@param value? userdata|any
---@return ast.DeferStmt|any "*ast.DeferStmt"
function DeferStmt.NewFromUserData(value) end

---Call
---*ast.CallExpr
---@type ast.CallExpr|any
DeferStmt.Call = nil

---Defer
---token.Pos
-- position of "defer" keyword
---@type number|any
DeferStmt.Defer = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function DeferStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function DeferStmt:Pos() end

-- An Ellipsis node stands for the "..." type in a
-- parameter list or the "..." length in an array type.
---@class ast.Ellipsis
local Ellipsis = {}
ast.Ellipsis = Ellipsis

---check Type "*ast.Ellipsis"
---@param value? any
---@return boolean
function Ellipsis.Check(value) end

---create Go "ast.Ellipsis"
---@param value? any
---@return ast.Ellipsis|any "*ast.Ellipsis"
function Ellipsis.New(value) end

---create Go "ast.Ellipsis"
---@param value? table|any
---@return ast.Ellipsis|any "*ast.Ellipsis"
function Ellipsis.NewFromTable(value) end

---create Go "ast.Ellipsis"
---@param value? string|any
---@return ast.Ellipsis|any "*ast.Ellipsis"
function Ellipsis.NewFromJson(value) end

---create Go "ast.Ellipsis"
---@param value? userdata|any
---@return ast.Ellipsis|any "*ast.Ellipsis"
function Ellipsis.NewFromUserData(value) end

---Ellipsis
---token.Pos
-- position of "..."
---@type number|any
Ellipsis.Ellipsis = nil

---Elt
---ast.Expr
-- ellipsis element type (parameter lists only); or nil
---@type ast.Expr|any
Ellipsis.Elt = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Ellipsis:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Ellipsis:Pos() end

-- An EmptyStmt node represents an empty statement.
-- The "position" of the empty statement is the position
-- of the immediately following (explicit or implicit) semicolon.
---@class ast.EmptyStmt
local EmptyStmt = {}
ast.EmptyStmt = EmptyStmt

---check Type "*ast.EmptyStmt"
---@param value? any
---@return boolean
function EmptyStmt.Check(value) end

---create Go "ast.EmptyStmt"
---@param value? any
---@return ast.EmptyStmt|any "*ast.EmptyStmt"
function EmptyStmt.New(value) end

---create Go "ast.EmptyStmt"
---@param value? table|any
---@return ast.EmptyStmt|any "*ast.EmptyStmt"
function EmptyStmt.NewFromTable(value) end

---create Go "ast.EmptyStmt"
---@param value? string|any
---@return ast.EmptyStmt|any "*ast.EmptyStmt"
function EmptyStmt.NewFromJson(value) end

---create Go "ast.EmptyStmt"
---@param value? userdata|any
---@return ast.EmptyStmt|any "*ast.EmptyStmt"
function EmptyStmt.NewFromUserData(value) end

---Implicit
---bool
-- if set, ";" was omitted in the source
---@type boolean|any
EmptyStmt.Implicit = nil

---Semicolon
---token.Pos
-- position of following ";"
---@type number|any
EmptyStmt.Semicolon = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function EmptyStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function EmptyStmt:Pos() end

-- All expression nodes implement the Expr interface.
---@class ast.Expr
local Expr = {}
ast.Expr = Expr

---check Type "ast.Expr"
---@param value? any
---@return boolean
function Expr.Check(value) end

---create Go "ast.Expr"
---@param value? any
---@return ast.Expr|any "ast.Expr"
function Expr.New(value) end

---create Go "ast.Expr"
---@param value? table|any
---@return ast.Expr|any "ast.Expr"
function Expr.NewFromTable(value) end

---create Go "ast.Expr"
---@param value? string|any
---@return ast.Expr|any "ast.Expr"
function Expr.NewFromJson(value) end

---create Go "ast.Expr"
---@param value? userdata|any
---@return ast.Expr|any "ast.Expr"
function Expr.NewFromUserData(value) end


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Expr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Expr:Pos() end

-- An ExprStmt node represents a (stand-alone) expression
-- in a statement list.
---@class ast.ExprStmt
local ExprStmt = {}
ast.ExprStmt = ExprStmt

---check Type "*ast.ExprStmt"
---@param value? any
---@return boolean
function ExprStmt.Check(value) end

---create Go "ast.ExprStmt"
---@param value? any
---@return ast.ExprStmt|any "*ast.ExprStmt"
function ExprStmt.New(value) end

---create Go "ast.ExprStmt"
---@param value? table|any
---@return ast.ExprStmt|any "*ast.ExprStmt"
function ExprStmt.NewFromTable(value) end

---create Go "ast.ExprStmt"
---@param value? string|any
---@return ast.ExprStmt|any "*ast.ExprStmt"
function ExprStmt.NewFromJson(value) end

---create Go "ast.ExprStmt"
---@param value? userdata|any
---@return ast.ExprStmt|any "*ast.ExprStmt"
function ExprStmt.NewFromUserData(value) end

---X
---ast.Expr
-- expression
---@type ast.Expr|any
ExprStmt.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ExprStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ExprStmt:Pos() end

-- A Field represents a Field declaration list in a struct type,
-- a method list in an interface type, or a parameter/result declaration
-- in a signature.
-- [Field.Names] is nil for unnamed parameters (parameter lists which only contain types)
-- and embedded struct fields. In the latter case, the field name is the type name.
---@class ast.Field
local Field = {}
ast.Field = Field

---check Type "*ast.Field"
---@param value? any
---@return boolean
function Field.Check(value) end

---create Go "ast.Field"
---@param value? any
---@return ast.Field|any "*ast.Field"
function Field.New(value) end

---create Go "ast.Field"
---@param value? table|any
---@return ast.Field|any "*ast.Field"
function Field.NewFromTable(value) end

---create Go "ast.Field"
---@param value? string|any
---@return ast.Field|any "*ast.Field"
function Field.NewFromJson(value) end

---create Go "ast.Field"
---@param value? userdata|any
---@return ast.Field|any "*ast.Field"
function Field.NewFromUserData(value) end

---Comment
---*ast.CommentGroup
-- line comments; or nil
---@type ast.CommentGroup|any
Field.Comment = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
Field.Doc = nil

---Names
---[]*ast.Ident
-- field/method/(type) parameter names; or nil
---@type ast.Ident[]|any
Field.Names = nil

---Tag
---*ast.BasicLit
-- field tag; or nil
---@type ast.BasicLit|any
Field.Tag = nil

---Type
---ast.Expr
-- field/method/parameter type; or nil
---@type ast.Expr|any
Field.Type = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Field:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Field:Pos() end

-- A FieldFilter may be provided to [Fprint] to control the output.
---@class ast.FieldFilter
local FieldFilter = {}
ast.FieldFilter = FieldFilter

---check Type "ast.FieldFilter"
---@param value? any
---@return boolean
function FieldFilter.Check(value) end

---create Go "ast.FieldFilter"
---@param value? any
---@return ast.FieldFilter|any "ast.FieldFilter"
function FieldFilter.New(value) end

---create Go "ast.FieldFilter"
---@param value? table|any
---@return ast.FieldFilter|any "ast.FieldFilter"
function FieldFilter.NewFromTable(value) end

---create Go "ast.FieldFilter"
---@param value? string|any
---@return ast.FieldFilter|any "ast.FieldFilter"
function FieldFilter.NewFromJson(value) end

---create Go "ast.FieldFilter"
---@param value? userdata|any
---@return ast.FieldFilter|any "ast.FieldFilter"
function FieldFilter.NewFromUserData(value) end

-- A FieldList represents a list of Fields, enclosed by parentheses,
-- curly braces, or square brackets.
---@class ast.FieldList
local FieldList = {}
ast.FieldList = FieldList

---check Type "*ast.FieldList"
---@param value? any
---@return boolean
function FieldList.Check(value) end

---create Go "ast.FieldList"
---@param value? any
---@return ast.FieldList|any "*ast.FieldList"
function FieldList.New(value) end

---create Go "ast.FieldList"
---@param value? table|any
---@return ast.FieldList|any "*ast.FieldList"
function FieldList.NewFromTable(value) end

---create Go "ast.FieldList"
---@param value? string|any
---@return ast.FieldList|any "*ast.FieldList"
function FieldList.NewFromJson(value) end

---create Go "ast.FieldList"
---@param value? userdata|any
---@return ast.FieldList|any "*ast.FieldList"
function FieldList.NewFromUserData(value) end

---Closing
---token.Pos
-- position of closing parenthesis/brace/bracket, if any
---@type number|any
FieldList.Closing = nil

---List
---[]*ast.Field
-- field list; or nil
---@type ast.Field[]|any
FieldList.List = nil

---Opening
---token.Pos
-- position of opening parenthesis/brace/bracket, if any
---@type number|any
FieldList.Opening = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function FieldList:End() end


---NumFields
---func() int
-- NumFields returns the number of parameters or struct fields represented by a [FieldList].
---@return number|any r1 "int"
function FieldList:NumFields() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function FieldList:Pos() end

-- A File node represents a Go source file.
-- 
-- The Comments list contains all comments in the source file in order of
-- appearance, including the comments that are pointed to from other nodes
-- via Doc and Comment fields.
-- 
-- For correct printing of source code containing comments (using packages
-- go/format and go/printer), special care must be taken to update comments
-- when a File's syntax tree is modified: For printing, comments are interspersed
-- between tokens based on their position. If syntax tree nodes are
-- removed or moved, relevant comments in their vicinity must also be removed
-- (from the [File.Comments] list) or moved accordingly (by updating their
-- positions). A [CommentMap] may be used to facilitate some of these operations.
-- 
-- Whether and how a comment is associated with a node depends on the
-- interpretation of the syntax tree by the manipulating program: except for Doc
-- and [Comment] comments directly associated with nodes, the remaining comments
-- are "free-floating" (see also issues [#18593], [#20744]).
-- 
-- [#18593]: https:--go.dev/issue/18593
-- [#20744]: https:--go.dev/issue/20744
---@class ast.File
local File = {}
ast.File = File

---check Type "*ast.File"
---@param value? any
---@return boolean
function File.Check(value) end

---create Go "ast.File"
---@param value? any
---@return ast.File|any "*ast.File"
function File.New(value) end

---create Go "ast.File"
---@param value? table|any
---@return ast.File|any "*ast.File"
function File.NewFromTable(value) end

---create Go "ast.File"
---@param value? string|any
---@return ast.File|any "*ast.File"
function File.NewFromJson(value) end

---create Go "ast.File"
---@param value? userdata|any
---@return ast.File|any "*ast.File"
function File.NewFromUserData(value) end

---Comments
---[]*ast.CommentGroup
-- list of all comments in the source file
---@type ast.CommentGroup[]|any
File.Comments = nil

---Decls
---[]ast.Decl
-- top-level declarations; or nil
---@type ast.Decl[]|any
File.Decls = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
File.Doc = nil

---FileEnd
---token.Pos
-- start and end of entire file
---@type number|any
File.FileEnd = nil

---FileStart
---token.Pos
-- start and end of entire file
---@type number|any
File.FileStart = nil

---GoVersion
---string
-- minimum Go version required by --go:build or -- +build directives
---@type string|any
File.GoVersion = nil

---Imports
---[]*ast.ImportSpec
-- imports in this file
---@type ast.ImportSpec[]|any
File.Imports = nil

---Name
---*ast.Ident
-- package name
---@type ast.Ident|any
File.Name = nil

---Package
---token.Pos
-- position of "package" keyword
---@type number|any
File.Package = nil

---Scope
---*ast.Scope
-- package scope (this file only). Deprecated: see Object
---@type ast.Scope|any
File.Scope = nil

---Unresolved
---[]*ast.Ident
-- unresolved identifiers in this file. Deprecated: see Object
---@type ast.Ident[]|any
File.Unresolved = nil


---End
---func() token.Pos
-- End returns the end of the last declaration in the file.
-- It may be invalid, for example in an empty file.
-- 
-- (Use FileEnd for the end of the entire file. It is always valid.)
---@return number|any r1 "token.Pos"
function File:End() end


---Pos
---func() token.Pos
-- Pos returns the position of the package declaration.
-- It may be invalid, for example in an empty file.
-- 
-- (Use FileStart for the start of the entire file. It is always valid.)
---@return number|any r1 "token.Pos"
function File:Pos() end


---@class ast.Filter
local Filter = {}
ast.Filter = Filter

---check Type "ast.Filter"
---@param value? any
---@return boolean
function Filter.Check(value) end

---create Go "ast.Filter"
---@param value? any
---@return ast.Filter|any "ast.Filter"
function Filter.New(value) end

---create Go "ast.Filter"
---@param value? table|any
---@return ast.Filter|any "ast.Filter"
function Filter.NewFromTable(value) end

---create Go "ast.Filter"
---@param value? string|any
---@return ast.Filter|any "ast.Filter"
function Filter.NewFromJson(value) end

---create Go "ast.Filter"
---@param value? userdata|any
---@return ast.Filter|any "ast.Filter"
function Filter.NewFromUserData(value) end

-- A ForStmt represents a for statement.
---@class ast.ForStmt
local ForStmt = {}
ast.ForStmt = ForStmt

---check Type "*ast.ForStmt"
---@param value? any
---@return boolean
function ForStmt.Check(value) end

---create Go "ast.ForStmt"
---@param value? any
---@return ast.ForStmt|any "*ast.ForStmt"
function ForStmt.New(value) end

---create Go "ast.ForStmt"
---@param value? table|any
---@return ast.ForStmt|any "*ast.ForStmt"
function ForStmt.NewFromTable(value) end

---create Go "ast.ForStmt"
---@param value? string|any
---@return ast.ForStmt|any "*ast.ForStmt"
function ForStmt.NewFromJson(value) end

---create Go "ast.ForStmt"
---@param value? userdata|any
---@return ast.ForStmt|any "*ast.ForStmt"
function ForStmt.NewFromUserData(value) end

---Body
---*ast.BlockStmt
---@type ast.BlockStmt|any
ForStmt.Body = nil

---Cond
---ast.Expr
-- condition; or nil
---@type ast.Expr|any
ForStmt.Cond = nil

---For
---token.Pos
-- position of "for" keyword
---@type number|any
ForStmt.For = nil

---Init
---ast.Stmt
-- initialization statement; or nil
---@type ast.Stmt|any
ForStmt.Init = nil

---Post
---ast.Stmt
-- post iteration statement; or nil
---@type ast.Stmt|any
ForStmt.Post = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ForStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ForStmt:Pos() end

-- A FuncDecl node represents a function declaration.
---@class ast.FuncDecl
local FuncDecl = {}
ast.FuncDecl = FuncDecl

---check Type "*ast.FuncDecl"
---@param value? any
---@return boolean
function FuncDecl.Check(value) end

---create Go "ast.FuncDecl"
---@param value? any
---@return ast.FuncDecl|any "*ast.FuncDecl"
function FuncDecl.New(value) end

---create Go "ast.FuncDecl"
---@param value? table|any
---@return ast.FuncDecl|any "*ast.FuncDecl"
function FuncDecl.NewFromTable(value) end

---create Go "ast.FuncDecl"
---@param value? string|any
---@return ast.FuncDecl|any "*ast.FuncDecl"
function FuncDecl.NewFromJson(value) end

---create Go "ast.FuncDecl"
---@param value? userdata|any
---@return ast.FuncDecl|any "*ast.FuncDecl"
function FuncDecl.NewFromUserData(value) end

---Body
---*ast.BlockStmt
-- function body; or nil for external (non-Go) function
---@type ast.BlockStmt|any
FuncDecl.Body = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
FuncDecl.Doc = nil

---Name
---*ast.Ident
-- function/method name
---@type ast.Ident|any
FuncDecl.Name = nil

---Recv
---*ast.FieldList
-- receiver (methods); or nil (functions)
---@type ast.FieldList|any
FuncDecl.Recv = nil

---Type
---*ast.FuncType
-- function signature: type and value parameters, results, and position of "func" keyword
---@type ast.FuncType|any
FuncDecl.Type = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncDecl:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncDecl:Pos() end

-- A FuncLit node represents a function literal.
---@class ast.FuncLit
local FuncLit = {}
ast.FuncLit = FuncLit

---check Type "*ast.FuncLit"
---@param value? any
---@return boolean
function FuncLit.Check(value) end

---create Go "ast.FuncLit"
---@param value? any
---@return ast.FuncLit|any "*ast.FuncLit"
function FuncLit.New(value) end

---create Go "ast.FuncLit"
---@param value? table|any
---@return ast.FuncLit|any "*ast.FuncLit"
function FuncLit.NewFromTable(value) end

---create Go "ast.FuncLit"
---@param value? string|any
---@return ast.FuncLit|any "*ast.FuncLit"
function FuncLit.NewFromJson(value) end

---create Go "ast.FuncLit"
---@param value? userdata|any
---@return ast.FuncLit|any "*ast.FuncLit"
function FuncLit.NewFromUserData(value) end

---Body
---*ast.BlockStmt
-- function body
---@type ast.BlockStmt|any
FuncLit.Body = nil

---Type
---*ast.FuncType
-- function type
---@type ast.FuncType|any
FuncLit.Type = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncLit:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncLit:Pos() end

-- A FuncType node represents a function type.
---@class ast.FuncType
local FuncType = {}
ast.FuncType = FuncType

---check Type "*ast.FuncType"
---@param value? any
---@return boolean
function FuncType.Check(value) end

---create Go "ast.FuncType"
---@param value? any
---@return ast.FuncType|any "*ast.FuncType"
function FuncType.New(value) end

---create Go "ast.FuncType"
---@param value? table|any
---@return ast.FuncType|any "*ast.FuncType"
function FuncType.NewFromTable(value) end

---create Go "ast.FuncType"
---@param value? string|any
---@return ast.FuncType|any "*ast.FuncType"
function FuncType.NewFromJson(value) end

---create Go "ast.FuncType"
---@param value? userdata|any
---@return ast.FuncType|any "*ast.FuncType"
function FuncType.NewFromUserData(value) end

---Func
---token.Pos
-- position of "func" keyword (token.NoPos if there is no "func")
---@type number|any
FuncType.Func = nil

---Params
---*ast.FieldList
-- (incoming) parameters; non-nil
---@type ast.FieldList|any
FuncType.Params = nil

---Results
---*ast.FieldList
-- (outgoing) results; or nil
---@type ast.FieldList|any
FuncType.Results = nil

---TypeParams
---*ast.FieldList
-- type parameters; or nil
---@type ast.FieldList|any
FuncType.TypeParams = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function FuncType:Pos() end

-- A GenDecl node (generic declaration node) represents an import,
-- constant, type or variable declaration. A valid Lparen position
-- (Lparen.IsValid()) indicates a parenthesized declaration.
-- 
-- Relationship between Tok value and Specs element type:
-- 
-- 	token.IMPORT  *ImportSpec
-- 	token.CONST   *ValueSpec
-- 	token.TYPE    *TypeSpec
-- 	token.VAR     *ValueSpec
---@class ast.GenDecl
local GenDecl = {}
ast.GenDecl = GenDecl

---check Type "*ast.GenDecl"
---@param value? any
---@return boolean
function GenDecl.Check(value) end

---create Go "ast.GenDecl"
---@param value? any
---@return ast.GenDecl|any "*ast.GenDecl"
function GenDecl.New(value) end

---create Go "ast.GenDecl"
---@param value? table|any
---@return ast.GenDecl|any "*ast.GenDecl"
function GenDecl.NewFromTable(value) end

---create Go "ast.GenDecl"
---@param value? string|any
---@return ast.GenDecl|any "*ast.GenDecl"
function GenDecl.NewFromJson(value) end

---create Go "ast.GenDecl"
---@param value? userdata|any
---@return ast.GenDecl|any "*ast.GenDecl"
function GenDecl.NewFromUserData(value) end

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
GenDecl.Doc = nil

---Lparen
---token.Pos
-- position of '(', if any
---@type number|any
GenDecl.Lparen = nil

---Rparen
---token.Pos
-- position of ')', if any
---@type number|any
GenDecl.Rparen = nil

---Specs
---[]ast.Spec
---@type ast.Spec[]|any
GenDecl.Specs = nil

---Tok
---token.Token
-- IMPORT, CONST, TYPE, or VAR
---@type number|any
GenDecl.Tok = nil

---TokPos
---token.Pos
-- position of Tok
---@type number|any
GenDecl.TokPos = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function GenDecl:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function GenDecl:Pos() end

-- A GoStmt node represents a go statement.
---@class ast.GoStmt
local GoStmt = {}
ast.GoStmt = GoStmt

---check Type "*ast.GoStmt"
---@param value? any
---@return boolean
function GoStmt.Check(value) end

---create Go "ast.GoStmt"
---@param value? any
---@return ast.GoStmt|any "*ast.GoStmt"
function GoStmt.New(value) end

---create Go "ast.GoStmt"
---@param value? table|any
---@return ast.GoStmt|any "*ast.GoStmt"
function GoStmt.NewFromTable(value) end

---create Go "ast.GoStmt"
---@param value? string|any
---@return ast.GoStmt|any "*ast.GoStmt"
function GoStmt.NewFromJson(value) end

---create Go "ast.GoStmt"
---@param value? userdata|any
---@return ast.GoStmt|any "*ast.GoStmt"
function GoStmt.NewFromUserData(value) end

---Call
---*ast.CallExpr
---@type ast.CallExpr|any
GoStmt.Call = nil

---Go
---token.Pos
-- position of "go" keyword
---@type number|any
GoStmt.Go = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function GoStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function GoStmt:Pos() end

-- An Ident node represents an identifier.
---@class ast.Ident
local Ident = {}
ast.Ident = Ident

---check Type "*ast.Ident"
---@param value? any
---@return boolean
function Ident.Check(value) end

---create Go "ast.Ident"
---@param value? any
---@return ast.Ident|any "*ast.Ident"
function Ident.New(value) end

---create Go "ast.Ident"
---@param value? table|any
---@return ast.Ident|any "*ast.Ident"
function Ident.NewFromTable(value) end

---create Go "ast.Ident"
---@param value? string|any
---@return ast.Ident|any "*ast.Ident"
function Ident.NewFromJson(value) end

---create Go "ast.Ident"
---@param value? userdata|any
---@return ast.Ident|any "*ast.Ident"
function Ident.NewFromUserData(value) end

---Name
---string
-- identifier name
---@type string|any
Ident.Name = nil

---NamePos
---token.Pos
-- identifier position
---@type number|any
Ident.NamePos = nil

---Obj
---*ast.Object
-- denoted object, or nil. Deprecated: see Object.
---@type ast.Object|any
Ident.Obj = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Ident:End() end


---IsExported
---func() bool
-- IsExported reports whether id starts with an upper-case letter.
---@return boolean|any r1 "bool"
function Ident:IsExported() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Ident:Pos() end


---String
---func() string
---@return string|any r1 "string"
function Ident:String() end

-- An IfStmt node represents an if statement.
---@class ast.IfStmt
local IfStmt = {}
ast.IfStmt = IfStmt

---check Type "*ast.IfStmt"
---@param value? any
---@return boolean
function IfStmt.Check(value) end

---create Go "ast.IfStmt"
---@param value? any
---@return ast.IfStmt|any "*ast.IfStmt"
function IfStmt.New(value) end

---create Go "ast.IfStmt"
---@param value? table|any
---@return ast.IfStmt|any "*ast.IfStmt"
function IfStmt.NewFromTable(value) end

---create Go "ast.IfStmt"
---@param value? string|any
---@return ast.IfStmt|any "*ast.IfStmt"
function IfStmt.NewFromJson(value) end

---create Go "ast.IfStmt"
---@param value? userdata|any
---@return ast.IfStmt|any "*ast.IfStmt"
function IfStmt.NewFromUserData(value) end

---Body
---*ast.BlockStmt
---@type ast.BlockStmt|any
IfStmt.Body = nil

---Cond
---ast.Expr
-- condition
---@type ast.Expr|any
IfStmt.Cond = nil

---Else
---ast.Stmt
-- else branch; or nil
---@type ast.Stmt|any
IfStmt.Else = nil

---If
---token.Pos
-- position of "if" keyword
---@type number|any
IfStmt.If = nil

---Init
---ast.Stmt
-- initialization statement; or nil
---@type ast.Stmt|any
IfStmt.Init = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function IfStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function IfStmt:Pos() end

-- An ImportSpec node represents a single package import.
---@class ast.ImportSpec
local ImportSpec = {}
ast.ImportSpec = ImportSpec

---check Type "*ast.ImportSpec"
---@param value? any
---@return boolean
function ImportSpec.Check(value) end

---create Go "ast.ImportSpec"
---@param value? any
---@return ast.ImportSpec|any "*ast.ImportSpec"
function ImportSpec.New(value) end

---create Go "ast.ImportSpec"
---@param value? table|any
---@return ast.ImportSpec|any "*ast.ImportSpec"
function ImportSpec.NewFromTable(value) end

---create Go "ast.ImportSpec"
---@param value? string|any
---@return ast.ImportSpec|any "*ast.ImportSpec"
function ImportSpec.NewFromJson(value) end

---create Go "ast.ImportSpec"
---@param value? userdata|any
---@return ast.ImportSpec|any "*ast.ImportSpec"
function ImportSpec.NewFromUserData(value) end

---Comment
---*ast.CommentGroup
-- line comments; or nil
---@type ast.CommentGroup|any
ImportSpec.Comment = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
ImportSpec.Doc = nil

---EndPos
---token.Pos
-- end of spec (overrides Path.Pos if nonzero)
---@type number|any
ImportSpec.EndPos = nil

---Name
---*ast.Ident
-- local package name (including "."); or nil
---@type ast.Ident|any
ImportSpec.Name = nil

---Path
---*ast.BasicLit
-- import path
---@type ast.BasicLit|any
ImportSpec.Path = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ImportSpec:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ImportSpec:Pos() end

-- An Importer resolves import paths to package Objects.
-- The imports map records the packages already imported,
-- indexed by package id (canonical import path).
-- An Importer must determine the canonical import path and
-- check the map to see if it is already present in the imports map.
-- If so, the Importer can return the map entry. Otherwise, the
-- Importer should load the package data for the given path into
-- a new *[Object] (pkg), record pkg in the imports map, and then
-- return pkg.
-- 
-- Deprecated: use the type checker [go/types] instead; see [Object].
---@class ast.Importer
local Importer = {}
ast.Importer = Importer

---check Type "ast.Importer"
---@param value? any
---@return boolean
function Importer.Check(value) end

---create Go "ast.Importer"
---@param value? any
---@return ast.Importer|any "ast.Importer"
function Importer.New(value) end

---create Go "ast.Importer"
---@param value? table|any
---@return ast.Importer|any "ast.Importer"
function Importer.NewFromTable(value) end

---create Go "ast.Importer"
---@param value? string|any
---@return ast.Importer|any "ast.Importer"
function Importer.NewFromJson(value) end

---create Go "ast.Importer"
---@param value? userdata|any
---@return ast.Importer|any "ast.Importer"
function Importer.NewFromUserData(value) end

-- An IncDecStmt node represents an increment or decrement statement.
---@class ast.IncDecStmt
local IncDecStmt = {}
ast.IncDecStmt = IncDecStmt

---check Type "*ast.IncDecStmt"
---@param value? any
---@return boolean
function IncDecStmt.Check(value) end

---create Go "ast.IncDecStmt"
---@param value? any
---@return ast.IncDecStmt|any "*ast.IncDecStmt"
function IncDecStmt.New(value) end

---create Go "ast.IncDecStmt"
---@param value? table|any
---@return ast.IncDecStmt|any "*ast.IncDecStmt"
function IncDecStmt.NewFromTable(value) end

---create Go "ast.IncDecStmt"
---@param value? string|any
---@return ast.IncDecStmt|any "*ast.IncDecStmt"
function IncDecStmt.NewFromJson(value) end

---create Go "ast.IncDecStmt"
---@param value? userdata|any
---@return ast.IncDecStmt|any "*ast.IncDecStmt"
function IncDecStmt.NewFromUserData(value) end

---Tok
---token.Token
-- INC or DEC
---@type number|any
IncDecStmt.Tok = nil

---TokPos
---token.Pos
-- position of Tok
---@type number|any
IncDecStmt.TokPos = nil

---X
---ast.Expr
---@type ast.Expr|any
IncDecStmt.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function IncDecStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function IncDecStmt:Pos() end

-- An IndexExpr node represents an expression followed by an index.
---@class ast.IndexExpr
local IndexExpr = {}
ast.IndexExpr = IndexExpr

---check Type "*ast.IndexExpr"
---@param value? any
---@return boolean
function IndexExpr.Check(value) end

---create Go "ast.IndexExpr"
---@param value? any
---@return ast.IndexExpr|any "*ast.IndexExpr"
function IndexExpr.New(value) end

---create Go "ast.IndexExpr"
---@param value? table|any
---@return ast.IndexExpr|any "*ast.IndexExpr"
function IndexExpr.NewFromTable(value) end

---create Go "ast.IndexExpr"
---@param value? string|any
---@return ast.IndexExpr|any "*ast.IndexExpr"
function IndexExpr.NewFromJson(value) end

---create Go "ast.IndexExpr"
---@param value? userdata|any
---@return ast.IndexExpr|any "*ast.IndexExpr"
function IndexExpr.NewFromUserData(value) end

---Index
---ast.Expr
-- index expression
---@type ast.Expr|any
IndexExpr.Index = nil

---Lbrack
---token.Pos
-- position of "["
---@type number|any
IndexExpr.Lbrack = nil

---Rbrack
---token.Pos
-- position of "]"
---@type number|any
IndexExpr.Rbrack = nil

---X
---ast.Expr
-- expression
---@type ast.Expr|any
IndexExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function IndexExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function IndexExpr:Pos() end

-- An IndexListExpr node represents an expression followed by multiple
-- indices.
---@class ast.IndexListExpr
local IndexListExpr = {}
ast.IndexListExpr = IndexListExpr

---check Type "*ast.IndexListExpr"
---@param value? any
---@return boolean
function IndexListExpr.Check(value) end

---create Go "ast.IndexListExpr"
---@param value? any
---@return ast.IndexListExpr|any "*ast.IndexListExpr"
function IndexListExpr.New(value) end

---create Go "ast.IndexListExpr"
---@param value? table|any
---@return ast.IndexListExpr|any "*ast.IndexListExpr"
function IndexListExpr.NewFromTable(value) end

---create Go "ast.IndexListExpr"
---@param value? string|any
---@return ast.IndexListExpr|any "*ast.IndexListExpr"
function IndexListExpr.NewFromJson(value) end

---create Go "ast.IndexListExpr"
---@param value? userdata|any
---@return ast.IndexListExpr|any "*ast.IndexListExpr"
function IndexListExpr.NewFromUserData(value) end

---Indices
---[]ast.Expr
-- index expressions
---@type ast.Expr[]|any
IndexListExpr.Indices = nil

---Lbrack
---token.Pos
-- position of "["
---@type number|any
IndexListExpr.Lbrack = nil

---Rbrack
---token.Pos
-- position of "]"
---@type number|any
IndexListExpr.Rbrack = nil

---X
---ast.Expr
-- expression
---@type ast.Expr|any
IndexListExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function IndexListExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function IndexListExpr:Pos() end

-- An InterfaceType node represents an interface type.
---@class ast.InterfaceType
local InterfaceType = {}
ast.InterfaceType = InterfaceType

---check Type "*ast.InterfaceType"
---@param value? any
---@return boolean
function InterfaceType.Check(value) end

---create Go "ast.InterfaceType"
---@param value? any
---@return ast.InterfaceType|any "*ast.InterfaceType"
function InterfaceType.New(value) end

---create Go "ast.InterfaceType"
---@param value? table|any
---@return ast.InterfaceType|any "*ast.InterfaceType"
function InterfaceType.NewFromTable(value) end

---create Go "ast.InterfaceType"
---@param value? string|any
---@return ast.InterfaceType|any "*ast.InterfaceType"
function InterfaceType.NewFromJson(value) end

---create Go "ast.InterfaceType"
---@param value? userdata|any
---@return ast.InterfaceType|any "*ast.InterfaceType"
function InterfaceType.NewFromUserData(value) end

---Incomplete
---bool
-- true if (source) methods or types are missing in the Methods list
---@type boolean|any
InterfaceType.Incomplete = nil

---Interface
---token.Pos
-- position of "interface" keyword
---@type number|any
InterfaceType.Interface = nil

---Methods
---*ast.FieldList
-- list of embedded interfaces, methods, or types
---@type ast.FieldList|any
InterfaceType.Methods = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function InterfaceType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function InterfaceType:Pos() end

-- A KeyValueExpr node represents (key : value) pairs
-- in composite literals.
---@class ast.KeyValueExpr
local KeyValueExpr = {}
ast.KeyValueExpr = KeyValueExpr

---check Type "*ast.KeyValueExpr"
---@param value? any
---@return boolean
function KeyValueExpr.Check(value) end

---create Go "ast.KeyValueExpr"
---@param value? any
---@return ast.KeyValueExpr|any "*ast.KeyValueExpr"
function KeyValueExpr.New(value) end

---create Go "ast.KeyValueExpr"
---@param value? table|any
---@return ast.KeyValueExpr|any "*ast.KeyValueExpr"
function KeyValueExpr.NewFromTable(value) end

---create Go "ast.KeyValueExpr"
---@param value? string|any
---@return ast.KeyValueExpr|any "*ast.KeyValueExpr"
function KeyValueExpr.NewFromJson(value) end

---create Go "ast.KeyValueExpr"
---@param value? userdata|any
---@return ast.KeyValueExpr|any "*ast.KeyValueExpr"
function KeyValueExpr.NewFromUserData(value) end

---Colon
---token.Pos
-- position of ":"
---@type number|any
KeyValueExpr.Colon = nil

---Key
---ast.Expr
---@type ast.Expr|any
KeyValueExpr.Key = nil

---Value
---ast.Expr
---@type ast.Expr|any
KeyValueExpr.Value = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function KeyValueExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function KeyValueExpr:Pos() end

-- A LabeledStmt node represents a labeled statement.
---@class ast.LabeledStmt
local LabeledStmt = {}
ast.LabeledStmt = LabeledStmt

---check Type "*ast.LabeledStmt"
---@param value? any
---@return boolean
function LabeledStmt.Check(value) end

---create Go "ast.LabeledStmt"
---@param value? any
---@return ast.LabeledStmt|any "*ast.LabeledStmt"
function LabeledStmt.New(value) end

---create Go "ast.LabeledStmt"
---@param value? table|any
---@return ast.LabeledStmt|any "*ast.LabeledStmt"
function LabeledStmt.NewFromTable(value) end

---create Go "ast.LabeledStmt"
---@param value? string|any
---@return ast.LabeledStmt|any "*ast.LabeledStmt"
function LabeledStmt.NewFromJson(value) end

---create Go "ast.LabeledStmt"
---@param value? userdata|any
---@return ast.LabeledStmt|any "*ast.LabeledStmt"
function LabeledStmt.NewFromUserData(value) end

---Colon
---token.Pos
-- position of ":"
---@type number|any
LabeledStmt.Colon = nil

---Label
---*ast.Ident
---@type ast.Ident|any
LabeledStmt.Label = nil

---Stmt
---ast.Stmt
---@type ast.Stmt|any
LabeledStmt.Stmt = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function LabeledStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function LabeledStmt:Pos() end

-- A MapType node represents a map type.
---@class ast.MapType
local MapType = {}
ast.MapType = MapType

---check Type "*ast.MapType"
---@param value? any
---@return boolean
function MapType.Check(value) end

---create Go "ast.MapType"
---@param value? any
---@return ast.MapType|any "*ast.MapType"
function MapType.New(value) end

---create Go "ast.MapType"
---@param value? table|any
---@return ast.MapType|any "*ast.MapType"
function MapType.NewFromTable(value) end

---create Go "ast.MapType"
---@param value? string|any
---@return ast.MapType|any "*ast.MapType"
function MapType.NewFromJson(value) end

---create Go "ast.MapType"
---@param value? userdata|any
---@return ast.MapType|any "*ast.MapType"
function MapType.NewFromUserData(value) end

---Key
---ast.Expr
---@type ast.Expr|any
MapType.Key = nil

---Map
---token.Pos
-- position of "map" keyword
---@type number|any
MapType.Map = nil

---Value
---ast.Expr
---@type ast.Expr|any
MapType.Value = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function MapType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function MapType:Pos() end

-- The MergeMode flags control the behavior of [MergePackageFiles].
---@class ast.MergeMode
local MergeMode = {}
ast.MergeMode = MergeMode

---check Type "*ast.MergeMode"
---@param value? any
---@return boolean
function MergeMode.Check(value) end

---create Go "ast.MergeMode"
---@param value? any
---@return ast.MergeMode|any "*ast.MergeMode"
function MergeMode.New(value) end

---create Go "ast.MergeMode"
---@param value? table|any
---@return ast.MergeMode|any "*ast.MergeMode"
function MergeMode.NewFromTable(value) end

---create Go "ast.MergeMode"
---@param value? string|any
---@return ast.MergeMode|any "*ast.MergeMode"
function MergeMode.NewFromJson(value) end

---create Go "ast.MergeMode"
---@param value? userdata|any
---@return ast.MergeMode|any "*ast.MergeMode"
function MergeMode.NewFromUserData(value) end

-- All node types implement the Node interface.
---@class ast.Node
local Node = {}
ast.Node = Node

---check Type "ast.Node"
---@param value? any
---@return boolean
function Node.Check(value) end

---create Go "ast.Node"
---@param value? any
---@return ast.Node|any "ast.Node"
function Node.New(value) end

---create Go "ast.Node"
---@param value? table|any
---@return ast.Node|any "ast.Node"
function Node.NewFromTable(value) end

---create Go "ast.Node"
---@param value? string|any
---@return ast.Node|any "ast.Node"
function Node.NewFromJson(value) end

---create Go "ast.Node"
---@param value? userdata|any
---@return ast.Node|any "ast.Node"
function Node.NewFromUserData(value) end


---End
---func() token.Pos
-- position of first character immediately after the node
---@return number|any r1 "token.Pos"
function Node:End() end


---Pos
---func() token.Pos
-- position of first character belonging to the node
---@return number|any r1 "token.Pos"
function Node:Pos() end

-- ObjKind describes what an [Object] represents.
---@class ast.ObjKind
local ObjKind = {}
ast.ObjKind = ObjKind

---check Type "*ast.ObjKind"
---@param value? any
---@return boolean
function ObjKind.Check(value) end

---create Go "ast.ObjKind"
---@param value? any
---@return ast.ObjKind|any "*ast.ObjKind"
function ObjKind.New(value) end

---create Go "ast.ObjKind"
---@param value? table|any
---@return ast.ObjKind|any "*ast.ObjKind"
function ObjKind.NewFromTable(value) end

---create Go "ast.ObjKind"
---@param value? string|any
---@return ast.ObjKind|any "*ast.ObjKind"
function ObjKind.NewFromJson(value) end

---create Go "ast.ObjKind"
---@param value? userdata|any
---@return ast.ObjKind|any "*ast.ObjKind"
function ObjKind.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function ObjKind:String() end

-- An Object describes a named language entity such as a package,
-- constant, type, variable, function (incl. methods), or label.
-- 
-- The Data fields contains object-specific data:
-- 
-- 	Kind    Data type         Data value
-- 	Pkg     *Scope            package scope
-- 	Con     int               iota for the respective declaration
-- 
-- Deprecated: The relationship between Idents and Objects cannot be
-- correctly computed without type information. For example, the
-- expression T{K: 0} may denote a struct, map, slice, or array
-- literal, depending on the type of T. If T is a struct, then K
-- refers to a field of T, whereas for the other types it refers to a
-- value in the environment.
-- 
-- New programs should set the [parser.SkipObjectResolution] parser
-- flag to disable syntactic object resolution (which also saves CPU
-- and memory), and instead use the type checker [go/types] if object
-- resolution is desired. See the Defs, Uses, and Implicits fields of
-- the [types.Info] struct for details.
---@class ast.Object
local Object = {}
ast.Object = Object

---check Type "*ast.Object"
---@param value? any
---@return boolean
function Object.Check(value) end

---create Go "ast.Object"
---@param value? any
---@return ast.Object|any "*ast.Object"
function Object.New(value) end

---create Go "ast.Object"
---@param value? table|any
---@return ast.Object|any "*ast.Object"
function Object.NewFromTable(value) end

---create Go "ast.Object"
---@param value? string|any
---@return ast.Object|any "*ast.Object"
function Object.NewFromJson(value) end

---create Go "ast.Object"
---@param value? userdata|any
---@return ast.Object|any "*ast.Object"
function Object.NewFromUserData(value) end

---Data
---any
-- object-specific data; or nil
---@type any|any
Object.Data = nil

---Decl
---any
-- corresponding Field, XxxSpec, FuncDecl, LabeledStmt, AssignStmt, Scope; or nil
---@type any|any
Object.Decl = nil

---Kind
---ast.ObjKind
---@type number|any
Object.Kind = nil

---Name
---string
-- declared name
---@type string|any
Object.Name = nil

---Type
---any
-- placeholder for type information; may be nil
---@type any|any
Object.Type = nil


---Pos
---func() token.Pos
-- Pos computes the source position of the declaration of an object name.
-- The result may be an invalid position if it cannot be computed
-- (obj.Decl may be nil or not correct).
---@return number|any r1 "token.Pos"
function Object:Pos() end

-- A Package node represents a set of source files
-- collectively building a Go package.
-- 
-- Deprecated: use the type checker [go/types] instead; see [Object].
---@class ast.Package
local Package = {}
ast.Package = Package

---check Type "*ast.Package"
---@param value? any
---@return boolean
function Package.Check(value) end

---create Go "ast.Package"
---@param value? any
---@return ast.Package|any "*ast.Package"
function Package.New(value) end

---create Go "ast.Package"
---@param value? table|any
---@return ast.Package|any "*ast.Package"
function Package.NewFromTable(value) end

---create Go "ast.Package"
---@param value? string|any
---@return ast.Package|any "*ast.Package"
function Package.NewFromJson(value) end

---create Go "ast.Package"
---@param value? userdata|any
---@return ast.Package|any "*ast.Package"
function Package.NewFromUserData(value) end

---Files
---map[string]*ast.File
-- Go source files by filename
---@type table|any
Package.Files = nil

---Imports
---map[string]*ast.Object
-- map of package id -> package object
---@type table|any
Package.Imports = nil

---Name
---string
-- package name
---@type string|any
Package.Name = nil

---Scope
---*ast.Scope
-- package scope across all files
---@type ast.Scope|any
Package.Scope = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Package:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Package:Pos() end

-- A ParenExpr node represents a parenthesized expression.
---@class ast.ParenExpr
local ParenExpr = {}
ast.ParenExpr = ParenExpr

---check Type "*ast.ParenExpr"
---@param value? any
---@return boolean
function ParenExpr.Check(value) end

---create Go "ast.ParenExpr"
---@param value? any
---@return ast.ParenExpr|any "*ast.ParenExpr"
function ParenExpr.New(value) end

---create Go "ast.ParenExpr"
---@param value? table|any
---@return ast.ParenExpr|any "*ast.ParenExpr"
function ParenExpr.NewFromTable(value) end

---create Go "ast.ParenExpr"
---@param value? string|any
---@return ast.ParenExpr|any "*ast.ParenExpr"
function ParenExpr.NewFromJson(value) end

---create Go "ast.ParenExpr"
---@param value? userdata|any
---@return ast.ParenExpr|any "*ast.ParenExpr"
function ParenExpr.NewFromUserData(value) end

---Lparen
---token.Pos
-- position of "("
---@type number|any
ParenExpr.Lparen = nil

---Rparen
---token.Pos
-- position of ")"
---@type number|any
ParenExpr.Rparen = nil

---X
---ast.Expr
-- parenthesized expression
---@type ast.Expr|any
ParenExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ParenExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ParenExpr:Pos() end

-- A RangeStmt represents a for statement with a range clause.
---@class ast.RangeStmt
local RangeStmt = {}
ast.RangeStmt = RangeStmt

---check Type "*ast.RangeStmt"
---@param value? any
---@return boolean
function RangeStmt.Check(value) end

---create Go "ast.RangeStmt"
---@param value? any
---@return ast.RangeStmt|any "*ast.RangeStmt"
function RangeStmt.New(value) end

---create Go "ast.RangeStmt"
---@param value? table|any
---@return ast.RangeStmt|any "*ast.RangeStmt"
function RangeStmt.NewFromTable(value) end

---create Go "ast.RangeStmt"
---@param value? string|any
---@return ast.RangeStmt|any "*ast.RangeStmt"
function RangeStmt.NewFromJson(value) end

---create Go "ast.RangeStmt"
---@param value? userdata|any
---@return ast.RangeStmt|any "*ast.RangeStmt"
function RangeStmt.NewFromUserData(value) end

---Body
---*ast.BlockStmt
---@type ast.BlockStmt|any
RangeStmt.Body = nil

---For
---token.Pos
-- position of "for" keyword
---@type number|any
RangeStmt.For = nil

---Key
---ast.Expr
-- Key, Value may be nil
---@type ast.Expr|any
RangeStmt.Key = nil

---Range
---token.Pos
-- position of "range" keyword
---@type number|any
RangeStmt.Range = nil

---Tok
---token.Token
-- ILLEGAL if Key == nil, ASSIGN, DEFINE
---@type number|any
RangeStmt.Tok = nil

---TokPos
---token.Pos
-- position of Tok; invalid if Key == nil
---@type number|any
RangeStmt.TokPos = nil

---Value
---ast.Expr
-- Key, Value may be nil
---@type ast.Expr|any
RangeStmt.Value = nil

---X
---ast.Expr
-- value to range over
---@type ast.Expr|any
RangeStmt.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function RangeStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function RangeStmt:Pos() end

-- A ReturnStmt node represents a return statement.
---@class ast.ReturnStmt
local ReturnStmt = {}
ast.ReturnStmt = ReturnStmt

---check Type "*ast.ReturnStmt"
---@param value? any
---@return boolean
function ReturnStmt.Check(value) end

---create Go "ast.ReturnStmt"
---@param value? any
---@return ast.ReturnStmt|any "*ast.ReturnStmt"
function ReturnStmt.New(value) end

---create Go "ast.ReturnStmt"
---@param value? table|any
---@return ast.ReturnStmt|any "*ast.ReturnStmt"
function ReturnStmt.NewFromTable(value) end

---create Go "ast.ReturnStmt"
---@param value? string|any
---@return ast.ReturnStmt|any "*ast.ReturnStmt"
function ReturnStmt.NewFromJson(value) end

---create Go "ast.ReturnStmt"
---@param value? userdata|any
---@return ast.ReturnStmt|any "*ast.ReturnStmt"
function ReturnStmt.NewFromUserData(value) end

---Results
---[]ast.Expr
-- result expressions; or nil
---@type ast.Expr[]|any
ReturnStmt.Results = nil

---Return
---token.Pos
-- position of "return" keyword
---@type number|any
ReturnStmt.Return = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ReturnStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ReturnStmt:Pos() end

-- A Scope maintains the set of named language entities declared
-- in the scope and a link to the immediately surrounding (outer)
-- scope.
-- 
-- Deprecated: use the type checker [go/types] instead; see [Object].
---@class ast.Scope
local Scope = {}
ast.Scope = Scope

---check Type "*ast.Scope"
---@param value? any
---@return boolean
function Scope.Check(value) end

---create Go "ast.Scope"
---@param value? any
---@return ast.Scope|any "*ast.Scope"
function Scope.New(value) end

---create Go "ast.Scope"
---@param value? table|any
---@return ast.Scope|any "*ast.Scope"
function Scope.NewFromTable(value) end

---create Go "ast.Scope"
---@param value? string|any
---@return ast.Scope|any "*ast.Scope"
function Scope.NewFromJson(value) end

---create Go "ast.Scope"
---@param value? userdata|any
---@return ast.Scope|any "*ast.Scope"
function Scope.NewFromUserData(value) end

---Objects
---map[string]*ast.Object
---@type table|any
Scope.Objects = nil

---Outer
---*ast.Scope
---@type ast.Scope|any
Scope.Outer = nil


---Insert
---func(*ast.Object) *ast.Object
-- Insert attempts to insert a named object obj into the scope s.
-- If the scope already contains an object alt with the same name,
-- Insert leaves the scope unchanged and returns alt. Otherwise
-- it inserts obj and returns nil.
---@param obj ast.Object|any "*ast.Object"
---@return ast.Object|any alt "*ast.Object"
function Scope:Insert(obj) end


---Lookup
---func(string) *ast.Object
-- Lookup returns the object with the given name if it is
-- found in scope s, otherwise it returns nil. Outer scopes
-- are ignored.
---@param name string|any "string"
---@return ast.Object|any r1 "*ast.Object"
function Scope:Lookup(name) end


---String
---func() string
-- Debugging support
---@return string|any r1 "string"
function Scope:String() end

-- A SelectStmt node represents a select statement.
---@class ast.SelectStmt
local SelectStmt = {}
ast.SelectStmt = SelectStmt

---check Type "*ast.SelectStmt"
---@param value? any
---@return boolean
function SelectStmt.Check(value) end

---create Go "ast.SelectStmt"
---@param value? any
---@return ast.SelectStmt|any "*ast.SelectStmt"
function SelectStmt.New(value) end

---create Go "ast.SelectStmt"
---@param value? table|any
---@return ast.SelectStmt|any "*ast.SelectStmt"
function SelectStmt.NewFromTable(value) end

---create Go "ast.SelectStmt"
---@param value? string|any
---@return ast.SelectStmt|any "*ast.SelectStmt"
function SelectStmt.NewFromJson(value) end

---create Go "ast.SelectStmt"
---@param value? userdata|any
---@return ast.SelectStmt|any "*ast.SelectStmt"
function SelectStmt.NewFromUserData(value) end

---Body
---*ast.BlockStmt
-- CommClauses only
---@type ast.BlockStmt|any
SelectStmt.Body = nil

---Select
---token.Pos
-- position of "select" keyword
---@type number|any
SelectStmt.Select = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function SelectStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function SelectStmt:Pos() end

-- A SelectorExpr node represents an expression followed by a selector.
---@class ast.SelectorExpr
local SelectorExpr = {}
ast.SelectorExpr = SelectorExpr

---check Type "*ast.SelectorExpr"
---@param value? any
---@return boolean
function SelectorExpr.Check(value) end

---create Go "ast.SelectorExpr"
---@param value? any
---@return ast.SelectorExpr|any "*ast.SelectorExpr"
function SelectorExpr.New(value) end

---create Go "ast.SelectorExpr"
---@param value? table|any
---@return ast.SelectorExpr|any "*ast.SelectorExpr"
function SelectorExpr.NewFromTable(value) end

---create Go "ast.SelectorExpr"
---@param value? string|any
---@return ast.SelectorExpr|any "*ast.SelectorExpr"
function SelectorExpr.NewFromJson(value) end

---create Go "ast.SelectorExpr"
---@param value? userdata|any
---@return ast.SelectorExpr|any "*ast.SelectorExpr"
function SelectorExpr.NewFromUserData(value) end

---Sel
---*ast.Ident
-- field selector
---@type ast.Ident|any
SelectorExpr.Sel = nil

---X
---ast.Expr
-- expression
---@type ast.Expr|any
SelectorExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function SelectorExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function SelectorExpr:Pos() end

-- A SendStmt node represents a send statement.
---@class ast.SendStmt
local SendStmt = {}
ast.SendStmt = SendStmt

---check Type "*ast.SendStmt"
---@param value? any
---@return boolean
function SendStmt.Check(value) end

---create Go "ast.SendStmt"
---@param value? any
---@return ast.SendStmt|any "*ast.SendStmt"
function SendStmt.New(value) end

---create Go "ast.SendStmt"
---@param value? table|any
---@return ast.SendStmt|any "*ast.SendStmt"
function SendStmt.NewFromTable(value) end

---create Go "ast.SendStmt"
---@param value? string|any
---@return ast.SendStmt|any "*ast.SendStmt"
function SendStmt.NewFromJson(value) end

---create Go "ast.SendStmt"
---@param value? userdata|any
---@return ast.SendStmt|any "*ast.SendStmt"
function SendStmt.NewFromUserData(value) end

---Arrow
---token.Pos
-- position of "<-"
---@type number|any
SendStmt.Arrow = nil

---Chan
---ast.Expr
---@type ast.Expr|any
SendStmt.Chan = nil

---Value
---ast.Expr
---@type ast.Expr|any
SendStmt.Value = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function SendStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function SendStmt:Pos() end

-- A SliceExpr node represents an expression followed by slice indices.
---@class ast.SliceExpr
local SliceExpr = {}
ast.SliceExpr = SliceExpr

---check Type "*ast.SliceExpr"
---@param value? any
---@return boolean
function SliceExpr.Check(value) end

---create Go "ast.SliceExpr"
---@param value? any
---@return ast.SliceExpr|any "*ast.SliceExpr"
function SliceExpr.New(value) end

---create Go "ast.SliceExpr"
---@param value? table|any
---@return ast.SliceExpr|any "*ast.SliceExpr"
function SliceExpr.NewFromTable(value) end

---create Go "ast.SliceExpr"
---@param value? string|any
---@return ast.SliceExpr|any "*ast.SliceExpr"
function SliceExpr.NewFromJson(value) end

---create Go "ast.SliceExpr"
---@param value? userdata|any
---@return ast.SliceExpr|any "*ast.SliceExpr"
function SliceExpr.NewFromUserData(value) end

---High
---ast.Expr
-- end of slice range; or nil
---@type ast.Expr|any
SliceExpr.High = nil

---Lbrack
---token.Pos
-- position of "["
---@type number|any
SliceExpr.Lbrack = nil

---Low
---ast.Expr
-- begin of slice range; or nil
---@type ast.Expr|any
SliceExpr.Low = nil

---Max
---ast.Expr
-- maximum capacity of slice; or nil
---@type ast.Expr|any
SliceExpr.Max = nil

---Rbrack
---token.Pos
-- position of "]"
---@type number|any
SliceExpr.Rbrack = nil

---Slice3
---bool
-- true if 3-index slice (2 colons present)
---@type boolean|any
SliceExpr.Slice3 = nil

---X
---ast.Expr
-- expression
---@type ast.Expr|any
SliceExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function SliceExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function SliceExpr:Pos() end

-- The Spec type stands for any of *ImportSpec, *ValueSpec, and *TypeSpec.
---@class ast.Spec
local Spec = {}
ast.Spec = Spec

---check Type "ast.Spec"
---@param value? any
---@return boolean
function Spec.Check(value) end

---create Go "ast.Spec"
---@param value? any
---@return ast.Spec|any "ast.Spec"
function Spec.New(value) end

---create Go "ast.Spec"
---@param value? table|any
---@return ast.Spec|any "ast.Spec"
function Spec.NewFromTable(value) end

---create Go "ast.Spec"
---@param value? string|any
---@return ast.Spec|any "ast.Spec"
function Spec.NewFromJson(value) end

---create Go "ast.Spec"
---@param value? userdata|any
---@return ast.Spec|any "ast.Spec"
function Spec.NewFromUserData(value) end


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Spec:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Spec:Pos() end

-- A StarExpr node represents an expression of the form "*" Expression.
-- Semantically it could be a unary "*" expression, or a pointer type.
---@class ast.StarExpr
local StarExpr = {}
ast.StarExpr = StarExpr

---check Type "*ast.StarExpr"
---@param value? any
---@return boolean
function StarExpr.Check(value) end

---create Go "ast.StarExpr"
---@param value? any
---@return ast.StarExpr|any "*ast.StarExpr"
function StarExpr.New(value) end

---create Go "ast.StarExpr"
---@param value? table|any
---@return ast.StarExpr|any "*ast.StarExpr"
function StarExpr.NewFromTable(value) end

---create Go "ast.StarExpr"
---@param value? string|any
---@return ast.StarExpr|any "*ast.StarExpr"
function StarExpr.NewFromJson(value) end

---create Go "ast.StarExpr"
---@param value? userdata|any
---@return ast.StarExpr|any "*ast.StarExpr"
function StarExpr.NewFromUserData(value) end

---Star
---token.Pos
-- position of "*"
---@type number|any
StarExpr.Star = nil

---X
---ast.Expr
-- operand
---@type ast.Expr|any
StarExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function StarExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function StarExpr:Pos() end

-- All statement nodes implement the Stmt interface.
---@class ast.Stmt
local Stmt = {}
ast.Stmt = Stmt

---check Type "ast.Stmt"
---@param value? any
---@return boolean
function Stmt.Check(value) end

---create Go "ast.Stmt"
---@param value? any
---@return ast.Stmt|any "ast.Stmt"
function Stmt.New(value) end

---create Go "ast.Stmt"
---@param value? table|any
---@return ast.Stmt|any "ast.Stmt"
function Stmt.NewFromTable(value) end

---create Go "ast.Stmt"
---@param value? string|any
---@return ast.Stmt|any "ast.Stmt"
function Stmt.NewFromJson(value) end

---create Go "ast.Stmt"
---@param value? userdata|any
---@return ast.Stmt|any "ast.Stmt"
function Stmt.NewFromUserData(value) end


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function Stmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function Stmt:Pos() end

-- A StructType node represents a struct type.
---@class ast.StructType
local StructType = {}
ast.StructType = StructType

---check Type "*ast.StructType"
---@param value? any
---@return boolean
function StructType.Check(value) end

---create Go "ast.StructType"
---@param value? any
---@return ast.StructType|any "*ast.StructType"
function StructType.New(value) end

---create Go "ast.StructType"
---@param value? table|any
---@return ast.StructType|any "*ast.StructType"
function StructType.NewFromTable(value) end

---create Go "ast.StructType"
---@param value? string|any
---@return ast.StructType|any "*ast.StructType"
function StructType.NewFromJson(value) end

---create Go "ast.StructType"
---@param value? userdata|any
---@return ast.StructType|any "*ast.StructType"
function StructType.NewFromUserData(value) end

---Fields
---*ast.FieldList
-- list of field declarations
---@type ast.FieldList|any
StructType.Fields = nil

---Incomplete
---bool
-- true if (source) fields are missing in the Fields list
---@type boolean|any
StructType.Incomplete = nil

---Struct
---token.Pos
-- position of "struct" keyword
---@type number|any
StructType.Struct = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function StructType:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function StructType:Pos() end

-- A SwitchStmt node represents an expression switch statement.
---@class ast.SwitchStmt
local SwitchStmt = {}
ast.SwitchStmt = SwitchStmt

---check Type "*ast.SwitchStmt"
---@param value? any
---@return boolean
function SwitchStmt.Check(value) end

---create Go "ast.SwitchStmt"
---@param value? any
---@return ast.SwitchStmt|any "*ast.SwitchStmt"
function SwitchStmt.New(value) end

---create Go "ast.SwitchStmt"
---@param value? table|any
---@return ast.SwitchStmt|any "*ast.SwitchStmt"
function SwitchStmt.NewFromTable(value) end

---create Go "ast.SwitchStmt"
---@param value? string|any
---@return ast.SwitchStmt|any "*ast.SwitchStmt"
function SwitchStmt.NewFromJson(value) end

---create Go "ast.SwitchStmt"
---@param value? userdata|any
---@return ast.SwitchStmt|any "*ast.SwitchStmt"
function SwitchStmt.NewFromUserData(value) end

---Body
---*ast.BlockStmt
-- CaseClauses only
---@type ast.BlockStmt|any
SwitchStmt.Body = nil

---Init
---ast.Stmt
-- initialization statement; or nil
---@type ast.Stmt|any
SwitchStmt.Init = nil

---Switch
---token.Pos
-- position of "switch" keyword
---@type number|any
SwitchStmt.Switch = nil

---Tag
---ast.Expr
-- tag expression; or nil
---@type ast.Expr|any
SwitchStmt.Tag = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function SwitchStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function SwitchStmt:Pos() end

-- A TypeAssertExpr node represents an expression followed by a
-- type assertion.
---@class ast.TypeAssertExpr
local TypeAssertExpr = {}
ast.TypeAssertExpr = TypeAssertExpr

---check Type "*ast.TypeAssertExpr"
---@param value? any
---@return boolean
function TypeAssertExpr.Check(value) end

---create Go "ast.TypeAssertExpr"
---@param value? any
---@return ast.TypeAssertExpr|any "*ast.TypeAssertExpr"
function TypeAssertExpr.New(value) end

---create Go "ast.TypeAssertExpr"
---@param value? table|any
---@return ast.TypeAssertExpr|any "*ast.TypeAssertExpr"
function TypeAssertExpr.NewFromTable(value) end

---create Go "ast.TypeAssertExpr"
---@param value? string|any
---@return ast.TypeAssertExpr|any "*ast.TypeAssertExpr"
function TypeAssertExpr.NewFromJson(value) end

---create Go "ast.TypeAssertExpr"
---@param value? userdata|any
---@return ast.TypeAssertExpr|any "*ast.TypeAssertExpr"
function TypeAssertExpr.NewFromUserData(value) end

---Lparen
---token.Pos
-- position of "("
---@type number|any
TypeAssertExpr.Lparen = nil

---Rparen
---token.Pos
-- position of ")"
---@type number|any
TypeAssertExpr.Rparen = nil

---Type
---ast.Expr
-- asserted type; nil means type switch X.(type)
---@type ast.Expr|any
TypeAssertExpr.Type = nil

---X
---ast.Expr
-- expression
---@type ast.Expr|any
TypeAssertExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeAssertExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeAssertExpr:Pos() end

-- A TypeSpec node represents a type declaration (TypeSpec production).
---@class ast.TypeSpec
local TypeSpec = {}
ast.TypeSpec = TypeSpec

---check Type "*ast.TypeSpec"
---@param value? any
---@return boolean
function TypeSpec.Check(value) end

---create Go "ast.TypeSpec"
---@param value? any
---@return ast.TypeSpec|any "*ast.TypeSpec"
function TypeSpec.New(value) end

---create Go "ast.TypeSpec"
---@param value? table|any
---@return ast.TypeSpec|any "*ast.TypeSpec"
function TypeSpec.NewFromTable(value) end

---create Go "ast.TypeSpec"
---@param value? string|any
---@return ast.TypeSpec|any "*ast.TypeSpec"
function TypeSpec.NewFromJson(value) end

---create Go "ast.TypeSpec"
---@param value? userdata|any
---@return ast.TypeSpec|any "*ast.TypeSpec"
function TypeSpec.NewFromUserData(value) end

---Assign
---token.Pos
-- position of '=', if any
---@type number|any
TypeSpec.Assign = nil

---Comment
---*ast.CommentGroup
-- line comments; or nil
---@type ast.CommentGroup|any
TypeSpec.Comment = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
TypeSpec.Doc = nil

---Name
---*ast.Ident
-- type name
---@type ast.Ident|any
TypeSpec.Name = nil

---Type
---ast.Expr
-- *Ident, *ParenExpr, *SelectorExpr, *StarExpr, or any of the *XxxTypes
---@type ast.Expr|any
TypeSpec.Type = nil

---TypeParams
---*ast.FieldList
-- type parameters; or nil
---@type ast.FieldList|any
TypeSpec.TypeParams = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeSpec:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeSpec:Pos() end

-- A TypeSwitchStmt node represents a type switch statement.
---@class ast.TypeSwitchStmt
local TypeSwitchStmt = {}
ast.TypeSwitchStmt = TypeSwitchStmt

---check Type "*ast.TypeSwitchStmt"
---@param value? any
---@return boolean
function TypeSwitchStmt.Check(value) end

---create Go "ast.TypeSwitchStmt"
---@param value? any
---@return ast.TypeSwitchStmt|any "*ast.TypeSwitchStmt"
function TypeSwitchStmt.New(value) end

---create Go "ast.TypeSwitchStmt"
---@param value? table|any
---@return ast.TypeSwitchStmt|any "*ast.TypeSwitchStmt"
function TypeSwitchStmt.NewFromTable(value) end

---create Go "ast.TypeSwitchStmt"
---@param value? string|any
---@return ast.TypeSwitchStmt|any "*ast.TypeSwitchStmt"
function TypeSwitchStmt.NewFromJson(value) end

---create Go "ast.TypeSwitchStmt"
---@param value? userdata|any
---@return ast.TypeSwitchStmt|any "*ast.TypeSwitchStmt"
function TypeSwitchStmt.NewFromUserData(value) end

---Assign
---ast.Stmt
-- x := y.(type) or y.(type)
---@type ast.Stmt|any
TypeSwitchStmt.Assign = nil

---Body
---*ast.BlockStmt
-- CaseClauses only
---@type ast.BlockStmt|any
TypeSwitchStmt.Body = nil

---Init
---ast.Stmt
-- initialization statement; or nil
---@type ast.Stmt|any
TypeSwitchStmt.Init = nil

---Switch
---token.Pos
-- position of "switch" keyword
---@type number|any
TypeSwitchStmt.Switch = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeSwitchStmt:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function TypeSwitchStmt:Pos() end

-- A UnaryExpr node represents a unary expression.
-- Unary "*" expressions are represented via StarExpr nodes.
---@class ast.UnaryExpr
local UnaryExpr = {}
ast.UnaryExpr = UnaryExpr

---check Type "*ast.UnaryExpr"
---@param value? any
---@return boolean
function UnaryExpr.Check(value) end

---create Go "ast.UnaryExpr"
---@param value? any
---@return ast.UnaryExpr|any "*ast.UnaryExpr"
function UnaryExpr.New(value) end

---create Go "ast.UnaryExpr"
---@param value? table|any
---@return ast.UnaryExpr|any "*ast.UnaryExpr"
function UnaryExpr.NewFromTable(value) end

---create Go "ast.UnaryExpr"
---@param value? string|any
---@return ast.UnaryExpr|any "*ast.UnaryExpr"
function UnaryExpr.NewFromJson(value) end

---create Go "ast.UnaryExpr"
---@param value? userdata|any
---@return ast.UnaryExpr|any "*ast.UnaryExpr"
function UnaryExpr.NewFromUserData(value) end

---Op
---token.Token
-- operator
---@type number|any
UnaryExpr.Op = nil

---OpPos
---token.Pos
-- position of Op
---@type number|any
UnaryExpr.OpPos = nil

---X
---ast.Expr
-- operand
---@type ast.Expr|any
UnaryExpr.X = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function UnaryExpr:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function UnaryExpr:Pos() end

-- A ValueSpec node represents a constant or variable declaration
-- (ConstSpec or VarSpec production).
---@class ast.ValueSpec
local ValueSpec = {}
ast.ValueSpec = ValueSpec

---check Type "*ast.ValueSpec"
---@param value? any
---@return boolean
function ValueSpec.Check(value) end

---create Go "ast.ValueSpec"
---@param value? any
---@return ast.ValueSpec|any "*ast.ValueSpec"
function ValueSpec.New(value) end

---create Go "ast.ValueSpec"
---@param value? table|any
---@return ast.ValueSpec|any "*ast.ValueSpec"
function ValueSpec.NewFromTable(value) end

---create Go "ast.ValueSpec"
---@param value? string|any
---@return ast.ValueSpec|any "*ast.ValueSpec"
function ValueSpec.NewFromJson(value) end

---create Go "ast.ValueSpec"
---@param value? userdata|any
---@return ast.ValueSpec|any "*ast.ValueSpec"
function ValueSpec.NewFromUserData(value) end

---Comment
---*ast.CommentGroup
-- line comments; or nil
---@type ast.CommentGroup|any
ValueSpec.Comment = nil

---Doc
---*ast.CommentGroup
-- associated documentation; or nil
---@type ast.CommentGroup|any
ValueSpec.Doc = nil

---Names
---[]*ast.Ident
-- value names (len(Names) > 0)
---@type ast.Ident[]|any
ValueSpec.Names = nil

---Type
---ast.Expr
-- value type; or nil
---@type ast.Expr|any
ValueSpec.Type = nil

---Values
---[]ast.Expr
-- initial values; or nil
---@type ast.Expr[]|any
ValueSpec.Values = nil


---End
---func() token.Pos
---@return number|any r1 "token.Pos"
function ValueSpec:End() end


---Pos
---func() token.Pos
---@return number|any r1 "token.Pos"
function ValueSpec:Pos() end

-- A Visitor's Visit method is invoked for each node encountered by [Walk].
-- If the result visitor w is not nil, [Walk] visits each of the children
-- of node with the visitor w, followed by a call of w.Visit(nil).
---@class ast.Visitor
local Visitor = {}
ast.Visitor = Visitor

---check Type "ast.Visitor"
---@param value? any
---@return boolean
function Visitor.Check(value) end

---create Go "ast.Visitor"
---@param value? any
---@return ast.Visitor|any "ast.Visitor"
function Visitor.New(value) end

---create Go "ast.Visitor"
---@param value? table|any
---@return ast.Visitor|any "ast.Visitor"
function Visitor.NewFromTable(value) end

---create Go "ast.Visitor"
---@param value? string|any
---@return ast.Visitor|any "ast.Visitor"
function Visitor.NewFromJson(value) end

---create Go "ast.Visitor"
---@param value? userdata|any
---@return ast.Visitor|any "ast.Visitor"
function Visitor.NewFromUserData(value) end


---Visit
---func(ast.Node) ast.Visitor
---@param node ast.Node|any "ast.Node"
---@return ast.Visitor|any w "ast.Visitor"
function Visitor:Visit(node) end


-- FileExports trims the AST for a Go source file in place such that
-- only exported nodes remain: all top-level identifiers which are not exported
-- and their associated information (such as type, initial value, or function
-- body) are removed. Non-exported fields and methods of exported types are
-- stripped. The [File.Comments] list is not changed.
-- 
-- FileExports reports whether there are exported declarations.

---FileExports
---func(*ast.File) bool
-- FileExports trims the AST for a Go source file in place such that
-- only exported nodes remain: all top-level identifiers which are not exported
-- and their associated information (such as type, initial value, or function
-- body) are removed. Non-exported fields and methods of exported types are
-- stripped. The [File.Comments] list is not changed.
-- 
-- FileExports reports whether there are exported declarations.
---@param src ast.File|any "*ast.File"
---@return boolean|any r1 "bool"
function ast.FileExports(src) end


-- FilterDecl trims the AST for a Go declaration in place by removing
-- all names (including struct field and interface method names, but
-- not from parameter lists) that don't pass through the filter f.
-- 
-- FilterDecl reports whether there are any declared names left after
-- filtering.

---FilterDecl
---func(ast.Decl, ast.Filter) bool
-- FilterDecl trims the AST for a Go declaration in place by removing
-- all names (including struct field and interface method names, but
-- not from parameter lists) that don't pass through the filter f.
-- 
-- FilterDecl reports whether there are any declared names left after
-- filtering.
---@param decl ast.Decl|any "ast.Decl"
---@param f ast.Filter|any "ast.Filter"
---@return boolean|any r1 "bool"
function ast.FilterDecl(decl, f) end


-- FilterFile trims the AST for a Go file in place by removing all
-- names from top-level declarations (including struct field and
-- interface method names, but not from parameter lists) that don't
-- pass through the filter f. If the declaration is empty afterwards,
-- the declaration is removed from the AST. Import declarations are
-- always removed. The [File.Comments] list is not changed.
-- 
-- FilterFile reports whether there are any top-level declarations
-- left after filtering.

---FilterFile
---func(*ast.File, ast.Filter) bool
-- FilterFile trims the AST for a Go file in place by removing all
-- names from top-level declarations (including struct field and
-- interface method names, but not from parameter lists) that don't
-- pass through the filter f. If the declaration is empty afterwards,
-- the declaration is removed from the AST. Import declarations are
-- always removed. The [File.Comments] list is not changed.
-- 
-- FilterFile reports whether there are any top-level declarations
-- left after filtering.
---@param src ast.File|any "*ast.File"
---@param f ast.Filter|any "ast.Filter"
---@return boolean|any r1 "bool"
function ast.FilterFile(src, f) end


-- FilterPackage trims the AST for a Go package in place by removing
-- all names from top-level declarations (including struct field and
-- interface method names, but not from parameter lists) that don't
-- pass through the filter f. If the declaration is empty afterwards,
-- the declaration is removed from the AST. The pkg.Files list is not
-- changed, so that file names and top-level package comments don't get
-- lost.
-- 
-- FilterPackage reports whether there are any top-level declarations
-- left after filtering.

---FilterPackage
---func(*ast.Package, ast.Filter) bool
-- FilterPackage trims the AST for a Go package in place by removing
-- all names from top-level declarations (including struct field and
-- interface method names, but not from parameter lists) that don't
-- pass through the filter f. If the declaration is empty afterwards,
-- the declaration is removed from the AST. The pkg.Files list is not
-- changed, so that file names and top-level package comments don't get
-- lost.
-- 
-- FilterPackage reports whether there are any top-level declarations
-- left after filtering.
---@param pkg ast.Package|any "*ast.Package"
---@param f ast.Filter|any "ast.Filter"
---@return boolean|any r1 "bool"
function ast.FilterPackage(pkg, f) end


-- Fprint prints the (sub-)tree starting at AST node x to w.
-- If fset != nil, position information is interpreted relative
-- to that file set. Otherwise positions are printed as integer
-- values (file set specific offsets).
-- 
-- A non-nil [FieldFilter] f may be provided to control the output:
-- struct fields for which f(fieldname, fieldvalue) is true are
-- printed; all others are filtered from the output. Unexported
-- struct fields are never printed.

---Fprint
---func(io.Writer, *token.FileSet, any, ast.FieldFilter) error
-- Fprint prints the (sub-)tree starting at AST node x to w.
-- If fset != nil, position information is interpreted relative
-- to that file set. Otherwise positions are printed as integer
-- values (file set specific offsets).
-- 
-- A non-nil [FieldFilter] f may be provided to control the output:
-- struct fields for which f(fieldname, fieldvalue) is true are
-- printed; all others are filtered from the output. Unexported
-- struct fields are never printed.
---@param w io.Writer|any "io.Writer"
---@param fset token.FileSet|any "*token.FileSet"
---@param x any|any "any"
---@param f ast.FieldFilter|any "ast.FieldFilter"
---@return string|nil|any r1 "error"
function ast.Fprint(w, fset, x, f) end


-- Inspect traverses an AST in depth-first order: It starts by calling
-- f(node); node must not be nil. If f returns true, Inspect invokes f
-- recursively for each of the non-nil children of node, followed by a
-- call of f(nil).

---Inspect
---func(ast.Node, func(ast.Node) bool)
-- Inspect traverses an AST in depth-first order: It starts by calling
-- f(node); node must not be nil. If f returns true, Inspect invokes f
-- recursively for each of the non-nil children of node, followed by a
-- call of f(nil).
---@param node ast.Node|any "ast.Node"
---@param f function|any "func(ast.Node) bool"
function ast.Inspect(node, f) end


-- IsExported reports whether name starts with an upper-case letter.

---IsExported
---func(string) bool
-- IsExported reports whether name starts with an upper-case letter.
---@param name string|any "string"
---@return boolean|any r1 "bool"
function ast.IsExported(name) end


-- IsGenerated reports whether the file was generated by a program,
-- not handwritten, by detecting the special comment described
-- at https:--go.dev/s/generatedcode.
-- 
-- The syntax tree must have been parsed with the [parser.ParseComments] flag.
-- Example:
-- 
-- 	f, err := parser.ParseFile(fset, filename, src, parser.ParseComments|parser.PackageClauseOnly)
-- 	if err != nil { ... }
-- 	gen := ast.IsGenerated(f)

---IsGenerated
---func(*ast.File) bool
-- IsGenerated reports whether the file was generated by a program,
-- not handwritten, by detecting the special comment described
-- at https:--go.dev/s/generatedcode.
-- 
-- The syntax tree must have been parsed with the [parser.ParseComments] flag.
-- Example:
-- 
-- 	f, err := parser.ParseFile(fset, filename, src, parser.ParseComments|parser.PackageClauseOnly)
-- 	if err != nil { ... }
-- 	gen := ast.IsGenerated(f)
---@param file ast.File|any "*ast.File"
---@return boolean|any r1 "bool"
function ast.IsGenerated(file) end


-- MergePackageFiles creates a file AST by merging the ASTs of the
-- files belonging to a package. The mode flags control merging behavior.

---MergePackageFiles
---func(*ast.Package, ast.MergeMode) *ast.File
-- MergePackageFiles creates a file AST by merging the ASTs of the
-- files belonging to a package. The mode flags control merging behavior.
---@param pkg ast.Package|any "*ast.Package"
---@param mode number|any "ast.MergeMode"
---@return ast.File|any r1 "*ast.File"
function ast.MergePackageFiles(pkg, mode) end


-- NewCommentMap creates a new comment map by associating comment groups
-- of the comments list with the nodes of the AST specified by node.
-- 
-- A comment group g is associated with a node n if:
-- 
--   - g starts on the same line as n ends
--   - g starts on the line immediately following n, and there is
--     at least one empty line after g and before the next node
--   - g starts before n and is not associated to the node before n
--     via the previous rules
-- 
-- NewCommentMap tries to associate a comment group to the "largest"
-- node possible: For instance, if the comment is a line comment
-- trailing an assignment, the comment is associated with the entire
-- assignment rather than just the last operand in the assignment.

---NewCommentMap
---func(*token.FileSet, ast.Node, []*ast.CommentGroup) ast.CommentMap
-- NewCommentMap creates a new comment map by associating comment groups
-- of the comments list with the nodes of the AST specified by node.
-- 
-- A comment group g is associated with a node n if:
-- 
--   - g starts on the same line as n ends
--   - g starts on the line immediately following n, and there is
--     at least one empty line after g and before the next node
--   - g starts before n and is not associated to the node before n
--     via the previous rules
-- 
-- NewCommentMap tries to associate a comment group to the "largest"
-- node possible: For instance, if the comment is a line comment
-- trailing an assignment, the comment is associated with the entire
-- assignment rather than just the last operand in the assignment.
---@param fset token.FileSet|any "*token.FileSet"
---@param node ast.Node|any "ast.Node"
---@param comments ast.CommentGroup[]|any "[]*ast.CommentGroup"
---@return ast.CommentMap|any r1 "ast.CommentMap"
function ast.NewCommentMap(fset, node, comments) end


-- NewIdent creates a new [Ident] without position.
-- Useful for ASTs generated by code other than the Go parser.

---NewIdent
---func(string) *ast.Ident
-- NewIdent creates a new [Ident] without position.
-- Useful for ASTs generated by code other than the Go parser.
---@param name string|any "string"
---@return ast.Ident|any r1 "*ast.Ident"
function ast.NewIdent(name) end


-- NewObj creates a new object of a given kind and name.

---NewObj
---func(ast.ObjKind, string) *ast.Object
-- NewObj creates a new object of a given kind and name.
---@param kind number|any "ast.ObjKind"
---@param name string|any "string"
---@return ast.Object|any r1 "*ast.Object"
function ast.NewObj(kind, name) end


-- NewPackage creates a new [Package] node from a set of [File] nodes. It resolves
-- unresolved identifiers across files and updates each file's Unresolved list
-- accordingly. If a non-nil importer and universe scope are provided, they are
-- used to resolve identifiers not declared in any of the package files. Any
-- remaining unresolved identifiers are reported as undeclared. If the files
-- belong to different packages, one package name is selected and files with
-- different package names are reported and then ignored.
-- The result is a package node and a [scanner.ErrorList] if there were errors.
-- 
-- Deprecated: use the type checker [go/types] instead; see [Object].

---NewPackage
---func(*token.FileSet, map[string]*ast.File, ast.Importer, *ast.Scope) (*ast.Package, error)
-- NewPackage creates a new [Package] node from a set of [File] nodes. It resolves
-- unresolved identifiers across files and updates each file's Unresolved list
-- accordingly. If a non-nil importer and universe scope are provided, they are
-- used to resolve identifiers not declared in any of the package files. Any
-- remaining unresolved identifiers are reported as undeclared. If the files
-- belong to different packages, one package name is selected and files with
-- different package names are reported and then ignored.
-- The result is a package node and a [scanner.ErrorList] if there were errors.
-- 
-- Deprecated: use the type checker [go/types] instead; see [Object].
---@param fset token.FileSet|any "*token.FileSet"
---@param files table|any "map[string]*ast.File"
---@param importer ast.Importer|any "ast.Importer"
---@param universe ast.Scope|any "*ast.Scope"
---@return ast.Package|any r1 "*ast.Package"
---@return string|nil|any r2 "error"
function ast.NewPackage(fset, files, importer, universe) end


-- NewScope creates a new scope nested in the outer scope.

---NewScope
---func(*ast.Scope) *ast.Scope
-- NewScope creates a new scope nested in the outer scope.
---@param outer ast.Scope|any "*ast.Scope"
---@return ast.Scope|any r1 "*ast.Scope"
function ast.NewScope(outer) end


-- NotNilFilter is a [FieldFilter] that returns true for field values
-- that are not nil; it returns false otherwise.

---NotNilFilter
---func(string, reflect.Value) bool
-- NotNilFilter is a [FieldFilter] that returns true for field values
-- that are not nil; it returns false otherwise.
---@param _ string|any "string"
---@param v reflect.Value|any "reflect.Value"
---@return boolean|any r1 "bool"
function ast.NotNilFilter(_, v) end


-- PackageExports trims the AST for a Go package in place such that
-- only exported nodes remain. The pkg.Files list is not changed, so that
-- file names and top-level package comments don't get lost.
-- 
-- PackageExports reports whether there are exported declarations;
-- it returns false otherwise.

---PackageExports
---func(*ast.Package) bool
-- PackageExports trims the AST for a Go package in place such that
-- only exported nodes remain. The pkg.Files list is not changed, so that
-- file names and top-level package comments don't get lost.
-- 
-- PackageExports reports whether there are exported declarations;
-- it returns false otherwise.
---@param pkg ast.Package|any "*ast.Package"
---@return boolean|any r1 "bool"
function ast.PackageExports(pkg) end


-- Preorder returns an iterator over all the nodes of the syntax tree
-- beneath (and including) the specified root, in depth-first
-- preorder.
-- 
-- For greater control over the traversal of each subtree, use [Inspect].

---Preorder
---func(ast.Node) iter.Seq
-- Preorder returns an iterator over all the nodes of the syntax tree
-- beneath (and including) the specified root, in depth-first
-- preorder.
-- 
-- For greater control over the traversal of each subtree, use [Inspect].
---@param root ast.Node|any "ast.Node"
---@return iter.Seq[ast.Node]|any r1 "iter.Seq"
function ast.Preorder(root) end


-- Print prints x to standard output, skipping nil fields.
-- Print(fset, x) is the same as Fprint(os.Stdout, fset, x, NotNilFilter).

---Print
---func(*token.FileSet, any) error
-- Print prints x to standard output, skipping nil fields.
-- Print(fset, x) is the same as Fprint(os.Stdout, fset, x, NotNilFilter).
---@param fset token.FileSet|any "*token.FileSet"
---@param x any|any "any"
---@return string|nil|any r1 "error"
function ast.Print(fset, x) end


-- SortImports sorts runs of consecutive import lines in import blocks in f.
-- It also removes duplicate imports when it is possible to do so without data loss.

---SortImports
---func(*token.FileSet, *ast.File)
-- SortImports sorts runs of consecutive import lines in import blocks in f.
-- It also removes duplicate imports when it is possible to do so without data loss.
---@param fset token.FileSet|any "*token.FileSet"
---@param f ast.File|any "*ast.File"
function ast.SortImports(fset, f) end


-- Unparen returns the expression with any enclosing parentheses removed.

---Unparen
---func(ast.Expr) ast.Expr
-- Unparen returns the expression with any enclosing parentheses removed.
---@param e ast.Expr|any "ast.Expr"
---@return ast.Expr|any r1 "ast.Expr"
function ast.Unparen(e) end


-- Walk traverses an AST in depth-first order: It starts by calling
-- v.Visit(node); node must not be nil. If the visitor w returned by
-- v.Visit(node) is not nil, Walk is invoked recursively with visitor
-- w for each of the non-nil children of node, followed by a call of
-- w.Visit(nil).

---Walk
---func(ast.Visitor, ast.Node)
-- Walk traverses an AST in depth-first order: It starts by calling
-- v.Visit(node); node must not be nil. If the visitor w returned by
-- v.Visit(node) is not nil, Walk is invoked recursively with visitor
-- w for each of the non-nil children of node, followed by a call of
-- w.Visit(nil).
---@param v ast.Visitor|any "ast.Visitor"
---@param node ast.Node|any "ast.Node"
function ast.Walk(v, node) end


---Bad
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Bad = nil

---Con
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Con = nil

---FilterFuncDuplicates
---ast.MergeMode
-- If set, duplicate function declarations are excluded.
---@type number|any
ast.FilterFuncDuplicates = nil

---FilterImportDuplicates
---ast.MergeMode
-- If set, duplicate import declarations are excluded.
---@type number|any
ast.FilterImportDuplicates = nil

---FilterUnassociatedComments
---ast.MergeMode
-- If set, comments that are not associated with a specific
-- AST node (as Doc or Comment) are excluded.
---@type number|any
ast.FilterUnassociatedComments = nil

---Fun
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Fun = nil

---Lbl
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Lbl = nil

---Pkg
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Pkg = nil

---RECV
---ast.ChanDir
---@type number|any
ast.RECV = nil

---SEND
---ast.ChanDir
---@type number|any
ast.SEND = nil

---Typ
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Typ = nil

---Var
---ast.ObjKind
-- The list of possible [Object] kinds.
---@type number|any
ast.Var = nil


return ast