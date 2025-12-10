module openai_compat

go 1.24.6

replace github.com/Genry72/go-qwen-cli => ../..

require (
	github.com/Genry72/go-qwen-cli v0.0.0-00010101000000-000000000000
	github.com/sashabaranov/go-openai v1.41.2
)

require golang.org/x/oauth2 v0.34.0 // indirect
