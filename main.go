package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
)

//go:embed static
var staticFiles embed.FS

func main() {
	port := flag.String("port", "8080", "port to listen on")
	flag.Parse()

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.FS(sub)))

	addr := ":" + *port
	log.Println("Listening on", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
