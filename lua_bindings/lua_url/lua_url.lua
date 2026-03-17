---@meta

error("DO NOT REQUIRE THIS FILE")


---@class url
url = {}


-- Error reports an error and the operation and URL that caused it.
---@class url.Error
local Error = {}
url.Error = Error

---create Go url.Error
---@param value? any
---@return url.Error "Error" 
function Error.New(value) end

---create Go url.Error
---@param value? table
---@return url.Error "Error" 
function Error.NewFromTable(value) end

---create Go url.Error
---@param value? string
---@return url.Error "Error" 
function Error.NewFromJson(value) end

---create Go url.Error
---@param value? userdata
---@return url.Error "Error" 
function Error.NewFromUserData(value) end

---Op
---string
---@type string
Error.Op = nil

---URL
---string
---@type string
Error.URL = nil

---Err
---error
---@type string|nil
Error.Err = nil


---Unwrap
---func() error
---@return string|nil r1 "error"
function Error:Unwrap() end


---Error
---func() string
---@return string r1 "string"
function Error:Error() end


---Timeout
---func() bool
---@return boolean r1 "bool"
function Error:Timeout() end


---Temporary
---func() bool
---@return boolean r1 "bool"
function Error:Temporary() end



---@class url.EscapeError
local EscapeError = {}
url.EscapeError = EscapeError

---create Go url.EscapeError
---@param value? any
---@return url.EscapeError "EscapeError" 
function EscapeError.New(value) end

---create Go url.EscapeError
---@param value? table
---@return url.EscapeError "EscapeError" 
function EscapeError.NewFromTable(value) end

---create Go url.EscapeError
---@param value? string
---@return url.EscapeError "EscapeError" 
function EscapeError.NewFromJson(value) end

---create Go url.EscapeError
---@param value? userdata
---@return url.EscapeError "EscapeError" 
function EscapeError.NewFromUserData(value) end


---Error
---func() string
---@return string r1 "string"
function EscapeError:Error() end



---@class url.InvalidHostError
local InvalidHostError = {}
url.InvalidHostError = InvalidHostError

---create Go url.InvalidHostError
---@param value? any
---@return url.InvalidHostError "InvalidHostError" 
function InvalidHostError.New(value) end

---create Go url.InvalidHostError
---@param value? table
---@return url.InvalidHostError "InvalidHostError" 
function InvalidHostError.NewFromTable(value) end

---create Go url.InvalidHostError
---@param value? string
---@return url.InvalidHostError "InvalidHostError" 
function InvalidHostError.NewFromJson(value) end

---create Go url.InvalidHostError
---@param value? userdata
---@return url.InvalidHostError "InvalidHostError" 
function InvalidHostError.NewFromUserData(value) end


---Error
---func() string
---@return string r1 "string"
function InvalidHostError:Error() end


-- A URL represents a parsed URL (technically, a URI reference).
-- 
-- The general form represented is:
-- 
-- 	[scheme:][--[userinfo@]host][/]path[?query][#fragment]
-- 
-- URLs that do not start with a slash after the scheme are interpreted as:
-- 
-- 	scheme:opaque[?query][#fragment]
-- 
-- The Host field contains the host and port subcomponents of the URL.
-- When the port is present, it is separated from the host with a colon.
-- When the host is an IPv6 address, it must be enclosed in square brackets:
-- "[fe80::1]:80". The [net.JoinHostPort] function combines a host and port
-- into a string suitable for the Host field, adding square brackets to
-- the host when necessary.
-- 
-- Note that the Path field is stored in decoded form: /%47%6f%2f becomes /Go/.
-- A consequence is that it is impossible to tell which slashes in the Path were
-- slashes in the raw URL and which were %2f. This distinction is rarely important,
-- but when it is, the code should use the [URL.EscapedPath] method, which preserves
-- the original encoding of Path.
-- 
-- The RawPath field is an optional field which is only set when the default
-- encoding of Path is different from the escaped path. See the EscapedPath method
-- for more details.
-- 
-- URL's String method uses the EscapedPath method to obtain the path.
---@class url.URL
local URL = {}
url.URL = URL

---create Go url.URL
---@param value? any
---@return url.URL "URL" 
function URL.New(value) end

---create Go url.URL
---@param value? table
---@return url.URL "URL" 
function URL.NewFromTable(value) end

---create Go url.URL
---@param value? string
---@return url.URL "URL" 
function URL.NewFromJson(value) end

---create Go url.URL
---@param value? userdata
---@return url.URL "URL" 
function URL.NewFromUserData(value) end

---Scheme
---string
---@type string
URL.Scheme = nil

---Opaque
---string
-- encoded opaque data
---@type string
URL.Opaque = nil

---User
---*url.Userinfo
-- username and password information
---@type url.Userinfo
URL.User = nil

---Host
---string
-- host or host:port (see Hostname and Port methods)
---@type string
URL.Host = nil

---Path
---string
-- path (relative paths may omit leading slash)
---@type string
URL.Path = nil

---RawPath
---string
-- encoded path hint (see EscapedPath method)
---@type string
URL.RawPath = nil

---OmitHost
---bool
-- do not emit empty host (authority)
---@type boolean
URL.OmitHost = nil

---ForceQuery
---bool
-- append a query ('?') even if RawQuery is empty
---@type boolean
URL.ForceQuery = nil

---RawQuery
---string
-- encoded query values, without '?'
---@type string
URL.RawQuery = nil

---Fragment
---string
-- fragment for references, without '#'
---@type string
URL.Fragment = nil

---RawFragment
---string
-- encoded fragment hint (see EscapedFragment method)
---@type string
URL.RawFragment = nil


---EscapedPath
---func() string
-- EscapedPath returns the escaped form of u.Path.
-- In general there are multiple possible escaped forms of any path.
-- EscapedPath returns u.RawPath when it is a valid escaping of u.Path.
-- Otherwise EscapedPath ignores u.RawPath and computes an escaped
-- form on its own.
-- The [URL.String] and [URL.RequestURI] methods use EscapedPath to construct
-- their results.
-- In general, code should call EscapedPath instead of
-- reading u.RawPath directly.
---@return string r1 "string"
function URL:EscapedPath() end


---EscapedFragment
---func() string
-- EscapedFragment returns the escaped form of u.Fragment.
-- In general there are multiple possible escaped forms of any fragment.
-- EscapedFragment returns u.RawFragment when it is a valid escaping of u.Fragment.
-- Otherwise EscapedFragment ignores u.RawFragment and computes an escaped
-- form on its own.
-- The [URL.String] method uses EscapedFragment to construct its result.
-- In general, code should call EscapedFragment instead of
-- reading u.RawFragment directly.
---@return string r1 "string"
function URL:EscapedFragment() end


---String
---func() string
-- String reassembles the [URL] into a valid URL string.
-- The general form of the result is one of:
-- 
-- 	scheme:opaque?query#fragment
-- 	scheme:--userinfo@host/path?query#fragment
-- 
-- If u.Opaque is non-empty, String uses the first form;
-- otherwise it uses the second form.
-- Any non-ASCII characters in host are escaped.
-- To obtain the path, String uses u.EscapedPath().
-- 
-- In the second form, the following rules apply:
--   - if u.Scheme is empty, scheme: is omitted.
--   - if u.User is nil, userinfo@ is omitted.
--   - if u.Host is empty, host/ is omitted.
--   - if u.Scheme and u.Host are empty and u.User is nil,
--     the entire scheme:--userinfo@host/ is omitted.
--   - if u.Host is non-empty and u.Path begins with a /,
--     the form host/path does not add its own /.
--   - if u.RawQuery is empty, ?query is omitted.
--   - if u.Fragment is empty, #fragment is omitted.
---@return string r1 "string"
function URL:String() end


---Redacted
---func() string
-- Redacted is like [URL.String] but replaces any password with "xxxxx".
-- Only the password in u.User is redacted.
---@return string r1 "string"
function URL:Redacted() end


---IsAbs
---func() bool
-- IsAbs reports whether the [URL] is absolute.
-- Absolute means that it has a non-empty scheme.
---@return boolean r1 "bool"
function URL:IsAbs() end


---Parse
---func(string) (*url.URL, error)
-- Parse parses a [URL] in the context of the receiver. The provided URL
-- may be relative or absolute. Parse returns nil, err on parse
-- failure, otherwise its return value is the same as [URL.ResolveReference].
---@param ref string "string"
---@return url.URL r1 "*url.URL"
---@return string|nil r2 "error"
function URL:Parse(ref) end


---ResolveReference
---func(*url.URL) *url.URL
-- ResolveReference resolves a URI reference to an absolute URI from
-- an absolute base URI u, per RFC 3986 Section 5.2. The URI reference
-- may be relative or absolute. ResolveReference always returns a new
-- [URL] instance, even if the returned URL is identical to either the
-- base or reference. If ref is an absolute URL, then ResolveReference
-- ignores base and returns a copy of ref.
---@param ref url.URL "*url.URL"
---@return url.URL r1 "*url.URL"
function URL:ResolveReference(ref) end


---Query
---func() url.Values
-- Query parses RawQuery and returns the corresponding values.
-- It silently discards malformed value pairs.
-- To check errors use [ParseQuery].
---@return url.Values r1 "url.Values"
function URL:Query() end


---RequestURI
---func() string
-- RequestURI returns the encoded path?query or opaque?query
-- string that would be used in an HTTP request for u.
---@return string r1 "string"
function URL:RequestURI() end


---Hostname
---func() string
-- Hostname returns u.Host, stripping any valid port number if present.
-- 
-- If the result is enclosed in square brackets, as literal IPv6 addresses are,
-- the square brackets are removed from the result.
---@return string r1 "string"
function URL:Hostname() end


---Port
---func() string
-- Port returns the port part of u.Host, without the leading colon.
-- 
-- If u.Host doesn't contain a valid numeric port, Port returns an empty string.
---@return string r1 "string"
function URL:Port() end


---MarshalBinary
---func() ([]byte, error)
---@return string text "[]byte"
---@return string|nil err "error"
function URL:MarshalBinary() end


---AppendBinary
---func([]byte) ([]byte, error)
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function URL:AppendBinary(b) end


---UnmarshalBinary
---func([]byte) error
---@param text string "[]byte"
---@return string|nil r1 "error"
function URL:UnmarshalBinary(text) end


---JoinPath
---func(...string) *url.URL
-- JoinPath returns a new [URL] with the provided path elements joined to
-- any existing path and the resulting path cleaned of any ./ or ../ elements.
-- Any sequences of multiple / characters will be reduced to a single /.
---@param ... string "[]string"
---@return url.URL r1 "*url.URL"
function URL:JoinPath(...) end


-- The Userinfo type is an immutable encapsulation of username and
-- password details for a [URL]. An existing Userinfo value is guaranteed
-- to have a username set (potentially empty, as allowed by RFC 2396),
-- and optionally a password.
---@class url.Userinfo
local Userinfo = {}
url.Userinfo = Userinfo

---create Go url.Userinfo
---@param value? any
---@return url.Userinfo "Userinfo" 
function Userinfo.New(value) end

---create Go url.Userinfo
---@param value? table
---@return url.Userinfo "Userinfo" 
function Userinfo.NewFromTable(value) end

---create Go url.Userinfo
---@param value? string
---@return url.Userinfo "Userinfo" 
function Userinfo.NewFromJson(value) end

---create Go url.Userinfo
---@param value? userdata
---@return url.Userinfo "Userinfo" 
function Userinfo.NewFromUserData(value) end


---Username
---func() string
-- Username returns the username.
---@return string r1 "string"
function Userinfo:Username() end


---Password
---func() (string, bool)
-- Password returns the password in case it is set, and whether it is set.
---@return string r1 "string"
---@return boolean r2 "bool"
function Userinfo:Password() end


---String
---func() string
-- String returns the encoded userinfo information in the standard form
-- of "username[:password]".
---@return string r1 "string"
function Userinfo:String() end


-- Values maps a string key to a list of values.
-- It is typically used for query parameters and form values.
-- Unlike in the http.Header map, the keys in a Values map
-- are case-sensitive.
---@class url.Values
local Values = {}
url.Values = Values

---create Go url.Values
---@param value? any
---@return url.Values "Values" 
function Values.New(value) end

---create Go url.Values
---@param value? table
---@return url.Values "Values" 
function Values.NewFromTable(value) end

---create Go url.Values
---@param value? string
---@return url.Values "Values" 
function Values.NewFromJson(value) end

---create Go url.Values
---@param value? userdata
---@return url.Values "Values" 
function Values.NewFromUserData(value) end


---Get
---func(string) string
-- Get gets the first value associated with the given key.
-- If there are no values associated with the key, Get returns
-- the empty string. To access multiple values, use the map
-- directly.
---@param key string "string"
---@return string r1 "string"
function Values:Get(key) end


---Set
---func(string, string)
-- Set sets the key to value. It replaces any existing
-- values.
---@param key string "string"
---@param value string "string"
function Values:Set(key, value) end


---Add
---func(string, string)
-- Add adds the value to key. It appends to any existing
-- values associated with key.
---@param key string "string"
---@param value string "string"
function Values:Add(key, value) end


---Del
---func(string)
-- Del deletes the values associated with key.
---@param key string "string"
function Values:Del(key) end


---Has
---func(string) bool
-- Has checks whether a given key is set.
---@param key string "string"
---@return boolean r1 "bool"
function Values:Has(key) end


---Encode
---func() string
-- Encode encodes the values into “URL encoded” form
-- ("bar=baz&foo=quux") sorted by key.
---@return string r1 "string"
function Values:Encode() end


-- JoinPath returns a [URL] string with the provided path elements joined to
-- the existing path of base and the resulting path cleaned of any ./ or ../ elements.

---JoinPath
---func(string, ...string) (string, error)
-- JoinPath returns a [URL] string with the provided path elements joined to
-- the existing path of base and the resulting path cleaned of any ./ or ../ elements.
---@param base string "string"
---@param ... string "[]string"
---@return string result "string"
---@return string|nil err "error"
function url.JoinPath(base, ...) end


-- Parse parses a raw url into a [URL] structure.
-- 
-- The url may be relative (a path, without a host) or absolute
-- (starting with a scheme). Trying to parse a hostname and path
-- without a scheme is invalid but may not necessarily return an
-- error, due to parsing ambiguities.

---Parse
---func(string) (*url.URL, error)
-- Parse parses a raw url into a [URL] structure.
-- 
-- The url may be relative (a path, without a host) or absolute
-- (starting with a scheme). Trying to parse a hostname and path
-- without a scheme is invalid but may not necessarily return an
-- error, due to parsing ambiguities.
---@param rawURL string "string"
---@return url.URL r1 "*url.URL"
---@return string|nil r2 "error"
function url.Parse(rawURL) end


-- ParseQuery parses the URL-encoded query string and returns
-- a map listing the values specified for each key.
-- ParseQuery always returns a non-nil map containing all the
-- valid query parameters found; err describes the first decoding error
-- encountered, if any.
-- 
-- Query is expected to be a list of key=value settings separated by ampersands.
-- A setting without an equals sign is interpreted as a key set to an empty
-- value.
-- Settings containing a non-URL-encoded semicolon are considered invalid.

---ParseQuery
---func(string) (url.Values, error)
-- ParseQuery parses the URL-encoded query string and returns
-- a map listing the values specified for each key.
-- ParseQuery always returns a non-nil map containing all the
-- valid query parameters found; err describes the first decoding error
-- encountered, if any.
-- 
-- Query is expected to be a list of key=value settings separated by ampersands.
-- A setting without an equals sign is interpreted as a key set to an empty
-- value.
-- Settings containing a non-URL-encoded semicolon are considered invalid.
---@param query string "string"
---@return url.Values r1 "url.Values"
---@return string|nil r2 "error"
function url.ParseQuery(query) end


-- ParseRequestURI parses a raw url into a [URL] structure. It assumes that
-- url was received in an HTTP request, so the url is interpreted
-- only as an absolute URI or an absolute path.
-- The string url is assumed not to have a #fragment suffix.
-- (Web browsers strip #fragment before sending the URL to a web server.)

---ParseRequestURI
---func(string) (*url.URL, error)
-- ParseRequestURI parses a raw url into a [URL] structure. It assumes that
-- url was received in an HTTP request, so the url is interpreted
-- only as an absolute URI or an absolute path.
-- The string url is assumed not to have a #fragment suffix.
-- (Web browsers strip #fragment before sending the URL to a web server.)
---@param rawURL string "string"
---@return url.URL r1 "*url.URL"
---@return string|nil r2 "error"
function url.ParseRequestURI(rawURL) end


-- PathEscape escapes the string so it can be safely placed inside a [URL] path segment,
-- replacing special characters (including /) with %XX sequences as needed.

---PathEscape
---func(string) string
-- PathEscape escapes the string so it can be safely placed inside a [URL] path segment,
-- replacing special characters (including /) with %XX sequences as needed.
---@param s string "string"
---@return string r1 "string"
function url.PathEscape(s) end


-- PathUnescape does the inverse transformation of [PathEscape],
-- converting each 3-byte encoded substring of the form "%AB" into the
-- hex-decoded byte 0xAB. It returns an error if any % is not followed
-- by two hexadecimal digits.
-- 
-- PathUnescape is identical to [QueryUnescape] except that it does not
-- unescape '+' to ' ' (space).

---PathUnescape
---func(string) (string, error)
-- PathUnescape does the inverse transformation of [PathEscape],
-- converting each 3-byte encoded substring of the form "%AB" into the
-- hex-decoded byte 0xAB. It returns an error if any % is not followed
-- by two hexadecimal digits.
-- 
-- PathUnescape is identical to [QueryUnescape] except that it does not
-- unescape '+' to ' ' (space).
---@param s string "string"
---@return string r1 "string"
---@return string|nil r2 "error"
function url.PathUnescape(s) end


-- QueryEscape escapes the string so it can be safely placed
-- inside a [URL] query.

---QueryEscape
---func(string) string
-- QueryEscape escapes the string so it can be safely placed
-- inside a [URL] query.
---@param s string "string"
---@return string r1 "string"
function url.QueryEscape(s) end


-- QueryUnescape does the inverse transformation of [QueryEscape],
-- converting each 3-byte encoded substring of the form "%AB" into the
-- hex-decoded byte 0xAB.
-- It returns an error if any % is not followed by two hexadecimal
-- digits.

---QueryUnescape
---func(string) (string, error)
-- QueryUnescape does the inverse transformation of [QueryEscape],
-- converting each 3-byte encoded substring of the form "%AB" into the
-- hex-decoded byte 0xAB.
-- It returns an error if any % is not followed by two hexadecimal
-- digits.
---@param s string "string"
---@return string r1 "string"
---@return string|nil r2 "error"
function url.QueryUnescape(s) end


-- User returns a [Userinfo] containing the provided username
-- and no password set.

---User
---func(string) *url.Userinfo
-- User returns a [Userinfo] containing the provided username
-- and no password set.
---@param username string "string"
---@return url.Userinfo r1 "*url.Userinfo"
function url.User(username) end


-- UserPassword returns a [Userinfo] containing the provided username
-- and password.
-- 
-- This functionality should only be used with legacy web sites.
-- RFC 2396 warns that interpreting Userinfo this way
-- “is NOT RECOMMENDED, because the passing of authentication
-- information in clear text (such as URI) has proven to be a
-- security risk in almost every case where it has been used.”

---UserPassword
---func(string, string) *url.Userinfo
-- UserPassword returns a [Userinfo] containing the provided username
-- and password.
-- 
-- This functionality should only be used with legacy web sites.
-- RFC 2396 warns that interpreting Userinfo this way
-- “is NOT RECOMMENDED, because the passing of authentication
-- information in clear text (such as URI) has proven to be a
-- security risk in almost every case where it has been used.”
---@param username string "string"
---@param password string "string"
---@return url.Userinfo r1 "*url.Userinfo"
function url.UserPassword(username, password) end











return url