package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Genry72/go-qwen-cli"
	openai "github.com/sashabaranov/go-openai"
)

func main() {
	// Создаем клиент
	client, err := qwencli.NewQwenClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Используем OpenAI-совместимый формат запроса
	req := openai.ChatCompletionRequest{
		Model: qwencli.ModelQwen3CoderPlus,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    "system",
				Content: "Ты - полезный ассистент программиста",
			},
			{
				Role:    "user",
				Content: "Объясни что такое замыкания в JavaScript",
			},
		},
	}

	// Генерируем ответ используя OpenAI-совместимый метод
	ctx := context.Background()
	response, err := client.GenerateContentOpenAI(ctx, req)
	if err != nil {
		log.Fatalf("Failed to generate response: %v", err)
	}

	// Выводим ответ
	fmt.Println("Ответ от Qwen (OpenAI формат):")
	fmt.Println("---")
	fmt.Println(response.Choices[0].Message.Content)
	fmt.Println("---")

	// Выводим статистику использования токенов
	fmt.Printf("\nИспользовано токенов:\n")
	fmt.Printf("  Prompt: %d\n", response.Usage.PromptTokens)
	fmt.Printf("  Completion: %d\n", response.Usage.CompletionTokens)
	fmt.Printf("  Total: %d\n", response.Usage.TotalTokens)
}
