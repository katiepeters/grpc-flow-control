#!/bin/bash

# Quick test with smaller data size for rapid iteration
# Usage: ./quick-test.sh [unbounded|static]

MODE=${1:-unbounded}

if [ "$MODE" = "unbounded" ]; then
    echo "Starting server with BDP enabled (unbounded buffer)..."
    ./server -delay=2000 -log-interval=100 &
    SERVER_PID=$!
elif [ "$MODE" = "static" ]; then
    echo "Starting server with static windows (bounded buffer)..."
    ./server -delay=20 -static-window=true -window-size=65536 -log-interval=100 &
    SERVER_PID=$!
else
    echo "Usage: $0 [unbounded|static]"
    exit 1
fi

sleep 2

echo "Sending 100MB of data..."
./client -total-mb=100 -chunk-size=65536

sleep 1
kill $SERVER_PID 2>/dev/null
wait $SERVER_PID 2>/dev/null
