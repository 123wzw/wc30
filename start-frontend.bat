@echo off
chcp 65001 >nul
echo ========================================
echo   流媒体网关 - 前端启动脚本 (开发模式)
echo ========================================
echo.

cd /d "%~dp0\frontend"

where node >nul 2>&1
if %errorlevel% neq 0 (
    echo [错误] 未检测到 Node.js，请先安装 Node.js 16+
    pause
    exit /b 1
)

if not exist node_modules (
    echo [信息] 首次启动，正在安装依赖...
    call npm install
    if %errorlevel% neq 0 (
        echo [错误] 依赖安装失败
        pause
        exit /b 1
    )
)

echo.
echo [信息] 正在启动前端开发服务器...
echo [提示] 请确保后端已在 8080 端口启动
echo [提示] 访问: http://localhost:5173
echo.
call npm run dev
pause
