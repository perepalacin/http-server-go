package internal

import "fmt"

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

	fmt.Println("HERE1!")
	fmt.Println(request.Headers["Content-Encoding"])
	if v, ok := request.Headers["Content-Encoding"]; ok {
		fmt.Println("HERE2!")
		contentEncodingHeader = "Content-Encoding: " + v + "\r\n"
	}

	return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%s\r\n%s", request.Protocol, resp.Status, httpStatusWord, resp.ContentType, resp.ContentLength, contentEncodingHeader, resp.ResponseBody))
}
