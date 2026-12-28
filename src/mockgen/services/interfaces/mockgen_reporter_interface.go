package interfaces

type MockgenReporterInterface interface {
	NoInterfacesFound()
	MocksPruned(paths []string)
}
