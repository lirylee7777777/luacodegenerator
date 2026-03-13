# HttpServer

go+lua实现的轻量级http服务器，用于验证http、fmt、url等原生go库的绑定代码

# 编译、构建
```shell
go build
```

# 运行
```shell
.\httpServer.exe
```

# 静态文件目录

将你的静态文件（HTML、CSS、JS、图片等）放在这个目录中。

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