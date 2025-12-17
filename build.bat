@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

echo ========================================
echo   CSV Viewer 构建脚本
echo ========================================
echo.

:: 检查 Wails 是否安装
where wails >nul 2>nul
if %errorlevel% neq 0 (
    echo [错误] 未找到 Wails CLI
    echo 请先安装: go install github.com/wailsapp/wails/v2/cmd/wails@latest
    pause
    exit /b 1
)

:: 检查 Go 是否安装
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [错误] 未找到 Go
    echo 请先安装 Go 1.21+
    pause
    exit /b 1
)

:: 检查 Node.js 是否安装
where node >nul 2>nul
if %errorlevel% neq 0 (
    echo [错误] 未找到 Node.js
    echo 请先安装 Node.js 18+
    pause
    exit /b 1
)

:: 显示版本信息
echo [信息] 环境检查通过
for /f "tokens=*" %%i in ('go version') do echo   Go: %%i
for /f "tokens=*" %%i in ('node --version') do echo   Node.js: %%i
for /f "tokens=*" %%i in ('wails version') do echo   Wails: %%i
echo.

:: 安装前端依赖
echo [1/3] 安装前端依赖...
cd frontend
call npm install --silent
if %errorlevel% neq 0 (
    echo [错误] 前端依赖安装失败
    cd ..
    pause
    exit /b 1
)
cd ..
echo   完成
echo.

:: 构建应用
echo [2/3] 构建应用...
wails build
if %errorlevel% neq 0 (
    echo [错误] 构建失败
    pause
    exit /b 1
)
echo   完成
echo.

:: 显示构建结果
echo [3/3] 构建完成!
echo.
echo 输出目录: build\bin\
echo.
dir /b build\bin\*.exe 2>nul
echo.
echo ========================================
echo   构建成功!
echo ========================================

pause
