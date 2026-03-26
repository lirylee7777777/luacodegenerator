---@meta

error("DO NOT REQUIRE THIS FILE")


---@class hash
hash = {}

-- Hash is the common interface implemented by all hash functions.
-- 
-- Hash implementations in the standard library (e.g. [hash/crc32] and
-- [crypto/sha256]) implement the [encoding.BinaryMarshaler], [encoding.BinaryAppender]
-- and [encoding.BinaryUnmarshaler] interfaces. Marshaling a hash implementation
-- allows its internal state to be saved and used for additional processing
-- later, without having to re-write the data previously written to the hash.
-- The hash state may contain portions of the input in its original form,
-- which users are expected to handle for any possible security implications.
-- 
-- Compatibility: Any future changes to hash or crypto packages will endeavor
-- to maintain compatibility with state encoded using previous versions.
-- That is, any released versions of the packages should be able to
-- decode data written with any previously released version,
-- subject to issues such as security fixes.
-- See the Go compatibility document for background: https:--golang.org/doc/go1compat
---@class hash.Hash
local Hash = {}
hash.Hash = Hash

---check Type "hash.Hash"
---@param value? any
---@return boolean
function Hash.Check(value) end

---create Go "hash.Hash"
---@param value? any
---@return hash.Hash|any "hash.Hash"
function Hash.New(value) end

---create Go "hash.Hash"
---@param value? table|any
---@return hash.Hash|any "hash.Hash"
function Hash.NewFromTable(value) end

---create Go "hash.Hash"
---@param value? string|any
---@return hash.Hash|any "hash.Hash"
function Hash.NewFromJson(value) end

---create Go "hash.Hash"
---@param value? userdata|any
---@return hash.Hash|any "hash.Hash"
function Hash.NewFromUserData(value) end


---BlockSize
---func() int
-- BlockSize returns the hash's underlying block size.
-- The Write method must be able to accept any amount
-- of data, but it may operate more efficiently if all writes
-- are a multiple of the block size.
---@return number|any r1 "int"
function Hash:BlockSize() end


---Reset
---func()
-- Reset resets the Hash to its initial state.
function Hash:Reset() end


---Size
---func() int
-- Size returns the number of bytes Sum will return.
---@return number|any r1 "int"
function Hash:Size() end


---Sum
---func([]byte) []byte
-- Sum appends the current hash to b and returns the resulting slice.
-- It does not change the underlying hash state.
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
function Hash:Sum(b) end


---Write
---func([]byte) (int, error)
-- Write (via the embedded io.Writer interface) adds more data to the running hash.
-- It never returns an error.
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Hash:Write(p) end

-- Hash32 is the common interface implemented by all 32-bit hash functions.
---@class hash.Hash32
local Hash32 = {}
hash.Hash32 = Hash32

---check Type "hash.Hash32"
---@param value? any
---@return boolean
function Hash32.Check(value) end

---create Go "hash.Hash32"
---@param value? any
---@return hash.Hash32|any "hash.Hash32"
function Hash32.New(value) end

---create Go "hash.Hash32"
---@param value? table|any
---@return hash.Hash32|any "hash.Hash32"
function Hash32.NewFromTable(value) end

---create Go "hash.Hash32"
---@param value? string|any
---@return hash.Hash32|any "hash.Hash32"
function Hash32.NewFromJson(value) end

---create Go "hash.Hash32"
---@param value? userdata|any
---@return hash.Hash32|any "hash.Hash32"
function Hash32.NewFromUserData(value) end


---BlockSize
---func() int
---@return number|any r1 "int"
function Hash32:BlockSize() end


---Reset
---func()
function Hash32:Reset() end


---Size
---func() int
---@return number|any r1 "int"
function Hash32:Size() end


---Sum
---func([]byte) []byte
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
function Hash32:Sum(b) end


---Sum32
---func() uint32
---@return number|any r1 "uint32"
function Hash32:Sum32() end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Hash32:Write(p) end

-- Hash64 is the common interface implemented by all 64-bit hash functions.
---@class hash.Hash64
local Hash64 = {}
hash.Hash64 = Hash64

---check Type "hash.Hash64"
---@param value? any
---@return boolean
function Hash64.Check(value) end

---create Go "hash.Hash64"
---@param value? any
---@return hash.Hash64|any "hash.Hash64"
function Hash64.New(value) end

---create Go "hash.Hash64"
---@param value? table|any
---@return hash.Hash64|any "hash.Hash64"
function Hash64.NewFromTable(value) end

---create Go "hash.Hash64"
---@param value? string|any
---@return hash.Hash64|any "hash.Hash64"
function Hash64.NewFromJson(value) end

---create Go "hash.Hash64"
---@param value? userdata|any
---@return hash.Hash64|any "hash.Hash64"
function Hash64.NewFromUserData(value) end


---BlockSize
---func() int
---@return number|any r1 "int"
function Hash64:BlockSize() end


---Reset
---func()
function Hash64:Reset() end


---Size
---func() int
---@return number|any r1 "int"
function Hash64:Size() end


---Sum
---func([]byte) []byte
---@param b string|any "[]byte"
---@return string|any r1 "[]byte"
function Hash64:Sum(b) end


---Sum64
---func() uint64
---@return number|any r1 "uint64"
function Hash64:Sum64() end


---Write
---func([]byte) (int, error)
---@param p string|any "[]byte"
---@return number|any n "int"
---@return string|nil|any err "error"
function Hash64:Write(p) end



return hash