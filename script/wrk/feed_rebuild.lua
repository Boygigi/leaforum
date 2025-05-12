-- Feed重建压测脚本
-- 需要先登录获取token，然后测试feed重建功能

-- 初始状态变量
token = nil
path = "/users/login"
method = "POST"

wrk.headers["Content-Type"] = "application/json"

-- 登录请求体，确保此用户存在于系统中
login_body = '{"email":"updated@example.com", "password": "NewPassword123"}'

request = function()
    -- 如果已经有token，请求重建feed，否则先登录
    if token then
        -- 随机重建天数
        local since_days = math.random(7, 30)
        
        -- 重建feed的请求体
        local rebuild_body = string.format('{"since_days": %d}', since_days)
        
        -- 返回带有授权头的重建feed请求
        return wrk.format("POST", "/feeds/rebuild", {
            ["Content-Type"] = "application/json",
            ["Authorization"] = string.format("Bearer %s", token)
        }, rebuild_body)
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