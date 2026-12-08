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

func (r *ResponseBuilder) withMethod(method string) *ResponseBuilder {

}

func (r *ResponseBuilder) withProtocol(protocol string) *ResponseBuilder {

}

func (r *ResponseBuilder) withStatus(status int) *ResponseBuilder {

}

func (r *ResponseBuilder) withContentType(contentType string) *ResponseBuilder {

}

func (r *ResponseBuilder) withContentLength(contentLength int) *ResponseBuilder {

}

func (r *ResponseBuilder) built() Response {
	return r.response
}
