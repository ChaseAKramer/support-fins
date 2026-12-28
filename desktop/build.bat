@echo off
rem Builds PrintFins.exe from the current web\ folder. Needs Go: https://go.dev/dl/
cd /d "%~dp0"
go run ./pack || exit /b 1
go build -trimpath -ldflags "-s -w -H windowsgui" -o PrintFins.exe . || exit /b 1
echo Built %~dp0PrintFins.exe
