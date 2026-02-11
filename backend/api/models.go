package api

// EvaluateRequest is the request body for the hand evaluation endpoint.
// It takes a player's 2 hole cards and 5 community cards.
type EvaluateRequest struct {
	HoleCards      []string `json:"holeCards"`
	CommunityCards []string `json:"communityCards"`
}

// EvaluateResponse is the response body for the hand evaluation endpoint.
type EvaluateResponse struct {
	BestHand []string `json:"bestHand"`
	HandRank string   `json:"handRank"`
}

// CompareRequest is the request body for the hand comparison endpoint.
// It takes shared community cards and each player's hole cards.
type CompareRequest struct {
	CommunityCards   []string `json:"communityCards"`
	Player1HoleCards []string `json:"player1HoleCards"`
	Player2HoleCards []string `json:"player2HoleCards"`
}

// PlayerResult represents the hand evaluation result for a single player.
type PlayerResult struct {
	BestHand []string `json:"bestHand"`
	HandRank string   `json:"handRank"`
}

// CompareResponse is the response body for the hand comparison endpoint.
type CompareResponse struct {
	Player1 PlayerResult `json:"player1"`
	Player2 PlayerResult `json:"player2"`
	Result  string       `json:"result"` // "player1", "player2", or "tie"
}

// SimulateRequest is the request body for the Monte Carlo simulation endpoint.
type SimulateRequest struct {
	HoleCards      []string `json:"holeCards"`
	CommunityCards []string `json:"communityCards"`
	NumPlayers     int      `json:"numPlayers"`
	NumSimulations int      `json:"numSimulations"`
}

// SimulateResponse is the response body for the Monte Carlo simulation endpoint.
type SimulateResponse struct {
	WinProbability  float64 `json:"winProbability"`
	TieProbability  float64 `json:"tieProbability"`
	LoseProbability float64 `json:"loseProbability"`
	NumSimulations  int     `json:"numSimulations"`
}

// ErrorResponse is the standard error response body.
type ErrorResponse struct {
	Error string `json:"error"`
}

// HealthResponse is the response body for the health check endpoint.
type HealthResponse struct {
	Status string `json:"status"`
}
