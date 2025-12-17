@echo off
setlocal enabledelayedexpansion

echo ========================================
echo   CSV Viewer Build Script
echo ========================================
echo.

:: Check Wails
where wails >nul 2>nul
if %errorlevel% neq 0 (
    echo [ERROR] Wails CLI not found
    echo Install: go install github.com/wailsapp/wails/v2/cmd/wails@latest
    pause
    exit /b 1
)

:: Check Go
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo [ERROR] Go not found
    pause
    exit /b 1
)

:: Check Node.js
where node >nul 2>nul
if %errorlevel% neq 0 (
    echo [ERROR] Node.js not found
    pause
    exit /b 1
)

echo [INFO] Environment OK
echo.

:: Update app icon
echo [1/4] Updating app icon...
copy /Y logo.png build\appicon.png >nul
wails generate icons >nul 2>nul
copy /Y logo.ico build\windows\icon.ico >nul
echo   Done
echo.

:: Install frontend dependencies
echo [2/4] Installing frontend dependencies...
cd frontend
call npm install --silent
if %errorlevel% neq 0 (
    echo [ERROR] npm install failed
    cd ..
    pause
    exit /b 1
)
cd ..
echo   Done
echo.

:: Build
echo [3/4] Building...
wails build
if %errorlevel% neq 0 (
    echo [ERROR] Build failed
    pause
    exit /b 1
)
echo   Done
echo.

:: Result
echo [4/4] Build complete!
echo.
echo Output: build\bin\
dir /b build\bin\*.exe 2>nul
echo.
echo ========================================
echo   Success!
echo ========================================

pause
