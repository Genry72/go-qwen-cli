package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Genry72/go-qwen-cli"
)

func main() {
	// Создаем клиент
	client, err := qwencli.NewQwenClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Создаем сообщения для диалога
	messages := []qwencli.Message{
		{
			Role: "user",
			Content: []qwencli.MessageContent{
				{Type: "text", Text: "Напиши короткую историю про робота и кота"},
			},
		},
	}

	// Запускаем потоковую генерацию
	ctx := context.Background()
	resultChan, errChan := client.GenerateContentStream(ctx, messages, qwencli.ModelQwen3CoderPlus)

	fmt.Println("Получаем потоковый ответ:")
	fmt.Println("---")

	// Читаем из каналов
	for {
		select {
		case text, ok := <-resultChan:
			if !ok {
				// Канал закрыт, генерация завершена
				fmt.Println()
				fmt.Println("---")
				fmt.Println("Генерация завершена!")
				return
			}
			// Выводим фрагмент текста
			fmt.Print(text)

		case err, ok := <-errChan:
			if ok {
				log.Fatalf("Stream error: %v", err)
			}
			// Канал ошибок закрыт
			return

		case <-ctx.Done():
			log.Fatalf("Context cancelled: %v", ctx.Err())
		}
	}
}
