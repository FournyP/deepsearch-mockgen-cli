package interfaces

import "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"

type MockPrunerInterface interface {
	// Prune deletes the generated mocks under outputDir whose source is under searchDir and whose
	// interfaces are all missing from found, then returns the deleted paths.
	Prune(searchDir, outputDir string, found []models.InterfaceDeclaration) ([]string, error)
}
