package auth

import "time"

// refreshCookieName é o nome do cookie HttpOnly usado no web.
const refreshCookieName = "cladflow_refresh"

// refreshCookieTTLShort e Long para o cookie web.
const (
	refreshCookieTTLShort = 0                // cookie de sessão
	refreshCookieTTLLong  = 7 * 24 * 60 * 60 // 7 dias em segundos
)

// isWebPlatform verifica se a plataforma é web.
func isWebPlatform(platform string) bool {
	return platform == "web"
}

// expiresAtFromTTL devolve um time.Time a partir de segundos.
func expiresAtFromTTL(ttl int) time.Time {
	return time.Now().Add(time.Duration(ttl) * time.Second)
}
