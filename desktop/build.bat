@echo off
rem Builds PrintFins.exe from the current web\ folder. Needs Go: https://go.dev/dl/
cd /d "%~dp0"
if exist web rmdir /s /q web
xcopy /e /i /q ..\web web >nul || exit /b 1
copy /y ..\LICENSE web\LICENSE.txt >nul || exit /b 1
go build -trimpath -ldflags "-H windowsgui" -o PrintFins.exe . || exit /b 1
echo Built %~dp0PrintFins.exe
