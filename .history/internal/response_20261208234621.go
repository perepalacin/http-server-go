package internal

import "fmt"

type Response struct {
	Method        string
	Protocol      string
	Status        int
	ContentType   string
	ContentLength int
	ResponseBody  string
}

func (r *Response) GenerateHttpResponse() string {
	var httpStatusWord string
	switch r.Status {
	case 200:
		httpStatusWord = "OK"
	case 404:
		httpStatusWord = "Not Found"
	default:
		httpStatusWord = ""
	}
	return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s", r.Protocol, r.Status, httpStatusWord, r.ContentType, r.ContentLength, r.ResponseBody))
}
