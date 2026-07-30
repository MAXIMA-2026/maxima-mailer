package queue

import (
	"encoding/json"
	"errors"
	"log"
	"os"

	"mailer-api/internal/models"

	"github.com/resend/resend-go/v2"
)

// isRetryable is a whitelist: only errors we can positively identify as
// transient are retried. Everything else — including generic Resend
// validation/server errors, which the SDK doesn't type distinctly — is
// treated as permanent, since we can't safely tell them apart.
func isRetryable(err error) bool {
	var rl *resend.RateLimitError
	if errors.As(err, &rl) {
		return true // 429s are always safe to retry
	}
	return false
}

func ProcessJob(job *models.MailJob, maxAttempts int) {
	var parsed Job
	if err := json.Unmarshal(job.Payload, &parsed); err != nil {
		log.Println("Invalid job payload:", err)
		if markErr := models.MarkJobFailed(job.ID, job.Attempts, maxAttempts, "invalid payload: "+err.Error()); markErr != nil {
			log.Println("Failed to record invalid-payload failure:", markErr)
		}
		return
	}

	if err := handleJob(parsed); err != nil {
		log.Println("Job failed:", err)

		effectiveMaxAttempts := maxAttempts
		if !isRetryable(err) {
			// Force it to "used up" so MarkJobFailed treats it as final
			effectiveMaxAttempts = job.Attempts
		}

		if markErr := models.MarkJobFailed(job.ID, job.Attempts, effectiveMaxAttempts, err.Error()); markErr != nil {
			log.Println("Failed to record job failure:", markErr)
		}
		return
	}

	if err := models.MarkJobSucceeded(job.ID); err != nil {
		log.Println("Failed to mark job succeeded:", err)
	}
}

func workerIdentity() string {
	host, err := os.Hostname()
	if err != nil {
		return "worker-unknown"
	}
	return host
}
