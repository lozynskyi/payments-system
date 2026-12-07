package httpx

// errorBody is the shape of every error response, from every service.
type errorBody struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	RequestId string            `json:"request_id,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}
