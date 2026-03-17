---@meta

error("DO NOT REQUIRE THIS FILE")


---@class netip
netip = {}


-- Addr represents an IPv4 or IPv6 address (with or without a scoped
-- addressing zone), similar to [net.IP] or [net.IPAddr].
-- 
-- Unlike [net.IP] or [net.IPAddr], Addr is a comparable value
-- type (it supports == and can be a map key) and is immutable.
-- 
-- The zero Addr is not a valid IP address.
-- Addr{} is distinct from both 0.0.0.0 and ::.
---@class netip.Addr
local Addr = {}
netip.Addr = Addr

---create Go netip.Addr
---@param value? any
---@return netip.Addr "Addr" 
function Addr.New(value) end

---create Go netip.Addr
---@param value? table
---@return netip.Addr "Addr" 
function Addr.NewFromTable(value) end

---create Go netip.Addr
---@param value? string
---@return netip.Addr "Addr" 
function Addr.NewFromJson(value) end

---create Go netip.Addr
---@param value? userdata
---@return netip.Addr "Addr" 
function Addr.NewFromUserData(value) end


---IsValid
---func() bool
-- IsValid reports whether the [Addr] is an initialized address (not the zero Addr).
-- 
-- Note that "0.0.0.0" and "::" are both valid values.
---@return boolean r1 "bool"
function Addr:IsValid() end


---BitLen
---func() int
-- BitLen returns the number of bits in the IP address:
-- 128 for IPv6, 32 for IPv4, and 0 for the zero [Addr].
-- 
-- Note that IPv4-mapped IPv6 addresses are considered IPv6 addresses
-- and therefore have bit length 128.
---@return number r1 "int"
function Addr:BitLen() end


---Zone
---func() string
-- Zone returns ip's IPv6 scoped addressing zone, if any.
---@return string r1 "string"
function Addr:Zone() end


---Compare
---func(netip.Addr) int
-- Compare returns an integer comparing two IPs.
-- The result will be 0 if ip == ip2, -1 if ip < ip2, and +1 if ip > ip2.
-- The definition of "less than" is the same as the [Addr.Less] method.
---@param ip2 netip.Addr "netip.Addr"
---@return number r1 "int"
function Addr:Compare(ip2) end


---Less
---func(netip.Addr) bool
-- Less reports whether ip sorts before ip2.
-- IP addresses sort first by length, then their address.
-- IPv6 addresses with zones sort just after the same address without a zone.
---@param ip2 netip.Addr "netip.Addr"
---@return boolean r1 "bool"
function Addr:Less(ip2) end


---Is4
---func() bool
-- Is4 reports whether ip is an IPv4 address.
-- 
-- It returns false for IPv4-mapped IPv6 addresses. See [Addr.Unmap].
---@return boolean r1 "bool"
function Addr:Is4() end


---Is4In6
---func() bool
-- Is4In6 reports whether ip is an "IPv4-mapped IPv6 address"
-- as defined by RFC 4291.
-- That is, it reports whether ip is in ::ffff:0:0/96.
---@return boolean r1 "bool"
function Addr:Is4In6() end


---Is6
---func() bool
-- Is6 reports whether ip is an IPv6 address, including IPv4-mapped
-- IPv6 addresses.
---@return boolean r1 "bool"
function Addr:Is6() end


---Unmap
---func() netip.Addr
-- Unmap returns ip with any IPv4-mapped IPv6 address prefix removed.
-- 
-- That is, if ip is an IPv6 address wrapping an IPv4 address, it
-- returns the wrapped IPv4 address. Otherwise it returns ip unmodified.
---@return netip.Addr r1 "netip.Addr"
function Addr:Unmap() end


---WithZone
---func(string) netip.Addr
-- WithZone returns an IP that's the same as ip but with the provided
-- zone. If zone is empty, the zone is removed. If ip is an IPv4
-- address, WithZone is a no-op and returns ip unchanged.
---@param zone string "string"
---@return netip.Addr r1 "netip.Addr"
function Addr:WithZone(zone) end


---IsLinkLocalUnicast
---func() bool
-- IsLinkLocalUnicast reports whether ip is a link-local unicast address.
---@return boolean r1 "bool"
function Addr:IsLinkLocalUnicast() end


---IsLoopback
---func() bool
-- IsLoopback reports whether ip is a loopback address.
---@return boolean r1 "bool"
function Addr:IsLoopback() end


---IsMulticast
---func() bool
-- IsMulticast reports whether ip is a multicast address.
---@return boolean r1 "bool"
function Addr:IsMulticast() end


---IsInterfaceLocalMulticast
---func() bool
-- IsInterfaceLocalMulticast reports whether ip is an IPv6 interface-local
-- multicast address.
---@return boolean r1 "bool"
function Addr:IsInterfaceLocalMulticast() end


---IsLinkLocalMulticast
---func() bool
-- IsLinkLocalMulticast reports whether ip is a link-local multicast address.
---@return boolean r1 "bool"
function Addr:IsLinkLocalMulticast() end


---IsGlobalUnicast
---func() bool
-- IsGlobalUnicast reports whether ip is a global unicast address.
-- 
-- It returns true for IPv6 addresses which fall outside of the current
-- IANA-allocated 2000::/3 global unicast space, with the exception of the
-- link-local address space. It also returns true even if ip is in the IPv4
-- private address space or IPv6 unique local address space.
-- It returns false for the zero [Addr].
-- 
-- For reference, see RFC 1122, RFC 4291, and RFC 4632.
---@return boolean r1 "bool"
function Addr:IsGlobalUnicast() end


---IsPrivate
---func() bool
-- IsPrivate reports whether ip is a private address, according to RFC 1918
-- (IPv4 addresses) and RFC 4193 (IPv6 addresses). That is, it reports whether
-- ip is in 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, or fc00::/7. This is the
-- same as [net.IP.IsPrivate].
---@return boolean r1 "bool"
function Addr:IsPrivate() end


---IsUnspecified
---func() bool
-- IsUnspecified reports whether ip is an unspecified address, either the IPv4
-- address "0.0.0.0" or the IPv6 address "::".
-- 
-- Note that the zero [Addr] is not an unspecified address.
---@return boolean r1 "bool"
function Addr:IsUnspecified() end


---Prefix
---func(int) (netip.Prefix, error)
-- Prefix keeps only the top b bits of IP, producing a Prefix
-- of the specified length.
-- If ip is a zero [Addr], Prefix always returns a zero Prefix and a nil error.
-- Otherwise, if bits is less than zero or greater than ip.BitLen(),
-- Prefix returns an error.
---@param b number "int"
---@return netip.Prefix r1 "netip.Prefix"
---@return string|nil r2 "error"
function Addr:Prefix(b) end


---As16
---func() [16]byte
-- As16 returns the IP address in its 16-byte representation.
-- IPv4 addresses are returned as IPv4-mapped IPv6 addresses.
-- IPv6 addresses with zones are returned without their zone (use the
-- [Addr.Zone] method to get it).
-- The ip zero value returns all zeroes.
---@return byte[] a16 "[16]byte"
function Addr:As16() end


---As4
---func() [4]byte
-- As4 returns an IPv4 or IPv4-in-IPv6 address in its 4-byte representation.
-- If ip is the zero [Addr] or an IPv6 address, As4 panics.
-- Note that 0.0.0.0 is not the zero Addr.
---@return byte[] a4 "[4]byte"
function Addr:As4() end


---AsSlice
---func() []byte
-- AsSlice returns an IPv4 or IPv6 address in its respective 4-byte or 16-byte representation.
---@return string r1 "[]byte"
function Addr:AsSlice() end


---Next
---func() netip.Addr
-- Next returns the address following ip.
-- If there is none, it returns the zero [Addr].
---@return netip.Addr r1 "netip.Addr"
function Addr:Next() end


---Prev
---func() netip.Addr
-- Prev returns the IP before ip.
-- If there is none, it returns the IP zero value.
---@return netip.Addr r1 "netip.Addr"
function Addr:Prev() end


---String
---func() string
-- String returns the string form of the IP address ip.
-- It returns one of 5 forms:
-- 
--   - "invalid IP", if ip is the zero [Addr]
--   - IPv4 dotted decimal ("192.0.2.1")
--   - IPv6 ("2001:db8::1")
--   - "::ffff:1.2.3.4" (if [Addr.Is4In6])
--   - IPv6 with zone ("fe80:db8::1%eth0")
-- 
-- Note that unlike package net's IP.String method,
-- IPv4-mapped IPv6 addresses format with a "::ffff:"
-- prefix before the dotted quad.
---@return string r1 "string"
function Addr:String() end


---AppendTo
---func([]byte) []byte
-- AppendTo appends a text encoding of ip,
-- as generated by [Addr.MarshalText],
-- to b and returns the extended buffer.
---@param b string "[]byte"
---@return string r1 "[]byte"
function Addr:AppendTo(b) end


---StringExpanded
---func() string
-- StringExpanded is like [Addr.String] but IPv6 addresses are expanded with leading
-- zeroes and no "::" compression. For example, "2001:db8::1" becomes
-- "2001:0db8:0000:0000:0000:0000:0000:0001".
---@return string r1 "string"
function Addr:StringExpanded() end


---AppendText
---func([]byte) ([]byte, error)
-- AppendText implements the [encoding.TextAppender] interface,
-- It is the same as [Addr.AppendTo].
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Addr:AppendText(b) end


---MarshalText
---func() ([]byte, error)
-- MarshalText implements the [encoding.TextMarshaler] interface,
-- The encoding is the same as returned by [Addr.String], with one exception:
-- If ip is the zero [Addr], the encoding is the empty string.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Addr:MarshalText() end


---UnmarshalText
---func([]byte) error
-- UnmarshalText implements the encoding.TextUnmarshaler interface.
-- The IP address is expected in a form accepted by [ParseAddr].
-- 
-- If text is empty, UnmarshalText sets *ip to the zero [Addr] and
-- returns no error.
---@param text string "[]byte"
---@return string|nil r1 "error"
function Addr:UnmarshalText(text) end


---AppendBinary
---func([]byte) ([]byte, error)
-- AppendBinary implements the [encoding.BinaryAppender] interface.
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Addr:AppendBinary(b) end


---MarshalBinary
---func() ([]byte, error)
-- MarshalBinary implements the [encoding.BinaryMarshaler] interface.
-- It returns a zero-length slice for the zero [Addr],
-- the 4-byte form for an IPv4 address,
-- and the 16-byte form with zone appended for an IPv6 address.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Addr:MarshalBinary() end


---UnmarshalBinary
---func([]byte) error
-- UnmarshalBinary implements the [encoding.BinaryUnmarshaler] interface.
-- It expects data in the form generated by MarshalBinary.
---@param b string "[]byte"
---@return string|nil r1 "error"
function Addr:UnmarshalBinary(b) end


-- AddrPort is an IP and a port number.
---@class netip.AddrPort
local AddrPort = {}
netip.AddrPort = AddrPort

---create Go netip.AddrPort
---@param value? any
---@return netip.AddrPort "AddrPort" 
function AddrPort.New(value) end

---create Go netip.AddrPort
---@param value? table
---@return netip.AddrPort "AddrPort" 
function AddrPort.NewFromTable(value) end

---create Go netip.AddrPort
---@param value? string
---@return netip.AddrPort "AddrPort" 
function AddrPort.NewFromJson(value) end

---create Go netip.AddrPort
---@param value? userdata
---@return netip.AddrPort "AddrPort" 
function AddrPort.NewFromUserData(value) end


---Addr
---func() netip.Addr
-- Addr returns p's IP address.
---@return netip.Addr r1 "netip.Addr"
function AddrPort:Addr() end


---Port
---func() uint16
-- Port returns p's port.
---@return number r1 "uint16"
function AddrPort:Port() end


---IsValid
---func() bool
-- IsValid reports whether p.Addr() is valid.
-- All ports are valid, including zero.
---@return boolean r1 "bool"
function AddrPort:IsValid() end


---Compare
---func(netip.AddrPort) int
-- Compare returns an integer comparing two AddrPorts.
-- The result will be 0 if p == p2, -1 if p < p2, and +1 if p > p2.
-- AddrPorts sort first by IP address, then port.
---@param p2 netip.AddrPort "netip.AddrPort"
---@return number r1 "int"
function AddrPort:Compare(p2) end


---String
---func() string
---@return string r1 "string"
function AddrPort:String() end


---AppendTo
---func([]byte) []byte
-- AppendTo appends a text encoding of p,
-- as generated by [AddrPort.MarshalText],
-- to b and returns the extended buffer.
---@param b string "[]byte"
---@return string r1 "[]byte"
function AddrPort:AppendTo(b) end


---AppendText
---func([]byte) ([]byte, error)
-- AppendText implements the [encoding.TextAppender] interface. The
-- encoding is the same as returned by [AddrPort.AppendTo].
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function AddrPort:AppendText(b) end


---MarshalText
---func() ([]byte, error)
-- MarshalText implements the [encoding.TextMarshaler] interface. The
-- encoding is the same as returned by [AddrPort.String], with one exception: if
-- p.Addr() is the zero [Addr], the encoding is the empty string.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function AddrPort:MarshalText() end


---UnmarshalText
---func([]byte) error
-- UnmarshalText implements the encoding.TextUnmarshaler
-- interface. The [AddrPort] is expected in a form
-- generated by [AddrPort.MarshalText] or accepted by [ParseAddrPort].
---@param text string "[]byte"
---@return string|nil r1 "error"
function AddrPort:UnmarshalText(text) end


---AppendBinary
---func([]byte) ([]byte, error)
-- AppendBinary implements the [encoding.BinaryAppendler] interface.
-- It returns [Addr.AppendBinary] with an additional two bytes appended
-- containing the port in little-endian.
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function AddrPort:AppendBinary(b) end


---MarshalBinary
---func() ([]byte, error)
-- MarshalBinary implements the [encoding.BinaryMarshaler] interface.
-- It returns [Addr.MarshalBinary] with an additional two bytes appended
-- containing the port in little-endian.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function AddrPort:MarshalBinary() end


---UnmarshalBinary
---func([]byte) error
-- UnmarshalBinary implements the [encoding.BinaryUnmarshaler] interface.
-- It expects data in the form generated by [AddrPort.MarshalBinary].
---@param b string "[]byte"
---@return string|nil r1 "error"
function AddrPort:UnmarshalBinary(b) end


-- Prefix is an IP address prefix (CIDR) representing an IP network.
-- 
-- The first [Prefix.Bits]() of [Addr]() are specified. The remaining bits match any address.
-- The range of Bits() is [0,32] for IPv4 or [0,128] for IPv6.
---@class netip.Prefix
local Prefix = {}
netip.Prefix = Prefix

---create Go netip.Prefix
---@param value? any
---@return netip.Prefix "Prefix" 
function Prefix.New(value) end

---create Go netip.Prefix
---@param value? table
---@return netip.Prefix "Prefix" 
function Prefix.NewFromTable(value) end

---create Go netip.Prefix
---@param value? string
---@return netip.Prefix "Prefix" 
function Prefix.NewFromJson(value) end

---create Go netip.Prefix
---@param value? userdata
---@return netip.Prefix "Prefix" 
function Prefix.NewFromUserData(value) end


---Addr
---func() netip.Addr
-- Addr returns p's IP address.
---@return netip.Addr r1 "netip.Addr"
function Prefix:Addr() end


---Bits
---func() int
-- Bits returns p's prefix length.
-- 
-- It reports -1 if invalid.
---@return number r1 "int"
function Prefix:Bits() end


---IsValid
---func() bool
-- IsValid reports whether p.Bits() has a valid range for p.Addr().
-- If p.Addr() is the zero [Addr], IsValid returns false.
-- Note that if p is the zero [Prefix], then p.IsValid() == false.
---@return boolean r1 "bool"
function Prefix:IsValid() end


---IsSingleIP
---func() bool
-- IsSingleIP reports whether p contains exactly one IP.
---@return boolean r1 "bool"
function Prefix:IsSingleIP() end


---Masked
---func() netip.Prefix
-- Masked returns p in its canonical form, with all but the high
-- p.Bits() bits of p.Addr() masked off.
-- 
-- If p is zero or otherwise invalid, Masked returns the zero [Prefix].
---@return netip.Prefix r1 "netip.Prefix"
function Prefix:Masked() end


---Contains
---func(netip.Addr) bool
-- Contains reports whether the network p includes ip.
-- 
-- An IPv4 address will not match an IPv6 prefix.
-- An IPv4-mapped IPv6 address will not match an IPv4 prefix.
-- A zero-value IP will not match any prefix.
-- If ip has an IPv6 zone, Contains returns false,
-- because Prefixes strip zones.
---@param ip netip.Addr "netip.Addr"
---@return boolean r1 "bool"
function Prefix:Contains(ip) end


---Overlaps
---func(netip.Prefix) bool
-- Overlaps reports whether p and o contain any IP addresses in common.
-- 
-- If p and o are of different address families or either have a zero
-- IP, it reports false. Like the Contains method, a prefix with an
-- IPv4-mapped IPv6 address is still treated as an IPv6 mask.
---@param o netip.Prefix "netip.Prefix"
---@return boolean r1 "bool"
function Prefix:Overlaps(o) end


---AppendTo
---func([]byte) []byte
-- AppendTo appends a text encoding of p,
-- as generated by [Prefix.MarshalText],
-- to b and returns the extended buffer.
---@param b string "[]byte"
---@return string r1 "[]byte"
function Prefix:AppendTo(b) end


---AppendText
---func([]byte) ([]byte, error)
-- AppendText implements the [encoding.TextAppender] interface.
-- It is the same as [Prefix.AppendTo].
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Prefix:AppendText(b) end


---MarshalText
---func() ([]byte, error)
-- MarshalText implements the [encoding.TextMarshaler] interface,
-- The encoding is the same as returned by [Prefix.String], with one exception:
-- If p is the zero value, the encoding is the empty string.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Prefix:MarshalText() end


---UnmarshalText
---func([]byte) error
-- UnmarshalText implements the encoding.TextUnmarshaler interface.
-- The IP address is expected in a form accepted by [ParsePrefix]
-- or generated by [Prefix.MarshalText].
---@param text string "[]byte"
---@return string|nil r1 "error"
function Prefix:UnmarshalText(text) end


---AppendBinary
---func([]byte) ([]byte, error)
-- AppendBinary implements the [encoding.AppendMarshaler] interface.
-- It returns [Addr.AppendBinary] with an additional byte appended
-- containing the prefix bits.
---@param b string "[]byte"
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Prefix:AppendBinary(b) end


---MarshalBinary
---func() ([]byte, error)
-- MarshalBinary implements the [encoding.BinaryMarshaler] interface.
-- It returns [Addr.MarshalBinary] with an additional byte appended
-- containing the prefix bits.
---@return string r1 "[]byte"
---@return string|nil r2 "error"
function Prefix:MarshalBinary() end


---UnmarshalBinary
---func([]byte) error
-- UnmarshalBinary implements the [encoding.BinaryUnmarshaler] interface.
-- It expects data in the form generated by [Prefix.MarshalBinary].
---@param b string "[]byte"
---@return string|nil r1 "error"
function Prefix:UnmarshalBinary(b) end


---String
---func() string
-- String returns the CIDR notation of p: "<ip>/<bits>".
---@return string r1 "string"
function Prefix:String() end


-- AddrFrom16 returns the IPv6 address given by the bytes in addr.
-- An IPv4-mapped IPv6 address is left as an IPv6 address.
-- (Use Unmap to convert them if needed.)

---AddrFrom16
---func([16]byte) netip.Addr
-- AddrFrom16 returns the IPv6 address given by the bytes in addr.
-- An IPv4-mapped IPv6 address is left as an IPv6 address.
-- (Use Unmap to convert them if needed.)
---@param addr byte[] "[16]byte"
---@return netip.Addr r1 "netip.Addr"
function netip.AddrFrom16(addr) end


-- AddrFrom4 returns the address of the IPv4 address given by the bytes in addr.

---AddrFrom4
---func([4]byte) netip.Addr
-- AddrFrom4 returns the address of the IPv4 address given by the bytes in addr.
---@param addr byte[] "[4]byte"
---@return netip.Addr r1 "netip.Addr"
function netip.AddrFrom4(addr) end


-- AddrFromSlice parses the 4- or 16-byte byte slice as an IPv4 or IPv6 address.
-- Note that a [net.IP] can be passed directly as the []byte argument.
-- If slice's length is not 4 or 16, AddrFromSlice returns [Addr]{}, false.

---AddrFromSlice
---func([]byte) (netip.Addr, bool)
-- AddrFromSlice parses the 4- or 16-byte byte slice as an IPv4 or IPv6 address.
-- Note that a [net.IP] can be passed directly as the []byte argument.
-- If slice's length is not 4 or 16, AddrFromSlice returns [Addr]{}, false.
---@param slice string "[]byte"
---@return netip.Addr ip "netip.Addr"
---@return boolean ok "bool"
function netip.AddrFromSlice(slice) end


-- AddrPortFrom returns an [AddrPort] with the provided IP and port.
-- It does not allocate.

---AddrPortFrom
---func(netip.Addr, uint16) netip.AddrPort
-- AddrPortFrom returns an [AddrPort] with the provided IP and port.
-- It does not allocate.
---@param ip netip.Addr "netip.Addr"
---@param port number "uint16"
---@return netip.AddrPort r1 "netip.AddrPort"
function netip.AddrPortFrom(ip, port) end


-- IPv4Unspecified returns the IPv4 unspecified address "0.0.0.0".

---IPv4Unspecified
---func() netip.Addr
-- IPv4Unspecified returns the IPv4 unspecified address "0.0.0.0".
---@return netip.Addr r1 "netip.Addr"
function netip.IPv4Unspecified() end


-- IPv6LinkLocalAllNodes returns the IPv6 link-local all nodes multicast
-- address ff02::1.

---IPv6LinkLocalAllNodes
---func() netip.Addr
-- IPv6LinkLocalAllNodes returns the IPv6 link-local all nodes multicast
-- address ff02::1.
---@return netip.Addr r1 "netip.Addr"
function netip.IPv6LinkLocalAllNodes() end


-- IPv6LinkLocalAllRouters returns the IPv6 link-local all routers multicast
-- address ff02::2.

---IPv6LinkLocalAllRouters
---func() netip.Addr
-- IPv6LinkLocalAllRouters returns the IPv6 link-local all routers multicast
-- address ff02::2.
---@return netip.Addr r1 "netip.Addr"
function netip.IPv6LinkLocalAllRouters() end


-- IPv6Loopback returns the IPv6 loopback address ::1.

---IPv6Loopback
---func() netip.Addr
-- IPv6Loopback returns the IPv6 loopback address ::1.
---@return netip.Addr r1 "netip.Addr"
function netip.IPv6Loopback() end


-- IPv6Unspecified returns the IPv6 unspecified address "::".

---IPv6Unspecified
---func() netip.Addr
-- IPv6Unspecified returns the IPv6 unspecified address "::".
---@return netip.Addr r1 "netip.Addr"
function netip.IPv6Unspecified() end


-- MustParseAddr calls [ParseAddr](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.

---MustParseAddr
---func(string) netip.Addr
-- MustParseAddr calls [ParseAddr](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.
---@param s string "string"
---@return netip.Addr r1 "netip.Addr"
function netip.MustParseAddr(s) end


-- MustParseAddrPort calls [ParseAddrPort](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.

---MustParseAddrPort
---func(string) netip.AddrPort
-- MustParseAddrPort calls [ParseAddrPort](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.
---@param s string "string"
---@return netip.AddrPort r1 "netip.AddrPort"
function netip.MustParseAddrPort(s) end


-- MustParsePrefix calls [ParsePrefix](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.

---MustParsePrefix
---func(string) netip.Prefix
-- MustParsePrefix calls [ParsePrefix](s) and panics on error.
-- It is intended for use in tests with hard-coded strings.
---@param s string "string"
---@return netip.Prefix r1 "netip.Prefix"
function netip.MustParsePrefix(s) end


-- ParseAddr parses s as an IP address, returning the result. The string
-- s can be in dotted decimal ("192.0.2.1"), IPv6 ("2001:db8::68"),
-- or IPv6 with a scoped addressing zone ("fe80::1cc0:3e8c:119f:c2e1%ens18").

---ParseAddr
---func(string) (netip.Addr, error)
-- ParseAddr parses s as an IP address, returning the result. The string
-- s can be in dotted decimal ("192.0.2.1"), IPv6 ("2001:db8::68"),
-- or IPv6 with a scoped addressing zone ("fe80::1cc0:3e8c:119f:c2e1%ens18").
---@param s string "string"
---@return netip.Addr r1 "netip.Addr"
---@return string|nil r2 "error"
function netip.ParseAddr(s) end


-- ParseAddrPort parses s as an [AddrPort].
-- 
-- It doesn't do any name resolution: both the address and the port
-- must be numeric.

---ParseAddrPort
---func(string) (netip.AddrPort, error)
-- ParseAddrPort parses s as an [AddrPort].
-- 
-- It doesn't do any name resolution: both the address and the port
-- must be numeric.
---@param s string "string"
---@return netip.AddrPort r1 "netip.AddrPort"
---@return string|nil r2 "error"
function netip.ParseAddrPort(s) end


-- ParsePrefix parses s as an IP address prefix.
-- The string can be in the form "192.168.1.0/24" or "2001:db8::/32",
-- the CIDR notation defined in RFC 4632 and RFC 4291.
-- IPv6 zones are not permitted in prefixes, and an error will be returned if a
-- zone is present.
-- 
-- Note that masked address bits are not zeroed. Use Masked for that.

---ParsePrefix
---func(string) (netip.Prefix, error)
-- ParsePrefix parses s as an IP address prefix.
-- The string can be in the form "192.168.1.0/24" or "2001:db8::/32",
-- the CIDR notation defined in RFC 4632 and RFC 4291.
-- IPv6 zones are not permitted in prefixes, and an error will be returned if a
-- zone is present.
-- 
-- Note that masked address bits are not zeroed. Use Masked for that.
---@param s string "string"
---@return netip.Prefix r1 "netip.Prefix"
---@return string|nil r2 "error"
function netip.ParsePrefix(s) end


-- PrefixFrom returns a [Prefix] with the provided IP address and bit
-- prefix length.
-- 
-- It does not allocate. Unlike [Addr.Prefix], [PrefixFrom] does not mask
-- off the host bits of ip.
-- 
-- If bits is less than zero or greater than ip.BitLen, [Prefix.Bits]
-- will return an invalid value -1.

---PrefixFrom
---func(netip.Addr, int) netip.Prefix
-- PrefixFrom returns a [Prefix] with the provided IP address and bit
-- prefix length.
-- 
-- It does not allocate. Unlike [Addr.Prefix], [PrefixFrom] does not mask
-- off the host bits of ip.
-- 
-- If bits is less than zero or greater than ip.BitLen, [Prefix.Bits]
-- will return an invalid value -1.
---@param ip netip.Addr "netip.Addr"
---@param bits number "int"
---@return netip.Prefix r1 "netip.Prefix"
function netip.PrefixFrom(ip, bits) end








return netip