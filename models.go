package qwencli

// OAuthCredentials структура для хранения OAuth учетных данных.
// Используется для сохранения и загрузки токенов аутентификации из файла.
type OAuthCredentials struct {
	AccessToken  string `json:"access_token"`           // Токен доступа для API запросов
	RefreshToken string `json:"refresh_token"`          // Токен для обновления access token
	TokenType    string `json:"token_type"`             // Тип токена (обычно "Bearer")
	ExpiryDate   int64  `json:"expiry_date"`            // Время истечения токена в миллисекундах (Unix timestamp * 1000)
	ResourceURL  string `json:"resource_url,omitempty"` // Базовый URL для API запросов
}

// Content структура для содержимого сообщения.
// Используется в более старом формате API, сейчас используется Message.
type Content struct {
	Role  string `json:"role"`  // Роль отправителя сообщения (user, assistant, system)
	Parts []Part `json:"parts"` // Части сообщения (текст или медиа контент)
}

// Part структура для части сообщения.
// Может содержать либо текст, либо inline данные (например, изображения).
type Part struct {
	Text       string      `json:"text,omitempty"`       // Текстовое содержимое
	InlineData *InlineData `json:"inlineData,omitempty"` // Встроенные данные (изображения, файлы)
}

// InlineData структура для inline данных (например, изображений).
// Используется для передачи медиа контента в base64 формате.
type InlineData struct {
	MimeType string `json:"mimeType"` // MIME тип данных (например, "image/png")
	Data     string `json:"data"`     // Данные в base64 кодировке
}

// ImageData структура для данных изображения.
// Упрощенная структура для работы с изображениями.
type ImageData struct {
	MimeType string // MIME тип изображения
	Data     string // Данные изображения в base64
}

// GenerationConfig структура для конфигурации генерации.
// Позволяет настроить параметры генерации текста.
type GenerationConfig struct {
	Temperature     float64 `json:"temperature,omitempty"`     // Температура генерации (0.0-1.0), контролирует случайность
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"` // Максимальное количество токенов в ответе
	TopP            float64 `json:"topP,omitempty"`            // Nucleus sampling параметр
	TopK            int     `json:"topK,omitempty"`            // Top-K sampling параметр
}

// SafetySetting структура для настроек безопасности.
// Позволяет контролировать фильтрацию контента по различным категориям.
type SafetySetting struct {
	Category  string `json:"category"`  // Категория безопасности
	Threshold string `json:"threshold"` // Порог фильтрации
}

// QwenResponse структура ответа от Qwen API.
// Используется в более старом формате API.
type QwenResponse struct {
	Candidates    []Candidate   `json:"choices"`         // Варианты ответов от модели
	UsageMetadata UsageMetadata `json:"usage,omitempty"` // Метаданные использования токенов
}

// Candidate структура кандидата ответа.
// Представляет один вариант ответа от модели.
type Candidate struct {
	Index        int                    `json:"index"`                   // Индекс варианта ответа
	Message      QwenAPIResponseMessage `json:"message"`                 // Сообщение с ответом
	FinishReason string                 `json:"finish_reason,omitempty"` // Причина завершения генерации (stop, length, etc.)
}

// QwenAPIResponseMessage структура сообщения в ответе.
// Содержит сгенерированный текст и метаданные.
type QwenAPIResponseMessage struct {
	Role    string `json:"role"`    // Роль отправителя (обычно "assistant")
	Content string `json:"content"` // Сгенерированный текст
}

// UsageMetadata структура метаданных использования токенов.
// Содержит информацию о количестве использованных токенов.
type UsageMetadata struct {
	PromptTokens     int `json:"prompt_tokens"`     // Количество токенов в промпте
	CompletionTokens int `json:"completion_tokens"` // Количество токенов в ответе
	TotalTokens      int `json:"total_tokens"`      // Общее количество токенов
}

// ProjectDiscoveryRequest структура для запроса обнаружения проекта.
// Используется в специфических API методах для работы с проектами.
type ProjectDiscoveryRequest struct {
	Project  string `json:"project"` // Идентификатор проекта
	Metadata struct {
		IdeType     string `json:"ideType"`     // Тип IDE
		Platform    string `json:"platform"`    // Платформа
		PluginType  string `json:"pluginType"`  // Тип плагина
		DuetProject string `json:"duetProject"` // Проект Duet
	} `json:"metadata"`
}

// ProjectDiscoveryResponse структура ответа обнаружения проекта.
// Содержит информацию о найденном проекте и доступных уровнях.
type ProjectDiscoveryResponse struct {
	Project      interface{} `json:"project"` // Информация о проекте
	AllowedTiers []struct {
		Id        string `json:"id"`        // Идентификатор уровня
		IsDefault bool   `json:"isDefault"` // Является ли уровень по умолчанию
	} `json:"allowedTiers"` // Доступные уровни доступа
}

// OnboardUserRequest структура для запроса регистрации пользователя.
// Используется при onboarding новых пользователей.
type OnboardUserRequest struct {
	TierId   string `json:"tierId"`  // Идентификатор уровня доступа
	Project  string `json:"project"` // Идентификатор проекта
	Metadata struct {
		IdeType     string `json:"ideType"`     // Тип IDE
		Platform    string `json:"platform"`    // Платформа
		PluginType  string `json:"pluginType"`  // Тип плагина
		DuetProject string `json:"duetProject"` // Проект Duet
	} `json:"metadata"`
}

// OnboardUserResponse структура ответа регистрации пользователя.
// Содержит результат операции onboarding.
type OnboardUserResponse struct {
	Done     bool `json:"done"` // Флаг завершения операции
	Response struct {
		Project struct {
			Id string `json:"id"` // Идентификатор созданного проекта
		} `json:"project"`
	} `json:"response"`
}

// QwenChatCompletionRequest структура для запроса к Qwen API в формате OpenAI.
// Совместима с OpenAI Chat Completion API.
type QwenChatCompletionRequest struct {
	Model          string             `json:"model"`                     // Название модели (ModelQwen3CoderPlus или ModelQwen3CoderFlash)
	Messages       []Message          `json:"messages"`                  // Массив сообщений в диалоге
	Temperature    float64            `json:"temperature,omitempty"`     // Температура генерации (0.0-2.0)
	MaxTokens      int                `json:"max_tokens,omitempty"`      // Максимальное количество токенов в ответе
	Stream         bool               `json:"stream,omitempty"`          // Включить потоковую передачу ответа
	StreamOptions  *QwenStreamOptions `json:"stream_options,omitempty"`  // Опции для потоковой передачи
	TopP           float64            `json:"top_p,omitempty"`           // Nucleus sampling параметр
	TopK           int                `json:"top_k,omitempty"`           // Top-K sampling параметр
	SafetySettings []SafetySetting    `json:"safety_settings,omitempty"` // Настройки безопасности контента
	Tools          interface{}        `json:"tools,omitempty"`           // Определения инструментов для function calling
	ToolChoice     interface{}        `json:"tool_choice,omitempty"`     // Выбор использования инструментов
}

// QwenStreamOptions опции для потокового ответа.
// Позволяет настроить параметры SSE потока.
type QwenStreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"` // Включить информацию об использовании токенов в поток
}

// QwenChatCompletionResponse структура ответа от Qwen API в формате OpenAI.
// Совместима с OpenAI Chat Completion Response.
type QwenChatCompletionResponse struct {
	Id                string        `json:"id"`                           // Уникальный идентификатор запроса
	Object            string        `json:"object"`                       // Тип объекта (обычно "chat.completion")
	Created           int64         `json:"created"`                      // Время создания в Unix timestamp
	Model             string        `json:"model"`                        // Использованная модель
	Choices           []QwenChoice  `json:"choices"`                      // Массив вариантов ответов
	Usage             UsageMetadata `json:"usage,omitempty"`              // Статистика использования токенов
	SystemFingerprint string        `json:"system_fingerprint,omitempty"` // Fingerprint системы
}

// QwenChoice структура выбора в ответе.
// Представляет один вариант ответа в непотоковом режиме.
type QwenChoice struct {
	Index        int                    `json:"index"`         // Индекс варианта
	Message      QwenAPIResponseMessage `json:"message"`       // Сообщение с ответом
	FinishReason string                 `json:"finish_reason"` // Причина завершения (stop, length, tool_calls, etc.)
}

// QwenChatCompletionStreamResponse структура потокового ответа.
// Используется для SSE (Server-Sent Events) потоковой передачи.
type QwenChatCompletionStreamResponse struct {
	Id                string                           `json:"id"`                           // Уникальный идентификатор запроса
	Object            string                           `json:"object"`                       // Тип объекта ("chat.completion.chunk")
	Created           int64                            `json:"created"`                      // Время создания в Unix timestamp
	Model             string                           `json:"model"`                        // Использованная модель
	Choices           []QwenChatCompletionStreamChoice `json:"choices"`                      // Массив вариантов с частичными ответами
	Usage             *UsageMetadata                   `json:"usage,omitempty"`              // Статистика использования (в финальном чанке)
	SystemFingerprint string                           `json:"system_fingerprint,omitempty"` // Fingerprint системы
}

// QwenChatCompletionStreamChoice структура выбора в потоковом ответе.
// Представляет частичный фрагмент ответа в потоковом режиме.
type QwenChatCompletionStreamChoice struct {
	Index        int                    `json:"index"`         // Индекс варианта
	Delta        QwenAPIResponseMessage `json:"delta"`         // Дельта (частичное содержимое)
	FinishReason *string                `json:"finish_reason"` // Причина завершения (null до последнего чанка)
}
