local key = KEYS[1] -- code:bix:phone
local cntKey  = key.."cnt"  -- verify code count, max try 3 times
local val = ARGV[1] -- code
local ttl = tonumber(redis.call("ttl", key)) -- get ttl of the key

-- -1 means the key seted but has no expire time
if ttl == -1 then
    return -2
-- -2 means the key not set, ttl < 540 means we have sent the code in 9 minutes
-- 540 = 600 - 60
-- set the code and set expire time 10 minutes
elseif ttl == -2 or ttl < 540 then
    redis.call("set", key, val)
    redis.call("expire", key, 600) -- set expire time 10 minutes
    redis.call("set", cntKey, 3) -- set count to 3
    redis.call("expire", cntKey, 600) -- set expire time 10 minutes
    return 0
else
    return -1
end