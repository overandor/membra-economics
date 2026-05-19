package p2p

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	mcastAddr = "224.1.1.1:42424"
	wsPath    = "/p2p"
)

// NetworkMessage is the wire format for P2P gossip
type NetworkMessage struct {
	Type      string          `json:"type"`
	Sender    string          `json:"sender"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp int64           `json:"timestamp"`
}

// P2PNetwork handles peer discovery and gossip
type P2PNetwork struct {
	nodeID       string
	port         int
	peers        map[string]*Peer
	peersMu      sync.RWMutex
	listener     net.Listener
	messagesSent uint64
	msgMu        sync.Mutex
	running      bool
	broadcast    chan NetworkMessage
}

// Peer represents a connected agent
type Peer struct {
	ID        string
	Address   string
	Conn      net.Conn
	LastSeen  time.Time
	Reputation float64
}

// NewNetwork creates a new P2P network node
func NewNetwork(nodeID string, port int) (*P2PNetwork, error) {
	return &P2PNetwork{
		nodeID:    nodeID,
		port:      port,
		peers:     make(map[string]*Peer),
		broadcast: make(chan NetworkMessage, 1000),
	}, nil
}

// Start begins listening for connections and discovery
func (n *P2PNetwork) Start() {
	n.running = true

	// Start TCP server
	go n.startTCPServer()

	// Start multicast discovery
	go n.discoveryBeacon()
	go n.discoveryListener()

	// Start gossip loop
	go n.gossipLoop()

	log.Printf("[P2P] %s listening on :%d", n.nodeID, n.port)
}

func (n *P2PNetwork) startTCPServer() {
	addr := fmt.Sprintf(":%d", n.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("[P2P] TCP server error: %v", err)
		return
	}
	n.listener = listener
	defer listener.Close()

	for n.running {
		conn, err := listener.Accept()
		if err != nil {
			if n.running {
				log.Printf("[P2P] Accept error: %v", err)
			}
			continue
		}
		go n.handleConnection(conn)
	}
}

func (n *P2PNetwork) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		return
	}

	var hello NetworkMessage
	if err := json.Unmarshal([]byte(line), &hello); err != nil {
		return
	}

	peerID := hello.Sender
	peer := &Peer{
		ID:         peerID,
		Address:    conn.RemoteAddr().String(),
		Conn:       conn,
		LastSeen:   time.Now(),
		Reputation: 5.0,
	}

	n.peersMu.Lock()
	n.peers[peerID] = peer
	n.peersMu.Unlock()

	log.Printf("[P2P] Peer connected: %s", peerID)

	// Read loop
	for n.running {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		var netMsg NetworkMessage
		if err := json.Unmarshal([]byte(line), &netMsg); err != nil {
			continue
		}
		n.handleMessage(&netMsg)
	}

	n.peersMu.Lock()
	delete(n.peers, peerID)
	n.peersMu.Unlock()
	log.Printf("[P2P] Peer disconnected: %s", peerID)
}

func (n *P2PNetwork) handleMessage(msg *NetworkMessage) {
	switch msg.Type {
	case "heartbeat":
		n.peersMu.RLock()
		if peer, ok := n.peers[msg.Sender]; ok {
			peer.LastSeen = time.Now()
		}
		n.peersMu.RUnlock()
	case "consensus_vote":
		// Forward to consensus handler
		log.Printf("[P2P] Vote from %s", msg.Sender)
	case "tx_batch":
		log.Printf("[P2P] Batch from %s", msg.Sender)
	case "trade_offer":
		log.Printf("[P2P] Trade from %s", msg.Sender)
	}
}

// discoveryBeacon sends multicast discovery packets
func (n *P2PNetwork) discoveryBeacon() {
	addr, _ := net.ResolveUDPAddr("udp", mcastAddr)
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Printf("[P2P] Discovery beacon error: %v", err)
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if !n.running {
			return
		}
		msg := NetworkMessage{
			Type:      "discover",
			Sender:    n.nodeID,
			Timestamp: time.Now().UnixMilli(),
			Payload:   []byte(fmt.Sprintf(`{"port":%d}`, n.port)),
		}
		data, _ := json.Marshal(msg)
		conn.Write(data)
	}
}

// discoveryListener listens for multicast discovery
func (n *P2PNetwork) discoveryListener() {
	addr, _ := net.ResolveUDPAddr("udp", mcastAddr)
	conn, err := net.ListenMulticastUDP("udp", nil, addr)
	if err != nil {
		log.Printf("[P2P] Discovery listener error: %v", err)
		return
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	for n.running {
		conn.SetReadDeadline(time.Now().Add(time.Second))
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		var msg NetworkMessage
		if err := json.Unmarshal(buf[:n], &msg); err != nil {
			continue
		}

		if msg.Sender != n.nodeID && msg.Type == "discover" {
			// Would connect to discovered peer
		}
	}
}

// gossipLoop periodically broadcasts state to peers
func (n *P2PNetwork) gossipLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if !n.running {
			return
		}
		n.broadcastState()
	}
}

func (n *P2PNetwork) broadcastState() {
	msg := NetworkMessage{
		Type:      "gossip",
		Sender:    n.nodeID,
		Timestamp: time.Now().UnixMilli(),
		Payload:   []byte(`{"cpu":0,"memory":0,"peers":0}`),
	}

	data, _ := json.Marshal(msg)

	n.peersMu.RLock()
	peers := make([]*Peer, 0, len(n.peers))
	for _, p := range n.peers {
		peers = append(peers, p)
	}
	n.peersMu.RUnlock()

	for _, peer := range peers {
		if _, err := peer.Conn.Write(append(data, '\n')); err != nil {
			// Mark for removal
		}
	}

	n.msgMu.Lock()
	n.messagesSent++
	n.msgMu.Unlock()
}

// Broadcast sends a message to all connected peers
func (n *P2PNetwork) Broadcast(msgType string, payload []byte) {
	msg := NetworkMessage{
		Type:      msgType,
		Sender:    n.nodeID,
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
	select {
	case n.broadcast <- msg:
	default:
	}
}

// PeerCount returns number of connected peers
func (n *P2PNetwork) PeerCount() int {
	n.peersMu.RLock()
	defer n.peersMu.RUnlock()
	return len(n.peers)
}

// Stop shuts down the network
func (n *P2PNetwork) Stop() {
	n.running = false
	n.peersMu.Lock()
	for _, peer := range n.peers {
		peer.Conn.Close()
	}
	n.peersMu.Unlock()
	if n.listener != nil {
		n.listener.Close()
	}
	log.Println("[P2P] Network stopped")
}

// Stats returns network statistics
func (n *P2PNetwork) Stats() map[string]interface{} {
	n.msgMu.Lock()
	msgCount := n.messagesSent
	n.msgMu.Unlock()

	return map[string]interface{}{
		"node_id":    n.nodeID,
		"peers":      n.PeerCount(),
		"port":       n.port,
		"messages":   msgCount,
		"running":    n.running,
	}
}
