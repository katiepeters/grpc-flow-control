package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	pb "grpc-flow-test/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	serverAddr = flag.String("server", "localhost:50051", "The server address")
	chunkSize  = flag.Int("chunk-size", 64*1024, "Size of each chunk in bytes")
	totalSize  = flag.Int("total-mb", 100, "Total data to send in MB")
	sendDelay  = flag.Int("send-delay", 0, "Delay in ms between sends (0=send as fast as possible)")
)

func main() {
	flag.Parse()

	// Connect to server
	conn, err := grpc.NewClient(*serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStreamTestClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	stream, err := client.Upload(ctx)
	if err != nil {
		log.Fatalf("Upload failed: %v", err)
	}

	// Prepare chunk data
	chunk := make([]byte, *chunkSize)
	for i := range chunk {
		chunk[i] = byte(i % 256)
	}

	totalBytes := int64(*totalSize) * 1024 * 1024
	bytesSent := int64(0)
	chunksSent := int64(0)
	startTime := time.Now()

	log.Printf("Sending %d MB in %d byte chunks to %s", *totalSize, *chunkSize, *serverAddr)
	if *sendDelay > 0 {
		log.Printf("Send delay: %d ms per chunk", *sendDelay)
	} else {
		log.Printf("Send delay: NONE (sending as fast as possible)")
	}

	for bytesSent < totalBytes {
		// Send chunk
		log.Printf("Sending chunk %d", chunksSent)
		err := stream.Send(&pb.UploadRequest{
			Data: chunk,
		})
		if err != nil {
			log.Fatalf("Send failed: %v", err)
		}

		bytesSent += int64(len(chunk))
		chunksSent++

		// Optional delay to control send rate
		if *sendDelay > 0 {
			time.Sleep(time.Duration(*sendDelay) * time.Millisecond)
		}

		// Log progress every 1000 chunks
		if chunksSent%1000 == 0 {
			elapsed := time.Since(startTime).Seconds()
			rate := float64(bytesSent) / (1024 * 1024 * elapsed)
			log.Printf("Sent %d chunks (%.2f MB) at %.2f MB/s",
				chunksSent,
				float64(bytesSent)/(1024*1024),
				rate,
			)
		}
	}

	// Close stream and get response
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("CloseAndRecv failed: %v", err)
	}

	elapsed := time.Since(startTime).Seconds()
	rate := float64(bytesSent) / (1024 * 1024 * elapsed)

	fmt.Printf("\nUpload complete!\n")
	fmt.Printf("Sent: %.2f MB in %d chunks\n", float64(bytesSent)/(1024*1024), chunksSent)
	fmt.Printf("Server received: %.2f MB\n", float64(resp.BytesReceived)/(1024*1024))
	fmt.Printf("Time: %.2f seconds\n", elapsed)
	fmt.Printf("Rate: %.2f MB/s\n", rate)
}
