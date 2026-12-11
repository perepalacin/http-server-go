package internal

import (
	"bytes"
	"compress/gzip"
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
	if contentEncodingHeader == "" {
		return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%s\r\n%s", request.Protocol, resp.Status, httpStatusWord, resp.ContentType, resp.ContentLength, contentEncodingHeader, resp.ResponseBody))
	}

	encodedBody, err := gzipString(resp.ResponseBody)
	if err != nil {
		fmt.Println("something went wrong", err.Error())
	}

	return (fmt.Sprintf("%s %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n%s\r\n%s", request.Protocol, resp.Status, httpStatusWord, resp.ContentType, len(encodedBody), contentEncodingHeader, encodedBody))
}

func generateEncodingHeader(headers map[string]string) string {
	v, ok := headers[AcceptEncodingHeader]
	if !ok {
		return ""
	}

	parsedHeaders := strings.Split(v, ",")
	for _, format := range parsedHeaders {
		if slices.Contains(SupportedEncodingFormats, format) {
			return (ContentEncodingHeader + ": " + format + "\r\n")
		}

	}
	return ""
}

func gzipString(src string) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)

	_, err := zw.Write([]byte(src))
	if err != nil {
		return nil, err
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
