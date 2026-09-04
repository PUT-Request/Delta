package di

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // register SQLite driver for assistant service wiring tests.

	"github.com/omarluq/librecode/internal/config"
	"github.com/omarluq/librecode/internal/core"
	"github.com/omarluq/librecode/internal/database"
	"github.com/omarluq/librecode/internal/model"
	"github.com/omarluq/librecode/internal/testutil"
)

func TestNewAssistantServiceWiresRuntimeOptions(t *testing.T) {
	t.Parallel()

	injector := do.New()
	databaseService := newTestDatabaseService(t)
	do.ProvideValue(injector, databaseService)
	modelRegistry := provideTestAssistantDependencies(t, injector)

	service, err := NewAssistantService(injector)

	require.NoError(t, err)
	require.NotNil(t, service.Runtime)
	require.NotNil(t, service.Agents)
	assert.Same(t, databaseService.Sessions, service.Runtime.SessionRepository())
	assert.Same(t, modelRegistry, service.Runtime.ModelRegistry())
	assertRuntimeCapabilitiesUnavailable(t, service)
}

func provideTestAssistantDependencies(t *testing.T, injector do.Injector) *model.Registry {
	t.Helper()

	return provideTestAssistantDependenciesWithConfig(t, injector, testServiceConfig())
}

func provideTestAssistantDependenciesWithConfig(
	t *testing.T,
	injector do.Injector,
	cfg *config.Config,
) *model.Registry {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	do.ProvideValue(injector, &ConfigService{cfg: cfg, path: "", interactive: false})

	return provideTestAssistantDependenciesExceptConfig(t, injector, logger)
}

func provideTestAssistantDependenciesExceptConfig(
	t *testing.T,
	injector do.Injector,
	logger *slog.Logger,
) *model.Registry {
	t.Helper()

	do.ProvideValue(injector, &CacheService{Responses: nil})

	modelRegistry := newTestModelRegistry(t)
	do.ProvideValue(injector, &ModelService{Registry: modelRegistry})
	do.ProvideValue(injector, &SkillsService{Cache: core.NewSkillsCache()})
	do.ProvideValue(injector, &LoggerService{
		SlogLogger:    logger,
		ZerologLogger: newZerologLogger(testServiceConfig(), io.Discard),
	})

	toolService, err := NewToolService(injector)
	require.NoError(t, err)
	do.ProvideValue(injector, toolService)

	databaseService := do.MustInvoke[*DatabaseService](injector)
	if databaseService.Tasks == nil || databaseService.ToolTasks == nil {
		do.ProvideValue(injector, &TaskRuntimeService{Runtime: nil, Manager: nil, Tools: nil})
	} else {
		taskRuntime, err := NewTaskRuntimeService(injector)
		require.NoError(t, err)
		do.ProvideValue(injector, taskRuntime)
	}

	t.Cleanup(func() {
		if skills := do.MustInvoke[*SkillsService](injector); skills.Cache != nil {
			skills.Cache.Close()
		}
	})

	return modelRegistry
}

func newTestDatabaseService(t *testing.T) *DatabaseService {
	t.Helper()

	connection, err := sql.Open(sqliteDriverName, ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, connection.Close()) })
	connection.SetMaxOpenConns(1)
	require.NoError(t, database.Migrate(context.Background(), connection))

	workflows := testutil.WorkflowRepository(t, connection)
	toolTasks := testutil.ToolTaskRepository(t, connection)

	return &DatabaseService{
		DB:          connection,
		Sessions:    testutil.SessionRepository(t, connection),
		Documents:   testutil.DocumentRepository(t, connection),
		Tasks:       workflows.Tasks(),
		AgentTasks:  workflows.AgentTasks(),
		Workflows:   workflows,
		ToolTasks:   toolTasks,
		Completions: nil,
		path:        "",
	}
}

func newTestModelRegistry(t *testing.T) *model.Registry {
	t.Helper()

	return model.NewRegistryContext(t.Context(), &model.RegistryOptions{
		ConfigReader: nil,
		Model: model.ModelConfig{
			BaseURL: "https://example.test/v1",
			APIKey:  "test-key",
			Model:   "test-model",
			API:     "openai-completions",
			Headers: nil,
			Compat:  nil,
		},
	})
}
