package services

import (
	"fmt"
	"log"
)

type MockgenReporter struct{}

func NewMockgenReporter() *MockgenReporter {
	return &MockgenReporter{}
}

func (r *MockgenReporter) NoInterfacesFound() {
	log.Println("No interfaces found")
}

func (r *MockgenReporter) MocksPruned(paths []string) {
	for _, path := range paths {
		fmt.Println("Pruned", path)
	}
}
