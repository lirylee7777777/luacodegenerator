---@meta

error("DO NOT REQUIRE THIS FILE")


---@class http
http = {}

-- A Client is an HTTP client. Its zero value ([DefaultClient]) is a
-- usable client that uses [DefaultTransport].
-- 
-- The [Client.Transport] typically has internal state (cached TCP
-- connections), so Clients should be reused instead of created as
-- needed. Clients are safe for concurrent use by multiple goroutines.
-- 
-- A Client is higher-level than a [RoundTripper] (such as [Transport])
-- and additionally handles HTTP details such as cookies and
-- redirects.
-- 
-- When following redirects, the Client will forward all headers set on the
-- initial [Request] except:
-- 
--   - when forwarding sensitive headers like "Authorization",
--     "WWW-Authenticate", and "Cookie" to untrusted targets.
--     These headers will be ignored when following a redirect to a domain
--     that is not a subdomain match or exact match of the initial domain.
--     For example, a redirect from "foo.com" to either "foo.com" or "sub.foo.com"
--     will forward the sensitive headers, but a redirect to "bar.com" will not.
--   - when forwarding the "Cookie" header with a non-nil cookie Jar.
--     Since each redirect may mutate the state of the cookie jar,
--     a redirect may possibly alter a cookie set in the initial request.
--     When forwarding the "Cookie" header, any mutated cookies will be omitted,
--     with the expectation that the Jar will insert those mutated cookies
--     with the updated values (assuming the origin matches).
--     If Jar is nil, the initial cookies are forwarded without change.
---@class http.Client
local Client = {}
http.Client = Client

---check Type "*http.Client"
---@param value? any
---@return boolean
function Client.Check(value) end

---create Go "http.Client"
---@param value? any
---@return http.Client|any "*http.Client"
function Client.New(value) end

---create Go "http.Client"
---@param value? table|any
---@return http.Client|any "*http.Client"
function Client.NewFromTable(value) end

---create Go "http.Client"
---@param value? string|any
---@return http.Client|any "*http.Client"
function Client.NewFromJson(value) end

---create Go "http.Client"
---@param value? userdata|any
---@return http.Client|any "*http.Client"
function Client.NewFromUserData(value) end

---CheckRedirect
---func(*http.Request, []*http.Request) error
-- CheckRedirect specifies the policy for handling redirects.
-- If CheckRedirect is not nil, the client calls it before
-- following an HTTP redirect. The arguments req and via are
-- the upcoming request and the requests made already, oldest
-- first. If CheckRedirect returns an error, the Client's Get
-- method returns both the previous Response (with its Body
-- closed) and CheckRedirect's error (wrapped in a url.Error)
-- instead of issuing the Request req.
-- As a special case, if CheckRedirect returns ErrUseLastResponse,
-- then the most recent response is returned with its body
-- unclosed, along with a nil error.
-- 
-- If CheckRedirect is nil, the Client uses its default policy,
-- which is to stop after 10 consecutive requests.
---@type function|any
Client.CheckRedirect = nil

---Jar
---http.CookieJar
-- Jar specifies the cookie jar.
-- 
-- The Jar is used to insert relevant cookies into every
-- outbound Request and is updated with the cookie values
-- of every inbound Response. The Jar is consulted for every
-- redirect that the Client follows.
-- 
-- If Jar is nil, cookies are only sent if they are explicitly
-- set on the Request.
---@type http.CookieJar|any
Client.Jar = nil

---Timeout
---time.Duration
-- Timeout specifies a time limit for requests made by this
-- Client. The timeout includes connection time, any
-- redirects, and reading the response body. The timer remains
-- running after Get, Head, Post, or Do return and will
-- interrupt reading of the Response.Body.
-- 
-- A Timeout of zero means no timeout.
-- 
-- The Client cancels requests to the underlying Transport
-- as if the Request's Context ended.
-- 
-- For compatibility, the Client will also use the deprecated
-- CancelRequest method on Transport if found. New
-- RoundTripper implementations should use the Request's Context
-- for cancellation instead of implementing CancelRequest.
---@type number|any
Client.Timeout = nil

---Transport
---http.RoundTripper
-- Transport specifies the mechanism by which individual
-- HTTP requests are made.
-- If nil, DefaultTransport is used.
---@type http.RoundTripper|any
Client.Transport = nil


---CloseIdleConnections
---func()
-- CloseIdleConnections closes any connections on its [Transport] which
-- were previously connected from previous requests but are now
-- sitting idle in a "keep-alive" state. It does not interrupt any
-- connections currently in use.
-- 
-- If [Client.Transport] does not have a [Client.CloseIdleConnections] method
-- then this method does nothing.
function Client:CloseIdleConnections() end


---Do
---func(*http.Request) (*http.Response, error)
-- Do sends an HTTP request and returns an HTTP response, following
-- policy (such as redirects, cookies, auth) as configured on the
-- client.
-- 
-- An error is returned if caused by client policy (such as
-- CheckRedirect), or failure to speak HTTP (such as a network
-- connectivity problem). A non-2xx status code doesn't cause an
-- error.
-- 
-- If the returned error is nil, the [Response] will contain a non-nil
-- Body which the user is expected to close. If the Body is not both
-- read to EOF and closed, the [Client]'s underlying [RoundTripper]
-- (typically [Transport]) may not be able to re-use a persistent TCP
-- connection to the server for a subsequent "keep-alive" request.
-- 
-- The request Body, if non-nil, will be closed by the underlying
-- Transport, even on errors. The Body may be closed asynchronously after
-- Do returns.
-- 
-- On error, any Response can be ignored. A non-nil Response with a
-- non-nil error only occurs when CheckRedirect fails, and even then
-- the returned [Response.Body] is already closed.
-- 
-- Generally [Get], [Post], or [PostForm] will be used instead of Do.
-- 
-- If the server replies with a redirect, the Client first uses the
-- CheckRedirect function to determine whether the redirect should be
-- followed. If permitted, a 301, 302, or 303 redirect causes
-- subsequent requests to use HTTP method GET
-- (or HEAD if the original request was HEAD), with no body.
-- A 307 or 308 redirect preserves the original HTTP method and body,
-- provided that the [Request.GetBody] function is defined.
-- The [NewRequest] function automatically sets GetBody for common
-- standard library body types.
-- 
-- Any returned error will be of type [*url.Error]. The url.Error
-- value's Timeout method will report true if the request timed out.
---@param req http.Request|any "*http.Request"
---@return http.Response|any r1 "*http.Response"
---@return string|nil|any r2 "error"
function Client:Do(req) end


---Get
---func(string) (*http.Response, error)
-- Get issues a GET to the specified URL. If the response is one of the
-- following redirect codes, Get follows the redirect after calling the
-- [Client.CheckRedirect] function:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- An error is returned if the [Client.CheckRedirect] function fails
-- or if there was an HTTP protocol error. A non-2xx response doesn't
-- cause an error. Any returned error will be of type [*url.Error]. The
-- url.Error value's Timeout method will report true if the request
-- timed out.
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- To make a request with custom headers, use [NewRequest] and [Client.Do].
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and Client.Do.
---@param url string|any "string"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function Client:Get(url) end


---Head
---func(string) (*http.Response, error)
-- Head issues a HEAD to the specified URL. If the response is one of the
-- following redirect codes, Head follows the redirect after calling the
-- [Client.CheckRedirect] function:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- To make a request with a specified [context.Context], use [NewRequestWithContext]
-- and [Client.Do].
---@param url string|any "string"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function Client:Head(url) end


---Post
---func(string, string, io.Reader) (*http.Response, error)
-- Post issues a POST to the specified URL.
-- 
-- Caller should close resp.Body when done reading from it.
-- 
-- If the provided body is an [io.Closer], it is closed after the
-- request.
-- 
-- To set custom headers, use [NewRequest] and [Client.Do].
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and [Client.Do].
-- 
-- See the Client.Do method documentation for details on how redirects
-- are handled.
---@param url string|any "string"
---@param contentType string|any "string"
---@param body io.Reader|any "io.Reader"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function Client:Post(url, contentType, body) end


---PostForm
---func(string, url.Values) (*http.Response, error)
-- PostForm issues a POST to the specified URL,
-- with data's keys and values URL-encoded as the request body.
-- 
-- The Content-Type header is set to application/x-www-form-urlencoded.
-- To set other headers, use [NewRequest] and [Client.Do].
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- See the Client.Do method documentation for details on how redirects
-- are handled.
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and Client.Do.
---@param url string|any "string"
---@param data url.Values|any "url.Values"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function Client:PostForm(url, data) end

-- The CloseNotifier interface is implemented by ResponseWriters which
-- allow detecting when the underlying connection has gone away.
-- 
-- This mechanism can be used to cancel long operations on the server
-- if the client has disconnected before the response is ready.
-- 
-- Deprecated: the CloseNotifier interface predates Go's context package.
-- New code should use [Request.Context] instead.
---@class http.CloseNotifier
local CloseNotifier = {}
http.CloseNotifier = CloseNotifier

---check Type "http.CloseNotifier"
---@param value? any
---@return boolean
function CloseNotifier.Check(value) end

---create Go "http.CloseNotifier"
---@param value? any
---@return http.CloseNotifier|any "http.CloseNotifier"
function CloseNotifier.New(value) end

---create Go "http.CloseNotifier"
---@param value? table|any
---@return http.CloseNotifier|any "http.CloseNotifier"
function CloseNotifier.NewFromTable(value) end

---create Go "http.CloseNotifier"
---@param value? string|any
---@return http.CloseNotifier|any "http.CloseNotifier"
function CloseNotifier.NewFromJson(value) end

---create Go "http.CloseNotifier"
---@param value? userdata|any
---@return http.CloseNotifier|any "http.CloseNotifier"
function CloseNotifier.NewFromUserData(value) end


---CloseNotify
---func() <-chan bool
-- CloseNotify returns a channel that receives at most a
-- single value (true) when the client connection has gone
-- away.
-- 
-- CloseNotify may wait to notify until Request.Body has been
-- fully read.
-- 
-- After the Handler has returned, there is no guarantee
-- that the channel receives a value.
-- 
-- If the protocol is HTTP/1.1 and CloseNotify is called while
-- processing an idempotent request (such as GET) while
-- HTTP/1.1 pipelining is in use, the arrival of a subsequent
-- pipelined request may cause a value to be sent on the
-- returned channel. In practice HTTP/1.1 pipelining is not
-- enabled in browsers and not seen often in the wild. If this
-- is a problem, use HTTP/2 or only use CloseNotify on methods
-- such as POST.
---@return chan|any r1 "<-chan bool"
function CloseNotifier:CloseNotify() end

-- A ConnState represents the state of a client connection to a server.
-- It's used by the optional [Server.ConnState] hook.
---@class http.ConnState
local ConnState = {}
http.ConnState = ConnState

---check Type "*http.ConnState"
---@param value? any
---@return boolean
function ConnState.Check(value) end

---create Go "http.ConnState"
---@param value? any
---@return http.ConnState|any "*http.ConnState"
function ConnState.New(value) end

---create Go "http.ConnState"
---@param value? table|any
---@return http.ConnState|any "*http.ConnState"
function ConnState.NewFromTable(value) end

---create Go "http.ConnState"
---@param value? string|any
---@return http.ConnState|any "*http.ConnState"
function ConnState.NewFromJson(value) end

---create Go "http.ConnState"
---@param value? userdata|any
---@return http.ConnState|any "*http.ConnState"
function ConnState.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function ConnState:String() end

-- A Cookie represents an HTTP cookie as sent in the Set-Cookie header of an
-- HTTP response or the Cookie header of an HTTP request.
-- 
-- See https:--tools.ietf.org/html/rfc6265 for details.
---@class http.Cookie
local Cookie = {}
http.Cookie = Cookie

---check Type "*http.Cookie"
---@param value? any
---@return boolean
function Cookie.Check(value) end

---create Go "http.Cookie"
---@param value? any
---@return http.Cookie|any "*http.Cookie"
function Cookie.New(value) end

---create Go "http.Cookie"
---@param value? table|any
---@return http.Cookie|any "*http.Cookie"
function Cookie.NewFromTable(value) end

---create Go "http.Cookie"
---@param value? string|any
---@return http.Cookie|any "*http.Cookie"
function Cookie.NewFromJson(value) end

---create Go "http.Cookie"
---@param value? userdata|any
---@return http.Cookie|any "*http.Cookie"
function Cookie.NewFromUserData(value) end

---Domain
---string
-- optional
---@type string|any
Cookie.Domain = nil

---Expires
---time.Time
-- optional
---@type time.Time|any
Cookie.Expires = nil

---HttpOnly
---bool
---@type boolean|any
Cookie.HttpOnly = nil

---MaxAge
---int
-- MaxAge=0 means no 'Max-Age' attribute specified.
-- MaxAge<0 means delete cookie now, equivalently 'Max-Age: 0'
-- MaxAge>0 means Max-Age attribute present and given in seconds
---@type number|any
Cookie.MaxAge = nil

---Name
---string
---@type string|any
Cookie.Name = nil

---Partitioned
---bool
---@type boolean|any
Cookie.Partitioned = nil

---Path
---string
-- optional
---@type string|any
Cookie.Path = nil

---Quoted
---bool
-- indicates whether the Value was originally quoted
---@type boolean|any
Cookie.Quoted = nil

---Raw
---string
---@type string|any
Cookie.Raw = nil

---RawExpires
---string
-- for reading cookies only
---@type string|any
Cookie.RawExpires = nil

---SameSite
---http.SameSite
---@type number|any
Cookie.SameSite = nil

---Secure
---bool
---@type boolean|any
Cookie.Secure = nil

---Unparsed
---[]string
-- Raw text of unparsed attribute-value pairs
---@type string[]|any
Cookie.Unparsed = nil

---Value
---string
---@type string|any
Cookie.Value = nil


---String
---func() string
-- String returns the serialization of the cookie for use in a [Cookie]
-- header (if only Name and Value are set) or a Set-Cookie response
-- header (if other fields are set).
-- If c is nil or c.Name is invalid, the empty string is returned.
---@return string|any r1 "string"
function Cookie:String() end


---Valid
---func() error
-- Valid reports whether the cookie is valid.
---@return string|nil|any r1 "error"
function Cookie:Valid() end

-- A CookieJar manages storage and use of cookies in HTTP requests.
-- 
-- Implementations of CookieJar must be safe for concurrent use by multiple
-- goroutines.
-- 
-- The net/http/cookiejar package provides a CookieJar implementation.
---@class http.CookieJar
local CookieJar = {}
http.CookieJar = CookieJar

---check Type "http.CookieJar"
---@param value? any
---@return boolean
function CookieJar.Check(value) end

---create Go "http.CookieJar"
---@param value? any
---@return http.CookieJar|any "http.CookieJar"
function CookieJar.New(value) end

---create Go "http.CookieJar"
---@param value? table|any
---@return http.CookieJar|any "http.CookieJar"
function CookieJar.NewFromTable(value) end

---create Go "http.CookieJar"
---@param value? string|any
---@return http.CookieJar|any "http.CookieJar"
function CookieJar.NewFromJson(value) end

---create Go "http.CookieJar"
---@param value? userdata|any
---@return http.CookieJar|any "http.CookieJar"
function CookieJar.NewFromUserData(value) end


---Cookies
---func(*url.URL) []*http.Cookie
-- Cookies returns the cookies to send in a request for the given URL.
-- It is up to the implementation to honor the standard cookie use
-- restrictions such as in RFC 6265.
---@param u url.URL|any "*url.URL"
---@return http.Cookie[]|any r1 "[]*http.Cookie"
function CookieJar:Cookies(u) end


---SetCookies
---func(*url.URL, []*http.Cookie)
-- SetCookies handles the receipt of the cookies in a reply for the
-- given URL.  It may or may not choose to save the cookies, depending
-- on the jar's policy and implementation.
---@param u url.URL|any "*url.URL"
---@param cookies http.Cookie[]|any "[]*http.Cookie"
function CookieJar:SetCookies(u, cookies) end

-- A Dir implements [FileSystem] using the native file system restricted to a
-- specific directory tree.
-- 
-- While the [FileSystem.Open] method takes '/'-separated paths, a Dir's string
-- value is a directory path on the native file system, not a URL, so it is separated
-- by [filepath.Separator], which isn't necessarily '/'.
-- 
-- Note that Dir could expose sensitive files and directories. Dir will follow
-- symlinks pointing out of the directory tree, which can be especially dangerous
-- if serving from a directory in which users are able to create arbitrary symlinks.
-- Dir will also allow access to files and directories starting with a period,
-- which could expose sensitive directories like .git or sensitive files like
-- .htpasswd. To exclude files with a leading period, remove the files/directories
-- from the server or create a custom FileSystem implementation.
-- 
-- An empty Dir is treated as ".".
---@class http.Dir
local Dir = {}
http.Dir = Dir

---check Type "*http.Dir"
---@param value? any
---@return boolean
function Dir.Check(value) end

---create Go "http.Dir"
---@param value? any
---@return http.Dir|any "*http.Dir"
function Dir.New(value) end

---create Go "http.Dir"
---@param value? table|any
---@return http.Dir|any "*http.Dir"
function Dir.NewFromTable(value) end

---create Go "http.Dir"
---@param value? string|any
---@return http.Dir|any "*http.Dir"
function Dir.NewFromJson(value) end

---create Go "http.Dir"
---@param value? userdata|any
---@return http.Dir|any "*http.Dir"
function Dir.NewFromUserData(value) end


---Open
---func(string) (http.File, error)
-- Open implements [FileSystem] using [os.Open], opening files for reading rooted
-- and relative to the directory d.
---@param name string|any "string"
---@return http.File|any r1 "http.File"
---@return string|nil|any r2 "error"
function Dir:Open(name) end

-- A File is returned by a [FileSystem]'s Open method and can be
-- served by the [FileServer] implementation.
-- 
-- The methods should behave the same as those on an [*os.File].
---@class http.File
local File = {}
http.File = File

---check Type "http.File"
---@param value? any
---@return boolean
function File.Check(value) end

---create Go "http.File"
---@param value? any
---@return http.File|any "http.File"
function File.New(value) end

---create Go "http.File"
---@param value? table|any
---@return http.File|any "http.File"
function File.NewFromTable(value) end

---create Go "http.File"
---@param value? string|any
---@return http.File|any "http.File"
function File.NewFromJson(value) end

---create Go "http.File"
---@param value? userdata|any
---@return http.File|any "http.File"
function File.NewFromUserData(value) end


---Close
---func() error
---@return string|nil|any r1 "error"
function File:Close() end


---Read
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function File:Read(p) end


---Readdir
---func(int) ([]fs.FileInfo, error)
---@param count number|any "int"
---@return fs.FileInfo[]|any r1 "[]fs.FileInfo"
---@return string|nil|any r2 "error"
function File:Readdir(count) end


---Seek
---func(int64, int) (int64, error)
---@param offset number|any "int64"
---@param whence number|any "int"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function File:Seek(offset, whence) end


---Stat
---func() (fs.FileInfo, error)
---@return fs.FileInfo|any r1 "fs.FileInfo"
---@return string|nil|any r2 "error"
function File:Stat() end

-- A FileSystem implements access to a collection of named files.
-- The elements in a file path are separated by slash ('/', U+002F)
-- characters, regardless of host operating system convention.
-- See the [FileServer] function to convert a FileSystem to a [Handler].
-- 
-- This interface predates the [fs.FS] interface, which can be used instead:
-- the [FS] adapter function converts an fs.FS to a FileSystem.
---@class http.FileSystem
local FileSystem = {}
http.FileSystem = FileSystem

---check Type "http.FileSystem"
---@param value? any
---@return boolean
function FileSystem.Check(value) end

---create Go "http.FileSystem"
---@param value? any
---@return http.FileSystem|any "http.FileSystem"
function FileSystem.New(value) end

---create Go "http.FileSystem"
---@param value? table|any
---@return http.FileSystem|any "http.FileSystem"
function FileSystem.NewFromTable(value) end

---create Go "http.FileSystem"
---@param value? string|any
---@return http.FileSystem|any "http.FileSystem"
function FileSystem.NewFromJson(value) end

---create Go "http.FileSystem"
---@param value? userdata|any
---@return http.FileSystem|any "http.FileSystem"
function FileSystem.NewFromUserData(value) end


---Open
---func(string) (http.File, error)
---@param name string|any "string"
---@return http.File|any r1 "http.File"
---@return string|nil|any r2 "error"
function FileSystem:Open(name) end

-- The Flusher interface is implemented by ResponseWriters that allow
-- an HTTP handler to flush buffered data to the client.
-- 
-- The default HTTP/1.x and HTTP/2 [ResponseWriter] implementations
-- support [Flusher], but ResponseWriter wrappers may not. Handlers
-- should always test for this ability at runtime.
-- 
-- Note that even for ResponseWriters that support Flush,
-- if the client is connected through an HTTP proxy,
-- the buffered data may not reach the client until the response
-- completes.
---@class http.Flusher
local Flusher = {}
http.Flusher = Flusher

---check Type "http.Flusher"
---@param value? any
---@return boolean
function Flusher.Check(value) end

---create Go "http.Flusher"
---@param value? any
---@return http.Flusher|any "http.Flusher"
function Flusher.New(value) end

---create Go "http.Flusher"
---@param value? table|any
---@return http.Flusher|any "http.Flusher"
function Flusher.NewFromTable(value) end

---create Go "http.Flusher"
---@param value? string|any
---@return http.Flusher|any "http.Flusher"
function Flusher.NewFromJson(value) end

---create Go "http.Flusher"
---@param value? userdata|any
---@return http.Flusher|any "http.Flusher"
function Flusher.NewFromUserData(value) end


---Flush
---func()
-- Flush sends any buffered data to the client.
function Flusher:Flush() end

-- HTTP2Config defines HTTP/2 configuration parameters common to
-- both [Transport] and [Server].
---@class http.HTTP2Config
local HTTP2Config = {}
http.HTTP2Config = HTTP2Config

---check Type "*http.HTTP2Config"
---@param value? any
---@return boolean
function HTTP2Config.Check(value) end

---create Go "http.HTTP2Config"
---@param value? any
---@return http.HTTP2Config|any "*http.HTTP2Config"
function HTTP2Config.New(value) end

---create Go "http.HTTP2Config"
---@param value? table|any
---@return http.HTTP2Config|any "*http.HTTP2Config"
function HTTP2Config.NewFromTable(value) end

---create Go "http.HTTP2Config"
---@param value? string|any
---@return http.HTTP2Config|any "*http.HTTP2Config"
function HTTP2Config.NewFromJson(value) end

---create Go "http.HTTP2Config"
---@param value? userdata|any
---@return http.HTTP2Config|any "*http.HTTP2Config"
function HTTP2Config.NewFromUserData(value) end

---CountError
---func(string)
-- CountError, if non-nil, is called on HTTP/2 errors.
-- It is intended to increment a metric for monitoring.
-- The errType contains only lowercase letters, digits, and underscores
-- (a-z, 0-9, _).
---@type function|any
HTTP2Config.CountError = nil

---MaxConcurrentStreams
---int
-- MaxConcurrentStreams optionally specifies the number of
-- concurrent streams that a peer may have open at a time.
-- If zero, MaxConcurrentStreams defaults to at least 100.
---@type number|any
HTTP2Config.MaxConcurrentStreams = nil

---MaxDecoderHeaderTableSize
---int
-- MaxDecoderHeaderTableSize optionally specifies an upper limit for the
-- size of the header compression table used for decoding headers sent
-- by the peer.
-- A valid value is less than 4MiB.
-- If zero or invalid, a default value is used.
---@type number|any
HTTP2Config.MaxDecoderHeaderTableSize = nil

---MaxEncoderHeaderTableSize
---int
-- MaxEncoderHeaderTableSize optionally specifies an upper limit for the
-- header compression table used for sending headers to the peer.
-- A valid value is less than 4MiB.
-- If zero or invalid, a default value is used.
---@type number|any
HTTP2Config.MaxEncoderHeaderTableSize = nil

---MaxReadFrameSize
---int
-- MaxReadFrameSize optionally specifies the largest frame
-- this endpoint is willing to read.
-- A valid value is between 16KiB and 16MiB, inclusive.
-- If zero or invalid, a default value is used.
---@type number|any
HTTP2Config.MaxReadFrameSize = nil

---MaxReceiveBufferPerConnection
---int
-- MaxReceiveBufferPerConnection is the maximum size of the
-- flow control window for data received on a connection.
-- A valid value is at least 64KiB and less than 4MiB.
-- If invalid, a default value is used.
---@type number|any
HTTP2Config.MaxReceiveBufferPerConnection = nil

---MaxReceiveBufferPerStream
---int
-- MaxReceiveBufferPerStream is the maximum size of
-- the flow control window for data received on a stream (request).
-- A valid value is less than 4MiB.
-- If zero or invalid, a default value is used.
---@type number|any
HTTP2Config.MaxReceiveBufferPerStream = nil

---PermitProhibitedCipherSuites
---bool
-- PermitProhibitedCipherSuites, if true, permits the use of
-- cipher suites prohibited by the HTTP/2 spec.
---@type boolean|any
HTTP2Config.PermitProhibitedCipherSuites = nil

---PingTimeout
---time.Duration
-- PingTimeout is the timeout after which a connection will be closed
-- if a response to a ping is not received.
-- If zero, a default of 15 seconds is used.
---@type number|any
HTTP2Config.PingTimeout = nil

---SendPingTimeout
---time.Duration
-- SendPingTimeout is the timeout after which a health check using a ping
-- frame will be carried out if no frame is received on a connection.
-- If zero, no health check is performed.
---@type number|any
HTTP2Config.SendPingTimeout = nil

---WriteByteTimeout
---time.Duration
-- WriteByteTimeout is the timeout after which a connection will be
-- closed if no data can be written to it. The timeout begins when data is
-- available to write, and is extended whenever any bytes are written.
---@type number|any
HTTP2Config.WriteByteTimeout = nil

-- A Handler responds to an HTTP request.
-- 
-- [Handler.ServeHTTP] should write reply headers and data to the [ResponseWriter]
-- and then return. Returning signals that the request is finished; it
-- is not valid to use the [ResponseWriter] or read from the
-- [Request.Body] after or concurrently with the completion of the
-- ServeHTTP call.
-- 
-- Depending on the HTTP client software, HTTP protocol version, and
-- any intermediaries between the client and the Go server, it may not
-- be possible to read from the [Request.Body] after writing to the
-- [ResponseWriter]. Cautious handlers should read the [Request.Body]
-- first, and then reply.
-- 
-- Except for reading the body, handlers should not modify the
-- provided Request.
-- 
-- If ServeHTTP panics, the server (the caller of ServeHTTP) assumes
-- that the effect of the panic was isolated to the active request.
-- It recovers the panic, logs a stack trace to the server error log,
-- and either closes the network connection or sends an HTTP/2
-- RST_STREAM, depending on the HTTP protocol. To abort a handler so
-- the client sees an interrupted response but the server doesn't log
-- an error, panic with the value [ErrAbortHandler].
---@class http.Handler
local Handler = {}
http.Handler = Handler

---check Type "http.Handler"
---@param value? any
---@return boolean
function Handler.Check(value) end

---create Go "http.Handler"
---@param value? any
---@return http.Handler|any "http.Handler"
function Handler.New(value) end

---create Go "http.Handler"
---@param value? table|any
---@return http.Handler|any "http.Handler"
function Handler.NewFromTable(value) end

---create Go "http.Handler"
---@param value? string|any
---@return http.Handler|any "http.Handler"
function Handler.NewFromJson(value) end

---create Go "http.Handler"
---@param value? userdata|any
---@return http.Handler|any "http.Handler"
function Handler.NewFromUserData(value) end


---ServeHTTP
---func(http.ResponseWriter, *http.Request)
---@param a1 http.ResponseWriter|any "http.ResponseWriter"
---@param a2 http.Request|any "*http.Request"
function Handler:ServeHTTP(a1, a2) end

-- The HandlerFunc type is an adapter to allow the use of
-- ordinary functions as HTTP handlers. If f is a function
-- with the appropriate signature, HandlerFunc(f) is a
-- [Handler] that calls f.
---@class http.HandlerFunc
local HandlerFunc = {}
http.HandlerFunc = HandlerFunc

---check Type "http.HandlerFunc"
---@param value? any
---@return boolean
function HandlerFunc.Check(value) end

---create Go "http.HandlerFunc"
---@param value? any
---@return http.HandlerFunc|any "http.HandlerFunc"
function HandlerFunc.New(value) end

---create Go "http.HandlerFunc"
---@param value? table|any
---@return http.HandlerFunc|any "http.HandlerFunc"
function HandlerFunc.NewFromTable(value) end

---create Go "http.HandlerFunc"
---@param value? string|any
---@return http.HandlerFunc|any "http.HandlerFunc"
function HandlerFunc.NewFromJson(value) end

---create Go "http.HandlerFunc"
---@param value? userdata|any
---@return http.HandlerFunc|any "http.HandlerFunc"
function HandlerFunc.NewFromUserData(value) end

-- A Header represents the key-value pairs in an HTTP header.
-- 
-- The keys should be in canonical form, as returned by
-- [CanonicalHeaderKey].
---@class http.Header
local Header = {}
http.Header = Header

---check Type "http.Header"
---@param value? any
---@return boolean
function Header.Check(value) end

---create Go "http.Header"
---@param value? any
---@return http.Header|any "http.Header"
function Header.New(value) end

---create Go "http.Header"
---@param value? table|any
---@return http.Header|any "http.Header"
function Header.NewFromTable(value) end

---create Go "http.Header"
---@param value? string|any
---@return http.Header|any "http.Header"
function Header.NewFromJson(value) end

---create Go "http.Header"
---@param value? userdata|any
---@return http.Header|any "http.Header"
function Header.NewFromUserData(value) end


---Add
---func(string, string)
-- Add adds the key, value pair to the header.
-- It appends to any existing values associated with key.
-- The key is case insensitive; it is canonicalized by
-- [CanonicalHeaderKey].
---@param key string|any "string"
---@param value string|any "string"
function Header:Add(key, value) end


---Clone
---func() http.Header
-- Clone returns a copy of h or nil if h is nil.
---@return http.Header|any r1 "http.Header"
function Header:Clone() end


---Del
---func(string)
-- Del deletes the values associated with key.
-- The key is case insensitive; it is canonicalized by
-- [CanonicalHeaderKey].
---@param key string|any "string"
function Header:Del(key) end


---Get
---func(string) string
-- Get gets the first value associated with the given key. If
-- there are no values associated with the key, Get returns "".
-- It is case insensitive; [textproto.CanonicalMIMEHeaderKey] is
-- used to canonicalize the provided key. Get assumes that all
-- keys are stored in canonical form. To use non-canonical keys,
-- access the map directly.
---@param key string|any "string"
---@return string|any r1 "string"
function Header:Get(key) end


---Set
---func(string, string)
-- Set sets the header entries associated with key to the
-- single element value. It replaces any existing values
-- associated with key. The key is case insensitive; it is
-- canonicalized by [textproto.CanonicalMIMEHeaderKey].
-- To use non-canonical keys, assign to the map directly.
---@param key string|any "string"
---@param value string|any "string"
function Header:Set(key, value) end


---Values
---func(string) []string
-- Values returns all values associated with the given key.
-- It is case insensitive; [textproto.CanonicalMIMEHeaderKey] is
-- used to canonicalize the provided key. To use non-canonical
-- keys, access the map directly.
-- The returned slice is not a copy.
---@param key string|any "string"
---@return string[]|any r1 "[]string"
function Header:Values(key) end


---Write
---func(io.Writer) error
-- Write writes a header in wire format.
---@param w io.Writer|any "io.Writer"
---@return string|nil|any r1 "error"
function Header:Write(w) end


---WriteSubset
---func(io.Writer, map[string]bool) error
-- WriteSubset writes a header in wire format.
-- If exclude is not nil, keys where exclude[key] == true are not written.
-- Keys are not canonicalized before checking the exclude map.
---@param w io.Writer|any "io.Writer"
---@param exclude table|any "map[string]bool"
---@return string|nil|any r1 "error"
function Header:WriteSubset(w, exclude) end

-- The Hijacker interface is implemented by ResponseWriters that allow
-- an HTTP handler to take over the connection.
-- 
-- The default [ResponseWriter] for HTTP/1.x connections supports
-- Hijacker, but HTTP/2 connections intentionally do not.
-- ResponseWriter wrappers may also not support Hijacker. Handlers
-- should always test for this ability at runtime.
---@class http.Hijacker
local Hijacker = {}
http.Hijacker = Hijacker

---check Type "http.Hijacker"
---@param value? any
---@return boolean
function Hijacker.Check(value) end

---create Go "http.Hijacker"
---@param value? any
---@return http.Hijacker|any "http.Hijacker"
function Hijacker.New(value) end

---create Go "http.Hijacker"
---@param value? table|any
---@return http.Hijacker|any "http.Hijacker"
function Hijacker.NewFromTable(value) end

---create Go "http.Hijacker"
---@param value? string|any
---@return http.Hijacker|any "http.Hijacker"
function Hijacker.NewFromJson(value) end

---create Go "http.Hijacker"
---@param value? userdata|any
---@return http.Hijacker|any "http.Hijacker"
function Hijacker.NewFromUserData(value) end


---Hijack
---func() (net.Conn, *bufio.ReadWriter, error)
-- Hijack lets the caller take over the connection.
-- After a call to Hijack the HTTP server library
-- will not do anything else with the connection.
-- 
-- It becomes the caller's responsibility to manage
-- and close the connection.
-- 
-- The returned net.Conn may have read or write deadlines
-- already set, depending on the configuration of the
-- Server. It is the caller's responsibility to set
-- or clear those deadlines as needed.
-- 
-- The returned bufio.Reader may contain unprocessed buffered
-- data from the client.
-- 
-- After a call to Hijack, the original Request.Body must not
-- be used. The original Request's Context remains valid and
-- is not canceled until the Request's ServeHTTP method
-- returns.
---@return net.Conn|any r1 "net.Conn"
---@return bufio.ReadWriter|any r2 "*bufio.ReadWriter"
---@return string|nil|any r3 "error"
function Hijacker:Hijack() end

-- MaxBytesError is returned by [MaxBytesReader] when its read limit is exceeded.
---@class http.MaxBytesError
local MaxBytesError = {}
http.MaxBytesError = MaxBytesError

---check Type "*http.MaxBytesError"
---@param value? any
---@return boolean
function MaxBytesError.Check(value) end

---create Go "http.MaxBytesError"
---@param value? any
---@return http.MaxBytesError|any "*http.MaxBytesError"
function MaxBytesError.New(value) end

---create Go "http.MaxBytesError"
---@param value? table|any
---@return http.MaxBytesError|any "*http.MaxBytesError"
function MaxBytesError.NewFromTable(value) end

---create Go "http.MaxBytesError"
---@param value? string|any
---@return http.MaxBytesError|any "*http.MaxBytesError"
function MaxBytesError.NewFromJson(value) end

---create Go "http.MaxBytesError"
---@param value? userdata|any
---@return http.MaxBytesError|any "*http.MaxBytesError"
function MaxBytesError.NewFromUserData(value) end

---Limit
---int64
---@type number|any
MaxBytesError.Limit = nil


---Error
---func() string
---@return string|any r1 "string"
function MaxBytesError:Error() end

-- ProtocolError represents an HTTP protocol error.
-- 
-- Deprecated: Not all errors in the http package related to protocol errors
-- are of type ProtocolError.
---@class http.ProtocolError
local ProtocolError = {}
http.ProtocolError = ProtocolError

---check Type "*http.ProtocolError"
---@param value? any
---@return boolean
function ProtocolError.Check(value) end

---create Go "http.ProtocolError"
---@param value? any
---@return http.ProtocolError|any "*http.ProtocolError"
function ProtocolError.New(value) end

---create Go "http.ProtocolError"
---@param value? table|any
---@return http.ProtocolError|any "*http.ProtocolError"
function ProtocolError.NewFromTable(value) end

---create Go "http.ProtocolError"
---@param value? string|any
---@return http.ProtocolError|any "*http.ProtocolError"
function ProtocolError.NewFromJson(value) end

---create Go "http.ProtocolError"
---@param value? userdata|any
---@return http.ProtocolError|any "*http.ProtocolError"
function ProtocolError.NewFromUserData(value) end

---ErrorString
---string
---@type string|any
ProtocolError.ErrorString = nil


---Error
---func() string
---@return string|any r1 "string"
function ProtocolError:Error() end


---Is
---func(error) bool
-- Is lets http.ErrNotSupported match errors.ErrUnsupported.
---@param err string|nil|any "error"
---@return boolean|any r1 "bool"
function ProtocolError:Is(err) end

-- Protocols is a set of HTTP protocols.
-- The zero value is an empty set of protocols.
-- 
-- The supported protocols are:
-- 
--   - HTTP1 is the HTTP/1.0 and HTTP/1.1 protocols.
--     HTTP1 is supported on both unsecured TCP and secured TLS connections.
-- 
--   - HTTP2 is the HTTP/2 protcol over a TLS connection.
-- 
--   - UnencryptedHTTP2 is the HTTP/2 protocol over an unsecured TCP connection.
---@class http.Protocols
local Protocols = {}
http.Protocols = Protocols

---check Type "*http.Protocols"
---@param value? any
---@return boolean
function Protocols.Check(value) end

---create Go "http.Protocols"
---@param value? any
---@return http.Protocols|any "*http.Protocols"
function Protocols.New(value) end

---create Go "http.Protocols"
---@param value? table|any
---@return http.Protocols|any "*http.Protocols"
function Protocols.NewFromTable(value) end

---create Go "http.Protocols"
---@param value? string|any
---@return http.Protocols|any "*http.Protocols"
function Protocols.NewFromJson(value) end

---create Go "http.Protocols"
---@param value? userdata|any
---@return http.Protocols|any "*http.Protocols"
function Protocols.NewFromUserData(value) end


---HTTP1
---func() bool
-- HTTP1 reports whether p includes HTTP/1.
---@return boolean|any r1 "bool"
function Protocols:HTTP1() end


---HTTP2
---func() bool
-- HTTP2 reports whether p includes HTTP/2.
---@return boolean|any r1 "bool"
function Protocols:HTTP2() end


---SetHTTP1
---func(bool)
-- SetHTTP1 adds or removes HTTP/1 from p.
---@param ok boolean|any "bool"
function Protocols:SetHTTP1(ok) end


---SetHTTP2
---func(bool)
-- SetHTTP2 adds or removes HTTP/2 from p.
---@param ok boolean|any "bool"
function Protocols:SetHTTP2(ok) end


---SetUnencryptedHTTP2
---func(bool)
-- SetUnencryptedHTTP2 adds or removes unencrypted HTTP/2 from p.
---@param ok boolean|any "bool"
function Protocols:SetUnencryptedHTTP2(ok) end


---String
---func() string
---@return string|any r1 "string"
function Protocols:String() end


---UnencryptedHTTP2
---func() bool
-- UnencryptedHTTP2 reports whether p includes unencrypted HTTP/2.
---@return boolean|any r1 "bool"
function Protocols:UnencryptedHTTP2() end

-- PushOptions describes options for [Pusher.Push].
---@class http.PushOptions
local PushOptions = {}
http.PushOptions = PushOptions

---check Type "*http.PushOptions"
---@param value? any
---@return boolean
function PushOptions.Check(value) end

---create Go "http.PushOptions"
---@param value? any
---@return http.PushOptions|any "*http.PushOptions"
function PushOptions.New(value) end

---create Go "http.PushOptions"
---@param value? table|any
---@return http.PushOptions|any "*http.PushOptions"
function PushOptions.NewFromTable(value) end

---create Go "http.PushOptions"
---@param value? string|any
---@return http.PushOptions|any "*http.PushOptions"
function PushOptions.NewFromJson(value) end

---create Go "http.PushOptions"
---@param value? userdata|any
---@return http.PushOptions|any "*http.PushOptions"
function PushOptions.NewFromUserData(value) end

---Header
---http.Header
-- Header specifies additional promised request headers. This cannot
-- include HTTP/2 pseudo header fields like ":path" and ":scheme",
-- which will be added automatically.
---@type http.Header|any
PushOptions.Header = nil

---Method
---string
-- Method specifies the HTTP method for the promised request.
-- If set, it must be "GET" or "HEAD". Empty means "GET".
---@type string|any
PushOptions.Method = nil

-- Pusher is the interface implemented by ResponseWriters that support
-- HTTP/2 server push. For more background, see
-- https:--tools.ietf.org/html/rfc7540#section-8.2.
---@class http.Pusher
local Pusher = {}
http.Pusher = Pusher

---check Type "http.Pusher"
---@param value? any
---@return boolean
function Pusher.Check(value) end

---create Go "http.Pusher"
---@param value? any
---@return http.Pusher|any "http.Pusher"
function Pusher.New(value) end

---create Go "http.Pusher"
---@param value? table|any
---@return http.Pusher|any "http.Pusher"
function Pusher.NewFromTable(value) end

---create Go "http.Pusher"
---@param value? string|any
---@return http.Pusher|any "http.Pusher"
function Pusher.NewFromJson(value) end

---create Go "http.Pusher"
---@param value? userdata|any
---@return http.Pusher|any "http.Pusher"
function Pusher.NewFromUserData(value) end


---Push
---func(string, *http.PushOptions) error
-- Push initiates an HTTP/2 server push. This constructs a synthetic
-- request using the given target and options, serializes that request
-- into a PUSH_PROMISE frame, then dispatches that request using the
-- server's request handler. If opts is nil, default options are used.
-- 
-- The target must either be an absolute path (like "/path") or an absolute
-- URL that contains a valid host and the same scheme as the parent request.
-- If the target is a path, it will inherit the scheme and host of the
-- parent request.
-- 
-- The HTTP/2 spec disallows recursive pushes and cross-authority pushes.
-- Push may or may not detect these invalid pushes; however, invalid
-- pushes will be detected and canceled by conforming clients.
-- 
-- Handlers that wish to push URL X should call Push before sending any
-- data that may trigger a request for URL X. This avoids a race where the
-- client issues requests for X before receiving the PUSH_PROMISE for X.
-- 
-- Push will run in a separate goroutine making the order of arrival
-- non-deterministic. Any required synchronization needs to be implemented
-- by the caller.
-- 
-- Push returns ErrNotSupported if the client has disabled push or if push
-- is not supported on the underlying connection.
---@param target string|any "string"
---@param opts http.PushOptions|any "*http.PushOptions"
---@return string|nil|any r1 "error"
function Pusher:Push(target, opts) end

-- A Request represents an HTTP request received by a server
-- or to be sent by a client.
-- 
-- The field semantics differ slightly between client and server
-- usage. In addition to the notes on the fields below, see the
-- documentation for [Request.Write] and [RoundTripper].
---@class http.Request
local Request = {}
http.Request = Request

---check Type "*http.Request"
---@param value? any
---@return boolean
function Request.Check(value) end

---create Go "http.Request"
---@param value? any
---@return http.Request|any "*http.Request"
function Request.New(value) end

---create Go "http.Request"
---@param value? table|any
---@return http.Request|any "*http.Request"
function Request.NewFromTable(value) end

---create Go "http.Request"
---@param value? string|any
---@return http.Request|any "*http.Request"
function Request.NewFromJson(value) end

---create Go "http.Request"
---@param value? userdata|any
---@return http.Request|any "*http.Request"
function Request.NewFromUserData(value) end

---Body
---io.ReadCloser
-- Body is the request's body.
-- 
-- For client requests, a nil body means the request has no
-- body, such as a GET request. The HTTP Client's Transport
-- is responsible for calling the Close method.
-- 
-- For server requests, the Request Body is always non-nil
-- but will return EOF immediately when no body is present.
-- The Server will close the request body. The ServeHTTP
-- Handler does not need to.
-- 
-- Body must allow Read to be called concurrently with Close.
-- In particular, calling Close should unblock a Read waiting
-- for input.
---@type io.ReadCloser|any
Request.Body = nil

---Cancel
---<-chan struct
-- Cancel is an optional channel whose closure indicates that the client
-- request should be regarded as canceled. Not all implementations of
-- RoundTripper may support Cancel.
-- 
-- For server requests, this field is not applicable.
-- 
-- Deprecated: Set the Request's context with NewRequestWithContext
-- instead. If a Request's Cancel field and context are both
-- set, it is undefined whether Cancel is respected.
---@type chan|any
Request.Cancel = nil

---Close
---bool
-- Close indicates whether to close the connection after
-- replying to this request (for servers) or after sending this
-- request and reading its response (for clients).
-- 
-- For server requests, the HTTP server handles this automatically
-- and this field is not needed by Handlers.
-- 
-- For client requests, setting this field prevents re-use of
-- TCP connections between requests to the same hosts, as if
-- Transport.DisableKeepAlives were set.
---@type boolean|any
Request.Close = nil

---ContentLength
---int64
-- ContentLength records the length of the associated content.
-- The value -1 indicates that the length is unknown.
-- Values >= 0 indicate that the given number of bytes may
-- be read from Body.
-- 
-- For client requests, a value of 0 with a non-nil Body is
-- also treated as unknown.
---@type number|any
Request.ContentLength = nil

---Form
---url.Values
-- Form contains the parsed form data, including both the URL
-- field's query parameters and the PATCH, POST, or PUT form data.
-- This field is only available after ParseForm is called.
-- The HTTP client ignores Form and uses Body instead.
---@type url.Values|any
Request.Form = nil

---GetBody
---func() (io.ReadCloser, error)
-- GetBody defines an optional func to return a new copy of
-- Body. It is used for client requests when a redirect requires
-- reading the body more than once. Use of GetBody still
-- requires setting Body.
-- 
-- For server requests, it is unused.
---@type function|any
Request.GetBody = nil

---Header
---http.Header
-- Header contains the request header fields either received
-- by the server or to be sent by the client.
-- 
-- If a server received a request with header lines,
-- 
-- 	Host: example.com
-- 	accept-encoding: gzip, deflate
-- 	Accept-Language: en-us
-- 	fOO: Bar
-- 	foo: two
-- 
-- then
-- 
-- 	Header = map[string][]string{
-- 		"Accept-Encoding": {"gzip, deflate"},
-- 		"Accept-Language": {"en-us"},
-- 		"Foo": {"Bar", "two"},
-- 	}
-- 
-- For incoming requests, the Host header is promoted to the
-- Request.Host field and removed from the Header map.
-- 
-- HTTP defines that header names are case-insensitive. The
-- request parser implements this by using CanonicalHeaderKey,
-- making the first character and any characters following a
-- hyphen uppercase and the rest lowercase.
-- 
-- For client requests, certain headers such as Content-Length
-- and Connection are automatically written when needed and
-- values in Header may be ignored. See the documentation
-- for the Request.Write method.
---@type http.Header|any
Request.Header = nil

---Host
---string
-- For server requests, Host specifies the host on which the
-- URL is sought. For HTTP/1 (per RFC 7230, section 5.4), this
-- is either the value of the "Host" header or the host name
-- given in the URL itself. For HTTP/2, it is the value of the
-- ":authority" pseudo-header field.
-- It may be of the form "host:port". For international domain
-- names, Host may be in Punycode or Unicode form. Use
-- golang.org/x/net/idna to convert it to either format if
-- needed.
-- To prevent DNS rebinding attacks, server Handlers should
-- validate that the Host header has a value for which the
-- Handler considers itself authoritative. The included
-- ServeMux supports patterns registered to particular host
-- names and thus protects its registered Handlers.
-- 
-- For client requests, Host optionally overrides the Host
-- header to send. If empty, the Request.Write method uses
-- the value of URL.Host. Host may contain an international
-- domain name.
---@type string|any
Request.Host = nil

---Method
---string
-- Method specifies the HTTP method (GET, POST, PUT, etc.).
-- For client requests, an empty string means GET.
---@type string|any
Request.Method = nil

---MultipartForm
---*multipart.Form
-- MultipartForm is the parsed multipart form, including file uploads.
-- This field is only available after ParseMultipartForm is called.
-- The HTTP client ignores MultipartForm and uses Body instead.
---@type multipart.Form|any
Request.MultipartForm = nil

---Pattern
---string
-- Pattern is the [ServeMux] pattern that matched the request.
-- It is empty if the request was not matched against a pattern.
---@type string|any
Request.Pattern = nil

---PostForm
---url.Values
-- PostForm contains the parsed form data from PATCH, POST
-- or PUT body parameters.
-- 
-- This field is only available after ParseForm is called.
-- The HTTP client ignores PostForm and uses Body instead.
---@type url.Values|any
Request.PostForm = nil

---Proto
---string
-- The protocol version for incoming server requests.
-- 
-- For client requests, these fields are ignored. The HTTP
-- client code always uses either HTTP/1.1 or HTTP/2.
-- See the docs on Transport for details.
---@type string|any
Request.Proto = nil

---ProtoMajor
---int
-- 1
---@type number|any
Request.ProtoMajor = nil

---ProtoMinor
---int
-- 0
---@type number|any
Request.ProtoMinor = nil

---RemoteAddr
---string
-- RemoteAddr allows HTTP servers and other software to record
-- the network address that sent the request, usually for
-- logging. This field is not filled in by ReadRequest and
-- has no defined format. The HTTP server in this package
-- sets RemoteAddr to an "IP:port" address before invoking a
-- handler.
-- This field is ignored by the HTTP client.
---@type string|any
Request.RemoteAddr = nil

---RequestURI
---string
-- RequestURI is the unmodified request-target of the
-- Request-Line (RFC 7230, Section 3.1.1) as sent by the client
-- to a server. Usually the URL field should be used instead.
-- It is an error to set this field in an HTTP client request.
---@type string|any
Request.RequestURI = nil

---Response
---*http.Response
-- Response is the redirect response which caused this request
-- to be created. This field is only populated during client
-- redirects.
---@type http.Response|any
Request.Response = nil

---TLS
---*tls.ConnectionState
-- TLS allows HTTP servers and other software to record
-- information about the TLS connection on which the request
-- was received. This field is not filled in by ReadRequest.
-- The HTTP server in this package sets the field for
-- TLS-enabled connections before invoking a handler;
-- otherwise it leaves the field nil.
-- This field is ignored by the HTTP client.
---@type tls.ConnectionState|any
Request.TLS = nil

---Trailer
---http.Header
-- Trailer specifies additional headers that are sent after the request
-- body.
-- 
-- For server requests, the Trailer map initially contains only the
-- trailer keys, with nil values. (The client declares which trailers it
-- will later send.)  While the handler is reading from Body, it must
-- not reference Trailer. After reading from Body returns EOF, Trailer
-- can be read again and will contain non-nil values, if they were sent
-- by the client.
-- 
-- For client requests, Trailer must be initialized to a map containing
-- the trailer keys to later send. The values may be nil or their final
-- values. The ContentLength must be 0 or -1, to send a chunked request.
-- After the HTTP request is sent the map values can be updated while
-- the request body is read. Once the body returns EOF, the caller must
-- not mutate Trailer.
-- 
-- Few HTTP clients, servers, or proxies support HTTP trailers.
---@type http.Header|any
Request.Trailer = nil

---TransferEncoding
---[]string
-- TransferEncoding lists the transfer encodings from outermost to
-- innermost. An empty list denotes the "identity" encoding.
-- TransferEncoding can usually be ignored; chunked encoding is
-- automatically added and removed as necessary when sending and
-- receiving requests.
---@type string[]|any
Request.TransferEncoding = nil

---URL
---*url.URL
-- URL specifies either the URI being requested (for server
-- requests) or the URL to access (for client requests).
-- 
-- For server requests, the URL is parsed from the URI
-- supplied on the Request-Line as stored in RequestURI.  For
-- most requests, fields other than Path and RawQuery will be
-- empty. (See RFC 7230, Section 5.3)
-- 
-- For client requests, the URL's Host specifies the server to
-- connect to, while the Request's Host field optionally
-- specifies the Host header value to send in the HTTP
-- request.
---@type url.URL|any
Request.URL = nil


---AddCookie
---func(*http.Cookie)
-- AddCookie adds a cookie to the request. Per RFC 6265 section 5.4,
-- AddCookie does not attach more than one [Cookie] header field. That
-- means all cookies, if any, are written into the same line,
-- separated by semicolon.
-- AddCookie only sanitizes c's name and value, and does not sanitize
-- a Cookie header already present in the request.
---@param c http.Cookie|any "*http.Cookie"
function Request:AddCookie(c) end


---BasicAuth
---func() (string, string, bool)
-- BasicAuth returns the username and password provided in the request's
-- Authorization header, if the request uses HTTP Basic Authentication.
-- See RFC 2617, Section 2.
---@return string|any username "string"
---@return string|any password "string"
---@return boolean|any ok "bool"
function Request:BasicAuth() end


---Clone
---func(context.Context) *http.Request
-- Clone returns a deep copy of r with its context changed to ctx.
-- The provided ctx must be non-nil.
-- 
-- Clone only makes a shallow copy of the Body field.
-- 
-- For an outgoing client request, the context controls the entire
-- lifetime of a request and its response: obtaining a connection,
-- sending the request, and reading the response headers and body.
---@param ctx context.Context|any "context.Context"
---@return http.Request|any r1 "*http.Request"
function Request:Clone(ctx) end


---Context
---func() context.Context
-- Context returns the request's context. To change the context, use
-- [Request.Clone] or [Request.WithContext].
-- 
-- The returned context is always non-nil; it defaults to the
-- background context.
-- 
-- For outgoing client requests, the context controls cancellation.
-- 
-- For incoming server requests, the context is canceled when the
-- client's connection closes, the request is canceled (with HTTP/2),
-- or when the ServeHTTP method returns.
---@return context.Context|any r1 "context.Context"
function Request:Context() end


---Cookie
---func(string) (*http.Cookie, error)
-- Cookie returns the named cookie provided in the request or
-- [ErrNoCookie] if not found.
-- If multiple cookies match the given name, only one cookie will
-- be returned.
---@param name string|any "string"
---@return http.Cookie|any r1 "*http.Cookie"
---@return string|nil|any r2 "error"
function Request:Cookie(name) end


---Cookies
---func() []*http.Cookie
-- Cookies parses and returns the HTTP cookies sent with the request.
---@return http.Cookie[]|any r1 "[]*http.Cookie"
function Request:Cookies() end


---CookiesNamed
---func(string) []*http.Cookie
-- CookiesNamed parses and returns the named HTTP cookies sent with the request
-- or an empty slice if none matched.
---@param name string|any "string"
---@return http.Cookie[]|any r1 "[]*http.Cookie"
function Request:CookiesNamed(name) end


---FormFile
---func(string) (multipart.File, *multipart.FileHeader, error)
-- FormFile returns the first file for the provided form key.
-- FormFile calls [Request.ParseMultipartForm] and [Request.ParseForm] if necessary.
---@param key string|any "string"
---@return multipart.File|any r1 "multipart.File"
---@return multipart.FileHeader|any r2 "*multipart.FileHeader"
---@return string|nil|any r3 "error"
function Request:FormFile(key) end


---FormValue
---func(string) string
-- FormValue returns the first value for the named component of the query.
-- The precedence order:
--  1. application/x-www-form-urlencoded form body (POST, PUT, PATCH only)
--  2. query parameters (always)
--  3. multipart/form-data form body (always)
-- 
-- FormValue calls [Request.ParseMultipartForm] and [Request.ParseForm]
-- if necessary and ignores any errors returned by these functions.
-- If key is not present, FormValue returns the empty string.
-- To access multiple values of the same key, call ParseForm and
-- then inspect [Request.Form] directly.
---@param key string|any "string"
---@return string|any r1 "string"
function Request:FormValue(key) end


---MultipartReader
---func() (*multipart.Reader, error)
-- MultipartReader returns a MIME multipart reader if this is a
-- multipart/form-data or a multipart/mixed POST request, else returns nil and an error.
-- Use this function instead of [Request.ParseMultipartForm] to
-- process the request body as a stream.
---@return multipart.Reader|any r1 "*multipart.Reader"
---@return string|nil|any r2 "error"
function Request:MultipartReader() end


---ParseForm
---func() error
-- ParseForm populates r.Form and r.PostForm.
-- 
-- For all requests, ParseForm parses the raw query from the URL and updates
-- r.Form.
-- 
-- For POST, PUT, and PATCH requests, it also reads the request body, parses it
-- as a form and puts the results into both r.PostForm and r.Form. Request body
-- parameters take precedence over URL query string values in r.Form.
-- 
-- If the request Body's size has not already been limited by [MaxBytesReader],
-- the size is capped at 10MB.
-- 
-- For other HTTP methods, or when the Content-Type is not
-- application/x-www-form-urlencoded, the request Body is not read, and
-- r.PostForm is initialized to a non-nil, empty value.
-- 
-- [Request.ParseMultipartForm] calls ParseForm automatically.
-- ParseForm is idempotent.
---@return string|nil|any r1 "error"
function Request:ParseForm() end


---ParseMultipartForm
---func(int64) error
-- ParseMultipartForm parses a request body as multipart/form-data.
-- The whole request body is parsed and up to a total of maxMemory bytes of
-- its file parts are stored in memory, with the remainder stored on
-- disk in temporary files.
-- ParseMultipartForm calls [Request.ParseForm] if necessary.
-- If ParseForm returns an error, ParseMultipartForm returns it but also
-- continues parsing the request body.
-- After one call to ParseMultipartForm, subsequent calls have no effect.
---@param maxMemory number|any "int64"
---@return string|nil|any r1 "error"
function Request:ParseMultipartForm(maxMemory) end


---PathValue
---func(string) string
-- PathValue returns the value for the named path wildcard in the [ServeMux] pattern
-- that matched the request.
-- It returns the empty string if the request was not matched against a pattern
-- or there is no such wildcard in the pattern.
---@param name string|any "string"
---@return string|any r1 "string"
function Request:PathValue(name) end


---PostFormValue
---func(string) string
-- PostFormValue returns the first value for the named component of the POST,
-- PUT, or PATCH request body. URL query parameters are ignored.
-- PostFormValue calls [Request.ParseMultipartForm] and [Request.ParseForm] if necessary and ignores
-- any errors returned by these functions.
-- If key is not present, PostFormValue returns the empty string.
---@param key string|any "string"
---@return string|any r1 "string"
function Request:PostFormValue(key) end


---ProtoAtLeast
---func(int, int) bool
-- ProtoAtLeast reports whether the HTTP protocol used
-- in the request is at least major.minor.
---@param major number|any "int"
---@param minor number|any "int"
---@return boolean|any r1 "bool"
function Request:ProtoAtLeast(major, minor) end


---Referer
---func() string
-- Referer returns the referring URL, if sent in the request.
-- 
-- Referer is misspelled as in the request itself, a mistake from the
-- earliest days of HTTP.  This value can also be fetched from the
-- [Header] map as Header["Referer"]; the benefit of making it available
-- as a method is that the compiler can diagnose programs that use the
-- alternate (correct English) spelling req.Referrer() but cannot
-- diagnose programs that use Header["Referrer"].
---@return string|any r1 "string"
function Request:Referer() end


---SetBasicAuth
---func(string, string)
-- SetBasicAuth sets the request's Authorization header to use HTTP
-- Basic Authentication with the provided username and password.
-- 
-- With HTTP Basic Authentication the provided username and password
-- are not encrypted. It should generally only be used in an HTTPS
-- request.
-- 
-- The username may not contain a colon. Some protocols may impose
-- additional requirements on pre-escaping the username and
-- password. For instance, when used with OAuth2, both arguments must
-- be URL encoded first with [url.QueryEscape].
---@param username string|any "string"
---@param password string|any "string"
function Request:SetBasicAuth(username, password) end


---SetPathValue
---func(string, string)
-- SetPathValue sets name to value, so that subsequent calls to r.PathValue(name)
-- return value.
---@param name string|any "string"
---@param value string|any "string"
function Request:SetPathValue(name, value) end


---UserAgent
---func() string
-- UserAgent returns the client's User-Agent, if sent in the request.
---@return string|any r1 "string"
function Request:UserAgent() end


---WithContext
---func(context.Context) *http.Request
-- WithContext returns a shallow copy of r with its context changed
-- to ctx. The provided ctx must be non-nil.
-- 
-- For outgoing client request, the context controls the entire
-- lifetime of a request and its response: obtaining a connection,
-- sending the request, and reading the response headers and body.
-- 
-- To create a new request with a context, use [NewRequestWithContext].
-- To make a deep copy of a request with a new context, use [Request.Clone].
---@param ctx context.Context|any "context.Context"
---@return http.Request|any r1 "*http.Request"
function Request:WithContext(ctx) end


---Write
---func(io.Writer) error
-- Write writes an HTTP/1.1 request, which is the header and body, in wire format.
-- This method consults the following fields of the request:
-- 
-- 	Host
-- 	URL
-- 	Method (defaults to "GET")
-- 	Header
-- 	ContentLength
-- 	TransferEncoding
-- 	Body
-- 
-- If Body is present, Content-Length is <= 0 and [Request.TransferEncoding]
-- hasn't been set to "identity", Write adds "Transfer-Encoding:
-- chunked" to the header. Body is closed after it is sent.
---@param w io.Writer|any "io.Writer"
---@return string|nil|any r1 "error"
function Request:Write(w) end


---WriteProxy
---func(io.Writer) error
-- WriteProxy is like [Request.Write] but writes the request in the form
-- expected by an HTTP proxy. In particular, [Request.WriteProxy] writes the
-- initial Request-URI line of the request with an absolute URI, per
-- section 5.3 of RFC 7230, including the scheme and host.
-- In either case, WriteProxy also writes a Host header, using
-- either r.Host or r.URL.Host.
---@param w io.Writer|any "io.Writer"
---@return string|nil|any r1 "error"
function Request:WriteProxy(w) end

-- Response represents the response from an HTTP request.
-- 
-- The [Client] and [Transport] return Responses from servers once
-- the response headers have been received. The response body
-- is streamed on demand as the Body field is read.
---@class http.Response
local Response = {}
http.Response = Response

---check Type "*http.Response"
---@param value? any
---@return boolean
function Response.Check(value) end

---create Go "http.Response"
---@param value? any
---@return http.Response|any "*http.Response"
function Response.New(value) end

---create Go "http.Response"
---@param value? table|any
---@return http.Response|any "*http.Response"
function Response.NewFromTable(value) end

---create Go "http.Response"
---@param value? string|any
---@return http.Response|any "*http.Response"
function Response.NewFromJson(value) end

---create Go "http.Response"
---@param value? userdata|any
---@return http.Response|any "*http.Response"
function Response.NewFromUserData(value) end

---Body
---io.ReadCloser
-- Body represents the response body.
-- 
-- The response body is streamed on demand as the Body field
-- is read. If the network connection fails or the server
-- terminates the response, Body.Read calls return an error.
-- 
-- The http Client and Transport guarantee that Body is always
-- non-nil, even on responses without a body or responses with
-- a zero-length body. It is the caller's responsibility to
-- close Body. The default HTTP client's Transport may not
-- reuse HTTP/1.x "keep-alive" TCP connections if the Body is
-- not read to completion and closed.
-- 
-- The Body is automatically dechunked if the server replied
-- with a "chunked" Transfer-Encoding.
-- 
-- As of Go 1.12, the Body will also implement io.Writer
-- on a successful "101 Switching Protocols" response,
-- as used by WebSockets and HTTP/2's "h2c" mode.
---@type io.ReadCloser|any
Response.Body = nil

---Close
---bool
-- Close records whether the header directed that the connection be
-- closed after reading Body. The value is advice for clients: neither
-- ReadResponse nor Response.Write ever closes a connection.
---@type boolean|any
Response.Close = nil

---ContentLength
---int64
-- ContentLength records the length of the associated content. The
-- value -1 indicates that the length is unknown. Unless Request.Method
-- is "HEAD", values >= 0 indicate that the given number of bytes may
-- be read from Body.
---@type number|any
Response.ContentLength = nil

---Header
---http.Header
-- Header maps header keys to values. If the response had multiple
-- headers with the same key, they may be concatenated, with comma
-- delimiters.  (RFC 7230, section 3.2.2 requires that multiple headers
-- be semantically equivalent to a comma-delimited sequence.) When
-- Header values are duplicated by other fields in this struct (e.g.,
-- ContentLength, TransferEncoding, Trailer), the field values are
-- authoritative.
-- 
-- Keys in the map are canonicalized (see CanonicalHeaderKey).
---@type http.Header|any
Response.Header = nil

---Proto
---string
-- e.g. "HTTP/1.0"
---@type string|any
Response.Proto = nil

---ProtoMajor
---int
-- e.g. 1
---@type number|any
Response.ProtoMajor = nil

---ProtoMinor
---int
-- e.g. 0
---@type number|any
Response.ProtoMinor = nil

---Request
---*http.Request
-- Request is the request that was sent to obtain this Response.
-- Request's Body is nil (having already been consumed).
-- This is only populated for Client requests.
---@type http.Request|any
Response.Request = nil

---Status
---string
-- e.g. "200 OK"
---@type string|any
Response.Status = nil

---StatusCode
---int
-- e.g. 200
---@type number|any
Response.StatusCode = nil

---TLS
---*tls.ConnectionState
-- TLS contains information about the TLS connection on which the
-- response was received. It is nil for unencrypted responses.
-- The pointer is shared between responses and should not be
-- modified.
---@type tls.ConnectionState|any
Response.TLS = nil

---Trailer
---http.Header
-- Trailer maps trailer keys to values in the same
-- format as Header.
-- 
-- The Trailer initially contains only nil values, one for
-- each key specified in the server's "Trailer" header
-- value. Those values are not added to Header.
-- 
-- Trailer must not be accessed concurrently with Read calls
-- on the Body.
-- 
-- After Body.Read has returned io.EOF, Trailer will contain
-- any trailer values sent by the server.
---@type http.Header|any
Response.Trailer = nil

---TransferEncoding
---[]string
-- Contains transfer encodings from outer-most to inner-most. Value is
-- nil, means that "identity" encoding is used.
---@type string[]|any
Response.TransferEncoding = nil

---Uncompressed
---bool
-- Uncompressed reports whether the response was sent compressed but
-- was decompressed by the http package. When true, reading from
-- Body yields the uncompressed content instead of the compressed
-- content actually set from the server, ContentLength is set to -1,
-- and the "Content-Length" and "Content-Encoding" fields are deleted
-- from the responseHeader. To get the original response from
-- the server, set Transport.DisableCompression to true.
---@type boolean|any
Response.Uncompressed = nil


---Cookies
---func() []*http.Cookie
-- Cookies parses and returns the cookies set in the Set-Cookie headers.
---@return http.Cookie[]|any r1 "[]*http.Cookie"
function Response:Cookies() end


---Location
---func() (*url.URL, error)
-- Location returns the URL of the response's "Location" header,
-- if present. Relative redirects are resolved relative to
-- [Response.Request]. [ErrNoLocation] is returned if no
-- Location header is present.
---@return url.URL|any r1 "*url.URL"
---@return string|nil|any r2 "error"
function Response:Location() end


---ProtoAtLeast
---func(int, int) bool
-- ProtoAtLeast reports whether the HTTP protocol used
-- in the response is at least major.minor.
---@param major number|any "int"
---@param minor number|any "int"
---@return boolean|any r1 "bool"
function Response:ProtoAtLeast(major, minor) end


---Write
---func(io.Writer) error
-- Write writes r to w in the HTTP/1.x server response format,
-- including the status line, headers, body, and optional trailer.
-- 
-- This method consults the following fields of the response r:
-- 
-- 	StatusCode
-- 	ProtoMajor
-- 	ProtoMinor
-- 	Request.Method
-- 	TransferEncoding
-- 	Trailer
-- 	Body
-- 	ContentLength
-- 	Header, values for non-canonical keys will have unpredictable behavior
-- 
-- The Response Body is closed after it is sent.
---@param w io.Writer|any "io.Writer"
---@return string|nil|any r1 "error"
function Response:Write(w) end

-- A ResponseController is used by an HTTP handler to control the response.
-- 
-- A ResponseController may not be used after the [Handler.ServeHTTP] method has returned.
---@class http.ResponseController
local ResponseController = {}
http.ResponseController = ResponseController

---check Type "*http.ResponseController"
---@param value? any
---@return boolean
function ResponseController.Check(value) end

---create Go "http.ResponseController"
---@param value? any
---@return http.ResponseController|any "*http.ResponseController"
function ResponseController.New(value) end

---create Go "http.ResponseController"
---@param value? table|any
---@return http.ResponseController|any "*http.ResponseController"
function ResponseController.NewFromTable(value) end

---create Go "http.ResponseController"
---@param value? string|any
---@return http.ResponseController|any "*http.ResponseController"
function ResponseController.NewFromJson(value) end

---create Go "http.ResponseController"
---@param value? userdata|any
---@return http.ResponseController|any "*http.ResponseController"
function ResponseController.NewFromUserData(value) end


---EnableFullDuplex
---func() error
-- EnableFullDuplex indicates that the request handler will interleave reads from [Request.Body]
-- with writes to the [ResponseWriter].
-- 
-- For HTTP/1 requests, the Go HTTP server by default consumes any unread portion of
-- the request body before beginning to write the response, preventing handlers from
-- concurrently reading from the request and writing the response.
-- Calling EnableFullDuplex disables this behavior and permits handlers to continue to read
-- from the request while concurrently writing the response.
-- 
-- For HTTP/2 requests, the Go HTTP server always permits concurrent reads and responses.
---@return string|nil|any r1 "error"
function ResponseController:EnableFullDuplex() end


---Flush
---func() error
-- Flush flushes buffered data to the client.
---@return string|nil|any r1 "error"
function ResponseController:Flush() end


---Hijack
---func() (net.Conn, *bufio.ReadWriter, error)
-- Hijack lets the caller take over the connection.
-- See the Hijacker interface for details.
---@return net.Conn|any r1 "net.Conn"
---@return bufio.ReadWriter|any r2 "*bufio.ReadWriter"
---@return string|nil|any r3 "error"
function ResponseController:Hijack() end


---SetReadDeadline
---func(time.Time) error
-- SetReadDeadline sets the deadline for reading the entire request, including the body.
-- Reads from the request body after the deadline has been exceeded will return an error.
-- A zero value means no deadline.
-- 
-- Setting the read deadline after it has been exceeded will not extend it.
---@param deadline time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function ResponseController:SetReadDeadline(deadline) end


---SetWriteDeadline
---func(time.Time) error
-- SetWriteDeadline sets the deadline for writing the response.
-- Writes to the response body after the deadline has been exceeded will not block,
-- but may succeed if the data has been buffered.
-- A zero value means no deadline.
-- 
-- Setting the write deadline after it has been exceeded will not extend it.
---@param deadline time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function ResponseController:SetWriteDeadline(deadline) end

-- A ResponseWriter interface is used by an HTTP handler to
-- construct an HTTP response.
-- 
-- A ResponseWriter may not be used after [Handler.ServeHTTP] has returned.
---@class http.ResponseWriter
local ResponseWriter = {}
http.ResponseWriter = ResponseWriter

---check Type "http.ResponseWriter"
---@param value? any
---@return boolean
function ResponseWriter.Check(value) end

---create Go "http.ResponseWriter"
---@param value? any
---@return http.ResponseWriter|any "http.ResponseWriter"
function ResponseWriter.New(value) end

---create Go "http.ResponseWriter"
---@param value? table|any
---@return http.ResponseWriter|any "http.ResponseWriter"
function ResponseWriter.NewFromTable(value) end

---create Go "http.ResponseWriter"
---@param value? string|any
---@return http.ResponseWriter|any "http.ResponseWriter"
function ResponseWriter.NewFromJson(value) end

---create Go "http.ResponseWriter"
---@param value? userdata|any
---@return http.ResponseWriter|any "http.ResponseWriter"
function ResponseWriter.NewFromUserData(value) end


---Header
---func() http.Header
-- Header returns the header map that will be sent by
-- [ResponseWriter.WriteHeader]. The [Header] map also is the mechanism with which
-- [Handler] implementations can set HTTP trailers.
-- 
-- Changing the header map after a call to [ResponseWriter.WriteHeader] (or
-- [ResponseWriter.Write]) has no effect unless the HTTP status code was of the
-- 1xx class or the modified headers are trailers.
-- 
-- There are two ways to set Trailers. The preferred way is to
-- predeclare in the headers which trailers you will later
-- send by setting the "Trailer" header to the names of the
-- trailer keys which will come later. In this case, those
-- keys of the Header map are treated as if they were
-- trailers. See the example. The second way, for trailer
-- keys not known to the [Handler] until after the first [ResponseWriter.Write],
-- is to prefix the [Header] map keys with the [TrailerPrefix]
-- constant value.
-- 
-- To suppress automatic response headers (such as "Date"), set
-- their value to nil.
---@return http.Header|any r1 "http.Header"
function ResponseWriter:Header() end


---Write
---func([]byte) (int, error)
-- Write writes the data to the connection as part of an HTTP reply.
-- 
-- If [ResponseWriter.WriteHeader] has not yet been called, Write calls
-- WriteHeader(http.StatusOK) before writing the data. If the Header
-- does not contain a Content-Type line, Write adds a Content-Type set
-- to the result of passing the initial 512 bytes of written data to
-- [DetectContentType]. Additionally, if the total size of all written
-- data is under a few KB and there are no Flush calls, the
-- Content-Length header is added automatically.
-- 
-- Depending on the HTTP protocol version and the client, calling
-- Write or WriteHeader may prevent future reads on the
-- Request.Body. For HTTP/1.x requests, handlers should read any
-- needed request body data before writing the response. Once the
-- headers have been flushed (due to either an explicit Flusher.Flush
-- call or writing enough data to trigger a flush), the request body
-- may be unavailable. For HTTP/2 requests, the Go HTTP server permits
-- handlers to continue to read the request body while concurrently
-- writing the response. However, such behavior may not be supported
-- by all HTTP/2 clients. Handlers should read before writing if
-- possible to maximize compatibility.
---@param a1 string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function ResponseWriter:Write(a1) end


---WriteHeader
---func(int)
-- WriteHeader sends an HTTP response header with the provided
-- status code.
-- 
-- If WriteHeader is not called explicitly, the first call to Write
-- will trigger an implicit WriteHeader(http.StatusOK).
-- Thus explicit calls to WriteHeader are mainly used to
-- send error codes or 1xx informational responses.
-- 
-- The provided code must be a valid HTTP 1xx-5xx status code.
-- Any number of 1xx headers may be written, followed by at most
-- one 2xx-5xx header. 1xx headers are sent immediately, but 2xx-5xx
-- headers may be buffered. Use the Flusher interface to send
-- buffered data. The header map is cleared when 2xx-5xx headers are
-- sent, but not with 1xx headers.
-- 
-- The server will automatically send a 100 (Continue) header
-- on the first read from the request body if the request has
-- an "Expect: 100-continue" header.
---@param statusCode number|any "int"
function ResponseWriter:WriteHeader(statusCode) end

-- RoundTripper is an interface representing the ability to execute a
-- single HTTP transaction, obtaining the [Response] for a given [Request].
-- 
-- A RoundTripper must be safe for concurrent use by multiple
-- goroutines.
---@class http.RoundTripper
local RoundTripper = {}
http.RoundTripper = RoundTripper

---check Type "http.RoundTripper"
---@param value? any
---@return boolean
function RoundTripper.Check(value) end

---create Go "http.RoundTripper"
---@param value? any
---@return http.RoundTripper|any "http.RoundTripper"
function RoundTripper.New(value) end

---create Go "http.RoundTripper"
---@param value? table|any
---@return http.RoundTripper|any "http.RoundTripper"
function RoundTripper.NewFromTable(value) end

---create Go "http.RoundTripper"
---@param value? string|any
---@return http.RoundTripper|any "http.RoundTripper"
function RoundTripper.NewFromJson(value) end

---create Go "http.RoundTripper"
---@param value? userdata|any
---@return http.RoundTripper|any "http.RoundTripper"
function RoundTripper.NewFromUserData(value) end


---RoundTrip
---func(*http.Request) (*http.Response, error)
-- RoundTrip executes a single HTTP transaction, returning
-- a Response for the provided Request.
-- 
-- RoundTrip should not attempt to interpret the response. In
-- particular, RoundTrip must return err == nil if it obtained
-- a response, regardless of the response's HTTP status code.
-- A non-nil err should be reserved for failure to obtain a
-- response. Similarly, RoundTrip should not attempt to
-- handle higher-level protocol details such as redirects,
-- authentication, or cookies.
-- 
-- RoundTrip should not modify the request, except for
-- consuming and closing the Request's Body. RoundTrip may
-- read fields of the request in a separate goroutine. Callers
-- should not mutate or reuse the request until the Response's
-- Body has been closed.
-- 
-- RoundTrip must always close the body, including on errors,
-- but depending on the implementation may do so in a separate
-- goroutine even after RoundTrip returns. This means that
-- callers wanting to reuse the body for subsequent requests
-- must arrange to wait for the Close call before doing so.
-- 
-- The Request's URL and Header fields must be initialized.
---@param a1 http.Request|any "*http.Request"
---@return http.Response|any r1 "*http.Response"
---@return string|nil|any r2 "error"
function RoundTripper:RoundTrip(a1) end

-- SameSite allows a server to define a cookie attribute making it impossible for
-- the browser to send this cookie along with cross-site requests. The main
-- goal is to mitigate the risk of cross-origin information leakage, and provide
-- some protection against cross-site request forgery attacks.
-- 
-- See https:--tools.ietf.org/html/draft-ietf-httpbis-cookie-same-site-00 for details.
---@class http.SameSite
local SameSite = {}
http.SameSite = SameSite

---check Type "*http.SameSite"
---@param value? any
---@return boolean
function SameSite.Check(value) end

---create Go "http.SameSite"
---@param value? any
---@return http.SameSite|any "*http.SameSite"
function SameSite.New(value) end

---create Go "http.SameSite"
---@param value? table|any
---@return http.SameSite|any "*http.SameSite"
function SameSite.NewFromTable(value) end

---create Go "http.SameSite"
---@param value? string|any
---@return http.SameSite|any "*http.SameSite"
function SameSite.NewFromJson(value) end

---create Go "http.SameSite"
---@param value? userdata|any
---@return http.SameSite|any "*http.SameSite"
function SameSite.NewFromUserData(value) end

-- ServeMux is an HTTP request multiplexer.
-- It matches the URL of each incoming request against a list of registered
-- patterns and calls the handler for the pattern that
-- most closely matches the URL.
-- 
-- # Patterns
-- 
-- Patterns can match the method, host and path of a request.
-- Some examples:
-- 
--   - "/index.html" matches the path "/index.html" for any host and method.
--   - "GET /static/" matches a GET request whose path begins with "/static/".
--   - "example.com/" matches any request to the host "example.com".
--   - "example.com/{$}" matches requests with host "example.com" and path "/".
--   - "/b/{bucket}/o/{objectname...}" matches paths whose first segment is "b"
--     and whose third segment is "o". The name "bucket" denotes the second
--     segment and "objectname" denotes the remainder of the path.
-- 
-- In general, a pattern looks like
-- 
-- 	[METHOD ][HOST]/[PATH]
-- 
-- All three parts are optional; "/" is a valid pattern.
-- If METHOD is present, it must be followed by at least one space or tab.
-- 
-- Literal (that is, non-wildcard) parts of a pattern match
-- the corresponding parts of a request case-sensitively.
-- 
-- A pattern with no method matches every method. A pattern
-- with the method GET matches both GET and HEAD requests.
-- Otherwise, the method must match exactly.
-- 
-- A pattern with no host matches every host.
-- A pattern with a host matches URLs on that host only.
-- 
-- A path can include wildcard segments of the form {NAME} or {NAME...}.
-- For example, "/b/{bucket}/o/{objectname...}".
-- The wildcard name must be a valid Go identifier.
-- Wildcards must be full path segments: they must be preceded by a slash and followed by
-- either a slash or the end of the string.
-- For example, "/b_{bucket}" is not a valid pattern.
-- 
-- Normally a wildcard matches only a single path segment,
-- ending at the next literal slash (not %2F) in the request URL.
-- But if the "..." is present, then the wildcard matches the remainder of the URL path, including slashes.
-- (Therefore it is invalid for a "..." wildcard to appear anywhere but at the end of a pattern.)
-- The match for a wildcard can be obtained by calling [Request.PathValue] with the wildcard's name.
-- A trailing slash in a path acts as an anonymous "..." wildcard.
-- 
-- The special wildcard {$} matches only the end of the URL.
-- For example, the pattern "/{$}" matches only the path "/",
-- whereas the pattern "/" matches every path.
-- 
-- For matching, both pattern paths and incoming request paths are unescaped segment by segment.
-- So, for example, the path "/a%2Fb/100%25" is treated as having two segments, "a/b" and "100%".
-- The pattern "/a%2fb/" matches it, but the pattern "/a/b/" does not.
-- 
-- # Precedence
-- 
-- If two or more patterns match a request, then the most specific pattern takes precedence.
-- A pattern P1 is more specific than P2 if P1 matches a strict subset of P2’s requests;
-- that is, if P2 matches all the requests of P1 and more.
-- If neither is more specific, then the patterns conflict.
-- There is one exception to this rule, for backwards compatibility:
-- if two patterns would otherwise conflict and one has a host while the other does not,
-- then the pattern with the host takes precedence.
-- If a pattern passed to [ServeMux.Handle] or [ServeMux.HandleFunc] conflicts with
-- another pattern that is already registered, those functions panic.
-- 
-- As an example of the general rule, "/images/thumbnails/" is more specific than "/images/",
-- so both can be registered.
-- The former matches paths beginning with "/images/thumbnails/"
-- and the latter will match any other path in the "/images/" subtree.
-- 
-- As another example, consider the patterns "GET /" and "/index.html":
-- both match a GET request for "/index.html", but the former pattern
-- matches all other GET and HEAD requests, while the latter matches any
-- request for "/index.html" that uses a different method.
-- The patterns conflict.
-- 
-- # Trailing-slash redirection
-- 
-- Consider a [ServeMux] with a handler for a subtree, registered using a trailing slash or "..." wildcard.
-- If the ServeMux receives a request for the subtree root without a trailing slash,
-- it redirects the request by adding the trailing slash.
-- This behavior can be overridden with a separate registration for the path without
-- the trailing slash or "..." wildcard. For example, registering "/images/" causes ServeMux
-- to redirect a request for "/images" to "/images/", unless "/images" has
-- been registered separately.
-- 
-- # Request sanitizing
-- 
-- ServeMux also takes care of sanitizing the URL request path and the Host
-- header, stripping the port number and redirecting any request containing . or
-- .. segments or repeated slashes to an equivalent, cleaner URL.
-- Escaped path elements such as "%2e" for "." and "%2f" for "/" are preserved
-- and aren't considered separators for request routing.
-- 
-- # Compatibility
-- 
-- The pattern syntax and matching behavior of ServeMux changed significantly
-- in Go 1.22. To restore the old behavior, set the GODEBUG environment variable
-- to "httpmuxgo121=1". This setting is read once, at program startup; changes
-- during execution will be ignored.
-- 
-- The backwards-incompatible changes include:
--   - Wildcards are just ordinary literal path segments in 1.21.
--     For example, the pattern "/{x}" will match only that path in 1.21,
--     but will match any one-segment path in 1.22.
--   - In 1.21, no pattern was rejected, unless it was empty or conflicted with an existing pattern.
--     In 1.22, syntactically invalid patterns will cause [ServeMux.Handle] and [ServeMux.HandleFunc] to panic.
--     For example, in 1.21, the patterns "/{"  and "/a{x}" match themselves,
--     but in 1.22 they are invalid and will cause a panic when registered.
--   - In 1.22, each segment of a pattern is unescaped; this was not done in 1.21.
--     For example, in 1.22 the pattern "/%61" matches the path "/a" ("%61" being the URL escape sequence for "a"),
--     but in 1.21 it would match only the path "/%2561" (where "%25" is the escape for the percent sign).
--   - When matching patterns to paths, in 1.22 each segment of the path is unescaped; in 1.21, the entire path is unescaped.
--     This change mostly affects how paths with %2F escapes adjacent to slashes are treated.
--     See https:--go.dev/issue/21955 for details.
---@class http.ServeMux
local ServeMux = {}
http.ServeMux = ServeMux

---check Type "*http.ServeMux"
---@param value? any
---@return boolean
function ServeMux.Check(value) end

---create Go "http.ServeMux"
---@param value? any
---@return http.ServeMux|any "*http.ServeMux"
function ServeMux.New(value) end

---create Go "http.ServeMux"
---@param value? table|any
---@return http.ServeMux|any "*http.ServeMux"
function ServeMux.NewFromTable(value) end

---create Go "http.ServeMux"
---@param value? string|any
---@return http.ServeMux|any "*http.ServeMux"
function ServeMux.NewFromJson(value) end

---create Go "http.ServeMux"
---@param value? userdata|any
---@return http.ServeMux|any "*http.ServeMux"
function ServeMux.NewFromUserData(value) end


---Handle
---func(string, http.Handler)
-- Handle registers the handler for the given pattern.
-- If the given pattern conflicts, with one that is already registered, Handle
-- panics.
---@param pattern string|any "string"
---@param handler http.Handler|any "http.Handler"
function ServeMux:Handle(pattern, handler) end


---HandleFunc
---func(string, func(http.ResponseWriter, *http.Request))
-- HandleFunc registers the handler function for the given pattern.
-- If the given pattern conflicts, with one that is already registered, HandleFunc
-- panics.
---@param pattern string|any "string"
---@param handler function|any "func(http.ResponseWriter, *http.Request)"
function ServeMux:HandleFunc(pattern, handler) end


---Handler
---func(*http.Request) (http.Handler, string)
-- Handler returns the handler to use for the given request,
-- consulting r.Method, r.Host, and r.URL.Path. It always returns
-- a non-nil handler. If the path is not in its canonical form, the
-- handler will be an internally-generated handler that redirects
-- to the canonical path. If the host contains a port, it is ignored
-- when matching handlers.
-- 
-- The path and host are used unchanged for CONNECT requests.
-- 
-- Handler also returns the registered pattern that matches the
-- request or, in the case of internally-generated redirects,
-- the path that will match after following the redirect.
-- 
-- If there is no registered handler that applies to the request,
-- Handler returns a “page not found” handler and an empty pattern.
---@param r http.Request|any "*http.Request"
---@return http.Handler|any h "http.Handler"
---@return string|any pattern "string"
function ServeMux:Handler(r) end


---ServeHTTP
---func(http.ResponseWriter, *http.Request)
-- ServeHTTP dispatches the request to the handler whose
-- pattern most closely matches the request URL.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r http.Request|any "*http.Request"
function ServeMux:ServeHTTP(w, r) end

-- A Server defines parameters for running an HTTP server.
-- The zero value for Server is a valid configuration.
---@class http.Server
local Server = {}
http.Server = Server

---check Type "*http.Server"
---@param value? any
---@return boolean
function Server.Check(value) end

---create Go "http.Server"
---@param value? any
---@return http.Server|any "*http.Server"
function Server.New(value) end

---create Go "http.Server"
---@param value? table|any
---@return http.Server|any "*http.Server"
function Server.NewFromTable(value) end

---create Go "http.Server"
---@param value? string|any
---@return http.Server|any "*http.Server"
function Server.NewFromJson(value) end

---create Go "http.Server"
---@param value? userdata|any
---@return http.Server|any "*http.Server"
function Server.NewFromUserData(value) end

---Addr
---string
-- Addr optionally specifies the TCP address for the server to listen on,
-- in the form "host:port". If empty, ":http" (port 80) is used.
-- The service names are defined in RFC 6335 and assigned by IANA.
-- See net.Dial for details of the address format.
---@type string|any
Server.Addr = nil

---BaseContext
---func(net.Listener) context.Context
-- BaseContext optionally specifies a function that returns
-- the base context for incoming requests on this server.
-- The provided Listener is the specific Listener that's
-- about to start accepting requests.
-- If BaseContext is nil, the default is context.Background().
-- If non-nil, it must return a non-nil context.
---@type function|any
Server.BaseContext = nil

---ConnContext
---func(context.Context, net.Conn) context.Context
-- ConnContext optionally specifies a function that modifies
-- the context used for a new connection c. The provided ctx
-- is derived from the base context and has a ServerContextKey
-- value.
---@type function|any
Server.ConnContext = nil

---ConnState
---func(net.Conn, http.ConnState)
-- ConnState specifies an optional callback function that is
-- called when a client connection changes state. See the
-- ConnState type and associated constants for details.
---@type function|any
Server.ConnState = nil

---DisableGeneralOptionsHandler
---bool
-- DisableGeneralOptionsHandler, if true, passes "OPTIONS *" requests to the Handler,
-- otherwise responds with 200 OK and Content-Length: 0.
---@type boolean|any
Server.DisableGeneralOptionsHandler = nil

---ErrorLog
---*log.Logger
-- ErrorLog specifies an optional logger for errors accepting
-- connections, unexpected behavior from handlers, and
-- underlying FileSystem errors.
-- If nil, logging is done via the log package's standard logger.
---@type log.Logger|any
Server.ErrorLog = nil

---HTTP2
---*http.HTTP2Config
-- HTTP2 configures HTTP/2 connections.
-- 
-- This field does not yet have any effect.
-- See https:--go.dev/issue/67813.
---@type http.HTTP2Config|any
Server.HTTP2 = nil

---Handler
---http.Handler
-- handler to invoke, http.DefaultServeMux if nil
---@type http.Handler|any
Server.Handler = nil

---IdleTimeout
---time.Duration
-- IdleTimeout is the maximum amount of time to wait for the
-- next request when keep-alives are enabled. If zero, the value
-- of ReadTimeout is used. If negative, or if zero and ReadTimeout
-- is zero or negative, there is no timeout.
---@type number|any
Server.IdleTimeout = nil

---MaxHeaderBytes
---int
-- MaxHeaderBytes controls the maximum number of bytes the
-- server will read parsing the request header's keys and
-- values, including the request line. It does not limit the
-- size of the request body.
-- If zero, DefaultMaxHeaderBytes is used.
---@type number|any
Server.MaxHeaderBytes = nil

---Protocols
---*http.Protocols
-- Protocols is the set of protocols accepted by the server.
-- 
-- If Protocols includes UnencryptedHTTP2, the server will accept
-- unencrypted HTTP/2 connections. The server can serve both
-- HTTP/1 and unencrypted HTTP/2 on the same address and port.
-- 
-- If Protocols is nil, the default is usually HTTP/1 and HTTP/2.
-- If TLSNextProto is non-nil and does not contain an "h2" entry,
-- the default is HTTP/1 only.
---@type http.Protocols|any
Server.Protocols = nil

---ReadHeaderTimeout
---time.Duration
-- ReadHeaderTimeout is the amount of time allowed to read
-- request headers. The connection's read deadline is reset
-- after reading the headers and the Handler can decide what
-- is considered too slow for the body. If zero, the value of
-- ReadTimeout is used. If negative, or if zero and ReadTimeout
-- is zero or negative, there is no timeout.
---@type number|any
Server.ReadHeaderTimeout = nil

---ReadTimeout
---time.Duration
-- ReadTimeout is the maximum duration for reading the entire
-- request, including the body. A zero or negative value means
-- there will be no timeout.
-- 
-- Because ReadTimeout does not let Handlers make per-request
-- decisions on each request body's acceptable deadline or
-- upload rate, most users will prefer to use
-- ReadHeaderTimeout. It is valid to use them both.
---@type number|any
Server.ReadTimeout = nil

---TLSConfig
---*tls.Config
-- TLSConfig optionally provides a TLS configuration for use
-- by ServeTLS and ListenAndServeTLS. Note that this value is
-- cloned by ServeTLS and ListenAndServeTLS, so it's not
-- possible to modify the configuration with methods like
-- tls.Config.SetSessionTicketKeys. To use
-- SetSessionTicketKeys, use Server.Serve with a TLS Listener
-- instead.
---@type tls.Config|any
Server.TLSConfig = nil

---TLSNextProto
---map[string]func(*http.Server, *tls.Conn, http.Handler)
-- TLSNextProto optionally specifies a function to take over
-- ownership of the provided TLS connection when an ALPN
-- protocol upgrade has occurred. The map key is the protocol
-- name negotiated. The Handler argument should be used to
-- handle HTTP requests and will initialize the Request's TLS
-- and RemoteAddr if not already set. The connection is
-- automatically closed when the function returns.
-- If TLSNextProto is not nil, HTTP/2 support is not enabled
-- automatically.
---@type table|any
Server.TLSNextProto = nil

---WriteTimeout
---time.Duration
-- WriteTimeout is the maximum duration before timing out
-- writes of the response. It is reset whenever a new
-- request's header is read. Like ReadTimeout, it does not
-- let Handlers make decisions on a per-request basis.
-- A zero or negative value means there will be no timeout.
---@type number|any
Server.WriteTimeout = nil


---Close
---func() error
-- Close immediately closes all active net.Listeners and any
-- connections in state [StateNew], [StateActive], or [StateIdle]. For a
-- graceful shutdown, use [Server.Shutdown].
-- 
-- Close does not attempt to close (and does not even know about)
-- any hijacked connections, such as WebSockets.
-- 
-- Close returns any error returned from closing the [Server]'s
-- underlying Listener(s).
---@return string|nil|any r1 "error"
function Server:Close() end


---ListenAndServe
---func() error
-- ListenAndServe listens on the TCP network address s.Addr and then
-- calls [Serve] to handle requests on incoming connections.
-- Accepted connections are configured to enable TCP keep-alives.
-- 
-- If s.Addr is blank, ":http" is used.
-- 
-- ListenAndServe always returns a non-nil error. After [Server.Shutdown] or [Server.Close],
-- the returned error is [ErrServerClosed].
---@return string|nil|any r1 "error"
function Server:ListenAndServe() end


---ListenAndServeTLS
---func(string, string) error
-- ListenAndServeTLS listens on the TCP network address s.Addr and
-- then calls [ServeTLS] to handle requests on incoming TLS connections.
-- Accepted connections are configured to enable TCP keep-alives.
-- 
-- Filenames containing a certificate and matching private key for the
-- server must be provided if neither the [Server]'s TLSConfig.Certificates
-- nor TLSConfig.GetCertificate are populated. If the certificate is
-- signed by a certificate authority, the certFile should be the
-- concatenation of the server's certificate, any intermediates, and
-- the CA's certificate.
-- 
-- If s.Addr is blank, ":https" is used.
-- 
-- ListenAndServeTLS always returns a non-nil error. After [Server.Shutdown] or
-- [Server.Close], the returned error is [ErrServerClosed].
---@param certFile string|any "string"
---@param keyFile string|any "string"
---@return string|nil|any r1 "error"
function Server:ListenAndServeTLS(certFile, keyFile) end


---RegisterOnShutdown
---func(func())
-- RegisterOnShutdown registers a function to call on [Server.Shutdown].
-- This can be used to gracefully shutdown connections that have
-- undergone ALPN protocol upgrade or that have been hijacked.
-- This function should start protocol-specific graceful shutdown,
-- but should not wait for shutdown to complete.
---@param f function|any "func()"
function Server:RegisterOnShutdown(f) end


---Serve
---func(net.Listener) error
-- Serve accepts incoming connections on the Listener l, creating a
-- new service goroutine for each. The service goroutines read requests and
-- then call s.Handler to reply to them.
-- 
-- HTTP/2 support is only enabled if the Listener returns [*tls.Conn]
-- connections and they were configured with "h2" in the TLS
-- Config.NextProtos.
-- 
-- Serve always returns a non-nil error and closes l.
-- After [Server.Shutdown] or [Server.Close], the returned error is [ErrServerClosed].
---@param l net.Listener|any "net.Listener"
---@return string|nil|any r1 "error"
function Server:Serve(l) end


---ServeTLS
---func(net.Listener, string, string) error
-- ServeTLS accepts incoming connections on the Listener l, creating a
-- new service goroutine for each. The service goroutines perform TLS
-- setup and then read requests, calling s.Handler to reply to them.
-- 
-- Files containing a certificate and matching private key for the
-- server must be provided if neither the [Server]'s
-- TLSConfig.Certificates, TLSConfig.GetCertificate nor
-- config.GetConfigForClient are populated.
-- If the certificate is signed by a certificate authority, the
-- certFile should be the concatenation of the server's certificate,
-- any intermediates, and the CA's certificate.
-- 
-- ServeTLS always returns a non-nil error. After [Server.Shutdown] or [Server.Close], the
-- returned error is [ErrServerClosed].
---@param l net.Listener|any "net.Listener"
---@param certFile string|any "string"
---@param keyFile string|any "string"
---@return string|nil|any r1 "error"
function Server:ServeTLS(l, certFile, keyFile) end


---SetKeepAlivesEnabled
---func(bool)
-- SetKeepAlivesEnabled controls whether HTTP keep-alives are enabled.
-- By default, keep-alives are always enabled. Only very
-- resource-constrained environments or servers in the process of
-- shutting down should disable them.
---@param v boolean|any "bool"
function Server:SetKeepAlivesEnabled(v) end


---Shutdown
---func(context.Context) error
-- Shutdown gracefully shuts down the server without interrupting any
-- active connections. Shutdown works by first closing all open
-- listeners, then closing all idle connections, and then waiting
-- indefinitely for connections to return to idle and then shut down.
-- If the provided context expires before the shutdown is complete,
-- Shutdown returns the context's error, otherwise it returns any
-- error returned from closing the [Server]'s underlying Listener(s).
-- 
-- When Shutdown is called, [Serve], [ListenAndServe], and
-- [ListenAndServeTLS] immediately return [ErrServerClosed]. Make sure the
-- program doesn't exit and waits instead for Shutdown to return.
-- 
-- Shutdown does not attempt to close nor wait for hijacked
-- connections such as WebSockets. The caller of Shutdown should
-- separately notify such long-lived connections of shutdown and wait
-- for them to close, if desired. See [Server.RegisterOnShutdown] for a way to
-- register shutdown notification functions.
-- 
-- Once Shutdown has been called on a server, it may not be reused;
-- future calls to methods such as Serve will return ErrServerClosed.
---@param ctx context.Context|any "context.Context"
---@return string|nil|any r1 "error"
function Server:Shutdown(ctx) end

-- Transport is an implementation of [RoundTripper] that supports HTTP,
-- HTTPS, and HTTP proxies (for either HTTP or HTTPS with CONNECT).
-- 
-- By default, Transport caches connections for future re-use.
-- This may leave many open connections when accessing many hosts.
-- This behavior can be managed using [Transport.CloseIdleConnections] method
-- and the [Transport.MaxIdleConnsPerHost] and [Transport.DisableKeepAlives] fields.
-- 
-- Transports should be reused instead of created as needed.
-- Transports are safe for concurrent use by multiple goroutines.
-- 
-- A Transport is a low-level primitive for making HTTP and HTTPS requests.
-- For high-level functionality, such as cookies and redirects, see [Client].
-- 
-- Transport uses HTTP/1.1 for HTTP URLs and either HTTP/1.1 or HTTP/2
-- for HTTPS URLs, depending on whether the server supports HTTP/2,
-- and how the Transport is configured. The [DefaultTransport] supports HTTP/2.
-- To explicitly enable HTTP/2 on a transport, set [Transport.Protocols].
-- 
-- Responses with status codes in the 1xx range are either handled
-- automatically (100 expect-continue) or ignored. The one
-- exception is HTTP status code 101 (Switching Protocols), which is
-- considered a terminal status and returned by [Transport.RoundTrip]. To see the
-- ignored 1xx responses, use the httptrace trace package's
-- ClientTrace.Got1xxResponse.
-- 
-- Transport only retries a request upon encountering a network error
-- if the connection has been already been used successfully and if the
-- request is idempotent and either has no body or has its [Request.GetBody]
-- defined. HTTP requests are considered idempotent if they have HTTP methods
-- GET, HEAD, OPTIONS, or TRACE; or if their [Header] map contains an
-- "Idempotency-Key" or "X-Idempotency-Key" entry. If the idempotency key
-- value is a zero-length slice, the request is treated as idempotent but the
-- header is not sent on the wire.
---@class http.Transport
local Transport = {}
http.Transport = Transport

---check Type "*http.Transport"
---@param value? any
---@return boolean
function Transport.Check(value) end

---create Go "http.Transport"
---@param value? any
---@return http.Transport|any "*http.Transport"
function Transport.New(value) end

---create Go "http.Transport"
---@param value? table|any
---@return http.Transport|any "*http.Transport"
function Transport.NewFromTable(value) end

---create Go "http.Transport"
---@param value? string|any
---@return http.Transport|any "*http.Transport"
function Transport.NewFromJson(value) end

---create Go "http.Transport"
---@param value? userdata|any
---@return http.Transport|any "*http.Transport"
function Transport.NewFromUserData(value) end

---Dial
---func(string, string) (net.Conn, error)
-- Dial specifies the dial function for creating unencrypted TCP connections.
-- 
-- Dial runs concurrently with calls to RoundTrip.
-- A RoundTrip call that initiates a dial may end up using
-- a connection dialed previously when the earlier connection
-- becomes idle before the later Dial completes.
-- 
-- Deprecated: Use DialContext instead, which allows the transport
-- to cancel dials as soon as they are no longer needed.
-- If both are set, DialContext takes priority.
---@type function|any
Transport.Dial = nil

---DialContext
---func(context.Context, string, string) (net.Conn, error)
-- DialContext specifies the dial function for creating unencrypted TCP connections.
-- If DialContext is nil (and the deprecated Dial below is also nil),
-- then the transport dials using package net.
-- 
-- DialContext runs concurrently with calls to RoundTrip.
-- A RoundTrip call that initiates a dial may end up using
-- a connection dialed previously when the earlier connection
-- becomes idle before the later DialContext completes.
---@type function|any
Transport.DialContext = nil

---DialTLS
---func(string, string) (net.Conn, error)
-- DialTLS specifies an optional dial function for creating
-- TLS connections for non-proxied HTTPS requests.
-- 
-- Deprecated: Use DialTLSContext instead, which allows the transport
-- to cancel dials as soon as they are no longer needed.
-- If both are set, DialTLSContext takes priority.
---@type function|any
Transport.DialTLS = nil

---DialTLSContext
---func(context.Context, string, string) (net.Conn, error)
-- DialTLSContext specifies an optional dial function for creating
-- TLS connections for non-proxied HTTPS requests.
-- 
-- If DialTLSContext is nil (and the deprecated DialTLS below is also nil),
-- DialContext and TLSClientConfig are used.
-- 
-- If DialTLSContext is set, the Dial and DialContext hooks are not used for HTTPS
-- requests and the TLSClientConfig and TLSHandshakeTimeout
-- are ignored. The returned net.Conn is assumed to already be
-- past the TLS handshake.
---@type function|any
Transport.DialTLSContext = nil

---DisableCompression
---bool
-- DisableCompression, if true, prevents the Transport from
-- requesting compression with an "Accept-Encoding: gzip"
-- request header when the Request contains no existing
-- Accept-Encoding value. If the Transport requests gzip on
-- its own and gets a gzipped response, it's transparently
-- decoded in the Response.Body. However, if the user
-- explicitly requested gzip it is not automatically
-- uncompressed.
---@type boolean|any
Transport.DisableCompression = nil

---DisableKeepAlives
---bool
-- DisableKeepAlives, if true, disables HTTP keep-alives and
-- will only use the connection to the server for a single
-- HTTP request.
-- 
-- This is unrelated to the similarly named TCP keep-alives.
---@type boolean|any
Transport.DisableKeepAlives = nil

---ExpectContinueTimeout
---time.Duration
-- ExpectContinueTimeout, if non-zero, specifies the amount of
-- time to wait for a server's first response headers after fully
-- writing the request headers if the request has an
-- "Expect: 100-continue" header. Zero means no timeout and
-- causes the body to be sent immediately, without
-- waiting for the server to approve.
-- This time does not include the time to send the request header.
---@type number|any
Transport.ExpectContinueTimeout = nil

---ForceAttemptHTTP2
---bool
-- ForceAttemptHTTP2 controls whether HTTP/2 is enabled when a non-zero
-- Dial, DialTLS, or DialContext func or TLSClientConfig is provided.
-- By default, use of any those fields conservatively disables HTTP/2.
-- To use a custom dialer or TLS config and still attempt HTTP/2
-- upgrades, set this to true.
---@type boolean|any
Transport.ForceAttemptHTTP2 = nil

---GetProxyConnectHeader
---func(context.Context, *url.URL, string) (http.Header, error)
-- GetProxyConnectHeader optionally specifies a func to return
-- headers to send to proxyURL during a CONNECT request to the
-- ip:port target.
-- If it returns an error, the Transport's RoundTrip fails with
-- that error. It can return (nil, nil) to not add headers.
-- If GetProxyConnectHeader is non-nil, ProxyConnectHeader is
-- ignored.
---@type function|any
Transport.GetProxyConnectHeader = nil

---HTTP2
---*http.HTTP2Config
-- HTTP2 configures HTTP/2 connections.
-- 
-- This field does not yet have any effect.
-- See https:--go.dev/issue/67813.
---@type http.HTTP2Config|any
Transport.HTTP2 = nil

---IdleConnTimeout
---time.Duration
-- IdleConnTimeout is the maximum amount of time an idle
-- (keep-alive) connection will remain idle before closing
-- itself.
-- Zero means no limit.
---@type number|any
Transport.IdleConnTimeout = nil

---MaxConnsPerHost
---int
-- MaxConnsPerHost optionally limits the total number of
-- connections per host, including connections in the dialing,
-- active, and idle states. On limit violation, dials will block.
-- 
-- Zero means no limit.
---@type number|any
Transport.MaxConnsPerHost = nil

---MaxIdleConns
---int
-- MaxIdleConns controls the maximum number of idle (keep-alive)
-- connections across all hosts. Zero means no limit.
---@type number|any
Transport.MaxIdleConns = nil

---MaxIdleConnsPerHost
---int
-- MaxIdleConnsPerHost, if non-zero, controls the maximum idle
-- (keep-alive) connections to keep per-host. If zero,
-- DefaultMaxIdleConnsPerHost is used.
---@type number|any
Transport.MaxIdleConnsPerHost = nil

---MaxResponseHeaderBytes
---int64
-- MaxResponseHeaderBytes specifies a limit on how many
-- response bytes are allowed in the server's response
-- header.
-- 
-- Zero means to use a default limit.
---@type number|any
Transport.MaxResponseHeaderBytes = nil

---OnProxyConnectResponse
---func(context.Context, *url.URL, *http.Request, *http.Response) error
-- OnProxyConnectResponse is called when the Transport gets an HTTP response from
-- a proxy for a CONNECT request. It's called before the check for a 200 OK response.
-- If it returns an error, the request fails with that error.
---@type function|any
Transport.OnProxyConnectResponse = nil

---Protocols
---*http.Protocols
-- Protocols is the set of protocols supported by the transport.
-- 
-- If Protocols includes UnencryptedHTTP2 and does not include HTTP1,
-- the transport will use unencrypted HTTP/2 for requests for http:-- URLs.
-- 
-- If Protocols is nil, the default is usually HTTP/1 only.
-- If ForceAttemptHTTP2 is true, or if TLSNextProto contains an "h2" entry,
-- the default is HTTP/1 and HTTP/2.
---@type http.Protocols|any
Transport.Protocols = nil

---Proxy
---func(*http.Request) (*url.URL, error)
-- Proxy specifies a function to return a proxy for a given
-- Request. If the function returns a non-nil error, the
-- request is aborted with the provided error.
-- 
-- The proxy type is determined by the URL scheme. "http",
-- "https", "socks5", and "socks5h" are supported. If the scheme is empty,
-- "http" is assumed.
-- "socks5" is treated the same as "socks5h".
-- 
-- If the proxy URL contains a userinfo subcomponent,
-- the proxy request will pass the username and password
-- in a Proxy-Authorization header.
-- 
-- If Proxy is nil or returns a nil *URL, no proxy is used.
---@type function|any
Transport.Proxy = nil

---ProxyConnectHeader
---http.Header
-- ProxyConnectHeader optionally specifies headers to send to
-- proxies during CONNECT requests.
-- To set the header dynamically, see GetProxyConnectHeader.
---@type http.Header|any
Transport.ProxyConnectHeader = nil

---ReadBufferSize
---int
-- ReadBufferSize specifies the size of the read buffer used
-- when reading from the transport.
-- If zero, a default (currently 4KB) is used.
---@type number|any
Transport.ReadBufferSize = nil

---ResponseHeaderTimeout
---time.Duration
-- ResponseHeaderTimeout, if non-zero, specifies the amount of
-- time to wait for a server's response headers after fully
-- writing the request (including its body, if any). This
-- time does not include the time to read the response body.
---@type number|any
Transport.ResponseHeaderTimeout = nil

---TLSClientConfig
---*tls.Config
-- TLSClientConfig specifies the TLS configuration to use with
-- tls.Client.
-- If nil, the default configuration is used.
-- If non-nil, HTTP/2 support may not be enabled by default.
---@type tls.Config|any
Transport.TLSClientConfig = nil

---TLSHandshakeTimeout
---time.Duration
-- TLSHandshakeTimeout specifies the maximum amount of time to
-- wait for a TLS handshake. Zero means no timeout.
---@type number|any
Transport.TLSHandshakeTimeout = nil

---TLSNextProto
---map[string]func(string, *tls.Conn) http.RoundTripper
-- TLSNextProto specifies how the Transport switches to an
-- alternate protocol (such as HTTP/2) after a TLS ALPN
-- protocol negotiation. If Transport dials a TLS connection
-- with a non-empty protocol name and TLSNextProto contains a
-- map entry for that key (such as "h2"), then the func is
-- called with the request's authority (such as "example.com"
-- or "example.com:1234") and the TLS connection. The function
-- must return a RoundTripper that then handles the request.
-- If TLSNextProto is not nil, HTTP/2 support is not enabled
-- automatically.
---@type table|any
Transport.TLSNextProto = nil

---WriteBufferSize
---int
-- WriteBufferSize specifies the size of the write buffer used
-- when writing to the transport.
-- If zero, a default (currently 4KB) is used.
---@type number|any
Transport.WriteBufferSize = nil


---CancelRequest
---func(*http.Request)
-- CancelRequest cancels an in-flight request by closing its connection.
-- CancelRequest should only be called after [Transport.RoundTrip] has returned.
-- 
-- Deprecated: Use [Request.WithContext] to create a request with a
-- cancelable context instead. CancelRequest cannot cancel HTTP/2
-- requests. This may become a no-op in a future release of Go.
---@param req http.Request|any "*http.Request"
function Transport:CancelRequest(req) end


---Clone
---func() *http.Transport
-- Clone returns a deep copy of t's exported fields.
---@return http.Transport|any r1 "*http.Transport"
function Transport:Clone() end


---CloseIdleConnections
---func()
-- CloseIdleConnections closes any connections which were previously
-- connected from previous requests but are now sitting idle in
-- a "keep-alive" state. It does not interrupt any connections currently
-- in use.
function Transport:CloseIdleConnections() end


---RegisterProtocol
---func(string, http.RoundTripper)
-- RegisterProtocol registers a new protocol with scheme.
-- The [Transport] will pass requests using the given scheme to rt.
-- It is rt's responsibility to simulate HTTP request semantics.
-- 
-- RegisterProtocol can be used by other packages to provide
-- implementations of protocol schemes like "ftp" or "file".
-- 
-- If rt.RoundTrip returns [ErrSkipAltProtocol], the Transport will
-- handle the [Transport.RoundTrip] itself for that one request, as if the
-- protocol were not registered.
---@param scheme string|any "string"
---@param rt http.RoundTripper|any "http.RoundTripper"
function Transport:RegisterProtocol(scheme, rt) end


---RoundTrip
---func(*http.Request) (*http.Response, error)
-- RoundTrip implements the [RoundTripper] interface.
-- 
-- For higher-level HTTP client support (such as handling of cookies
-- and redirects), see [Get], [Post], and the [Client] type.
-- 
-- Like the RoundTripper interface, the error types returned
-- by RoundTrip are unspecified.
---@param req http.Request|any "*http.Request"
---@return http.Response|any r1 "*http.Response"
---@return string|nil|any r2 "error"
function Transport:RoundTrip(req) end


-- AllowQuerySemicolons returns a handler that serves requests by converting any
-- unescaped semicolons in the URL query to ampersands, and invoking the handler h.
-- 
-- This restores the pre-Go 1.17 behavior of splitting query parameters on both
-- semicolons and ampersands. (See golang.org/issue/25192). Note that this
-- behavior doesn't match that of many proxies, and the mismatch can lead to
-- security issues.
-- 
-- AllowQuerySemicolons should be invoked before [Request.ParseForm] is called.

---AllowQuerySemicolons
---func(http.Handler) http.Handler
-- AllowQuerySemicolons returns a handler that serves requests by converting any
-- unescaped semicolons in the URL query to ampersands, and invoking the handler h.
-- 
-- This restores the pre-Go 1.17 behavior of splitting query parameters on both
-- semicolons and ampersands. (See golang.org/issue/25192). Note that this
-- behavior doesn't match that of many proxies, and the mismatch can lead to
-- security issues.
-- 
-- AllowQuerySemicolons should be invoked before [Request.ParseForm] is called.
---@param h http.Handler|any "http.Handler"
---@return http.Handler|any r1 "http.Handler"
function http.AllowQuerySemicolons(h) end


-- CanonicalHeaderKey returns the canonical format of the
-- header key s. The canonicalization converts the first
-- letter and any letter following a hyphen to upper case;
-- the rest are converted to lowercase. For example, the
-- canonical key for "accept-encoding" is "Accept-Encoding".
-- If s contains a space or invalid header field bytes, it is
-- returned without modifications.

---CanonicalHeaderKey
---func(string) string
-- CanonicalHeaderKey returns the canonical format of the
-- header key s. The canonicalization converts the first
-- letter and any letter following a hyphen to upper case;
-- the rest are converted to lowercase. For example, the
-- canonical key for "accept-encoding" is "Accept-Encoding".
-- If s contains a space or invalid header field bytes, it is
-- returned without modifications.
---@param s string|any "string"
---@return string|any r1 "string"
function http.CanonicalHeaderKey(s) end


-- DetectContentType implements the algorithm described
-- at https:--mimesniff.spec.whatwg.org/ to determine the
-- Content-Type of the given data. It considers at most the
-- first 512 bytes of data. DetectContentType always returns
-- a valid MIME type: if it cannot determine a more specific one, it
-- returns "application/octet-stream".

---DetectContentType
---func([]byte) string
-- DetectContentType implements the algorithm described
-- at https:--mimesniff.spec.whatwg.org/ to determine the
-- Content-Type of the given data. It considers at most the
-- first 512 bytes of data. DetectContentType always returns
-- a valid MIME type: if it cannot determine a more specific one, it
-- returns "application/octet-stream".
---@param data string|any "[]byte"
---@return string|any r1 "string"
function http.DetectContentType(data) end


-- Error replies to the request with the specified error message and HTTP code.
-- It does not otherwise end the request; the caller should ensure no further
-- writes are done to w.
-- The error message should be plain text.
-- 
-- Error deletes the Content-Length header,
-- sets Content-Type to “text/plain; charset=utf-8”,
-- and sets X-Content-Type-Options to “nosniff”.
-- This configures the header properly for the error message,
-- in case the caller had set it up expecting a successful output.

---Error
---func(http.ResponseWriter, string, int)
-- Error replies to the request with the specified error message and HTTP code.
-- It does not otherwise end the request; the caller should ensure no further
-- writes are done to w.
-- The error message should be plain text.
-- 
-- Error deletes the Content-Length header,
-- sets Content-Type to “text/plain; charset=utf-8”,
-- and sets X-Content-Type-Options to “nosniff”.
-- This configures the header properly for the error message,
-- in case the caller had set it up expecting a successful output.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param error string|any "string"
---@param code number|any "int"
function http.Error(w, error, code) end


-- FS converts fsys to a [FileSystem] implementation,
-- for use with [FileServer] and [NewFileTransport].
-- The files provided by fsys must implement [io.Seeker].

---FS
---func(fs.FS) http.FileSystem
-- FS converts fsys to a [FileSystem] implementation,
-- for use with [FileServer] and [NewFileTransport].
-- The files provided by fsys must implement [io.Seeker].
---@param fsys fs.FS|any "fs.FS"
---@return http.FileSystem|any r1 "http.FileSystem"
function http.FS(fsys) end


-- FileServer returns a handler that serves HTTP requests
-- with the contents of the file system rooted at root.
-- 
-- As a special case, the returned file server redirects any request
-- ending in "/index.html" to the same path, without the final
-- "index.html".
-- 
-- To use the operating system's file system implementation,
-- use [http.Dir]:
-- 
-- 	http.Handle("/", http.FileServer(http.Dir("/tmp")))
-- 
-- To use an [fs.FS] implementation, use [http.FileServerFS] instead.

---FileServer
---func(http.FileSystem) http.Handler
-- FileServer returns a handler that serves HTTP requests
-- with the contents of the file system rooted at root.
-- 
-- As a special case, the returned file server redirects any request
-- ending in "/index.html" to the same path, without the final
-- "index.html".
-- 
-- To use the operating system's file system implementation,
-- use [http.Dir]:
-- 
-- 	http.Handle("/", http.FileServer(http.Dir("/tmp")))
-- 
-- To use an [fs.FS] implementation, use [http.FileServerFS] instead.
---@param root http.FileSystem|any "http.FileSystem"
---@return http.Handler|any r1 "http.Handler"
function http.FileServer(root) end


-- FileServerFS returns a handler that serves HTTP requests
-- with the contents of the file system fsys.
-- The files provided by fsys must implement [io.Seeker].
-- 
-- As a special case, the returned file server redirects any request
-- ending in "/index.html" to the same path, without the final
-- "index.html".
-- 
-- 	http.Handle("/", http.FileServerFS(fsys))

---FileServerFS
---func(fs.FS) http.Handler
-- FileServerFS returns a handler that serves HTTP requests
-- with the contents of the file system fsys.
-- The files provided by fsys must implement [io.Seeker].
-- 
-- As a special case, the returned file server redirects any request
-- ending in "/index.html" to the same path, without the final
-- "index.html".
-- 
-- 	http.Handle("/", http.FileServerFS(fsys))
---@param root fs.FS|any "fs.FS"
---@return http.Handler|any r1 "http.Handler"
function http.FileServerFS(root) end


-- Get issues a GET to the specified URL. If the response is one of
-- the following redirect codes, Get follows the redirect, up to a
-- maximum of 10 redirects:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- An error is returned if there were too many redirects or if there
-- was an HTTP protocol error. A non-2xx response doesn't cause an
-- error. Any returned error will be of type [*url.Error]. The url.Error
-- value's Timeout method will report true if the request timed out.
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- Get is a wrapper around DefaultClient.Get.
-- 
-- To make a request with custom headers, use [NewRequest] and
-- DefaultClient.Do.
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and DefaultClient.Do.

---Get
---func(string) (*http.Response, error)
-- Get issues a GET to the specified URL. If the response is one of
-- the following redirect codes, Get follows the redirect, up to a
-- maximum of 10 redirects:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- An error is returned if there were too many redirects or if there
-- was an HTTP protocol error. A non-2xx response doesn't cause an
-- error. Any returned error will be of type [*url.Error]. The url.Error
-- value's Timeout method will report true if the request timed out.
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- Get is a wrapper around DefaultClient.Get.
-- 
-- To make a request with custom headers, use [NewRequest] and
-- DefaultClient.Do.
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and DefaultClient.Do.
---@param url string|any "string"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function http.Get(url) end


-- Handle registers the handler for the given pattern in [DefaultServeMux].
-- The documentation for [ServeMux] explains how patterns are matched.

---Handle
---func(string, http.Handler)
-- Handle registers the handler for the given pattern in [DefaultServeMux].
-- The documentation for [ServeMux] explains how patterns are matched.
---@param pattern string|any "string"
---@param handler http.Handler|any "http.Handler"
function http.Handle(pattern, handler) end


-- HandleFunc registers the handler function for the given pattern in [DefaultServeMux].
-- The documentation for [ServeMux] explains how patterns are matched.

---HandleFunc
---func(string, func(http.ResponseWriter, *http.Request))
-- HandleFunc registers the handler function for the given pattern in [DefaultServeMux].
-- The documentation for [ServeMux] explains how patterns are matched.
---@param pattern string|any "string"
---@param handler function|any "func(http.ResponseWriter, *http.Request)"
function http.HandleFunc(pattern, handler) end


-- Head issues a HEAD to the specified URL. If the response is one of
-- the following redirect codes, Head follows the redirect, up to a
-- maximum of 10 redirects:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- Head is a wrapper around DefaultClient.Head.
-- 
-- To make a request with a specified [context.Context], use [NewRequestWithContext]
-- and DefaultClient.Do.

---Head
---func(string) (*http.Response, error)
-- Head issues a HEAD to the specified URL. If the response is one of
-- the following redirect codes, Head follows the redirect, up to a
-- maximum of 10 redirects:
-- 
-- 	301 (Moved Permanently)
-- 	302 (Found)
-- 	303 (See Other)
-- 	307 (Temporary Redirect)
-- 	308 (Permanent Redirect)
-- 
-- Head is a wrapper around DefaultClient.Head.
-- 
-- To make a request with a specified [context.Context], use [NewRequestWithContext]
-- and DefaultClient.Do.
---@param url string|any "string"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function http.Head(url) end


-- ListenAndServe listens on the TCP network address addr and then calls
-- [Serve] with handler to handle requests on incoming connections.
-- Accepted connections are configured to enable TCP keep-alives.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- ListenAndServe always returns a non-nil error.

---ListenAndServe
---func(string, http.Handler) error
-- ListenAndServe listens on the TCP network address addr and then calls
-- [Serve] with handler to handle requests on incoming connections.
-- Accepted connections are configured to enable TCP keep-alives.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- ListenAndServe always returns a non-nil error.
---@param addr string|any "string"
---@param handler http.Handler|any "http.Handler"
---@return string|nil|any r1 "error"
function http.ListenAndServe(addr, handler) end


-- ListenAndServeTLS acts identically to [ListenAndServe], except that it
-- expects HTTPS connections. Additionally, files containing a certificate and
-- matching private key for the server must be provided. If the certificate
-- is signed by a certificate authority, the certFile should be the concatenation
-- of the server's certificate, any intermediates, and the CA's certificate.

---ListenAndServeTLS
---func(string, string, string, http.Handler) error
-- ListenAndServeTLS acts identically to [ListenAndServe], except that it
-- expects HTTPS connections. Additionally, files containing a certificate and
-- matching private key for the server must be provided. If the certificate
-- is signed by a certificate authority, the certFile should be the concatenation
-- of the server's certificate, any intermediates, and the CA's certificate.
---@param addr string|any "string"
---@param certFile string|any "string"
---@param keyFile string|any "string"
---@param handler http.Handler|any "http.Handler"
---@return string|nil|any r1 "error"
function http.ListenAndServeTLS(addr, certFile, keyFile, handler) end


-- MaxBytesHandler returns a [Handler] that runs h with its [ResponseWriter] and [Request.Body] wrapped by a MaxBytesReader.

---MaxBytesHandler
---func(http.Handler, int64) http.Handler
-- MaxBytesHandler returns a [Handler] that runs h with its [ResponseWriter] and [Request.Body] wrapped by a MaxBytesReader.
---@param h http.Handler|any "http.Handler"
---@param n number|any "int64"
---@return http.Handler|any r1 "http.Handler"
function http.MaxBytesHandler(h, n) end


-- MaxBytesReader is similar to [io.LimitReader] but is intended for
-- limiting the size of incoming request bodies. In contrast to
-- io.LimitReader, MaxBytesReader's result is a ReadCloser, returns a
-- non-nil error of type [*MaxBytesError] for a Read beyond the limit,
-- and closes the underlying reader when its Close method is called.
-- 
-- MaxBytesReader prevents clients from accidentally or maliciously
-- sending a large request and wasting server resources. If possible,
-- it tells the [ResponseWriter] to close the connection after the limit
-- has been reached.

---MaxBytesReader
---func(http.ResponseWriter, io.ReadCloser, int64) io.ReadCloser
-- MaxBytesReader is similar to [io.LimitReader] but is intended for
-- limiting the size of incoming request bodies. In contrast to
-- io.LimitReader, MaxBytesReader's result is a ReadCloser, returns a
-- non-nil error of type [*MaxBytesError] for a Read beyond the limit,
-- and closes the underlying reader when its Close method is called.
-- 
-- MaxBytesReader prevents clients from accidentally or maliciously
-- sending a large request and wasting server resources. If possible,
-- it tells the [ResponseWriter] to close the connection after the limit
-- has been reached.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r io.ReadCloser|any "io.ReadCloser"
---@param n number|any "int64"
---@return io.ReadCloser|any r1 "io.ReadCloser"
function http.MaxBytesReader(w, r, n) end


-- NewFileTransport returns a new [RoundTripper], serving the provided
-- [FileSystem]. The returned RoundTripper ignores the URL host in its
-- incoming requests, as well as most other properties of the
-- request.
-- 
-- The typical use case for NewFileTransport is to register the "file"
-- protocol with a [Transport], as in:
-- 
-- 	t := &http.Transport{}
-- 	t.RegisterProtocol("file", http.NewFileTransport(http.Dir("/")))
-- 	c := &http.Client{Transport: t}
-- 	res, err := c.Get("file:--/etc/passwd")
-- 	...

---NewFileTransport
---func(http.FileSystem) http.RoundTripper
-- NewFileTransport returns a new [RoundTripper], serving the provided
-- [FileSystem]. The returned RoundTripper ignores the URL host in its
-- incoming requests, as well as most other properties of the
-- request.
-- 
-- The typical use case for NewFileTransport is to register the "file"
-- protocol with a [Transport], as in:
-- 
-- 	t := &http.Transport{}
-- 	t.RegisterProtocol("file", http.NewFileTransport(http.Dir("/")))
-- 	c := &http.Client{Transport: t}
-- 	res, err := c.Get("file:--/etc/passwd")
-- 	...
---@param fs http.FileSystem|any "http.FileSystem"
---@return http.RoundTripper|any r1 "http.RoundTripper"
function http.NewFileTransport(fs) end


-- NewFileTransportFS returns a new [RoundTripper], serving the provided
-- file system fsys. The returned RoundTripper ignores the URL host in its
-- incoming requests, as well as most other properties of the
-- request. The files provided by fsys must implement [io.Seeker].
-- 
-- The typical use case for NewFileTransportFS is to register the "file"
-- protocol with a [Transport], as in:
-- 
-- 	fsys := os.DirFS("/")
-- 	t := &http.Transport{}
-- 	t.RegisterProtocol("file", http.NewFileTransportFS(fsys))
-- 	c := &http.Client{Transport: t}
-- 	res, err := c.Get("file:--/etc/passwd")
-- 	...

---NewFileTransportFS
---func(fs.FS) http.RoundTripper
-- NewFileTransportFS returns a new [RoundTripper], serving the provided
-- file system fsys. The returned RoundTripper ignores the URL host in its
-- incoming requests, as well as most other properties of the
-- request. The files provided by fsys must implement [io.Seeker].
-- 
-- The typical use case for NewFileTransportFS is to register the "file"
-- protocol with a [Transport], as in:
-- 
-- 	fsys := os.DirFS("/")
-- 	t := &http.Transport{}
-- 	t.RegisterProtocol("file", http.NewFileTransportFS(fsys))
-- 	c := &http.Client{Transport: t}
-- 	res, err := c.Get("file:--/etc/passwd")
-- 	...
---@param fsys fs.FS|any "fs.FS"
---@return http.RoundTripper|any r1 "http.RoundTripper"
function http.NewFileTransportFS(fsys) end


-- NewRequest wraps [NewRequestWithContext] using [context.Background].

---NewRequest
---func(string, string, io.Reader) (*http.Request, error)
-- NewRequest wraps [NewRequestWithContext] using [context.Background].
---@param method string|any "string"
---@param url string|any "string"
---@param body io.Reader|any "io.Reader"
---@return http.Request|any r1 "*http.Request"
---@return string|nil|any r2 "error"
function http.NewRequest(method, url, body) end


-- NewRequestWithContext returns a new [Request] given a method, URL, and
-- optional body.
-- 
-- If the provided body is also an [io.Closer], the returned
-- [Request.Body] is set to body and will be closed (possibly
-- asynchronously) by the Client methods Do, Post, and PostForm,
-- and [Transport.RoundTrip].
-- 
-- NewRequestWithContext returns a Request suitable for use with
-- [Client.Do] or [Transport.RoundTrip]. To create a request for use with
-- testing a Server Handler, either use the [net/http/httptest.NewRequest] function,
-- use [ReadRequest], or manually update the Request fields.
-- For an outgoing client request, the context
-- controls the entire lifetime of a request and its response:
-- obtaining a connection, sending the request, and reading the
-- response headers and body. See the Request type's documentation for
-- the difference between inbound and outbound request fields.
-- 
-- If body is of type [*bytes.Buffer], [*bytes.Reader], or
-- [*strings.Reader], the returned request's ContentLength is set to its
-- exact value (instead of -1), GetBody is populated (so 307 and 308
-- redirects can replay the body), and Body is set to [NoBody] if the
-- ContentLength is 0.

---NewRequestWithContext
---func(context.Context, string, string, io.Reader) (*http.Request, error)
-- NewRequestWithContext returns a new [Request] given a method, URL, and
-- optional body.
-- 
-- If the provided body is also an [io.Closer], the returned
-- [Request.Body] is set to body and will be closed (possibly
-- asynchronously) by the Client methods Do, Post, and PostForm,
-- and [Transport.RoundTrip].
-- 
-- NewRequestWithContext returns a Request suitable for use with
-- [Client.Do] or [Transport.RoundTrip]. To create a request for use with
-- testing a Server Handler, either use the [net/http/httptest.NewRequest] function,
-- use [ReadRequest], or manually update the Request fields.
-- For an outgoing client request, the context
-- controls the entire lifetime of a request and its response:
-- obtaining a connection, sending the request, and reading the
-- response headers and body. See the Request type's documentation for
-- the difference between inbound and outbound request fields.
-- 
-- If body is of type [*bytes.Buffer], [*bytes.Reader], or
-- [*strings.Reader], the returned request's ContentLength is set to its
-- exact value (instead of -1), GetBody is populated (so 307 and 308
-- redirects can replay the body), and Body is set to [NoBody] if the
-- ContentLength is 0.
---@param ctx context.Context|any "context.Context"
---@param method string|any "string"
---@param url string|any "string"
---@param body io.Reader|any "io.Reader"
---@return http.Request|any r1 "*http.Request"
---@return string|nil|any r2 "error"
function http.NewRequestWithContext(ctx, method, url, body) end


-- NewResponseController creates a [ResponseController] for a request.
-- 
-- The ResponseWriter should be the original value passed to the [Handler.ServeHTTP] method,
-- or have an Unwrap method returning the original ResponseWriter.
-- 
-- If the ResponseWriter implements any of the following methods, the ResponseController
-- will call them as appropriate:
-- 
-- 	Flush()
-- 	FlushError() error -- alternative Flush returning an error
-- 	Hijack() (net.Conn, *bufio.ReadWriter, error)
-- 	SetReadDeadline(deadline time.Time) error
-- 	SetWriteDeadline(deadline time.Time) error
-- 	EnableFullDuplex() error
-- 
-- If the ResponseWriter does not support a method, ResponseController returns
-- an error matching [ErrNotSupported].

---NewResponseController
---func(http.ResponseWriter) *http.ResponseController
-- NewResponseController creates a [ResponseController] for a request.
-- 
-- The ResponseWriter should be the original value passed to the [Handler.ServeHTTP] method,
-- or have an Unwrap method returning the original ResponseWriter.
-- 
-- If the ResponseWriter implements any of the following methods, the ResponseController
-- will call them as appropriate:
-- 
-- 	Flush()
-- 	FlushError() error -- alternative Flush returning an error
-- 	Hijack() (net.Conn, *bufio.ReadWriter, error)
-- 	SetReadDeadline(deadline time.Time) error
-- 	SetWriteDeadline(deadline time.Time) error
-- 	EnableFullDuplex() error
-- 
-- If the ResponseWriter does not support a method, ResponseController returns
-- an error matching [ErrNotSupported].
---@param rw http.ResponseWriter|any "http.ResponseWriter"
---@return http.ResponseController|any r1 "*http.ResponseController"
function http.NewResponseController(rw) end


-- NewServeMux allocates and returns a new [ServeMux].

---NewServeMux
---func() *http.ServeMux
-- NewServeMux allocates and returns a new [ServeMux].
---@return http.ServeMux|any r1 "*http.ServeMux"
function http.NewServeMux() end


-- NotFound replies to the request with an HTTP 404 not found error.

---NotFound
---func(http.ResponseWriter, *http.Request)
-- NotFound replies to the request with an HTTP 404 not found error.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r http.Request|any "*http.Request"
function http.NotFound(w, r) end


-- NotFoundHandler returns a simple request handler
-- that replies to each request with a “404 page not found” reply.

---NotFoundHandler
---func() http.Handler
-- NotFoundHandler returns a simple request handler
-- that replies to each request with a “404 page not found” reply.
---@return http.Handler|any r1 "http.Handler"
function http.NotFoundHandler() end


-- ParseCookie parses a Cookie header value and returns all the cookies
-- which were set in it. Since the same cookie name can appear multiple times
-- the returned Values can contain more than one value for a given key.

---ParseCookie
---func(string) ([]*http.Cookie, error)
-- ParseCookie parses a Cookie header value and returns all the cookies
-- which were set in it. Since the same cookie name can appear multiple times
-- the returned Values can contain more than one value for a given key.
---@param line string|any "string"
---@return http.Cookie[]|any r1 "[]*http.Cookie"
---@return string|nil|any r2 "error"
function http.ParseCookie(line) end


-- ParseHTTPVersion parses an HTTP version string according to RFC 7230, section 2.6.
-- "HTTP/1.0" returns (1, 0, true). Note that strings without
-- a minor version, such as "HTTP/2", are not valid.

---ParseHTTPVersion
---func(string) (int, int, bool)
-- ParseHTTPVersion parses an HTTP version string according to RFC 7230, section 2.6.
-- "HTTP/1.0" returns (1, 0, true). Note that strings without
-- a minor version, such as "HTTP/2", are not valid.
---@param vers string|any "string"
---@return number|any major "int"
---@return number|any minor "int"
---@return boolean|any ok "bool"
function http.ParseHTTPVersion(vers) end


-- ParseSetCookie parses a Set-Cookie header value and returns a cookie.
-- It returns an error on syntax error.

---ParseSetCookie
---func(string) (*http.Cookie, error)
-- ParseSetCookie parses a Set-Cookie header value and returns a cookie.
-- It returns an error on syntax error.
---@param line string|any "string"
---@return http.Cookie|any r1 "*http.Cookie"
---@return string|nil|any r2 "error"
function http.ParseSetCookie(line) end


-- ParseTime parses a time header (such as the Date: header),
-- trying each of the three formats allowed by HTTP/1.1:
-- [TimeFormat], [time.RFC850], and [time.ANSIC].

---ParseTime
---func(string) (time.Time, error)
-- ParseTime parses a time header (such as the Date: header),
-- trying each of the three formats allowed by HTTP/1.1:
-- [TimeFormat], [time.RFC850], and [time.ANSIC].
---@param text string|any "string"
---@return time.Time|any t "time.Time"
---@return string|nil|any err "error"
function http.ParseTime(text) end


-- Post issues a POST to the specified URL.
-- 
-- Caller should close resp.Body when done reading from it.
-- 
-- If the provided body is an [io.Closer], it is closed after the
-- request.
-- 
-- Post is a wrapper around DefaultClient.Post.
-- 
-- To set custom headers, use [NewRequest] and DefaultClient.Do.
-- 
-- See the [Client.Do] method documentation for details on how redirects
-- are handled.
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and DefaultClient.Do.

---Post
---func(string, string, io.Reader) (*http.Response, error)
-- Post issues a POST to the specified URL.
-- 
-- Caller should close resp.Body when done reading from it.
-- 
-- If the provided body is an [io.Closer], it is closed after the
-- request.
-- 
-- Post is a wrapper around DefaultClient.Post.
-- 
-- To set custom headers, use [NewRequest] and DefaultClient.Do.
-- 
-- See the [Client.Do] method documentation for details on how redirects
-- are handled.
-- 
-- To make a request with a specified context.Context, use [NewRequestWithContext]
-- and DefaultClient.Do.
---@param url string|any "string"
---@param contentType string|any "string"
---@param body io.Reader|any "io.Reader"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function http.Post(url, contentType, body) end


-- PostForm issues a POST to the specified URL, with data's keys and
-- values URL-encoded as the request body.
-- 
-- The Content-Type header is set to application/x-www-form-urlencoded.
-- To set other headers, use [NewRequest] and DefaultClient.Do.
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- PostForm is a wrapper around DefaultClient.PostForm.
-- 
-- See the [Client.Do] method documentation for details on how redirects
-- are handled.
-- 
-- To make a request with a specified [context.Context], use [NewRequestWithContext]
-- and DefaultClient.Do.

---PostForm
---func(string, url.Values) (*http.Response, error)
-- PostForm issues a POST to the specified URL, with data's keys and
-- values URL-encoded as the request body.
-- 
-- The Content-Type header is set to application/x-www-form-urlencoded.
-- To set other headers, use [NewRequest] and DefaultClient.Do.
-- 
-- When err is nil, resp always contains a non-nil resp.Body.
-- Caller should close resp.Body when done reading from it.
-- 
-- PostForm is a wrapper around DefaultClient.PostForm.
-- 
-- See the [Client.Do] method documentation for details on how redirects
-- are handled.
-- 
-- To make a request with a specified [context.Context], use [NewRequestWithContext]
-- and DefaultClient.Do.
---@param url string|any "string"
---@param data url.Values|any "url.Values"
---@return http.Response|any resp "*http.Response"
---@return string|nil|any err "error"
function http.PostForm(url, data) end


-- ProxyFromEnvironment returns the URL of the proxy to use for a
-- given request, as indicated by the environment variables
-- HTTP_PROXY, HTTPS_PROXY and NO_PROXY (or the lowercase versions
-- thereof). Requests use the proxy from the environment variable
-- matching their scheme, unless excluded by NO_PROXY.
-- 
-- The environment values may be either a complete URL or a
-- "host[:port]", in which case the "http" scheme is assumed.
-- An error is returned if the value is a different form.
-- 
-- A nil URL and nil error are returned if no proxy is defined in the
-- environment, or a proxy should not be used for the given request,
-- as defined by NO_PROXY.
-- 
-- As a special case, if req.URL.Host is "localhost" (with or without
-- a port number), then a nil URL and nil error will be returned.

---ProxyFromEnvironment
---func(*http.Request) (*url.URL, error)
-- ProxyFromEnvironment returns the URL of the proxy to use for a
-- given request, as indicated by the environment variables
-- HTTP_PROXY, HTTPS_PROXY and NO_PROXY (or the lowercase versions
-- thereof). Requests use the proxy from the environment variable
-- matching their scheme, unless excluded by NO_PROXY.
-- 
-- The environment values may be either a complete URL or a
-- "host[:port]", in which case the "http" scheme is assumed.
-- An error is returned if the value is a different form.
-- 
-- A nil URL and nil error are returned if no proxy is defined in the
-- environment, or a proxy should not be used for the given request,
-- as defined by NO_PROXY.
-- 
-- As a special case, if req.URL.Host is "localhost" (with or without
-- a port number), then a nil URL and nil error will be returned.
---@param req http.Request|any "*http.Request"
---@return url.URL|any r1 "*url.URL"
---@return string|nil|any r2 "error"
function http.ProxyFromEnvironment(req) end


-- ProxyURL returns a proxy function (for use in a [Transport])
-- that always returns the same URL.

---ProxyURL
---func(*url.URL) func(*http.Request) (*url.URL, error)
-- ProxyURL returns a proxy function (for use in a [Transport])
-- that always returns the same URL.
---@param fixedURL url.URL|any "*url.URL"
---@return function|any r1 "func(*http.Request) (*url.URL, error)"
function http.ProxyURL(fixedURL) end


-- ReadRequest reads and parses an incoming request from b.
-- 
-- ReadRequest is a low-level function and should only be used for
-- specialized applications; most code should use the [Server] to read
-- requests and handle them via the [Handler] interface. ReadRequest
-- only supports HTTP/1.x requests. For HTTP/2, use golang.org/x/net/http2.

---ReadRequest
---func(*bufio.Reader) (*http.Request, error)
-- ReadRequest reads and parses an incoming request from b.
-- 
-- ReadRequest is a low-level function and should only be used for
-- specialized applications; most code should use the [Server] to read
-- requests and handle them via the [Handler] interface. ReadRequest
-- only supports HTTP/1.x requests. For HTTP/2, use golang.org/x/net/http2.
---@param b bufio.Reader|any "*bufio.Reader"
---@return http.Request|any r1 "*http.Request"
---@return string|nil|any r2 "error"
function http.ReadRequest(b) end


-- ReadResponse reads and returns an HTTP response from r.
-- The req parameter optionally specifies the [Request] that corresponds
-- to this [Response]. If nil, a GET request is assumed.
-- Clients must call resp.Body.Close when finished reading resp.Body.
-- After that call, clients can inspect resp.Trailer to find key/value
-- pairs included in the response trailer.

---ReadResponse
---func(*bufio.Reader, *http.Request) (*http.Response, error)
-- ReadResponse reads and returns an HTTP response from r.
-- The req parameter optionally specifies the [Request] that corresponds
-- to this [Response]. If nil, a GET request is assumed.
-- Clients must call resp.Body.Close when finished reading resp.Body.
-- After that call, clients can inspect resp.Trailer to find key/value
-- pairs included in the response trailer.
---@param r bufio.Reader|any "*bufio.Reader"
---@param req http.Request|any "*http.Request"
---@return http.Response|any r1 "*http.Response"
---@return string|nil|any r2 "error"
function http.ReadResponse(r, req) end


-- Redirect replies to the request with a redirect to url,
-- which may be a path relative to the request path.
-- 
-- The provided code should be in the 3xx range and is usually
-- [StatusMovedPermanently], [StatusFound] or [StatusSeeOther].
-- 
-- If the Content-Type header has not been set, [Redirect] sets it
-- to "text/html; charset=utf-8" and writes a small HTML body.
-- Setting the Content-Type header to any value, including nil,
-- disables that behavior.

---Redirect
---func(http.ResponseWriter, *http.Request, string, int)
-- Redirect replies to the request with a redirect to url,
-- which may be a path relative to the request path.
-- 
-- The provided code should be in the 3xx range and is usually
-- [StatusMovedPermanently], [StatusFound] or [StatusSeeOther].
-- 
-- If the Content-Type header has not been set, [Redirect] sets it
-- to "text/html; charset=utf-8" and writes a small HTML body.
-- Setting the Content-Type header to any value, including nil,
-- disables that behavior.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r http.Request|any "*http.Request"
---@param url string|any "string"
---@param code number|any "int"
function http.Redirect(w, r, url, code) end


-- RedirectHandler returns a request handler that redirects
-- each request it receives to the given url using the given
-- status code.
-- 
-- The provided code should be in the 3xx range and is usually
-- [StatusMovedPermanently], [StatusFound] or [StatusSeeOther].

---RedirectHandler
---func(string, int) http.Handler
-- RedirectHandler returns a request handler that redirects
-- each request it receives to the given url using the given
-- status code.
-- 
-- The provided code should be in the 3xx range and is usually
-- [StatusMovedPermanently], [StatusFound] or [StatusSeeOther].
---@param url string|any "string"
---@param code number|any "int"
---@return http.Handler|any r1 "http.Handler"
function http.RedirectHandler(url, code) end


-- Serve accepts incoming HTTP connections on the listener l,
-- creating a new service goroutine for each. The service goroutines
-- read requests and then call handler to reply to them.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- HTTP/2 support is only enabled if the Listener returns [*tls.Conn]
-- connections and they were configured with "h2" in the TLS
-- Config.NextProtos.
-- 
-- Serve always returns a non-nil error.

---Serve
---func(net.Listener, http.Handler) error
-- Serve accepts incoming HTTP connections on the listener l,
-- creating a new service goroutine for each. The service goroutines
-- read requests and then call handler to reply to them.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- HTTP/2 support is only enabled if the Listener returns [*tls.Conn]
-- connections and they were configured with "h2" in the TLS
-- Config.NextProtos.
-- 
-- Serve always returns a non-nil error.
---@param l net.Listener|any "net.Listener"
---@param handler http.Handler|any "http.Handler"
---@return string|nil|any r1 "error"
function http.Serve(l, handler) end


-- ServeContent replies to the request using the content in the
-- provided ReadSeeker. The main benefit of ServeContent over [io.Copy]
-- is that it handles Range requests properly, sets the MIME type, and
-- handles If-Match, If-Unmodified-Since, If-None-Match, If-Modified-Since,
-- and If-Range requests.
-- 
-- If the response's Content-Type header is not set, ServeContent
-- first tries to deduce the type from name's file extension and,
-- if that fails, falls back to reading the first block of the content
-- and passing it to [DetectContentType].
-- The name is otherwise unused; in particular it can be empty and is
-- never sent in the response.
-- 
-- If modtime is not the zero time or Unix epoch, ServeContent
-- includes it in a Last-Modified header in the response. If the
-- request includes an If-Modified-Since header, ServeContent uses
-- modtime to decide whether the content needs to be sent at all.
-- 
-- The content's Seek method must work: ServeContent uses
-- a seek to the end of the content to determine its size.
-- Note that [*os.File] implements the [io.ReadSeeker] interface.
-- 
-- If the caller has set w's ETag header formatted per RFC 7232, section 2.3,
-- ServeContent uses it to handle requests using If-Match, If-None-Match, or If-Range.
-- 
-- If an error occurs when serving the request (for example, when
-- handling an invalid range request), ServeContent responds with an
-- error message. By default, ServeContent strips the Cache-Control,
-- Content-Encoding, ETag, and Last-Modified headers from error responses.
-- The GODEBUG setting httpservecontentkeepheaders=1 causes ServeContent
-- to preserve these headers.

---ServeContent
---func(http.ResponseWriter, *http.Request, string, time.Time, io.ReadSeeker)
-- ServeContent replies to the request using the content in the
-- provided ReadSeeker. The main benefit of ServeContent over [io.Copy]
-- is that it handles Range requests properly, sets the MIME type, and
-- handles If-Match, If-Unmodified-Since, If-None-Match, If-Modified-Since,
-- and If-Range requests.
-- 
-- If the response's Content-Type header is not set, ServeContent
-- first tries to deduce the type from name's file extension and,
-- if that fails, falls back to reading the first block of the content
-- and passing it to [DetectContentType].
-- The name is otherwise unused; in particular it can be empty and is
-- never sent in the response.
-- 
-- If modtime is not the zero time or Unix epoch, ServeContent
-- includes it in a Last-Modified header in the response. If the
-- request includes an If-Modified-Since header, ServeContent uses
-- modtime to decide whether the content needs to be sent at all.
-- 
-- The content's Seek method must work: ServeContent uses
-- a seek to the end of the content to determine its size.
-- Note that [*os.File] implements the [io.ReadSeeker] interface.
-- 
-- If the caller has set w's ETag header formatted per RFC 7232, section 2.3,
-- ServeContent uses it to handle requests using If-Match, If-None-Match, or If-Range.
-- 
-- If an error occurs when serving the request (for example, when
-- handling an invalid range request), ServeContent responds with an
-- error message. By default, ServeContent strips the Cache-Control,
-- Content-Encoding, ETag, and Last-Modified headers from error responses.
-- The GODEBUG setting httpservecontentkeepheaders=1 causes ServeContent
-- to preserve these headers.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param req http.Request|any "*http.Request"
---@param name string|any "string"
---@param modtime time.Time|any "time.Time"
---@param content io.ReadSeeker|any "io.ReadSeeker"
function http.ServeContent(w, req, name, modtime, content) end


-- ServeFile replies to the request with the contents of the named
-- file or directory.
-- 
-- If the provided file or directory name is a relative path, it is
-- interpreted relative to the current directory and may ascend to
-- parent directories. If the provided name is constructed from user
-- input, it should be sanitized before calling [ServeFile].
-- 
-- As a precaution, ServeFile will reject requests where r.URL.Path
-- contains a ".." path element; this protects against callers who
-- might unsafely use [filepath.Join] on r.URL.Path without sanitizing
-- it and then use that filepath.Join result as the name argument.
-- 
-- As another special case, ServeFile redirects any request where r.URL.Path
-- ends in "/index.html" to the same path, without the final
-- "index.html". To avoid such redirects either modify the path or
-- use [ServeContent].
-- 
-- Outside of those two special cases, ServeFile does not use
-- r.URL.Path for selecting the file or directory to serve; only the
-- file or directory provided in the name argument is used.

---ServeFile
---func(http.ResponseWriter, *http.Request, string)
-- ServeFile replies to the request with the contents of the named
-- file or directory.
-- 
-- If the provided file or directory name is a relative path, it is
-- interpreted relative to the current directory and may ascend to
-- parent directories. If the provided name is constructed from user
-- input, it should be sanitized before calling [ServeFile].
-- 
-- As a precaution, ServeFile will reject requests where r.URL.Path
-- contains a ".." path element; this protects against callers who
-- might unsafely use [filepath.Join] on r.URL.Path without sanitizing
-- it and then use that filepath.Join result as the name argument.
-- 
-- As another special case, ServeFile redirects any request where r.URL.Path
-- ends in "/index.html" to the same path, without the final
-- "index.html". To avoid such redirects either modify the path or
-- use [ServeContent].
-- 
-- Outside of those two special cases, ServeFile does not use
-- r.URL.Path for selecting the file or directory to serve; only the
-- file or directory provided in the name argument is used.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r http.Request|any "*http.Request"
---@param name string|any "string"
function http.ServeFile(w, r, name) end


-- ServeFileFS replies to the request with the contents
-- of the named file or directory from the file system fsys.
-- The files provided by fsys must implement [io.Seeker].
-- 
-- If the provided name is constructed from user input, it should be
-- sanitized before calling [ServeFileFS].
-- 
-- As a precaution, ServeFileFS will reject requests where r.URL.Path
-- contains a ".." path element; this protects against callers who
-- might unsafely use [filepath.Join] on r.URL.Path without sanitizing
-- it and then use that filepath.Join result as the name argument.
-- 
-- As another special case, ServeFileFS redirects any request where r.URL.Path
-- ends in "/index.html" to the same path, without the final
-- "index.html". To avoid such redirects either modify the path or
-- use [ServeContent].
-- 
-- Outside of those two special cases, ServeFileFS does not use
-- r.URL.Path for selecting the file or directory to serve; only the
-- file or directory provided in the name argument is used.

---ServeFileFS
---func(http.ResponseWriter, *http.Request, fs.FS, string)
-- ServeFileFS replies to the request with the contents
-- of the named file or directory from the file system fsys.
-- The files provided by fsys must implement [io.Seeker].
-- 
-- If the provided name is constructed from user input, it should be
-- sanitized before calling [ServeFileFS].
-- 
-- As a precaution, ServeFileFS will reject requests where r.URL.Path
-- contains a ".." path element; this protects against callers who
-- might unsafely use [filepath.Join] on r.URL.Path without sanitizing
-- it and then use that filepath.Join result as the name argument.
-- 
-- As another special case, ServeFileFS redirects any request where r.URL.Path
-- ends in "/index.html" to the same path, without the final
-- "index.html". To avoid such redirects either modify the path or
-- use [ServeContent].
-- 
-- Outside of those two special cases, ServeFileFS does not use
-- r.URL.Path for selecting the file or directory to serve; only the
-- file or directory provided in the name argument is used.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param r http.Request|any "*http.Request"
---@param fsys fs.FS|any "fs.FS"
---@param name string|any "string"
function http.ServeFileFS(w, r, fsys, name) end


-- ServeTLS accepts incoming HTTPS connections on the listener l,
-- creating a new service goroutine for each. The service goroutines
-- read requests and then call handler to reply to them.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- Additionally, files containing a certificate and matching private key
-- for the server must be provided. If the certificate is signed by a
-- certificate authority, the certFile should be the concatenation
-- of the server's certificate, any intermediates, and the CA's certificate.
-- 
-- ServeTLS always returns a non-nil error.

---ServeTLS
---func(net.Listener, http.Handler, string, string) error
-- ServeTLS accepts incoming HTTPS connections on the listener l,
-- creating a new service goroutine for each. The service goroutines
-- read requests and then call handler to reply to them.
-- 
-- The handler is typically nil, in which case [DefaultServeMux] is used.
-- 
-- Additionally, files containing a certificate and matching private key
-- for the server must be provided. If the certificate is signed by a
-- certificate authority, the certFile should be the concatenation
-- of the server's certificate, any intermediates, and the CA's certificate.
-- 
-- ServeTLS always returns a non-nil error.
---@param l net.Listener|any "net.Listener"
---@param handler http.Handler|any "http.Handler"
---@param certFile string|any "string"
---@param keyFile string|any "string"
---@return string|nil|any r1 "error"
function http.ServeTLS(l, handler, certFile, keyFile) end


-- SetCookie adds a Set-Cookie header to the provided [ResponseWriter]'s headers.
-- The provided cookie must have a valid Name. Invalid cookies may be
-- silently dropped.

---SetCookie
---func(http.ResponseWriter, *http.Cookie)
-- SetCookie adds a Set-Cookie header to the provided [ResponseWriter]'s headers.
-- The provided cookie must have a valid Name. Invalid cookies may be
-- silently dropped.
---@param w http.ResponseWriter|any "http.ResponseWriter"
---@param cookie http.Cookie|any "*http.Cookie"
function http.SetCookie(w, cookie) end


-- StatusText returns a text for the HTTP status code. It returns the empty
-- string if the code is unknown.

---StatusText
---func(int) string
-- StatusText returns a text for the HTTP status code. It returns the empty
-- string if the code is unknown.
---@param code number|any "int"
---@return string|any r1 "string"
function http.StatusText(code) end


-- StripPrefix returns a handler that serves HTTP requests by removing the
-- given prefix from the request URL's Path (and RawPath if set) and invoking
-- the handler h. StripPrefix handles a request for a path that doesn't begin
-- with prefix by replying with an HTTP 404 not found error. The prefix must
-- match exactly: if the prefix in the request contains escaped characters
-- the reply is also an HTTP 404 not found error.

---StripPrefix
---func(string, http.Handler) http.Handler
-- StripPrefix returns a handler that serves HTTP requests by removing the
-- given prefix from the request URL's Path (and RawPath if set) and invoking
-- the handler h. StripPrefix handles a request for a path that doesn't begin
-- with prefix by replying with an HTTP 404 not found error. The prefix must
-- match exactly: if the prefix in the request contains escaped characters
-- the reply is also an HTTP 404 not found error.
---@param prefix string|any "string"
---@param h http.Handler|any "http.Handler"
---@return http.Handler|any r1 "http.Handler"
function http.StripPrefix(prefix, h) end


-- TimeoutHandler returns a [Handler] that runs h with the given time limit.
-- 
-- The new Handler calls h.ServeHTTP to handle each request, but if a
-- call runs for longer than its time limit, the handler responds with
-- a 503 Service Unavailable error and the given message in its body.
-- (If msg is empty, a suitable default message will be sent.)
-- After such a timeout, writes by h to its [ResponseWriter] will return
-- [ErrHandlerTimeout].
-- 
-- TimeoutHandler supports the [Pusher] interface but does not support
-- the [Hijacker] or [Flusher] interfaces.

---TimeoutHandler
---func(http.Handler, time.Duration, string) http.Handler
-- TimeoutHandler returns a [Handler] that runs h with the given time limit.
-- 
-- The new Handler calls h.ServeHTTP to handle each request, but if a
-- call runs for longer than its time limit, the handler responds with
-- a 503 Service Unavailable error and the given message in its body.
-- (If msg is empty, a suitable default message will be sent.)
-- After such a timeout, writes by h to its [ResponseWriter] will return
-- [ErrHandlerTimeout].
-- 
-- TimeoutHandler supports the [Pusher] interface but does not support
-- the [Hijacker] or [Flusher] interfaces.
---@param h http.Handler|any "http.Handler"
---@param dt number|any "time.Duration"
---@param msg string|any "string"
---@return http.Handler|any r1 "http.Handler"
function http.TimeoutHandler(h, dt, msg) end


---DefaultClient
---*http.Client
-- DefaultClient is the default [Client] and is used by [Get], [Head], and [Post].
---@type http.Client|any
http.DefaultClient = nil

---DefaultServeMux
---*http.ServeMux
-- DefaultServeMux is the default [ServeMux] used by [Serve].
---@type http.ServeMux|any
http.DefaultServeMux = nil

---DefaultTransport
---http.RoundTripper
-- DefaultTransport is the default implementation of [Transport] and is
-- used by [DefaultClient]. It establishes network connections as needed
-- and caches them for reuse by subsequent calls. It uses HTTP proxies
-- as directed by the environment variables HTTP_PROXY, HTTPS_PROXY
-- and NO_PROXY (or the lowercase versions thereof).
---@type http.RoundTripper|any
http.DefaultTransport = nil

---ErrAbortHandler
---error
-- ErrAbortHandler is a sentinel panic value to abort a handler.
-- While any panic from ServeHTTP aborts the response to the client,
-- panicking with ErrAbortHandler also suppresses logging of a stack
-- trace to the server's error log.
---@type string|nil|any
http.ErrAbortHandler = nil

---ErrBodyNotAllowed
---error
-- ErrBodyNotAllowed is returned by ResponseWriter.Write calls
-- when the HTTP method or response code does not permit a
-- body.
---@type string|nil|any
http.ErrBodyNotAllowed = nil

---ErrBodyReadAfterClose
---error
-- ErrBodyReadAfterClose is returned when reading a [Request] or [Response]
-- Body after the body has been closed. This typically happens when the body is
-- read after an HTTP [Handler] calls WriteHeader or Write on its
-- [ResponseWriter].
---@type string|nil|any
http.ErrBodyReadAfterClose = nil

---ErrContentLength
---error
-- ErrContentLength is returned by ResponseWriter.Write calls
-- when a Handler set a Content-Length response header with a
-- declared size and then attempted to write more bytes than
-- declared.
---@type string|nil|any
http.ErrContentLength = nil

---ErrHandlerTimeout
---error
-- ErrHandlerTimeout is returned on [ResponseWriter] Write calls
-- in handlers which have timed out.
---@type string|nil|any
http.ErrHandlerTimeout = nil

---ErrHeaderTooLong
---*http.ProtocolError
-- Deprecated: ErrHeaderTooLong is no longer returned by
-- anything in the net/http package. Callers should not
-- compare errors against this variable.
---@type http.ProtocolError|any
http.ErrHeaderTooLong = nil

---ErrHijacked
---error
-- ErrHijacked is returned by ResponseWriter.Write calls when
-- the underlying connection has been hijacked using the
-- Hijacker interface. A zero-byte write on a hijacked
-- connection will return ErrHijacked without any other side
-- effects.
---@type string|nil|any
http.ErrHijacked = nil

---ErrLineTooLong
---error
-- ErrLineTooLong is returned when reading request or response bodies
-- with malformed chunked encoding.
---@type string|nil|any
http.ErrLineTooLong = nil

---ErrMissingBoundary
---*http.ProtocolError
-- ErrMissingBoundary is returned by Request.MultipartReader when the
-- request's Content-Type does not include a "boundary" parameter.
---@type http.ProtocolError|any
http.ErrMissingBoundary = nil

---ErrMissingContentLength
---*http.ProtocolError
-- Deprecated: ErrMissingContentLength is no longer returned by
-- anything in the net/http package. Callers should not
-- compare errors against this variable.
---@type http.ProtocolError|any
http.ErrMissingContentLength = nil

---ErrMissingFile
---error
-- ErrMissingFile is returned by FormFile when the provided file field name
-- is either not present in the request or not a file field.
---@type string|nil|any
http.ErrMissingFile = nil

---ErrNoCookie
---error
-- ErrNoCookie is returned by Request's Cookie method when a cookie is not found.
---@type string|nil|any
http.ErrNoCookie = nil

---ErrNoLocation
---error
-- ErrNoLocation is returned by the [Response.Location] method
-- when no Location header is present.
---@type string|nil|any
http.ErrNoLocation = nil

---ErrNotMultipart
---*http.ProtocolError
-- ErrNotMultipart is returned by Request.MultipartReader when the
-- request's Content-Type is not multipart/form-data.
---@type http.ProtocolError|any
http.ErrNotMultipart = nil

---ErrNotSupported
---*http.ProtocolError
-- ErrNotSupported indicates that a feature is not supported.
-- 
-- It is returned by ResponseController methods to indicate that
-- the handler does not support the method, and by the Push method
-- of Pusher implementations to indicate that HTTP/2 Push support
-- is not available.
---@type http.ProtocolError|any
http.ErrNotSupported = nil

---ErrSchemeMismatch
---error
-- ErrSchemeMismatch is returned when a server returns an HTTP response to an HTTPS client.
---@type string|nil|any
http.ErrSchemeMismatch = nil

---ErrServerClosed
---error
-- ErrServerClosed is returned by the [Server.Serve], [ServeTLS], [ListenAndServe],
-- and [ListenAndServeTLS] methods after a call to [Server.Shutdown] or [Server.Close].
---@type string|nil|any
http.ErrServerClosed = nil

---ErrShortBody
---*http.ProtocolError
-- Deprecated: ErrShortBody is no longer returned by
-- anything in the net/http package. Callers should not
-- compare errors against this variable.
---@type http.ProtocolError|any
http.ErrShortBody = nil

---ErrSkipAltProtocol
---error
-- ErrSkipAltProtocol is a sentinel error value defined by Transport.RegisterProtocol.
---@type string|nil|any
http.ErrSkipAltProtocol = nil

---ErrUnexpectedTrailer
---*http.ProtocolError
-- Deprecated: ErrUnexpectedTrailer is no longer returned by
-- anything in the net/http package. Callers should not
-- compare errors against this variable.
---@type http.ProtocolError|any
http.ErrUnexpectedTrailer = nil

---ErrUseLastResponse
---error
-- ErrUseLastResponse can be returned by Client.CheckRedirect hooks to
-- control how redirects are processed. If returned, the next request
-- is not sent and the most recent response is returned with its body
-- unclosed.
---@type string|nil|any
http.ErrUseLastResponse = nil

---ErrWriteAfterFlush
---error
-- Deprecated: ErrWriteAfterFlush is no longer returned by
-- anything in the net/http package. Callers should not
-- compare errors against this variable.
---@type string|nil|any
http.ErrWriteAfterFlush = nil

---DefaultMaxHeaderBytes
---untyped int
-- DefaultMaxHeaderBytes is the maximum permitted size of the headers
-- in an HTTP request.
-- This can be overridden by setting [Server.MaxHeaderBytes].
---@type number|any
http.DefaultMaxHeaderBytes = nil

---DefaultMaxIdleConnsPerHost
---untyped int
-- DefaultMaxIdleConnsPerHost is the default value of [Transport]'s
-- MaxIdleConnsPerHost.
---@type number|any
http.DefaultMaxIdleConnsPerHost = nil

---MethodConnect
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodConnect = nil

---MethodDelete
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodDelete = nil

---MethodGet
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodGet = nil

---MethodHead
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodHead = nil

---MethodOptions
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodOptions = nil

---MethodPatch
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodPatch = nil

---MethodPost
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodPost = nil

---MethodPut
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodPut = nil

---MethodTrace
---untyped string
-- Common HTTP methods.
-- 
-- Unless otherwise noted, these are defined in RFC 7231 section 4.3.
---@type string|any
http.MethodTrace = nil

---SameSiteDefaultMode
---http.SameSite
---@type number|any
http.SameSiteDefaultMode = nil

---SameSiteLaxMode
---http.SameSite
---@type number|any
http.SameSiteLaxMode = nil

---SameSiteNoneMode
---http.SameSite
---@type number|any
http.SameSiteNoneMode = nil

---SameSiteStrictMode
---http.SameSite
---@type number|any
http.SameSiteStrictMode = nil

---StateActive
---http.ConnState
-- StateActive represents a connection that has read 1 or more
-- bytes of a request. The Server.ConnState hook for
-- StateActive fires before the request has entered a handler
-- and doesn't fire again until the request has been
-- handled. After the request is handled, the state
-- transitions to StateClosed, StateHijacked, or StateIdle.
-- For HTTP/2, StateActive fires on the transition from zero
-- to one active request, and only transitions away once all
-- active requests are complete. That means that ConnState
-- cannot be used to do per-request work; ConnState only notes
-- the overall state of the connection.
---@type number|any
http.StateActive = nil

---StateClosed
---http.ConnState
-- StateClosed represents a closed connection.
-- This is a terminal state. Hijacked connections do not
-- transition to StateClosed.
---@type number|any
http.StateClosed = nil

---StateHijacked
---http.ConnState
-- StateHijacked represents a hijacked connection.
-- This is a terminal state. It does not transition to StateClosed.
---@type number|any
http.StateHijacked = nil

---StateIdle
---http.ConnState
-- StateIdle represents a connection that has finished
-- handling a request and is in the keep-alive state, waiting
-- for a new request. Connections transition from StateIdle
-- to either StateActive or StateClosed.
---@type number|any
http.StateIdle = nil

---StateNew
---http.ConnState
-- StateNew represents a new connection that is expected to
-- send a request immediately. Connections begin at this
-- state and then transition to either StateActive or
-- StateClosed.
---@type number|any
http.StateNew = nil

---StatusAccepted
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusAccepted = nil

---StatusAlreadyReported
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusAlreadyReported = nil

---StatusBadGateway
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusBadGateway = nil

---StatusBadRequest
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusBadRequest = nil

---StatusConflict
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusConflict = nil

---StatusContinue
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusContinue = nil

---StatusCreated
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusCreated = nil

---StatusEarlyHints
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusEarlyHints = nil

---StatusExpectationFailed
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusExpectationFailed = nil

---StatusFailedDependency
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusFailedDependency = nil

---StatusForbidden
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusForbidden = nil

---StatusFound
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusFound = nil

---StatusGatewayTimeout
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusGatewayTimeout = nil

---StatusGone
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusGone = nil

---StatusHTTPVersionNotSupported
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusHTTPVersionNotSupported = nil

---StatusIMUsed
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusIMUsed = nil

---StatusInsufficientStorage
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusInsufficientStorage = nil

---StatusInternalServerError
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusInternalServerError = nil

---StatusLengthRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusLengthRequired = nil

---StatusLocked
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusLocked = nil

---StatusLoopDetected
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusLoopDetected = nil

---StatusMethodNotAllowed
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusMethodNotAllowed = nil

---StatusMisdirectedRequest
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusMisdirectedRequest = nil

---StatusMovedPermanently
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusMovedPermanently = nil

---StatusMultiStatus
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusMultiStatus = nil

---StatusMultipleChoices
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusMultipleChoices = nil

---StatusNetworkAuthenticationRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNetworkAuthenticationRequired = nil

---StatusNoContent
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNoContent = nil

---StatusNonAuthoritativeInfo
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNonAuthoritativeInfo = nil

---StatusNotAcceptable
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNotAcceptable = nil

---StatusNotExtended
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNotExtended = nil

---StatusNotFound
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNotFound = nil

---StatusNotImplemented
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNotImplemented = nil

---StatusNotModified
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusNotModified = nil

---StatusOK
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusOK = nil

---StatusPartialContent
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusPartialContent = nil

---StatusPaymentRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusPaymentRequired = nil

---StatusPermanentRedirect
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusPermanentRedirect = nil

---StatusPreconditionFailed
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusPreconditionFailed = nil

---StatusPreconditionRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusPreconditionRequired = nil

---StatusProcessing
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusProcessing = nil

---StatusProxyAuthRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusProxyAuthRequired = nil

---StatusRequestEntityTooLarge
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusRequestEntityTooLarge = nil

---StatusRequestHeaderFieldsTooLarge
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusRequestHeaderFieldsTooLarge = nil

---StatusRequestTimeout
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusRequestTimeout = nil

---StatusRequestURITooLong
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusRequestURITooLong = nil

---StatusRequestedRangeNotSatisfiable
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusRequestedRangeNotSatisfiable = nil

---StatusResetContent
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusResetContent = nil

---StatusSeeOther
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusSeeOther = nil

---StatusServiceUnavailable
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusServiceUnavailable = nil

---StatusSwitchingProtocols
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusSwitchingProtocols = nil

---StatusTeapot
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusTeapot = nil

---StatusTemporaryRedirect
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusTemporaryRedirect = nil

---StatusTooEarly
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusTooEarly = nil

---StatusTooManyRequests
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusTooManyRequests = nil

---StatusUnauthorized
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUnauthorized = nil

---StatusUnavailableForLegalReasons
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUnavailableForLegalReasons = nil

---StatusUnprocessableEntity
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUnprocessableEntity = nil

---StatusUnsupportedMediaType
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUnsupportedMediaType = nil

---StatusUpgradeRequired
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUpgradeRequired = nil

---StatusUseProxy
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusUseProxy = nil

---StatusVariantAlsoNegotiates
---untyped int
-- HTTP status codes as registered with IANA.
-- See: https:--www.iana.org/assignments/http-status-codes/http-status-codes.xhtml
---@type number|any
http.StatusVariantAlsoNegotiates = nil

---TimeFormat
---untyped string
-- TimeFormat is the time format to use when generating times in HTTP
-- headers. It is like [time.RFC1123] but hard-codes GMT as the time
-- zone. The time being formatted must be in UTC for Format to
-- generate the correct format.
-- 
-- For parsing this time format, see [ParseTime].
---@type string|any
http.TimeFormat = nil

---TrailerPrefix
---untyped string
-- TrailerPrefix is a magic prefix for [ResponseWriter.Header] map keys
-- that, if present, signals that the map entry is actually for
-- the response trailers, and not the response headers. The prefix
-- is stripped after the ServeHTTP call finishes and the values are
-- sent in the trailers.
-- 
-- This mechanism is intended only for trailers that are not known
-- prior to the headers being written. If the set of trailers is fixed
-- or known before the header is written, the normal Go trailers mechanism
-- is preferred:
-- 
-- 	https:--pkg.go.dev/net/http#ResponseWriter
-- 	https:--pkg.go.dev/net/http#example-ResponseWriter-Trailers
---@type string|any
http.TrailerPrefix = nil


return http