package settings

type GenerationSettings struct {
	SearchDir     string
	OutputDir     string
	ExcludedPaths []string
	Prune         bool
}

func NewGenerationSettings(searchDir, outputDir string, excludedPaths []string, prune bool) *GenerationSettings {
	return &GenerationSettings{
		SearchDir:     searchDir,
		OutputDir:     outputDir,
		ExcludedPaths: excludedPaths,
		Prune:         prune,
	}
}
