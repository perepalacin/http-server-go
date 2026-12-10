package internal

import (
	"fmt"
)

var ASCII_SPACE_CHAR byte = 32

type Request struct {
	Method   string
	Path     string
	Protocol string
	Headers  map[string]string
	Body     string
}

func ExtractRequest(req []byte) (Request, error) {
	reqMethod := ""
	reqPath := ""
	state := "METHOD"
	var err error
	for _, c := range req {
		switch state {
		case "METHOD":
			reqMethod, state, err = extractRequestMethod(c, reqMethod)
			if err != nil {
				fmt.Println("Error extracting the HTTP Method: ", err)
			}
		case "ENDPOINT":
			reqPath, state, err = extractRequestPath(c, reqMethod)
			if err != nil {
				fmt.Println("Error extracting the Request path: ", err)
			}
		case "PROTOCOL":
			reqPath, state, err = extractRequestProtocol(c, reqMethod)
			if err != nil {
				fmt.Println("Error extracting the Request path: ", err)
			}
		}
	}
	result := Request{
		Method: reqMethod,
		Path:   reqPath,
	}
	return result, nil
}

// func ExtractRequestPath(req []byte) (string, error) {
// 	isPathChar := false
// 	requestPath := ""
// 	for _, i := range req {
// 		if i == ASCII_SPACE_CHAR {
// 			if !isPathChar {
// 				isPathChar = true
// 			} else {
// 				break
// 			}
// 		}
// 		if isPathChar && i != ASCII_SPACE_CHAR {
// 			requestPath = requestPath + string(rune(i))
// 		}
// 	}
// 	if !isPathChar {
// 		return "", errors.New("Method not allowed")
// 	}
// 	return requestPath, nil
// }

func extractRequestMethod(c byte, reqPath string) (string, string, error) {
	if c == 32 {
		return reqPath, "ENDPOINT", nil
	}
	reqPath = reqPath + string(rune(c))
	return reqPath, "METHOD", nil
}

func extractRequestPath(c byte, reqPath string) (string, string, error) {
	if c == 32 {
		return reqPath, "PROTOCOL", nil
	}
	reqPath = reqPath + string(rune(c))
	return reqPath, "ENDPONT", nil
}
