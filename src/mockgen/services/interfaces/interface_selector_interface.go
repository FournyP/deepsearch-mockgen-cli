package interfaces

import "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"

type InterfaceSelectorInterface interface {
	// Select lets the user pick interfaces and returns the picked ones, in the given order.
	Select(declarations []models.InterfaceDeclaration) ([]models.InterfaceDeclaration, error)
}
