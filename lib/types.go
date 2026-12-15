package lib

type Req struct {
	Method      string
	originalUrl string
	Path        string
	QueryParams map[string][]string
	Headers     map[string][]string
	Body        []byte
}

type Handler func(Req) (int, []byte)

type routeNode struct {
	children map[string]*routeNode
	handlers map[string]Handler
}

type Server struct {
	routes *routeNode
}
