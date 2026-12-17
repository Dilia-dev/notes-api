package main

import (
	"context"
	"fmt"
	"time"
)

func levelA(ctx context.Context) {
	fmt.Println("A: начал работу")
	levelB(ctx) // передаём тот же ctx дальше, не создавая новый
	fmt.Println("A: закончил")
}

func levelB(ctx context.Context) {
	fmt.Println("B: начал работу")
	levelC(ctx) // и тут тоже передаём тот же ctx
	fmt.Println("B: закончил")
}

func levelC(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("C: получил отмену:", ctx.Err())
			return
		default:
			fmt.Println("C: работаю...")
			time.Sleep(300 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	levelA(ctx)
}
