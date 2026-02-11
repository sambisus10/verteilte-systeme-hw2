package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/poker-hand-evaluator/backend/poker"
)

// Handler holds the REST API handlers and their dependencies.
type Handler struct {
	simulator *poker.Simulator
}

// NewHandler creates a new API handler with an initialized Monte Carlo simulator.
func NewHandler() *Handler {
	return &Handler{
		simulator: poker.NewSimulator(),
	}
}

// HandleEvaluate handles POST /api/evaluate.
// It evaluates the best 5-card hand from 2 hole cards and 5 community cards.
func (h *Handler) HandleEvaluate(w http.ResponseWriter, r *http.Request) {
	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if len(req.HoleCards) != 2 {
		writeError(w, http.StatusBadRequest, "Exactly 2 hole cards required")
		return
	}
	if len(req.CommunityCards) != 5 {
		writeError(w, http.StatusBadRequest, "Exactly 5 community cards required")
		return
	}

	holeCards, err := poker.ParseCards(req.HoleCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid hole card: "+err.Error())
		return
	}
	communityCards, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid community card: "+err.Error())
		return
	}

	allCards := make([]poker.Card, 0, 7)
	allCards = append(allCards, holeCards...)
	allCards = append(allCards, communityCards...)
	if err := poker.ValidateDuplicates(allCards); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result := poker.FindBestHand(holeCards, communityCards)

	log.Printf("Evaluate: hole=%v community=%v -> %s (%v)",
		req.HoleCards, req.CommunityCards, result.Rank, poker.CardsToStrings(result.Cards))

	writeJSON(w, http.StatusOK, EvaluateResponse{
		BestHand: poker.CardsToStrings(result.Cards),
		HandRank: result.Rank.String(),
	})
}

// HandleCompare handles POST /api/compare.
// It evaluates the best hand for each of two players and determines the winner.
func (h *Handler) HandleCompare(w http.ResponseWriter, r *http.Request) {
	var req CompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if len(req.CommunityCards) != 5 {
		writeError(w, http.StatusBadRequest, "Exactly 5 community cards required")
		return
	}
	if len(req.Player1HoleCards) != 2 {
		writeError(w, http.StatusBadRequest, "Exactly 2 hole cards required for player 1")
		return
	}
	if len(req.Player2HoleCards) != 2 {
		writeError(w, http.StatusBadRequest, "Exactly 2 hole cards required for player 2")
		return
	}

	communityCards, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid community card: "+err.Error())
		return
	}
	p1Cards, err := poker.ParseCards(req.Player1HoleCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player 1 card: "+err.Error())
		return
	}
	p2Cards, err := poker.ParseCards(req.Player2HoleCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player 2 card: "+err.Error())
		return
	}

	// Validate no duplicates across all cards
	allCards := make([]poker.Card, 0, 9)
	allCards = append(allCards, communityCards...)
	allCards = append(allCards, p1Cards...)
	allCards = append(allCards, p2Cards...)
	if err := poker.ValidateDuplicates(allCards); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result1, result2, cmp := poker.CompareHands(p1Cards, p2Cards, communityCards)

	var resultStr string
	switch {
	case cmp > 0:
		resultStr = "player1"
	case cmp < 0:
		resultStr = "player2"
	default:
		resultStr = "tie"
	}

	log.Printf("Compare: p1=%v p2=%v community=%v -> %s (%v) vs %s (%v) => %s",
		req.Player1HoleCards, req.Player2HoleCards, req.CommunityCards,
		result1.Rank, poker.CardsToStrings(result1.Cards),
		result2.Rank, poker.CardsToStrings(result2.Cards),
		resultStr)

	writeJSON(w, http.StatusOK, CompareResponse{
		Player1: PlayerResult{
			BestHand: poker.CardsToStrings(result1.Cards),
			HandRank: result1.Rank.String(),
		},
		Player2: PlayerResult{
			BestHand: poker.CardsToStrings(result2.Cards),
			HandRank: result2.Rank.String(),
		},
		Result: resultStr,
	})
}

// HandleSimulate handles POST /api/simulate.
// It runs a Monte Carlo simulation to estimate the probability of winning.
func (h *Handler) HandleSimulate(w http.ResponseWriter, r *http.Request) {
	var req SimulateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	if len(req.HoleCards) != 2 {
		writeError(w, http.StatusBadRequest, "Exactly 2 hole cards required")
		return
	}

	validCommunitySizes := map[int]bool{0: true, 3: true, 4: true, 5: true}
	if !validCommunitySizes[len(req.CommunityCards)] {
		writeError(w, http.StatusBadRequest, "Community cards must be 0, 3, 4, or 5 cards (pre-flop, flop, turn, or river)")
		return
	}

	if req.NumPlayers < 2 || req.NumPlayers > 10 {
		writeError(w, http.StatusBadRequest, "Number of players must be between 2 and 10")
		return
	}

	if req.NumSimulations < 1 || req.NumSimulations > 1000000 {
		writeError(w, http.StatusBadRequest, "Number of simulations must be between 1 and 1,000,000")
		return
	}

	holeCards, err := poker.ParseCards(req.HoleCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid hole card: "+err.Error())
		return
	}
	communityCards, err := poker.ParseCards(req.CommunityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid community card: "+err.Error())
		return
	}

	allKnown := make([]poker.Card, 0, len(holeCards)+len(communityCards))
	allKnown = append(allKnown, holeCards...)
	allKnown = append(allKnown, communityCards...)
	if err := poker.ValidateDuplicates(allKnown); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Verify enough cards remain in the deck for all players
	remainingInDeck := 52 - len(allKnown)
	cardsNeeded := (5 - len(communityCards)) + (req.NumPlayers-1)*2
	if cardsNeeded > remainingInDeck {
		writeError(w, http.StatusBadRequest, "Not enough cards in deck for the requested number of players")
		return
	}

	log.Printf("Simulate: hole=%v community=%v players=%d simulations=%d",
		req.HoleCards, req.CommunityCards, req.NumPlayers, req.NumSimulations)

	result := h.simulator.Simulate(holeCards, communityCards, req.NumPlayers, req.NumSimulations)

	log.Printf("Simulate result: win=%.2f%% tie=%.2f%% loss=%.2f%%",
		result.WinProbability*100, result.TieProbability*100, result.LoseProbability*100)

	writeJSON(w, http.StatusOK, SimulateResponse{
		WinProbability:  result.WinProbability,
		TieProbability:  result.TieProbability,
		LoseProbability: result.LoseProbability,
		NumSimulations:  result.NumSimulations,
	})
}

// HandleHealth handles GET /health and returns a simple health check response.
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "healthy"})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}
