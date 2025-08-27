@echo off
echo 🚀 Starting Simple Blockchain Intelligence System...
echo.

REM Initialize Go modules if needed
if not exist go.sum (
    echo 📦 Initializing Go modules...
    go mod tidy
)

echo 🌐 Starting server with live transaction data...
echo.
echo ✅ Server will be available at: http://localhost:8090
echo 🗺️ Heatmap will show live blockchain intelligence data
echo.
echo Press Ctrl+C to stop the server
echo.

go run simple_server.go