package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SAMEER-40/adrlg/pkg/client"
)

func main() {
	target := "localhost:8081" // Data Plane
	fmt.Printf("Starting Load Generator targeting %s...\n", target)

	c, err := client.New(target)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer c.Close()

	ctx := context.Background()
	key := "api_v1"

	// Send 150 requests (Burst is 100, so last 50 should be denied)
	for i := 0; i < 150; i++ {
		allowed, err := c.Allow(ctx, key, 1)
		if err != nil {
			log.Printf("Request %d error: %v", i, err)
		} else {
			if !allowed {
				log.Printf("Request %d: 🔴 DENIED (Rate Limit Exceeded)", i)
			} else {
				log.Printf("Request %d: 🟢 Allowed", i)
			}
		}
		time.Sleep(10 * time.Millisecond) // Faster requests to hit rate limit
	}

	fmt.Println("Load generation complete.")
}
