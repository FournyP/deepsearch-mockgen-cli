package configurations

import (
	mockgen_configurations "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/configurations"
	cli_configurations "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/configurations"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/flags"
	golang_configurations "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_golang/configurations"
	tui_configurations "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_tui/configurations"
	uber_configurations "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_uber/configurations"
	"go.uber.org/dig"
)

// ConfigureDI reports progress with the TUI only when hasTerminal is true, as it cannot run without one.
func ConfigureDI(parsed *flags.MockgenFlags, hasTerminal bool) *dig.Container {
	container := dig.New()

	AddSettingsConfiguration(container, parsed)
	golang_configurations.AddMockgenGolangConfiguration(container)
	uber_configurations.AddMockgenUberConfiguration(container)
	tui_configurations.AddMockgenTuiConfiguration(container)
	mockgen_configurations.AddMockgenConfiguration(container)
	cli_configurations.AddMockgenCliConfiguration(container)

	if hasTerminal {
		tui_configurations.AddMockgenTuiProgressConfiguration(container)
	} else {
		cli_configurations.AddMockgenCliProgressConfiguration(container)
	}

	return container
}
