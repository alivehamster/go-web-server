package lib

type Req struct {
	method string
	path   string
}

type reqtype struct {
	method  string
	handler func(Req) (int, []byte)
}

type Server struct {
	getHandlers map[string]reqtype
}
