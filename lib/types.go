package lib

type Req struct {
	Method      string
	originalUrl string
	Path        string
	QueryParams map[string][]string
	Headers     map[string][]string
	Body        []byte
}

type Server struct {
	getHandlers map[string]map[string]func(Req) (int, []byte)
}
