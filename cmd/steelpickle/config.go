package main

import "time"

type Config struct {
	Addr    string
	DataDir string
	WebDir  string
	Timeout time.Duration
}

func DefaultConfig() Config {
	return Config{
		Addr:    ":8080",
		DataDir: "./data",
		WebDir:  "./web",
		Timeout: 5 * time.Second,
	}
}
