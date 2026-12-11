package lib

import (
	"log"
	"net"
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

	request := parseReq(conn)

	log.Println(request)

	s.sendRes(conn, request)

	log.Println("Connection Ended")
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
		conn.Write(GenResponse([]byte("Not Found"), 404))
		return
	}

	code, content := handler(request)

	response := GenResponse(content, code)
	log.Printf(string(response))
	conn.Write(response)
}
