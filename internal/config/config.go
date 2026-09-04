// Package config loads and validates application configuration.
package config

import (
	"errors"
	"fmt"
	"time"
)

// Config is the fully resolved application configuration.
type Config struct {
	App      AppConfig         `json:"app" mapstructure:"app" yaml:"app"`
	Logging  LoggingConfig     `json:"logging" mapstructure:"logging" yaml:"logging"`
	Models   ModelsConfig      `json:"models" mapstructure:"models" yaml:"models"`
	Assistant AssistantConfig  `json:"assistant" mapstructure:"assistant" yaml:"assistant"`
	Database DatabaseConfig   `json:"database" mapstructure:"database" yaml:"database"`
	Context  ContextConfig    `json:"context" mapstructure:"context" yaml:"context"`
	Cache    CacheConfig      `json:"cache" mapstructure:"cache" yaml:"cache"`
	Tasks    TaskRuntimeConfig `json:"tasks" mapstructure:"tasks" yaml:"tasks"`
	MCP      MCPConfig        `json:"mcp" mapstructure:"mcp" yaml:"mcp"`
}

// ModelsConfig is kept for backward compatibility but is no longer used for discovery.
type ModelsConfig struct{}

// ModelDiscoveryConfig is kept for backward compatibility.
type ModelDiscoveryConfig struct{}

// AppConfig contains application identity and environment settings.
type AppConfig struct {
	Name string `json:"name" mapstructure:"name" yaml:"name"`
	Env  string `json:"env" mapstructure:"env" yaml:"env"`
}

// LoggingConfig contains runtime logging settings.
type LoggingConfig struct {
	Level  string `json:"level" mapstructure:"level" yaml:"level"`
	Format string `json:"format" mapstructure:"format" yaml:"format"`
}

// DatabaseConfig contains session database persistence settings.
type DatabaseConfig struct {
	Path            string        `json:"path" mapstructure:"path" yaml:"path"`
	ApplyMigrations bool          `json:"apply_migrations" mapstructure:"apply_migrations" yaml:"apply_migrations"`
	MaxOpenConns    int           `json:"max_open_conns" mapstructure:"max_open_conns" yaml:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns" mapstructure:"max_idle_conns" yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime" mapstructure:"conn_max_lifetime" yaml:"conn_max_lifetime"`
	BusyTimeout     time.Duration `json:"busy_timeout" mapstructure:"busy_timeout" yaml:"busy_timeout"`
}

// AssistantConfig controls the assistant runtime defaults.
type AssistantConfig struct {
	Provider      string            `json:"provider" mapstructure:"provider" yaml:"provider"`
	BaseURL       string            `json:"base_url" mapstructure:"base_url" yaml:"base_url"`
	APIKey        string            `json:"api_key" mapstructure:"api_key" yaml:"api_key"`
	Model         string            `json:"model" mapstructure:"model" yaml:"model"`
	ContextWindow int               `json:"context_window" mapstructure:"context_window" yaml:"context_window"`
	MaxTokens     int               `json:"max_tokens" mapstructure:"max_tokens" yaml:"max_tokens"`
	API           string            `json:"api" mapstructure:"api" yaml:"api"`
	ThinkingLevel string            `json:"thinking_level" mapstructure:"thinking_level" yaml:"thinking_level"`
	Headers       map[string]string `json:"headers,omitempty" mapstructure:"headers" yaml:"headers,omitempty"`
	Compat        map[string]any    `json:"compat,omitempty" mapstructure:"compat" yaml:"compat,omitempty"`
	Retry         RetryConfig       `json:"retry" mapstructure:"retry" yaml:"retry"`
	Models        []ModelEntry      `json:"models,omitempty" mapstructure:"models" yaml:"models,omitempty"`
}

// ModelEntry defines one model in the models list.
type ModelEntry struct {
	Name          string            `json:"name" yaml:"name"`
	BaseURL       string            `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	APIKey        string            `json:"api_key,omitempty" yaml:"api_key,omitempty"`
	Model         string            `json:"model" yaml:"model"`
	ContextWindow int               `json:"context_window,omitempty" yaml:"context_window,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty" yaml:"max_tokens,omitempty"`
	API           string            `json:"api,omitempty" yaml:"api,omitempty"`
	Headers       map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	Compat        map[string]any    `json:"compat,omitempty" yaml:"compat,omitempty"`
}

// ContextConfig controls local context-window budgeting before provider requests.
type ContextConfig struct {
	CompactionProvider      string `json:"compaction_provider" yaml:"compaction_provider"`
	CompactionModel         string `json:"compaction_model" yaml:"compaction_model"`
	OutputReserveTokens     int    `json:"output_reserve_tokens" yaml:"output_reserve_tokens"`
	ProviderReserveTokens   int    `json:"provider_reserve_tokens" yaml:"provider_reserve_tokens"`
	SafetyMarginTokens      int    `json:"safety_margin_tokens" yaml:"safety_margin_tokens"`
	AutoCompactionThreshold int    `json:"auto_compaction_threshold" yaml:"auto_compaction_threshold"`
	RetainedTailMaxTokens   int    `json:"retained_tail_max_tokens" yaml:"retained_tail_max_tokens"`
	SummaryOutputTokens     int    `json:"summary_output_tokens" yaml:"summary_output_tokens"`
	PreflightEnabled        bool   `json:"preflight_enabled" yaml:"preflight_enabled"`
	AutoCompactionEnabled   bool   `json:"auto_compaction_enabled" yaml:"auto_compaction_enabled"`
}

// RetryConfig controls transient model request retries.
type RetryConfig struct {
	BaseDelay   time.Duration `json:"base_delay" mapstructure:"base_delay" yaml:"base_delay"`
	MaxDelay    time.Duration `json:"max_delay" mapstructure:"max_delay" yaml:"max_delay"`
	MaxAttempts int           `json:"max_attempts" mapstructure:"max_attempts" yaml:"max_attempts"`
	Enabled     bool          `json:"enabled" mapstructure:"enabled" yaml:"enabled"`
}

// Normalized returns retry settings with safe defaults for omitted values.
func (retry RetryConfig) Normalized() RetryConfig {
	if retry.MaxAttempts <= 0 {
		retry.MaxAttempts = defaultRetryMaxAttempts
	}

	if retry.BaseDelay <= 0 {
		retry.BaseDelay = defaultRetryBaseDelay
	}

	if retry.MaxDelay <= 0 {
		retry.MaxDelay = defaultRetryMaxDelay
	}

	if retry.MaxDelay < retry.BaseDelay {
		retry.MaxDelay = retry.BaseDelay
	}

	return retry
}

// TaskRuntimeConfig controls bounded durable background execution.
type TaskRuntimeConfig struct {
	Workers        int           `json:"workers" mapstructure:"workers" yaml:"workers"`
	SessionWorkers int           `json:"session_workers" mapstructure:"session_workers" yaml:"session_workers"`
	PollInterval   time.Duration `json:"poll_interval" mapstructure:"poll_interval" yaml:"poll_interval"`
	LeaseDuration  time.Duration `json:"lease_duration" mapstructure:"lease_duration" yaml:"lease_duration"`
	Heartbeat      time.Duration `json:"heartbeat_interval" mapstructure:"heartbeat_interval" yaml:"heartbeat_interval"`

	RecoveryInterval time.Duration `json:"recovery_interval" mapstructure:"recovery_interval" yaml:"recovery_interval"`
	DefaultTimeout   time.Duration `json:"default_timeout" mapstructure:"default_timeout" yaml:"default_timeout"`
	MaxTimeout       time.Duration `json:"max_timeout" mapstructure:"max_timeout" yaml:"max_timeout"`
	MaxOutcomeBytes  int           `json:"max_outcome_bytes" mapstructure:"max_outcome_bytes" yaml:"max_outcome_bytes"`
}

// CacheConfig controls assistant response caching.
type CacheConfig struct {
	Enabled  bool          `json:"enabled" mapstructure:"enabled" yaml:"enabled"`
	Capacity int           `json:"capacity" mapstructure:"capacity" yaml:"capacity"`
	TTL      time.Duration `json:"ttl" mapstructure:"ttl" yaml:"ttl"`
}

// MCPConfig controls MCP server connections loaded on startup.
type MCPConfig struct {
	Servers []MCPServerConfig `json:"servers" mapstructure:"servers" yaml:"servers"`
}

// MCPServerConfig defines a single MCP server connection.
type MCPServerConfig struct {
	Name    string            `json:"name" mapstructure:"name" yaml:"name"`
	Type    string            `json:"type" mapstructure:"type" yaml:"type"` // "stdio" or "streamable-http"
	Command string            `json:"command,omitempty" mapstructure:"command" yaml:"command,omitempty"`
	Args    []string          `json:"args,omitempty" mapstructure:"args" yaml:"args,omitempty"`
	URL     string            `json:"url,omitempty" mapstructure:"url" yaml:"url,omitempty"`
	Env     map[string]string `json:"env,omitempty" mapstructure:"env" yaml:"env,omitempty"`
}

const (
	envDevelopment = "development"
	envTest        = "test"
	envProduction  = "production"
)

// Validate ensures the configuration is internally consistent.
func (config *Config) Validate() error {
	validators := []func() error{
		config.validateApp,
		config.validateLogging,
		config.validateDatabase,
		config.validateAssistant,
		config.validateContext,
		config.validateCache,
		config.validateTasks,
		config.validateMCP,
	}

	for _, validate := range validators {
		if err := validate(); err != nil {
			return err
		}
	}

	return nil
}

// IsDev reports whether the application is running in development mode.
func (config *Config) IsDev() bool {
	return config.App.Env == envDevelopment
}

func (config *Config) validateApp() error {
	if config.App.Name == "" {
		return errors.New("config: app.name is required")
	}

	switch config.App.Env {
	case envDevelopment, envTest, envProduction:
		return nil
	default:
		return errors.New("config: app.env must be development, test, or production")
	}
}

func (config *Config) validateLogging() error {
	switch config.Logging.Level {
	case "debug", "info", "warn", "error":
	default:
		return errors.New("config: logging.level must be debug, info, warn, or error")
	}

	switch config.Logging.Format {
	case "pretty", "json":
		return nil
	default:
		return errors.New("config: logging.format must be pretty or json")
	}
}

func (config *Config) validateDatabase() error {
	if config.Database.MaxOpenConns < 1 {
		return errors.New("config: database.max_open_conns must be greater than zero")
	}

	if config.Database.MaxIdleConns < 0 {
		return errors.New("config: database.max_idle_conns cannot be negative")
	}

	if config.Database.ConnMaxLifetime < 0 {
		return errors.New("config: database.conn_max_lifetime cannot be negative")
	}

	if config.Database.BusyTimeout < 0 {
		return errors.New("config: database.busy_timeout cannot be negative")
	}

	return nil
}

func (config *Config) validateAssistant() error {
	retry := config.Assistant.Retry.Normalized()
	if config.Assistant.Retry.MaxAttempts < 0 {
		return errors.New("config: assistant.retry.max_attempts cannot be negative")
	}

	if config.Assistant.Retry.BaseDelay < 0 {
		return errors.New("config: assistant.retry.base_delay cannot be negative")
	}

	if config.Assistant.Retry.MaxDelay < 0 {
		return errors.New("config: assistant.retry.max_delay cannot be negative")
	}

	config.Assistant.Retry = retry

	return nil
}

func (config *Config) validateContext() error {
	if err := config.validateContextReserves(); err != nil {
		return err
	}

	if err := config.validateContextCompaction(); err != nil {
		return err
	}

	return config.validateCompactionModel()
}

func (config *Config) validateContextReserves() error {
	if config.Context.OutputReserveTokens < 0 {
		return errors.New("config: context.output_reserve_tokens cannot be negative")
	}

	if config.Context.ProviderReserveTokens < 0 {
		return errors.New("config: context.provider_reserve_tokens cannot be negative")
	}

	if config.Context.SafetyMarginTokens < 0 {
		return errors.New("config: context.safety_margin_tokens cannot be negative")
	}

	return nil
}

func (config *Config) validateContextCompaction() error {
	if config.Context.AutoCompactionThreshold <= 0 || config.Context.AutoCompactionThreshold > 100 {
		return errors.New("config: context.auto_compaction_threshold must be between 1 and 100")
	}

	if config.Context.RetainedTailMaxTokens <= 0 {
		return errors.New("config: context.retained_tail_max_tokens must be greater than zero")
	}

	if config.Context.SummaryOutputTokens < 0 ||
		config.Context.SummaryOutputTokens > 0 && config.Context.SummaryOutputTokens < 64 {
		return errors.New("config: context.summary_output_tokens must be zero or at least 64")
	}

	return nil
}

func (config *Config) validateCompactionModel() error {
	if (config.Context.CompactionProvider == "") != (config.Context.CompactionModel == "") {
		return errors.New(
			"config: context.compaction_provider and context.compaction_model must be configured together",
		)
	}

	return nil
}

func (config *Config) validateCache() error {
	if config.Cache.Capacity < 1 {
		return errors.New("config: cache.capacity must be greater than zero")
	}

	if config.Cache.TTL <= 0 {
		return errors.New("config: cache.ttl must be greater than zero")
	}

	return nil
}

func (config *Config) validateTasks() error {
	tasks := config.Tasks

	positiveDurations := []time.Duration{
		tasks.PollInterval,
		tasks.LeaseDuration,
		tasks.Heartbeat,
		tasks.RecoveryInterval,
		tasks.DefaultTimeout,
		tasks.MaxTimeout,
	}
	if tasks.Workers <= 0 || tasks.SessionWorkers <= 0 {
		return errors.New("config: task runtime bounds must be positive")
	}

	for _, duration := range positiveDurations {
		if duration <= 0 {
			return errors.New("config: task runtime bounds must be positive")
		}
	}

	if tasks.MaxOutcomeBytes < minimumTaskOutcomeBytes {
		return errors.New("config: tasks.max_outcome_bytes must be at least 256")
	}

	if tasks.Heartbeat >= tasks.LeaseDuration {
		return errors.New("config: tasks.heartbeat_interval must be below lease_duration")
	}

	if tasks.DefaultTimeout > tasks.MaxTimeout {
		return errors.New("config: tasks.default_timeout must not exceed max_timeout")
	}

	return nil
}

func (config *Config) validateMCP() error {
	seen := map[string]bool{}
	for _, server := range config.MCP.Servers {
		if server.Name == "" {
			return errors.New("config: mcp.servers name is required")
		}

		if seen[server.Name] {
			return fmt.Errorf("config: mcp.servers duplicate name %q", server.Name)
		}

		seen[server.Name] = true

		switch server.Type {
		case "stdio":
			if server.Command == "" {
				return fmt.Errorf("config: mcp.servers[%s] command is required for stdio type", server.Name)
			}
		case "streamable-http":
			if server.URL == "" {
				return fmt.Errorf("config: mcp.servers[%s] url is required for streamable-http type", server.Name)
			}
		default:
			return fmt.Errorf("config: mcp.servers[%s] type must be stdio or streamable-http", server.Name)
		}
	}

	return nil
}
