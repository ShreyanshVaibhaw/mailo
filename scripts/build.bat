@echo off
setlocal

echo === Mailo Build Script ===
echo.

:: Set build variables
set BINARY=mailo.exe
set LDFLAGS=-s -w -H windowsgui

:: Check Go installation
where go >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo Error: Go is not installed or not in PATH
    exit /b 1
)

:: Display Go version
go version
echo.

:: Tidy dependencies
echo [1/3] Tidying dependencies...
go mod tidy
if %ERRORLEVEL% neq 0 (
    echo Error: go mod tidy failed
    exit /b 1
)

:: Run tests
echo [2/3] Running tests...
go test ./... -count=1 -timeout=60s
if %ERRORLEVEL% neq 0 (
    echo Warning: some tests failed
)

:: Build
echo [3/3] Building %BINARY%...
go build -ldflags="%LDFLAGS%" -o build\%BINARY% .
if %ERRORLEVEL% neq 0 (
    echo Error: build failed
    exit /b 1
)

echo.
echo Build complete: build\%BINARY%
for %%A in (build\%BINARY%) do echo Size: %%~zA bytes

endlocal
