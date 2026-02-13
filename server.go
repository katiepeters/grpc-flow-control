package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"

	pb "grpc-flow-test/proto"

	"google.golang.org/grpc"
)

var (
	port            = flag.Int("port", 50051, "The server port")
	delayMs         = flag.Int("delay", 20, "Delay in ms between processing chunks (simulates slow receiver)")
	useStaticWindow = flag.Bool("static-window", false, "Use static flow control windows (disable BDP)")
	windowSize      = flag.Int("window-size", 64*1024, "Flow control window size in bytes")
	maxStreams      = flag.Uint("max-streams", 100, "Max concurrent streams")
	logInterval     = flag.Int("log-interval", 1000, "Log memory stats every N chunks")
)

type server struct {
	pb.UnimplementedStreamTestServer
	chunksReceived atomic.Int64
	bytesReceived  atomic.Int64
	startTime      time.Time
}

func (s *server) Upload(stream pb.StreamTest_UploadServer) error {
	totalBytes := int64(0)
	chunks := int64(0)

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// Client finished sending
			return stream.SendAndClose(&pb.UploadResponse{
				BytesReceived: totalBytes,
			})
		}
		if err != nil {
			return err
		}

		// Simulate slow processing (like slow GCS writes)
		// if *delayMs > 0 {
		time.Sleep(10 * time.Second)
		// }

		totalBytes += int64(len(req.Data))
		chunks++

		// Update global counters
		s.chunksReceived.Add(1)
		s.bytesReceived.Add(int64(len(req.Data)))

		// Log memory stats periodically
		if chunks%int64(*logInterval) == 0 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			elapsed := time.Since(s.startTime).Seconds()

			log.Printf("Chunks: %d | Bytes: %.2f MB | HeapAlloc: %.2f MB | HeapInuse: %.2f MB | Rate: %.2f MB/s",
				chunks,
				float64(totalBytes)/(1024*1024),
				float64(m.Alloc)/(1024*1024),
				float64(m.HeapInuse)/(1024*1024),
				float64(s.bytesReceived.Load())/(1024*1024*elapsed),
			)
		}
	}
}

func main() {
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Configure server options based on flags
	opts := []grpc.ServerOption{}

	if *useStaticWindow {
		log.Printf("Using STATIC flow control windows: %d bytes (BDP disabled)", *windowSize)
		opts = append(opts,
			grpc.StaticStreamWindowSize(int32(*windowSize)),
			grpc.StaticConnWindowSize(int32(*windowSize)),
		)
	} else {
		log.Printf("Using DYNAMIC flow control windows (BDP enabled, will grow to 16MB)")
		opts = append(opts,
			grpc.InitialWindowSize(int32(*windowSize)),
			grpc.InitialConnWindowSize(int32(*windowSize)),
		)
	}

	// Add other useful options
	opts = append(opts,
		grpc.MaxConcurrentStreams(uint32(*maxStreams)),
		grpc.WriteBufferSize(0), // Disable write buffering
	)

	s := grpc.NewServer(opts...)
	srv := &server{
		startTime: time.Now(),
	}
	pb.RegisterStreamTestServer(s, srv)

	log.Printf("Server starting on port %d with %dms delay per chunk", *port, *delayMs)
	log.Printf("Configuration: max_streams=%d, log_interval=%d", *maxStreams, *logInterval)

	// Set up signal handling for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Start memory monitor goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				var m runtime.MemStats
				runtime.ReadMemStats(&m)
				elapsed := time.Since(srv.startTime).Seconds()

				log.Printf("[MONITOR] Chunks: %d | Bytes: %.2f MB | HeapAlloc: %.2f MB | HeapInuse: %.2f MB | Rate: %.2f MB/s",
					srv.chunksReceived.Load(),
					float64(srv.bytesReceived.Load())/(1024*1024),
					float64(m.Alloc)/(1024*1024),
					float64(m.HeapInuse)/(1024*1024),
					float64(srv.bytesReceived.Load())/(1024*1024*elapsed),
				)
			}
		}
	}()

	// Start server in a goroutine
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Printf("Server stopped: %v", err)
		}
	}()

	log.Printf("Server running. Press Ctrl+C to stop.")

	// Wait for signal
	<-sigCh
	log.Println("\nReceived interrupt signal, shutting down gracefully...")
	cancel()
	s.GracefulStop()
	log.Println("Server stopped.")
}
