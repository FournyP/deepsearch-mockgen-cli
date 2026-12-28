package configurations_test

import (
	"testing"

	mockgen_interfaces "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/services/interfaces"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/controllers"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/flags"
	cli_services "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/services"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_host/configurations"
	tui_services "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_tui/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhenConfiguringTheContainer(t *testing.T) {
	t.Parallel()

	t.Run("Given the parsed command line", func(t *testing.T) {
		t.Parallel()

		for name, testCase := range map[string]struct {
			hasTerminal      bool
			progressReporter mockgen_interfaces.ProgressReporterInterface
		}{
			"Should use the TUI progress reporter with a terminal":           {true, tui_services.NewProgressReporter()},
			"Should use the plain text progress reporter without a terminal": {false, cli_services.NewProgressReporter()},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				container := configurations.ConfigureDI(
					flags.Parse("deepsearch-mockgen-cli", []string{"-S", "src", "--output", "out", "-A", "--skip-path-prompt"}),
					testCase.hasTerminal,
				)

				require.NoError(t, container.Invoke(func(
					controller *controllers.GenerateMocksController,
					progressReporter mockgen_interfaces.ProgressReporterInterface,
				) {
					assert.NotNil(t, controller)
					assert.IsType(t, testCase.progressReporter, progressReporter)
				}))
			})
		}

		t.Run("Should accept both short and long flags", func(t *testing.T) {
			t.Parallel()

			short := flags.Parse("deepsearch-mockgen-cli", []string{"-S", "src", "-O", "out", "-A", "-P"})
			long := flags.Parse("deepsearch-mockgen-cli", []string{"--search", "src", "--output", "out", "--all", "--skip-path-prompt"})

			expected := &flags.MockgenFlags{
				SearchDir:      "src",
				OutputDir:      "out",
				AcceptAll:      true,
				SkipPathPrompt: true,
			}
			assert.Equal(t, expected, short)
			assert.Equal(t, expected, long)
		})
	})
}
