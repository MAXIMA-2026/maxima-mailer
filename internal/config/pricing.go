package config

import (
	"strconv"
	"fmt"
)

func GetTruePrice() (int, error) {
	price, err := strconv.Atoi(mustGetEnv("EXTERNAL_BASE_PRICE"))
	if err != nil {
		return 0, fmt.Errorf("invalid EXTERNAL_BASE_PRICE: %w", err)
	}

	return price, nil
}