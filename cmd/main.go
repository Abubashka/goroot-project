package cmd

import (
	"Worker_Pool/internal/job"
	"Worker_Pool/internal/producer"
	"Worker_Pool/internal/worker"
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	wg := sync.WaitGroup{}
	ch := make(chan job.Job, 10)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)

	wg.Add(1)
	go producer.Producer(ctx, &wg, ch, 10)

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker.Worker(ctx, &wg, i, ch)
	}

	<-sig
	cancel()
	wg.Wait()
}
