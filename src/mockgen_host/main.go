package mockgen_host

import (
	"log"
	"os"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/controllers"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_cli/flags"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_host/configurations"
	"github.com/charmbracelet/x/term"
)

func Run() {
	parsed := flags.Parse(os.Args[0], os.Args[1:])

	hasTerminal := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
	container := configurations.ConfigureDI(parsed, hasTerminal)
	if err := container.Invoke(func(controller *controllers.GenerateMocksController) error {
		return controller.Execute()
	}); err != nil {
		log.Fatal(err)
	}
}
