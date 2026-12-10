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

func handleExtractRequestPath(c byte, reqPath string) (string, string, error) {
	if c == 32 {
		return reqPath, "PROTOCOL", nil
	}
	reqPath = reqPath + string(rune(c))
	return reqPath, "PATH", nil
}

func handleExtractRequestProtocol(c byte, reqPath string) (string, string, error) {
	if c == 32 {
		return reqPath, "STOP", nil
	}
	reqPath = reqPath + string(rune(c))
	return reqPath, "PROTOCOL", nil
}
