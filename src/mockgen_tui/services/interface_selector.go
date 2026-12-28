package services

import (
	"errors"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	mockgen_models "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
	tui_models "github.com/FournyP/deepsearch-mockgen-cli/src/mockgen_tui/models"
)

type InterfaceSelector struct{}

func NewInterfaceSelector() *InterfaceSelector {
	return &InterfaceSelector{}
}

func (s *InterfaceSelector) Select(
	declarations []mockgen_models.InterfaceDeclaration,
) ([]mockgen_models.InterfaceDeclaration, error) {
	items := make([]list.Item, 0, len(declarations))
	for _, declaration := range declarations {
		items = append(items, tui_models.InterfaceItem{Name: declaration.Name, Path: declaration.SourcePath})
	}

	final, err := tea.NewProgram(tui_models.NewInterfaceSelectorModel(items)).Run()
	if err != nil {
		return nil, err
	}

	model, ok := final.(tui_models.InterfaceSelectorModel)
	if !ok {
		return nil, nil
	}
	if model.Cancelled {
		return nil, errors.New("cancelled")
	}
	return model.SelectedInterfaces(), nil
}
