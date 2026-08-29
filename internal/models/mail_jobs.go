package models

import (
	"time"

	"mailer-api/internal/config"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MailJobStatus string

const (
	MailJobPending    MailJobStatus = "pending"
	MailJobProcessing MailJobStatus = "processing"
	MailJobSucceeded  MailJobStatus = "succeeded"
	MailJobFailed     MailJobStatus = "failed"
	MailJobDead       MailJobStatus = "dead"
)

type MailJob struct {
	ID          string         `gorm:"primaryKey;type:uuid"`
	Queue       string         `gorm:"not null;default:default"`
	Payload     datatypes.JSON `gorm:"type:jsonb;not null"`
	Status      MailJobStatus  `gorm:"not null;default:pending"`
	Attempts    int            `gorm:"not null;default:0"`
	RunAt       time.Time      `gorm:"column:runAt;not null"`
	LockedAt    *time.Time     `gorm:"column:lockedAt"`
	LockedBy    *string        `gorm:"column:lockedBy"`
	LastError   *string        `gorm:"column:lastError"`
	CompletedAt *time.Time     `gorm:"column:completedAt"`
	CreatedAt   time.Time      `gorm:"column:createdAt"`
	UpdatedAt   time.Time      `gorm:"column:updatedAt"`

	Events []MailJobEvent `gorm:"foreignKey:MailJobID"`
}

func (MailJob) TableName() string {
	return "mail_jobs"
}

func (j *MailJob) BeforeCreate(tx *gorm.DB) error {
	if j.ID == "" {
		j.ID = uuid.New().String()
	}
	return nil
}

type MailJobEventType string

const (
	EventEnqueued  MailJobEventType = "enqueued"
	EventStarted   MailJobEventType = "started"
	EventSucceeded MailJobEventType = "succeeded"
	EventFailed    MailJobEventType = "failed"
	EventDead      MailJobEventType = "dead"
)

type MailJobEvent struct {
	ID          string           `gorm:"primaryKey;type:uuid"`
	MailJobID   string           `gorm:"column:mailJobId;not null;index"`
	EventType   MailJobEventType `gorm:"column:eventType;not null"`
	Message     *string
	ErrorDetail datatypes.JSON `gorm:"column:errorDetail;type:jsonb"`
	WorkerID    *string        `gorm:"column:workerId"`
	CreatedAt   time.Time      `gorm:"column:createdAt"`
}

func (MailJobEvent) TableName() string {
	return "mail_job_events"
}

func (e *MailJobEvent) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	return nil
}

// ── Repo functions ──────────────────────────────────────────────

// EnqueueMail inserts a job + its "enqueued" event atomically.
func EnqueueMail(queue string, payload datatypes.JSON) (*MailJob, error) {
	job := MailJob{
		Queue:   queue,
		Payload: payload,
		RunAt:   time.Now(),
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&job).Error; err != nil {
			return err
		}

		event := MailJobEvent{
			MailJobID: job.ID,
			EventType: EventEnqueued,
		}
		return tx.Create(&event).Error
	})

	if err != nil {
		return nil, err
	}
	return &job, nil
}

// DequeueNextJob claims the next pending job for this queue using
// FOR UPDATE SKIP LOCKED so multiple workers can poll concurrently
// without stepping on each other.
func DequeueNextJob(queue string, workerID string) (*MailJob, error) {
	var job MailJob

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.
			Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("queue = ? AND status = ? AND \"runAt\" <= ?", queue, MailJobPending, time.Now()).
			Order("\"createdAt\"").
			Limit(1).
			First(&job)

		if result.Error != nil {
			return result.Error
		}

		now := time.Now()
		return tx.Model(&job).Updates(map[string]interface{}{
			"status":   MailJobProcessing,
			"lockedAt": now,
			"lockedBy": workerID,
		}).Error
	})

	if err != nil {
		return nil, err // caller should check errors.Is(err, gorm.ErrRecordNotFound) for "queue empty"
	}
	return &job, nil
}

// MarkJobSucceeded flips a job to succeeded and logs the event, atomically.
func MarkJobSucceeded(jobID string) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&MailJob{}).Where("id = ?", jobID).Updates(map[string]interface{}{
			"status":      MailJobSucceeded,
			"completedAt": now,
			"lockedAt":    nil,
			"lockedBy":    nil,
		}).Error; err != nil {
			return err
		}

		event := MailJobEvent{MailJobID: jobID, EventType: EventSucceeded}
		return tx.Create(&event).Error
	})
}

// MarkJobFailed applies exponential backoff, or marks the job dead
// once maxAttempts is reached, logging the failure either way.
func MarkJobFailed(jobID string, attempts int, maxAttempts int, errMsg string) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		newAttempts := attempts + 1
		nextStatus := MailJobPending
		eventType := EventFailed

		if newAttempts >= maxAttempts {
			nextStatus = MailJobDead
			eventType = EventDead
		}

		backoff := time.Duration(1<<uint(newAttempts)) * time.Second
		updates := map[string]interface{}{
			"status":    nextStatus,
			"attempts":  newAttempts,
			"runAt":     time.Now().Add(backoff),
			"lastError": errMsg,
			"lockedAt":  nil,
			"lockedBy":  nil,
		}

		if err := tx.Model(&MailJob{}).Where("id = ?", jobID).Updates(updates).Error; err != nil {
			return err
		}

		event := MailJobEvent{
			MailJobID: jobID,
			EventType: eventType,
			Message:   &errMsg,
		}
		return tx.Create(&event).Error
	})
}

// EnqueueMailBatch inserts many jobs (with their "enqueued" events) using
// batched inserts inside a single transaction. Use this for fan-out sends
// (e.g. an announcement to 1000 users) instead of calling EnqueueMail in a
// loop — that would open 1000 separate transactions.
func EnqueueMailBatch(queue string, payloads []datatypes.JSON) ([]MailJob, error) {
	jobs := make([]MailJob, len(payloads))
	now := time.Now()
	for i, p := range payloads {
		jobs[i] = MailJob{
			Queue:   queue,
			Payload: p,
			RunAt:   now,
		}
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.CreateInBatches(&jobs, 200).Error; err != nil {
			return err
		}

		events := make([]MailJobEvent, len(jobs))
		for i, j := range jobs {
			events[i] = MailJobEvent{
				MailJobID: j.ID,
				EventType: EventEnqueued,
			}
		}
		return tx.CreateInBatches(&events, 200).Error
	})

	if err != nil {
		return nil, err
	}
	return jobs, nil
}