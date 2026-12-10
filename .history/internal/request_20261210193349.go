package internal

import "errors"

var ASCII_SPACE_CHAR byte = 32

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
	reqPath, index, err := handleExtractRequestPath()
	result := Request{
		Method:   reqMethod,
		Path:     reqPath,
		Protocol: reqProtocol,
	}
	return result, nil
}

func handleExtractRequestMethod(req []byte) (string, int, error) {
	reqPath := ""
	for i, c := range req {
		if c == 32 {
			return reqPath, i, nil
		}
		reqPath = reqPath + string(rune(c))
	}
	return "", 0, errors.New("the request has not http method")
	// TODO, validate http verb
}

func handleExtractRequestPath(req []byte, index int) (string, int, error) {
	reqPath := ""
	for i := index; i < len(req); i++ {
		if req[i] == 32 {
			return reqPath, i, nil
		}
		reqPath = reqPath + string(rune(req[i]))
	}
	return "", 0, errors.New("the request has not path attached to it")
}

func handleExtractRequestProtocol(c byte, reqPath string) (string, string, error) {
	if c == 32 {
		return reqPath, "STOP", nil
	}
	reqPath = reqPath + string(rune(c))
	return reqPath, "PROTOCOL", nil
}
