package queue

import (
		"fmt"
		"context"
		"time"
)

type Worker struct {
	ID int
}

func (w Worker) Start(ctx context.Context, jobs <-chan Job) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d shutting down\n", w.ID)
			return
		case job := <-jobs:
			fmt.Printf("Worker %d processing job %d: %s\n", w.ID, job.ID, job.Data)
			time.Sleep(time.Second)
		}
	}
}
