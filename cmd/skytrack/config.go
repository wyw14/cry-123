package main

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

type config struct {
	Address         string
	DataDir         string
	ShutdownTimeout time.Duration
}

func loadConfig() (config, error) {
	address := os.Getenv("SKYTRACK_ADDRESS")
	if address == "" {
		address = ":8080"
	}
	dataDir := os.Getenv("SKYTRACK_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	absoluteDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return config{}, err
	}
	if err := os.MkdirAll(absoluteDataDir, 0o755); err != nil {
		return config{}, err
	}
	shutdownTimeout := 10 * time.Second
	if raw := os.Getenv("SKYTRACK_SHUTDOWN_TIMEOUT"); raw != "" {
		shutdownTimeout, err = time.ParseDuration(raw)
		if err != nil {
			return config{}, err
		}
	}
	if shutdownTimeout <= 0 {
		return config{}, errors.New("shutdown timeout must be positive")
	}
	return config{Address: address, DataDir: absoluteDataDir, ShutdownTimeout: shutdownTimeout}, nil
}
