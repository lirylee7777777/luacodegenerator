---@meta

error("DO NOT REQUIRE THIS FILE")


---@class md5
md5 = {}


-- New returns a new [hash.Hash] computing the MD5 checksum. The Hash
-- also implements [encoding.BinaryMarshaler], [encoding.BinaryAppender] and
-- [encoding.BinaryUnmarshaler] to marshal and unmarshal the internal
-- state of the hash.

---New
---func() hash.Hash
-- New returns a new [hash.Hash] computing the MD5 checksum. The Hash
-- also implements [encoding.BinaryMarshaler], [encoding.BinaryAppender] and
-- [encoding.BinaryUnmarshaler] to marshal and unmarshal the internal
-- state of the hash.
---@return hash.Hash r1 "hash.Hash"
function md5.New() end


-- Sum returns the MD5 checksum of the data.

---Sum
---func([]byte) [16]byte
-- Sum returns the MD5 checksum of the data.
---@param data string "[]byte"
---@return byte[] r1 "[16]byte"
function md5.Sum(data) end


---BlockSize
---untyped int
-- The blocksize of MD5 in bytes.
---@type number
md5.BlockSize = nil

---Size
---untyped int
-- The size of an MD5 checksum in bytes.
---@type number
md5.Size = nil



---@class md5.GoTypeCreator
local GoTypeCreator = {}
md5.GoTypeCreator = GoTypeCreator



return md5