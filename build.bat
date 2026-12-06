@echo off
setlocal
cd /d "%~dp0"

echo Building NFS13RPC...

where windres >nul 2>nul
if %errorlevel%==0 (
    echo Generating winres.syso from winres.rc...
    windres -F pe-x86-64 -i winres.rc -o winres.syso
    if errorlevel 1 goto :error
) else (
    echo [WARN] windres not found - using existing winres.syso.
)

if not exist release mkdir release
if not exist release\img mkdir release\img

go build -trimpath -ldflags "-H=windowsgui -s -w" -o release\NFS13RPC.exe .
if errorlevel 1 goto :error

copy /y README.md release\ >nul
copy /y TROUBLESHOOTING.md release\ >nul
copy /y LICENSE release\ >nul
copy /y VEHICLESFOLDERFILES.txt release\ >nul
copy /y img\*.png release\img\ >nul
copy /y img\*.ico release\img\ >nul

echo.
echo [OK] Build complete: release\NFS13RPC.exe
echo.
pause
exit /b 0

:error
echo.
echo [ERROR] Build failed.
pause
exit /b 1
