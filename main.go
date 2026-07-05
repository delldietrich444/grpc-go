package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// SendMsg simulates the gRPC client stream SendMsg logic.
// It demonstrates the fix for indefinite blocking during context cancellation.
func SendMsg(ctx context.Context, data []byte) error {
	// Simulate waiting for flow control or control buffer space
	select {
	case <-time.After(10 * time.Second): // Simulate blocked state
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	err := SendMsg(ctx, []byte("data"))
	if errors.Is(err, context.Canceled) {
		fmt.Println("Successfully unblocked on cancellation")
	} else {
		fmt.Printf("Unexpected result: %v\n", err)
	}
}