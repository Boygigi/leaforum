wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

function init(args)
    local seed = tonumber(tostring({}):sub(8), 16) + os.time()
    math.randomseed(seed)
end

local function generate_email()
    local ts = os.time() * 1000 + math.random(0, 999)
    local rand = math.random(100000, 999999)
    return string.format("%d%d@test.com", ts, rand)
end

function request()
    local email = generate_email()
    local password = "Hello#world2025"
    local body = string.format('{"email":"%s", "password":"%s"}', email, password)
    return wrk.format("POST", wrk.path, wrk.headers, body)
end

function response(status, headers, body)
    if status ~= 200 then
        print("❌ Register failed. Status:", status)
        -- print("Body:", body)
    end
end
