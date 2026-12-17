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

func (r *Req) GenResponse(res Res) []byte {
	var status string

	switch res.Code {
	case 200:
		status = "200 OK"
	case 404:
		status = "404 Not Found"
	default:
		status = fmt.Sprintf("%d", res.Code)
	}

	connection := "keep-alive"
	if len(r.Headers["connection"]) > 0 {
		connection = r.Headers["connection"][0]
	}

	var response bytes.Buffer
	fmt.Fprintf(&response, "HTTP/1.1 %s\r\nContent-Length: %d\r\nConnection: %s\r\n", status, len(res.Body), connection)
	for key, values := range res.Headers {
		for _, value := range values {
			fmt.Fprintf(&response, "%s: %s\r\n", key, value)
		}
	}
	fmt.Fprintf(&response, "\r\n")
	response.Write(res.Body)

	return response.Bytes()
}

func parseReq(conn net.Conn) (Req, error) {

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
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					fmt.Println("Read timeout:", err)
				} else {
					fmt.Println("Read error:", err)
				}
			}
			return request, err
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
				request.originalUrl = buffer[1]
				request.QueryParams = buildQueryParams(buffer) // also removes queryparam from path
				request.Method = buffer[0]
				request.Path = buffer[1]
			case "POST":
				request.originalUrl = buffer[1]
				request.QueryParams = buildQueryParams(buffer)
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
			if request.Method == "POST" {
				if length, ok := request.Headers["content-length"]; ok && len(length) > 0 {
					contentLength := 0
					fmt.Sscanf(length[0], "%d", &contentLength)
					request.Body = ReadBody(reader, contentLength)
				}
			}
			break outer
		}
	}
	return request, nil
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

func buildQueryParams(buffer []string) map[string][]string {
	queryParams := make(map[string][]string)
	path, params, hasQuery := strings.Cut(buffer[1], "?")

	if hasQuery {
		buffer[1] = path
		for _, param := range strings.Split(params, "&") {
			kv := strings.SplitN(param, "=", 2)
			if len(kv) == 2 {
				queryParams[kv[0]] = append(queryParams[kv[0]], kv[1])
			}
		}
	}
	return queryParams
}
