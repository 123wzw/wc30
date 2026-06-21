@echo off
chcp 65001 >nul
echo ========================================
echo   流媒体网关 - 前端构建脚本
echo ========================================
echo.

cd /d "%~dp0\frontend"

where node >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 未检测到 Node.js
    pause
    exit /b 1
)

if not exist node_modules (
    echo [信息] 正在安装依赖...
    call npm install
)

echo [信息] 正在构建前端...
call npm run build
if %errorlevel% neq 0 (
    echo [错误] 构建失败
    pause
    exit /b 1
)

echo.
echo [成功] 前端构建完成，产物在 frontend/dist 目录
echo [提示] 启动后端后访问: http://localhost:8080/frontend
pause
