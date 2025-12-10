/*
Package qwencli предоставляет Go клиент для Qwen AI API с OAuth 2.0 аутентификацией.

Библиотека поддерживает как потоковую (streaming), так и непотоковую генерацию текста,
автоматическое обновление токенов и предоставляет совместимый с OpenAI интерфейс для
легкой интеграции с существующим кодом.

# Аутентификация

Библиотека использует OAuth 2.0 device flow с PKCE для аутентификации.
Credentials хранятся локально и автоматически обновляются при необходимости.

# Базовое использование

Простой пример создания клиента и генерации текста:

	client, err := qwencli.NewQwenClient()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()
	response, err := client.GenText(ctx, "Привет, Qwen!")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response)

# Потоковая генерация (Streaming)

Для получения ответа в реальном времени используйте GenerateContentStream:

	messages := []qwencli.Message{
		{
			Role: "user",
			Content: []qwencli.MessageContent{
				{Type: "text", Text: "Расскажи короткую историю"},
			},
		},
	}

	ctx := context.Background()
	resultChan, errChan := client.GenerateContentStream(ctx, messages, qwencli.ModelQwen3CoderPlus)

	for {
		select {
		case text, ok := <-resultChan:
			if !ok {
				return
			}
			fmt.Print(text)
		case err := <-errChan:
			log.Fatal(err)
		}
	}

# Конфигурация

Используйте паттерн опций для кастомной конфигурации:

	logger := qwencli.NewDefaultLogger(true)
	client, err := qwencli.NewQwenClient(
		qwencli.WithLogger(logger),
		qwencli.WithCredentialsPath("/custom/path/creds.json"),
		qwencli.WithDefaultModel(qwencli.ModelQwen3CoderFlash),
	)

# Совместимость с OpenAI

Библиотека предоставляет методы, совместимые с OpenAI API:

	openAIReq := openai.ChatCompletionRequest{
		Model: qwencli.ModelQwen3CoderPlus,
		Messages: []openai.ChatCompletionMessage{
			{Role: "user", Content: "Привет!"},
		},
	}

	response, err := client.GenerateContentOpenAI(ctx, openAIReq)

Больше примеров доступно в директории examples/.
*/
package qwencli
