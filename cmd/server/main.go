package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/GravyGraves98/gophertask/internal/queue"
	"github.com/GravyGraves98/gophertask/internal/api"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	q := queue.NewQueue(10)
	workers := 3

	for i := 1; i <= workers; i++ {
		w := queue.Worker{ID: i}
		go w.Start(ctx, q.Jobs)
	}

	for i := 1; i <= 50; i++ {
		q.Add(queue.Job{ID: i, Data: fmt.Sprintf("payload-%d", i)})
	}

	go http.ListenAndServe(":8080", api.StatusHandler(q))

	<-ctx.Done()
		time.Sleep(2 * time.Second)
		fmt.Println("Server terminated")

	
}
