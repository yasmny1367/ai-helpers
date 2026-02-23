
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type ModelCallRequest struct {
	Input interface{} `json:"input"`
}

type ModelCallResponse struct {
	Output interface{} `json:"output"`
}

var models = []string{"echo"}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func wellKnownHandler(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"name":       "example-mcp-server",
		"version":    "0.1.0",
		"models_url": "/v1/models",
	}
	writeJSON(w, info)
}

func modelsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, map[string]interface{}{"models": models})
}

func modelCallHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	model := strings.TrimPrefix(r.URL.Path, "/v1/models/")
	if model == "" {
		http.Error(w, "model not specified", http.StatusBadRequest)
		return
	}
	ok := false
	for _, m := range models {
		if m == model {
			ok = true
			break
		}
	}
	if !ok {
		http.Error(w, "model not found", http.StatusNotFound)
		return
	}
	var req ModelCallRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	var out interface{}
	switch model {
	case "echo":
		out = map[string]interface{}{
			"echo":      req.Input,
			"timestamp": time.Now().Format(time.RFC3339),
		}
	default:
		out = map[string]interface{}{"message": "unhandled model"}
	}
	writeJSON(w, ModelCallResponse{Output: out})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/mcp", wellKnownHandler)
	mux.HandleFunc("/v1/models", modelsHandler)
	mux.HandleFunc("/v1/models/", modelCallHandler)

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		if strings.HasPrefix(p, ":") {
			addr = p
		} else {
			addr = ":" + p
		}
	}

	log.Printf("starting MCP server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

