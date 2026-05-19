package consensus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Vote represents an LLM inference consensus vote
type Vote struct {
	AgentID       string  `json:"agent_id"`
	BatchRoot     string  `json:"batch_root"`
	InferenceHash string  `json:"inference_hash"`
	Confidence    float64 `json:"confidence"`
	Timestamp     int64   `json:"timestamp"`
}

// Round tracks votes for a single consensus round
type Round struct {
	BatchRoot  string
	Votes      []Vote
	Finalized  bool
	FinalizedAt int64
	Threshold  float64 // default 0.67
}

// Handler manages consensus rounds
type Handler struct {
	rounds   map[string]*Round
	roundsMu sync.RWMutex
	myID     string
}

// NewHandler creates a new consensus handler
func NewHandler() *Handler {
	return &Handler{
		rounds:   make(map[string]*Round),
		myID:     "go-consensus",
		Threshold: 0.67,
	}
}

// SubmitVote adds a vote to a round
func (h *Handler) SubmitVote(vote Vote) (bool, error) {
	h.roundsMu.Lock()
	defer h.roundsMu.Unlock()

	round, exists := h.rounds[vote.BatchRoot]
	if !exists {
		round = &Round{
			BatchRoot: vote.BatchRoot,
			Votes:     make([]Vote, 0),
			Threshold: 0.67,
		}
		h.rounds[vote.BatchRoot] = round
	}

	if round.Finalized {
		return true, nil
	}

	round.Votes = append(round.Votes, vote)

	// Check consensus
	if len(round.Votes) >= 3 {
		hashCounts := make(map[string]int)
		for _, v := range round.Votes {
			hashCounts[v.InferenceHash]++
		}

		maxCount := 0
		for _, count := range hashCounts {
			if count > maxCount {
				maxCount = count
			}
		}

		ratio := float64(maxCount) / float64(len(round.Votes))
		if ratio >= round.Threshold {
			round.Finalized = true
			round.FinalizedAt = time.Now().UnixMilli()
			return true, nil
		}
	}

	return false, nil
}

// CastVote creates our own vote from inference output
func (h *Handler) CastVote(batchRoot string, inferenceOutput string) Vote {
	hash := sha256.Sum256([]byte(inferenceOutput))
	return Vote{
		AgentID:       h.myID,
		BatchRoot:     batchRoot,
		InferenceHash: hex.EncodeToString(hash[:]),
		Confidence:    0.95,
		Timestamp:     time.Now().UnixMilli(),
	}
}

// GetRound returns a consensus round
func (h *Handler) GetRound(batchRoot string) (*Round, bool) {
	h.roundsMu.RLock()
	defer h.roundsMu.RUnlock()
	round, ok := h.rounds[batchRoot]
	return round, ok
}

// FinalizedCount returns number of finalized rounds
func (h *Handler) FinalizedCount() int {
	h.roundsMu.RLock()
	defer h.roundsMu.RUnlock()

	count := 0
	for _, r := range h.rounds {
		if r.Finalized {
			count++
		}
	}
	return count
}

// Stats returns handler statistics
func (h *Handler) Stats() map[string]interface{} {
	h.roundsMu.RLock()
	defer h.roundsMu.RUnlock()

	total := len(h.rounds)
	finalized := 0
	for _, r := range h.rounds {
		if r.Finalized {
			finalized++
		}
	}

	return map[string]interface{}{
		"total_rounds":    total,
		"finalized":       finalized,
		"pending":         total - finalized,
		"threshold":       h.Threshold,
	}
}
