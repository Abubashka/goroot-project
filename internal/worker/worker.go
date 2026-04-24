package worker

import (
	"Worker_Pool/internal/job"
	"context"
	"fmt"
	"sync"
	"time"
)

func Worker(ctx context.Context, wg *sync.WaitGroup, id int, ch <-chan job.Job) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d received cancel signal\n", id)
			return
		case j, ok := <-ch:
			if !ok {
				fmt.Printf("Worker %d: channel closed, exiting\n", id)
				return
			}
			fmt.Printf("Worker %d processing Job #%d: %s\n", id, j.ID, j.Payload)
			time.Sleep(j.Duration) // эмуляция обработки
		}
	}
}
