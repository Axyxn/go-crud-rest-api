package main

import (
	"errors"
	"strings"
)

func validateTask(task Task) error {
	// checks whether the title is empty or contains only whitespace
	if strings.TrimSpace(task.Title) == "" {
		return errors.New("title is required")
	}

	return nil
}
