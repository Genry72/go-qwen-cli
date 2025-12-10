package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Genry72/go-qwen-cli"
)

func main() {
	// Создаем кастомный логгер с включенными debug сообщениями
	logger := qwencli.NewDefaultLogger(true)

	// Создаем клиент с кастомной конфигурацией
	client, err := qwencli.NewQwenClient(
		qwencli.WithLogger(logger),
		qwencli.WithDefaultModel(qwencli.ModelQwen3CoderFlash), // Используем быструю модель
		qwencli.WithTimeout(30*time.Second),
		qwencli.WithBackgroundRefresh(true),
		qwencli.WithRefreshInterval(10*time.Minute),
		// При необходимости можно указать кастомный путь к credentials:
		// qwencli.WithCredentialsPath("/custom/path/creds.json"),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	fmt.Println("Клиент создан с кастомной конфигурацией")
	fmt.Println("Используется модель:", qwencli.ModelQwen3CoderFlash)
	fmt.Println()

	// Генерируем текст
	ctx := context.Background()
	response, err := client.GenText(ctx, "Объясни разницу между массивом и списком в одном предложении")
	if err != nil {
		log.Fatalf("Failed to generate text: %v", err)
	}

	fmt.Println("Ответ:")
	fmt.Println(response)
}
