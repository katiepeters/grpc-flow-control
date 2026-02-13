# gRPC Flow Control Test

This project demonstrates tests unbounded buffer and flow control behavior in gRPC.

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

### Test 1: Test Dynamic Bandwidth Delay Product (BDP) / Flow control

**Server (BDP enabled, slow receiver):**
```bash
./server -delay=20 -log-interval=500
```

**Client (fast sender):**
```bash
./client -total-mb=500 -chunk-size=65536
```

### Test 2: Static Windows (BDP Disabled)

**Server (static windows, slow receiver):**
```bash
./server -delay=20 -static-window=true -window-size=65536 -log-interval=500
```

**Client (fast sender):**
```bash
./client -total-mb=500 -chunk-size=65536
```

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

Watch for the ratio between bytes received and heap size. A healthy ratio is 1-3x. A ratio of 10x+ indicates flow control issues.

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
