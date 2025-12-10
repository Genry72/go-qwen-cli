package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Genry72/go-qwen-cli"
)

func main() {
	// Создаем клиент с конфигурацией по умолчанию
	client, err := qwencli.NewQwenClient()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Генерируем простой текстовый ответ
	ctx := context.Background()
	response, err := client.GenText(ctx, "Привет! Расскажи короткий интересный факт о программировании.")
	if err != nil {
		log.Fatalf("Failed to generate text: %v", err)
	}

	fmt.Println("Ответ от Qwen:")
	fmt.Println(response)
}
