package lib

import (
	"log"
	"net"
	"time"
)

func NewServer() *Server {
	return &Server{
		getHandlers: make(map[string]map[string]func(Req) (int, []byte)),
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

func (s *Server) Get(path string, handler func(Req) (int, []byte)) {
	if s.getHandlers[path] == nil {
		s.getHandlers[path] = make(map[string]func(Req) (int, []byte))
	}
	s.getHandlers[path]["GET"] = handler
}

func (s *Server) Post(path string, handler func(Req) (int, []byte)) {
	if s.getHandlers[path] == nil {
		s.getHandlers[path] = make(map[string]func(Req) (int, []byte))
	}
	s.getHandlers[path]["POST"] = handler
}

func (s *Server) sendRes(conn net.Conn, request Req) {
	handler, ok := s.getHandlers[request.Path][request.Method]
	if !ok || handler == nil {
		conn.Write(request.GenResponse([]byte("Not Found"), 404))
		return
	}

	code, content := handler(request)

	response := request.GenResponse(content, code)
	log.Println("Response:")
	log.Printf("%q", string(response))
	conn.Write(response)
}
