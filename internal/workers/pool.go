package workers

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"errors"
	"mailer-api/internal/models"
	"mailer-api/internal/queue"

	"gorm.io/gorm"
)

const (
	QueueName    = "mailer"
	pollInterval = 2 * time.Second
	maxAttempts  = 5
)

// StartPool launches `workerCount` goroutines, each independently
// polling and processing jobs. Blocks until ctx is cancelled.
func StartPool(ctx context.Context, workerCount int) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown-host"
	}

	log.Printf("Starting mailer pool with %d workers on %s\n", workerCount, hostname)

	done := make(chan struct{})

	for i := 0; i < workerCount; i++ {
		workerID := fmt.Sprintf("%s-worker-%d", hostname, i)
		go runWorker(ctx, workerID, done)
	}

	// wait for all workers to exit (on ctx cancellation)
	for i := 0; i < workerCount; i++ {
		<-done
	}
	log.Println("All workers stopped.")
}

func runWorker(ctx context.Context, workerID string, done chan<- struct{}) {
	log.Println("Worker started:", workerID)
	defer func() { done <- struct{}{} }()

	for {
		select {
		case <-ctx.Done():
			log.Println("Worker stopping:", workerID)
			return
		default:
		}

		job, err := models.DequeueNextJob(QueueName, workerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				sleepWithJitter()
				continue
			}
			log.Println("Dequeue error on", workerID, ":", err)
			sleepWithJitter()
			continue
		}

		queue.ProcessJob(job, maxAttempts)
	}
}

func sleepWithJitter() {
	jitter := time.Duration(rand.Intn(500)) * time.Millisecond
	time.Sleep(pollInterval + jitter)
}
