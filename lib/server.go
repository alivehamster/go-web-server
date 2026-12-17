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

		handler := s.getHandler(&request) // also parses path params
		if handler == nil {
			conn.Write(request.GenResponse(Res{Code: 404, Body: []byte("Not Found"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}))
			continue
		}

		res := handler(request)

		response := request.GenResponse(res)
		log.Println("Response:")
		log.Printf("%q", string(response))
		conn.Write(response)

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
		paramKey := ""
		if strings.HasPrefix(part, ":") {
			paramKey = part[1:]
			part = "*"
		}
		if currentRoute.children[part] == nil {
			currentRoute.children[part] = &routeNode{
				children: make(map[string]*routeNode),
				handlers: make(map[string]Handler),
				paramKey: paramKey,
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

func (s *Server) getHandler(request *Req) Handler {

	type wildcardHandlerType struct {
		handler   Handler
		pathParam map[string]string
	}

	parts := strings.Split(request.Path, "/")
	currentRoute := s.routes
	var wildcardHandler wildcardHandlerType

	for _, part := range parts {
		if wildcard := currentRoute.children["*"]; wildcard != nil {
			if handler := wildcard.handlers[request.Method]; handler != nil {
				wildcardHandler = wildcardHandlerType{handler, map[string]string{}}
				if wildcard.paramKey != "" {
					wildcardHandler.pathParam[wildcard.paramKey] = part
				}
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
		request.PathParams = wildcardHandler.pathParam
		handler = wildcardHandler.handler
	}

	return handler
}
