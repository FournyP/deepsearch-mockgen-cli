package interfaces

import "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"

type InterfaceFinderInterface interface {
	// Find returns every interface declared under root, sorted by name then source path.
	Find(root string) ([]models.InterfaceDeclaration, error)
}
