package main

import (
	"flag"
	"log"
	"net/http"
	"tmux-web/internal/server"
	"tmux-web/internal/tmux"
)

func main() {
	port := flag.String("port", "7890", "Port to listen on")
	flag.Parse()

	tmuxClient := tmux.NewClient()
	hub := server.NewHub()
	go hub.Run()

	httpServer := server.NewHTTPServer(tmuxClient, hub)

	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)
	mux.Handle("/", staticHandler())

	log.Printf("tmux-web listening on http://localhost:%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, mux))
}
