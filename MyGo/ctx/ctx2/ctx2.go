package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, name string) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker <%s> stopped: <%s>\n", name, ctx.Err())
			return

		default:
			fmt.Printf("worker <%s> working...\n", name)
			time.Sleep(500 * time.Millisecond)
		}
	}

}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go worker(ctx, "A")
	go worker(ctx, "B")
	go worker(ctx, "C")

	time.Sleep(10 * time.Second)

}
