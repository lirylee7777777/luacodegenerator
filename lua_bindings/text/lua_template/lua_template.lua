---@meta

error("DO NOT REQUIRE THIS FILE")


---@class template
template = {}

-- ExecError is the custom error type returned when Execute has an
-- error evaluating its template. (If a write error occurs, the actual
-- error is returned; it will not be of type ExecError.)
---@class template.ExecError
local ExecError = {}
template.ExecError = ExecError

---check Type "*template.ExecError"
---@param value? any
---@return boolean
function ExecError.Check(value) end

---create Go "template.ExecError"
---@param value? any
---@return template.ExecError|any "*template.ExecError"
function ExecError.New(value) end

---create Go "template.ExecError"
---@param value? table|any
---@return template.ExecError|any "*template.ExecError"
function ExecError.NewFromTable(value) end

---create Go "template.ExecError"
---@param value? string|any
---@return template.ExecError|any "*template.ExecError"
function ExecError.NewFromJson(value) end

---create Go "template.ExecError"
---@param value? userdata|any
---@return template.ExecError|any "*template.ExecError"
function ExecError.NewFromUserData(value) end

---Err
---error
-- Pre-formatted error.
---@type string|nil|any
ExecError.Err = nil

---Name
---string
-- Name of template.
---@type string|any
ExecError.Name = nil


---Error
---func() string
---@return string|any r1 "string"
function ExecError:Error() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function ExecError:Unwrap() end

-- FuncMap is the type of the map defining the mapping from names to functions.
-- Each function must have either a single return value, or two return values of
-- which the second has type error. In that case, if the second (error)
-- return value evaluates to non-nil during execution, execution terminates and
-- Execute returns that error.
-- 
-- Errors returned by Execute wrap the underlying error; call [errors.As] to
-- unwrap them.
-- 
-- When template execution invokes a function with an argument list, that list
-- must be assignable to the function's parameter types. Functions meant to
-- apply to arguments of arbitrary type can use parameters of type interface{} or
-- of type [reflect.Value]. Similarly, functions meant to return a result of arbitrary
-- type can return interface{} or [reflect.Value].
---@class template.FuncMap
local FuncMap = {}
template.FuncMap = FuncMap

---check Type "template.FuncMap"
---@param value? any
---@return boolean
function FuncMap.Check(value) end

---create Go "template.FuncMap"
---@param value? any
---@return template.FuncMap|any "template.FuncMap"
function FuncMap.New(value) end

---create Go "template.FuncMap"
---@param value? table|any
---@return template.FuncMap|any "template.FuncMap"
function FuncMap.NewFromTable(value) end

---create Go "template.FuncMap"
---@param value? string|any
---@return template.FuncMap|any "template.FuncMap"
function FuncMap.NewFromJson(value) end

---create Go "template.FuncMap"
---@param value? userdata|any
---@return template.FuncMap|any "template.FuncMap"
function FuncMap.NewFromUserData(value) end

-- Template is the representation of a parsed template. The *parse.Tree
-- field is exported only for use by [html/template] and should be treated
-- as unexported by all other clients.
---@class template.Template
local Template = {}
template.Template = Template

---check Type "*template.Template"
---@param value? any
---@return boolean
function Template.Check(value) end

---create Go "template.Template"
---@param value? any
---@return template.Template|any "*template.Template"
function Template.New(value) end

---create Go "template.Template"
---@param value? table|any
---@return template.Template|any "*template.Template"
function Template.NewFromTable(value) end

---create Go "template.Template"
---@param value? string|any
---@return template.Template|any "*template.Template"
function Template.NewFromJson(value) end

---create Go "template.Template"
---@param value? userdata|any
---@return template.Template|any "*template.Template"
function Template.NewFromUserData(value) end

---Tree
---*parse.Tree
---@type parse.Tree|any
Template.Tree = nil

---common
---*template.common
---@type template.common|any
Template.common = nil


---AddParseTree
---func(string, *parse.Tree) (*template.Template, error)
-- AddParseTree associates the argument parse tree with the template t, giving
-- it the specified name. If the template has not been defined, this tree becomes
-- its definition. If it has been defined and already has that name, the existing
-- definition is replaced; otherwise a new template is created, defined, and returned.
---@param name string|any "string"
---@param tree parse.Tree|any "*parse.Tree"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:AddParseTree(name, tree) end


---Clone
---func() (*template.Template, error)
-- Clone returns a duplicate of the template, including all associated
-- templates. The actual representation is not copied, but the name space of
-- associated templates is, so further calls to [Template.Parse] in the copy will add
-- templates to the copy but not to the original. Clone can be used to prepare
-- common templates and use them with variant definitions for other templates
-- by adding the variants after the clone is made.
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:Clone() end


---DefinedTemplates
---func() string
-- DefinedTemplates returns a string listing the defined templates,
-- prefixed by the string "; defined templates are: ". If there are none,
-- it returns the empty string. For generating an error message here
-- and in [html/template].
---@return string|any r1 "string"
function Template:DefinedTemplates() end


---Delims
---func(string, string) *template.Template
-- Delims sets the action delimiters to the specified strings, to be used in
-- subsequent calls to [Template.Parse], [Template.ParseFiles], or [Template.ParseGlob]. Nested template
-- definitions will inherit the settings. An empty delimiter stands for the
-- corresponding default: {{ or }}.
-- The return value is the template, so calls can be chained.
---@param left string|any "string"
---@param right string|any "string"
---@return template.Template|any r1 "*template.Template"
function Template:Delims(left, right) end


---Execute
---func(io.Writer, any) error
-- Execute applies a parsed template to the specified data object,
-- and writes the output to wr.
-- If an error occurs executing the template or writing its output,
-- execution stops, but partial results may already have been written to
-- the output writer.
-- A template may be executed safely in parallel, although if parallel
-- executions share a Writer the output may be interleaved.
-- 
-- If data is a [reflect.Value], the template applies to the concrete
-- value that the reflect.Value holds, as in [fmt.Print].
---@param wr io.Writer|any "io.Writer"
---@param data any|any "any"
---@return string|nil|any r1 "error"
function Template:Execute(wr, data) end


---ExecuteTemplate
---func(io.Writer, string, any) error
-- ExecuteTemplate applies the template associated with t that has the given name
-- to the specified data object and writes the output to wr.
-- If an error occurs executing the template or writing its output,
-- execution stops, but partial results may already have been written to
-- the output writer.
-- A template may be executed safely in parallel, although if parallel
-- executions share a Writer the output may be interleaved.
---@param wr io.Writer|any "io.Writer"
---@param name string|any "string"
---@param data any|any "any"
---@return string|nil|any r1 "error"
function Template:ExecuteTemplate(wr, name, data) end


---Funcs
---func(template.FuncMap) *template.Template
-- Funcs adds the elements of the argument map to the template's function map.
-- It must be called before the template is parsed.
-- It panics if a value in the map is not a function with appropriate return
-- type or if the name cannot be used syntactically as a function in a template.
-- It is legal to overwrite elements of the map. The return value is the template,
-- so calls can be chained.
---@param funcMap template.FuncMap|any "template.FuncMap"
---@return template.Template|any r1 "*template.Template"
function Template:Funcs(funcMap) end


---Lookup
---func(string) *template.Template
-- Lookup returns the template with the given name that is associated with t.
-- It returns nil if there is no such template or the template has no definition.
---@param name string|any "string"
---@return template.Template|any r1 "*template.Template"
function Template:Lookup(name) end


---Name
---func() string
-- Name returns the name of the template.
---@return string|any r1 "string"
function Template:Name() end


---New
---func(string) *template.Template
-- New allocates a new, undefined template associated with the given one and with the same
-- delimiters. The association, which is transitive, allows one template to
-- invoke another with a {{template}} action.
-- 
-- Because associated templates share underlying data, template construction
-- cannot be done safely in parallel. Once the templates are constructed, they
-- can be executed in parallel.
---@param name string|any "string"
---@return template.Template|any r1 "*template.Template"
function Template:New(name) end


---Option
---func(...string) *template.Template
-- Option sets options for the template. Options are described by
-- strings, either a simple string or "key=value". There can be at
-- most one equals sign in an option string. If the option string
-- is unrecognized or otherwise invalid, Option panics.
-- 
-- Known options:
-- 
-- missingkey: Control the behavior during execution if a map is
-- indexed with a key that is not present in the map.
-- 
-- 	"missingkey=default" or "missingkey=invalid"
-- 		The default behavior: Do nothing and continue execution.
-- 		If printed, the result of the index operation is the string
-- 		"<no value>".
-- 	"missingkey=zero"
-- 		The operation returns the zero value for the map type's element.
-- 	"missingkey=error"
-- 		Execution stops immediately with an error.
---@param ... string|any "[]string"
---@return template.Template|any r1 "*template.Template"
function Template:Option(...) end


---Parse
---func(string) (*template.Template, error)
-- Parse parses text as a template body for t.
-- Named template definitions ({{define ...}} or {{block ...}} statements) in text
-- define additional templates associated with t and are removed from the
-- definition of t itself.
-- 
-- Templates can be redefined in successive calls to Parse.
-- A template definition with a body containing only white space and comments
-- is considered empty and will not replace an existing template's body.
-- This allows using Parse to add new named template definitions without
-- overwriting the main template body.
---@param text string|any "string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:Parse(text) end


---ParseFS
---func(fs.FS, ...string) (*template.Template, error)
-- ParseFS is like [Template.ParseFiles] or [Template.ParseGlob] but reads from the file system fsys
-- instead of the host operating system's file system.
-- It accepts a list of glob patterns (see [path.Match]).
-- (Note that most file names serve as glob patterns matching only themselves.)
---@param fsys fs.FS|any "fs.FS"
---@param ... string|any "[]string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:ParseFS(fsys, ...) end


---ParseFiles
---func(...string) (*template.Template, error)
-- ParseFiles parses the named files and associates the resulting templates with
-- t. If an error occurs, parsing stops and the returned template is nil;
-- otherwise it is t. There must be at least one file.
-- Since the templates created by ParseFiles are named by the base
-- (see [filepath.Base]) names of the argument files, t should usually have the
-- name of one of the (base) names of the files. If it does not, depending on
-- t's contents before calling ParseFiles, t.Execute may fail. In that
-- case use t.ExecuteTemplate to execute a valid template.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.
---@param ... string|any "[]string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:ParseFiles(...) end


---ParseGlob
---func(string) (*template.Template, error)
-- ParseGlob parses the template definitions in the files identified by the
-- pattern and associates the resulting templates with t. The files are matched
-- according to the semantics of [filepath.Match], and the pattern must match at
-- least one file. ParseGlob is equivalent to calling [Template.ParseFiles] with
-- the list of files matched by the pattern.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.
---@param pattern string|any "string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function Template:ParseGlob(pattern) end


---Templates
---func() []*template.Template
-- Templates returns a slice of defined templates associated with t.
---@return template.Template[]|any r1 "[]*template.Template"
function Template:Templates() end


-- HTMLEscape writes to w the escaped HTML equivalent of the plain text data b.

---HTMLEscape
---func(io.Writer, []byte)
-- HTMLEscape writes to w the escaped HTML equivalent of the plain text data b.
---@param w io.Writer|any "io.Writer"
---@param b string|any "[]byte"
function template.HTMLEscape(w, b) end


-- HTMLEscapeString returns the escaped HTML equivalent of the plain text data s.

---HTMLEscapeString
---func(string) string
-- HTMLEscapeString returns the escaped HTML equivalent of the plain text data s.
---@param s string|any "string"
---@return string|any r1 "string"
function template.HTMLEscapeString(s) end


-- HTMLEscaper returns the escaped HTML equivalent of the textual
-- representation of its arguments.

---HTMLEscaper
---func(...any) string
-- HTMLEscaper returns the escaped HTML equivalent of the textual
-- representation of its arguments.
---@param ... any|any "[]any"
---@return string|any r1 "string"
function template.HTMLEscaper(...) end


-- IsTrue reports whether the value is 'true', in the sense of not the zero of its type,
-- and whether the value has a meaningful truth value. This is the definition of
-- truth used by if and other such actions.

---IsTrue
---func(any) (bool, bool)
-- IsTrue reports whether the value is 'true', in the sense of not the zero of its type,
-- and whether the value has a meaningful truth value. This is the definition of
-- truth used by if and other such actions.
---@param val any|any "any"
---@return boolean|any truth "bool"
---@return boolean|any ok "bool"
function template.IsTrue(val) end


-- JSEscape writes to w the escaped JavaScript equivalent of the plain text data b.

---JSEscape
---func(io.Writer, []byte)
-- JSEscape writes to w the escaped JavaScript equivalent of the plain text data b.
---@param w io.Writer|any "io.Writer"
---@param b string|any "[]byte"
function template.JSEscape(w, b) end


-- JSEscapeString returns the escaped JavaScript equivalent of the plain text data s.

---JSEscapeString
---func(string) string
-- JSEscapeString returns the escaped JavaScript equivalent of the plain text data s.
---@param s string|any "string"
---@return string|any r1 "string"
function template.JSEscapeString(s) end


-- JSEscaper returns the escaped JavaScript equivalent of the textual
-- representation of its arguments.

---JSEscaper
---func(...any) string
-- JSEscaper returns the escaped JavaScript equivalent of the textual
-- representation of its arguments.
---@param ... any|any "[]any"
---@return string|any r1 "string"
function template.JSEscaper(...) end


-- Must is a helper that wraps a call to a function returning ([*Template], error)
-- and panics if the error is non-nil. It is intended for use in variable
-- initializations such as
-- 
-- 	var t = template.Must(template.New("name").Parse("text"))

---Must
---func(*template.Template, error) *template.Template
-- Must is a helper that wraps a call to a function returning ([*Template], error)
-- and panics if the error is non-nil. It is intended for use in variable
-- initializations such as
-- 
-- 	var t = template.Must(template.New("name").Parse("text"))
---@param t template.Template|any "*template.Template"
---@param err string|nil|any "error"
---@return template.Template|any r1 "*template.Template"
function template.Must(t, err) end


-- New allocates a new, undefined template with the given name.

---New
---func(string) *template.Template
-- New allocates a new, undefined template with the given name.
---@param name string|any "string"
---@return template.Template|any r1 "*template.Template"
function template.New(name) end


-- ParseFS is like [Template.ParseFiles] or [Template.ParseGlob] but reads from the file system fsys
-- instead of the host operating system's file system.
-- It accepts a list of glob patterns (see [path.Match]).
-- (Note that most file names serve as glob patterns matching only themselves.)

---ParseFS
---func(fs.FS, ...string) (*template.Template, error)
-- ParseFS is like [Template.ParseFiles] or [Template.ParseGlob] but reads from the file system fsys
-- instead of the host operating system's file system.
-- It accepts a list of glob patterns (see [path.Match]).
-- (Note that most file names serve as glob patterns matching only themselves.)
---@param fsys fs.FS|any "fs.FS"
---@param ... string|any "[]string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function template.ParseFS(fsys, ...) end


-- ParseFiles creates a new [Template] and parses the template definitions from
-- the named files. The returned template's name will have the base name and
-- parsed contents of the first file. There must be at least one file.
-- If an error occurs, parsing stops and the returned *Template is nil.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.
-- For instance, ParseFiles("a/foo", "b/foo") stores "b/foo" as the template
-- named "foo", while "a/foo" is unavailable.

---ParseFiles
---func(...string) (*template.Template, error)
-- ParseFiles creates a new [Template] and parses the template definitions from
-- the named files. The returned template's name will have the base name and
-- parsed contents of the first file. There must be at least one file.
-- If an error occurs, parsing stops and the returned *Template is nil.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.
-- For instance, ParseFiles("a/foo", "b/foo") stores "b/foo" as the template
-- named "foo", while "a/foo" is unavailable.
---@param ... string|any "[]string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function template.ParseFiles(...) end


-- ParseGlob creates a new [Template] and parses the template definitions from
-- the files identified by the pattern. The files are matched according to the
-- semantics of [filepath.Match], and the pattern must match at least one file.
-- The returned template will have the [filepath.Base] name and (parsed)
-- contents of the first file matched by the pattern. ParseGlob is equivalent to
-- calling [ParseFiles] with the list of files matched by the pattern.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.

---ParseGlob
---func(string) (*template.Template, error)
-- ParseGlob creates a new [Template] and parses the template definitions from
-- the files identified by the pattern. The files are matched according to the
-- semantics of [filepath.Match], and the pattern must match at least one file.
-- The returned template will have the [filepath.Base] name and (parsed)
-- contents of the first file matched by the pattern. ParseGlob is equivalent to
-- calling [ParseFiles] with the list of files matched by the pattern.
-- 
-- When parsing multiple files with the same name in different directories,
-- the last one mentioned will be the one that results.
---@param pattern string|any "string"
---@return template.Template|any r1 "*template.Template"
---@return string|nil|any r2 "error"
function template.ParseGlob(pattern) end


-- URLQueryEscaper returns the escaped value of the textual representation of
-- its arguments in a form suitable for embedding in a URL query.

---URLQueryEscaper
---func(...any) string
-- URLQueryEscaper returns the escaped value of the textual representation of
-- its arguments in a form suitable for embedding in a URL query.
---@param ... any|any "[]any"
---@return string|any r1 "string"
function template.URLQueryEscaper(...) end



return template