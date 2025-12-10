# go-qwen-cli

Go клиентская библиотека для Qwen AI API с OAuth 2.0 аутентификацией.

## Возможности

- **OAuth 2.0 аутентификация** - Device Flow с PKCE для безопасной авторизации
- **Автоматическое обновление токенов** - Фоновый worker предотвращает истечение токенов
- **Потоковая и непотоковая генерация** - Поддержка как streaming, так и обычных запросов
- **OpenAI совместимость** - Совместимый слой для легкой миграции с OpenAI API
- **Мультимодальность** - Поддержка текста и изображений
- **Конфигурируемое логирование** - Встроенный интерфейс Logger для интеграции с вашей системой логирования
- **Паттерн опций** - Гибкая конфигурация через функциональные опции

## Установка

```bash
go get github.com/Genry72/go-qwen-cli
```

## Быстрый старт

```go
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
		log.Fatal(err)
	}
	defer client.Close()

	// Генерируем текст
	ctx := context.Background()
	response, err := client.GenText(ctx, "Привет, Qwen!")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)
}
```

## Аутентификация

Библиотека использует OAuth 2.0 Device Flow для авторизации. При первом запуске:

1. Библиотека выведет URL для авторизации
2. Перейдите по ссылке и введите код
3. После авторизации credentials сохранятся локально

### Расположение credentials

Credentials ищутся в следующих местах (в порядке приоритета):

1. Переменная окружения `QWEN_CREDENTIALS_PATH`
2. `./data/qwen_auth.json` (текущая директория)
3. `~/.qwen/oauth_creds.json` (домашняя директория)

## Использование

### Простая генерация текста

```go
client, _ := qwencli.NewQwenClient()
defer client.Close()

response, err := client.GenText(context.Background(), "Расскажи анекдот")
if err != nil {
	log.Fatal(err)
}
fmt.Println(response)
```

### Потоковая генерация (Streaming)

```go
messages := []qwencli.Message{
	{
		Role: "user",
		Content: []qwencli.MessageContent{
			{Type: "text", Text: "Напиши короткую историю"},
		},
	},
}

ctx := context.Background()
resultChan, errChan := client.GenerateContentStream(ctx, messages, qwencli.ModelQwen3CoderPlus)

for {
	select {
	case text, ok := <-resultChan:
		if !ok {
			fmt.Println() // Новая строка после завершения
			return
		}
		fmt.Print(text)
	case err := <-errChan:
		log.Fatal(err)
	}
}
```

### OpenAI совместимость

```go
import openai "github.com/sashabaranov/go-openai"

req := openai.ChatCompletionRequest{
	Model: qwencli.ModelQwen3CoderPlus,
	Messages: []openai.ChatCompletionMessage{
		{Role: "user", Content: "Привет!"},
	},
}

response, err := client.GenerateContentOpenAI(context.Background(), req)
if err != nil {
	log.Fatal(err)
}
fmt.Println(response.Choices[0].Message.Content)
```

### Работа с изображениями

```go
messages := []qwencli.Message{
	{
		Role: "user",
		Content: []qwencli.MessageContent{
			{Type: "text", Text: "Что на этом изображении?"},
			{
				Type: "image_url",
				ImageURL: struct {
					URL string `json:"url"`
				}{URL: "data:image/png;base64,iVBORw0KG..."},
			},
		},
	},
}

response, err := client.GenerateContent(ctx, messages, qwencli.ModelQwen3CoderPlus)
```

## Конфигурация

### Использование кастомного логгера

```go
logger := qwencli.NewDefaultLogger(true) // true = включить debug логи

client, err := qwencli.NewQwenClient(
	qwencli.WithLogger(logger),
)
```

### Кастомный путь к credentials

```go
client, err := qwencli.NewQwenClient(
	qwencli.WithCredentialsPath("/custom/path/creds.json"),
)
```

### Выбор модели по умолчанию

```go
client, err := qwencli.NewQwenClient(
	qwencli.WithDefaultModel(qwencli.ModelQwen3CoderFlash),
)
```

### Отключение фонового обновления токенов

```go
client, err := qwencli.NewQwenClient(
	qwencli.WithBackgroundRefresh(false),
)
```

### Полная кастомизация

```go
logger := qwencli.NewDefaultLogger(true)

client, err := qwencli.NewQwenClient(
	qwencli.WithLogger(logger),
	qwencli.WithCredentialsPath("/custom/path/creds.json"),
	qwencli.WithDefaultModel(qwencli.ModelQwen3CoderFlash),
	qwencli.WithTimeout(30 * time.Second),
	qwencli.WithBackgroundRefresh(true),
	qwencli.WithRefreshInterval(10 * time.Minute),
)
```

## Доступные модели

- `qwencli.ModelQwen3CoderPlus` - Модель Qwen 3 Coder Plus для сложных задач
- `qwencli.ModelQwen3CoderFlash` - Быстрая модель Qwen 3 Coder Flash для простых задач

## Примеры

Больше примеров доступно в директории [`examples/`](./examples/):

- [`examples/simple/`](./examples/simple/) - Базовое использование
- [`examples/streaming/`](./examples/streaming/) - Потоковая генерация
- [`examples/openai_compat/`](./examples/openai_compat/) - OpenAI совместимость
- [`examples/custom_config/`](./examples/custom_config/) - Кастомная конфигурация

## Обработка ошибок

Библиотека предоставляет кастомные типы ошибок:

```go
import "errors"

client, err := qwencli.NewQwenClient()
if err != nil {
	if errors.Is(err, qwencli.ErrCredentialsNotFound) {
		fmt.Println("Credentials не найдены. Запустите device flow авторизацию")
	}
	log.Fatal(err)
}
```

Доступные ошибки:
- `ErrCredentialsNotFound` - Файл с credentials не найден
- `ErrInvalidCredentials` - Невалидные credentials
- `ErrTokenExpired` - Токен истек
- `ErrAuthenticationFailed` - Ошибка аутентификации
- `ErrRefreshTokenFailed` - Ошибка обновления токена
- `ErrDeviceFlowFailed` - Ошибка device flow авторизации
- `ErrAPIRequestFailed` - Ошибка API запроса

## API Reference

Полная документация доступна на [pkg.go.dev](https://pkg.go.dev/github.com/Genry72/go-qwen-cli).

## Требования

- Go 1.21 или выше
- Активный аккаунт Qwen AI

## Лицензия

MIT License - см. [LICENSE](LICENSE) для деталей.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Changelog

См. [CHANGELOG.md](CHANGELOG.md) для истории изменений.
