---@meta

error("DO NOT REQUIRE THIS FILE")


---@class url
url = {}

-- Error reports an error and the operation and URL that caused it.
---@class url.Error
local Error = {}
url.Error = Error

---check Type "*url.Error"
---@param value? any
---@return boolean
function Error.Check(value) end

---create Go "url.Error"
---@param value? any
---@return url.Error|any "*url.Error"
function Error.New(value) end

---create Go "url.Error"
---@param value? table|any
---@return url.Error|any "*url.Error"
function Error.NewFromTable(value) end

---create Go "url.Error"
---@param value? string|any
---@return url.Error|any "*url.Error"
function Error.NewFromJson(value) end

---create Go "url.Error"
---@param value? userdata|any
---@return url.Error|any "*url.Error"
function Error.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
Error.Err = nil

---Op
---string
---@type string|any
Error.Op = nil

---URL
---string
---@type string|any
Error.URL = nil


---Error
---func() string
---@return string|any r1 "string"
function Error:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function Error:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function Error:Timeout() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function Error:Unwrap() end


---@class url.EscapeError
local EscapeError = {}
url.EscapeError = EscapeError

---check Type "*url.EscapeError"
---@param value? any
---@return boolean
function EscapeError.Check(value) end

---create Go "url.EscapeError"
---@param value? any
---@return url.EscapeError|any "*url.EscapeError"
function EscapeError.New(value) end

---create Go "url.EscapeError"
---@param value? table|any
---@return url.EscapeError|any "*url.EscapeError"
function EscapeError.NewFromTable(value) end

---create Go "url.EscapeError"
---@param value? string|any
---@return url.EscapeError|any "*url.EscapeError"
function EscapeError.NewFromJson(value) end

---create Go "url.EscapeError"
---@param value? userdata|any
---@return url.EscapeError|any "*url.EscapeError"
function EscapeError.NewFromUserData(value) end


---Error
---func() string
---@return string|any r1 "string"
function EscapeError:Error() end


---@class url.InvalidHostError
local InvalidHostError = {}
url.InvalidHostError = InvalidHostError

---check Type "*url.InvalidHostError"
---@param value? any
---@return boolean
function InvalidHostError.Check(value) end

---create Go "url.InvalidHostError"
---@param value? any
---@return url.InvalidHostError|any "*url.InvalidHostError"
function InvalidHostError.New(value) end

---create Go "url.InvalidHostError"
---@param value? table|any
---@return url.InvalidHostError|any "*url.InvalidHostError"
function InvalidHostError.NewFromTable(value) end

---create Go "url.InvalidHostError"
---@param value? string|any
---@return url.InvalidHostError|any "*url.InvalidHostError"
function InvalidHostError.NewFromJson(value) end

---create Go "url.InvalidHostError"
---@param value? userdata|any
---@return url.InvalidHostError|any "*url.InvalidHostError"
function InvalidHostError.NewFromUserData(value) end


---Error
---func() string
---@return string|any r1 "string"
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

---check Type "*url.URL"
---@param value? any
---@return boolean
function URL.Check(value) end

---create Go "url.URL"
---@param value? any
---@return url.URL|any "*url.URL"
function URL.New(value) end

---create Go "url.URL"
---@param value? table|any
---@return url.URL|any "*url.URL"
function URL.NewFromTable(value) end

---create Go "url.URL"
---@param value? string|any
---@return url.URL|any "*url.URL"
function URL.NewFromJson(value) end

---create Go "url.URL"
---@param value? userdata|any
---@return url.URL|any "*url.URL"
function URL.NewFromUserData(value) end

---ForceQuery
---bool
-- append a query ('?') even if RawQuery is empty
---@type boolean|any
URL.ForceQuery = nil

---Fragment
---string
-- fragment for references, without '#'
---@type string|any
URL.Fragment = nil

---Host
---string
-- host or host:port (see Hostname and Port methods)
---@type string|any
URL.Host = nil

---OmitHost
---bool
-- do not emit empty host (authority)
---@type boolean|any
URL.OmitHost = nil

---Opaque
---string
-- encoded opaque data
---@type string|any
URL.Opaque = nil

---Path
---string
-- path (relative paths may omit leading slash)
---@type string|any
URL.Path = nil

---RawFragment
---string
-- encoded fragment hint (see EscapedFragment method)
---@type string|any
URL.RawFragment = nil

---RawPath
---string
-- encoded path hint (see EscapedPath method)
---@type string|any
URL.RawPath = nil

---RawQuery
---string
-- encoded query values, without '?'
---@type string|any
URL.RawQuery = nil

---Scheme
---string
---@type string|any
URL.Scheme = nil

---User
---*url.Userinfo
-- username and password information
---@type url.Userinfo|any
URL.User = nil


---AppendBinary
---func([]byte) ([]byte, error)
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function URL:AppendBinary(b) end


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
---@return string|any r1 "string"
function URL:EscapedFragment() end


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
---@return string|any r1 "string"
function URL:EscapedPath() end


---Hostname
---func() string
-- Hostname returns u.Host, stripping any valid port number if present.
-- 
-- If the result is enclosed in square brackets, as literal IPv6 addresses are,
-- the square brackets are removed from the result.
---@return string|any r1 "string"
function URL:Hostname() end


---IsAbs
---func() bool
-- IsAbs reports whether the [URL] is absolute.
-- Absolute means that it has a non-empty scheme.
---@return boolean|any r1 "bool"
function URL:IsAbs() end


---JoinPath
---func(...string) *url.URL
-- JoinPath returns a new [URL] with the provided path elements joined to
-- any existing path and the resulting path cleaned of any ./ or ../ elements.
-- Any sequences of multiple / characters will be reduced to a single /.
---@param ... string|any "[]string"
---@return url.URL|any r1 "*url.URL"
function URL:JoinPath(...) end


---MarshalBinary
---func() ([]byte, error)
---@return string|any text "[]byte"
---@return string|nil|any err "error"
function URL:MarshalBinary() end


---Parse
---func(string) (*url.URL, error)
-- Parse parses a [URL] in the context of the receiver. The provided URL
-- may be relative or absolute. Parse returns nil, err on parse
-- failure, otherwise its return value is the same as [URL.ResolveReference].
---@param ref string|any "string"
---@return url.URL|any r1 "*url.URL"
---@return string|nil|any r2 "error"
function URL:Parse(ref) end


---Port
---func() string
-- Port returns the port part of u.Host, without the leading colon.
-- 
-- If u.Host doesn't contain a valid numeric port, Port returns an empty string.
---@return string|any r1 "string"
function URL:Port() end


---Query
---func() url.Values
-- Query parses RawQuery and returns the corresponding values.
-- It silently discards malformed value pairs.
-- To check errors use [ParseQuery].
---@return url.Values|any r1 "url.Values"
function URL:Query() end


---Redacted
---func() string
-- Redacted is like [URL.String] but replaces any password with "xxxxx".
-- Only the password in u.User is redacted.
---@return string|any r1 "string"
function URL:Redacted() end


---RequestURI
---func() string
-- RequestURI returns the encoded path?query or opaque?query
-- string that would be used in an HTTP request for u.
---@return string|any r1 "string"
function URL:RequestURI() end


---ResolveReference
---func(*url.URL) *url.URL
-- ResolveReference resolves a URI reference to an absolute URI from
-- an absolute base URI u, per RFC 3986 Section 5.2. The URI reference
-- may be relative or absolute. ResolveReference always returns a new
-- [URL] instance, even if the returned URL is identical to either the
-- base or reference. If ref is an absolute URL, then ResolveReference
-- ignores base and returns a copy of ref.
---@param ref url.URL|any "*url.URL"
---@return url.URL|any r1 "*url.URL"
function URL:ResolveReference(ref) end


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
---@return string|any r1 "string"
function URL:String() end


---UnmarshalBinary
---func([]byte) error
---@param text string|any "[]byte"
---@return string|nil|any r1 "error"
function URL:UnmarshalBinary(text) end

-- The Userinfo type is an immutable encapsulation of username and
-- password details for a [URL]. An existing Userinfo value is guaranteed
-- to have a username set (potentially empty, as allowed by RFC 2396),
-- and optionally a password.
---@class url.Userinfo
local Userinfo = {}
url.Userinfo = Userinfo

---check Type "*url.Userinfo"
---@param value? any
---@return boolean
function Userinfo.Check(value) end

---create Go "url.Userinfo"
---@param value? any
---@return url.Userinfo|any "*url.Userinfo"
function Userinfo.New(value) end

---create Go "url.Userinfo"
---@param value? table|any
---@return url.Userinfo|any "*url.Userinfo"
function Userinfo.NewFromTable(value) end

---create Go "url.Userinfo"
---@param value? string|any
---@return url.Userinfo|any "*url.Userinfo"
function Userinfo.NewFromJson(value) end

---create Go "url.Userinfo"
---@param value? userdata|any
---@return url.Userinfo|any "*url.Userinfo"
function Userinfo.NewFromUserData(value) end


---Password
---func() (string, bool)
-- Password returns the password in case it is set, and whether it is set.
---@return string|any r1 "string"
---@return boolean|any r2 "bool"
function Userinfo:Password() end


---String
---func() string
-- String returns the encoded userinfo information in the standard form
-- of "username[:password]".
---@return string|any r1 "string"
function Userinfo:String() end


---Username
---func() string
-- Username returns the username.
---@return string|any r1 "string"
function Userinfo:Username() end

-- Values maps a string key to a list of values.
-- It is typically used for query parameters and form values.
-- Unlike in the http.Header map, the keys in a Values map
-- are case-sensitive.
---@class url.Values
local Values = {}
url.Values = Values

---check Type "url.Values"
---@param value? any
---@return boolean
function Values.Check(value) end

---create Go "url.Values"
---@param value? any
---@return url.Values|any "url.Values"
function Values.New(value) end

---create Go "url.Values"
---@param value? table|any
---@return url.Values|any "url.Values"
function Values.NewFromTable(value) end

---create Go "url.Values"
---@param value? string|any
---@return url.Values|any "url.Values"
function Values.NewFromJson(value) end

---create Go "url.Values"
---@param value? userdata|any
---@return url.Values|any "url.Values"
function Values.NewFromUserData(value) end


---Add
---func(string, string)
-- Add adds the value to key. It appends to any existing
-- values associated with key.
---@param key string|any "string"
---@param value string|any "string"
function Values:Add(key, value) end


---Del
---func(string)
-- Del deletes the values associated with key.
---@param key string|any "string"
function Values:Del(key) end


---Encode
---func() string
-- Encode encodes the values into “URL encoded” form
-- ("bar=baz&foo=quux") sorted by key.
---@return string|any r1 "string"
function Values:Encode() end


---Get
---func(string) string
-- Get gets the first value associated with the given key.
-- If there are no values associated with the key, Get returns
-- the empty string. To access multiple values, use the map
-- directly.
---@param key string|any "string"
---@return string|any r1 "string"
function Values:Get(key) end


---Has
---func(string) bool
-- Has checks whether a given key is set.
---@param key string|any "string"
---@return boolean|any r1 "bool"
function Values:Has(key) end


---Set
---func(string, string)
-- Set sets the key to value. It replaces any existing
-- values.
---@param key string|any "string"
---@param value string|any "string"
function Values:Set(key, value) end


-- JoinPath returns a [URL] string with the provided path elements joined to
-- the existing path of base and the resulting path cleaned of any ./ or ../ elements.

---JoinPath
---func(string, ...string) (string, error)
-- JoinPath returns a [URL] string with the provided path elements joined to
-- the existing path of base and the resulting path cleaned of any ./ or ../ elements.
---@param base string|any "string"
---@param ... string|any "[]string"
---@return string|any result "string"
---@return string|nil|any err "error"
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
---@param rawURL string|any "string"
---@return url.URL|any r1 "*url.URL"
---@return string|nil|any r2 "error"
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
---@param query string|any "string"
---@return url.Values|any r1 "url.Values"
---@return string|nil|any r2 "error"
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
---@param rawURL string|any "string"
---@return url.URL|any r1 "*url.URL"
---@return string|nil|any r2 "error"
function url.ParseRequestURI(rawURL) end


-- PathEscape escapes the string so it can be safely placed inside a [URL] path segment,
-- replacing special characters (including /) with %XX sequences as needed.

---PathEscape
---func(string) string
-- PathEscape escapes the string so it can be safely placed inside a [URL] path segment,
-- replacing special characters (including /) with %XX sequences as needed.
---@param s string|any "string"
---@return string|any r1 "string"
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
---@param s string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function url.PathUnescape(s) end


-- QueryEscape escapes the string so it can be safely placed
-- inside a [URL] query.

---QueryEscape
---func(string) string
-- QueryEscape escapes the string so it can be safely placed
-- inside a [URL] query.
---@param s string|any "string"
---@return string|any r1 "string"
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
---@param s string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function url.QueryUnescape(s) end


-- User returns a [Userinfo] containing the provided username
-- and no password set.

---User
---func(string) *url.Userinfo
-- User returns a [Userinfo] containing the provided username
-- and no password set.
---@param username string|any "string"
---@return url.Userinfo|any r1 "*url.Userinfo"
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
---@param username string|any "string"
---@param password string|any "string"
---@return url.Userinfo|any r1 "*url.Userinfo"
function url.UserPassword(username, password) end



return url