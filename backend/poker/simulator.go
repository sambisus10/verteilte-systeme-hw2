package poker

import (
	"math/rand"
	"time"
)

// SimulationResult holds the results of a Monte Carlo simulation,
// expressing the probability of winning, tying, and losing.
type SimulationResult struct {
	WinProbability  float64 `json:"winProbability"`
	TieProbability  float64 `json:"tieProbability"`
	LoseProbability float64 `json:"loseProbability"`
	NumSimulations  int     `json:"numSimulations"`
}

// Simulator performs Monte Carlo simulations to estimate poker winning probabilities.
type Simulator struct {
	rng *rand.Rand
}

// NewSimulator creates a new Monte Carlo simulator with a time-based random seed.
func NewSimulator() *Simulator {
	return &Simulator{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Simulate runs a Monte Carlo simulation to estimate the probability of winning
// a Texas Hold'em hand. It takes the player's hole cards, known community cards
// (0, 3, 4, or 5), the total number of players, and the number of simulations to run.
//
// For each simulation:
//  1. A deck is created without the known cards
//  2. Remaining community cards are dealt randomly
//  3. Each opponent is dealt 2 random hole cards
//  4. All hands are evaluated and compared
func (s *Simulator) Simulate(holeCards []Card, communityCards []Card, numPlayers, numSimulations int) SimulationResult {
	wins := 0
	ties := 0
	losses := 0

	// Pre-compute known cards for deck exclusion
	knownCards := make([]Card, 0, len(holeCards)+len(communityCards))
	knownCards = append(knownCards, holeCards...)
	knownCards = append(knownCards, communityCards...)

	remainingCommunity := 5 - len(communityCards)
	numOpponents := numPlayers - 1

	for i := 0; i < numSimulations; i++ {
		// Create a fresh deck without known cards and shuffle
		deck := NewDeckWithout(s.rng, knownCards)
		deck.Shuffle()

		// Deal remaining community cards
		fullCommunity := make([]Card, len(communityCards), 5)
		copy(fullCommunity, communityCards)
		if remainingCommunity > 0 {
			dealt := deck.Deal(remainingCommunity)
			fullCommunity = append(fullCommunity, dealt...)
		}

		// Evaluate our hand
		ourResult := FindBestHand(holeCards, fullCommunity)

		// Deal and evaluate each opponent's hand
		beaten := false
		tied := false
		for j := 0; j < numOpponents; j++ {
			oppCards := deck.Deal(2)
			oppResult := FindBestHand(oppCards, fullCommunity)

			cmp := ourResult.CompareTo(oppResult)
			if cmp < 0 {
				beaten = true
				break
			} else if cmp == 0 {
				tied = true
			}
		}

		if beaten {
			losses++
		} else if tied {
			ties++
		} else {
			wins++
		}
	}

	total := float64(numSimulations)
	return SimulationResult{
		WinProbability:  float64(wins) / total,
		TieProbability:  float64(ties) / total,
		LoseProbability: float64(losses) / total,
		NumSimulations:  numSimulations,
	}
}
