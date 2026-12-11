package lib

type Req struct {
	Method  string
	Path    string
	Headers map[string][]string
	Body    []byte
}

type Server struct {
	getHandlers map[string]map[string]func(Req) (int, []byte)
}
