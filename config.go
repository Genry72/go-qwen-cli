package qwencli

import (
	"time"
)

// Config содержит настройки конфигурации для Qwen клиента
type Config struct {
	// ClientID - OAuth client ID для авторизации
	ClientID string

	// OAuthBaseURL - базовый URL для OAuth авторизации
	OAuthBaseURL string

	// TokenRefreshBuffer - буфер времени (в миллисекундах) для обновления токена до истечения
	TokenRefreshBuffer int64

	// CredentialsPath - путь к файлу с OAuth credentials
	CredentialsPath string

	// BaseURL - базовый URL для API запросов
	BaseURL string

	// DefaultModel - модель по умолчанию для генерации
	DefaultModel string

	// Timeout - таймаут для HTTP запросов
	Timeout time.Duration

	// Logger - интерфейс логгера для вывода сообщений
	Logger Logger

	// EnableBackgroundRefresh - включить фоновое обновление токенов
	EnableBackgroundRefresh bool

	// RefreshCheckInterval - интервал проверки токенов для фонового обновления
	RefreshCheckInterval time.Duration
}

// DefaultConfig возвращает конфигурацию по умолчанию
func DefaultConfig() *Config {
	return &Config{
		ClientID:                "f0304373b74a44d2b584a3fb70ca9e56",
		OAuthBaseURL:            "https://chat.qwen.ai",
		TokenRefreshBuffer:      30000, // 30 секунд
		CredentialsPath:         "",    // Будет определен автоматически
		BaseURL:                 "https://dashscope.aliyuncs.com/compatible-mode/v1",
		DefaultModel:            ModelQwen3CoderPlus,
		Timeout:                 60 * time.Second,
		Logger:                  &NoOpLogger{}, // По умолчанию без логирования
		EnableBackgroundRefresh: true,
		RefreshCheckInterval:    5 * time.Minute,
	}
}

// ClientOption - функция для настройки Config
type ClientOption func(*Config)

// WithCredentialsPath устанавливает путь к файлу credentials
func WithCredentialsPath(path string) ClientOption {
	return func(c *Config) {
		c.CredentialsPath = path
	}
}

// WithLogger устанавливает кастомный логгер
func WithLogger(logger Logger) ClientOption {
	return func(c *Config) {
		c.Logger = logger
	}
}

// WithDefaultModel устанавливает модель по умолчанию
func WithDefaultModel(model string) ClientOption {
	return func(c *Config) {
		c.DefaultModel = model
	}
}

// WithTimeout устанавливает таймаут для HTTP запросов
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

// WithBackgroundRefresh включает или отключает фоновое обновление токенов
func WithBackgroundRefresh(enabled bool) ClientOption {
	return func(c *Config) {
		c.EnableBackgroundRefresh = enabled
	}
}

// WithRefreshInterval устанавливает интервал проверки токенов
func WithRefreshInterval(interval time.Duration) ClientOption {
	return func(c *Config) {
		c.RefreshCheckInterval = interval
	}
}

// WithClientID устанавливает кастомный OAuth client ID
func WithClientID(clientID string) ClientOption {
	return func(c *Config) {
		c.ClientID = clientID
	}
}

// WithBaseURL устанавливает базовый URL для API
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}
