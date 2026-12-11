package internal

import (
	"errors"
	"fmt"
)

var ASCII_SPACE_CHAR byte = 32
var ASCII_COLUMN_CHAR byte = 58
var ASCII_RETURN_CHAR byte = 13
var ASCII_LINE_FEED_CHAR byte = 10

type Request struct {
	Method   string
	Path     string
	Protocol string
	Headers  map[string]string
	Body     string
}

func ExtractRequest(req []byte) (Request, error) {
	index := 0
	var err error

	reqMethod, index, err := handleExtractRequestMethod(req)
	if err != nil {
		fmt.Println(err.Error())
	}
	reqPath, index, err := handleExtractRequestPath(req, index)
	if err != nil {
		fmt.Println(err.Error())
	}
	reqProtocol, index, err := handleExtractRequestProtocol(req, index)
	if err != nil {
		fmt.Println(err.Error())
	}
	reqHeaders, index, err := handleExtractRequestHeaders(req, index)
	if err != nil {
		fmt.Println(err.Error())
	}
	reqBody, index, err := handleExtractRequestBody(req, index)
	if err != nil {
		fmt.Println(err.Error())
	}

	fmt.Println("BODY: ", reqBody)

	result := Request{
		Method:   reqMethod,
		Path:     reqPath,
		Protocol: reqProtocol,
		Headers:  reqHeaders,
		Body:     reqBody,
	}
	return result, nil
}

func handleExtractRequestMethod(req []byte) (string, int, error) {
	reqMethod := ""
	for i := 0; i < len(req); i++ {
		if req[i] == ASCII_SPACE_CHAR {
			return reqMethod, i + 1, nil
		}
		reqMethod = reqMethod + string(rune(req[i]))
	}
	return "", 0, errors.New("the request has not http method")
	// TODO, validate http verb
}

func handleExtractRequestPath(req []byte, index int) (string, int, error) {
	reqPath := ""
	for i := index; i < len(req); i++ {
		if req[i] == ASCII_SPACE_CHAR {
			return reqPath, i + 1, nil
		}
		reqPath = reqPath + string(rune(req[i]))
	}
	return "", 0, errors.New("the request has not path")
}

func handleExtractRequestProtocol(req []byte, index int) (string, int, error) {
	reqProtocol := ""
	for i := index; i < len(req); i++ {
		if req[i] == ASCII_RETURN_CHAR && i < len(req)-1 && req[i+1] == ASCII_LINE_FEED_CHAR {
			return reqProtocol, i + 2, nil
		}
		reqProtocol = reqProtocol + string(rune(req[i]))
	}
	return "", 0, errors.New("the request has no protocol")
}

func handleExtractRequestHeaders(req []byte, index int) (map[string]string, int, error) {
	headers := map[string]string{}
	key := ""
	value := ""
	lookingForKeys := true

	for i := index; i < len(req); i++ {
		if req[i] == ASCII_RETURN_CHAR {
			if i < len(req)-1 && req[i+1] == ASCII_LINE_FEED_CHAR {
				if key != "" && value != "" {
					headers[key] = value
					key = ""
					value = ""
					lookingForKeys = true
				} else if key != "" && value == "" {
					return nil, 0, errors.New("the request headers are malformed")
				} else {
					return headers, i + 2, nil
				}
				i++
				continue
			}
			continue
		}
		if lookingForKeys && req[i] == ASCII_COLUMN_CHAR {
			lookingForKeys = false
			continue
		}
		if req[i] == ASCII_SPACE_CHAR {
			continue
		} else if lookingForKeys {
			key = key + string(rune(req[i]))
		} else {
			value = value + string(rune(req[i]))
		}
	}
	return nil, 0, errors.New("error while parsing the request headers")
}

func handleExtractRequestBody(req []byte, index int) (string, int, error) {
	reqBody := ""
	fmt.Println(req[index:])
	// foundEndOfRequestBody := false
	foundStartOfRequest := false
	for i := index; i < len(req); i++ {
		if req[i] == ASCII_SPACE_CHAR && !foundStartOfRequest {
			continue
		} else if req[i] != ASCII_SPACE_CHAR && !foundStartOfRequest {
			foundStartOfRequest = true
		}
		if req[i] == ASCII_SPACE_CHAR {
			return reqBody, i + 1, nil
		}
		reqBody = reqBody + string(rune(req[i]))
	}
	return "", 0, errors.New("the request has not http method")
}
