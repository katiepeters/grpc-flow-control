# Getting Started with gRPC Flow Control Tests

## Quick Start

The project is already built and ready to run. Here are three ways to test:

### Option 1: Quick Test (Recommended for first run)

Test with 100MB of data to see the difference quickly:

```bash
# Test the problem (unbounded buffer)
./quick-test.sh unbounded

# Test the solution (static windows)
./quick-test.sh static
```

Watch for the heap memory in the logs - with unbounded it will grow much larger than the bytes received.

### Option 2: Full Test Suite

Run both tests back-to-back with 500MB transfers:

```bash
./run-tests.sh
```

This will show a side-by-side comparison with summary stats.

### Option 3: Manual Testing

**Terminal 1 - Start server with BDP (problem):**
```bash
./server -delay=20 -log-interval=500
```

**Terminal 2 - Send data:**
```bash
./client -total-mb=100 -chunk-size=65536
```

**Terminal 1 - Restart with static windows (solution):**
```bash
./server -delay=20 -static-window=true -window-size=65536 -log-interval=500
```

**Terminal 2 - Send same data:**
```bash
./client -total-mb=100 -chunk-size=65536
```

## What to Look For

### Problem Indicators (BDP Enabled)
- Heap memory grows much larger than bytes received
- Typical pattern: 100MB received → 500MB-1GB heap
- Memory multiplier: 5-10x or more

### Solution Indicators (Static Windows)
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

### Extreme Buffering Test
```bash
# Terminal 1: Very slow server (50ms delay)
./server -delay=50 -log-interval=200

# Terminal 2: Send 1GB
./client -total-mb=1000
```

Expect to see massive heap growth (potentially 5-10GB).

### Fixed with Static Windows
```bash
# Terminal 1: Same slow server, but with static windows
./server -delay=50 -static-window=true -window-size=65536 -log-interval=200

# Terminal 2: Send same 1GB
./client -total-mb=1000
```

Heap should stay under 50MB.

### Verify Solution in Real App

Once you've seen the problem and solution here, apply to your app:

1. Update go.mod to use gRPC v1.74.0+:
   ```go
   require google.golang.org/grpc v1.74.2
   ```

2. Add server options:
   ```go
   grpc.StaticStreamWindowSize(64*1024),
   grpc.StaticConnWindowSize(64*1024),
   ```

3. Test with real workload and monitor heap usage

## Troubleshooting

**Build fails with "StaticStreamWindowSize not found"**
- Make sure go.mod has gRPC v1.74.0 or later
- Run `go mod tidy` to update dependencies

**Memory doesn't grow (can't reproduce problem)**
- Increase server delay: `-delay=50` or higher
- Increase data size: `-total-mb=1000` or more
- Reduce log interval to see it happening: `-log-interval=100`

**Client hangs/is very slow with static windows**
- This is expected! Static windows provide backpressure
- Client's Send() blocks when server can't keep up
- This is the solution - memory stays bounded, throughput matches processing speed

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

**Key metric**: Compare HeapInuse to Bytes. Ratio should be ~1-3x. If it's 5x or higher, unbounded buffering is occurring.
