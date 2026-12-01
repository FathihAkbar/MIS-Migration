package response

type Response struct {
	StatusCode int         `json:"status_code"`
	Data       interface{} `json:"data"`
}

type ErrorResponse struct {
	StatusCode int         `json:"status_code"`
	Message    interface{} `json:"message"`
}

func Success(data interface{}) Response {
	return Response{
		StatusCode: 200,
		Data:       data,
	}
}

func Error(code int, message interface{}) ErrorResponse {
	return ErrorResponse{
		StatusCode: code,
		Message:    message,
	}
}