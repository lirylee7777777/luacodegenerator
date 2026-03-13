@echo off
REM Lua Code Generator Build Script for Windows
echo Building luagen.exe...
go build -o luagen.exe ./cmd/luagen
if %ERRORLEVEL% EQU 0 (
    echo Build successful! Output: luagen.exe
) else (
    echo Build failed with error code %ERRORLEVEL%
    exit /b %ERRORLEVEL%
)
