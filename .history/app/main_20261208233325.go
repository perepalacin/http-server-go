package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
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

	var responseData string
	if requestPath == "/" {
		responseData = "HTTP/1.1 200 OK\r\n\r\n"
	}

	endpoint := strings.Split(requestPath, "/")

	switch endpoint[1] {
		responseData = generateHttpResponse(200, endpoint[3])
	// 	// c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: " + strconv.Itoa(len(result)) + "\r\n\r\n" + result))
	// case "echo" :
	// if req[4] == '/' && req[5] == ' ' {
	// 	c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	// } else if string(req[4:10]) == "/echo/" {
	// 	temp := req[10:]
	// 	result := ""
	// 	for _, i := range temp {
	// 		if i != 32 {
	// 			result = result + string(rune(i))
	// 		} else {
	// 			break
	// 		}
	// 	}
	// 	c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: " + strconv.Itoa(len(result)) + "\r\n\r\n" + result))
	// } else {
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

func generateHttpResponse(status int, body string) string {
	return ("HTTP/1.1 " + string(status) + " OK\r\nContent-Type: text/plain\r\nContent-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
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
