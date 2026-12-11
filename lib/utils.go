package lib

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func GenResponse(content []byte, code int) []byte {
	var status string

	switch code {
	case 200:
		status = "200 OK"
	case 404:
		status = "404 Not Found"
	default:
		status = fmt.Sprintf("%d", code)
	}

	var response bytes.Buffer
	fmt.Fprintf(&response, "HTTP/1.1 %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", status, len(content))
	response.Write(content)

	return response.Bytes()
}

func parseReq(conn net.Conn) Req {

	reader := bufio.NewReader(conn)

	request := Req{}

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("Client closed the connection")
			} else {
				fmt.Println("Read error:", err)
			}
			return request
		}

		log.Printf("%q", message)

		if strings.TrimSpace(message) == "" {
			break
		}

		if request.method != "" && request.path != "" {
			continue
		}

		buffer := strings.Fields(message)

		if len(buffer) < 2 {
			log.Println("Invalid request")
			continue
		}

		switch buffer[0] {
		case "GET":
			request.method = buffer[0]
			request.path = buffer[1]
		case "POST":
			request.method = buffer[0]
			request.path = buffer[1]
		default:
			log.Println("Invalid request")
		}
	}
	return request
}
