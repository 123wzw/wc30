@echo off
chcp 65001 >nul
echo ========================================
echo   流媒体网关 - 后端启动脚本
echo ========================================
echo.

where ffmpeg >nul 2>&1
if %errorlevel% neq 0 (
    echo [警告] 未检测到 ffmpeg，请确保已安装并添加到 PATH
    echo.
)

cd /d "%~dp0\backend"

echo [信息] 正在初始化 Go 模块...
go mod tidy
if %errorlevel% neq 0 (
    echo [错误] go mod tidy 失败
    pause
    exit /b 1
)

echo [信息] 正在编译后端服务...
go build -o ../stream-gateway.exe ./cmd/server
if %errorlevel% neq 0 (
    echo [错误] 编译失败
    pause
    exit /b 1
)

echo.
echo [成功] 编译完成，正在启动后端服务...
echo [提示] 服务监听端口: 8080
echo [提示] 前端访问: http://localhost:8080/frontend (需先构建前端)
echo [提示] 直接开发模式: http://localhost:5173 (需运行前端 dev)
echo.
cd /d "%~dp0"
stream-gateway.exe
pause
