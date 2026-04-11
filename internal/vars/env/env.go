package env

import (
	"log"
	"os"
	"strconv"
	"time"
)

func GetString(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback
	}

	return val
}

func GetInt(key string, fallback int) int {
	val := GetString(key, strconv.Itoa(fallback))
	valAsInt, err := strconv.Atoi(val)
	if err != nil {
		log.Fatalf("An error occurred: %v", err)
	}

	return valAsInt
}

func GetBool(key string, fallback bool) bool {
	val := GetString(key, strconv.FormatBool(fallback))
	valAsBool, err := strconv.ParseBool(val)
	if err != nil {
		log.Fatalf("An error occurred: %v", err)
	}
	return valAsBool
}

func GetDuration(key string, fallback string) time.Duration {
	val := GetString(key, fallback)
	valAsDuration, err := time.ParseDuration(val)
	if err != nil {
		log.Fatalf("An error occurred: %v", err)
	}
	return valAsDuration
}
