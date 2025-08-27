const http = require('http');
const fs = require('fs');
const path = require('path');

const server = http.createServer((req, res) => {
    if (req.url === '/heatmap.html' || req.url === '/') {
        fs.readFile(path.join(__dirname, 'heatmap.html'), (err, data) => {
            if (err) {
                res.writeHead(404);
                res.end('File not found');
                return;
            }
            res.writeHead(200, { 'Content-Type': 'text/html' });
            res.end(data);
        });
    } else {
        res.writeHead(404);
        res.end('Not found');
    }
});

server.listen(3000, () => {
    console.log('🌐 Web server running at http://localhost:3000');
    console.log('🗺️ Heatmap available at http://localhost:3000/heatmap.html');
});