package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mqtt-lite/config"
	"mqtt-lite/internal/acl"
	"mqtt-lite/internal/auth"
	"mqtt-lite/internal/mqtt"
	"mqtt-lite/internal/storage"
	"mqtt-lite/internal/ws"
)

var (
	configFile = flag.String("config", "config/config.yaml", "Path to configuration file")
	version    = flag.Bool("version", false, "Show version information")
)

const Version = "1.0.0"

func main() {
	flag.Parse()

	if *version {
		log.Printf("MQTT Lite Server v%s", Version)
		os.Exit(0)
	}

	log.Printf("Starting MQTT Lite Server v%s", Version)

	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Printf("Warning: Failed to load config file, using defaults: %v", err)
		cfg = config.Get()
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	var store storage.Storage
	switch cfg.Store.Type {
	case "file":
		store, err = storage.NewFileStorage(cfg.Store.Path)
		if err != nil {
			log.Fatalf("Failed to initialize file storage: %v", err)
		}
	default:
		store = storage.NewMemoryStorage()
	}

	var authn auth.Authenticator
	if cfg.Auth.Enabled {
		if cfg.Auth.Type == "file" {
			authn, err = auth.NewFileAuthenticator(cfg.Auth.UsersFile)
			if err != nil {
				log.Fatalf("Failed to initialize file authenticator: %v", err)
			}
			log.Println("Authentication enabled (file-based)")
		} else {
			authn = auth.NewMemoryAuthenticator()
			log.Println("Authentication enabled (memory-based)")
		}
	} else {
		authn = auth.NewNoAuthenticator()
		log.Println("Authentication disabled")
	}

	var authz acl.Authorizer
	if cfg.ACL.Enabled {
		authz, err = acl.NewFileAuthorizer(cfg.ACL.PolicyFile)
		if err != nil {
			log.Fatalf("Failed to initialize file authorizer: %v", err)
		}
		log.Println("Authorization enabled (ACL)")
	} else {
		authz = acl.NewNoAuthorizer()
		log.Println("Authorization disabled")
	}

	broadcaster := mqtt.NewBroadcaster()
	server := mqtt.NewServer(cfg, store, authn, authz, broadcaster)
	wsServer := ws.NewWebSocketServer(cfg, server)

	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	if err := wsServer.Start(); err != nil {
		log.Printf("Warning: Failed to start WebSocket server: %v", err)
	}

	go printStats(server)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")

	wsServer.Stop()
	server.Stop()

	if store != nil {
		store.Close()
	}

	log.Println("Server stopped")
}

func printStats(server *mqtt.Server) {
	stats := server.GetStats()
	log.Printf("Connections: %d, Active: %d, Messages Sent: %d, Messages Received: %d",
		stats.Connections.Load(),
		stats.ActiveConnections.Load(),
		stats.MessagesSent.Load(),
		stats.MessagesReceived.Load(),
	)
}
