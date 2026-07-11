package queue

import (
	"encoding/json"
	"log"
	"mailer-api/internal/config"
)

const QueueName = "maxima:mailer:queue"
const ProcessingName = "maxima:mailer:processing"

func StartConsumer() {
	for {
		log.Println("Waiting for mail jobs...")

		result, err := config.Redis.BLMove(
			config.Ctx,
			QueueName,
			ProcessingName,
			"RIGHT",
			"LEFT",
			0,
		).Result()

		if err != nil {
			log.Println("Redis error:", err)
			continue
		}

		var job Job

		err = json.Unmarshal(
			[]byte(result),
			&job,
		)

		if err != nil {
			log.Println("Invalid Job:", err)

			removeProcessingJob(result)

			continue
		}


		err = handleJob(job)

		if err != nil {
			log.Println("Job failed: ", err)

			continue
		}

		removeProcessingJob(result)
	}
}

func removeProcessingJob(job string) {

	_, err := config.Redis.LRem(
		config.Ctx,
		ProcessingName,
		1,
		job,
	).Result()

	if err != nil {
		log.Println("Failed removing processing job:", err)
	}
}

