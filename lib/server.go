package lib

import (
	"log"
	"net"
	"strings"
	"time"
)

func NewServer() *Server {
	return &Server{
		routes: &routeNode{
			children: make(map[string]*routeNode),
			handlers: make(map[string]Handler),
		},
	}
}

func (s *Server) Start(port string) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		go s.handleConnection(conn)

	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	defer log.Println("Connection ended")
	var i int

	for {
		if err := conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			log.Println("Error setting deadline:", err)
			return
		}

		request, err := parseReq(conn)
		if err != nil {
			return
		}

		log.Println("Request:")
		log.Println(request)

		s.sendRes(conn, request)

		log.Println("Request ", i)
		i++

		if len(request.Headers["connection"]) > 0 && request.Headers["connection"][0] == "close" {
			return
		}
	}
}

func (s *Server) buildPath(path, method string, handler Handler) {
	parts := strings.Split(path, "/")

	var currentRoute = s.routes
	for _, part := range parts {
		if currentRoute.children[part] == nil {
			currentRoute.children[part] = &routeNode{
				children: make(map[string]*routeNode),
				handlers: make(map[string]Handler),
			}
		}
		currentRoute = currentRoute.children[part]
	}
	currentRoute.handlers[method] = handler
}

func (s *Server) Get(path string, handler Handler) {
	s.buildPath(path, "GET", handler)
}

func (s *Server) Post(path string, handler Handler) {
	s.buildPath(path, "POST", handler)
}

func (s *Server) sendRes(conn net.Conn, request Req) {
	parts := strings.Split(request.Path, "/")
	currentRoute := s.routes
	var wildcardHandler Handler

	for _, part := range parts {
		if wildcard := currentRoute.children["*"]; wildcard != nil {
			if handler := wildcard.handlers[request.Method]; handler != nil {
				wildcardHandler = handler
			}
		}

		currentRoute = currentRoute.children[part]
		if currentRoute == nil {
			break
		}
	}

	var handler Handler
	if currentRoute != nil {
		handler = currentRoute.handlers[request.Method]
	}
	if handler == nil {
		handler = wildcardHandler
	}
	if handler == nil {
		conn.Write(request.GenResponse([]byte("Not Found"), 404))
		return
	}

	code, content := handler(request)

	response := request.GenResponse(content, code)
	log.Println("Response:")
	log.Printf("%q", string(response))
	conn.Write(response)
}
