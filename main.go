package main

import (
	"log"
	"net/http"
	"os"
	"tmux-web/internal/server"
	"tmux-web/internal/tmux"
)

func main() {
	port := "7890"
	if p := os.Getenv("TMUX_WEB_PORT"); p != "" {
		port = p
	}

	tmuxClient := tmux.NewClient()
	hub := server.NewHub()
	go hub.Run()

	httpServer := server.NewHTTPServer(tmuxClient, hub)

	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)
	mux.Handle("/", staticHandler())

	log.Printf("tmux-web listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
