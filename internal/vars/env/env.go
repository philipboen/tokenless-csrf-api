package env

import (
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

func GetInt(key string, fallback int) (int, error) {
	val := GetString(key, strconv.Itoa(fallback))
	valAsInt, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}

	return valAsInt, nil
}

func GetBool(key string, fallback bool) (bool, error) {
	val := GetString(key, strconv.FormatBool(fallback))
	valAsBool, err := strconv.ParseBool(val)
	if err != nil {
		return false, err
	}
	return valAsBool, nil
}

func GetDuration(key string, fallback time.Duration) (time.Duration, error) {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback, nil
	}
	valAsDuration, err := time.ParseDuration(val)
	if err != nil {
		return 0, err
	}
	return valAsDuration, nil
}
