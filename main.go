package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type PingInput struct{}

type PingOutput struct {
	Status string `json:"status"`
}

func ping(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input PingInput,
) (*mcp.CallToolResult, PingOutput, error) {
	return nil, PingOutput{Status: "ok"}, nil
}

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "oneuply-mcp-server",
			Version: "0.0.1",
		}, nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "ping",
			Description: "Checks whether the OneUply MCP server is online.",
		},
		ping,
	)

	handler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server {
			return server
		},
		&mcp.StreamableHTTPOptions{
			Stateless: true,
		},
	)

	mux := http.NewServeMux()

	mux.Handle("/mcp", handler)

	mux.HandleFunc("/health", func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte(`{"status":"ok"}`))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Oneuply MCP listening on: %s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
