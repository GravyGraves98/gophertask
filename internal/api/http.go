package api

import (
		"fmt"
		"net/http"

		"github.com/GravyGraves98/gophertask/internal/queue"
)

func StatusHandler(q *queue.Queue) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "Jobs in queue: %d\n", len(q.Jobs))
	}
}
