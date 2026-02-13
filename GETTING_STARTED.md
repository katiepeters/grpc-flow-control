# Getting Started with gRPC Flow Control Tests

## Quick Start

### Option 1: Quick Test (Recommended for first run)

Test with 100MB of data to compare quickly:

```bash
# Test with dynamic Bandwidth Delay Product (BDP)
./quick-test.sh unbounded

# Test with static windows
./quick-test.sh static
```

Watch for the heap memory in the logs.

### Option 2: Full Test Suite

Run both tests back-to-back with 500MB transfers:

```bash
./run-tests.sh
```

This will show a side-by-side comparison with summary stats.

### Option 3: Manual Testing

**Terminal 1 - Start server with BDP:**
```bash
./server -delay=20 -log-interval=500
```

**Terminal 2 - Send data:**
```bash
./client -total-mb=100 -chunk-size=65536
```

**Terminal 1 - Restart with static windows:**
```bash
./server -delay=20 -static-window=true -window-size=65536 -log-interval=500
```

**Terminal 2 - Send same data:**
```bash
./client -total-mb=100 -chunk-size=65536
```

## What to Look For

### Problem Indicators
- Heap memory grows much larger than bytes received
- Typical pattern: 100MB received → 500MB-1GB heap
- Memory multiplier: 5-10x or more

### Solution Indicators
- Heap memory stays close to bytes received
- Typical pattern: 100MB received → 10-30MB heap
- Memory multiplier: ~1-2x (normal buffering)

## Test Parameters

### Server Options
```
-port int           Server port (default 50051)
-delay int          Delay in ms between chunks (default 20ms)
                    Higher delay = slower processing = more buffering
-static-window      Enable static windows (disable BDP)
-window-size int    Flow control window size (default 64KB)
-max-streams uint   Max concurrent streams (default 100)
-log-interval int   Log every N chunks (default 1000)
```

### Client Options
```
-server string     Server address (default "localhost:50051")
-chunk-size int    Chunk size in bytes (default 64KB)
-total-mb int      Total data to send in MB (default 100)
-send-delay int    Delay between sends in ms (default 0)
```

## Example Scenarios

### Extreme Buffering Test (BDP)
```bash
# Terminal 1: Very slow server (50ms delay)
./server -delay=50 -log-interval=200

# Terminal 2: Send 1GB
./client -total-mb=1000
```

### Extreme Buffering Test (Static Windows)
```bash
# Terminal 1: Same slow server, but with static windows
./server -delay=50 -static-window=true -window-size=65536 -log-interval=200

# Terminal 2: Send same 1GB
./client -total-mb=1000
```

## Understanding the Logs

Server log format:
```
Chunks: 1000 | Bytes: 64.00 MB | HeapAlloc: 512.50 MB | HeapInuse: 513.00 MB | Rate: 3.20 MB/s
```

- **Chunks**: Number of chunks received
- **Bytes**: Total bytes received (actual data)
- **HeapAlloc**: Current heap allocation
- **HeapInuse**: Current heap in use (includes freed but not returned memory)
- **Rate**: Throughput in MB/s

**Key metric**: Compare HeapInuse to Bytes. Ratio should be ~1-3x. If it's 5x or higher, there could be a problem.
