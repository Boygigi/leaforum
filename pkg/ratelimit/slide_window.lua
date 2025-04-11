-- Rate limiting key
local key = KEYS[1]
-- Window size in milliseconds
local window = tonumber(ARGV[1])
-- Request threshold
local threshold = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
-- Window start time
local min = now - window

redis.call('ZREMRANGEBYSCORE', key, '-inf', min)
local cnt = redis.call('ZCOUNT', key, '-inf', '+inf')
-- local cnt = redis.call('ZCOUNT', key, min, '+inf')
if cnt >= threshold then
    -- Apply rate limiting
    return "true"
else
    -- Add current timestamp as both score and member
    redis.call('ZADD', key, now, now)
    redis.call('PEXPIRE', key, window)
    return "false"
end