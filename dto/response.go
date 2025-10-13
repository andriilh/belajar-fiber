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

func CreateResponseError(message string) Response[string] {
	return Response[string]{
		Code:    "401",
		Message: message,
		Data:    "",
	}
}

func CreateResponseErrorData(message string, data map[string]string) Response[map[string]string] {
	return Response[map[string]string]{
		Code:    "401",
		Message: message,
		Data:    data,
	}
}

func CreateResponseSuccess[T any](data T) Response[T] {
	return Response[T]{
		Code:    "201",
		Message: "Success",
		Data:    data,
	}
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
