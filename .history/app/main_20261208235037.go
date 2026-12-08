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
		fmt.Println("Error handleing connection: ", err.Error())
		os.Exit(1)
	}

	if requestPath == "/" {
	}

	endpoint := strings.Split(requestPath, "/")

	switch endpoint[1] {
	case "echo":
		resp := internal.Response{
			Method:        "GET",
			Status:        200,
			ContentType:   "text/plain",
			ContentLength: len(endpoint[3]),
			ResponseBody:  endpoint[3],
		}
		c.Write(resp)
		responseData = generateHttpResponse(200, endpoint[3])
	default:
		responseData = generateHttpResponse(404, "")
		// 	c.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
		// }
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
		if isPathChar {
			requestPath = requestPath + string(rune(i))
		}
	}
	if !isPathChar {
		return "", errors.New("Method not allowed")
	}
	return requestPath, nil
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
