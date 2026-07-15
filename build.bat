@echo off
chcp 65001 >nul
echo ========================================
echo    🌸 番剧收藏库 — 一键构建
echo ========================================
echo.

cd /d "%~dp0"

echo [1/2] 构建前端...
cd frontend
call npm run build
if %ERRORLEVEL% NEQ 0 (
    echo ❌ 前端构建失败！
    pause
    exit /b 1
)
cd ..

echo.
echo [2/2] 编译 Go 后端（内嵌前端）...
go build -ldflags="-s -w" -o mal.exe .
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Go 编译失败！
    pause
    exit /b 1
)

echo.
echo ========================================
echo    ✅ 构建完成！
echo    输出: mal.exe
echo    大小: %~z0 字节（仅在已有 exe 时显示）
echo ========================================
echo.
echo 双击 start.bat 启动服务，或直接运行 mal.exe
echo.
pause
