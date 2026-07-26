package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/mark3labs/mcp-go/server"

	"github.com/scottlepp/loki-mcp/internal/handlers"
)

const (
	version = "0.1.0"
)

func main() {
	// Create a new MCP server
	s := server.NewMCPServer(
		"Loki MCP Server",
		version,
		server.WithResourceCapabilities(true, true),
		server.WithLogging(),
	)

	// Add Loki query tool
	lokiQueryTool := handlers.NewLokiQueryTool()
	s.AddTool(lokiQueryTool, handlers.HandleLokiQuery)

	// Add Loki label names tool
	lokiLabelNamesTool := handlers.NewLokiLabelNamesTool()
	s.AddTool(lokiLabelNamesTool, handlers.HandleLokiLabelNames)

	// Add Loki label values tool
	lokiLabelValuesTool := handlers.NewLokiLabelValuesTool()
	s.AddTool(lokiLabelValuesTool, handlers.HandleLokiLabelValues)

	// TRANSPORT controls which transports to start:
	//   stdio  - stdin/stdout only (default for MCP clients like Claude Desktop)
	//   http   - HTTP/SSE + Streamable HTTP only
	//   all    - both stdio and HTTP (previous default behavior)
	transport := os.Getenv("TRANSPORT")
	if transport == "" {
		transport = "stdio"
	}

	switch transport {
	case "stdio":
		log.Println("Starting stdio server")
		if err := server.ServeStdio(s); err != nil {
			log.Fatalf("Stdio server error: %v", err)
		}
	case "http", "all":
		startHTTPServer(s)

		if transport == "all" {
			go func() {
				log.Println("Starting stdio server")
				if err := server.ServeStdio(s); err != nil {
					log.Printf("Stdio server error: %v", err)
				}
			}()
		}

		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
		<-stop
		log.Println("Shutting down servers...")
	default:
		log.Fatalf("Unknown TRANSPORT %q (expected: stdio, http, or all)", transport)
	}
}

func startHTTPServer(s *server.MCPServer) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	sseServer := server.NewSSEServer(s,
		server.WithSSEEndpoint("/sse"),
		server.WithMessageEndpoint("/mcp"),
	)
	streamableServer := server.NewStreamableHTTPServer(s)

	mux := http.NewServeMux()
	mux.Handle("/sse", sseServer)
	mux.Handle("/mcp", sseServer)
	mux.Handle("/stream", streamableServer)

	go func() {
		addr := fmt.Sprintf(":%s", port)
		log.Printf("Starting unified MCP server on http://localhost%s", addr)
		log.Printf("SSE Endpoint (legacy): http://localhost%s/sse", addr)
		log.Printf("SSE Message Endpoint: http://localhost%s/mcp", addr)
		log.Printf("Streamable HTTP Endpoint: http://localhost%s/stream", addr)

		if err := http.ListenAndServe(addr, mux); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()
}
