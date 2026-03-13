@echo off
REM Lua Code Generator - 格式化生成的绑定代码 (Windows)
REM 此脚本会格式化 lua_bindings 目录下的所有 Go 代码

setlocal enabledelayedexpansion

set BINDINGS_DIR=.\lua_bindings

echo ========================================
echo 格式化生成的绑定代码
echo ========================================
echo.

REM 检查目录是否存在
if not exist "%BINDINGS_DIR%" (
    echo 错误: 绑定目录不存在: %BINDINGS_DIR%
    echo 请先运行 luagen 生成绑定代码
    exit /b 1
)

REM 检查是否安装了 goimports
where goimports >/dev/null 2>&1
if %ERRORLEVEL% EQU 0 (
    set FORMAT_TOOL=goimports
    echo 使用 goimports 格式化工具...
) else (
    REM 检查 gofmt
    where gofmt >/dev/null 2>&1
    if %ERRORLEVEL% EQU 0 (
        set FORMAT_TOOL=gofmt
        echo 使用 gofmt 格式化工具...
        echo 提示: 安装 goimports 可以获得更好的格式化效果
        echo   安装命令: go install golang.org/x/tools/cmd/goimports@latest
    ) else (
        echo 错误: 未找到格式化工具
        echo 请安装 gofmt ^(Go 自带^) 或 goimports
        exit /b 1
    )
)

echo.
echo 正在格式化 Go 文件...
echo.

set TOTAL_FILES=0
set FORMATTED_FILES=0

REM 遍历所有 .go 文件
for /r "%BINDINGS_DIR%" %%f in (*.go) do (
    set /a TOTAL_FILES+=1
    set "filepath=%%f"
    set "relpath=!filepath:%CD%\=!"
    
    if "!FORMAT_TOOL!"=="goimports" (
        echo   格式化: !relpath! ...
        goimports -w "%%f" >/dev/null 2>&1
        if !ERRORLEVEL! EQU 0 (
            echo     ✓
            set /a FORMATTED_FILES+=1
        ) else (
            echo     ✗
        )
    ) else (
        echo   格式化: !relpath! ...
        gofmt -w "%%f" >/dev/null 2>&1
        if !ERRORLEVEL! EQU 0 (
            echo     ✓
            set /a FORMATTED_FILES+=1
        ) else (
            echo     ✗
        )
    )
)

echo.
echo ========================================
echo 格式化完成！
echo ========================================
echo.
echo 总计文件: %TOTAL_FILES%
echo 成功格式化: %FORMATTED_FILES%
echo.

if %FORMATTED_FILES%==%TOTAL_FILES% (
    echo ✓ 所有文件格式化成功！
    echo.
    echo 下一步:
    echo   1. 验证代码: go build .\lua_bindings\...
    echo   2. 运行测试: go test .\lua_bindings\...
) else (
    echo ⚠ 部分文件格式化失败
    echo 请检查上述错误信息
)
echo.

endlocal
