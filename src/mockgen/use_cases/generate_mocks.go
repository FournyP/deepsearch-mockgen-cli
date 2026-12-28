package use_cases

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/services/interfaces"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/settings"
)

const (
	searchDirQuestion = "Enter the search directory:"
	outputDirQuestion = "Enter the output directory:"
)

type GenerateMocks struct {
	interfaceFinder     interfaces.InterfaceFinderInterface
	interfaceSelector   interfaces.InterfaceSelectorInterface
	prompter            interfaces.PrompterInterface
	mockPathBuilder     interfaces.MockPathBuilderInterface
	mockBatchGenerator  interfaces.MockBatchGeneratorInterface
	progressReporter    interfaces.ProgressReporterInterface
	mockPruner          interfaces.MockPrunerInterface
	mockgenReporter     interfaces.MockgenReporterInterface
	generationSettings  *settings.GenerationSettings
	interactionSettings *settings.InteractionSettings
}

func NewGenerateMocks(
	interfaceFinder interfaces.InterfaceFinderInterface,
	interfaceSelector interfaces.InterfaceSelectorInterface,
	prompter interfaces.PrompterInterface,
	mockPathBuilder interfaces.MockPathBuilderInterface,
	mockBatchGenerator interfaces.MockBatchGeneratorInterface,
	progressReporter interfaces.ProgressReporterInterface,
	mockPruner interfaces.MockPrunerInterface,
	mockgenReporter interfaces.MockgenReporterInterface,
	generationSettings *settings.GenerationSettings,
	interactionSettings *settings.InteractionSettings,
) *GenerateMocks {
	return &GenerateMocks{
		interfaceFinder:     interfaceFinder,
		interfaceSelector:   interfaceSelector,
		prompter:            prompter,
		mockPathBuilder:     mockPathBuilder,
		mockBatchGenerator:  mockBatchGenerator,
		progressReporter:    progressReporter,
		mockPruner:          mockPruner,
		mockgenReporter:     mockgenReporter,
		generationSettings:  generationSettings,
		interactionSettings: interactionSettings,
	}
}

func (u *GenerateMocks) Execute() error {
	searchDir, err := u.resolveDir(u.generationSettings.SearchDir, searchDirQuestion)
	if err != nil {
		return err
	}

	outputDir, err := u.resolveDir(u.generationSettings.OutputDir, outputDirQuestion)
	if err != nil {
		return err
	}

	found, err := u.interfaceFinder.Find(searchDir, u.generationSettings.ExcludedPaths)
	if err != nil {
		return err
	}

	mockable := slices.DeleteFunc(slices.Clone(found), func(declaration models.InterfaceDeclaration) bool {
		return declaration.IsConstraint
	})
	if len(mockable) == 0 {
		u.mockgenReporter.NoInterfacesFound()
	} else if err := u.selectAndGenerate(searchDir, outputDir, found, mockable); err != nil {
		return err
	}

	if !u.generationSettings.Prune {
		return nil
	}
	return u.prune(searchDir, outputDir, mockable)
}

func (u *GenerateMocks) selectAndGenerate(
	searchDir, outputDir string,
	found, mockable []models.InterfaceDeclaration,
) error {
	selected, err := u.selectInterfaces(mockable)
	if err != nil {
		return err
	}

	targets, err := u.buildTargets(searchDir, outputDir, found, selected)
	if err != nil {
		return err
	}
	return u.generate(targets)
}

// resolveDir prompts for a directory when none was given on the command line.
func (u *GenerateMocks) resolveDir(dir, question string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	return u.prompter.Prompt(question, "")
}

func (u *GenerateMocks) selectInterfaces(
	found []models.InterfaceDeclaration,
) ([]models.InterfaceDeclaration, error) {
	if u.interactionSettings.AcceptAll {
		return found, nil
	}

	return u.interfaceSelector.Select(found)
}

// buildTargets computes the default mock path of each selected interface and,
// unless path prompts are skipped, lets the user confirm or modify it.
func (u *GenerateMocks) buildTargets(
	searchDir, outputDir string,
	found, selected []models.InterfaceDeclaration,
) ([]models.MockTarget, error) {
	targets := make([]models.MockTarget, 0, len(selected))
	for _, declaration := range selected {
		mockPath := u.mockPathBuilder.Build(searchDir, outputDir, declaration.SourcePath, declaration.Name)

		if !u.interactionSettings.SkipPathPrompt {
			var err error
			mockPath, err = u.prompter.Prompt(fmt.Sprintf("Mock path for %s (%s):", declaration.Name, declaration.SourcePath), mockPath)
			if err != nil {
				return nil, err
			}
		}

		targets = append(targets, models.MockTarget{
			InterfaceName: declaration.Name,
			SourcePath:    declaration.SourcePath,
			MockPath:      mockPath,
		})
	}

	for i := range targets {
		targets[i].ExcludedInterfaces = u.excludedInterfaces(targets[i], targets, found)
	}
	return targets, nil
}

// excludedInterfaces lists the interfaces of the target's source file that aren't
// written to its mock path, so that no mock is declared in two files.
func (u *GenerateMocks) excludedInterfaces(
	target models.MockTarget,
	targets []models.MockTarget,
	found []models.InterfaceDeclaration,
) []string {
	var excluded []string
	for _, declaration := range found {
		if declaration.SourcePath != target.SourcePath {
			continue
		}

		sharesMockPath := slices.ContainsFunc(targets, func(other models.MockTarget) bool {
			return other.InterfaceName == declaration.Name &&
				other.SourcePath == target.SourcePath &&
				filepath.Clean(other.MockPath) == filepath.Clean(target.MockPath)
		})
		if !sharesMockPath {
			excluded = append(excluded, declaration.Name)
		}
	}
	return excluded
}

// generate runs the generation in the background while the progress reporter
// consumes its updates. A progress UI failure stops the generation, so it fails the run.
func (u *GenerateMocks) generate(targets []models.MockTarget) error {
	results := make(chan models.ProgressUpdate)
	go u.mockBatchGenerator.Generate(targets, results)

	var failures []string
	updates := make(chan models.ProgressUpdate)
	go func() {
		defer close(updates)
		for result := range results {
			if result.Err != nil {
				failures = append(failures, fmt.Sprintf("%s (%s): %v", result.Name, result.SourcePath, result.Err))
			}
			updates <- result
		}
	}()

	if err := u.progressReporter.Report(len(targets), updates); err != nil {
		return fmt.Errorf("progress UI: %w", err)
	}

	if len(failures) > 0 {
		return fmt.Errorf("%d of %d mocks failed:\n%s", len(failures), len(targets), strings.Join(failures, "\n"))
	}
	return nil
}

func (u *GenerateMocks) prune(searchDir, outputDir string, found []models.InterfaceDeclaration) error {
	pruned, err := u.mockPruner.Prune(searchDir, outputDir, found)
	u.mockgenReporter.MocksPruned(pruned)
	if err != nil {
		return fmt.Errorf("prune: %w", err)
	}
	return nil
}
