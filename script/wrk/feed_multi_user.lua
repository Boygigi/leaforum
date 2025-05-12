-- Feed多用户并发测试脚本
-- 需要先准备多个测试用户

-- 预定义的测试用户凭证数组
local users = {
    {email = "user1@example.com", password = "Password123"},
    {email = "user2@example.com", password = "Password123"},
    {email = "user3@example.com", password = "Password123"},
    {email = "user4@example.com", password = "Password123"},
    {email = "user5@example.com", password = "Password123"},
}

-- 保存每个线程的Token
local tokens = {}

-- 初始状态为登录阶段
local login_phase = true

-- 初始化函数，为每个线程分配一个随机数种子
function setup(thread)
    thread:set("id", math.random(1, 100000))
end

-- 初始化函数，每个线程使用不同的随机种子
function init(args)
    local seed = tonumber(tostring({}):sub(8), 16) + os.time() + id
    math.randomseed(seed)
    
    -- 每个线程随机选择一个用户
    thread_user_index = math.random(1, #users)
    thread_user = users[thread_user_index]
end

request = function()
    -- 如果还没有token，进行登录
    if not tokens[thread_user_index] then
        -- 构造登录请求
        local body = string.format('{"email":"%s", "password":"%s"}', 
                                  thread_user.email, thread_user.password)
        
        return wrk.format("POST", "/users/login", {
            ["Content-Type"] = "application/json"
        }, body)
    else
        -- 已有token，请求feed
        local offset = math.random(0, 50)
        local limit = math.random(10, 30)
        
        -- 构建feed请求的路径
        local feed_path = string.format("/feeds?offset=%d&limit=%d", offset, limit)
        
        -- 返回带有授权头的feed请求
        return wrk.format("GET", feed_path, {
            ["Content-Type"] = "application/json",
            ["Authorization"] = string.format("Bearer %s", tokens[thread_user_index])
        })
    end
end

response = function(status, headers, body)
    -- 登录成功后获取token
    if not tokens[thread_user_index] and status == 200 and headers["X-Jwt-Token"] then
        tokens[thread_user_index] = headers["X-Jwt-Token"]
        print(string.format("✓ 用户 %s 成功获取到认证令牌", thread_user.email))
    end
    
    -- 记录错误情况
    if status ~= 200 then
        print(string.format("❌ 用户 %s 请求失败. 状态码: %d", 
                          thread_user.email, status))
        if body then
            print("返回内容:", body:sub(1, 100))
        end
    end
end 