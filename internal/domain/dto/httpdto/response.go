package httpdto

type Response[T any] struct {
	Success bool       `json:"success"`
	Status  int        `json:"status"`
	Data    *T         `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
	Meta    *Meta      `json:"meta,omitempty"`
}

type Meta struct {
	Page      uint   `json:"page,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func NewOK[T any](data T, meta *Meta, status int) Response[T] {
	return Response[T]{Success: true, Status: status, Data: &data, Meta: meta}
}

func NewError[T any](status int, code, msg string, details ...FieldError) Response[T] {
	return Response[T]{
		Success: false,
		Status:  status,
		Error:   &ErrorBody{Code: code, Message: msg, Details: details},
	}
}
