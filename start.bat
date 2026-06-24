@echo off
REM 内存取证工具启动脚本 (Windows)
REM 用法: 双击运行 或 start.bat [stop]
REM 将 dist/ 文件夹放在 server.exe 同目录下即可

setlocal enabledelayedexpansion
set "SCRIPT_DIR=%~dp0"
cd /d "%SCRIPT_DIR%"

if /i "%1"=="stop" goto :stop

:start
echo === 启动内存取证工具 ===
echo   目录: %SCRIPT_DIR%

REM 检查 dist 目录
if not exist "dist\" (
    echo ERROR: dist 目录不存在，请将前端 dist/ 放在 server.exe 同目录
    pause
    exit /b 1
)

REM 创建必要目录
if not exist "file" mkdir file
if not exist "uploads" mkdir uploads

REM 停止已有进程
taskkill /fi "WINDOWTITLE eq nettools-backend" /f 2>nul
timeout /t 1 /nobreak >nul

echo   启动后端...
start "nettools-backend" /MIN "server.exe"
echo   后端: http://localhost:8080

timeout /t 2 /nobreak >nul
echo.
echo === 状态检查 ===
curl -s http://localhost:8080/api/settings 2>nul | find "vol2_path" >nul && echo   后端 OK || echo   后端可能未启动，请查看日志
echo.
echo 打开浏览器访问 http://localhost:8080
echo 配置 vol2/vol3 路径: 左侧 ^> 配置 面板
goto :eof

:stop
echo 停止服务...
taskkill /fi "WINDOWTITLE eq nettools-backend" /f 2>nul
echo 服务已停止
goto :eof

:eof
endlocal
