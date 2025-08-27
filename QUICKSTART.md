# 🚀 Quick Start Guide

## Simple Setup (Recommended)

### 1. Run the Simple Server
```bash
# Double-click or run in terminal
run_simple.bat
```

### 2. Open Your Browser
- Go to: **http://localhost:8090**
- You'll see the live blockchain intelligence heatmap

### 3. What You'll See
- 🌍 **Interactive World Map** with curved transaction flows
- 📊 **Live Statistics** panel on the left
- 🚨 **Real-time Transaction Feed** on the right
- ⚡ **Animated Attack Lines** showing transaction flows between countries

## Features

### Transaction Types
- 🐋 **Whale Transactions** ($1M+) - Pink lines
- 🔒 **VPN/Tor Transactions** - Red lines  
- 🌪️ **Mixer Transactions** - Purple lines
- ⚠️ **Suspicious Activity** - Orange lines
- 💰 **Regular Transactions** - Cyan lines

### Real-time Data
- Live transaction generation every 2-5 seconds
- Geographic distribution across 10+ countries
- Realistic transaction amounts and patterns
- WebSocket-based real-time updates

## Advanced Setup (Full System)

If you want the complete system with database and NATS:

### 1. Install Dependencies
```bash
# Install Go 1.21+
# Install PostgreSQL (optional)
# Install NATS Server (optional)
```

### 2. Run Full System
```bash
start.bat
```

### 3. Access Points
- **Dashboard**: http://localhost:8090
- **API**: http://localhost:8090/api/v1
- **WebSocket**: ws://localhost:8090/ws

## Troubleshooting

### Port Already in Use
```bash
# Kill existing processes
taskkill /f /im go.exe
```

### Go Not Found
- Install Go from: https://golang.org/dl/
- Add Go to your PATH

### Browser Issues
- Try Chrome/Firefox
- Disable ad blockers
- Check browser console for errors

## Customization

### Change Countries
Edit `countryCoords` in `heatmap.html`:
```javascript
let countryCoords = {
    'US': [-95, 37],
    'CN': [104, 35],
    // Add more countries...
};
```

### Modify Transaction Types
Edit `generateTransaction()` in `simple_server.go`:
```go
// Add new transaction types
case 4: // Custom type
    tx.Tags = append(tx.Tags, "custom")
    tx.USD = 75000
```

### Change Update Frequency
Modify the sleep duration in `generateTransactions()`:
```go
time.Sleep(time.Duration(1+rand.Intn(2)) * time.Second) // Faster updates
```

## Architecture

```
[Simple Server] → [WebSocket] → [Frontend]
      ↓              ↓             ↓
[Data Generator] → [Real-time] → [Visualization]
```

The simple server generates realistic blockchain transaction data and broadcasts it via WebSocket to the frontend for real-time visualization.

## Next Steps

1. **Customize the data** - Add your own transaction patterns
2. **Extend the UI** - Add more panels and visualizations  
3. **Add persistence** - Connect to a real database
4. **Scale up** - Add multiple data sources and collectors

Enjoy your blockchain intelligence system! 🎯