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

	request := Req{
		Headers: make(map[string][]string),
	}

	status := "Type"

outer:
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
			status = "Body"
		}

		switch status {
		case "Type":
			buffer := strings.Fields(message)

			if len(buffer) < 2 {
				log.Println("Invalid request")
				continue
			}

			switch buffer[0] {
			case "GET":
				request.Method = buffer[0]
				request.Path = buffer[1]
			case "POST":
				request.Method = buffer[0]
				request.Path = buffer[1]
			default:
				log.Println("Invalid request")
			}
			status = "Headers"
		case "Headers":
			parts := strings.SplitN(message, ":", 2)
			if len(parts) != 2 {
				log.Println("Invalid header")
				continue
			}
			key := strings.ToLower(strings.TrimSpace(parts[0]))
			value := strings.TrimSpace(parts[1])
			request.Headers[key] = append(request.Headers[key], value)
		case "Body":
			if length, ok := request.Headers["content-length"]; ok && len(length) > 0 {
				contentLength := 0
				fmt.Sscanf(length[0], "%d", &contentLength)
				request.Body = ReadBody(reader, contentLength)
			}
			break outer
		}
	}
	return request
}

func ReadBody(reader io.Reader, contentLength int) []byte {
	body := make([]byte, contentLength)
	_, err := io.ReadFull(reader, body)
	if err != nil {
		log.Println("Error reading body:", err)
		return nil
	}
	return body
}
