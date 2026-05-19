package network

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"

	"membra.genesis/internal/consensus"
	"membra.genesis/internal/p2p"
)

// Server handles HTTP and gRPC endpoints
type Server struct {
	p2pNet     *p2p.P2PNetwork
	consensus  *consensus.Handler
	httpPort   int
	grpcPort   int
	httpServer *http.Server
	grpcServer net.Listener
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewServer creates a new network server
func NewServer(p2pNet *p2p.P2PNetwork, consensus *consensus.Handler, httpPort, grpcPort int) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		p2pNet:    p2pNet,
		consensus: consensus,
		httpPort:  httpPort,
		grpcPort:  grpcPort,
		ctx:       ctx,
		cancel:    cancel,
	}
}

// StartHTTP starts the HTTP server
func (s *Server) StartHTTP() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/p2p", s.handleP2P)
	mux.HandleFunc("/api/consensus", s.handleConsensus)
	mux.HandleFunc("/api/prompt", s.handlePrompt)

	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.httpPort),
		Handler: mux,
	}

	log.Printf("[HTTP] Server starting on :%d", s.httpPort)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("[HTTP] Server error: %v", err)
	}
}

// StartGRPC starts the gRPC server (placeholder)
func (s *Server) StartGRPC() {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.grpcPort))
	if err != nil {
		log.Printf("[gRPC] Listen error: %v", err)
		return
	}
	s.grpcServer = listener
	log.Printf("[gRPC] Server starting on :%d", s.grpcPort)

	// Would register gRPC services here
	// For now, just keep the listener alive
	<-s.ctx.Done()
}

// Stop shuts down all servers
func (s *Server) Stop() {
	s.cancel()
	if s.httpServer != nil {
		s.httpServer.Close()
	}
	if s.grpcServer != nil {
		s.grpcServer.Close()
	}
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Membra Genesis Node\n")
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"p2p":       s.p2pNet.Stats(),
		"consensus": s.consensus.Stats(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (s *Server) handleP2P(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.p2pNet.Stats())
}

func (s *Server) handleConsensus(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.consensus.Stats())
}

func (s *Server) handlePrompt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Prompt string `json:"prompt"`
		User   string `json:"user"`
		Model  string `json:"model"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Submit prompt as transaction via P2P
	s.p2pNet.Broadcast("prompt", []byte(req.Prompt))

	response := map[string]interface{}{
		"prompt":        req.Prompt,
		"response":      "Processing via LLM consensus...",
		"user":          req.User,
		"model":         req.Model,
		"status":        "submitted",
		"tx_type":       "Prompt",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
