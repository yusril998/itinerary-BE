package utils

import (
	"log"
	"os"
)

func ReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to read file: %v", err)
	}
	return string(data)
}

func MustReadPrompt(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic("failed to read prompt file: " + err.Error())
	}
	return string(b)
}
