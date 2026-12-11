package lib

import (
	"log"
	"net"
)

func NewServer() *Server {
	return &Server{
		getHandlers: make(map[string]reqtype),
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

	s.sendRes(conn, request)

	log.Println("Connection Ended")
}

func (s *Server) Get(path string, handler func(Req) (int, []byte)) {
	s.getHandlers[path] = reqtype{
		method:  "GET",
		handler: handler,
	}
}

func (s *Server) sendRes(conn net.Conn, request Req) {

	route, ok := s.getHandlers[request.path]
	if !ok || route.handler == nil {
		conn.Write(GenResponse([]byte("Not Found"), 404))
		return
	}

	code, content := route.handler(request)

	response := GenResponse(content, code)
	log.Printf(string(response))
	conn.Write(response)
}
