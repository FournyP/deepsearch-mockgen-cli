package services

import (
	"fmt"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
)

// ProgressReporter prints a single summary line, for runs without a terminal.
type ProgressReporter struct{}

func NewProgressReporter() *ProgressReporter {
	return &ProgressReporter{}
}

func (r *ProgressReporter) Report(total int, updates <-chan models.ProgressUpdate) error {
	generated := 0
	for update := range updates {
		if update.Err == nil {
			generated++
		}
	}

	fmt.Printf("Generated %d of %d mocks\n", generated, total)
	return nil
}
