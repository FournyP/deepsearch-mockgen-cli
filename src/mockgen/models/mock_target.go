package models

// MockTarget is one interface to mock and where its mock is written.
type MockTarget struct {
	InterfaceName string
	SourcePath    string
	MockPath      string
	// ExcludedInterfaces are the other interfaces of the source file, left out of this mock file.
	ExcludedInterfaces []string
}
