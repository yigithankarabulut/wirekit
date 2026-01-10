// Package response provides API response presenter functions.
package response

import "net/http"

// Utils provides response utility functions.
type Utils struct{}

// BaseResponse is the standard API response structure.
type BaseResponse[T any] struct {
	Data    T              `json:"data,omitempty"`
	Success bool           `json:"success"`
	Message string         `json:"message,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
}

// ErrorResponse contains error details.
type ErrorResponse struct {
	Code    int    `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// PaginatedResponse is the standard paginated API response structure.
type PaginatedResponse[T any] struct {
	Data       []T            `json:"data"`
	Success    bool           `json:"success"`
	Message    string         `json:"message,omitempty"`
	Error      *ErrorResponse `json:"error,omitempty"`
	Pagination *Pagination    `json:"pagination,omitempty"`
}

// Pagination contains pagination metadata.
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// Success returns a success response with data.
func (Utils) Success(data any) *BaseResponse[any] {
	return &BaseResponse[any]{
		Data:    data,
		Success: true,
	}
}

// Success returns a success response with data.
func Success[T any](data T) *BaseResponse[T] {
	return &BaseResponse[T]{
		Data:    data,
		Success: true,
	}
}

// SuccessMessage returns a success response with a message.
func (Utils) SuccessMessage(message string) *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: true,
		Message: message,
	}
}

// Created returns a success response for created resources.
func (Utils) Created(data any) *BaseResponse[any] {
	return &BaseResponse[any]{
		Data:    data,
		Success: true,
		Message: "Created successfully",
	}
}

// NoContent returns a success response with no content.
func (Utils) NoContent() *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: true,
	}
}

// Fail returns a fail response with an error.
func (Utils) Fail(err error) *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Message: err.Error(),
		},
	}
}

// FailWithCode returns a fail response with a status code.
func (Utils) FailWithCode(code int) *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    code,
			Message: http.StatusText(code),
		},
	}
}

// FailWithMessage returns a fail response with a message.
func (Utils) FailWithMessage(message string) *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Message: message,
		},
	}
}

// FailWithCodeAndMessage returns a fail response with a code and message.
func (Utils) FailWithCodeAndMessage(code int, message string) *BaseResponse[any] {
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    code,
			Message: message,
		},
	}
}

// Paginated returns a paginated success response.
// Note: data should be a slice. Use the generic Paginated[T] function for type safety.
func (Utils) Paginated(data []any, page, perPage int, total int64) *PaginatedResponse[any] {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &PaginatedResponse[any]{
		Data:    data,
		Success: true,
		Pagination: &Pagination{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
			HasNext:    page < totalPages,
			HasPrev:    page > 1,
		},
	}
}

// Paginated returns a paginated success response.
func Paginated[T any](data []T, page, perPage int, total int64) *PaginatedResponse[T] {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &PaginatedResponse[T]{
		Data:    data,
		Success: true,
		Pagination: &Pagination{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
			HasNext:    page < totalPages,
			HasPrev:    page > 1,
		},
	}
}

// BadRequest returns a 400 Bad Request response.
func (Utils) BadRequest(message string) *BaseResponse[any] {
	if message == "" {
		message = http.StatusText(http.StatusBadRequest)
	}
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: message,
		},
	}
}

// Unauthorized returns a 401 Unauthorized response.
func (Utils) Unauthorized(message string) *BaseResponse[any] {
	if message == "" {
		message = http.StatusText(http.StatusUnauthorized)
	}
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    http.StatusUnauthorized,
			Message: message,
		},
	}
}

// Forbidden returns a 403 Forbidden response.
func (Utils) Forbidden(message string) *BaseResponse[any] {
	if message == "" {
		message = http.StatusText(http.StatusForbidden)
	}
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    http.StatusForbidden,
			Message: message,
		},
	}
}

// NotFound returns a 404 Not Found response.
func (Utils) NotFound(message string) *BaseResponse[any] {
	if message == "" {
		message = http.StatusText(http.StatusNotFound)
	}
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    http.StatusNotFound,
			Message: message,
		},
	}
}

// InternalError returns a 500 Internal Server Error response.
func (Utils) InternalError(message string) *BaseResponse[any] {
	if message == "" {
		message = http.StatusText(http.StatusInternalServerError)
	}
	return &BaseResponse[any]{
		Success: false,
		Error: &ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: message,
		},
	}
}
