package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/alivehamster/go-web-server/lib"
)

func main() {
	server := lib.NewServer()

	server.Get("/fetch", func(req lib.Req) lib.Res {
		content, err := os.ReadFile("./frontend/fetch.html")
		if err != nil {
			log.Println("Error reading file:", err)
			return lib.Res{Code: 500}
		}
		return lib.Res{Code: 200, Body: content, Headers: map[string][]string{"Content-Type": {"text/html"}}}
	})

	server.Get("/hello", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("Hello World!"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/params", func(req lib.Req) lib.Res {
		queryParams := req.QueryParams
		return lib.Res{Code: 200, Body: []byte(fmt.Sprintf("%v", queryParams))}
	})

	server.Post("/post", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: req.Body, Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/subdir", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("subdir"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/subdir/idk", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("Get"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Post("/subdir/idk", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("Post"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/test/*", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("/test/* wildcard"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/test/thing", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("/test/thing"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})
	// This one will currently fallback to /test/*
	server.Get("/test/*/thing", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("/test/*/thing wildcard"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("/param/:id", func(req lib.Req) lib.Res {
		return lib.Res{Code: 200, Body: []byte("param wildcard " + req.PathParams["id"]), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
	})

	server.Get("*", func(req lib.Req) lib.Res {
		relativePath := strings.TrimPrefix(req.Path, "/")
		if req.Path == "/" {
			relativePath = "index.html"
		}
		if !filepath.IsLocal(relativePath) {
			return lib.Res{Code: 404, Body: []byte("Not Found"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
		}

		content, err := os.ReadFile(filepath.Join("frontend", filepath.FromSlash(relativePath)))
		if err != nil {
			return lib.Res{Code: 404, Body: []byte("Not Found"), Headers: map[string][]string{"Content-Type": {"text/plain"}}}
		}
		return lib.Res{Code: 200, Body: content}
	})

	log.Println("Server started on :2000")
	log.Fatal(server.Start("2000"))
}
