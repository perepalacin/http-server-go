package internal

import (
	"fmt"
	"slices"
	"strings"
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

	contentEncodingHeader := generateEncodingHeader(request.Headers)

	return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%s\r\n%s", request.Protocol, resp.Status, httpStatusWord, resp.ContentType, resp.ContentLength, contentEncodingHeader, resp.ResponseBody))
}

func generateEncodingHeader(headers map[string]string) string {
	v, ok := headers[AcceptEncodingHeader]
	if !ok {
		return ""
	}

	parsedHeaders := strings.Split(v, ",")
	for i := 0; i < len(parsedHeaders); i++ {
		if slices.Contains(SupportedEncodingFormats, parsedHeaders[i]) {
			return (ContentEncodingHeader + ": " + v + "\r\n")
		}

	}
	return ""
}
