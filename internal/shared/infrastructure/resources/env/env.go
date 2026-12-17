// Package env lê a configuração do ambiente uma única vez, na carga do pacote.
// Go não lê arquivo .env sozinho: use `make run` (que exporta o .env) ou exporte as variáveis no shell.
package env

import "os"

var (
	// Server
	PORT         = getEnv("PORT", "8080")
	ENVIRONMENT  = getEnv("ENVIRONMENT", "dev")
	LOG_LEVEL    = getEnv("LOG_LEVEL", "info")
	CORS_ORIGINS = getEnv("CORS_ORIGINS", "*")

	// Token que o app manda em Authorization: Bearer <token>.
	// Vazio desliga a checagem, o que só é aceito com ENVIRONMENT=dev.
	APP_API_TOKEN = getEnv("APP_API_TOKEN", "")

	// Pluggy. Client ID, secret, Item IDs e finais dos cartões vêm do app, em cabeçalhos.
	PLUGGY_BASE_URL = getEnv("PLUGGY_BASE_URL", "https://api.pluggy.ai")

	// Limite de requisições por minuto: por IP (todas as rotas) e por conta da Pluggy (rotas /api).
	// 0 desliga. Atrás de um proxy/balanceador, PROXY_HEADER diz de onde vem o IP real
	// (ex.: X-Forwarded-For); sem ele, todo mundo parece vir do IP do proxy.
	RATE_LIMIT_IP         = getEnv("RATE_LIMIT_IP", "180")
	RATE_LIMIT_CREDENTIAL = getEnv("RATE_LIMIT_CREDENTIAL", "120")
	PROXY_HEADER          = getEnv("PROXY_HEADER", "")
)

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
