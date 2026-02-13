# gRPC Flow Control Test

This project demonstrates the unbounded buffer issue in gRPC-Go and tests solutions.

## Problem

When a gRPC server receives data faster than it can process it (e.g., slow disk writes, slow GCS uploads), data accumulates in gRPC's internal transport buffers. Without proper flow control, this can lead to unbounded memory growth and OOM errors.

## Project Structure

- `stream.proto` - Simple streaming RPC definition
- `server.go` - Server that simulates slow processing (configurable delay)
- `client.go` - Client that sends data quickly
- `proto/` - Generated protobuf code

## Building

```bash
go mod tidy
go build -o server server.go
go build -o client client.go
```

## Test Scenarios

### Test 1: Demonstrate Unbounded Buffer (BDP Enabled)

This shows the problem - memory grows unbounded as gRPC buffers data.

**Server (BDP enabled, slow receiver):**
```bash
./server -delay=20 -log-interval=500
```

**Client (fast sender):**
```bash
./client -total-mb=500 -chunk-size=65536
```

**Expected Result:**
- Client sends ~500MB total
- Server processes slowly (20ms per chunk = ~3.2 MB/s max throughput)
- Server heap grows to hundreds of MB or even GBs
- Memory multiplier >> 10x (e.g., 100MB received → 1GB heap)

### Test 2: Static Windows (BDP Disabled)

This shows the solution - bounded memory with static flow control windows.

**Server (static windows, slow receiver):**
```bash
./server -delay=20 -static-window=true -window-size=65536 -log-interval=500
```

**Client (fast sender):**
```bash
./client -total-mb=500 -chunk-size=65536
```

**Expected Result:**
- Client sends ~500MB total
- Server processes slowly (20ms per chunk)
- Server heap stays low (~few MB)
- Memory multiplier ~2-3x (bounded by window size)
- Client's Send() calls block when server's receive buffer fills up

### Test 3: No Delay (Control)

Verify that without processing delay, there's no memory accumulation.

**Server (no delay):**
```bash
./server -delay=0 -log-interval=1000
```

**Client:**
```bash
./client -total-mb=500
```

**Expected Result:**
- Fast throughput
- Low memory usage
- No buffering issues

## Key Observations

### Without Static Windows (BDP Enabled)
- Initial window: 64KB
- BDP estimation grows window to 16MB per stream
- With slow receiver, data accumulates in unbounded recvBuffer
- Memory can grow to 100x+ the amount actually processed

### With Static Windows (BDP Disabled)
- Window stays at configured size (e.g., 64KB)
- Client's Send() blocks when server can't keep up
- Memory usage stays bounded
- Natural backpressure is applied

## Server Options

```
-port int           Server port (default 50051)
-delay int          Delay in ms between processing chunks (default 20)
-static-window      Use static flow control windows (disable BDP)
-window-size int    Flow control window size in bytes (default 64KB)
-max-streams uint   Max concurrent streams (default 100)
-log-interval int   Log memory stats every N chunks (default 1000)
```

## Client Options

```
-server string     Server address (default "localhost:50051")
-chunk-size int    Size of each chunk in bytes (default 64KB)
-total-mb int      Total data to send in MB (default 100)
-send-delay int    Delay in ms between sends (default 0)
```

## Monitoring

The server logs memory stats:
- **Chunks**: Number of chunks received
- **Bytes**: Total bytes received
- **HeapAlloc**: Current heap allocation
- **HeapInuse**: Current heap in use
- **Rate**: Receive throughput in MB/s

Watch for the ratio between bytes received and heap size. A healthy ratio is 1-3x. A ratio of 10x+ indicates unbounded buffering.

## Testing with pprof

You can also capture heap profiles during the test:

```bash
# Add to server.go main():
import _ "net/http/pprof"
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()

# Then during test:
curl http://localhost:6060/debug/pprof/heap > heap.prof
go tool pprof heap.prof
```

Look for allocations in `(*sizedBufferPool).Get` or `recvBuffer` - these indicate gRPC transport buffering.
