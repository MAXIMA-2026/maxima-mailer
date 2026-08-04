package config

import (
	"fmt"
	"strconv"
)

func GetWorkersAmount() (int, error) {
	price, err := strconv.Atoi(mustGetEnv("WORKER_COUNT"))
	if err != nil {
		return 0, fmt.Errorf("invalid WORKER_COUNT!: %w", err)
	}

	return price, nil
}