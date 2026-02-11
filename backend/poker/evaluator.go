package poker

// FindBestHand finds the best 5-card poker hand from a player's hole cards
// and the community cards. It evaluates all possible 5-card combinations
// (C(n,5) where n is the total number of available cards) and returns the highest-ranking hand.
func FindBestHand(holeCards []Card, communityCards []Card) HandResult {
	allCards := make([]Card, 0, len(holeCards)+len(communityCards))
	allCards = append(allCards, holeCards...)
	allCards = append(allCards, communityCards...)

	if len(allCards) < 5 {
		return HandResult{}
	}

	// If exactly 5 cards, evaluate directly
	if len(allCards) == 5 {
		return EvaluateFiveCards(allCards)
	}

	// Generate all C(n,5) combinations and find the best hand
	combos := combinations(allCards, 5)

	var best HandResult
	first := true

	for _, combo := range combos {
		result := EvaluateFiveCards(combo)
		if first || result.CompareTo(best) > 0 {
			best = result
			first = false
		}
	}

	return best
}

// CompareHands evaluates the best hands for two players given shared community cards,
// and returns both results along with the comparison outcome.
// Returns: result1, result2, comparison (positive = player1 wins, negative = player2 wins, 0 = tie)
func CompareHands(player1Hole, player2Hole, communityCards []Card) (HandResult, HandResult, int) {
	result1 := FindBestHand(player1Hole, communityCards)
	result2 := FindBestHand(player2Hole, communityCards)
	return result1, result2, result1.CompareTo(result2)
}

// combinations generates all k-element combinations from the given slice of cards.
// Uses an iterative algorithm to generate combinations in lexicographic order.
func combinations(cards []Card, k int) [][]Card {
	n := len(cards)
	if k > n {
		return nil
	}

	// Pre-calculate the number of combinations for allocation
	numCombos := binomial(n, k)
	result := make([][]Card, 0, numCombos)

	indices := make([]int, k)
	for i := range indices {
		indices[i] = i
	}

	// Generate first combination
	combo := make([]Card, k)
	for i, idx := range indices {
		combo[i] = cards[idx]
	}
	result = append(result, append([]Card{}, combo...))

	for {
		// Find the rightmost index that can be incremented
		i := k - 1
		for i >= 0 && indices[i] == n-k+i {
			i--
		}
		if i < 0 {
			break
		}

		// Increment it and reset all subsequent indices
		indices[i]++
		for j := i + 1; j < k; j++ {
			indices[j] = indices[j-1] + 1
		}

		// Build the combination
		for j, idx := range indices {
			combo[j] = cards[idx]
		}
		result = append(result, append([]Card{}, combo...))
	}

	return result
}

// binomial calculates the binomial coefficient C(n, k).
func binomial(n, k int) int {
	if k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	if k > n-k {
		k = n - k
	}
	result := 1
	for i := 0; i < k; i++ {
		result = result * (n - i) / (i + 1)
	}
	return result
}
