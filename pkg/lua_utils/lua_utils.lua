---@meta

error("DO NOT REQUIRE THIS FILE")


---@class utils
utils = {}


---@class utils.LStatePool
local LStatePool = {}
utils.LStatePool = LStatePool

---check Type "*utils.LStatePool"
---@param value? any
---@return boolean
function LStatePool.Check(value) end

---create Go "utils.LStatePool"
---@param value? any
---@return utils.LStatePool|any "*utils.LStatePool"
function LStatePool.New(value) end

---create Go "utils.LStatePool"
---@param value? table|any
---@return utils.LStatePool|any "*utils.LStatePool"
function LStatePool.NewFromTable(value) end

---create Go "utils.LStatePool"
---@param value? string|any
---@return utils.LStatePool|any "*utils.LStatePool"
function LStatePool.NewFromJson(value) end

---create Go "utils.LStatePool"
---@param value? userdata|any
---@return utils.LStatePool|any "*utils.LStatePool"
function LStatePool.NewFromUserData(value) end


---Get
---func() *lua.LState
---@return lua.LState|any r1 "*lua.LState"
function LStatePool:Get() end


---Put
---func(*lua.LState)
function LStatePool:Put() end


---@class utils.RegistryValueCreator
local RegistryValueCreator = {}
utils.RegistryValueCreator = RegistryValueCreator

---check Type "utils.RegistryValueCreator"
---@param value? any
---@return boolean
function RegistryValueCreator.Check(value) end

---create Go "utils.RegistryValueCreator"
---@param value? any
---@return utils.RegistryValueCreator|any "utils.RegistryValueCreator"
function RegistryValueCreator.New(value) end

---create Go "utils.RegistryValueCreator"
---@param value? table|any
---@return utils.RegistryValueCreator|any "utils.RegistryValueCreator"
function RegistryValueCreator.NewFromTable(value) end

---create Go "utils.RegistryValueCreator"
---@param value? string|any
---@return utils.RegistryValueCreator|any "utils.RegistryValueCreator"
function RegistryValueCreator.NewFromJson(value) end

---create Go "utils.RegistryValueCreator"
---@param value? userdata|any
---@return utils.RegistryValueCreator|any "utils.RegistryValueCreator"
function RegistryValueCreator.NewFromUserData(value) end


-- 多线程执行lua方法

---AsyncRunMultiple
---func(*lua.LState, *lua.LFunction, *lua.LTable) lua.LChannel
-- 多线程执行lua方法
---@param fn lua.LFunction|any "*lua.LFunction"
---@param args lua.LTable|any "*lua.LTable"
---@return lua.LChannel|any r1 "lua.LChannel"
function utils.AsyncRunMultiple(fn, args) end


-- 异步执行lua方法

---AsyncRunSingle
---func(*lua.LState, *lua.LFunction, ...lua.LValue)
-- 异步执行lua方法
---@param fn lua.LFunction|any "*lua.LFunction"
---@param ... lua.LValue|any "[]lua.LValue"
function utils.AsyncRunSingle(fn, ...) end


-- 打印lua值

---DebugDump
---func(lua.LValue, string, int)
-- 打印lua值
---@param lv lua.LValue|any "lua.LValue"
---@param desciption string|any "string"
---@param nesting number|any "int"
function utils.DebugDump(lv, desciption, nesting) end


-- 获取虚拟机地址

---DebugLStatePtr
---func(*lua.LState) string
-- 获取虚拟机地址
---@return string|any r1 "string"
function utils.DebugLStatePtr() end


-- 打印堆栈

---DebugPrintStack
---func(*lua.LState)
-- 打印堆栈
function utils.DebugPrintStack() end




---GetRegistryValue
---func(*lua.LState, string, utils.RegistryValueCreator) any
---@param key string|any "string"
---@param creator utils.RegistryValueCreator[T]|any "utils.RegistryValueCreator"
---@return any|any r1 "any"
function utils.GetRegistryValue(key, creator) end




---NewLStatePool
---func(*lua.LState) *utils.LStatePool
---@return utils.LStatePool|any r1 "*utils.LStatePool"
function utils.NewLStatePool() end




---SetRegistryValue
---func(*lua.LState, string, any) any
---@param key string|any "string"
---@param value any|any "any"
---@return any|any r1 "any"
function utils.SetRegistryValue(key, value) end



return utils