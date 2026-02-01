package limiter

// slidingWindowScript is an atomic Lua script that implements a sliding window
// rate limiter using Redis Sorted Sets.
//
// KEYS[1] = rate limit key (e.g. "ratelimit:<client_id>")
// ARGV[1] = window size in milliseconds
// ARGV[2] = max requests allowed in window
// ARGV[3] = current timestamp in milliseconds
const slidingWindowScript = `
local key = KEYS[1]
local window_ms = tonumber(ARGV[1])
local max_requests = tonumber(ARGV[2])
local now_ms = tonumber(ARGV[3])

-- Remove entries outside the current window
local window_start = now_ms - window_ms
redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)

-- Count remaining entries
local count = redis.call('ZCARD', key)

if count < max_requests then
    -- Allowed: add this request with score = current timestamp
    -- Use timestamp + random suffix as member for uniqueness
    local member = tostring(now_ms) .. ':' .. tostring(math.random(1000000))
    redis.call('ZADD', key, now_ms, member)
    redis.call('PEXPIRE', key, window_ms)
    return {1, max_requests - count - 1, 0}
else
    -- Denied: calculate retry_after from oldest entry
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    local retry_after = 0
    if #oldest >= 2 then
        retry_after = tonumber(oldest[2]) + window_ms - now_ms
        if retry_after < 0 then
            retry_after = 0
        end
    end
    return {0, 0, retry_after}
end
`
