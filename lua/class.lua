local assert = assert
local error = error
local setmetatable = setmetatable
local string_format = string.format
local type = type

local new = function(cls, ...)
    local instance = {}
    setmetatable(instance, {
        __index = cls
    })
    instance.Class = cls
    instance:Constructor(...)
    return instance
end

function Class(className, superClass)
    assert(type(className) == "string", string_format("class() - invalid class name \"%s\"", tostring(className)))

    -- create class
    ---@class class
    local cls
    cls = {
        __cname = className,
        New = function(...)
            return new(cls, ...)
        end,
    }

    -- set super class
    local superType = type(superClass)
    if superType == "table" then
        assert(type(superClass.__cname) == "string",
            string_format("class() - create class \"%s\" used super class isn't declared by class()", className))
        cls.super = superClass
        setmetatable(cls, {
            __index = cls.super
        })
    elseif superType == "userdata" then
        cls.super = superClass
        setmetatable(cls, {
            __index = function(t, k)
                local v = t.super[k]
                if type(v) == "function" then
                    return function(tb, ...)
                        return v(t.super, ...)
                    end
                else
                    return v
                end
            end
        })
    elseif superType ~= "nil" then
        error(string_format("class() - create class \"%s\" with invalid super type \"%s\"", className, superType))
    end

    if not cls.Constructor then
        cls.Constructor = function()
        end -- add default constructor
    end

    return cls
end

-- function Handler(target, method)
--     return function(...)
--         return method(target, ...)
--     end
-- end
