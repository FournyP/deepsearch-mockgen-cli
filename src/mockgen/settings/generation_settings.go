package settings

type GenerationSettings struct {
	SearchDir     string
	OutputDir     string
	ExcludedPaths []string
}

func NewGenerationSettings(searchDir, outputDir string, excludedPaths []string) *GenerationSettings {
	return &GenerationSettings{
		SearchDir:     searchDir,
		OutputDir:     outputDir,
		ExcludedPaths: excludedPaths,
	}
}
