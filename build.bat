@echo off
setlocal

set VERSION=1.0.0
set COMMIT=%~1
if "%COMMIT%"=="" set COMMIT=dev

echo Building QuickFS v%VERSION% (%COMMIT%)

set BASEDIR=%~dp0
set BINDIR=%BASEDIR%bin
set OUTDIR=%BINDIR%

mkdir "%BINDIR%" 2>nul

echo.
echo === Building for Windows ===
set GOOS=windows
set GOARCH=amd64
call :build quickfs-windows-amd64.exe

echo.
echo === Building for Linux ===
set GOOS=linux
set GOARCH=amd64
call :build quickfs-linux-amd64

set GOARCH=arm64
call :build quickfs-linux-arm64

echo.
echo === Building for macOS ===
set GOOS=darwin
set GOARCH=amd64
call :build quickfs-darwin-amd64

set GOARCH=arm64
call :build quickfs-darwin-arm64

echo.
echo Build complete! Binaries in: %OUTDIR%
dir /b "%BINDIR%"

exit /b 0

:build
set OUTPUT=%OUTDIR%\%~1
echo Building %GOOS%/%GOARCH%...
go build -ldflags="-s -w -X main.version=%VERSION% -X main.commit=%COMMIT%" -o "%OUTPUT%" ./cmd/quickfs
if errorlevel 1 (
    echo Failed to build %GOOS%/%GOARCH%
    exit /b 1
)
echo   - %OUTPUT%
exit /b 0
