package internal

import (
	"errors"
	"fmt"
)

var ASCII_SPACE_CHAR byte = 32

type Request struct {
	Method   string
	Endpoint string
	Protocol string
	Headers  map[string]string
	Body     string
}

func ExtractRequest(req []byte) (Request, error) {
	tempString := ""
	state := "METHOD"
	var err error
	for _, c := range req {
		switch state {
		case "METHOD":
			tempString, state, err = extractRequestMethod(c, tempString)
			if err != nil {
				fmt.Println("Error extracting the HTTP Method: ", err)
			}
		}
	}
	result := Request{
		Method: tempString,
	}
	return result, nil
}

func ExtractRequestPath(req []byte) (string, error) {
	isPathChar := false
	requestPath := ""
	for _, i := range req {
		if i == ASCII_SPACE_CHAR {
			if !isPathChar {
				isPathChar = true
			} else {
				break
			}
		}
		if isPathChar && i != ASCII_SPACE_CHAR {
			requestPath = requestPath + string(rune(i))
		}
	}
	if !isPathChar {
		return "", errors.New("Method not allowed")
	}
	return requestPath, nil
}

func extractRequestMethod(c byte, tempString string) (string, string, error) {
	if c == 32 {
		return tempString, "ENDPOINT", nil
	}
	tempString = tempString + string(rune(c))
	return tempString, "METHOD", nil
}
