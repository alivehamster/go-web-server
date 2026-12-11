package main

import (
	"log"
	"os"

	"github.com/alivehamster/go-web-server/lib"
)

func main() {

	server := lib.NewServer()

	server.Get("/", func(req lib.Req) (int, []byte) {
		content, err := os.ReadFile("./index.html")
		if err != nil {
			log.Println("Error reading file:", err)
			return 500, nil
		}
		return 200, content
	})

	server.Get("/hello", func(req lib.Req) (int, []byte) {
		return 200, []byte("Hello World!")
	})

	log.Println("Server started on :2000")
	log.Fatal(server.Start("2000"))
}
