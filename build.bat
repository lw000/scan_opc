@echo off
echo ================================
echo    OPC UA Scanner - Build Script
echo ================================
echo.

echo [1/2] Checking code...
go vet ./...
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Code check failed!
    pause
    exit /b 1
)
echo [OK] Code check passed
echo.

echo [2/2] Building (with race detection)...
@REM set CGO_ENABLED=1
go build -o scan_opc.exe
if %ERRORLEVEL% neq 0 (
    echo [ERROR] Build failed!
    pause
    exit /b 1
)
echo [OK] Build succeeded: scan_opc.exe
echo.
echo ================================
echo    Build completed!
echo ================================
pause
