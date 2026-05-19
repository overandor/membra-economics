package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"membra.genesis/internal/p2p"
	"membra.genesis/internal/consensus"
	"membra.genesis/internal/network"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║  MEMBRA GENESIS — Go P2P Node                                ║")
	fmt.Println("║  Gossip | Discovery | TCP | Multicast                       ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")

	nodeID := "genesis-go-001"
	if len(os.Args) > 1 {
		nodeID = os.Args[1]
	}

	// Create P2P network
	p2pNet, err := p2p.NewNetwork(nodeID, 42425)
	if err != nil {
		log.Fatalf("Failed to create P2P network: %v", err)
	}

	// Create consensus handler
	consensusHandler := consensus.NewHandler()

	// Create network server (HTTP + gRPC)
	server := network.NewServer(p2pNet, consensusHandler, 8080, 50051)

	// Start everything
	go p2pNet.Start()
	go server.StartHTTP()
	go server.StartGRPC()

	fmt.Printf("Node %s started\n", nodeID)
	fmt.Println("  HTTP:  :8080")
	fmt.Println("  gRPC:  :50051")
	fmt.Println("  P2P:   :42425")
	fmt.Println("Press Ctrl+C to stop...")

	// Wait for interrupt
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	fmt.Println("\nShutting down...")
	server.Stop()
	p2pNet.Stop()
}
