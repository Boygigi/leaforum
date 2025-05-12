-- Feed压测脚本，需要先登录获取token，然后访问feed接口
-- 注意：确保数据库中存在该用户

-- 初始状态变量
token = nil
path = "/users/login"
method = "POST"

wrk.headers["Content-Type"] = "application/json"

-- 登录请求体，确保此用户存在于系统中
login_body = '{"email":"updated@example.com", "password": "NewPassword123"}'

request = function()
    -- 如果已经有token，就访问feed接口，否则先登录
    if token then
        -- 有随机性的分页参数，更接近真实场景
        local offset = math.random(0, 100)
        local limit = math.random(10, 50)
        
        -- 构建feed请求的路径（带分页参数）
        local feed_path = string.format("/feeds?offset=%d&limit=%d", offset, limit)
        
        -- 返回带有授权头的feed请求
        return wrk.format("GET", feed_path, {
            ["Content-Type"] = "application/json",
            ["Authorization"] = string.format("Bearer %s", token)
        })
    else
        -- 返回登录请求
        return wrk.format(method, path, wrk.headers, login_body)
    end
end

response = function(status, headers, body)
    -- 登录成功后获取token
    if not token and status == 200 and headers["X-Jwt-Token"] then
        token = headers["X-Jwt-Token"]
        print("✓ 成功获取到认证令牌")
    end
    
    -- 记录错误情况
    if status ~= 200 then
        print("❌ 请求失败. 状态码:", status)
        if body then
            print("返回内容:", body:sub(1, 100)) -- 只打印前100个字符避免输出过多
        end
    end
end 