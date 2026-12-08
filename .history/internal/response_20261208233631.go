package internal

type Response struct {
	Method        string
	Protocol      string
	Status        int
	ContentType   string
	ContentLength int
	ResponseBody  string
}

type ResponseBuilder struct {
	response Response
}

func NewResponseBuilder() *ResponseBuilder {
	return &ResponseBuilder{}
}
