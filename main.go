package main

import (
	"fmt"
	"log"
	"os"

	"github.com/alivehamster/go-web-server/lib"
)

func main() {
	server := lib.NewServer()

	server.Get("/", func(req lib.Req) (int, []byte) {
		content, err := os.ReadFile("./frontend/index.html")
		if err != nil {
			log.Println("Error reading file:", err)
			return 500, nil
		}
		return 200, content
	})

	server.Get("/fetch", func(req lib.Req) (int, []byte) {
		content, err := os.ReadFile("./frontend/fetch.html")
		if err != nil {
			log.Println("Error reading file:", err)
			return 500, nil
		}
		return 200, content
	})

	server.Get("/hello", func(req lib.Req) (int, []byte) {
		return 200, []byte("Hello World!")
	})

	server.Get("/params", func(req lib.Req) (int, []byte) {
		queryParams := req.QueryParams
		return 200, []byte(fmt.Sprintf("%v", queryParams))
	})

	server.Post("/post", func(req lib.Req) (int, []byte) {
		return 200, req.Body
	})

	server.Get("/subdir", func(req lib.Req) (int, []byte) {
		return 200, []byte("subdir")
	})

	server.Get("/subdir/idk", func(req lib.Req) (int, []byte) {
		return 200, []byte("Get")
	})

	server.Post("/subdir/idk", func(req lib.Req) (int, []byte) {
		return 200, []byte("Post")
	})

	server.Get("/test/*", func(req lib.Req) (int, []byte) {
		return 200, []byte("/test/* wildcard")
	})

	// This one will currently fail
	server.Get("/test/*/thing", func(req lib.Req) (int, []byte) {
		return 200, []byte("/test/*/thing wildcard")
	})

	server.Get("*", func(req lib.Req) (int, []byte) {
		return 200, []byte("* wildcard")
	})

	log.Println("Server started on :2000")
	log.Fatal(server.Start("2000"))
}
