package services_test

import (
	"testing"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_tui/services"
	"github.com/stretchr/testify/require"
)

func TestWhenReportingProgress(t *testing.T) {
	t.Parallel()

	// CI has no terminal, so this fails there if the progress bar needs one.
	t.Run("Given a run without a terminal", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report every update without an error", func(t *testing.T) {
			t.Parallel()

			updates := make(chan models.ProgressUpdate, 2)
			updates <- models.ProgressUpdate{Name: "Alpha", SourcePath: "src/a.go"}
			updates <- models.ProgressUpdate{Name: "Beta", SourcePath: "src/b.go"}
			close(updates)

			require.NoError(t, services.NewProgressReporter().Report(2, updates))
			require.Empty(t, updates)
		})
	})
}
