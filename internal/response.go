package internal

import (
	"fmt"
	"slices"
)

type Response struct {
	Method        string
	Status        int
	ContentType   string
	ContentLength int
	ResponseBody  string
}

func (resp *Response) GenerateHttpResponse(request Request) string {
	var httpStatusWord string
	switch resp.Status {
	case 200:
		httpStatusWord = "OK"
	case 201:
		httpStatusWord = "Created"
	case 404:
		httpStatusWord = "Not Found"
	default:
		httpStatusWord = ""
	}

	contentEncodingHeader := ""

	if v, ok := request.Headers[AcceptEncodingHeader]; ok && slices.Contains(SupportedEncodingFormats, v) {
		contentEncodingHeader = ContentEncodingHeader + ": " + v + "\r\n"
	}

	return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%s\r\n%s", request.Protocol, resp.Status, httpStatusWord, resp.ContentType, resp.ContentLength, contentEncodingHeader, resp.ResponseBody))
}
