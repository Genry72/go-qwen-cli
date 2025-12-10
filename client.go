package qwencli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

const (
	// ModelQwen3CoderPlus - модель Qwen 3 Coder Plus для сложных задач программирования
	ModelQwen3CoderPlus = "qwen3-coder-plus"

	// ModelQwen3CoderFlash - быстрая модель Qwen 3 Coder Flash для простых задач
	ModelQwen3CoderFlash = "qwen3-coder-flash"
)

// QwenClient структура для работы с Qwen API
type QwenClient struct {
	authenticator  *QwenAuthenticator
	tokenRefresher *TokenRefresher
	baseURL        string
	logger         Logger
	config         *Config
}

// NewQwenClient создает новый клиент для работы с Qwen API с возможностью конфигурации через опции
func NewQwenClient(opts ...ClientOption) (*QwenClient, error) {
	// Создаем конфигурацию по умолчанию
	config := DefaultConfig()

	// Применяем пользовательские опции
	for _, opt := range opts {
		opt(config)
	}

	// Находим путь к credentials
	credsPath, err := findCredentials(config.CredentialsPath)
	if err != nil {
		// Если credentials не найдены, возвращаем ошибку с подсказкой
		if config.Logger != nil {
			config.Logger.Error("failed to find credentials", "error", err)
			config.Logger.Info("please ensure credentials file exists in one of the default locations")
		}
		return nil, fmt.Errorf("%w: %v", ErrCredentialsNotFound, err)
	}

	// Создаем authenticator
	auth, err := NewQwenAuthenticator(credsPath, config.Logger)
	if err != nil {
		return nil, err
	}

	qwenClient := &QwenClient{
		authenticator:  auth,
		baseURL:        config.BaseURL,
		logger:         config.Logger,
		config:         config,
		tokenRefresher: NewTokenRefresher(auth),
	}

	// Запускаем фоновое обновление токенов если включено
	if config.EnableBackgroundRefresh {
		qwenClient.tokenRefresher.StartBackgroundRefresh()
		if config.Logger != nil {
			config.Logger.Info("background token refresh enabled")
		}
	}

	return qwenClient, nil
}

// GenerateContentStream универсальная функция для потоковой обработки текстовых и изображений запросов к Qwen API.
// Эта функция использует Server-Sent Events (SSE) для получения данных в реальном времени.
// Для надежной обработки потока используется bufio.Scanner, который читает ответ построчно.
//
// Возвращает два канала: resultChan для получения фрагментов текста и errChan для ошибок.
// Каналы закрываются автоматически по завершении потока.
func (q *QwenClient) GenerateContentStream(ctx context.Context, messages []Message, model string) (<-chan string, <-chan error) {
	resultChan := make(chan string, 1)
	errChan := make(chan error, 1)

	go func() {
		defer close(resultChan)
		defer close(errChan)

		client, err := q.authenticator.GetAuthenticatedClient()
		if err != nil {
			errChan <- fmt.Errorf("failed to get authenticated client: %w", err)
			return
		}

		// Формируем тело запроса для Qwen API
		var qwenReq QwenChatCompletionRequest
		qwenReq.Model = model
		qwenReq.Messages = messages // Используем messages напрямую так как они уже правильного типа
		qwenReq.Stream = true
		qwenReq.StreamOptions = &QwenStreamOptions{
			IncludeUsage: true,
		}
		qwenReq.Temperature = 0.7
		qwenReq.MaxTokens = 8192

		// Маршалим запрос в JSON
		requestBody, err := json.Marshal(qwenReq)
		if err != nil {
			errChan <- fmt.Errorf("failed to marshal request: %w", err)
			return
		}

		// Формируем URL для стриминга
		url := q.baseURL + "/chat/completions"

		// Создаем HTTP запрос
		httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
		if err != nil {
			errChan <- fmt.Errorf("failed to create HTTP request: %w", err)
			return
		}

		// Добавляем заголовки
		httpReq.Header.Set("Authorization", "Bearer "+q.authenticator.GetAccessToken())
		httpReq.Header.Set("Content-Type", "application/json")
		// Этот заголовок указывает, что мы ожидаем потоковый ответ
		httpReq.Header.Set("Accept", "text/event-stream")

		// Выполняем запрос
		resp, err := client.Do(httpReq)
		if err != nil {
			errChan <- fmt.Errorf("failed to execute request: %w", err)
			return
		}
		defer resp.Body.Close()

		// Проверяем статус ответа
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			errChan <- fmt.Errorf("Qwen API error: %d - %s", resp.StatusCode, string(body))
			return
		}

		// Используем сканер для чтения потока построчно
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			// Игнорируем пустые строки, которые являются разделителями в SSE
			if line == "" {
				continue
			}

			// Каждая строка с данными в SSE начинается с "data: "
			if strings.HasPrefix(line, "data: ") {
				// Извлекаем JSON-часть
				jsonData := strings.TrimPrefix(line, "data: ")

				// Пропускаем [DONE] маркер
				if jsonData == "[DONE]" {
					break
				}

				var streamResp QwenChatCompletionStreamResponse
				// Декодируем JSON-объект
				if err := json.Unmarshal([]byte(jsonData), &streamResp); err != nil {
					// Логируем ошибки парсинга если включено debug логирование
					if q.logger != nil {
						q.logger.Debug("failed to parse JSON chunk from stream", "error", err, "data", jsonData)
					}
					continue
				}

				// Обрабатываем каждую часть в ответе
				for _, choice := range streamResp.Choices {
					if choice.Delta.Content != "" {
						resultChan <- choice.Delta.Content
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("failed to read streaming response: %w", err)
		}
	}()

	return resultChan, errChan
}

// GenerateContentStreamOpenAI обеспечивает совместимость с форматом OpenAI API.
// Принимает запрос в формате OpenAI и возвращает каналы для потокового ответа.
func (q *QwenClient) GenerateContentStreamOpenAI(ctx context.Context, openAIReq openai.ChatCompletionRequest) (<-chan openai.ChatCompletionStreamResponse, <-chan error) {
	resultChan := make(chan openai.ChatCompletionStreamResponse, 1)
	errChan := make(chan error, 1)

	go func() {
		defer close(resultChan)
		defer close(errChan)

		// Преобразуем OpenAI сообщения в Message
		messages := ConvertOpenAIMessagesToMessages(openAIReq.Messages)

		// Используем внутреннюю функцию для обработки запроса
		qwenResultChan, qwenErrChan := q.GenerateContentStream(ctx, messages, openAIReq.Model)

		for {
			select {
			case text, ok := <-qwenResultChan:
				if !ok {
					// Отправляем финальное сообщение с finish_reason
					finalResponse := openai.ChatCompletionStreamResponse{
						ID:      "chatcmpl-" + fmt.Sprintf("%d", time.Now().Unix()),
						Object:  "chat.completion.chunk",
						Created: time.Now().Unix(),
						Model:   openAIReq.Model,
						Choices: []openai.ChatCompletionStreamChoice{
							{
								Index: 0,
								Delta: openai.ChatCompletionStreamChoiceDelta{
									Content: "",
								},
								FinishReason: openai.FinishReasonStop,
							},
						},
					}
					resultChan <- finalResponse
					return
				}

				// Преобразуем текст в формат OpenAI stream response
				response := openai.ChatCompletionStreamResponse{
					ID:      "chatcmpl-" + fmt.Sprintf("%d", time.Now().Unix()),
					Object:  "chat.completion.chunk",
					Created: time.Now().Unix(),
					Model:   openAIReq.Model,
					Choices: []openai.ChatCompletionStreamChoice{
						{
							Index: 0,
							Delta: openai.ChatCompletionStreamChoiceDelta{
								Content: text,
							},
						},
					},
				}
				resultChan <- response
			case err, ok := <-qwenErrChan:
				if ok {
					errChan <- err
					return
				}
				// Если канал ошибок закрыт, просто выходим
				return
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			}
		}
	}()

	return resultChan, errChan
}

// GenerateContent генерирует контент с помощью Qwen API (непотоковый метод).
// Возвращает полный ответ после завершения генерации.
func (q *QwenClient) GenerateContent(ctx context.Context, messages []Message, model string) (*QwenChatCompletionResponse, error) {
	client, err := q.authenticator.GetAuthenticatedClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get authenticated client: %w", err)
	}

	// Формируем тело запроса для Qwen API
	var qwenReq QwenChatCompletionRequest
	qwenReq.Model = model
	qwenReq.Messages = messages // Используем messages напрямую так как они уже правильного типа
	qwenReq.Stream = false
	qwenReq.Temperature = 0.7
	qwenReq.MaxTokens = 8192

	// Маршалим запрос в JSON
	requestBody, err := json.Marshal(qwenReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Формируем URL
	url := q.baseURL + "/chat/completions"

	// Создаем HTTP запрос
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Добавляем заголовки
	httpReq.Header.Set("Authorization", "Bearer "+q.authenticator.GetAccessToken())
	httpReq.Header.Set("Content-Type", "application/json")

	// Выполняем запрос
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Qwen API error: %d - %s", resp.StatusCode, string(body))
	}

	// Читаем и десериализуем ответ
	var qwenResp QwenChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&qwenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &qwenResp, nil
}

// GenerateContentOpenAI генерирует контент с помощью Qwen API в формате OpenAI (непотоковый метод).
// Обеспечивает совместимость с OpenAI API интерфейсом.
func (q *QwenClient) GenerateContentOpenAI(ctx context.Context, openAIReq openai.ChatCompletionRequest) (*openai.ChatCompletionResponse, error) {
	// Преобразуем OpenAI сообщения в Message
	messages := ConvertOpenAIMessagesToMessages(openAIReq.Messages)

	// Используем внутреннюю функцию для обработки запроса
	qwenResp, err := q.GenerateContent(ctx, messages, openAIReq.Model)
	if err != nil {
		return nil, err
	}

	// Преобразуем ответ в формат OpenAI
	openaiResp := ConvertQwenResponseToOpenAI(qwenResp)
	return openaiResp, nil
}

// GenText реализует простой интерфейс для генерации текста: GenText(ctx context.Context, msg string) (string, error).
// Это удобный метод для быстрой генерации ответа на текстовое сообщение.
func (q *QwenClient) GenText(ctx context.Context, msg string) (string, error) {
	// Создаем сообщение с входным текстом
	messages := []Message{
		{
			Role: "user",
			Content: []MessageContent{
				{
					Type: "text",
					Text: msg,
				},
			},
		},
	}

	// Используем модель по умолчанию из конфигурации
	model := q.config.DefaultModel
	if model == "" {
		model = ModelQwen3CoderPlus
	}

	// Генерируем контент используя непотоковый метод
	resp, err := q.GenerateContent(ctx, messages, model)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from API")
	}

	return resp.Choices[0].Message.Content, nil
}

// HealthCheck проверяет доступность API и валидность токена.
// Выполняет простой запрос к /models endpoint для проверки аутентификации.
func (q *QwenClient) HealthCheck(ctx context.Context) error {
	client, err := q.authenticator.GetAuthenticatedClient()
	if err != nil {
		return fmt.Errorf("failed to get authenticated client: %w", err)
	}

	// Выполняем простой запрос для проверки аутентификации
	url := q.baseURL + "/models"

	// Создаем HTTP запрос
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Добавляем заголовки
	httpReq.Header.Set("Authorization", "Bearer "+q.authenticator.GetAccessToken())

	// Выполняем запрос
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Проверяем статус ответа
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health check failed: %d - %s", resp.StatusCode, string(body))
	}

	return nil
}

// Close корректно завершает работу QwenClient и останавливает фоновое обновление токенов.
// Рекомендуется вызывать этот метод с использованием defer после создания клиента.
func (q *QwenClient) Close() error {
	if q.tokenRefresher != nil {
		q.tokenRefresher.StopBackgroundRefresh()
	}
	return nil
}
