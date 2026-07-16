@echo off
cd /d "%~dp0"

echo.
echo   ~~~ Anime Collection ~~~
echo.
echo Starting server silently...
start "" /B "%~dp0mal.exe"
timeout /t 2 /nobreak >nul

echo   Server is running!
echo   Local:  http://localhost:2233
echo.

for /f "tokens=2 delims=:" %%a in ('ipconfig ^| findstr /c:"IPv4"') do (
    if not "%%a"=="" (
        set IP=%%a
        goto :found_ip
    )
)
:found_ip
set IP=%IP: =%
if not "%IP%"=="" (
    echo   LAN:    http://%IP%:2233
)

echo.
echo   Closing this window will NOT stop the server.
echo   To stop: Task Manager -^> End mal.exe
echo.
pause
