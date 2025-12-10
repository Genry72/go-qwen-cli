package qwencli

import (
	"encoding/base64"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// MessageContent представляет содержимое сообщения в формате, совместимом с OpenAI API.
// Используется для передачи текста или изображений в сообщениях.
// Может содержать либо текст (type="text"), либо URL изображения (type="image_url").
type MessageContent struct {
	Type     string `json:"type"`           // Тип содержимого: "text" или "image_url"
	Text     string `json:"text,omitempty"` // Текстовое содержимое (используется при Type="text")
	ImageURL struct {
		URL string `json:"url"` // URL изображения в формате data:image/... (используется при Type="image_url")
	} `json:"image_url,omitempty"`
}

// Message представляет сообщение в истории чата в формате, совместимом с OpenAI API.
// Используется для передачи сообщений пользователя и ассистента в API запросах.
// Структура содержит роль (user, assistant, system) и массив содержимого.
type Message struct {
	Role    string           `json:"role"`    // Роль отправителя: "user", "assistant" или "system"
	Content []MessageContent `json:"content"` // Массив содержимого сообщения, может содержать текст и/или изображения
}

// OauthConfig структура для OAuth конфигурации.
// Используется для хранения параметров OAuth авторизации.
type OauthConfig struct {
	OauthClientId     string `json:"oauthClientId"`     // Идентификатор OAuth клиента
	OauthClientSecret string `json:"oauthClientSecret"` // Секрет OAuth клиента
}

// ConvertMessagesToContents преобразует массив Message в формате OpenAI API в массив Content в формате Qwen API.
// Эта функция используется для конвертации сообщений перед отправкой запроса в Qwen API.
// Функция обрабатывает как текстовые, так и изображения, преобразуя их в соответствующий формат Qwen.
func ConvertMessagesToContents(messages []Message) []Content {
	var contents []Content

	for _, msg := range messages {
		var parts []Part

		for _, content := range msg.Content {
			if content.Type == "text" {
				parts = append(parts, Part{Text: content.Text})
			} else if content.Type == "image_url" {
				// Извлекаем base64 данные из URL изображения
				if content.ImageURL.URL != "" && strings.HasPrefix(content.ImageURL.URL, "data:image") {
					base64Data := strings.Split(content.ImageURL.URL, ",")[1]
					imgBytes, err := base64.StdEncoding.DecodeString(base64Data)
					if err == nil {
						inlinePart := Part{
							InlineData: &InlineData{
								MimeType: "image/png", // Указываем правильный MIME тип
								Data:     base64.StdEncoding.EncodeToString(imgBytes),
							},
						}
						parts = append(parts, inlinePart)
					}
				}
			}
		}

		contents = append(contents, Content{
			Role:  msg.Role,
			Parts: parts,
		})
	}

	return contents
}

// ConvertOpenAIMessagesToMessages преобразует массив openai.ChatCompletionMessage (внешняя библиотека OpenAI)
// в массив Message (внутренний формат). Эта функция используется для конвертации сообщений,
// полученных из OpenAI API, во внутренний формат, совместимый с остальной частью приложения.
// Поддерживает как простые текстовые сообщения, так и мультимедийные сообщения (с изображениями).
func ConvertOpenAIMessagesToMessages(openaiMessages []openai.ChatCompletionMessage) []Message {
	var messages []Message

	for _, openaiMsg := range openaiMessages {
		var msgContents []MessageContent

		// Обработка сообщений в зависимости от типа
		if openaiMsg.MultiContent != nil {
			// Обработка мультимедийного контента
			for _, content := range openaiMsg.MultiContent {
				if content.Type == openai.ChatMessagePartTypeText {
					msgContents = append(msgContents, MessageContent{
						Type: "text",
						Text: content.Text,
					})
				} else if content.Type == openai.ChatMessagePartTypeImageURL {
					msgContents = append(msgContents, MessageContent{
						Type: "image_url",
						ImageURL: struct {
							URL string `json:"url"`
						}{URL: content.ImageURL.URL},
					})
				}
			}
		} else {
			// Обработка простого текстового контента
			if openaiMsg.Content != "" {
				msgContents = append(msgContents, MessageContent{
					Type: "text",
					Text: openaiMsg.Content,
				})
			}
		}

		messages = append(messages, Message{
			Role:    openaiMsg.Role,
			Content: msgContents,
		})
	}

	return messages
}

// ConvertQwenResponseToOpenAI преобразует ответ от Qwen API в формат OpenAI API.
// Используется для обеспечения совместимости с OpenAI SDK и существующим кодом.
func ConvertQwenResponseToOpenAI(qwenResp *QwenChatCompletionResponse) *openai.ChatCompletionResponse {
	var choices []openai.ChatCompletionChoice

	for _, qwenChoice := range qwenResp.Choices {
		choice := openai.ChatCompletionChoice{
			Index: qwenChoice.Index,
			Message: openai.ChatCompletionMessage{
				Role:    qwenChoice.Message.Role,
				Content: qwenChoice.Message.Content,
			},
			FinishReason: openai.FinishReason(qwenChoice.FinishReason),
		}
		choices = append(choices, choice)
	}

	openaiResp := &openai.ChatCompletionResponse{
		ID:      qwenResp.Id,
		Object:  qwenResp.Object,
		Created: qwenResp.Created,
		Model:   qwenResp.Model,
		Choices: choices,
		Usage: openai.Usage{
			PromptTokens:     qwenResp.Usage.PromptTokens,
			CompletionTokens: qwenResp.Usage.CompletionTokens,
			TotalTokens:      qwenResp.Usage.TotalTokens,
		},
		SystemFingerprint: qwenResp.SystemFingerprint,
	}

	return openaiResp
}
