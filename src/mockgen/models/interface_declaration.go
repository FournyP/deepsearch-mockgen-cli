package models

// InterfaceDeclaration identifies an interface by name and file, as packages may reuse a name.
type InterfaceDeclaration struct {
	Name       string
	SourcePath string
	// IsConstraint marks an interface usable only as a type constraint, which has no value to mock.
	IsConstraint bool
}
