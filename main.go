package main

import (
	"flag"
	"log"
	"net/http"
	"time"
	"tmux-web/internal/gateway"
	"tmux-web/internal/server"
	"tmux-web/internal/tmux"
	"tmux-web/internal/types"
)

func main() {
	port := flag.String("port", "7890", "Port to listen on")
	gatewayURL := flag.String("gateway", "", "Gateway WebSocket URL")
	token := flag.String("token", "", "Cognito JWT token for gateway auth")
	agentName := flag.String("name", "my-tmux", "Agent name for gateway registration")
	flag.Parse()

	tmuxClient := tmux.NewClient()
	hub := server.NewHub()
	go hub.Run()

	if *gatewayURL != "" && *token != "" {
		gw := gateway.New(*gatewayURL, *token, *agentName)

		gw.OnMessage(func(msg types.WSMessage) {
			switch msg.Type {
			case "attach":
				stream, err := tmux.NewPaneStream(msg.Session, msg.Window)
				if err != nil {
					log.Printf("stream error: %v", err)
					return
				}
				go streamToGateway(gw, stream)
			}
		})

		if err := gw.Connect(); err != nil {
			log.Printf("Gateway connect failed: %v", err)
		} else {
			go gw.Run()
			go syncSessions(gw, tmuxClient)
			log.Printf("Connected to gateway as agent: %s", *agentName)
		}
	}

	httpServer := server.NewHTTPServer(tmuxClient, hub)
	mux := http.NewServeMux()
	httpServer.RegisterRoutes(mux)
	mux.Handle("/", staticHandler())

	log.Printf("tmux-web listening on http://localhost:%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, mux))
}

func streamToGateway(gw *gateway.Client, stream *tmux.PaneStream) {
	buf := make([]byte, 4096)
	for {
		n, err := stream.Read(buf)
		if err != nil {
			break
		}
		gw.Send(types.WSMessage{
			Type: "output",
			Data: string(buf[:n]),
		})
	}
}

func syncSessions(gw *gateway.Client, tmuxClient *tmux.Client) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		sessions, err := tmuxClient.ListSessions()
		if err != nil {
			continue
		}
		gw.SendSessions(sessions)
	}
}
