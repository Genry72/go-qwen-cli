package qwencli

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// OAuth константы
const (
	QWEN_OAUTH_BASE_URL        = "https://chat.qwen.ai"
	QWEN_OAUTH_DEVICE_CODE_URL = QWEN_OAUTH_BASE_URL + "/api/v1/oauth2/device/code"
	QWEN_OAUTH_TOKEN_URL       = QWEN_OAUTH_BASE_URL + "/api/v1/oauth2/token"
	QWEN_OAUTH_CLIENT_ID       = "f0304373b74a44d2b584a3fb70ca9e56"
	QWEN_OAUTH_SCOPE           = "openid profile email model.completion"
	TOKEN_REFRESH_BUFFER_MS    = 30 * 1000 // 30 секунд буфер
)

// DeviceAuthorizationResponse представляет ответ от device authorization endpoint
type DeviceAuthorizationResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// DeviceTokenResponse представляет ответ от device token endpoint
type DeviceTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	ResourceURL  string `json:"resource_url"`
}

// QwenAuthenticator структура для аутентификации с использованием OAuth
type QwenAuthenticator struct {
	client        *http.Client
	creds         *OAuthCredentials
	credsPath     string
	config        *oauth2.Config
	oauthClientId string
	resourceURL   string
	logger        Logger // Логгер для вывода сообщений
}

// generateCodeVerifier генерирует случайный code verifier для PKCE.
// Согласно RFC 7636, code verifier должен быть 43-128 символов из base62 алфавита.
func generateCodeVerifier() (string, error) {
	// Генерируем 32 байта случайных данных (при base64url кодировании получится 43-44 символа)
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Кодируем как URL-safe base64 без padding
	ver := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(bytes)
	return ver, nil
}

// generateCodeChallenge создает code challenge из verifier для PKCE.
// Использует метод S256 (SHA256 хеширование).
func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	// Кодируем как URL-safe base64 без padding
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(hash[:])
}

// validateCredentials проверяет целостность учетных данных
func (q *QwenAuthenticator) validateCredentials() error {
	if q.creds.AccessToken == "" {
		return fmt.Errorf("missing access_token")
	}
	if q.creds.RefreshToken == "" {
		return fmt.Errorf("missing refresh_token")
	}
	if q.creds.TokenType == "" {
		return fmt.Errorf("missing token_type")
	}
	if q.creds.ExpiryDate == 0 {
		return fmt.Errorf("missing expiry_date")
	}
	return nil
}

// TokenRefresher обрабатывает фоновое обновление токенов для предотвращения истечения во время API вызовов
type TokenRefresher struct {
	authenticator *QwenAuthenticator
	stopChan      chan struct{}
	refreshMutex  sync.Mutex
	running       bool
}

// NewTokenRefresher создает новый token refresher для заданного authenticator
func NewTokenRefresher(authenticator *QwenAuthenticator) *TokenRefresher {
	return &TokenRefresher{
		authenticator: authenticator,
		stopChan:      make(chan struct{}),
		running:       false,
	}
}

// StartBackgroundRefresh запускает процедуру фонового обновления токенов
func (tr *TokenRefresher) StartBackgroundRefresh() {
	tr.refreshMutex.Lock()
	if tr.running {
		tr.refreshMutex.Unlock()
		return
	}
	tr.running = true
	tr.refreshMutex.Unlock()

	// Запускаем цикл обновления в отдельной горутине
	go func() {
		// Начальная задержка перед первой проверкой - ждем 30 секунд чтобы приложение запустилось
		select {
		case <-time.After(30 * time.Second):
			// Продолжаем к циклу обновления
		case <-tr.stopChan:
			// Остановка запрошена до завершения начальной задержки
			return
		}

		// Цикл обновления с интервалом 5 минут
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				tr.checkAndRefreshToken()
			case <-tr.stopChan:
				if tr.authenticator.logger != nil {
					tr.authenticator.logger.Info("background token refresh stopped")
				}
				return
			}
		}
	}()

	if tr.authenticator.logger != nil {
		tr.authenticator.logger.Info("background token refresh started")
	}
}

// StopBackgroundRefresh останавливает процедуру фонового обновления токенов
func (tr *TokenRefresher) StopBackgroundRefresh() {
	tr.refreshMutex.Lock()
	if !tr.running {
		tr.refreshMutex.Unlock()
		return
	}
	tr.running = false
	close(tr.stopChan)
	tr.refreshMutex.Unlock()

	if tr.authenticator.logger != nil {
		tr.authenticator.logger.Info("initiating background token refresh stop")
	}
}

// checkAndRefreshToken проверяет нужно ли обновить токен и выполняет обновление если необходимо.
// Эта функция использует буфер времени для обновления токенов до их истечения.
func (tr *TokenRefresher) checkAndRefreshToken() {
	// Используем более агрессивный буфер для фонового обновления - 10 минут
	const BACKGROUND_REFRESH_BUFFER_MS = 10 * 60 * 1000

	currentTimeMs := time.Now().Unix() * 1000

	// Проверяем есть ли у нас валидные credentials
	if tr.authenticator.creds == nil {
		if tr.authenticator.logger != nil {
			tr.authenticator.logger.Warn("credentials not loaded, skipping token check")
		}
		return
	}

	// Проверяем истекает ли токен в пределах нашего буферного времени
	if tr.authenticator.creds.ExpiryDate < currentTimeMs+BACKGROUND_REFRESH_BUFFER_MS {
		if tr.authenticator.logger != nil {
			tr.authenticator.logger.Info("token expiring soon, refreshing in background",
				"expiry", tr.authenticator.creds.ExpiryDate, "current", currentTimeMs)
		}

		// Используем локальный mutex для предотвращения одновременного обновления несколькими горутинами
		tr.refreshMutex.Lock()
		defer tr.refreshMutex.Unlock()

		// Двойная проверка истечения токена после получения блокировки
		// (другая горутина могла уже обновить токен)
		currentTimeMs = time.Now().Unix() * 1000
		if tr.authenticator.creds.ExpiryDate < currentTimeMs+BACKGROUND_REFRESH_BUFFER_MS {
			if err := tr.authenticator.refreshToken(); err != nil {
				// Логируем ошибку но не паникуем, так как это выполняется в фоне
				if tr.authenticator.logger != nil {
					tr.authenticator.logger.Error("background token refresh failed", "error", err)
					tr.authenticator.logger.Info("attempting device flow authorization")
				}
				// Если обновление не удалось, пробуем device flow как fallback
				if err := tr.authenticator.performDeviceFlow(); err != nil {
					if tr.authenticator.logger != nil {
						tr.authenticator.logger.Error("device flow authorization failed", "error", err)
					}
					return
				}
			} else {
				if tr.authenticator.logger != nil {
					tr.authenticator.logger.Info("token successfully refreshed in background")
				}
			}
		} else {
			if tr.authenticator.logger != nil {
				tr.authenticator.logger.Info("token already refreshed by another process")
			}
		}
	}
}

// NewQwenAuthenticator создает новый экземпляр аутентификатора Qwen
func NewQwenAuthenticator(credsPath string, logger Logger) (*QwenAuthenticator, error) {
	auth := &QwenAuthenticator{
		credsPath: credsPath,
		logger:    logger,
	}

	// Загружаем OAuth конфигурацию (в реальном приложении - из внешнего источника)
	if err := auth.fetchOAuthConfig(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAuthenticationFailed, err)
	}

	// Загружаем учетные данные
	if err := auth.loadCredentials(credsPath); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCredentialsNotFound, err)
	}

	return auth, nil
}

// loadCredentials загружает OAuth учетные данные из файла
func (q *QwenAuthenticator) loadCredentials(credsPath string) error {
	data, err := os.ReadFile(credsPath)
	if err != nil {
		return fmt.Errorf("failed to read credentials file: %w", err)
	}

	var creds OAuthCredentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return fmt.Errorf("failed to parse credentials JSON: %w", err)
	}

	q.creds = &creds
	return nil
}

// saveCredentials сохраняет OAuth учетные данные в файл
func (q *QwenAuthenticator) saveCredentials() error {
	data, err := json.MarshalIndent(q.creds, "", " ")
	if err != nil {
		return fmt.Errorf("failed to marshal credentials: %w", err)
	}

	return os.WriteFile(q.credsPath, data, 0600)
}

// ensureAuthenticated проверяет и обновляет токены при необходимости
func (q *QwenAuthenticator) ensureAuthenticated() error {
	if q.creds == nil {
		return ErrCredentialsNotFound
	}

	// Валидируем целостность credentials
	if err := q.validateCredentials(); err != nil {
		if q.logger != nil {
			q.logger.Warn("invalid credentials", "error", err)
			q.logger.Info("performing device flow authorization")
		}
		if err := q.performDeviceFlow(); err != nil {
			return fmt.Errorf("%w: %v", ErrDeviceFlowFailed, err)
		}
		return nil
	}

	// Проверяем, нужно ли обновить токен
	// Время в файле указано в миллисекундах
	// Так как у нас есть фоновое обновление, используем меньший буфер и обновляем только при очень близком истечении
	currentTimeMs := time.Now().Unix() * 1000
	// Используем меньший буфер для блокирующего обновления - только когда очень близко к истечению
	CRITICAL_REFRESH_BUFFER_MS := int64(2 * 60 * 1000) // 2 минуты

	if q.creds.ExpiryDate < currentTimeMs+CRITICAL_REFRESH_BUFFER_MS {
		if q.logger != nil {
			q.logger.Warn("token expiring", "expiry", q.creds.ExpiryDate, "current", currentTimeMs)
		}
		if err := q.refreshToken(); err != nil {
			// Если обновление не удалось, пробуем device flow как fallback
			if q.logger != nil {
				q.logger.Info("token refresh failed, trying device flow")
			}
			if err := q.performDeviceFlow(); err != nil {
				return fmt.Errorf("%w: %v", ErrRefreshTokenFailed, err)
			}
		}
	}

	return nil
}

// fetchOAuthConfig загружает OAuth конфигурацию
func (q *QwenAuthenticator) fetchOAuthConfig() error {
	// В реальном приложении URL для загрузки конфигурации может быть внешним
	// Здесь используем фиксированные значения для Qwen
	q.oauthClientId = QWEN_OAUTH_CLIENT_ID
	q.resourceURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	return nil
}

// refreshToken обновляет OAuth токен через API, используя refresh token
func (q *QwenAuthenticator) refreshToken() error {
	if q.logger != nil {
		q.logger.Info("refreshing token via Qwen OAuth API")
	}

	if q.creds == nil || q.creds.RefreshToken == "" {
		return fmt.Errorf("missing refresh_token for refresh")
	}

	// Подготовка данных для запроса на обновление токена
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", q.creds.RefreshToken)
	data.Set("client_id", q.oauthClientId)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.PostForm(QWEN_OAUTH_TOKEN_URL, data)
	if err != nil {
		return fmt.Errorf("failed to send token refresh request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		bodyStr := string(body)

		// Обрабатываем ошибку 400 специально для невалидного refresh token
		if resp.StatusCode == 400 {
			// Проверяем содержит ли ответ специфическую ошибку о невалидном refresh token
			if strings.Contains(bodyStr, "invalid_request") && strings.Contains(bodyStr, "Invalid refresh token") {
				if q.logger != nil {
					q.logger.Error("refresh token is invalid", "response", bodyStr)
				}
				return fmt.Errorf("invalid refresh token: %s", bodyStr)
			}
			return fmt.Errorf("token refresh error: status %d, body: %s", resp.StatusCode, bodyStr)
		}
		return fmt.Errorf("token refresh error: status %d, body: %s", resp.StatusCode, bodyStr)
	}

	var tokenResp DeviceTokenResponse

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to parse token refresh response: %w", err)
	}

	// Обновляем учетные данные
	q.creds.AccessToken = tokenResp.AccessToken
	q.creds.TokenType = tokenResp.TokenType
	// Используем новый refresh token если предоставлен, иначе сохраняем существующий
	if tokenResp.RefreshToken != "" {
		q.creds.RefreshToken = tokenResp.RefreshToken
	}
	q.creds.ExpiryDate = time.Now().Unix()*1000 + tokenResp.ExpiresIn*1000
	if tokenResp.ResourceURL != "" {
		q.creds.ResourceURL = tokenResp.ResourceURL
	}

	// Сохраняем обновленные учетные данные
	if err := q.saveCredentials(); err != nil {
		return fmt.Errorf("failed to save updated credentials: %w", err)
	}

	if q.logger != nil {
		q.logger.Info("token successfully refreshed")
	}
	return nil
}

// performDeviceFlow выполняет device authorization flow (RFC 8628)
func (q *QwenAuthenticator) performDeviceFlow() error {
	if q.logger != nil {
		q.logger.Info("performing device flow authorization")
	}

	// Генерируем PKCE code verifier и challenge
	codeVerifier, err := generateCodeVerifier()
	if err != nil {
		return fmt.Errorf("failed to generate code verifier: %w", err)
	}

	codeChallenge := generateCodeChallenge(codeVerifier)

	// Запрашиваем device authorization
	deviceAuth, err := q.requestDeviceAuthorization(codeChallenge)
	if err != nil {
		return fmt.Errorf("failed to request device authorization: %w", err)
	}

	if q.logger != nil {
		q.logger.Info("please visit", "url", deviceAuth.VerificationURIComplete)
		q.logger.Info("enter code", "code", deviceAuth.UserCode)
	}

	// Опрашиваем для получения device токена
	tokenResp, err := q.pollDeviceToken(deviceAuth.DeviceCode, codeVerifier, deviceAuth.Interval)
	if err != nil {
		return fmt.Errorf("failed to obtain device token: %w", err)
	}

	// Обновляем credentials
	q.creds.AccessToken = tokenResp.AccessToken
	q.creds.RefreshToken = tokenResp.RefreshToken
	q.creds.TokenType = tokenResp.TokenType
	q.creds.ExpiryDate = time.Now().Unix()*1000 + tokenResp.ExpiresIn*1000
	if tokenResp.ResourceURL != "" {
		q.creds.ResourceURL = tokenResp.ResourceURL
	}

	// Сохраняем credentials
	if err := q.saveCredentials(); err != nil {
		return fmt.Errorf("failed to save credentials: %w", err)
	}

	if q.logger != nil {
		q.logger.Info("device flow authorization completed successfully")
	}
	return nil
}

// requestDeviceAuthorization запрашивает device authorization от Qwen
func (q *QwenAuthenticator) requestDeviceAuthorization(codeChallenge string) (*DeviceAuthorizationResponse, error) {
	data := url.Values{}
	data.Set("client_id", q.oauthClientId)
	data.Set("scope", QWEN_OAUTH_SCOPE)
	data.Set("code_challenge", codeChallenge)
	data.Set("code_challenge_method", "S256")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.PostForm(QWEN_OAUTH_DEVICE_CODE_URL, data)
	if err != nil {
		return nil, fmt.Errorf("device authorization request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("device authorization request failed: status %d, body: %s", resp.StatusCode, string(body))
	}

	var deviceAuth DeviceAuthorizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&deviceAuth); err != nil {
		return nil, fmt.Errorf("failed to parse device authorization response: %w", err)
	}

	return &deviceAuth, nil
}

// pollDeviceToken опрашивает device token endpoint до получения токена.
// Эта функция реализует polling механизм с учетом authorization_pending и slow_down ответов.
func (q *QwenAuthenticator) pollDeviceToken(deviceCode, codeVerifier string, interval int) (*DeviceTokenResponse, error) {
	if interval == 0 {
		interval = 5 // Интервал polling по умолчанию в секундах
	}

	client := &http.Client{Timeout: 30 * time.Second}

	// Вычисляем максимальное количество попыток на основе expires_in из device authorization response
	// Используем значение по умолчанию 900 секунд (15 минут) если не указано иное
	maxAttempts := 180 // 15 минут с интервалом 5 секунд
	if interval > 0 {
		maxAttempts = 900 / interval
	}

	// Отслеживаем попытки polling для предотвращения бесконечных циклов
	attempt := 0

	for attempt < maxAttempts {
		// Подготавливаем данные формы
		data := url.Values{}
		data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		data.Set("client_id", q.oauthClientId)
		data.Set("device_code", deviceCode)
		// Использование одного и того же code_verifier для всех запросов корректно согласно спецификации PKCE
		data.Set("code_verifier", codeVerifier)

		resp, err := client.PostForm(QWEN_OAUTH_TOKEN_URL, data)
		if err != nil {
			return nil, fmt.Errorf("device token request failed: %w", err)
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		// Обрабатываем различные статусы ответа
		if resp.StatusCode == http.StatusOK {
			var tokenResp DeviceTokenResponse
			if err := json.Unmarshal(body, &tokenResp); err != nil {
				return nil, fmt.Errorf("failed to parse token response: %w", err)
			}

			return &tokenResp, nil
		}

		// Проверяем ответы об ошибках
		var errorResp struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}

		if err := json.Unmarshal(body, &errorResp); err != nil {
			// Если парсинг JSON не удался, возвращаем сырой ответ
			return nil, fmt.Errorf("failed to parse JSON response: %s (status: %d)", string(body), resp.StatusCode)
		}

		// Обрабатываем специфичные случаи ошибок
		switch errorResp.Error {
		case "authorization_pending":
			// Пользователь еще не одобрил запрос авторизации, продолжаем polling
			if q.logger != nil {
				q.logger.Info("waiting for user authorization", "attempt", attempt+1, "max", maxAttempts)
			}
			time.Sleep(time.Duration(interval) * time.Second)
			attempt++
			continue
		case "slow_down":
			// Сервер просит замедлить polling, увеличиваем интервал на 5 секунд
			if q.logger != nil {
				q.logger.Info("slowing down requests as requested by server")
			}
			interval += 5
			time.Sleep(time.Duration(interval) * time.Second)
			attempt++
			continue
		case "access_denied":
			return nil, fmt.Errorf("access denied: user rejected authorization request")
		case "expired_token":
			return nil, fmt.Errorf("device code expired")
		case "invalid_grant":
			// Это может произойти если device code уже был использован
			return nil, fmt.Errorf("invalid grant: %s", errorResp.ErrorDescription)
		case "invalid_request":
			// Проверяем специфичную ошибку о code_verifier
			if strings.Contains(errorResp.ErrorDescription, "code_verifier") {
				return nil, fmt.Errorf("invalid code verifier: %s", errorResp.ErrorDescription)
			}
			return nil, fmt.Errorf("invalid request: %s", errorResp.ErrorDescription)
		default:
			return nil, fmt.Errorf("device token error: %s - %s", errorResp.Error, errorResp.ErrorDescription)
		}
	}

	return nil, fmt.Errorf("authorization timeout (max %d attempts)", maxAttempts)
}

// GetAuthenticatedClient возвращает HTTP клиент с аутентификацией
func (q *QwenAuthenticator) GetAuthenticatedClient() (*http.Client, error) {
	if err := q.ensureAuthenticated(); err != nil {
		return nil, err
	}

	if q.client == nil {
		q.client = &http.Client{Timeout: 60 * time.Second}
	}

	return q.client, nil
}

// GetAccessToken возвращает текущий access token
func (q *QwenAuthenticator) GetAccessToken() string {
	return q.creds.AccessToken
}

// GetResourceURL возвращает базовый URL для API запросов
func (q *QwenAuthenticator) GetResourceURL() string {
	if q.creds.ResourceURL != "" {
		return ensureURLFormat(q.creds.ResourceURL)
	}
	return ensureURLFormat(q.resourceURL)
}

// ensureURLFormat гарантирует, что URL имеет правильный формат
func ensureURLFormat(urlStr string) string {
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		urlStr = "https://" + urlStr
	}
	if !strings.HasSuffix(urlStr, "/v1") {
		urlStr = urlStr + "/v1"
	}
	return urlStr
}

// defaultCredentialsPaths возвращает список путей где искать credentials в порядке приоритета
func defaultCredentialsPaths() []string {
	paths := []string{}

	// 1. Переменная окружения
	if envPath := os.Getenv("QWEN_CREDENTIALS_PATH"); envPath != "" {
		paths = append(paths, envPath)
	}

	// 2. Текущая директория
	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths, filepath.Join(cwd, "data", "qwen_auth.json"))
	}

	// 3. Домашняя директория
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".qwen", "oauth_creds.json"))
	}

	return paths
}

// findCredentials находит файл credentials, проверяя пути в порядке приоритета
func findCredentials(customPath string) (string, error) {
	if customPath != "" {
		if _, err := os.Stat(customPath); err == nil {
			return customPath, nil
		}
		return "", fmt.Errorf("custom credentials path not found: %s", customPath)
	}

	for _, path := range defaultCredentialsPaths() {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", ErrCredentialsNotFound
}

// LoadOAuthCredentialsFromCurrentDir загружает OAuth учетные данные из текущей директории
func LoadOAuthCredentialsFromCurrentDir(logger Logger) (*QwenAuthenticator, error) {
	// Получаем текущую директорию
	currentDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current directory: %w", err)
	}

	// Формируем путь к файлу учетных данных в текущей директории
	credsPath := filepath.Join(currentDir, "data", "qwen_auth.json")
	return NewQwenAuthenticator(credsPath, logger)
}

// LoadOAuthCredentialsFromHome загружает OAuth учетные данные из домашней директории
func LoadOAuthCredentialsFromHome(logger Logger) (*QwenAuthenticator, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	credsPath := filepath.Join(homeDir, ".qwen", "oauth_creds.json")
	return NewQwenAuthenticator(credsPath, logger)
}
