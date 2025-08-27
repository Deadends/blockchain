@echo off
echo 🚀 Starting Blockchain Intelligence System...

REM Start NATS server in background (if available)
start /B nats-server -p 4222 2>nul

REM Wait a moment for NATS to start
timeout /t 2 /nobreak >nul

REM Start the main application
echo 📊 Starting main application...
start /B go run cmd/main.go

REM Wait for main app to start
timeout /t 3 /nobreak >nul

REM Start data simulator
echo 🎲 Starting data simulator...
start /B go run cmd/data_simulator.go

echo ✅ All services started!
echo 🌐 Dashboard: http://localhost:8090
echo 🗺️ Heatmap: http://localhost:8090 (or open heatmap.html directly)
echo.
echo Press any key to stop all services...
pause >nul

REM Kill all background processes
taskkill /f /im go.exe 2>nul
taskkill /f /im nats-server.exe 2>nul
echo 🛑 All services stopped.