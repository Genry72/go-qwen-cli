package qwencli

import "errors"

var (
	// ErrCredentialsNotFound возвращается когда файл с credentials не найден
	ErrCredentialsNotFound = errors.New("credentials file not found")

	// ErrInvalidCredentials возвращается когда credentials невалидны или повреждены
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrTokenExpired возвращается когда токен истек и не может быть обновлен
	ErrTokenExpired = errors.New("token expired")

	// ErrAuthenticationFailed возвращается при неудачной аутентификации
	ErrAuthenticationFailed = errors.New("authentication failed")

	// ErrRefreshTokenFailed возвращается когда не удается обновить токен
	ErrRefreshTokenFailed = errors.New("failed to refresh token")

	// ErrDeviceFlowFailed возвращается при неудачной авторизации через device flow
	ErrDeviceFlowFailed = errors.New("device flow authorization failed")

	// ErrAPIRequestFailed возвращается при неудачном API запросе
	ErrAPIRequestFailed = errors.New("API request failed")
)
