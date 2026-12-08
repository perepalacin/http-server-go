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
	req := make([]byte, 1024)
	_, err := c.Read(req)
	if err != nil {
		fmt.Println("Error handleing connection: ", err.Error())
		os.Exit(1)
	}

	fmt.Println(string(req[4:10]))
	if req[4] == '/' && req[5] == ' ' {
		c.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
	} else if string(req[4:10]) == "/echo/" {
		word := strings.SplitAfterSeq(string(req[10:]), " ")
		fmt.Println(word)
	} else {
		c.Write([]byte("HTTP/1.1 404 Not Found\r\n\r\n"))
	}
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
