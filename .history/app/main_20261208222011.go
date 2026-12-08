package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConn(c net.Conn) {
	defer c.Close()
	buffer := make([]byte, 1024)
	_, err := c.Read(buffer)
	if err != nil {
		fmt.Println("Error handleing connection: ", err.Error())
		os.Exit(1)
	}
	str := string(buffer)
	requestParts := strings.Split(str, "\r\n")
	if len(requestParts) < 3 {
		fmt.Println("The request has less than three parts")
		// for now i crash the app, idk how to return 400s
		os.Exit(1)
	}
	requestLine := requestParts[0]
	requestLineParts := strings.Split(requestLine, " ")
	if len(requestLineParts) != 3 {
		fmt.Println("The request line doesn't have 3 parts.")
		// for now i crash the app, idk how to return 400s
		os.Exit(1)
	}
	if requestLineParts[1] == "/" {
		fmt.Fprintf(c, "HTTP/1.1 200 OK\r\n\r\n")
		return
	}
	fmt.Fprintf(c, "HTTP/1.1 404 Not Found\r\n\r\n")
	return
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	defer l.Close()
	//
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConn(conn)
	}
}
