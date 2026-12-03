package middleware

type TokenVerifier interface {
	ParseAccess(token string) (userID, email, academyID string, err error)
}
