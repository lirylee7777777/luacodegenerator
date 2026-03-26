# HttpServer

Go + Lua 实现的轻量级 HTTP 服务器，用于验证 HTTP、fmt、url 等 Go 官方库的绑定代码。

## 特性

- 使用 Lua 虚拟机池机制，完美兼容 Go 多线程环境
- 展示了如何使用项目生成的 Go 标准库绑定
- 支持动态路由和静态文件服务

# 编译、构建
```shell
go build
```

# 运行
```shell
./httpServer.exe
```

# 静态文件目录

将你的静态文件（HTML、CSS、JS、图片等）放在 static 目录中。

例如：
- static/index.html
- static/style.css
- static/script.js
- static/images/logo.png

通过以下 URL 访问：
http://localhost:8080/static/文件名

# 访问服务器

- 打开浏览器访问：http://localhost:8080
- 测试各个端点：
 1. http://localhost:8080/hello
 2. http://localhost:8080/hello?name=张三
 3. http://localhost:8080/time
 4. http://localhost:8080/health

# 使用的绑定

- `net/lua_http` - HTTP 服务器
- `net/lua_url` - URL 解析
- `lua_fmt` - 格式化输出
- `lua_time` - 时间处理