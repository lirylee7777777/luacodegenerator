require("fmt")
require("http")
require("time")
require("url")
require("utils")

-- go端检测到名为"Async"的上值后，用新虚拟机执行回调
-- 用新虚拟机执行回调时，会创建新的函数对象*lua.LFunction，并拷贝闭包值
local function Async(Async)
    return function(...)
        return Async(...)
    end
end

-- 多线程执行的回调，无法直接和主线程虚拟机进行数据交互
-- 需借助channel
local function AscynWithChannel(Async, ch)
    return function(...)
        return Async(ch, ...)
    end
end

---homeHandler
---@param w http.ResponseWriter
---@param r http.Request
local function homeHandler(ch, w, r)
    if r.URL.Path ~= "/" then
        http.NotFound(w, r)
        return
    end
    local html = [[
    <!DOCTYPE html>
    <html>
    <head>
        <title>Go Web 服务器</title>
        <style>
            body {
                font-family: Arial, sans-serif;
                max-width: 800px;
                margin: 0 auto;
                padding: 20px;
                background-color: #f5f5f5;
            }
            .container {
                background: white;
                padding: 30px;
                border-radius: 10px;
                box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            }
            h1 { color: #333; }
            .endpoint {
                background: #f8f9fa;
                padding: 10px;
                margin: 10px 0;
                border-left: 4px solid #007bff;
            }
        </style>
    </head>
    <body>
        <div class="container">
            <h1>🚀 Go HTTP 服务器</h1>
            <p>这是一个基于 Go 的简单 Web 服务器</p>

            <h2>📡 可用端点:</h2>
            <div class="endpoint">
                <strong><a href="/hello">/hello</a></strong> - 问候页面
            </div>
            <div class="endpoint">
                <strong><a href="/time">/time</a></strong> - 当前时间
            </div>
            <div class="endpoint">
                <strong><a href="/health">/health</a></strong> - 健康检查
            </div>
            <div class="endpoint">
                <strong><a href="/static/">/static/</a></strong> - 静态文件目录
            </div>
        </div>
    </body>
    </html>
        ]]

    w:Header():Set("Content-Type", "text/html; charset=utf-8")
    fmt.Fprint(w, html)
    fmt.Printf("[子线程%s]: homeHandler执行完成\n", utils.DebugLStatePtr())
    ch:send("homeHandler执行完成")
end

---homeHandler
---@param w http.ResponseWriter
---@param r http.Request
local function helloHandler(ch, w, r)
    local url0 = r.URL -- 这里实际取到的userdata，其原表是luar。因为url.URL类并不在http包中
    -- local url1 = url.URL.NewFromUserData(url0) -- 这里借助url包。获取一个原表为url.URL的新userdata
    local url1 = url0
    local name = url1:Query():Get("name")
    if name == "" then
        name = "访客"
    end
    local response = fmt.Sprintf([[
<!DOCTYPE html>
<html>
<head>
    <title>问候页面</title>
    <style>
        body { font-family: Arial, sans-serif; padding: 40px; }
        h1 { color: #2c3e50; }
    </style>
</head>
<body>
    <h1>👋 你好, %s!</h1>
    <p>欢迎来到 Go Web 服务器</p>
    <p><a href="/">返回首页</a></p>
</body>
</html>
    ]], name)

    w:Header():Set("Content-Type", "text/html; charset=utf-8")
    fmt.Fprint(w, response)
    fmt.Printf("[子线程%s]: helloHandler执行完成\n", utils.DebugLStatePtr())
    ch:send("helloHandler执行完成")
end

---homeHandler
---@param w http.ResponseWriter
---@param r http.Request
local function timeHandler(ch, w, r)
    local currentTime = time.Now():Format("2006-01-02 15:04:05")
    local response = fmt.Sprintf([[
<!DOCTYPE html>
<html>
<head>
    <title>当前时间</title>
    <style>
        body { font-family: Arial, sans-serif; padding: 40px; }
        .time {
            font-size: 2em;
            color: #e74c3c;
            font-weight: bold;
        }
    </style>
</head>
<body>
    <h1>⏰ 当前时间:</h1>
    <div class="time">%s</div>
    <p><a href="/">返回首页</a></p>
</body>
</html>
    ]], currentTime)

    w:Header():Set("Content-Type", "text/html; charset=utf-8")
    fmt.Fprint(w, response)
    fmt.Printf("[子线程%s]: timeHandler执行完成\n", utils.DebugLStatePtr())
    ch:send("timeHandler执行完成")
end

---homeHandler
---@param w http.ResponseWriter
---@param r http.Request
local function healthHandler(ch, w, r)
    w:Header():Set("Content-Type", "application/json")
    fmt.Fprintf(w, [[{"status": "healthy", "timestamp": "%s"}]], time.Now():Format(time.RFC3339))
    fmt.Printf("[子线程%s]: healthHandler执行完成\n", utils.DebugLStatePtr())
    ch:send("healthHandler执行完成")
end


local function main()
    -- 获取来自Handle线程的数据
    local ch_handle = channel.make(4)

    -- 定义路由和处理函数
    http.HandleFunc("/", AscynWithChannel(homeHandler, ch_handle))
    http.HandleFunc("/hello", AscynWithChannel(helloHandler, ch_handle))
    http.HandleFunc("/time", AscynWithChannel(timeHandler, ch_handle))
    http.HandleFunc("/health", AscynWithChannel(healthHandler, ch_handle))

    local httpDir = http.Dir.NewFromJson("\"./static\"") -- 底层通过json.Unmarshal将字符串解析到*http.Dir指针上，最终获取一个持有*http.Dir指针的userdata
    -- 静态文件服务
    local fs = http.FileServer(httpDir)
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    -- 服务器配置
    local server = http.Server.NewFromTable({
        Addr = ":8080",
        Handler = nil,
        ReadTimeout = 10 * time.Second,
        WriteTimeout = 10 * time.Second,
        IdleTimeout = 60 * time.Second,
    })

    fmt.Println("🚀 服务器启动在 http://localhost:8080")
    fmt.Println("📌 可用端点:")
    fmt.Println("  • /           - 主页")
    fmt.Println("  • /hello      - 问候页面")
    fmt.Println("  • /time       - 当前时间")
    fmt.Println("  • /health     - 健康检查")
    fmt.Println("  • /static/*   - 静态文件")

    -- 子线程启动监听
    local ch_exit = channel.make()
    local listen = function(server, ch_exit)
        fmt.Printf("[子线程%s]: 启动监听\n", utils.DebugLStatePtr())
        local err = server:ListenAndServe()
        if err ~= nil then
            fmt.Printf("❌ 服务器启动失败: %v\n", err)
        end
        ch_exit:send(err)
    end
    utils.AsyncRunSingle(listen, server, ch_exit)

    -- 主线程轮询
    local exit = false
    while not exit do
        channel.select(
            { "|<-", ch_handle, function(ok, data)
                if ok then
                    fmt.Printf("[主线程%s]: 收到数据: %v\n", utils.DebugLStatePtr(), data)
                end
            end },
            { "|<-", ch_exit, function(ok, v)
                print("exit", v)
                exit = true
            end }
        )
    end
end

main()
