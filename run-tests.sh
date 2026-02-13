#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}gRPC Flow Control Test Suite${NC}"
echo -e "${YELLOW}========================================${NC}"
echo ""
echo "This script will run two tests to demonstrate:"
echo "1. PROBLEM: Unbounded buffer with BDP enabled"
echo "2. SOLUTION: Bounded buffer with static windows"
echo ""
echo "Each test will:"
echo "  - Start a server in the background"
echo "  - Send 500MB of data via a client"
echo "  - Show memory stats during upload"
echo ""
read -p "Press Enter to start tests..."

# Test 1: Unbounded buffer (BDP enabled)
echo ""
echo -e "${RED}========================================${NC}"
echo -e "${RED}TEST 1: Unbounded Buffer (BDP Enabled)${NC}"
echo -e "${RED}========================================${NC}"
echo "Server config: delay=20ms, BDP enabled (windows grow to 16MB)"
echo "Expected: Heap grows to 500MB-2GB+"
echo ""

# Start server
./server -delay=20 -log-interval=500 > test1-server.log 2>&1 &
SERVER_PID=$!
sleep 2

# Run client
echo "Starting client upload..."
./client -total-mb=500 -chunk-size=65536 2>&1 | tee test1-client.log

# Give server time to finish processing
sleep 2

# Show server stats
echo ""
echo -e "${RED}Server Memory Stats (last 10 lines):${NC}"
tail -10 test1-server.log

# Kill server
kill $SERVER_PID 2>/dev/null
wait $SERVER_PID 2>/dev/null

echo ""
read -p "Press Enter to continue to Test 2..."

# Test 2: Static windows (BDP disabled)
echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}TEST 2: Static Windows (BDP Disabled)${NC}"
echo -e "${GREEN}========================================${NC}"
echo "Server config: delay=20ms, static 64KB windows (BDP disabled)"
echo "Expected: Heap stays under 50MB"
echo ""

# Start server
./server -delay=20 -static-window=true -window-size=65536 -log-interval=500 > test2-server.log 2>&1 &
SERVER_PID=$!
sleep 2

# Run client
echo "Starting client upload..."
./client -total-mb=500 -chunk-size=65536 2>&1 | tee test2-client.log

# Give server time to finish processing
sleep 2

# Show server stats
echo ""
echo -e "${GREEN}Server Memory Stats (last 10 lines):${NC}"
tail -10 test2-server.log

# Kill server
kill $SERVER_PID 2>/dev/null
wait $SERVER_PID 2>/dev/null

# Summary
echo ""
echo -e "${YELLOW}========================================${NC}"
echo -e "${YELLOW}Summary${NC}"
echo -e "${YELLOW}========================================${NC}"
echo ""

# Extract max heap from logs
echo -e "${RED}Test 1 (BDP Enabled):${NC}"
grep "HeapInuse" test1-server.log | tail -5 | while read line; do
    echo "  $line"
done

echo ""
echo -e "${GREEN}Test 2 (Static Windows):${NC}"
grep "HeapInuse" test2-server.log | tail -5 | while read line; do
    echo "  $line"
done

echo ""
echo "Full logs saved to:"
echo "  - test1-server.log (BDP enabled)"
echo "  - test1-client.log"
echo "  - test2-server.log (Static windows)"
echo "  - test2-client.log"
echo ""
echo -e "${YELLOW}Key Takeaway:${NC}"
echo "  Test 1 shows unbounded memory growth (heap >> received bytes)"
echo "  Test 2 shows bounded memory (heap ≈ few MB regardless of data size)"
