---@meta

error("DO NOT REQUIRE THIS FILE")


---@class net
net = {}

-- Addr represents a network end point address.
-- 
-- The two methods [Addr.Network] and [Addr.String] conventionally return strings
-- that can be passed as the arguments to [Dial], but the exact form
-- and meaning of the strings is up to the implementation.
---@class net.Addr
local Addr = {}
net.Addr = Addr

---check Type "net.Addr"
---@param value? any
---@return boolean
function Addr.Check(value) end

---create Go "net.Addr"
---@param value? any
---@return net.Addr|any "net.Addr"
function Addr.New(value) end

---create Go "net.Addr"
---@param value? table|any
---@return net.Addr|any "net.Addr"
function Addr.NewFromTable(value) end

---create Go "net.Addr"
---@param value? string|any
---@return net.Addr|any "net.Addr"
function Addr.NewFromJson(value) end

---create Go "net.Addr"
---@param value? userdata|any
---@return net.Addr|any "net.Addr"
function Addr.NewFromUserData(value) end


---Network
---func() string
-- name of the network (for example, "tcp", "udp")
---@return string|any r1 "string"
function Addr:Network() end


---String
---func() string
-- string form of address (for example, "192.0.2.1:25", "[2001:db8::1]:80")
---@return string|any r1 "string"
function Addr:String() end


---@class net.AddrError
local AddrError = {}
net.AddrError = AddrError

---check Type "*net.AddrError"
---@param value? any
---@return boolean
function AddrError.Check(value) end

---create Go "net.AddrError"
---@param value? any
---@return net.AddrError|any "*net.AddrError"
function AddrError.New(value) end

---create Go "net.AddrError"
---@param value? table|any
---@return net.AddrError|any "*net.AddrError"
function AddrError.NewFromTable(value) end

---create Go "net.AddrError"
---@param value? string|any
---@return net.AddrError|any "*net.AddrError"
function AddrError.NewFromJson(value) end

---create Go "net.AddrError"
---@param value? userdata|any
---@return net.AddrError|any "*net.AddrError"
function AddrError.NewFromUserData(value) end

---Addr
---string
---@type string|any
AddrError.Addr = nil

---Err
---string
---@type string|any
AddrError.Err = nil


---Error
---func() string
---@return string|any r1 "string"
function AddrError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function AddrError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function AddrError:Timeout() end

-- Buffers contains zero or more runs of bytes to write.
-- 
-- On certain machines, for certain types of connections, this is
-- optimized into an OS-specific batch write operation (such as
-- "writev").
---@class net.Buffers
local Buffers = {}
net.Buffers = Buffers

---check Type "net.Buffers"
---@param value? any
---@return boolean
function Buffers.Check(value) end

---create Go "net.Buffers"
---@param value? any
---@return net.Buffers|any "net.Buffers"
function Buffers.New(value) end

---create Go "net.Buffers"
---@param value? table|any
---@return net.Buffers|any "net.Buffers"
function Buffers.NewFromTable(value) end

---create Go "net.Buffers"
---@param value? string|any
---@return net.Buffers|any "net.Buffers"
function Buffers.NewFromJson(value) end

---create Go "net.Buffers"
---@param value? userdata|any
---@return net.Buffers|any "net.Buffers"
function Buffers.NewFromUserData(value) end


---Read
---func([]byte) (int, error)
-- Read from the buffers.
-- 
-- Read implements [io.Reader] for [Buffers].
-- 
-- Read modifies the slice v as well as v[i] for 0 <= i < len(v),
-- but does not modify v[i][j] for any i, j.
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Buffers:Read(p) end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo writes contents of the buffers to w.
-- 
-- WriteTo implements [io.WriterTo] for [Buffers].
-- 
-- WriteTo modifies the slice v as well as v[i] for 0 <= i < len(v),
-- but does not modify v[i][j] for any i, j.
---@param w io.Writer|any "io.Writer"
---@return number|any n "int64"
---@return string|nil|any err "error"
function Buffers:WriteTo(w) end

-- Conn is a generic stream-oriented network connection.
-- 
-- Multiple goroutines may invoke methods on a Conn simultaneously.
---@class net.Conn
local Conn = {}
net.Conn = Conn

---check Type "net.Conn"
---@param value? any
---@return boolean
function Conn.Check(value) end

---create Go "net.Conn"
---@param value? any
---@return net.Conn|any "net.Conn"
function Conn.New(value) end

---create Go "net.Conn"
---@param value? table|any
---@return net.Conn|any "net.Conn"
function Conn.NewFromTable(value) end

---create Go "net.Conn"
---@param value? string|any
---@return net.Conn|any "net.Conn"
function Conn.NewFromJson(value) end

---create Go "net.Conn"
---@param value? userdata|any
---@return net.Conn|any "net.Conn"
function Conn.NewFromUserData(value) end


---Close
---func() error
-- Close closes the connection.
-- Any blocked Read or Write operations will be unblocked and return errors.
---@return string|nil|any r1 "error"
function Conn:Close() end


---LocalAddr
---func() net.Addr
-- LocalAddr returns the local network address, if known.
---@return net.Addr|any r1 "net.Addr"
function Conn:LocalAddr() end


---Read
---func([]byte) (int, error)
-- Read reads data from the connection.
-- Read can be made to time out and return an error after a fixed
-- time limit; see SetDeadline and SetReadDeadline.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Conn:Read(b) end


---RemoteAddr
---func() net.Addr
-- RemoteAddr returns the remote network address, if known.
---@return net.Addr|any r1 "net.Addr"
function Conn:RemoteAddr() end


---SetDeadline
---func(time.Time) error
-- SetDeadline sets the read and write deadlines associated
-- with the connection. It is equivalent to calling both
-- SetReadDeadline and SetWriteDeadline.
-- 
-- A deadline is an absolute time after which I/O operations
-- fail instead of blocking. The deadline applies to all future
-- and pending I/O, not just the immediately following call to
-- Read or Write. After a deadline has been exceeded, the
-- connection can be refreshed by setting a deadline in the future.
-- 
-- If the deadline is exceeded a call to Read or Write or to other
-- I/O methods will return an error that wraps os.ErrDeadlineExceeded.
-- This can be tested using errors.Is(err, os.ErrDeadlineExceeded).
-- The error's Timeout method will return true, but note that there
-- are other possible errors for which the Timeout method will
-- return true even if the deadline has not been exceeded.
-- 
-- An idle timeout can be implemented by repeatedly extending
-- the deadline after successful Read or Write calls.
-- 
-- A zero value for t means I/O operations will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function Conn:SetDeadline(t) end


---SetReadDeadline
---func(time.Time) error
-- SetReadDeadline sets the deadline for future Read calls
-- and any currently-blocked Read call.
-- A zero value for t means Read will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function Conn:SetReadDeadline(t) end


---SetWriteDeadline
---func(time.Time) error
-- SetWriteDeadline sets the deadline for future Write calls
-- and any currently-blocked Write call.
-- Even if write times out, it may return n > 0, indicating that
-- some of the data was successfully written.
-- A zero value for t means Write will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function Conn:SetWriteDeadline(t) end


---Write
---func([]byte) (int, error)
-- Write writes data to the connection.
-- Write can be made to time out and return an error after a fixed
-- time limit; see SetDeadline and SetWriteDeadline.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Conn:Write(b) end

-- DNSConfigError represents an error reading the machine's DNS configuration.
-- (No longer used; kept for compatibility.)
---@class net.DNSConfigError
local DNSConfigError = {}
net.DNSConfigError = DNSConfigError

---check Type "*net.DNSConfigError"
---@param value? any
---@return boolean
function DNSConfigError.Check(value) end

---create Go "net.DNSConfigError"
---@param value? any
---@return net.DNSConfigError|any "*net.DNSConfigError"
function DNSConfigError.New(value) end

---create Go "net.DNSConfigError"
---@param value? table|any
---@return net.DNSConfigError|any "*net.DNSConfigError"
function DNSConfigError.NewFromTable(value) end

---create Go "net.DNSConfigError"
---@param value? string|any
---@return net.DNSConfigError|any "*net.DNSConfigError"
function DNSConfigError.NewFromJson(value) end

---create Go "net.DNSConfigError"
---@param value? userdata|any
---@return net.DNSConfigError|any "*net.DNSConfigError"
function DNSConfigError.NewFromUserData(value) end

---Err
---error
---@type string|nil|any
DNSConfigError.Err = nil


---Error
---func() string
---@return string|any r1 "string"
function DNSConfigError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function DNSConfigError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function DNSConfigError:Timeout() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function DNSConfigError:Unwrap() end

-- DNSError represents a DNS lookup error.
---@class net.DNSError
local DNSError = {}
net.DNSError = DNSError

---check Type "*net.DNSError"
---@param value? any
---@return boolean
function DNSError.Check(value) end

---create Go "net.DNSError"
---@param value? any
---@return net.DNSError|any "*net.DNSError"
function DNSError.New(value) end

---create Go "net.DNSError"
---@param value? table|any
---@return net.DNSError|any "*net.DNSError"
function DNSError.NewFromTable(value) end

---create Go "net.DNSError"
---@param value? string|any
---@return net.DNSError|any "*net.DNSError"
function DNSError.NewFromJson(value) end

---create Go "net.DNSError"
---@param value? userdata|any
---@return net.DNSError|any "*net.DNSError"
function DNSError.NewFromUserData(value) end

---Err
---string
-- description of the error
---@type string|any
DNSError.Err = nil

---IsNotFound
---bool
-- IsNotFound is set to true when the requested name does not
-- contain any records of the requested type (data not found),
-- or the name itself was not found (NXDOMAIN).
---@type boolean|any
DNSError.IsNotFound = nil

---IsTemporary
---bool
-- if true, error is temporary; not all errors set this
---@type boolean|any
DNSError.IsTemporary = nil

---IsTimeout
---bool
-- if true, timed out; not all timeouts set this
---@type boolean|any
DNSError.IsTimeout = nil

---Name
---string
-- name looked for
---@type string|any
DNSError.Name = nil

---Server
---string
-- server used
---@type string|any
DNSError.Server = nil

---UnwrapErr
---error
-- error returned by the [DNSError.Unwrap] method, might be nil
---@type string|nil|any
DNSError.UnwrapErr = nil


---Error
---func() string
---@return string|any r1 "string"
function DNSError:Error() end


---Temporary
---func() bool
-- Temporary reports whether the DNS error is known to be temporary.
-- This is not always known; a DNS lookup may fail due to a temporary
-- error and return a [DNSError] for which Temporary returns false.
---@return boolean|any r1 "bool"
function DNSError:Temporary() end


---Timeout
---func() bool
-- Timeout reports whether the DNS lookup is known to have timed out.
-- This is not always known; a DNS lookup may fail due to a timeout
-- and return a [DNSError] for which Timeout returns false.
---@return boolean|any r1 "bool"
function DNSError:Timeout() end


---Unwrap
---func() error
-- Unwrap returns e.UnwrapErr.
---@return string|nil|any r1 "error"
function DNSError:Unwrap() end

-- A Dialer contains options for connecting to an address.
-- 
-- The zero value for each field is equivalent to dialing
-- without that option. Dialing with the zero value of Dialer
-- is therefore equivalent to just calling the [Dial] function.
-- 
-- It is safe to call Dialer's methods concurrently.
---@class net.Dialer
local Dialer = {}
net.Dialer = Dialer

---check Type "*net.Dialer"
---@param value? any
---@return boolean
function Dialer.Check(value) end

---create Go "net.Dialer"
---@param value? any
---@return net.Dialer|any "*net.Dialer"
function Dialer.New(value) end

---create Go "net.Dialer"
---@param value? table|any
---@return net.Dialer|any "*net.Dialer"
function Dialer.NewFromTable(value) end

---create Go "net.Dialer"
---@param value? string|any
---@return net.Dialer|any "*net.Dialer"
function Dialer.NewFromJson(value) end

---create Go "net.Dialer"
---@param value? userdata|any
---@return net.Dialer|any "*net.Dialer"
function Dialer.NewFromUserData(value) end

---Cancel
---<-chan struct
-- Cancel is an optional channel whose closure indicates that
-- the dial should be canceled. Not all types of dials support
-- cancellation.
-- 
-- Deprecated: Use DialContext instead.
---@type chan|any
Dialer.Cancel = nil

---Control
---func(string, string, syscall.RawConn) error
-- If Control is not nil, it is called after creating the network
-- connection but before actually dialing.
-- 
-- Network and address parameters passed to Control function are not
-- necessarily the ones passed to Dial. Calling Dial with TCP networks
-- will cause the Control function to be called with "tcp4" or "tcp6",
-- UDP networks become "udp4" or "udp6", IP networks become "ip4" or "ip6",
-- and other known networks are passed as-is.
-- 
-- Control is ignored if ControlContext is not nil.
---@type function|any
Dialer.Control = nil

---ControlContext
---func(context.Context, string, string, syscall.RawConn) error
-- If ControlContext is not nil, it is called after creating the network
-- connection but before actually dialing.
-- 
-- Network and address parameters passed to ControlContext function are not
-- necessarily the ones passed to Dial. Calling Dial with TCP networks
-- will cause the ControlContext function to be called with "tcp4" or "tcp6",
-- UDP networks become "udp4" or "udp6", IP networks become "ip4" or "ip6",
-- and other known networks are passed as-is.
-- 
-- If ControlContext is not nil, Control is ignored.
---@type function|any
Dialer.ControlContext = nil

---Deadline
---time.Time
-- Deadline is the absolute point in time after which dials
-- will fail. If Timeout is set, it may fail earlier.
-- Zero means no deadline, or dependent on the operating system
-- as with the Timeout option.
---@type time.Time|any
Dialer.Deadline = nil

---DualStack
---bool
-- DualStack previously enabled RFC 6555 Fast Fallback
-- support, also known as "Happy Eyeballs", in which IPv4 is
-- tried soon if IPv6 appears to be misconfigured and
-- hanging.
-- 
-- Deprecated: Fast Fallback is enabled by default. To
-- disable, set FallbackDelay to a negative value.
---@type boolean|any
Dialer.DualStack = nil

---FallbackDelay
---time.Duration
-- FallbackDelay specifies the length of time to wait before
-- spawning a RFC 6555 Fast Fallback connection. That is, this
-- is the amount of time to wait for IPv6 to succeed before
-- assuming that IPv6 is misconfigured and falling back to
-- IPv4.
-- 
-- If zero, a default delay of 300ms is used.
-- A negative value disables Fast Fallback support.
---@type number|any
Dialer.FallbackDelay = nil

---KeepAlive
---time.Duration
-- KeepAlive specifies the interval between keep-alive
-- probes for an active network connection.
-- 
-- KeepAlive is ignored if KeepAliveConfig.Enable is true.
-- 
-- If zero, keep-alive probes are sent with a default value
-- (currently 15 seconds), if supported by the protocol and operating
-- system. Network protocols or operating systems that do
-- not support keep-alive ignore this field.
-- If negative, keep-alive probes are disabled.
---@type number|any
Dialer.KeepAlive = nil

---KeepAliveConfig
---net.KeepAliveConfig
-- KeepAliveConfig specifies the keep-alive probe configuration
-- for an active network connection, when supported by the
-- protocol and operating system.
-- 
-- If KeepAliveConfig.Enable is true, keep-alive probes are enabled.
-- If KeepAliveConfig.Enable is false and KeepAlive is negative,
-- keep-alive probes are disabled.
---@type net.KeepAliveConfig|any
Dialer.KeepAliveConfig = nil

---LocalAddr
---net.Addr
-- LocalAddr is the local address to use when dialing an
-- address. The address must be of a compatible type for the
-- network being dialed.
-- If nil, a local address is automatically chosen.
---@type net.Addr|any
Dialer.LocalAddr = nil

---Resolver
---*net.Resolver
-- Resolver optionally specifies an alternate resolver to use.
---@type net.Resolver|any
Dialer.Resolver = nil

---Timeout
---time.Duration
-- Timeout is the maximum amount of time a dial will wait for
-- a connect to complete. If Deadline is also set, it may fail
-- earlier.
-- 
-- The default is no timeout.
-- 
-- When using TCP and dialing a host name with multiple IP
-- addresses, the timeout may be divided between them.
-- 
-- With or without a timeout, the operating system may impose
-- its own earlier timeout. For instance, TCP timeouts are
-- often around 3 minutes.
---@type number|any
Dialer.Timeout = nil


---Dial
---func(string, string) (net.Conn, error)
-- Dial connects to the address on the named network.
-- 
-- See func Dial for a description of the network and address
-- parameters.
-- 
-- Dial uses [context.Background] internally; to specify the context, use
-- [Dialer.DialContext].
---@param network string|any "string"
---@param address string|any "string"
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function Dialer:Dial(network, address) end


---DialContext
---func(context.Context, string, string) (net.Conn, error)
-- DialContext connects to the address on the named network using
-- the provided context.
-- 
-- The provided Context must be non-nil. If the context expires before
-- the connection is complete, an error is returned. Once successfully
-- connected, any expiration of the context will not affect the
-- connection.
-- 
-- When using TCP, and the host in the address parameter resolves to multiple
-- network addresses, any dial timeout (from d.Timeout or ctx) is spread
-- over each consecutive dial, such that each is given an appropriate
-- fraction of the time to connect.
-- For example, if a host has 4 IP addresses and the timeout is 1 minute,
-- the connect to each single address will be given 15 seconds to complete
-- before trying the next one.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param address string|any "string"
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function Dialer:DialContext(ctx, network, address) end


---MultipathTCP
---func() bool
-- MultipathTCP reports whether MPTCP will be used.
-- 
-- This method doesn't check if MPTCP is supported by the operating
-- system or not.
---@return boolean|any r1 "bool"
function Dialer:MultipathTCP() end


---SetMultipathTCP
---func(bool)
-- SetMultipathTCP directs the [Dial] methods to use, or not use, MPTCP,
-- if supported by the operating system. This method overrides the
-- system default and the GODEBUG=multipathtcp=... setting if any.
-- 
-- If MPTCP is not available on the host or not supported by the server,
-- the Dial methods will fall back to TCP.
---@param use boolean|any "bool"
function Dialer:SetMultipathTCP(use) end

-- An Error represents a network error.
---@class net.Error
local Error = {}
net.Error = Error

---check Type "net.Error"
---@param value? any
---@return boolean
function Error.Check(value) end

---create Go "net.Error"
---@param value? any
---@return net.Error|any "net.Error"
function Error.New(value) end

---create Go "net.Error"
---@param value? table|any
---@return net.Error|any "net.Error"
function Error.NewFromTable(value) end

---create Go "net.Error"
---@param value? string|any
---@return net.Error|any "net.Error"
function Error.NewFromJson(value) end

---create Go "net.Error"
---@param value? userdata|any
---@return net.Error|any "net.Error"
function Error.NewFromUserData(value) end


---Error
---func() string
---@return string|any r1 "string"
function Error:Error() end


---Temporary
---func() bool
-- Deprecated: Temporary errors are not well-defined.
-- Most "temporary" errors are timeouts, and the few exceptions are surprising.
-- Do not use this method.
---@return boolean|any r1 "bool"
function Error:Temporary() end


---Timeout
---func() bool
-- Is the error a timeout?
---@return boolean|any r1 "bool"
function Error:Timeout() end


---@class net.Flags
local Flags = {}
net.Flags = Flags

---check Type "*net.Flags"
---@param value? any
---@return boolean
function Flags.Check(value) end

---create Go "net.Flags"
---@param value? any
---@return net.Flags|any "*net.Flags"
function Flags.New(value) end

---create Go "net.Flags"
---@param value? table|any
---@return net.Flags|any "*net.Flags"
function Flags.NewFromTable(value) end

---create Go "net.Flags"
---@param value? string|any
---@return net.Flags|any "*net.Flags"
function Flags.NewFromJson(value) end

---create Go "net.Flags"
---@param value? userdata|any
---@return net.Flags|any "*net.Flags"
function Flags.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function Flags:String() end

-- A HardwareAddr represents a physical hardware address.
---@class net.HardwareAddr
local HardwareAddr = {}
net.HardwareAddr = HardwareAddr

---check Type "net.HardwareAddr"
---@param value? any
---@return boolean
function HardwareAddr.Check(value) end

---create Go "net.HardwareAddr"
---@param value? any
---@return net.HardwareAddr|any "net.HardwareAddr"
function HardwareAddr.New(value) end

---create Go "net.HardwareAddr"
---@param value? table|any
---@return net.HardwareAddr|any "net.HardwareAddr"
function HardwareAddr.NewFromTable(value) end

---create Go "net.HardwareAddr"
---@param value? string|any
---@return net.HardwareAddr|any "net.HardwareAddr"
function HardwareAddr.NewFromJson(value) end

---create Go "net.HardwareAddr"
---@param value? userdata|any
---@return net.HardwareAddr|any "net.HardwareAddr"
function HardwareAddr.NewFromUserData(value) end


---String
---func() string
---@return string|any r1 "string"
function HardwareAddr:String() end

-- An IP is a single IP address, a slice of bytes.
-- Functions in this package accept either 4-byte (IPv4)
-- or 16-byte (IPv6) slices as input.
-- 
-- Note that in this documentation, referring to an
-- IP address as an IPv4 address or an IPv6 address
-- is a semantic property of the address, not just the
-- length of the byte slice: a 16-byte slice can still
-- be an IPv4 address.
---@class net.IP
local IP = {}
net.IP = IP

---check Type "net.IP"
---@param value? any
---@return boolean
function IP.Check(value) end

---create Go "net.IP"
---@param value? any
---@return net.IP|any "net.IP"
function IP.New(value) end

---create Go "net.IP"
---@param value? table|any
---@return net.IP|any "net.IP"
function IP.NewFromTable(value) end

---create Go "net.IP"
---@param value? string|any
---@return net.IP|any "net.IP"
function IP.NewFromJson(value) end

---create Go "net.IP"
---@param value? userdata|any
---@return net.IP|any "net.IP"
function IP.NewFromUserData(value) end


---AppendText
---func([]byte) ([]byte, error)
-- AppendText implements the [encoding.TextAppender] interface.
-- The encoding is the same as returned by [IP.String], with one exception:
-- When len(ip) is zero, it appends nothing.
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function IP:AppendText(b) end


---DefaultMask
---func() net.IPMask
-- DefaultMask returns the default IP mask for the IP address ip.
-- Only IPv4 addresses have default masks; DefaultMask returns
-- nil if ip is not a valid IPv4 address.
---@return net.IPMask|any r1 "net.IPMask"
function IP:DefaultMask() end


---Equal
---func(net.IP) bool
-- Equal reports whether ip and x are the same IP address.
-- An IPv4 address and that same address in IPv6 form are
-- considered to be equal.
---@param x net.IP|any "net.IP"
---@return boolean|any r1 "bool"
function IP:Equal(x) end


---IsGlobalUnicast
---func() bool
-- IsGlobalUnicast reports whether ip is a global unicast
-- address.
-- 
-- The identification of global unicast addresses uses address type
-- identification as defined in RFC 1122, RFC 4632 and RFC 4291 with
-- the exception of IPv4 directed broadcast addresses.
-- It returns true even if ip is in IPv4 private address space or
-- local IPv6 unicast address space.
---@return boolean|any r1 "bool"
function IP:IsGlobalUnicast() end


---IsInterfaceLocalMulticast
---func() bool
-- IsInterfaceLocalMulticast reports whether ip is
-- an interface-local multicast address.
---@return boolean|any r1 "bool"
function IP:IsInterfaceLocalMulticast() end


---IsLinkLocalMulticast
---func() bool
-- IsLinkLocalMulticast reports whether ip is a link-local
-- multicast address.
---@return boolean|any r1 "bool"
function IP:IsLinkLocalMulticast() end


---IsLinkLocalUnicast
---func() bool
-- IsLinkLocalUnicast reports whether ip is a link-local
-- unicast address.
---@return boolean|any r1 "bool"
function IP:IsLinkLocalUnicast() end


---IsLoopback
---func() bool
-- IsLoopback reports whether ip is a loopback address.
---@return boolean|any r1 "bool"
function IP:IsLoopback() end


---IsMulticast
---func() bool
-- IsMulticast reports whether ip is a multicast address.
---@return boolean|any r1 "bool"
function IP:IsMulticast() end


---IsPrivate
---func() bool
-- IsPrivate reports whether ip is a private address, according to
-- RFC 1918 (IPv4 addresses) and RFC 4193 (IPv6 addresses).
---@return boolean|any r1 "bool"
function IP:IsPrivate() end


---IsUnspecified
---func() bool
-- IsUnspecified reports whether ip is an unspecified address, either
-- the IPv4 address "0.0.0.0" or the IPv6 address "::".
---@return boolean|any r1 "bool"
function IP:IsUnspecified() end


---MarshalText
---func() ([]byte, error)
-- MarshalText implements the [encoding.TextMarshaler] interface.
-- The encoding is the same as returned by [IP.String], with one exception:
-- When len(ip) is zero, it returns an empty slice.
---@return string|any r1 "[]byte"
---@return string|nil|any r2 "error"
function IP:MarshalText() end


---Mask
---func(net.IPMask) net.IP
-- Mask returns the result of masking the IP address ip with mask.
---@param mask net.IPMask|any "net.IPMask"
---@return net.IP|any r1 "net.IP"
function IP:Mask(mask) end


---String
---func() string
-- String returns the string form of the IP address ip.
-- It returns one of 4 forms:
--   - "<nil>", if ip has length 0
--   - dotted decimal ("192.0.2.1"), if ip is an IPv4 or IP4-mapped IPv6 address
--   - IPv6 conforming to RFC 5952 ("2001:db8::1"), if ip is a valid IPv6 address
--   - the hexadecimal form of ip, without punctuation, if no other cases apply
---@return string|any r1 "string"
function IP:String() end


---To16
---func() net.IP
-- To16 converts the IP address ip to a 16-byte representation.
-- If ip is not an IP address (it is the wrong length), To16 returns nil.
---@return net.IP|any r1 "net.IP"
function IP:To16() end


---To4
---func() net.IP
-- To4 converts the IPv4 address ip to a 4-byte representation.
-- If ip is not an IPv4 address, To4 returns nil.
---@return net.IP|any r1 "net.IP"
function IP:To4() end


---UnmarshalText
---func([]byte) error
-- UnmarshalText implements the [encoding.TextUnmarshaler] interface.
-- The IP address is expected in a form accepted by [ParseIP].
---@param text string|any "[]byte"
---@return string|nil|any r1 "error"
function IP:UnmarshalText(text) end

-- IPAddr represents the address of an IP end point.
---@class net.IPAddr
local IPAddr = {}
net.IPAddr = IPAddr

---check Type "*net.IPAddr"
---@param value? any
---@return boolean
function IPAddr.Check(value) end

---create Go "net.IPAddr"
---@param value? any
---@return net.IPAddr|any "*net.IPAddr"
function IPAddr.New(value) end

---create Go "net.IPAddr"
---@param value? table|any
---@return net.IPAddr|any "*net.IPAddr"
function IPAddr.NewFromTable(value) end

---create Go "net.IPAddr"
---@param value? string|any
---@return net.IPAddr|any "*net.IPAddr"
function IPAddr.NewFromJson(value) end

---create Go "net.IPAddr"
---@param value? userdata|any
---@return net.IPAddr|any "*net.IPAddr"
function IPAddr.NewFromUserData(value) end

---IP
---net.IP
---@type net.IP|any
IPAddr.IP = nil

---Zone
---string
-- IPv6 scoped addressing zone
---@type string|any
IPAddr.Zone = nil


---Network
---func() string
-- Network returns the address's network name, "ip".
---@return string|any r1 "string"
function IPAddr:Network() end


---String
---func() string
---@return string|any r1 "string"
function IPAddr:String() end

-- IPConn is the implementation of the [Conn] and [PacketConn] interfaces
-- for IP network connections.
---@class net.IPConn
local IPConn = {}
net.IPConn = IPConn

---check Type "*net.IPConn"
---@param value? any
---@return boolean
function IPConn.Check(value) end

---create Go "net.IPConn"
---@param value? any
---@return net.IPConn|any "*net.IPConn"
function IPConn.New(value) end

---create Go "net.IPConn"
---@param value? table|any
---@return net.IPConn|any "*net.IPConn"
function IPConn.NewFromTable(value) end

---create Go "net.IPConn"
---@param value? string|any
---@return net.IPConn|any "*net.IPConn"
function IPConn.NewFromJson(value) end

---create Go "net.IPConn"
---@param value? userdata|any
---@return net.IPConn|any "*net.IPConn"
function IPConn.NewFromUserData(value) end

---conn
---net.conn
---@type net.conn|any
IPConn.conn = nil


---Close
---func() error
---@return string|nil|any r1 "error"
function IPConn:Close() end


---File
---func() (*os.File, error)
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function IPConn:File() end


---LocalAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function IPConn:LocalAddr() end


---Read
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function IPConn:Read(b) end


---ReadFrom
---func([]byte) (int, net.Addr, error)
-- ReadFrom implements the [PacketConn] ReadFrom method.
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return net.Addr|any r2 "net.Addr"
---@return string|nil|any r3 "error"
function IPConn:ReadFrom(b) end


---ReadFromIP
---func([]byte) (int, *net.IPAddr, error)
-- ReadFromIP acts like ReadFrom but returns an IPAddr.
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return net.IPAddr|any r2 "*net.IPAddr"
---@return string|nil|any r3 "error"
function IPConn:ReadFromIP(b) end


---ReadMsgIP
---func([]byte, []byte) (int, int, int, *net.IPAddr, error)
-- ReadMsgIP reads a message from c, copying the payload into b and
-- the associated out-of-band data into oob. It returns the number of
-- bytes copied into b, the number of bytes copied into oob, the flags
-- that were set on the message and the source address of the message.
-- 
-- The packages golang.org/x/net/ipv4 and golang.org/x/net/ipv6 can be
-- used to manipulate IP-level socket options in oob.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@return number|any n "int"
---@return number|any oobn "int"
---@return number|any flags "int"
---@return net.IPAddr|any addr "*net.IPAddr"
---@return string|nil|any err "error"
function IPConn:ReadMsgIP(b, oob) end


---RemoteAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function IPConn:RemoteAddr() end


---SetDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function IPConn:SetDeadline(t) end


---SetReadBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function IPConn:SetReadBuffer(bytes) end


---SetReadDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function IPConn:SetReadDeadline(t) end


---SetWriteBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function IPConn:SetWriteBuffer(bytes) end


---SetWriteDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function IPConn:SetWriteDeadline(t) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function IPConn:SyscallConn() end


---Write
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function IPConn:Write(b) end


---WriteMsgIP
---func([]byte, []byte, *net.IPAddr) (int, int, error)
-- WriteMsgIP writes a message to addr via c, copying the payload from
-- b and the associated out-of-band data from oob. It returns the
-- number of payload and out-of-band bytes written.
-- 
-- The packages golang.org/x/net/ipv4 and golang.org/x/net/ipv6 can be
-- used to manipulate IP-level socket options in oob.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@param addr net.IPAddr|any "*net.IPAddr"
---@return number|any n "int"
---@return number|any oobn "int"
---@return string|nil|any err "error"
function IPConn:WriteMsgIP(b, oob, addr) end


---WriteTo
---func([]byte, net.Addr) (int, error)
-- WriteTo implements the [PacketConn] WriteTo method.
---@param b string|any "[]byte"
---@param addr net.Addr|any "net.Addr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function IPConn:WriteTo(b, addr) end


---WriteToIP
---func([]byte, *net.IPAddr) (int, error)
-- WriteToIP acts like [IPConn.WriteTo] but takes an [IPAddr].
---@param b string|any "[]byte"
---@param addr net.IPAddr|any "*net.IPAddr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function IPConn:WriteToIP(b, addr) end

-- An IPMask is a bitmask that can be used to manipulate
-- IP addresses for IP addressing and routing.
-- 
-- See type [IPNet] and func [ParseCIDR] for details.
---@class net.IPMask
local IPMask = {}
net.IPMask = IPMask

---check Type "net.IPMask"
---@param value? any
---@return boolean
function IPMask.Check(value) end

---create Go "net.IPMask"
---@param value? any
---@return net.IPMask|any "net.IPMask"
function IPMask.New(value) end

---create Go "net.IPMask"
---@param value? table|any
---@return net.IPMask|any "net.IPMask"
function IPMask.NewFromTable(value) end

---create Go "net.IPMask"
---@param value? string|any
---@return net.IPMask|any "net.IPMask"
function IPMask.NewFromJson(value) end

---create Go "net.IPMask"
---@param value? userdata|any
---@return net.IPMask|any "net.IPMask"
function IPMask.NewFromUserData(value) end


---Size
---func() (int, int)
-- Size returns the number of leading ones and total bits in the mask.
-- If the mask is not in the canonical form--ones followed by zeros--then
-- Size returns 0, 0.
---@return number|any ones "int"
---@return number|any bits "int"
function IPMask:Size() end


---String
---func() string
-- String returns the hexadecimal form of m, with no punctuation.
---@return string|any r1 "string"
function IPMask:String() end

-- An IPNet represents an IP network.
---@class net.IPNet
local IPNet = {}
net.IPNet = IPNet

---check Type "*net.IPNet"
---@param value? any
---@return boolean
function IPNet.Check(value) end

---create Go "net.IPNet"
---@param value? any
---@return net.IPNet|any "*net.IPNet"
function IPNet.New(value) end

---create Go "net.IPNet"
---@param value? table|any
---@return net.IPNet|any "*net.IPNet"
function IPNet.NewFromTable(value) end

---create Go "net.IPNet"
---@param value? string|any
---@return net.IPNet|any "*net.IPNet"
function IPNet.NewFromJson(value) end

---create Go "net.IPNet"
---@param value? userdata|any
---@return net.IPNet|any "*net.IPNet"
function IPNet.NewFromUserData(value) end

---IP
---net.IP
-- network number
---@type net.IP|any
IPNet.IP = nil

---Mask
---net.IPMask
-- network mask
---@type net.IPMask|any
IPNet.Mask = nil


---Contains
---func(net.IP) bool
-- Contains reports whether the network includes ip.
---@param ip net.IP|any "net.IP"
---@return boolean|any r1 "bool"
function IPNet:Contains(ip) end


---Network
---func() string
-- Network returns the address's network name, "ip+net".
---@return string|any r1 "string"
function IPNet:Network() end


---String
---func() string
-- String returns the CIDR notation of n like "192.0.2.0/24"
-- or "2001:db8::/48" as defined in RFC 4632 and RFC 4291.
-- If the mask is not in the canonical form, it returns the
-- string which consists of an IP address, followed by a slash
-- character and a mask expressed as hexadecimal form with no
-- punctuation like "198.51.100.0/c000ff00".
---@return string|any r1 "string"
function IPNet:String() end

-- Interface represents a mapping between network interface name
-- and index. It also represents network interface facility
-- information.
---@class net.Interface
local Interface = {}
net.Interface = Interface

---check Type "*net.Interface"
---@param value? any
---@return boolean
function Interface.Check(value) end

---create Go "net.Interface"
---@param value? any
---@return net.Interface|any "*net.Interface"
function Interface.New(value) end

---create Go "net.Interface"
---@param value? table|any
---@return net.Interface|any "*net.Interface"
function Interface.NewFromTable(value) end

---create Go "net.Interface"
---@param value? string|any
---@return net.Interface|any "*net.Interface"
function Interface.NewFromJson(value) end

---create Go "net.Interface"
---@param value? userdata|any
---@return net.Interface|any "*net.Interface"
function Interface.NewFromUserData(value) end

---Flags
---net.Flags
-- e.g., FlagUp, FlagLoopback, FlagMulticast
---@type number|any
Interface.Flags = nil

---HardwareAddr
---net.HardwareAddr
-- IEEE MAC-48, EUI-48 and EUI-64 form
---@type net.HardwareAddr|any
Interface.HardwareAddr = nil

---Index
---int
-- positive integer that starts at one, zero is never used
---@type number|any
Interface.Index = nil

---MTU
---int
-- maximum transmission unit
---@type number|any
Interface.MTU = nil

---Name
---string
-- e.g., "en0", "lo0", "eth0.100"
---@type string|any
Interface.Name = nil


---Addrs
---func() ([]net.Addr, error)
-- Addrs returns a list of unicast interface addresses for a specific
-- interface.
---@return net.Addr[]|any r1 "[]net.Addr"
---@return string|nil|any r2 "error"
function Interface:Addrs() end


---MulticastAddrs
---func() ([]net.Addr, error)
-- MulticastAddrs returns a list of multicast, joined group addresses
-- for a specific interface.
---@return net.Addr[]|any r1 "[]net.Addr"
---@return string|nil|any r2 "error"
function Interface:MulticastAddrs() end


---@class net.InvalidAddrError
local InvalidAddrError = {}
net.InvalidAddrError = InvalidAddrError

---check Type "*net.InvalidAddrError"
---@param value? any
---@return boolean
function InvalidAddrError.Check(value) end

---create Go "net.InvalidAddrError"
---@param value? any
---@return net.InvalidAddrError|any "*net.InvalidAddrError"
function InvalidAddrError.New(value) end

---create Go "net.InvalidAddrError"
---@param value? table|any
---@return net.InvalidAddrError|any "*net.InvalidAddrError"
function InvalidAddrError.NewFromTable(value) end

---create Go "net.InvalidAddrError"
---@param value? string|any
---@return net.InvalidAddrError|any "*net.InvalidAddrError"
function InvalidAddrError.NewFromJson(value) end

---create Go "net.InvalidAddrError"
---@param value? userdata|any
---@return net.InvalidAddrError|any "*net.InvalidAddrError"
function InvalidAddrError.NewFromUserData(value) end


---Error
---func() string
---@return string|any r1 "string"
function InvalidAddrError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function InvalidAddrError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function InvalidAddrError:Timeout() end

-- KeepAliveConfig contains TCP keep-alive options.
-- 
-- If the Idle, Interval, or Count fields are zero, a default value is chosen.
-- If a field is negative, the corresponding socket-level option will be left unchanged.
-- 
-- Note that prior to Windows 10 version 1709, neither setting Idle and Interval
-- separately nor changing Count (which is usually 10) is supported.
-- Therefore, it's recommended to set both Idle and Interval to non-negative values
-- in conjunction with a -1 for Count on those old Windows if you intend to customize
-- the TCP keep-alive settings.
-- By contrast, if only one of Idle and Interval is set to a non-negative value,
-- the other will be set to the system default value, and ultimately,
-- set both Idle and Interval to negative values if you want to leave them unchanged.
-- 
-- Note that Solaris and its derivatives do not support setting Interval to a non-negative value
-- and Count to a negative value, or vice-versa.
---@class net.KeepAliveConfig
local KeepAliveConfig = {}
net.KeepAliveConfig = KeepAliveConfig

---check Type "*net.KeepAliveConfig"
---@param value? any
---@return boolean
function KeepAliveConfig.Check(value) end

---create Go "net.KeepAliveConfig"
---@param value? any
---@return net.KeepAliveConfig|any "*net.KeepAliveConfig"
function KeepAliveConfig.New(value) end

---create Go "net.KeepAliveConfig"
---@param value? table|any
---@return net.KeepAliveConfig|any "*net.KeepAliveConfig"
function KeepAliveConfig.NewFromTable(value) end

---create Go "net.KeepAliveConfig"
---@param value? string|any
---@return net.KeepAliveConfig|any "*net.KeepAliveConfig"
function KeepAliveConfig.NewFromJson(value) end

---create Go "net.KeepAliveConfig"
---@param value? userdata|any
---@return net.KeepAliveConfig|any "*net.KeepAliveConfig"
function KeepAliveConfig.NewFromUserData(value) end

---Count
---int
-- Count is the maximum number of keep-alive probes that
-- can go unanswered before dropping a connection.
-- If zero, a default value of 9 is used.
---@type number|any
KeepAliveConfig.Count = nil

---Enable
---bool
-- If Enable is true, keep-alive probes are enabled.
---@type boolean|any
KeepAliveConfig.Enable = nil

---Idle
---time.Duration
-- Idle is the time that the connection must be idle before
-- the first keep-alive probe is sent.
-- If zero, a default value of 15 seconds is used.
---@type number|any
KeepAliveConfig.Idle = nil

---Interval
---time.Duration
-- Interval is the time between keep-alive probes.
-- If zero, a default value of 15 seconds is used.
---@type number|any
KeepAliveConfig.Interval = nil

-- ListenConfig contains options for listening to an address.
---@class net.ListenConfig
local ListenConfig = {}
net.ListenConfig = ListenConfig

---check Type "*net.ListenConfig"
---@param value? any
---@return boolean
function ListenConfig.Check(value) end

---create Go "net.ListenConfig"
---@param value? any
---@return net.ListenConfig|any "*net.ListenConfig"
function ListenConfig.New(value) end

---create Go "net.ListenConfig"
---@param value? table|any
---@return net.ListenConfig|any "*net.ListenConfig"
function ListenConfig.NewFromTable(value) end

---create Go "net.ListenConfig"
---@param value? string|any
---@return net.ListenConfig|any "*net.ListenConfig"
function ListenConfig.NewFromJson(value) end

---create Go "net.ListenConfig"
---@param value? userdata|any
---@return net.ListenConfig|any "*net.ListenConfig"
function ListenConfig.NewFromUserData(value) end

---Control
---func(string, string, syscall.RawConn) error
-- If Control is not nil, it is called after creating the network
-- connection but before binding it to the operating system.
-- 
-- Network and address parameters passed to Control function are not
-- necessarily the ones passed to Listen. Calling Listen with TCP networks
-- will cause the Control function to be called with "tcp4" or "tcp6",
-- UDP networks become "udp4" or "udp6", IP networks become "ip4" or "ip6",
-- and other known networks are passed as-is.
---@type function|any
ListenConfig.Control = nil

---KeepAlive
---time.Duration
-- KeepAlive specifies the keep-alive period for network
-- connections accepted by this listener.
-- 
-- KeepAlive is ignored if KeepAliveConfig.Enable is true.
-- 
-- If zero, keep-alive are enabled if supported by the protocol
-- and operating system. Network protocols or operating systems
-- that do not support keep-alive ignore this field.
-- If negative, keep-alive are disabled.
---@type number|any
ListenConfig.KeepAlive = nil

---KeepAliveConfig
---net.KeepAliveConfig
-- KeepAliveConfig specifies the keep-alive probe configuration
-- for an active network connection, when supported by the
-- protocol and operating system.
-- 
-- If KeepAliveConfig.Enable is true, keep-alive probes are enabled.
-- If KeepAliveConfig.Enable is false and KeepAlive is negative,
-- keep-alive probes are disabled.
---@type net.KeepAliveConfig|any
ListenConfig.KeepAliveConfig = nil


---Listen
---func(context.Context, string, string) (net.Listener, error)
-- Listen announces on the local network address.
-- 
-- See func Listen for a description of the network and address
-- parameters.
-- 
-- The ctx argument is used while resolving the address on which to listen;
-- it does not affect the returned Listener.
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param address string|any "string"
---@return net.Listener|any r1 "net.Listener"
---@return string|nil|any r2 "error"
function ListenConfig:Listen(ctx, network, address) end


---ListenPacket
---func(context.Context, string, string) (net.PacketConn, error)
-- ListenPacket announces on the local network address.
-- 
-- See func ListenPacket for a description of the network and address
-- parameters.
-- 
-- The ctx argument is used while resolving the address on which to listen;
-- it does not affect the returned Listener.
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param address string|any "string"
---@return net.PacketConn|any r1 "net.PacketConn"
---@return string|nil|any r2 "error"
function ListenConfig:ListenPacket(ctx, network, address) end


---MultipathTCP
---func() bool
-- MultipathTCP reports whether MPTCP will be used.
-- 
-- This method doesn't check if MPTCP is supported by the operating
-- system or not.
---@return boolean|any r1 "bool"
function ListenConfig:MultipathTCP() end


---SetMultipathTCP
---func(bool)
-- SetMultipathTCP directs the [Listen] method to use, or not use, MPTCP,
-- if supported by the operating system. This method overrides the
-- system default and the GODEBUG=multipathtcp=... setting if any.
-- 
-- If MPTCP is not available on the host or not supported by the client,
-- the Listen method will fall back to TCP.
---@param use boolean|any "bool"
function ListenConfig:SetMultipathTCP(use) end

-- A Listener is a generic network listener for stream-oriented protocols.
-- 
-- Multiple goroutines may invoke methods on a Listener simultaneously.
---@class net.Listener
local Listener = {}
net.Listener = Listener

---check Type "net.Listener"
---@param value? any
---@return boolean
function Listener.Check(value) end

---create Go "net.Listener"
---@param value? any
---@return net.Listener|any "net.Listener"
function Listener.New(value) end

---create Go "net.Listener"
---@param value? table|any
---@return net.Listener|any "net.Listener"
function Listener.NewFromTable(value) end

---create Go "net.Listener"
---@param value? string|any
---@return net.Listener|any "net.Listener"
function Listener.NewFromJson(value) end

---create Go "net.Listener"
---@param value? userdata|any
---@return net.Listener|any "net.Listener"
function Listener.NewFromUserData(value) end


---Accept
---func() (net.Conn, error)
-- Accept waits for and returns the next connection to the listener.
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function Listener:Accept() end


---Addr
---func() net.Addr
-- Addr returns the listener's network address.
---@return net.Addr|any r1 "net.Addr"
function Listener:Addr() end


---Close
---func() error
-- Close closes the listener.
-- Any blocked Accept operations will be unblocked and return errors.
---@return string|nil|any r1 "error"
function Listener:Close() end

-- An MX represents a single DNS MX record.
---@class net.MX
local MX = {}
net.MX = MX

---check Type "*net.MX"
---@param value? any
---@return boolean
function MX.Check(value) end

---create Go "net.MX"
---@param value? any
---@return net.MX|any "*net.MX"
function MX.New(value) end

---create Go "net.MX"
---@param value? table|any
---@return net.MX|any "*net.MX"
function MX.NewFromTable(value) end

---create Go "net.MX"
---@param value? string|any
---@return net.MX|any "*net.MX"
function MX.NewFromJson(value) end

---create Go "net.MX"
---@param value? userdata|any
---@return net.MX|any "*net.MX"
function MX.NewFromUserData(value) end

---Host
---string
---@type string|any
MX.Host = nil

---Pref
---uint16
---@type number|any
MX.Pref = nil

-- An NS represents a single DNS NS record.
---@class net.NS
local NS = {}
net.NS = NS

---check Type "*net.NS"
---@param value? any
---@return boolean
function NS.Check(value) end

---create Go "net.NS"
---@param value? any
---@return net.NS|any "*net.NS"
function NS.New(value) end

---create Go "net.NS"
---@param value? table|any
---@return net.NS|any "*net.NS"
function NS.NewFromTable(value) end

---create Go "net.NS"
---@param value? string|any
---@return net.NS|any "*net.NS"
function NS.NewFromJson(value) end

---create Go "net.NS"
---@param value? userdata|any
---@return net.NS|any "*net.NS"
function NS.NewFromUserData(value) end

---Host
---string
---@type string|any
NS.Host = nil

-- OpError is the error type usually returned by functions in the net
-- package. It describes the operation, network type, and address of
-- an error.
---@class net.OpError
local OpError = {}
net.OpError = OpError

---check Type "*net.OpError"
---@param value? any
---@return boolean
function OpError.Check(value) end

---create Go "net.OpError"
---@param value? any
---@return net.OpError|any "*net.OpError"
function OpError.New(value) end

---create Go "net.OpError"
---@param value? table|any
---@return net.OpError|any "*net.OpError"
function OpError.NewFromTable(value) end

---create Go "net.OpError"
---@param value? string|any
---@return net.OpError|any "*net.OpError"
function OpError.NewFromJson(value) end

---create Go "net.OpError"
---@param value? userdata|any
---@return net.OpError|any "*net.OpError"
function OpError.NewFromUserData(value) end

---Addr
---net.Addr
-- Addr is the network address for which this error occurred.
-- For local operations, like Listen or SetDeadline, Addr is
-- the address of the local endpoint being manipulated.
-- For operations involving a remote network connection, like
-- Dial, Read, or Write, Addr is the remote address of that
-- connection.
---@type net.Addr|any
OpError.Addr = nil

---Err
---error
-- Err is the error that occurred during the operation.
-- The Error method panics if the error is nil.
---@type string|nil|any
OpError.Err = nil

---Net
---string
-- Net is the network type on which this error occurred,
-- such as "tcp" or "udp6".
---@type string|any
OpError.Net = nil

---Op
---string
-- Op is the operation which caused the error, such as
-- "read" or "write".
---@type string|any
OpError.Op = nil

---Source
---net.Addr
-- For operations involving a remote network connection, like
-- Dial, Read, or Write, Source is the corresponding local
-- network address.
---@type net.Addr|any
OpError.Source = nil


---Error
---func() string
---@return string|any r1 "string"
function OpError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function OpError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function OpError:Timeout() end


---Unwrap
---func() error
---@return string|nil|any r1 "error"
function OpError:Unwrap() end

-- PacketConn is a generic packet-oriented network connection.
-- 
-- Multiple goroutines may invoke methods on a PacketConn simultaneously.
---@class net.PacketConn
local PacketConn = {}
net.PacketConn = PacketConn

---check Type "net.PacketConn"
---@param value? any
---@return boolean
function PacketConn.Check(value) end

---create Go "net.PacketConn"
---@param value? any
---@return net.PacketConn|any "net.PacketConn"
function PacketConn.New(value) end

---create Go "net.PacketConn"
---@param value? table|any
---@return net.PacketConn|any "net.PacketConn"
function PacketConn.NewFromTable(value) end

---create Go "net.PacketConn"
---@param value? string|any
---@return net.PacketConn|any "net.PacketConn"
function PacketConn.NewFromJson(value) end

---create Go "net.PacketConn"
---@param value? userdata|any
---@return net.PacketConn|any "net.PacketConn"
function PacketConn.NewFromUserData(value) end


---Close
---func() error
-- Close closes the connection.
-- Any blocked ReadFrom or WriteTo operations will be unblocked and return errors.
---@return string|nil|any r1 "error"
function PacketConn:Close() end


---LocalAddr
---func() net.Addr
-- LocalAddr returns the local network address, if known.
---@return net.Addr|any r1 "net.Addr"
function PacketConn:LocalAddr() end


---ReadFrom
---func([]byte) (int, net.Addr, error)
-- ReadFrom reads a packet from the connection,
-- copying the payload into p. It returns the number of
-- bytes copied into p and the return address that
-- was on the packet.
-- It returns the number of bytes read (0 <= n <= len(p))
-- and any error encountered. Callers should always process
-- the n > 0 bytes returned before considering the error err.
-- ReadFrom can be made to time out and return an error after a
-- fixed time limit; see SetDeadline and SetReadDeadline.
---@param p string|any "[]byte"
---@return number|any n "int"
---@return net.Addr|any addr "net.Addr"
---@return string|nil|any err "error"
function PacketConn:ReadFrom(p) end


---SetDeadline
---func(time.Time) error
-- SetDeadline sets the read and write deadlines associated
-- with the connection. It is equivalent to calling both
-- SetReadDeadline and SetWriteDeadline.
-- 
-- A deadline is an absolute time after which I/O operations
-- fail instead of blocking. The deadline applies to all future
-- and pending I/O, not just the immediately following call to
-- Read or Write. After a deadline has been exceeded, the
-- connection can be refreshed by setting a deadline in the future.
-- 
-- If the deadline is exceeded a call to Read or Write or to other
-- I/O methods will return an error that wraps os.ErrDeadlineExceeded.
-- This can be tested using errors.Is(err, os.ErrDeadlineExceeded).
-- The error's Timeout method will return true, but note that there
-- are other possible errors for which the Timeout method will
-- return true even if the deadline has not been exceeded.
-- 
-- An idle timeout can be implemented by repeatedly extending
-- the deadline after successful ReadFrom or WriteTo calls.
-- 
-- A zero value for t means I/O operations will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function PacketConn:SetDeadline(t) end


---SetReadDeadline
---func(time.Time) error
-- SetReadDeadline sets the deadline for future ReadFrom calls
-- and any currently-blocked ReadFrom call.
-- A zero value for t means ReadFrom will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function PacketConn:SetReadDeadline(t) end


---SetWriteDeadline
---func(time.Time) error
-- SetWriteDeadline sets the deadline for future WriteTo calls
-- and any currently-blocked WriteTo call.
-- Even if write times out, it may return n > 0, indicating that
-- some of the data was successfully written.
-- A zero value for t means WriteTo will not time out.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function PacketConn:SetWriteDeadline(t) end


---WriteTo
---func([]byte, net.Addr) (int, error)
-- WriteTo writes a packet with payload p to addr.
-- WriteTo can be made to time out and return an Error after a
-- fixed time limit; see SetDeadline and SetWriteDeadline.
-- On packet-oriented connections, write timeouts are rare.
---@param p string|any "[]byte"
---@param addr net.Addr|any "net.Addr"
---@return number|any n "int"
---@return string|nil|any err "error"
function PacketConn:WriteTo(p, addr) end

-- A ParseError is the error type of literal network address parsers.
---@class net.ParseError
local ParseError = {}
net.ParseError = ParseError

---check Type "*net.ParseError"
---@param value? any
---@return boolean
function ParseError.Check(value) end

---create Go "net.ParseError"
---@param value? any
---@return net.ParseError|any "*net.ParseError"
function ParseError.New(value) end

---create Go "net.ParseError"
---@param value? table|any
---@return net.ParseError|any "*net.ParseError"
function ParseError.NewFromTable(value) end

---create Go "net.ParseError"
---@param value? string|any
---@return net.ParseError|any "*net.ParseError"
function ParseError.NewFromJson(value) end

---create Go "net.ParseError"
---@param value? userdata|any
---@return net.ParseError|any "*net.ParseError"
function ParseError.NewFromUserData(value) end

---Text
---string
-- Text is the malformed text string.
---@type string|any
ParseError.Text = nil

---Type
---string
-- Type is the type of string that was expected, such as
-- "IP address", "CIDR address".
---@type string|any
ParseError.Type = nil


---Error
---func() string
---@return string|any r1 "string"
function ParseError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function ParseError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function ParseError:Timeout() end

-- A Resolver looks up names and numbers.
-- 
-- A nil *Resolver is equivalent to a zero Resolver.
---@class net.Resolver
local Resolver = {}
net.Resolver = Resolver

---check Type "*net.Resolver"
---@param value? any
---@return boolean
function Resolver.Check(value) end

---create Go "net.Resolver"
---@param value? any
---@return net.Resolver|any "*net.Resolver"
function Resolver.New(value) end

---create Go "net.Resolver"
---@param value? table|any
---@return net.Resolver|any "*net.Resolver"
function Resolver.NewFromTable(value) end

---create Go "net.Resolver"
---@param value? string|any
---@return net.Resolver|any "*net.Resolver"
function Resolver.NewFromJson(value) end

---create Go "net.Resolver"
---@param value? userdata|any
---@return net.Resolver|any "*net.Resolver"
function Resolver.NewFromUserData(value) end

---Dial
---func(context.Context, string, string) (net.Conn, error)
-- Dial optionally specifies an alternate dialer for use by
-- Go's built-in DNS resolver to make TCP and UDP connections
-- to DNS services. The host in the address parameter will
-- always be a literal IP address and not a host name, and the
-- port in the address parameter will be a literal port number
-- and not a service name.
-- If the Conn returned is also a PacketConn, sent and received DNS
-- messages must adhere to RFC 1035 section 4.2.1, "UDP usage".
-- Otherwise, DNS messages transmitted over Conn must adhere
-- to RFC 7766 section 5, "Transport Protocol Selection".
-- If nil, the default dialer is used.
---@type function|any
Resolver.Dial = nil

---PreferGo
---bool
-- PreferGo controls whether Go's built-in DNS resolver is preferred
-- on platforms where it's available. It is equivalent to setting
-- GODEBUG=netdns=go, but scoped to just this resolver.
---@type boolean|any
Resolver.PreferGo = nil

---StrictErrors
---bool
-- StrictErrors controls the behavior of temporary errors
-- (including timeout, socket errors, and SERVFAIL) when using
-- Go's built-in resolver. For a query composed of multiple
-- sub-queries (such as an A+AAAA address lookup, or walking the
-- DNS search list), this option causes such errors to abort the
-- whole query instead of returning a partial result. This is
-- not enabled by default because it may affect compatibility
-- with resolvers that process AAAA queries incorrectly.
---@type boolean|any
Resolver.StrictErrors = nil


---LookupAddr
---func(context.Context, string) ([]string, error)
-- LookupAddr performs a reverse lookup for the given address, returning a list
-- of names mapping to that address.
-- 
-- The returned names are validated to be properly formatted presentation-format
-- domain names. If the response contains invalid names, those records are filtered
-- out and an error will be returned alongside the remaining results, if any.
---@param ctx context.Context|any "context.Context"
---@param addr string|any "string"
---@return string[]|any r1 "[]string"
---@return string|nil|any r2 "error"
function Resolver:LookupAddr(ctx, addr) end


---LookupCNAME
---func(context.Context, string) (string, error)
-- LookupCNAME returns the canonical name for the given host.
-- Callers that do not care about the canonical name can call
-- [LookupHost] or [LookupIP] directly; both take care of resolving
-- the canonical name as part of the lookup.
-- 
-- A canonical name is the final name after following zero
-- or more CNAME records.
-- LookupCNAME does not return an error if host does not
-- contain DNS "CNAME" records, as long as host resolves to
-- address records.
-- 
-- The returned canonical name is validated to be a properly
-- formatted presentation-format domain name.
---@param ctx context.Context|any "context.Context"
---@param host string|any "string"
---@return string|any r1 "string"
---@return string|nil|any r2 "error"
function Resolver:LookupCNAME(ctx, host) end


---LookupHost
---func(context.Context, string) ([]string, error)
-- LookupHost looks up the given host using the local resolver.
-- It returns a slice of that host's addresses.
---@param ctx context.Context|any "context.Context"
---@param host string|any "string"
---@return string[]|any addrs "[]string"
---@return string|nil|any err "error"
function Resolver:LookupHost(ctx, host) end


---LookupIP
---func(context.Context, string, string) ([]net.IP, error)
-- LookupIP looks up host for the given network using the local resolver.
-- It returns a slice of that host's IP addresses of the type specified by
-- network.
-- network must be one of "ip", "ip4" or "ip6".
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param host string|any "string"
---@return net.IP[]|any r1 "[]net.IP"
---@return string|nil|any r2 "error"
function Resolver:LookupIP(ctx, network, host) end


---LookupIPAddr
---func(context.Context, string) ([]net.IPAddr, error)
-- LookupIPAddr looks up host using the local resolver.
-- It returns a slice of that host's IPv4 and IPv6 addresses.
---@param ctx context.Context|any "context.Context"
---@param host string|any "string"
---@return net.IPAddr[]|any r1 "[]net.IPAddr"
---@return string|nil|any r2 "error"
function Resolver:LookupIPAddr(ctx, host) end


---LookupMX
---func(context.Context, string) ([]*net.MX, error)
-- LookupMX returns the DNS MX records for the given domain name sorted by preference.
-- 
-- The returned mail server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
---@param ctx context.Context|any "context.Context"
---@param name string|any "string"
---@return net.MX[]|any r1 "[]*net.MX"
---@return string|nil|any r2 "error"
function Resolver:LookupMX(ctx, name) end


---LookupNS
---func(context.Context, string) ([]*net.NS, error)
-- LookupNS returns the DNS NS records for the given domain name.
-- 
-- The returned name server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
---@param ctx context.Context|any "context.Context"
---@param name string|any "string"
---@return net.NS[]|any r1 "[]*net.NS"
---@return string|nil|any r2 "error"
function Resolver:LookupNS(ctx, name) end


---LookupNetIP
---func(context.Context, string, string) ([]netip.Addr, error)
-- LookupNetIP looks up host using the local resolver.
-- It returns a slice of that host's IP addresses of the type specified by
-- network.
-- The network must be one of "ip", "ip4" or "ip6".
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param host string|any "string"
---@return netip.Addr[]|any r1 "[]netip.Addr"
---@return string|nil|any r2 "error"
function Resolver:LookupNetIP(ctx, network, host) end


---LookupPort
---func(context.Context, string, string) (int, error)
-- LookupPort looks up the port for the given network and service.
-- 
-- The network must be one of "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6" or "ip".
---@param ctx context.Context|any "context.Context"
---@param network string|any "string"
---@param service string|any "string"
---@return number|any port "int"
---@return string|nil|any err "error"
function Resolver:LookupPort(ctx, network, service) end


---LookupSRV
---func(context.Context, string, string, string) (string, []*net.SRV, error)
-- LookupSRV tries to resolve an [SRV] query of the given service,
-- protocol, and domain name. The proto is "tcp" or "udp".
-- The returned records are sorted by priority and randomized
-- by weight within a priority.
-- 
-- LookupSRV constructs the DNS name to look up following RFC 2782.
-- That is, it looks up _service._proto.name. To accommodate services
-- publishing SRV records under non-standard names, if both service
-- and proto are empty strings, LookupSRV looks up name directly.
-- 
-- The returned service names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
---@param ctx context.Context|any "context.Context"
---@param service string|any "string"
---@param proto string|any "string"
---@param name string|any "string"
---@return string|any r1 "string"
---@return net.SRV[]|any r2 "[]*net.SRV"
---@return string|nil|any r3 "error"
function Resolver:LookupSRV(ctx, service, proto, name) end


---LookupTXT
---func(context.Context, string) ([]string, error)
-- LookupTXT returns the DNS TXT records for the given domain name.
-- 
-- If a DNS TXT record holds multiple strings, they are concatenated as a
-- single string.
---@param ctx context.Context|any "context.Context"
---@param name string|any "string"
---@return string[]|any r1 "[]string"
---@return string|nil|any r2 "error"
function Resolver:LookupTXT(ctx, name) end

-- An SRV represents a single DNS SRV record.
---@class net.SRV
local SRV = {}
net.SRV = SRV

---check Type "*net.SRV"
---@param value? any
---@return boolean
function SRV.Check(value) end

---create Go "net.SRV"
---@param value? any
---@return net.SRV|any "*net.SRV"
function SRV.New(value) end

---create Go "net.SRV"
---@param value? table|any
---@return net.SRV|any "*net.SRV"
function SRV.NewFromTable(value) end

---create Go "net.SRV"
---@param value? string|any
---@return net.SRV|any "*net.SRV"
function SRV.NewFromJson(value) end

---create Go "net.SRV"
---@param value? userdata|any
---@return net.SRV|any "*net.SRV"
function SRV.NewFromUserData(value) end

---Port
---uint16
---@type number|any
SRV.Port = nil

---Priority
---uint16
---@type number|any
SRV.Priority = nil

---Target
---string
---@type string|any
SRV.Target = nil

---Weight
---uint16
---@type number|any
SRV.Weight = nil

-- TCPAddr represents the address of a TCP end point.
---@class net.TCPAddr
local TCPAddr = {}
net.TCPAddr = TCPAddr

---check Type "*net.TCPAddr"
---@param value? any
---@return boolean
function TCPAddr.Check(value) end

---create Go "net.TCPAddr"
---@param value? any
---@return net.TCPAddr|any "*net.TCPAddr"
function TCPAddr.New(value) end

---create Go "net.TCPAddr"
---@param value? table|any
---@return net.TCPAddr|any "*net.TCPAddr"
function TCPAddr.NewFromTable(value) end

---create Go "net.TCPAddr"
---@param value? string|any
---@return net.TCPAddr|any "*net.TCPAddr"
function TCPAddr.NewFromJson(value) end

---create Go "net.TCPAddr"
---@param value? userdata|any
---@return net.TCPAddr|any "*net.TCPAddr"
function TCPAddr.NewFromUserData(value) end

---IP
---net.IP
---@type net.IP|any
TCPAddr.IP = nil

---Port
---int
---@type number|any
TCPAddr.Port = nil

---Zone
---string
-- IPv6 scoped addressing zone
---@type string|any
TCPAddr.Zone = nil


---AddrPort
---func() netip.AddrPort
-- AddrPort returns the [TCPAddr] a as a [netip.AddrPort].
-- 
-- If a.Port does not fit in a uint16, it's silently truncated.
-- 
-- If a is nil, a zero value is returned.
---@return netip.AddrPort|any r1 "netip.AddrPort"
function TCPAddr:AddrPort() end


---Network
---func() string
-- Network returns the address's network name, "tcp".
---@return string|any r1 "string"
function TCPAddr:Network() end


---String
---func() string
---@return string|any r1 "string"
function TCPAddr:String() end

-- TCPConn is an implementation of the [Conn] interface for TCP network
-- connections.
---@class net.TCPConn
local TCPConn = {}
net.TCPConn = TCPConn

---check Type "*net.TCPConn"
---@param value? any
---@return boolean
function TCPConn.Check(value) end

---create Go "net.TCPConn"
---@param value? any
---@return net.TCPConn|any "*net.TCPConn"
function TCPConn.New(value) end

---create Go "net.TCPConn"
---@param value? table|any
---@return net.TCPConn|any "*net.TCPConn"
function TCPConn.NewFromTable(value) end

---create Go "net.TCPConn"
---@param value? string|any
---@return net.TCPConn|any "*net.TCPConn"
function TCPConn.NewFromJson(value) end

---create Go "net.TCPConn"
---@param value? userdata|any
---@return net.TCPConn|any "*net.TCPConn"
function TCPConn.NewFromUserData(value) end

---conn
---net.conn
---@type net.conn|any
TCPConn.conn = nil


---Close
---func() error
---@return string|nil|any r1 "error"
function TCPConn:Close() end


---CloseRead
---func() error
-- CloseRead shuts down the reading side of the TCP connection.
-- Most callers should just use Close.
---@return string|nil|any r1 "error"
function TCPConn:CloseRead() end


---CloseWrite
---func() error
-- CloseWrite shuts down the writing side of the TCP connection.
-- Most callers should just use Close.
---@return string|nil|any r1 "error"
function TCPConn:CloseWrite() end


---File
---func() (*os.File, error)
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function TCPConn:File() end


---LocalAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function TCPConn:LocalAddr() end


---MultipathTCP
---func() (bool, error)
-- MultipathTCP reports whether the ongoing connection is using MPTCP.
-- 
-- If Multipath TCP is not supported by the host, by the other peer or
-- intentionally / accidentally filtered out by a device in between, a
-- fallback to TCP will be done. This method does its best to check if
-- MPTCP is still being used or not.
-- 
-- On Linux, more conditions are verified on kernels >= v5.16, improving
-- the results.
---@return boolean|any r1 "bool"
---@return string|nil|any r2 "error"
function TCPConn:MultipathTCP() end


---Read
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function TCPConn:Read(b) end


---ReadFrom
---func(io.Reader) (int64, error)
-- ReadFrom implements the [io.ReaderFrom] ReadFrom method.
---@param r io.Reader|any "io.Reader"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function TCPConn:ReadFrom(r) end


---RemoteAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function TCPConn:RemoteAddr() end


---SetDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function TCPConn:SetDeadline(t) end


---SetKeepAlive
---func(bool) error
-- SetKeepAlive sets whether the operating system should send
-- keep-alive messages on the connection.
---@param keepalive boolean|any "bool"
---@return string|nil|any r1 "error"
function TCPConn:SetKeepAlive(keepalive) end


---SetKeepAliveConfig
---func(net.KeepAliveConfig) error
-- SetKeepAliveConfig configures keep-alive messages sent by the operating system.
---@param config net.KeepAliveConfig|any "net.KeepAliveConfig"
---@return string|nil|any r1 "error"
function TCPConn:SetKeepAliveConfig(config) end


---SetKeepAlivePeriod
---func(time.Duration) error
-- SetKeepAlivePeriod sets the duration the connection needs to
-- remain idle before TCP starts sending keepalive probes.
-- 
-- Note that calling this method on Windows prior to Windows 10 version 1709
-- will reset the KeepAliveInterval to the default system value, which is normally 1 second.
---@param d number|any "time.Duration"
---@return string|nil|any r1 "error"
function TCPConn:SetKeepAlivePeriod(d) end


---SetLinger
---func(int) error
-- SetLinger sets the behavior of Close on a connection which still
-- has data waiting to be sent or to be acknowledged.
-- 
-- If sec < 0 (the default), the operating system finishes sending the
-- data in the background.
-- 
-- If sec == 0, the operating system discards any unsent or
-- unacknowledged data.
-- 
-- If sec > 0, the data is sent in the background as with sec < 0.
-- On some operating systems including Linux, this may cause Close to block
-- until all data has been sent or discarded.
-- On some operating systems after sec seconds have elapsed any remaining
-- unsent data may be discarded.
---@param sec number|any "int"
---@return string|nil|any r1 "error"
function TCPConn:SetLinger(sec) end


---SetNoDelay
---func(bool) error
-- SetNoDelay controls whether the operating system should delay
-- packet transmission in hopes of sending fewer packets (Nagle's
-- algorithm).  The default is true (no delay), meaning that data is
-- sent as soon as possible after a Write.
---@param noDelay boolean|any "bool"
---@return string|nil|any r1 "error"
function TCPConn:SetNoDelay(noDelay) end


---SetReadBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function TCPConn:SetReadBuffer(bytes) end


---SetReadDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function TCPConn:SetReadDeadline(t) end


---SetWriteBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function TCPConn:SetWriteBuffer(bytes) end


---SetWriteDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function TCPConn:SetWriteDeadline(t) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function TCPConn:SyscallConn() end


---Write
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function TCPConn:Write(b) end


---WriteTo
---func(io.Writer) (int64, error)
-- WriteTo implements the io.WriterTo WriteTo method.
---@param w io.Writer|any "io.Writer"
---@return number|any r1 "int64"
---@return string|nil|any r2 "error"
function TCPConn:WriteTo(w) end

-- TCPListener is a TCP network listener. Clients should typically
-- use variables of type [Listener] instead of assuming TCP.
---@class net.TCPListener
local TCPListener = {}
net.TCPListener = TCPListener

---check Type "*net.TCPListener"
---@param value? any
---@return boolean
function TCPListener.Check(value) end

---create Go "net.TCPListener"
---@param value? any
---@return net.TCPListener|any "*net.TCPListener"
function TCPListener.New(value) end

---create Go "net.TCPListener"
---@param value? table|any
---@return net.TCPListener|any "*net.TCPListener"
function TCPListener.NewFromTable(value) end

---create Go "net.TCPListener"
---@param value? string|any
---@return net.TCPListener|any "*net.TCPListener"
function TCPListener.NewFromJson(value) end

---create Go "net.TCPListener"
---@param value? userdata|any
---@return net.TCPListener|any "*net.TCPListener"
function TCPListener.NewFromUserData(value) end


---Accept
---func() (net.Conn, error)
-- Accept implements the Accept method in the [Listener] interface; it
-- waits for the next call and returns a generic [Conn].
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function TCPListener:Accept() end


---AcceptTCP
---func() (*net.TCPConn, error)
-- AcceptTCP accepts the next incoming call and returns the new
-- connection.
---@return net.TCPConn|any r1 "*net.TCPConn"
---@return string|nil|any r2 "error"
function TCPListener:AcceptTCP() end


---Addr
---func() net.Addr
-- Addr returns the listener's network address, a [*TCPAddr].
-- The Addr returned is shared by all invocations of Addr, so
-- do not modify it.
---@return net.Addr|any r1 "net.Addr"
function TCPListener:Addr() end


---Close
---func() error
-- Close stops listening on the TCP address.
-- Already Accepted connections are not closed.
---@return string|nil|any r1 "error"
function TCPListener:Close() end


---File
---func() (*os.File, error)
-- File returns a copy of the underlying [os.File].
-- It is the caller's responsibility to close f when finished.
-- Closing l does not affect f, and closing f does not affect l.
-- 
-- The returned os.File's file descriptor is different from the
-- connection's. Attempting to change properties of the original
-- using this duplicate may or may not have the desired effect.
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function TCPListener:File() end


---SetDeadline
---func(time.Time) error
-- SetDeadline sets the deadline associated with the listener.
-- A zero time value disables the deadline.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function TCPListener:SetDeadline(t) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
-- 
-- The returned RawConn only supports calling Control. Read and
-- Write return an error.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function TCPListener:SyscallConn() end

-- UDPAddr represents the address of a UDP end point.
---@class net.UDPAddr
local UDPAddr = {}
net.UDPAddr = UDPAddr

---check Type "*net.UDPAddr"
---@param value? any
---@return boolean
function UDPAddr.Check(value) end

---create Go "net.UDPAddr"
---@param value? any
---@return net.UDPAddr|any "*net.UDPAddr"
function UDPAddr.New(value) end

---create Go "net.UDPAddr"
---@param value? table|any
---@return net.UDPAddr|any "*net.UDPAddr"
function UDPAddr.NewFromTable(value) end

---create Go "net.UDPAddr"
---@param value? string|any
---@return net.UDPAddr|any "*net.UDPAddr"
function UDPAddr.NewFromJson(value) end

---create Go "net.UDPAddr"
---@param value? userdata|any
---@return net.UDPAddr|any "*net.UDPAddr"
function UDPAddr.NewFromUserData(value) end

---IP
---net.IP
---@type net.IP|any
UDPAddr.IP = nil

---Port
---int
---@type number|any
UDPAddr.Port = nil

---Zone
---string
-- IPv6 scoped addressing zone
---@type string|any
UDPAddr.Zone = nil


---AddrPort
---func() netip.AddrPort
-- AddrPort returns the [UDPAddr] a as a [netip.AddrPort].
-- 
-- If a.Port does not fit in a uint16, it's silently truncated.
-- 
-- If a is nil, a zero value is returned.
---@return netip.AddrPort|any r1 "netip.AddrPort"
function UDPAddr:AddrPort() end


---Network
---func() string
-- Network returns the address's network name, "udp".
---@return string|any r1 "string"
function UDPAddr:Network() end


---String
---func() string
---@return string|any r1 "string"
function UDPAddr:String() end

-- UDPConn is the implementation of the [Conn] and [PacketConn] interfaces
-- for UDP network connections.
---@class net.UDPConn
local UDPConn = {}
net.UDPConn = UDPConn

---check Type "*net.UDPConn"
---@param value? any
---@return boolean
function UDPConn.Check(value) end

---create Go "net.UDPConn"
---@param value? any
---@return net.UDPConn|any "*net.UDPConn"
function UDPConn.New(value) end

---create Go "net.UDPConn"
---@param value? table|any
---@return net.UDPConn|any "*net.UDPConn"
function UDPConn.NewFromTable(value) end

---create Go "net.UDPConn"
---@param value? string|any
---@return net.UDPConn|any "*net.UDPConn"
function UDPConn.NewFromJson(value) end

---create Go "net.UDPConn"
---@param value? userdata|any
---@return net.UDPConn|any "*net.UDPConn"
function UDPConn.NewFromUserData(value) end

---conn
---net.conn
---@type net.conn|any
UDPConn.conn = nil


---Close
---func() error
---@return string|nil|any r1 "error"
function UDPConn:Close() end


---File
---func() (*os.File, error)
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function UDPConn:File() end


---LocalAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function UDPConn:LocalAddr() end


---Read
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UDPConn:Read(b) end


---ReadFrom
---func([]byte) (int, net.Addr, error)
-- ReadFrom implements the [PacketConn] ReadFrom method.
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return net.Addr|any r2 "net.Addr"
---@return string|nil|any r3 "error"
function UDPConn:ReadFrom(b) end


---ReadFromUDP
---func([]byte) (int, *net.UDPAddr, error)
-- ReadFromUDP acts like [UDPConn.ReadFrom] but returns a UDPAddr.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return net.UDPAddr|any addr "*net.UDPAddr"
---@return string|nil|any err "error"
function UDPConn:ReadFromUDP(b) end


---ReadFromUDPAddrPort
---func([]byte) (int, netip.AddrPort, error)
-- ReadFromUDPAddrPort acts like ReadFrom but returns a [netip.AddrPort].
-- 
-- If c is bound to an unspecified address, the returned
-- netip.AddrPort's address might be an IPv4-mapped IPv6 address.
-- Use [netip.Addr.Unmap] to get the address without the IPv6 prefix.
---@param b string|any "[]byte"
---@return number|any n "int"
---@return netip.AddrPort|any addr "netip.AddrPort"
---@return string|nil|any err "error"
function UDPConn:ReadFromUDPAddrPort(b) end


---ReadMsgUDP
---func([]byte, []byte) (int, int, int, *net.UDPAddr, error)
-- ReadMsgUDP reads a message from c, copying the payload into b and
-- the associated out-of-band data into oob. It returns the number of
-- bytes copied into b, the number of bytes copied into oob, the flags
-- that were set on the message and the source address of the message.
-- 
-- The packages [golang.org/x/net/ipv4] and [golang.org/x/net/ipv6] can be
-- used to manipulate IP-level socket options in oob.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@return number|any n "int"
---@return number|any oobn "int"
---@return number|any flags "int"
---@return net.UDPAddr|any addr "*net.UDPAddr"
---@return string|nil|any err "error"
function UDPConn:ReadMsgUDP(b, oob) end


---ReadMsgUDPAddrPort
---func([]byte, []byte) (int, int, int, netip.AddrPort, error)
-- ReadMsgUDPAddrPort is like [UDPConn.ReadMsgUDP] but returns an [netip.AddrPort] instead of a [UDPAddr].
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@return number|any n "int"
---@return number|any oobn "int"
---@return number|any flags "int"
---@return netip.AddrPort|any addr "netip.AddrPort"
---@return string|nil|any err "error"
function UDPConn:ReadMsgUDPAddrPort(b, oob) end


---RemoteAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function UDPConn:RemoteAddr() end


---SetDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UDPConn:SetDeadline(t) end


---SetReadBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function UDPConn:SetReadBuffer(bytes) end


---SetReadDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UDPConn:SetReadDeadline(t) end


---SetWriteBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function UDPConn:SetWriteBuffer(bytes) end


---SetWriteDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UDPConn:SetWriteDeadline(t) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function UDPConn:SyscallConn() end


---Write
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UDPConn:Write(b) end


---WriteMsgUDP
---func([]byte, []byte, *net.UDPAddr) (int, int, error)
-- WriteMsgUDP writes a message to addr via c if c isn't connected, or
-- to c's remote address if c is connected (in which case addr must be
-- nil). The payload is copied from b and the associated out-of-band
-- data is copied from oob. It returns the number of payload and
-- out-of-band bytes written.
-- 
-- The packages [golang.org/x/net/ipv4] and [golang.org/x/net/ipv6] can be
-- used to manipulate IP-level socket options in oob.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@param addr net.UDPAddr|any "*net.UDPAddr"
---@return number|any n "int"
---@return number|any oobn "int"
---@return string|nil|any err "error"
function UDPConn:WriteMsgUDP(b, oob, addr) end


---WriteMsgUDPAddrPort
---func([]byte, []byte, netip.AddrPort) (int, int, error)
-- WriteMsgUDPAddrPort is like [UDPConn.WriteMsgUDP] but takes a [netip.AddrPort] instead of a [UDPAddr].
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@param addr netip.AddrPort|any "netip.AddrPort"
---@return number|any n "int"
---@return number|any oobn "int"
---@return string|nil|any err "error"
function UDPConn:WriteMsgUDPAddrPort(b, oob, addr) end


---WriteTo
---func([]byte, net.Addr) (int, error)
-- WriteTo implements the [PacketConn] WriteTo method.
---@param b string|any "[]byte"
---@param addr net.Addr|any "net.Addr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UDPConn:WriteTo(b, addr) end


---WriteToUDP
---func([]byte, *net.UDPAddr) (int, error)
-- WriteToUDP acts like [UDPConn.WriteTo] but takes a [UDPAddr].
---@param b string|any "[]byte"
---@param addr net.UDPAddr|any "*net.UDPAddr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UDPConn:WriteToUDP(b, addr) end


---WriteToUDPAddrPort
---func([]byte, netip.AddrPort) (int, error)
-- WriteToUDPAddrPort acts like [UDPConn.WriteTo] but takes a [netip.AddrPort].
---@param b string|any "[]byte"
---@param addr netip.AddrPort|any "netip.AddrPort"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UDPConn:WriteToUDPAddrPort(b, addr) end

-- UnixAddr represents the address of a Unix domain socket end point.
---@class net.UnixAddr
local UnixAddr = {}
net.UnixAddr = UnixAddr

---check Type "*net.UnixAddr"
---@param value? any
---@return boolean
function UnixAddr.Check(value) end

---create Go "net.UnixAddr"
---@param value? any
---@return net.UnixAddr|any "*net.UnixAddr"
function UnixAddr.New(value) end

---create Go "net.UnixAddr"
---@param value? table|any
---@return net.UnixAddr|any "*net.UnixAddr"
function UnixAddr.NewFromTable(value) end

---create Go "net.UnixAddr"
---@param value? string|any
---@return net.UnixAddr|any "*net.UnixAddr"
function UnixAddr.NewFromJson(value) end

---create Go "net.UnixAddr"
---@param value? userdata|any
---@return net.UnixAddr|any "*net.UnixAddr"
function UnixAddr.NewFromUserData(value) end

---Name
---string
---@type string|any
UnixAddr.Name = nil

---Net
---string
---@type string|any
UnixAddr.Net = nil


---Network
---func() string
-- Network returns the address's network name, "unix", "unixgram" or
-- "unixpacket".
---@return string|any r1 "string"
function UnixAddr:Network() end


---String
---func() string
---@return string|any r1 "string"
function UnixAddr:String() end

-- UnixConn is an implementation of the [Conn] interface for connections
-- to Unix domain sockets.
---@class net.UnixConn
local UnixConn = {}
net.UnixConn = UnixConn

---check Type "*net.UnixConn"
---@param value? any
---@return boolean
function UnixConn.Check(value) end

---create Go "net.UnixConn"
---@param value? any
---@return net.UnixConn|any "*net.UnixConn"
function UnixConn.New(value) end

---create Go "net.UnixConn"
---@param value? table|any
---@return net.UnixConn|any "*net.UnixConn"
function UnixConn.NewFromTable(value) end

---create Go "net.UnixConn"
---@param value? string|any
---@return net.UnixConn|any "*net.UnixConn"
function UnixConn.NewFromJson(value) end

---create Go "net.UnixConn"
---@param value? userdata|any
---@return net.UnixConn|any "*net.UnixConn"
function UnixConn.NewFromUserData(value) end

---conn
---net.conn
---@type net.conn|any
UnixConn.conn = nil


---Close
---func() error
---@return string|nil|any r1 "error"
function UnixConn:Close() end


---CloseRead
---func() error
-- CloseRead shuts down the reading side of the Unix domain connection.
-- Most callers should just use Close.
---@return string|nil|any r1 "error"
function UnixConn:CloseRead() end


---CloseWrite
---func() error
-- CloseWrite shuts down the writing side of the Unix domain connection.
-- Most callers should just use Close.
---@return string|nil|any r1 "error"
function UnixConn:CloseWrite() end


---File
---func() (*os.File, error)
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function UnixConn:File() end


---LocalAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function UnixConn:LocalAddr() end


---Read
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UnixConn:Read(b) end


---ReadFrom
---func([]byte) (int, net.Addr, error)
-- ReadFrom implements the [PacketConn] ReadFrom method.
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return net.Addr|any r2 "net.Addr"
---@return string|nil|any r3 "error"
function UnixConn:ReadFrom(b) end


---ReadFromUnix
---func([]byte) (int, *net.UnixAddr, error)
-- ReadFromUnix acts like [UnixConn.ReadFrom] but returns a [UnixAddr].
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return net.UnixAddr|any r2 "*net.UnixAddr"
---@return string|nil|any r3 "error"
function UnixConn:ReadFromUnix(b) end


---ReadMsgUnix
---func([]byte, []byte) (int, int, int, *net.UnixAddr, error)
-- ReadMsgUnix reads a message from c, copying the payload into b and
-- the associated out-of-band data into oob. It returns the number of
-- bytes copied into b, the number of bytes copied into oob, the flags
-- that were set on the message and the source address of the message.
-- 
-- Note that if len(b) == 0 and len(oob) > 0, this function will still
-- read (and discard) 1 byte from the connection.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@return number|any n "int"
---@return number|any oobn "int"
---@return number|any flags "int"
---@return net.UnixAddr|any addr "*net.UnixAddr"
---@return string|nil|any err "error"
function UnixConn:ReadMsgUnix(b, oob) end


---RemoteAddr
---func() net.Addr
---@return net.Addr|any r1 "net.Addr"
function UnixConn:RemoteAddr() end


---SetDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UnixConn:SetDeadline(t) end


---SetReadBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function UnixConn:SetReadBuffer(bytes) end


---SetReadDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UnixConn:SetReadDeadline(t) end


---SetWriteBuffer
---func(int) error
---@param bytes number|any "int"
---@return string|nil|any r1 "error"
function UnixConn:SetWriteBuffer(bytes) end


---SetWriteDeadline
---func(time.Time) error
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UnixConn:SetWriteDeadline(t) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function UnixConn:SyscallConn() end


---Write
---func([]byte) (int, error)
---@param b string|any "[]byte"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UnixConn:Write(b) end


---WriteMsgUnix
---func([]byte, []byte, *net.UnixAddr) (int, int, error)
-- WriteMsgUnix writes a message to addr via c, copying the payload
-- from b and the associated out-of-band data from oob. It returns the
-- number of payload and out-of-band bytes written.
-- 
-- Note that if len(b) == 0 and len(oob) > 0, this function will still
-- write 1 byte to the connection.
---@param b string|any "[]byte"
---@param oob string|any "[]byte"
---@param addr net.UnixAddr|any "*net.UnixAddr"
---@return number|any n "int"
---@return number|any oobn "int"
---@return string|nil|any err "error"
function UnixConn:WriteMsgUnix(b, oob, addr) end


---WriteTo
---func([]byte, net.Addr) (int, error)
-- WriteTo implements the [PacketConn] WriteTo method.
---@param b string|any "[]byte"
---@param addr net.Addr|any "net.Addr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UnixConn:WriteTo(b, addr) end


---WriteToUnix
---func([]byte, *net.UnixAddr) (int, error)
-- WriteToUnix acts like [UnixConn.WriteTo] but takes a [UnixAddr].
---@param b string|any "[]byte"
---@param addr net.UnixAddr|any "*net.UnixAddr"
---@return number|any r1 "int"
---@return string|nil|any r2 "error"
function UnixConn:WriteToUnix(b, addr) end

-- UnixListener is a Unix domain socket listener. Clients should
-- typically use variables of type [Listener] instead of assuming Unix
-- domain sockets.
---@class net.UnixListener
local UnixListener = {}
net.UnixListener = UnixListener

---check Type "*net.UnixListener"
---@param value? any
---@return boolean
function UnixListener.Check(value) end

---create Go "net.UnixListener"
---@param value? any
---@return net.UnixListener|any "*net.UnixListener"
function UnixListener.New(value) end

---create Go "net.UnixListener"
---@param value? table|any
---@return net.UnixListener|any "*net.UnixListener"
function UnixListener.NewFromTable(value) end

---create Go "net.UnixListener"
---@param value? string|any
---@return net.UnixListener|any "*net.UnixListener"
function UnixListener.NewFromJson(value) end

---create Go "net.UnixListener"
---@param value? userdata|any
---@return net.UnixListener|any "*net.UnixListener"
function UnixListener.NewFromUserData(value) end


---Accept
---func() (net.Conn, error)
-- Accept implements the Accept method in the [Listener] interface.
-- Returned connections will be of type [*UnixConn].
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function UnixListener:Accept() end


---AcceptUnix
---func() (*net.UnixConn, error)
-- AcceptUnix accepts the next incoming call and returns the new
-- connection.
---@return net.UnixConn|any r1 "*net.UnixConn"
---@return string|nil|any r2 "error"
function UnixListener:AcceptUnix() end


---Addr
---func() net.Addr
-- Addr returns the listener's network address.
-- The Addr returned is shared by all invocations of Addr, so
-- do not modify it.
---@return net.Addr|any r1 "net.Addr"
function UnixListener:Addr() end


---Close
---func() error
-- Close stops listening on the Unix address. Already accepted
-- connections are not closed.
---@return string|nil|any r1 "error"
function UnixListener:Close() end


---File
---func() (*os.File, error)
-- File returns a copy of the underlying [os.File].
-- It is the caller's responsibility to close f when finished.
-- Closing l does not affect f, and closing f does not affect l.
-- 
-- The returned os.File's file descriptor is different from the
-- connection's. Attempting to change properties of the original
-- using this duplicate may or may not have the desired effect.
---@return os.File|any f "*os.File"
---@return string|nil|any err "error"
function UnixListener:File() end


---SetDeadline
---func(time.Time) error
-- SetDeadline sets the deadline associated with the listener.
-- A zero time value disables the deadline.
---@param t time.Time|any "time.Time"
---@return string|nil|any r1 "error"
function UnixListener:SetDeadline(t) end


---SetUnlinkOnClose
---func(bool)
-- SetUnlinkOnClose sets whether the underlying socket file should be removed
-- from the file system when the listener is closed.
-- 
-- The default behavior is to unlink the socket file only when package net created it.
-- That is, when the listener and the underlying socket file were created by a call to
-- Listen or ListenUnix, then by default closing the listener will remove the socket file.
-- but if the listener was created by a call to FileListener to use an already existing
-- socket file, then by default closing the listener will not remove the socket file.
---@param unlink boolean|any "bool"
function UnixListener:SetUnlinkOnClose(unlink) end


---SyscallConn
---func() (syscall.RawConn, error)
-- SyscallConn returns a raw network connection.
-- This implements the [syscall.Conn] interface.
-- 
-- The returned RawConn only supports calling Control. Read and
-- Write return an error.
---@return syscall.RawConn|any r1 "syscall.RawConn"
---@return string|nil|any r2 "error"
function UnixListener:SyscallConn() end


---@class net.UnknownNetworkError
local UnknownNetworkError = {}
net.UnknownNetworkError = UnknownNetworkError

---check Type "*net.UnknownNetworkError"
---@param value? any
---@return boolean
function UnknownNetworkError.Check(value) end

---create Go "net.UnknownNetworkError"
---@param value? any
---@return net.UnknownNetworkError|any "*net.UnknownNetworkError"
function UnknownNetworkError.New(value) end

---create Go "net.UnknownNetworkError"
---@param value? table|any
---@return net.UnknownNetworkError|any "*net.UnknownNetworkError"
function UnknownNetworkError.NewFromTable(value) end

---create Go "net.UnknownNetworkError"
---@param value? string|any
---@return net.UnknownNetworkError|any "*net.UnknownNetworkError"
function UnknownNetworkError.NewFromJson(value) end

---create Go "net.UnknownNetworkError"
---@param value? userdata|any
---@return net.UnknownNetworkError|any "*net.UnknownNetworkError"
function UnknownNetworkError.NewFromUserData(value) end


---Error
---func() string
---@return string|any r1 "string"
function UnknownNetworkError:Error() end


---Temporary
---func() bool
---@return boolean|any r1 "bool"
function UnknownNetworkError:Temporary() end


---Timeout
---func() bool
---@return boolean|any r1 "bool"
function UnknownNetworkError:Timeout() end


-- CIDRMask returns an [IPMask] consisting of 'ones' 1 bits
-- followed by 0s up to a total length of 'bits' bits.
-- For a mask of this form, CIDRMask is the inverse of [IPMask.Size].

---CIDRMask
---func(int, int) net.IPMask
-- CIDRMask returns an [IPMask] consisting of 'ones' 1 bits
-- followed by 0s up to a total length of 'bits' bits.
-- For a mask of this form, CIDRMask is the inverse of [IPMask.Size].
---@param ones number|any "int"
---@param bits number|any "int"
---@return net.IPMask|any r1 "net.IPMask"
function net.CIDRMask(ones, bits) end


-- Dial connects to the address on the named network.
-- 
-- Known networks are "tcp", "tcp4" (IPv4-only), "tcp6" (IPv6-only),
-- "udp", "udp4" (IPv4-only), "udp6" (IPv6-only), "ip", "ip4"
-- (IPv4-only), "ip6" (IPv6-only), "unix", "unixgram" and
-- "unixpacket".
-- 
-- For TCP and UDP networks, the address has the form "host:port".
-- The host must be a literal IP address, or a host name that can be
-- resolved to IP addresses.
-- The port must be a literal port number or a service name.
-- If the host is a literal IPv6 address it must be enclosed in square
-- brackets, as in "[2001:db8::1]:80" or "[fe80::1%zone]:80".
-- The zone specifies the scope of the literal IPv6 address as defined
-- in RFC 4007.
-- The functions [JoinHostPort] and [SplitHostPort] manipulate a pair of
-- host and port in this form.
-- When using TCP, and the host resolves to multiple IP addresses,
-- Dial will try each IP address in order until one succeeds.
-- 
-- Examples:
-- 
-- 	Dial("tcp", "golang.org:http")
-- 	Dial("tcp", "192.0.2.1:http")
-- 	Dial("tcp", "198.51.100.1:80")
-- 	Dial("udp", "[2001:db8::1]:domain")
-- 	Dial("udp", "[fe80::1%lo0]:53")
-- 	Dial("tcp", ":80")
-- 
-- For IP networks, the network must be "ip", "ip4" or "ip6" followed
-- by a colon and a literal protocol number or a protocol name, and
-- the address has the form "host". The host must be a literal IP
-- address or a literal IPv6 address with zone.
-- It depends on each operating system how the operating system
-- behaves with a non-well known protocol number such as "0" or "255".
-- 
-- Examples:
-- 
-- 	Dial("ip4:1", "192.0.2.1")
-- 	Dial("ip6:ipv6-icmp", "2001:db8::1")
-- 	Dial("ip6:58", "fe80::1%lo0")
-- 
-- For TCP, UDP and IP networks, if the host is empty or a literal
-- unspecified IP address, as in ":80", "0.0.0.0:80" or "[::]:80" for
-- TCP and UDP, "", "0.0.0.0" or "::" for IP, the local system is
-- assumed.
-- 
-- For Unix networks, the address must be a file system path.

---Dial
---func(string, string) (net.Conn, error)
-- Dial connects to the address on the named network.
-- 
-- Known networks are "tcp", "tcp4" (IPv4-only), "tcp6" (IPv6-only),
-- "udp", "udp4" (IPv4-only), "udp6" (IPv6-only), "ip", "ip4"
-- (IPv4-only), "ip6" (IPv6-only), "unix", "unixgram" and
-- "unixpacket".
-- 
-- For TCP and UDP networks, the address has the form "host:port".
-- The host must be a literal IP address, or a host name that can be
-- resolved to IP addresses.
-- The port must be a literal port number or a service name.
-- If the host is a literal IPv6 address it must be enclosed in square
-- brackets, as in "[2001:db8::1]:80" or "[fe80::1%zone]:80".
-- The zone specifies the scope of the literal IPv6 address as defined
-- in RFC 4007.
-- The functions [JoinHostPort] and [SplitHostPort] manipulate a pair of
-- host and port in this form.
-- When using TCP, and the host resolves to multiple IP addresses,
-- Dial will try each IP address in order until one succeeds.
-- 
-- Examples:
-- 
-- 	Dial("tcp", "golang.org:http")
-- 	Dial("tcp", "192.0.2.1:http")
-- 	Dial("tcp", "198.51.100.1:80")
-- 	Dial("udp", "[2001:db8::1]:domain")
-- 	Dial("udp", "[fe80::1%lo0]:53")
-- 	Dial("tcp", ":80")
-- 
-- For IP networks, the network must be "ip", "ip4" or "ip6" followed
-- by a colon and a literal protocol number or a protocol name, and
-- the address has the form "host". The host must be a literal IP
-- address or a literal IPv6 address with zone.
-- It depends on each operating system how the operating system
-- behaves with a non-well known protocol number such as "0" or "255".
-- 
-- Examples:
-- 
-- 	Dial("ip4:1", "192.0.2.1")
-- 	Dial("ip6:ipv6-icmp", "2001:db8::1")
-- 	Dial("ip6:58", "fe80::1%lo0")
-- 
-- For TCP, UDP and IP networks, if the host is empty or a literal
-- unspecified IP address, as in ":80", "0.0.0.0:80" or "[::]:80" for
-- TCP and UDP, "", "0.0.0.0" or "::" for IP, the local system is
-- assumed.
-- 
-- For Unix networks, the address must be a file system path.
---@param network string|any "string"
---@param address string|any "string"
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function net.Dial(network, address) end


-- DialIP acts like [Dial] for IP networks.
-- 
-- The network must be an IP network name; see func Dial for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.

---DialIP
---func(string, *net.IPAddr, *net.IPAddr) (*net.IPConn, error)
-- DialIP acts like [Dial] for IP networks.
-- 
-- The network must be an IP network name; see func Dial for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.
---@param network string|any "string"
---@param laddr net.IPAddr|any "*net.IPAddr"
---@param raddr net.IPAddr|any "*net.IPAddr"
---@return net.IPConn|any r1 "*net.IPConn"
---@return string|nil|any r2 "error"
function net.DialIP(network, laddr, raddr) end


-- DialTCP acts like [Dial] for TCP networks.
-- 
-- The network must be a TCP network name; see func Dial for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.

---DialTCP
---func(string, *net.TCPAddr, *net.TCPAddr) (*net.TCPConn, error)
-- DialTCP acts like [Dial] for TCP networks.
-- 
-- The network must be a TCP network name; see func Dial for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.
---@param network string|any "string"
---@param laddr net.TCPAddr|any "*net.TCPAddr"
---@param raddr net.TCPAddr|any "*net.TCPAddr"
---@return net.TCPConn|any r1 "*net.TCPConn"
---@return string|nil|any r2 "error"
function net.DialTCP(network, laddr, raddr) end


-- DialTimeout acts like [Dial] but takes a timeout.
-- 
-- The timeout includes name resolution, if required.
-- When using TCP, and the host in the address parameter resolves to
-- multiple IP addresses, the timeout is spread over each consecutive
-- dial, such that each is given an appropriate fraction of the time
-- to connect.
-- 
-- See func Dial for a description of the network and address
-- parameters.

---DialTimeout
---func(string, string, time.Duration) (net.Conn, error)
-- DialTimeout acts like [Dial] but takes a timeout.
-- 
-- The timeout includes name resolution, if required.
-- When using TCP, and the host in the address parameter resolves to
-- multiple IP addresses, the timeout is spread over each consecutive
-- dial, such that each is given an appropriate fraction of the time
-- to connect.
-- 
-- See func Dial for a description of the network and address
-- parameters.
---@param network string|any "string"
---@param address string|any "string"
---@param timeout number|any "time.Duration"
---@return net.Conn|any r1 "net.Conn"
---@return string|nil|any r2 "error"
function net.DialTimeout(network, address, timeout) end


-- DialUDP acts like [Dial] for UDP networks.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.

---DialUDP
---func(string, *net.UDPAddr, *net.UDPAddr) (*net.UDPConn, error)
-- DialUDP acts like [Dial] for UDP networks.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- If laddr is nil, a local address is automatically chosen.
-- If the IP field of raddr is nil or an unspecified IP address, the
-- local system is assumed.
---@param network string|any "string"
---@param laddr net.UDPAddr|any "*net.UDPAddr"
---@param raddr net.UDPAddr|any "*net.UDPAddr"
---@return net.UDPConn|any r1 "*net.UDPConn"
---@return string|nil|any r2 "error"
function net.DialUDP(network, laddr, raddr) end


-- DialUnix acts like [Dial] for Unix networks.
-- 
-- The network must be a Unix network name; see func Dial for details.
-- 
-- If laddr is non-nil, it is used as the local address for the
-- connection.

---DialUnix
---func(string, *net.UnixAddr, *net.UnixAddr) (*net.UnixConn, error)
-- DialUnix acts like [Dial] for Unix networks.
-- 
-- The network must be a Unix network name; see func Dial for details.
-- 
-- If laddr is non-nil, it is used as the local address for the
-- connection.
---@param network string|any "string"
---@param laddr net.UnixAddr|any "*net.UnixAddr"
---@param raddr net.UnixAddr|any "*net.UnixAddr"
---@return net.UnixConn|any r1 "*net.UnixConn"
---@return string|nil|any r2 "error"
function net.DialUnix(network, laddr, raddr) end


-- FileConn returns a copy of the network connection corresponding to
-- the open file f.
-- It is the caller's responsibility to close f when finished.
-- Closing c does not affect f, and closing f does not affect c.

---FileConn
---func(*os.File) (net.Conn, error)
-- FileConn returns a copy of the network connection corresponding to
-- the open file f.
-- It is the caller's responsibility to close f when finished.
-- Closing c does not affect f, and closing f does not affect c.
---@param f os.File|any "*os.File"
---@return net.Conn|any c "net.Conn"
---@return string|nil|any err "error"
function net.FileConn(f) end


-- FileListener returns a copy of the network listener corresponding
-- to the open file f.
-- It is the caller's responsibility to close ln when finished.
-- Closing ln does not affect f, and closing f does not affect ln.

---FileListener
---func(*os.File) (net.Listener, error)
-- FileListener returns a copy of the network listener corresponding
-- to the open file f.
-- It is the caller's responsibility to close ln when finished.
-- Closing ln does not affect f, and closing f does not affect ln.
---@param f os.File|any "*os.File"
---@return net.Listener|any ln "net.Listener"
---@return string|nil|any err "error"
function net.FileListener(f) end


-- FilePacketConn returns a copy of the packet network connection
-- corresponding to the open file f.
-- It is the caller's responsibility to close f when finished.
-- Closing c does not affect f, and closing f does not affect c.

---FilePacketConn
---func(*os.File) (net.PacketConn, error)
-- FilePacketConn returns a copy of the packet network connection
-- corresponding to the open file f.
-- It is the caller's responsibility to close f when finished.
-- Closing c does not affect f, and closing f does not affect c.
---@param f os.File|any "*os.File"
---@return net.PacketConn|any c "net.PacketConn"
---@return string|nil|any err "error"
function net.FilePacketConn(f) end


-- IPv4 returns the IP address (in 16-byte form) of the
-- IPv4 address a.b.c.d.

---IPv4
---func(byte, byte, byte, byte) net.IP
-- IPv4 returns the IP address (in 16-byte form) of the
-- IPv4 address a.b.c.d.
---@param a number|any "byte"
---@param b number|any "byte"
---@param c number|any "byte"
---@param d number|any "byte"
---@return net.IP|any r1 "net.IP"
function net.IPv4(a, b, c, d) end


-- IPv4Mask returns the IP mask (in 4-byte form) of the
-- IPv4 mask a.b.c.d.

---IPv4Mask
---func(byte, byte, byte, byte) net.IPMask
-- IPv4Mask returns the IP mask (in 4-byte form) of the
-- IPv4 mask a.b.c.d.
---@param a number|any "byte"
---@param b number|any "byte"
---@param c number|any "byte"
---@param d number|any "byte"
---@return net.IPMask|any r1 "net.IPMask"
function net.IPv4Mask(a, b, c, d) end


-- InterfaceAddrs returns a list of the system's unicast interface
-- addresses.
-- 
-- The returned list does not identify the associated interface; use
-- Interfaces and [Interface.Addrs] for more detail.

---InterfaceAddrs
---func() ([]net.Addr, error)
-- InterfaceAddrs returns a list of the system's unicast interface
-- addresses.
-- 
-- The returned list does not identify the associated interface; use
-- Interfaces and [Interface.Addrs] for more detail.
---@return net.Addr[]|any r1 "[]net.Addr"
---@return string|nil|any r2 "error"
function net.InterfaceAddrs() end


-- InterfaceByIndex returns the interface specified by index.
-- 
-- On Solaris, it returns one of the logical network interfaces
-- sharing the logical data link; for more precision use
-- [InterfaceByName].

---InterfaceByIndex
---func(int) (*net.Interface, error)
-- InterfaceByIndex returns the interface specified by index.
-- 
-- On Solaris, it returns one of the logical network interfaces
-- sharing the logical data link; for more precision use
-- [InterfaceByName].
---@param index number|any "int"
---@return net.Interface|any r1 "*net.Interface"
---@return string|nil|any r2 "error"
function net.InterfaceByIndex(index) end


-- InterfaceByName returns the interface specified by name.

---InterfaceByName
---func(string) (*net.Interface, error)
-- InterfaceByName returns the interface specified by name.
---@param name string|any "string"
---@return net.Interface|any r1 "*net.Interface"
---@return string|nil|any r2 "error"
function net.InterfaceByName(name) end


-- Interfaces returns a list of the system's network interfaces.

---Interfaces
---func() ([]net.Interface, error)
-- Interfaces returns a list of the system's network interfaces.
---@return net.Interface[]|any r1 "[]net.Interface"
---@return string|nil|any r2 "error"
function net.Interfaces() end


-- JoinHostPort combines host and port into a network address of the
-- form "host:port". If host contains a colon, as found in literal
-- IPv6 addresses, then JoinHostPort returns "[host]:port".
-- 
-- See func Dial for a description of the host and port parameters.

---JoinHostPort
---func(string, string) string
-- JoinHostPort combines host and port into a network address of the
-- form "host:port". If host contains a colon, as found in literal
-- IPv6 addresses, then JoinHostPort returns "[host]:port".
-- 
-- See func Dial for a description of the host and port parameters.
---@param host string|any "string"
---@param port string|any "string"
---@return string|any r1 "string"
function net.JoinHostPort(host, port) end


-- Listen announces on the local network address.
-- 
-- The network must be "tcp", "tcp4", "tcp6", "unix" or "unixpacket".
-- 
-- For TCP networks, if the host in the address parameter is empty or
-- a literal unspecified IP address, Listen listens on all available
-- unicast and anycast IP addresses of the local system.
-- To only use IPv4, use network "tcp4".
-- The address can use a host name, but this is not recommended,
-- because it will create a listener for at most one of the host's IP
-- addresses.
-- If the port in the address parameter is empty or "0", as in
-- "127.0.0.1:" or "[::1]:0", a port number is automatically chosen.
-- The [Addr] method of [Listener] can be used to discover the chosen
-- port.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
-- 
-- Listen uses context.Background internally; to specify the context, use
-- [ListenConfig.Listen].

---Listen
---func(string, string) (net.Listener, error)
-- Listen announces on the local network address.
-- 
-- The network must be "tcp", "tcp4", "tcp6", "unix" or "unixpacket".
-- 
-- For TCP networks, if the host in the address parameter is empty or
-- a literal unspecified IP address, Listen listens on all available
-- unicast and anycast IP addresses of the local system.
-- To only use IPv4, use network "tcp4".
-- The address can use a host name, but this is not recommended,
-- because it will create a listener for at most one of the host's IP
-- addresses.
-- If the port in the address parameter is empty or "0", as in
-- "127.0.0.1:" or "[::1]:0", a port number is automatically chosen.
-- The [Addr] method of [Listener] can be used to discover the chosen
-- port.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
-- 
-- Listen uses context.Background internally; to specify the context, use
-- [ListenConfig.Listen].
---@param network string|any "string"
---@param address string|any "string"
---@return net.Listener|any r1 "net.Listener"
---@return string|nil|any r2 "error"
function net.Listen(network, address) end


-- ListenIP acts like [ListenPacket] for IP networks.
-- 
-- The network must be an IP network name; see func Dial for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenIP listens on all available IP addresses of the local system
-- except multicast IP addresses.

---ListenIP
---func(string, *net.IPAddr) (*net.IPConn, error)
-- ListenIP acts like [ListenPacket] for IP networks.
-- 
-- The network must be an IP network name; see func Dial for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenIP listens on all available IP addresses of the local system
-- except multicast IP addresses.
---@param network string|any "string"
---@param laddr net.IPAddr|any "*net.IPAddr"
---@return net.IPConn|any r1 "*net.IPConn"
---@return string|nil|any r2 "error"
function net.ListenIP(network, laddr) end


-- ListenMulticastUDP acts like [ListenPacket] for UDP networks but
-- takes a group address on a specific network interface.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- ListenMulticastUDP listens on all available IP addresses of the
-- local system including the group, multicast IP address.
-- If ifi is nil, ListenMulticastUDP uses the system-assigned
-- multicast interface, although this is not recommended because the
-- assignment depends on platforms and sometimes it might require
-- routing configuration.
-- If the Port field of gaddr is 0, a port number is automatically
-- chosen.
-- 
-- ListenMulticastUDP is just for convenience of simple, small
-- applications. There are [golang.org/x/net/ipv4] and
-- [golang.org/x/net/ipv6] packages for general purpose uses.
-- 
-- Note that ListenMulticastUDP will set the IP_MULTICAST_LOOP socket option
-- to 0 under IPPROTO_IP, to disable loopback of multicast packets.

---ListenMulticastUDP
---func(string, *net.Interface, *net.UDPAddr) (*net.UDPConn, error)
-- ListenMulticastUDP acts like [ListenPacket] for UDP networks but
-- takes a group address on a specific network interface.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- ListenMulticastUDP listens on all available IP addresses of the
-- local system including the group, multicast IP address.
-- If ifi is nil, ListenMulticastUDP uses the system-assigned
-- multicast interface, although this is not recommended because the
-- assignment depends on platforms and sometimes it might require
-- routing configuration.
-- If the Port field of gaddr is 0, a port number is automatically
-- chosen.
-- 
-- ListenMulticastUDP is just for convenience of simple, small
-- applications. There are [golang.org/x/net/ipv4] and
-- [golang.org/x/net/ipv6] packages for general purpose uses.
-- 
-- Note that ListenMulticastUDP will set the IP_MULTICAST_LOOP socket option
-- to 0 under IPPROTO_IP, to disable loopback of multicast packets.
---@param network string|any "string"
---@param ifi net.Interface|any "*net.Interface"
---@param gaddr net.UDPAddr|any "*net.UDPAddr"
---@return net.UDPConn|any r1 "*net.UDPConn"
---@return string|nil|any r2 "error"
function net.ListenMulticastUDP(network, ifi, gaddr) end


-- ListenPacket announces on the local network address.
-- 
-- The network must be "udp", "udp4", "udp6", "unixgram", or an IP
-- transport. The IP transports are "ip", "ip4", or "ip6" followed by
-- a colon and a literal protocol number or a protocol name, as in
-- "ip:1" or "ip:icmp".
-- 
-- For UDP and IP networks, if the host in the address parameter is
-- empty or a literal unspecified IP address, ListenPacket listens on
-- all available IP addresses of the local system except multicast IP
-- addresses.
-- To only use IPv4, use network "udp4" or "ip4:proto".
-- The address can use a host name, but this is not recommended,
-- because it will create a listener for at most one of the host's IP
-- addresses.
-- If the port in the address parameter is empty or "0", as in
-- "127.0.0.1:" or "[::1]:0", a port number is automatically chosen.
-- The LocalAddr method of [PacketConn] can be used to discover the
-- chosen port.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
-- 
-- ListenPacket uses context.Background internally; to specify the context, use
-- [ListenConfig.ListenPacket].

---ListenPacket
---func(string, string) (net.PacketConn, error)
-- ListenPacket announces on the local network address.
-- 
-- The network must be "udp", "udp4", "udp6", "unixgram", or an IP
-- transport. The IP transports are "ip", "ip4", or "ip6" followed by
-- a colon and a literal protocol number or a protocol name, as in
-- "ip:1" or "ip:icmp".
-- 
-- For UDP and IP networks, if the host in the address parameter is
-- empty or a literal unspecified IP address, ListenPacket listens on
-- all available IP addresses of the local system except multicast IP
-- addresses.
-- To only use IPv4, use network "udp4" or "ip4:proto".
-- The address can use a host name, but this is not recommended,
-- because it will create a listener for at most one of the host's IP
-- addresses.
-- If the port in the address parameter is empty or "0", as in
-- "127.0.0.1:" or "[::1]:0", a port number is automatically chosen.
-- The LocalAddr method of [PacketConn] can be used to discover the
-- chosen port.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
-- 
-- ListenPacket uses context.Background internally; to specify the context, use
-- [ListenConfig.ListenPacket].
---@param network string|any "string"
---@param address string|any "string"
---@return net.PacketConn|any r1 "net.PacketConn"
---@return string|nil|any r2 "error"
function net.ListenPacket(network, address) end


-- ListenTCP acts like [Listen] for TCP networks.
-- 
-- The network must be a TCP network name; see func Dial for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenTCP listens on all available unicast and anycast IP addresses
-- of the local system.
-- If the Port field of laddr is 0, a port number is automatically
-- chosen.

---ListenTCP
---func(string, *net.TCPAddr) (*net.TCPListener, error)
-- ListenTCP acts like [Listen] for TCP networks.
-- 
-- The network must be a TCP network name; see func Dial for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenTCP listens on all available unicast and anycast IP addresses
-- of the local system.
-- If the Port field of laddr is 0, a port number is automatically
-- chosen.
---@param network string|any "string"
---@param laddr net.TCPAddr|any "*net.TCPAddr"
---@return net.TCPListener|any r1 "*net.TCPListener"
---@return string|nil|any r2 "error"
function net.ListenTCP(network, laddr) end


-- ListenUDP acts like [ListenPacket] for UDP networks.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenUDP listens on all available IP addresses of the local system
-- except multicast IP addresses.
-- If the Port field of laddr is 0, a port number is automatically
-- chosen.

---ListenUDP
---func(string, *net.UDPAddr) (*net.UDPConn, error)
-- ListenUDP acts like [ListenPacket] for UDP networks.
-- 
-- The network must be a UDP network name; see func [Dial] for details.
-- 
-- If the IP field of laddr is nil or an unspecified IP address,
-- ListenUDP listens on all available IP addresses of the local system
-- except multicast IP addresses.
-- If the Port field of laddr is 0, a port number is automatically
-- chosen.
---@param network string|any "string"
---@param laddr net.UDPAddr|any "*net.UDPAddr"
---@return net.UDPConn|any r1 "*net.UDPConn"
---@return string|nil|any r2 "error"
function net.ListenUDP(network, laddr) end


-- ListenUnix acts like [Listen] for Unix networks.
-- 
-- The network must be "unix" or "unixpacket".

---ListenUnix
---func(string, *net.UnixAddr) (*net.UnixListener, error)
-- ListenUnix acts like [Listen] for Unix networks.
-- 
-- The network must be "unix" or "unixpacket".
---@param network string|any "string"
---@param laddr net.UnixAddr|any "*net.UnixAddr"
---@return net.UnixListener|any r1 "*net.UnixListener"
---@return string|nil|any r2 "error"
function net.ListenUnix(network, laddr) end


-- ListenUnixgram acts like [ListenPacket] for Unix networks.
-- 
-- The network must be "unixgram".

---ListenUnixgram
---func(string, *net.UnixAddr) (*net.UnixConn, error)
-- ListenUnixgram acts like [ListenPacket] for Unix networks.
-- 
-- The network must be "unixgram".
---@param network string|any "string"
---@param laddr net.UnixAddr|any "*net.UnixAddr"
---@return net.UnixConn|any r1 "*net.UnixConn"
---@return string|nil|any r2 "error"
function net.ListenUnixgram(network, laddr) end


-- LookupAddr performs a reverse lookup for the given address, returning a list
-- of names mapping to that address.
-- 
-- The returned names are validated to be properly formatted presentation-format
-- domain names. If the response contains invalid names, those records are filtered
-- out and an error will be returned alongside the remaining results, if any.
-- 
-- When using the host C library resolver, at most one result will be
-- returned. To bypass the host resolver, use a custom [Resolver].
-- 
-- LookupAddr uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupAddr].

---LookupAddr
---func(string) ([]string, error)
-- LookupAddr performs a reverse lookup for the given address, returning a list
-- of names mapping to that address.
-- 
-- The returned names are validated to be properly formatted presentation-format
-- domain names. If the response contains invalid names, those records are filtered
-- out and an error will be returned alongside the remaining results, if any.
-- 
-- When using the host C library resolver, at most one result will be
-- returned. To bypass the host resolver, use a custom [Resolver].
-- 
-- LookupAddr uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupAddr].
---@param addr string|any "string"
---@return string[]|any names "[]string"
---@return string|nil|any err "error"
function net.LookupAddr(addr) end


-- LookupCNAME returns the canonical name for the given host.
-- Callers that do not care about the canonical name can call
-- [LookupHost] or [LookupIP] directly; both take care of resolving
-- the canonical name as part of the lookup.
-- 
-- A canonical name is the final name after following zero
-- or more CNAME records.
-- LookupCNAME does not return an error if host does not
-- contain DNS "CNAME" records, as long as host resolves to
-- address records.
-- 
-- The returned canonical name is validated to be a properly
-- formatted presentation-format domain name.
-- 
-- LookupCNAME uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupCNAME].

---LookupCNAME
---func(string) (string, error)
-- LookupCNAME returns the canonical name for the given host.
-- Callers that do not care about the canonical name can call
-- [LookupHost] or [LookupIP] directly; both take care of resolving
-- the canonical name as part of the lookup.
-- 
-- A canonical name is the final name after following zero
-- or more CNAME records.
-- LookupCNAME does not return an error if host does not
-- contain DNS "CNAME" records, as long as host resolves to
-- address records.
-- 
-- The returned canonical name is validated to be a properly
-- formatted presentation-format domain name.
-- 
-- LookupCNAME uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupCNAME].
---@param host string|any "string"
---@return string|any cname "string"
---@return string|nil|any err "error"
function net.LookupCNAME(host) end


-- LookupHost looks up the given host using the local resolver.
-- It returns a slice of that host's addresses.
-- 
-- LookupHost uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupHost].

---LookupHost
---func(string) ([]string, error)
-- LookupHost looks up the given host using the local resolver.
-- It returns a slice of that host's addresses.
-- 
-- LookupHost uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupHost].
---@param host string|any "string"
---@return string[]|any addrs "[]string"
---@return string|nil|any err "error"
function net.LookupHost(host) end


-- LookupIP looks up host using the local resolver.
-- It returns a slice of that host's IPv4 and IPv6 addresses.

---LookupIP
---func(string) ([]net.IP, error)
-- LookupIP looks up host using the local resolver.
-- It returns a slice of that host's IPv4 and IPv6 addresses.
---@param host string|any "string"
---@return net.IP[]|any r1 "[]net.IP"
---@return string|nil|any r2 "error"
function net.LookupIP(host) end


-- LookupMX returns the DNS MX records for the given domain name sorted by preference.
-- 
-- The returned mail server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
-- 
-- LookupMX uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupMX].

---LookupMX
---func(string) ([]*net.MX, error)
-- LookupMX returns the DNS MX records for the given domain name sorted by preference.
-- 
-- The returned mail server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
-- 
-- LookupMX uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupMX].
---@param name string|any "string"
---@return net.MX[]|any r1 "[]*net.MX"
---@return string|nil|any r2 "error"
function net.LookupMX(name) end


-- LookupNS returns the DNS NS records for the given domain name.
-- 
-- The returned name server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
-- 
-- LookupNS uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupNS].

---LookupNS
---func(string) ([]*net.NS, error)
-- LookupNS returns the DNS NS records for the given domain name.
-- 
-- The returned name server names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
-- 
-- LookupNS uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupNS].
---@param name string|any "string"
---@return net.NS[]|any r1 "[]*net.NS"
---@return string|nil|any r2 "error"
function net.LookupNS(name) end


-- LookupPort looks up the port for the given network and service.
-- 
-- LookupPort uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupPort].

---LookupPort
---func(string, string) (int, error)
-- LookupPort looks up the port for the given network and service.
-- 
-- LookupPort uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupPort].
---@param network string|any "string"
---@param service string|any "string"
---@return number|any port "int"
---@return string|nil|any err "error"
function net.LookupPort(network, service) end


-- LookupSRV tries to resolve an [SRV] query of the given service,
-- protocol, and domain name. The proto is "tcp" or "udp".
-- The returned records are sorted by priority and randomized
-- by weight within a priority.
-- 
-- LookupSRV constructs the DNS name to look up following RFC 2782.
-- That is, it looks up _service._proto.name. To accommodate services
-- publishing SRV records under non-standard names, if both service
-- and proto are empty strings, LookupSRV looks up name directly.
-- 
-- The returned service names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.

---LookupSRV
---func(string, string, string) (string, []*net.SRV, error)
-- LookupSRV tries to resolve an [SRV] query of the given service,
-- protocol, and domain name. The proto is "tcp" or "udp".
-- The returned records are sorted by priority and randomized
-- by weight within a priority.
-- 
-- LookupSRV constructs the DNS name to look up following RFC 2782.
-- That is, it looks up _service._proto.name. To accommodate services
-- publishing SRV records under non-standard names, if both service
-- and proto are empty strings, LookupSRV looks up name directly.
-- 
-- The returned service names are validated to be properly
-- formatted presentation-format domain names. If the response contains
-- invalid names, those records are filtered out and an error
-- will be returned alongside the remaining results, if any.
---@param service string|any "string"
---@param proto string|any "string"
---@param name string|any "string"
---@return string|any cname "string"
---@return net.SRV[]|any addrs "[]*net.SRV"
---@return string|nil|any err "error"
function net.LookupSRV(service, proto, name) end


-- LookupTXT returns the DNS TXT records for the given domain name.
-- 
-- If a DNS TXT record holds multiple strings, they are concatenated as a
-- single string.
-- 
-- LookupTXT uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupTXT].

---LookupTXT
---func(string) ([]string, error)
-- LookupTXT returns the DNS TXT records for the given domain name.
-- 
-- If a DNS TXT record holds multiple strings, they are concatenated as a
-- single string.
-- 
-- LookupTXT uses [context.Background] internally; to specify the context, use
-- [Resolver.LookupTXT].
---@param name string|any "string"
---@return string[]|any r1 "[]string"
---@return string|nil|any r2 "error"
function net.LookupTXT(name) end


-- ParseCIDR parses s as a CIDR notation IP address and prefix length,
-- like "192.0.2.0/24" or "2001:db8::/32", as defined in
-- RFC 4632 and RFC 4291.
-- 
-- It returns the IP address and the network implied by the IP and
-- prefix length.
-- For example, ParseCIDR("192.0.2.1/24") returns the IP address
-- 192.0.2.1 and the network 192.0.2.0/24.

---ParseCIDR
---func(string) (net.IP, *net.IPNet, error)
-- ParseCIDR parses s as a CIDR notation IP address and prefix length,
-- like "192.0.2.0/24" or "2001:db8::/32", as defined in
-- RFC 4632 and RFC 4291.
-- 
-- It returns the IP address and the network implied by the IP and
-- prefix length.
-- For example, ParseCIDR("192.0.2.1/24") returns the IP address
-- 192.0.2.1 and the network 192.0.2.0/24.
---@param s string|any "string"
---@return net.IP|any r1 "net.IP"
---@return net.IPNet|any r2 "*net.IPNet"
---@return string|nil|any r3 "error"
function net.ParseCIDR(s) end


-- ParseIP parses s as an IP address, returning the result.
-- The string s can be in IPv4 dotted decimal ("192.0.2.1"), IPv6
-- ("2001:db8::68"), or IPv4-mapped IPv6 ("::ffff:192.0.2.1") form.
-- If s is not a valid textual representation of an IP address,
-- ParseIP returns nil. The returned address is always 16 bytes,
-- IPv4 addresses are returned in IPv4-mapped IPv6 form.

---ParseIP
---func(string) net.IP
-- ParseIP parses s as an IP address, returning the result.
-- The string s can be in IPv4 dotted decimal ("192.0.2.1"), IPv6
-- ("2001:db8::68"), or IPv4-mapped IPv6 ("::ffff:192.0.2.1") form.
-- If s is not a valid textual representation of an IP address,
-- ParseIP returns nil. The returned address is always 16 bytes,
-- IPv4 addresses are returned in IPv4-mapped IPv6 form.
---@param s string|any "string"
---@return net.IP|any r1 "net.IP"
function net.ParseIP(s) end


-- ParseMAC parses s as an IEEE 802 MAC-48, EUI-48, EUI-64, or a 20-octet
-- IP over InfiniBand link-layer address using one of the following formats:
-- 
-- 	00:00:5e:00:53:01
-- 	02:00:5e:10:00:00:00:01
-- 	00:00:00:00:fe:80:00:00:00:00:00:00:02:00:5e:10:00:00:00:01
-- 	00-00-5e-00-53-01
-- 	02-00-5e-10-00-00-00-01
-- 	00-00-00-00-fe-80-00-00-00-00-00-00-02-00-5e-10-00-00-00-01
-- 	0000.5e00.5301
-- 	0200.5e10.0000.0001
-- 	0000.0000.fe80.0000.0000.0000.0200.5e10.0000.0001

---ParseMAC
---func(string) (net.HardwareAddr, error)
-- ParseMAC parses s as an IEEE 802 MAC-48, EUI-48, EUI-64, or a 20-octet
-- IP over InfiniBand link-layer address using one of the following formats:
-- 
-- 	00:00:5e:00:53:01
-- 	02:00:5e:10:00:00:00:01
-- 	00:00:00:00:fe:80:00:00:00:00:00:00:02:00:5e:10:00:00:00:01
-- 	00-00-5e-00-53-01
-- 	02-00-5e-10-00-00-00-01
-- 	00-00-00-00-fe-80-00-00-00-00-00-00-02-00-5e-10-00-00-00-01
-- 	0000.5e00.5301
-- 	0200.5e10.0000.0001
-- 	0000.0000.fe80.0000.0000.0000.0200.5e10.0000.0001
---@param s string|any "string"
---@return net.HardwareAddr|any hw "net.HardwareAddr"
---@return string|nil|any err "error"
function net.ParseMAC(s) end


-- Pipe creates a synchronous, in-memory, full duplex
-- network connection; both ends implement the [Conn] interface.
-- Reads on one end are matched with writes on the other,
-- copying data directly between the two; there is no internal
-- buffering.

---Pipe
---func() (net.Conn, net.Conn)
-- Pipe creates a synchronous, in-memory, full duplex
-- network connection; both ends implement the [Conn] interface.
-- Reads on one end are matched with writes on the other,
-- copying data directly between the two; there is no internal
-- buffering.
---@return net.Conn|any r1 "net.Conn"
---@return net.Conn|any r2 "net.Conn"
function net.Pipe() end


-- ResolveIPAddr returns an address of IP end point.
-- 
-- The network must be an IP network name.
-- 
-- If the host in the address parameter is not a literal IP address,
-- ResolveIPAddr resolves the address to an address of IP end point.
-- Otherwise, it parses the address as a literal IP address.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.

---ResolveIPAddr
---func(string, string) (*net.IPAddr, error)
-- ResolveIPAddr returns an address of IP end point.
-- 
-- The network must be an IP network name.
-- 
-- If the host in the address parameter is not a literal IP address,
-- ResolveIPAddr resolves the address to an address of IP end point.
-- Otherwise, it parses the address as a literal IP address.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
---@param network string|any "string"
---@param address string|any "string"
---@return net.IPAddr|any r1 "*net.IPAddr"
---@return string|nil|any r2 "error"
function net.ResolveIPAddr(network, address) end


-- ResolveTCPAddr returns an address of TCP end point.
-- 
-- The network must be a TCP network name.
-- 
-- If the host in the address parameter is not a literal IP address or
-- the port is not a literal port number, ResolveTCPAddr resolves the
-- address to an address of TCP end point.
-- Otherwise, it parses the address as a pair of literal IP address
-- and port number.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.

---ResolveTCPAddr
---func(string, string) (*net.TCPAddr, error)
-- ResolveTCPAddr returns an address of TCP end point.
-- 
-- The network must be a TCP network name.
-- 
-- If the host in the address parameter is not a literal IP address or
-- the port is not a literal port number, ResolveTCPAddr resolves the
-- address to an address of TCP end point.
-- Otherwise, it parses the address as a pair of literal IP address
-- and port number.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
---@param network string|any "string"
---@param address string|any "string"
---@return net.TCPAddr|any r1 "*net.TCPAddr"
---@return string|nil|any r2 "error"
function net.ResolveTCPAddr(network, address) end


-- ResolveUDPAddr returns an address of UDP end point.
-- 
-- The network must be a UDP network name.
-- 
-- If the host in the address parameter is not a literal IP address or
-- the port is not a literal port number, ResolveUDPAddr resolves the
-- address to an address of UDP end point.
-- Otherwise, it parses the address as a pair of literal IP address
-- and port number.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.

---ResolveUDPAddr
---func(string, string) (*net.UDPAddr, error)
-- ResolveUDPAddr returns an address of UDP end point.
-- 
-- The network must be a UDP network name.
-- 
-- If the host in the address parameter is not a literal IP address or
-- the port is not a literal port number, ResolveUDPAddr resolves the
-- address to an address of UDP end point.
-- Otherwise, it parses the address as a pair of literal IP address
-- and port number.
-- The address parameter can use a host name, but this is not
-- recommended, because it will return at most one of the host name's
-- IP addresses.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
---@param network string|any "string"
---@param address string|any "string"
---@return net.UDPAddr|any r1 "*net.UDPAddr"
---@return string|nil|any r2 "error"
function net.ResolveUDPAddr(network, address) end


-- ResolveUnixAddr returns an address of Unix domain socket end point.
-- 
-- The network must be a Unix network name.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.

---ResolveUnixAddr
---func(string, string) (*net.UnixAddr, error)
-- ResolveUnixAddr returns an address of Unix domain socket end point.
-- 
-- The network must be a Unix network name.
-- 
-- See func [Dial] for a description of the network and address
-- parameters.
---@param network string|any "string"
---@param address string|any "string"
---@return net.UnixAddr|any r1 "*net.UnixAddr"
---@return string|nil|any r2 "error"
function net.ResolveUnixAddr(network, address) end


-- SplitHostPort splits a network address of the form "host:port",
-- "host%zone:port", "[host]:port" or "[host%zone]:port" into host or
-- host%zone and port.
-- 
-- A literal IPv6 address in hostport must be enclosed in square
-- brackets, as in "[::1]:80", "[::1%lo0]:80".
-- 
-- See func Dial for a description of the hostport parameter, and host
-- and port results.

---SplitHostPort
---func(string) (string, string, error)
-- SplitHostPort splits a network address of the form "host:port",
-- "host%zone:port", "[host]:port" or "[host%zone]:port" into host or
-- host%zone and port.
-- 
-- A literal IPv6 address in hostport must be enclosed in square
-- brackets, as in "[::1]:80", "[::1%lo0]:80".
-- 
-- See func Dial for a description of the hostport parameter, and host
-- and port results.
---@param hostport string|any "string"
---@return string|any host "string"
---@return string|any port "string"
---@return string|nil|any err "error"
function net.SplitHostPort(hostport) end


-- TCPAddrFromAddrPort returns addr as a [TCPAddr]. If addr.IsValid() is false,
-- then the returned TCPAddr will contain a nil IP field, indicating an
-- address family-agnostic unspecified address.

---TCPAddrFromAddrPort
---func(netip.AddrPort) *net.TCPAddr
-- TCPAddrFromAddrPort returns addr as a [TCPAddr]. If addr.IsValid() is false,
-- then the returned TCPAddr will contain a nil IP field, indicating an
-- address family-agnostic unspecified address.
---@param addr netip.AddrPort|any "netip.AddrPort"
---@return net.TCPAddr|any r1 "*net.TCPAddr"
function net.TCPAddrFromAddrPort(addr) end


-- UDPAddrFromAddrPort returns addr as a [UDPAddr]. If addr.IsValid() is false,
-- then the returned UDPAddr will contain a nil IP field, indicating an
-- address family-agnostic unspecified address.

---UDPAddrFromAddrPort
---func(netip.AddrPort) *net.UDPAddr
-- UDPAddrFromAddrPort returns addr as a [UDPAddr]. If addr.IsValid() is false,
-- then the returned UDPAddr will contain a nil IP field, indicating an
-- address family-agnostic unspecified address.
---@param addr netip.AddrPort|any "netip.AddrPort"
---@return net.UDPAddr|any r1 "*net.UDPAddr"
function net.UDPAddrFromAddrPort(addr) end


---DefaultResolver
---*net.Resolver
-- DefaultResolver is the resolver used by the package-level Lookup
-- functions and by Dialers without a specified Resolver.
---@type net.Resolver|any
net.DefaultResolver = nil

---ErrClosed
---error
-- ErrClosed is the error returned by an I/O call on a network
-- connection that has already been closed, or that is closed by
-- another goroutine before the I/O is completed. This may be wrapped
-- in another error, and should normally be tested using
-- errors.Is(err, net.ErrClosed).
---@type string|nil|any
net.ErrClosed = nil

---ErrWriteToConnected
---error
-- Various errors contained in OpError.
---@type string|nil|any
net.ErrWriteToConnected = nil

---IPv4allrouter
---net.IP
-- Well-known IPv4 addresses
---@type net.IP|any
net.IPv4allrouter = nil

---IPv4allsys
---net.IP
-- Well-known IPv4 addresses
---@type net.IP|any
net.IPv4allsys = nil

---IPv4bcast
---net.IP
-- Well-known IPv4 addresses
---@type net.IP|any
net.IPv4bcast = nil

---IPv4zero
---net.IP
-- Well-known IPv4 addresses
---@type net.IP|any
net.IPv4zero = nil

---IPv6interfacelocalallnodes
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6interfacelocalallnodes = nil

---IPv6linklocalallnodes
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6linklocalallnodes = nil

---IPv6linklocalallrouters
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6linklocalallrouters = nil

---IPv6loopback
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6loopback = nil

---IPv6unspecified
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6unspecified = nil

---IPv6zero
---net.IP
-- Well-known IPv6 addresses
---@type net.IP|any
net.IPv6zero = nil

---FlagBroadcast
---net.Flags
---@type number|any
net.FlagBroadcast = nil

---FlagLoopback
---net.Flags
---@type number|any
net.FlagLoopback = nil

---FlagMulticast
---net.Flags
---@type number|any
net.FlagMulticast = nil

---FlagPointToPoint
---net.Flags
---@type number|any
net.FlagPointToPoint = nil

---FlagRunning
---net.Flags
---@type number|any
net.FlagRunning = nil

---FlagUp
---net.Flags
---@type number|any
net.FlagUp = nil

---IPv4len
---untyped int
-- IP address lengths (bytes).
---@type number|any
net.IPv4len = nil

---IPv6len
---untyped int
-- IP address lengths (bytes).
---@type number|any
net.IPv6len = nil


return net