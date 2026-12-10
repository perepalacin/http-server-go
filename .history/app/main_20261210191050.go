package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/codecrafters-io/http-server-starter-go/internal"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

var ASCII_SPACE_CHAR byte = 32

func handleConn(c net.Conn) {
	defer c.Close()
	req := make([]byte, 1024)
	_, err := c.Read(req)
	requestPath, err := extractRequestPath(req)
	if err != nil {
		fmt.Println("Error extracting request path: ", err.Error())
		os.Exit(1)
	}
	if requestPath == "/" {
		resp := internal.Response{
			Method:        "GET",
			Status:        200,
			ContentType:   "text/plain",
			ContentLength: 0,
			ResponseBody:  "",
		}
		c.Write([]byte(resp.GenerateHttpResponse()))
	}

	headers, err := extractHeaders(req)
	fmt.Println(headers)
	if err != nil {
		fmt.Println("Error extracting reques headers: ", err.Error())
	}

	endpoint := strings.Split(requestPath, "/")
	switch endpoint[1] {
	case "echo":
		responseBody := ""
		if 2 < len(endpoint) {
			responseBody = endpoint[2]
		}
		resp := internal.Response{
			Method:        "GET",
			Status:        200,
			ContentType:   "text/plain",
			ContentLength: len(responseBody),
			ResponseBody:  responseBody,
		}
		c.Write([]byte(resp.GenerateHttpResponse()))
	case "user-agent":

	default:
		resp := internal.Response{
			Method:        "GET",
			Status:        404,
			ContentType:   "text/plain",
			ContentLength: 0,
			ResponseBody:  "",
		}
		c.Write([]byte(resp.GenerateHttpResponse()))
	}
}

func extractRequestPath(req []byte) (string, error) {
	// TODO Here check that the HTTP verb is allowed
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

func extractHeaders(req []byte) (string, error) {
	fmt.Println(internal.ExtractRequest(req))
	// 13 10 are the tokens that split a new line
	headersPart := false
	for i, r := range req {
		if r == 10 && req[i-1] == 13 {
			if !headersPart {
				headersPart = true
			}
		}
	}
	return "", nil
}

func main() {
	fmt.Println("Logs from your program will appear here!")
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConn(conn)
	}
}
