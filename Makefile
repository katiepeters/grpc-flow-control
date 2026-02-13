.PHONY: all proto build test-unbounded test-static clean

all: proto build

proto:
	protoc --go_out=. --go_opt=module=grpc-flow-test \
		--go-grpc_out=. --go-grpc_opt=module=grpc-flow-test \
		stream.proto

build:
	go build -o server server.go
	go build -o client client.go

# Test 1: Demonstrate unbounded buffer (BDP enabled)
test-unbounded:
	@echo "=== Test 1: Unbounded Buffer (BDP Enabled) ==="
	@echo "Starting server with BDP enabled (dynamic windows)..."
	@echo "Watch for heap growing much larger than bytes received"
	@echo ""
	./server -delay=20 -log-interval=500

# Test 2: Static windows (BDP disabled)
test-static:
	@echo "=== Test 2: Static Windows (BDP Disabled) ==="
	@echo "Starting server with static 64KB windows..."
	@echo "Watch for heap staying bounded"
	@echo ""
	./server -delay=20 -static-window=true -window-size=65536 -log-interval=500

# Test 3: No delay control
test-control:
	@echo "=== Test 3: Control (No Delay) ==="
	@echo "Starting server with no processing delay..."
	@echo ""
	./server -delay=0 -log-interval=1000

# Run client (use in separate terminal)
client:
	./client -total-mb=500 -chunk-size=65536

clean:
	rm -f server client
	rm -f proto/*.go
