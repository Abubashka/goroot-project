package producer

import (
	"Worker_Pool/internal/job" // пакет с Job
	"context"
	"fmt"
	"sync"
	"time"
)

func Producer(ctx context.Context, wg *sync.WaitGroup, ch chan<- job.Job, total int) { // job.Job вместо job
	defer wg.Done()

	for i := 1; i <= total; i++ {
		select {
		case <-ctx.Done():
			fmt.Println("Producer received cancel signal")
			close(ch) // закрываем канал, чтобы воркеры закончили
			return
		case ch <- job.Job{ // job.Job вместо job
			ID:       i,
			Payload:  fmt.Sprintf("Task #%d", i),
			Duration: time.Duration(500+i*100) * time.Millisecond,
		}:
			fmt.Printf("Produced Job #%d\n", i)
			time.Sleep(100 * time.Millisecond) // имитация задержки
		}
	}

	close(ch)
	fmt.Println("Producer finished generating jobs")
}
