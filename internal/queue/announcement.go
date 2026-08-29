package queue

import (
	"encoding/json"
	"log"

	"mailer-api/internal/dto/request"
	mailer "mailer-api/internal/mailer/services"
	"mailer-api/internal/models"

	"gorm.io/datatypes"
)

func announcementHandler() HandlerFunc {
	return func(raw json.RawMessage) error {
		var payload request.AnnouncementJobPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		if err := mailer.SendAnnouncementEmail(payload.Email, payload.Name, payload.Subject, payload.Body); err != nil {
			return err
		}
		log.Println("Announcement email sent successfully to", payload.Email)
		return nil
	}
}

func announcementProcessHandler() HandlerFunc {
	return func(raw json.RawMessage) error {
		var payload request.AnnouncementPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}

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
				return err
			}

			for _, u := range users {
				innerPayload, err := json.Marshal(request.AnnouncementJobPayload{
					Email:   u.Email,
					Name:    u.Name,
					Subject: payload.Subject,
					Body:    payload.Body,
				})
				if err != nil {
					return err
				}

				// Wrap in the {type, payload} envelope every job needs.
				envelope, err := json.Marshal(Job{
					Type:    Announcement,
					Payload: innerPayload,
				})
				if err != nil {
					return err
				}

				if _, err := models.EnqueueMail("mailer", datatypes.JSON(envelope)); err != nil {
					return err
				}
			}
		}
		return nil
	}
}

func init() {
	register(AnnouncementProcess, announcementProcessHandler())
	register(Announcement, announcementHandler())
}