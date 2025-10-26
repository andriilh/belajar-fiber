package dto

type Response[T any] struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type ResponseOption[T any] struct {
	Code    string
	Message string
	Data    T
}

func ResponseWithoutData(message string, code string) Response[string] {
	return Response[string]{
		Code:    code,
		Message: message,
		Data:    "",
	}
}

func ResponseWithData[T any](message string, code string, data T) Response[T] {
	return Response[T]{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

type FilterData struct {
	Search   string
	Sort     string // e.g., "title", "-title" (- for descending)
	Page     int
	PageSize int
}

type PaginatedData[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}
