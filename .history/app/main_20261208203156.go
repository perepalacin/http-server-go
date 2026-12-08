package main

import (
	"fmt"
	"net"
	"os"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConn(c net.Conn) {
	defer c.Close()
	fmt.Fprintf(c, "HTTP/1.1 200 OK\r\n\r\n")
	// br := bufio.NewReader(c)
	// req, err := http.ReadRequest(br)
	// if err != nil {
	// 	log.Fatal("Failed to read request: ", err)
	// }

	// log.Print("Parsed http request:")
	// log.Print("\tMethod:", req.Method)
	// log.Print("\tURI:", req.URL.String())
	// log.Print("\tProto:", req.Proto)
	// log.Print("\tUser-Agent:", req.Header.Get("user-agent"))

	// resp := http.Response{
	// 	StatusCode: 200,
	// 	ProtoMajor: 1,
	// 	ProtoMinor: 1,
	// 	Body:       io.NopCloser(strings.NewReader("Hello, World!\n")),
	// 	Request:    req,
	// }

	// err = resp.Write(c)
	// if err != nil {
	// 	log.Fatal("Failed to write response: ", err)
	// }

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
