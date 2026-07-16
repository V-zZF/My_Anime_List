@echo off

set STARTUP_DIR=%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup
set LINK_PATH=%STARTUP_DIR%\MAL.lnk

echo ========================================
echo   Anime Collection - Remove Auto-start
echo ========================================
echo.

if exist "%LINK_PATH%" (
    del /f "%LINK_PATH%"
    if %ERRORLEVEL% EQU 0 (
        echo   [OK] Auto-start has been removed.
        echo.
        echo   The server will NOT start automatically anymore.
        echo   You can still start it manually with start.bat
    ) else (
        echo   [FAIL] Could not remove shortcut.
        echo   Please do it manually:
        echo     1. Win+R, type "shell:startup", press Enter
        echo     2. Delete the "MAL" shortcut
    )
) else (
    echo   [INFO] No auto-start entry found.
    echo   It may have already been removed.
)

echo.
echo   Note: This does NOT stop a running server.
echo   To stop it: Task Manager -^> End mal.exe
echo.
pause
