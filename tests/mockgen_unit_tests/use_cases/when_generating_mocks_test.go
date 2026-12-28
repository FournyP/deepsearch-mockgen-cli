package use_cases_test

import (
	"errors"
	"testing"

	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/models"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/settings"
	"github.com/FournyP/deepsearch-mockgen-cli/src/mockgen/use_cases"
	interfaces_mocks "github.com/FournyP/deepsearch-mockgen-cli/tests/mockgen_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type WhenGeneratingMocksTestingSuite struct {
	sut *use_cases.GenerateMocks

	mockInterfaceFinder    *interfaces_mocks.MockInterfaceFinderInterface
	mockInterfaceSelector  *interfaces_mocks.MockInterfaceSelectorInterface
	mockPrompter           *interfaces_mocks.MockPrompterInterface
	mockMockPathBuilder    *interfaces_mocks.MockMockPathBuilderInterface
	mockMockBatchGenerator *interfaces_mocks.MockMockBatchGeneratorInterface
	mockProgressReporter   *interfaces_mocks.MockProgressReporterInterface
	mockMockPruner         *interfaces_mocks.MockMockPrunerInterface
	mockMockgenReporter    *interfaces_mocks.MockMockgenReporterInterface
}

func WhenGeneratingMocksBeforeEach(
	t *testing.T,
	generationSettings *settings.GenerationSettings,
	interactionSettings *settings.InteractionSettings,
) *WhenGeneratingMocksTestingSuite {
	mockController := gomock.NewController(t)
	suite := &WhenGeneratingMocksTestingSuite{
		mockInterfaceFinder:    interfaces_mocks.NewMockInterfaceFinderInterface(mockController),
		mockInterfaceSelector:  interfaces_mocks.NewMockInterfaceSelectorInterface(mockController),
		mockPrompter:           interfaces_mocks.NewMockPrompterInterface(mockController),
		mockMockPathBuilder:    interfaces_mocks.NewMockMockPathBuilderInterface(mockController),
		mockMockBatchGenerator: interfaces_mocks.NewMockMockBatchGeneratorInterface(mockController),
		mockProgressReporter:   interfaces_mocks.NewMockProgressReporterInterface(mockController),
		mockMockPruner:         interfaces_mocks.NewMockMockPrunerInterface(mockController),
		mockMockgenReporter:    interfaces_mocks.NewMockMockgenReporterInterface(mockController),
	}
	suite.sut = use_cases.NewGenerateMocks(
		suite.mockInterfaceFinder,
		suite.mockInterfaceSelector,
		suite.mockPrompter,
		suite.mockMockPathBuilder,
		suite.mockMockBatchGenerator,
		suite.mockProgressReporter,
		suite.mockMockPruner,
		suite.mockMockgenReporter,
		generationSettings,
		interactionSettings,
	)
	return suite
}

// expectGeneration captures the targets handed to the batch generator and
// drains its updates through the progress reporter.
func (s *WhenGeneratingMocksTestingSuite) expectGeneration(
	progressErr error,
	updatesSent ...models.ProgressUpdate,
) *[]models.MockTarget {
	generated := new([]models.MockTarget)
	s.mockMockBatchGenerator.EXPECT().
		Generate(gomock.Any(), gomock.Any()).
		DoAndReturn(func(targets []models.MockTarget, updates chan<- models.ProgressUpdate) {
			*generated = targets
			for _, update := range updatesSent {
				updates <- update
			}
			close(updates)
		})
	s.mockProgressReporter.EXPECT().
		Report(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ int, updates <-chan models.ProgressUpdate) error {
			for range updates {
			}
			return progressErr
		})
	return generated
}

func (s *WhenGeneratingMocksTestingSuite) expectDefaultPaths() {
	s.mockMockPathBuilder.EXPECT().
		Build("src", "out", gomock.Any(), gomock.Any()).
		DoAndReturn(func(_, _, _, name string) string { return "out/" + name + "_mock.go" }).
		AnyTimes()
}

var foundInterfaces = []models.InterfaceDeclaration{
	{Name: "Alpha", SourcePath: "src/a.go"},
	{Name: "Beta", SourcePath: "src/b.go"},
}

func TestWhenGeneratingMocks(t *testing.T) {
	t.Parallel()

	t.Run("Given no directories on the command line", func(t *testing.T) {
		t.Parallel()

		t.Run("Should prompt for the search and output directories", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("", "", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			gomock.InOrder(
				suite.mockPrompter.EXPECT().Prompt("Enter the search directory:", "").Return("src", nil),
				suite.mockPrompter.EXPECT().Prompt("Enter the output directory:", "").Return("out", nil),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return([]models.InterfaceDeclaration{}, nil)
			suite.mockMockgenReporter.EXPECT().NoInterfacesFound()

			require.NoError(t, suite.sut.Execute())
		})

		t.Run("Should stop when a prompt is cancelled", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockPrompter.EXPECT().Prompt(gomock.Any(), gomock.Any()).Return("", errors.New("cancelled"))

			assert.ErrorContains(t, suite.sut.Execute(), "cancelled")
		})
	})

	t.Run("Given a search directory without interfaces", func(t *testing.T) {
		t.Parallel()

		t.Run("Should report it and generate nothing", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(false, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return([]models.InterfaceDeclaration{}, nil)
			suite.mockMockgenReporter.EXPECT().NoInterfacesFound()

			require.NoError(t, suite.sut.Execute())
		})
	})

	t.Run("Given an unreadable search directory", func(t *testing.T) {
		t.Parallel()

		t.Run("Should propagate the failure", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(false, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(nil, errors.New("broken"))

			assert.ErrorContains(t, suite.sut.Execute(), "broken")
		})
	})

	t.Run("Given excluded paths", func(t *testing.T) {
		t.Parallel()

		t.Run("Should pass them to the interface search", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", []string{"clients"}, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", []string{"clients"}).Return(nil, nil)
			suite.mockMockgenReporter.EXPECT().NoInterfacesFound()

			require.NoError(t, suite.sut.Execute())
		})
	})

	t.Run("Given accept all and skipped path prompts", func(t *testing.T) {
		t.Parallel()

		t.Run("Should generate every interface at its default path", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.expectDefaultPaths()
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Alpha", SourcePath: "src/a.go", MockPath: "out/Alpha_mock.go"},
				{InterfaceName: "Beta", SourcePath: "src/b.go", MockPath: "out/Beta_mock.go"},
			}, *generated)
		})
	})

	t.Run("Given two source files declaring the same interface name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should generate a mock for each source file", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return([]models.InterfaceDeclaration{
				{Name: "Saver", SourcePath: "src/a/a.go"},
				{Name: "Saver", SourcePath: "src/b/b.go"},
			}, nil)
			suite.mockMockPathBuilder.EXPECT().Build("src", "out", "src/a/a.go", "Saver").Return("out/a/saver_mock.go")
			suite.mockMockPathBuilder.EXPECT().Build("src", "out", "src/b/b.go", "Saver").Return("out/b/saver_mock.go")
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Saver", SourcePath: "src/a/a.go", MockPath: "out/a/saver_mock.go"},
				{InterfaceName: "Saver", SourcePath: "src/b/b.go", MockPath: "out/b/saver_mock.go"},
			}, *generated)
		})
	})

	t.Run("Given a source file declaring several interfaces", func(t *testing.T) {
		t.Parallel()

		declarations := []models.InterfaceDeclaration{
			{Name: "Alpha", SourcePath: "src/a.go"},
			{Name: "Beta", SourcePath: "src/a.go"},
			{Name: "Gamma", SourcePath: "src/g.go"},
		}

		t.Run("Should exclude from each mock the other interfaces of its file", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(declarations, nil)
			suite.expectDefaultPaths()
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Alpha", SourcePath: "src/a.go", MockPath: "out/Alpha_mock.go", ExcludedInterfaces: []string{"Beta"}},
				{InterfaceName: "Beta", SourcePath: "src/a.go", MockPath: "out/Beta_mock.go", ExcludedInterfaces: []string{"Alpha"}},
				{InterfaceName: "Gamma", SourcePath: "src/g.go", MockPath: "out/Gamma_mock.go"},
			}, *generated)
		})

		t.Run("Should keep together the interfaces sent to the same mock path", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(declarations[:2], nil)
			suite.expectDefaultPaths()
			gomock.InOrder(
				suite.mockPrompter.EXPECT().Prompt(gomock.Any(), gomock.Any()).Return("out/both_mock.go", nil),
				suite.mockPrompter.EXPECT().Prompt(gomock.Any(), gomock.Any()).Return("./out/both_mock.go", nil),
			)
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Alpha", SourcePath: "src/a.go", MockPath: "out/both_mock.go"},
				{InterfaceName: "Beta", SourcePath: "src/a.go", MockPath: "./out/both_mock.go"},
			}, *generated)
		})

		t.Run("Should exclude the interfaces that weren't selected", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(false, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(declarations, nil)
			suite.mockInterfaceSelector.EXPECT().Select(declarations).Return(declarations[:1], nil)
			suite.expectDefaultPaths()
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Alpha", SourcePath: "src/a.go", MockPath: "out/Alpha_mock.go", ExcludedInterfaces: []string{"Beta"}},
			}, *generated)
		})
	})

	t.Run("Given a source file declaring an interface and a type constraint", func(t *testing.T) {
		t.Parallel()

		t.Run("Should mock the interface and exclude the type constraint", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return([]models.InterfaceDeclaration{
				{Name: "Alpha", SourcePath: "src/a.go"},
				{Name: "Key", SourcePath: "src/a.go", IsConstraint: true},
			}, nil)
			suite.expectDefaultPaths()
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Alpha", SourcePath: "src/a.go", MockPath: "out/Alpha_mock.go", ExcludedInterfaces: []string{"Key"}},
			}, *generated)
		})
	})

	t.Run("Given an interactive selection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should only generate the selected interfaces at the confirmed paths", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(false, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.mockInterfaceSelector.EXPECT().Select(foundInterfaces).Return([]models.InterfaceDeclaration{{Name: "Beta", SourcePath: "src/b.go"}}, nil)
			suite.expectDefaultPaths()
			suite.mockPrompter.EXPECT().
				Prompt("Mock path for Beta (src/b.go):", "out/Beta_mock.go").
				Return("custom/beta_mock.go", nil)
			generated := suite.expectGeneration(nil)

			require.NoError(t, suite.sut.Execute())
			assert.Equal(t, []models.MockTarget{
				{InterfaceName: "Beta", SourcePath: "src/b.go", MockPath: "custom/beta_mock.go"},
			}, *generated)
		})

		t.Run("Should stop when the selection is cancelled", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(false, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.mockInterfaceSelector.EXPECT().Select(foundInterfaces).Return(nil, errors.New("cancelled"))

			assert.ErrorContains(t, suite.sut.Execute(), "cancelled")
		})

		t.Run("Should stop when a path prompt is cancelled", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, false),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.expectDefaultPaths()
			suite.mockPrompter.EXPECT().Prompt(gomock.Any(), gomock.Any()).Return("", errors.New("cancelled"))

			assert.ErrorContains(t, suite.sut.Execute(), "cancelled")
		})
	})

	t.Run("Given a failing progress UI", func(t *testing.T) {
		t.Parallel()

		t.Run("Should propagate the failure", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, false),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.expectDefaultPaths()
			progressErr := errors.New("no tty")
			suite.expectGeneration(progressErr)

			assert.ErrorIs(t, suite.sut.Execute(), progressErr)
		})
	})

	t.Run("Given a mock that fails to generate", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an error naming the failed mock and prune nothing", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, true),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.expectDefaultPaths()
			suite.expectGeneration(
				nil,
				models.ProgressUpdate{Name: "Alpha", SourcePath: "src/a.go"},
				models.ProgressUpdate{Name: "Beta", SourcePath: "src/b.go", Err: errors.New("mockgen missing")},
			)

			assert.EqualError(t, suite.sut.Execute(), "1 of 2 mocks failed:\nBeta (src/b.go): mockgen missing")
		})
	})

	t.Run("Given pruning is enabled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should prune using all found interfaces, not only the selected ones", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, true),
				settings.NewInteractionSettings(false, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.mockInterfaceSelector.EXPECT().Select(foundInterfaces).Return(foundInterfaces[:1], nil)
			suite.expectDefaultPaths()
			suite.expectGeneration(nil)
			suite.mockMockPruner.EXPECT().Prune("src", "out", foundInterfaces).Return([]string{"out/old_mock.go"}, nil)
			suite.mockMockgenReporter.EXPECT().MocksPruned([]string{"out/old_mock.go"})

			require.NoError(t, suite.sut.Execute())
		})

		t.Run("Should prune even when no interface is left", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, true),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return([]models.InterfaceDeclaration{}, nil)
			suite.mockMockgenReporter.EXPECT().NoInterfacesFound()
			suite.mockMockPruner.EXPECT().Prune("src", "out", gomock.Len(0)).Return([]string{"out/old_mock.go"}, nil)
			suite.mockMockgenReporter.EXPECT().MocksPruned([]string{"out/old_mock.go"})

			require.NoError(t, suite.sut.Execute())
		})

		t.Run("Should return the pruning error", func(t *testing.T) {
			t.Parallel()

			suite := WhenGeneratingMocksBeforeEach(
				t,
				settings.NewGenerationSettings("src", "out", nil, true),
				settings.NewInteractionSettings(true, true),
			)
			suite.mockInterfaceFinder.EXPECT().Find("src", nil).Return(foundInterfaces, nil)
			suite.expectDefaultPaths()
			suite.expectGeneration(nil)
			pruneErr := errors.New("denied")
			suite.mockMockPruner.EXPECT().Prune("src", "out", foundInterfaces).Return(nil, pruneErr)
			suite.mockMockgenReporter.EXPECT().MocksPruned(nil)

			assert.ErrorIs(t, suite.sut.Execute(), pruneErr)
		})
	})
}
