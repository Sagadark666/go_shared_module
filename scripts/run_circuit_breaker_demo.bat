@echo off
REM Circuit Breaker Test Script for Windows

echo 🔧 Building Circuit Breaker Demo...

REM Go to go_shared_module directory
cd /d "%~dp0\.."

REM Build the demo
echo 📦 Building demo...
go mod tidy
go build -o circuit_breaker_demo.exe .\examples\circuit_breaker_demo.go

if %ERRORLEVEL% == 0 (
    echo ✅ Build successful!
    echo.
    echo 🚀 Running demo...
    echo 📝 Note: Demo will simulate service failures to show circuit breaker behavior
    echo.
    
    REM Set environment variables for demo
    set CIRCUIT_BREAKER_ENABLED=true
    set CIRCUIT_BREAKER_MAX_FAILURES=3
    set CIRCUIT_BREAKER_TIMEOUT=5s
    set CIRCUIT_BREAKER_LOGGING=true
    
    REM Run the demo
    circuit_breaker_demo.exe
    
    echo.
    echo 🧹 Cleaning up...
    del circuit_breaker_demo.exe
) else (
    echo ❌ Build failed!
    exit /b 1
)
