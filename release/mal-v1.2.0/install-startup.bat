@echo off
cd /d "%~dp0"

:: Check if exe exists
if not exist "%~dp0mal.exe" (
    echo [ERROR] mal.exe not found!
    echo Please make sure this script is in the same folder as mal.exe
    pause
    exit /b 1
)

set STARTUP_DIR=%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup
set LINK_PATH=%STARTUP_DIR%\MAL.lnk

echo ========================================
echo   Anime Collection - Auto-start Setup
echo ========================================
echo.
echo   Creating startup shortcut...
echo   Target: %~dp0start.vbs
echo   Link:   %STARTUP_DIR%

powershell -Command ^
  "$ws = New-Object -ComObject WScript.Shell; ^
   $s = $ws.CreateShortcut('%LINK_PATH%'); ^
   $s.TargetPath = '%~dp0start.vbs'; ^
   $s.WorkingDirectory = '%~dp0'; ^
   $s.Description = 'Anime Collection'; ^
   $s.Save()"

if %ERRORLEVEL% NEQ 0 (
    echo [ERROR] Failed to create shortcut!
    pause
    exit /b 1
)

echo.
echo   [OK] Auto-start enabled!
echo.
echo   The server will start silently on next boot.
echo   Open http://localhost:2233 to use.
echo.
echo   ----------------------------------------
echo   To disable auto-start:
echo     - Run: uninstall-startup.bat
echo     - Or: Win+R, "shell:startup", delete the shortcut
echo   ----------------------------------------
echo.
pause
