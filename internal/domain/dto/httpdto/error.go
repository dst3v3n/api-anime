package httpdto

type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

const (
	CodeBadRequest      = "bad_request"
	CodeInvalidAnimeID  = "invalid_anime_id"
	CodeInvalidEpisode  = "invalid_episode"
	CodeUnauthorized    = "unauthorized"
	CodeTokenExpired    = "token_expired"
	CodeNotFound        = "not_found"
	CodeRateLimited     = "rate_limited"
	CodeUpstreamError   = "upstream_error"
	CodeUpstreamTimeout = "upstream_timeout"
	CodeInternal        = "internal_error"
)
