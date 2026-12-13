package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/codecrafters-io/http-server-starter-go/internal"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

var fileDirectory = ""

func handleConn(c net.Conn) {
	// defer c.Close()
	req := make([]byte, 1024)
	_, err := c.Read(req)
	if err != nil {
		fmt.Println("Error reading client request: ", err.Error())
		c.Close()
		os.Exit(1)
	}
	request, err := internal.ExtractRequest(req)
	if err != nil {
		fmt.Println("Error extracting request: ", err.Error())
		c.Close()
		os.Exit(1)
	}

	if v, ok := request.Headers["Connection"]; ok && v == "close" {
		defer c.Close()
	}

	if request.Path == "/" {
		resp := internal.Response{
			Method:        "GET",
			Status:        200,
			ContentType:   "text/plain",
			ContentLength: 0,
			ResponseBody:  "",
		}
		c.Write([]byte(resp.GenerateHttpResponse(request)))
	}

	endpoint := strings.Split(request.Path, "/")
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
		c.Write([]byte(resp.GenerateHttpResponse(request)))
	case "user-agent":
		responseBody, ok := request.Headers["User-Agent"]
		if !ok {
			resp := internal.Response{
				Method:        "GET",
				Status:        400,
				ContentType:   "text/plain",
				ContentLength: len("Bad request"),
				ResponseBody:  "Bad request",
			}
			c.Write([]byte(resp.GenerateHttpResponse(request)))
		}
		resp := internal.Response{
			Method:        "GET",
			Status:        200,
			ContentType:   "text/plain",
			ContentLength: len(responseBody),
			ResponseBody:  responseBody,
		}
		c.Write([]byte(resp.GenerateHttpResponse(request)))
	case "files":
		if fileDirectory == "" {
			resp := internal.Response{
				Method:        "GET",
				Status:        404,
				ContentType:   "text/plain",
				ContentLength: 0,
				ResponseBody:  "",
			}
			c.Write([]byte(resp.GenerateHttpResponse(request)))
			return
		}
		route := strings.Join(endpoint[2:], "/")
		targetPath := filepath.Join(fileDirectory, route)
		switch request.Method {
		case "GET":
			file, err := os.ReadFile(targetPath)
			if err != nil {
				resp := internal.Response{
					Method:        "GET",
					Status:        404,
					ContentType:   "text/plain",
					ContentLength: 0,
					ResponseBody:  "",
				}
				c.Write([]byte(resp.GenerateHttpResponse(request)))
				return
			}
			resp := internal.Response{
				Method:        "GET",
				Status:        200,
				ContentType:   "application/octet-stream",
				ContentLength: len(file),
				ResponseBody:  string(file),
			}
			c.Write([]byte(resp.GenerateHttpResponse(request)))
			return
		case "POST":
			file, err := os.Create(targetPath)
			if err != nil {
				resp := internal.Response{
					Method:        "GET",
					Status:        404,
					ContentType:   "text/plain",
					ContentLength: 0,
					ResponseBody:  "",
				}
				c.Write([]byte(resp.GenerateHttpResponse(request)))
				return
			}
			defer file.Close()
			n3, err := file.WriteString(request.Body)
			resp := internal.Response{
				Method:        "GET",
				Status:        201,
				ContentType:   "application/octet-stream",
				ContentLength: n3,
				ResponseBody:  request.Body,
			}
			c.Write([]byte(resp.GenerateHttpResponse(request)))
			return
		}
	default:
		resp := internal.Response{
			Method:        "GET",
			Status:        404,
			ContentType:   "text/plain",
			ContentLength: 0,
			ResponseBody:  "",
		}
		c.Write([]byte(resp.GenerateHttpResponse(request)))
	}
}

func main() {
	fileEndpointFlag := flag.String("directory", "", "A commandline flag that sets the starting point of the server file system")
	flag.Parse()

	fileDirectory = *fileEndpointFlag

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
