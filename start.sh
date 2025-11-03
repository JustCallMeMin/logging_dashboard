#!/bin/bash

echo "🚀 Starting Logging Dashboard..."
echo ""

# Check if backend is running
if lsof -ti:8080 > /dev/null 2>&1; then
    echo "✅ Backend đang chạy tại port 8080"
else
    echo "📦 Starting Backend..."
    cd "$(dirname "$0")"
    make run-backend &
    BACKEND_PID=$!
    echo "Backend started with PID: $BACKEND_PID"
    sleep 2
fi

# Check if frontend dependencies exist
if [ ! -d "frontend/node_modules" ]; then
    echo "📦 Installing frontend dependencies..."
    make install-frontend
fi

# Start frontend
echo "🎨 Starting Frontend..."
cd "$(dirname "$0")/frontend"
npm run dev





