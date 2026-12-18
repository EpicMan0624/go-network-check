package main

import (
"log"
"net/http"
"flag"
)

func main(){
	port := flag.String("port", "8080", "port to listen on, default is 8080") 
	flag.Parse()
	http.Handle("/", http.FileServer(http.Dir("./static")))
	addr := ":" + *port
	log.Println("Listening on", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
