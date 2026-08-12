package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := "7890"
	if p := os.Getenv("TMUX_WEB_PORT"); p != "" {
		port = p
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "tmux-web placeholder")
	})

	log.Printf("tmux-web listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
