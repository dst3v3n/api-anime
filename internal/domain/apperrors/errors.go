package apperrors

type Kind int

const (
	KindUnknown Kind = iota
	KindNotFound
	KindInvalidInput
	KindTimeout
	KindRateLimited
	KindConfig
	KindExternal
	KindCancel
	KindJWT
	KindExpiration
	KindConflict
	KindUnauthorized
	KindForbidden
)

type Error struct {
	Service string
	Op      string
	Kind    Kind
	Err     error
}

func (k Kind) String() string {
	switch k {
	case KindNotFound:
		return "not_found"
	case KindInvalidInput:
		return "invalid_input"
	case KindTimeout:
		return "timeout"
	case KindRateLimited:
		return "rate_limited"
	case KindConfig:
		return "config"
	case KindExternal:
		return "external"
	case KindCancel:
		return "cancel"
	case KindJWT:
		return "JWT"
	case KindExpiration:
		return "expiration"
	case KindConflict:
		return "conflict"
	case KindUnauthorized:
		return "unauthorized"
	case KindForbidden:
		return "forbidden"
	default:
		return "unknown"
	}
}
