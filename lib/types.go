package lib

type Req struct {
	Method      string
	Path        string
	Headers     map[string][]string
	Body        []byte
	originalUrl string
	QueryParams map[string][]string
	PathParams  map[string]string
}

type Res struct {
	Code    int
	Headers map[string][]string
	Body    []byte
}

type Handler func(Req) Res

type routeNode struct {
	children map[string]*routeNode
	handlers map[string]Handler
	paramKey string
}

type Server struct {
	routes *routeNode
}
