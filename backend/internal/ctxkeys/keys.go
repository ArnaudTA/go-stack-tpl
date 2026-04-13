package ctxkeys

type contextKey string

const (
	UserID          contextKey = "user_id"
	Email           contextKey = "email"
	Acr             contextKey = "acr"
	ForwardedFor    contextKey = "forwarded_for"
)

type headerKey string

const (
	HeaderXForwardedFor    headerKey = "X-Forwarded-For"
	HeaderXApiKey          headerKey = "X-Api-Key"
	HeaderAuthorization    headerKey = "Authorization"
)
