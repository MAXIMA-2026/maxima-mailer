package services

import (
	"encoding/json"

	"mailer-api/internal/dto/request"
	"mailer-api/internal/models"

	"gorm.io/datatypes"
)

// mailEnvelope mirrors the {type, payload} shape internal/queue.Job expects
// when read back off mail_jobs. Defined locally (not imported from queue)
// to avoid an import cycle — internal/queue already imports internal/services.
type mailEnvelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func SendAnnouncement(payload request.AnnouncementPayload) (int, error) {
	switch payload.UserType {

	case request.Internal:
		var users []models.MahasiswaUser
		var err error

		if payload.StateID != nil {
			users, err = models.GetMahasiswaUsersByStateID(*payload.StateID)
		} else {
			users, err = models.GetAllMahasiswaUsers()
		}
		if err != nil {
			return 0, err
		}

		jobPayloads := make([]datatypes.JSON, 0, len(users))
		for _, u := range users {
			inner, err := json.Marshal(request.AnnouncementJobPayload{
				Email:   u.Email,
				Name:    u.Name,
				Subject: payload.Subject,
				Body:    payload.Body,
			})
			if err != nil {
				return 0, err
			}

			envelope, err := json.Marshal(mailEnvelope{
				Type:    "ANNOUNCEMENT", // must match queue.Announcement's string value exactly
				Payload: inner,
			})
			if err != nil {
				return 0, err
			}

			jobPayloads = append(jobPayloads, datatypes.JSON(envelope))
		}

		if _, err := models.EnqueueMailBatch("mailer", jobPayloads); err != nil {
			return 0, err
		}
		return len(jobPayloads), nil

	default:
		return 0, ErrInvalidUserType
	}
}