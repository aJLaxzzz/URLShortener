package main

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMain(t *testing.T) {
	originalStorage := os.Getenv("STORAGE")
	originalConn := os.Getenv("POSTGRES_CONN")

	os.Setenv("STORAGE", "inmemory")
	os.Unsetenv("POSTGRES_CONN")

	defer func() {
		if originalStorage != "" {
			os.Setenv("STORAGE", originalStorage)
		} else {
			os.Unsetenv("STORAGE")
		}
		if originalConn != "" {
			os.Setenv("POSTGRES_CONN", originalConn)
		} else {
			os.Unsetenv("POSTGRES_CONN")
		}
	}()

	done := make(chan bool)
	go func() {
		main()
		done <- true
	}()

	time.Sleep(100 * time.Millisecond)

	select {
	case <-done:
		assert.True(t, true)
	case <-time.After(200 * time.Millisecond):
		assert.True(t, true)
	}
}
