package poker

import (
	"sort"
)

// HandRank represents the ranking category of a poker hand, from High Card (lowest)
// to Royal Flush (highest).
type HandRank int

const (
	HighCard      HandRank = 0
	OnePair       HandRank = 1
	TwoPair       HandRank = 2
	ThreeOfAKind  HandRank = 3
	Straight      HandRank = 4
	Flush         HandRank = 5
	FullHouse     HandRank = 6
	FourOfAKind   HandRank = 7
	StraightFlush HandRank = 8
	RoyalFlush    HandRank = 9
)

var handRankNames = map[HandRank]string{
	HighCard:      "High Card",
	OnePair:       "One Pair",
	TwoPair:       "Two Pair",
	ThreeOfAKind:  "Three of a Kind",
	Straight:      "Straight",
	Flush:         "Flush",
	FullHouse:     "Full House",
	FourOfAKind:   "Four of a Kind",
	StraightFlush: "Straight Flush",
	RoyalFlush:    "Royal Flush",
}

// String returns the human-readable name of the hand rank.
func (hr HandRank) String() string {
	if name, ok := handRankNames[hr]; ok {
		return name
	}
	return "Unknown"
}

// HandResult represents the evaluation result of a 5-card poker hand.
type HandResult struct {
	Rank  HandRank // The category of the hand (e.g., Flush, Full House)
	Cards []Card   // The 5 cards that make up the hand, ordered by significance
	Value []int    // Numeric comparison value; higher is better (lexicographic comparison)
}

// CompareTo compares this hand result with another.
// Returns a positive value if this hand wins, negative if the other wins, and 0 for a tie.
func (hr HandResult) CompareTo(other HandResult) int {
	minLen := len(hr.Value)
	if len(other.Value) < minLen {
		minLen = len(other.Value)
	}
	for i := 0; i < minLen; i++ {
		if hr.Value[i] > other.Value[i] {
			return 1
		}
		if hr.Value[i] < other.Value[i] {
			return -1
		}
	}
	return 0
}

// EvaluateFiveCards evaluates a 5-card poker hand and returns a HandResult
// containing the hand rank, ordered cards, and a numeric value for comparison.
func EvaluateFiveCards(cards []Card) HandResult {
	if len(cards) != 5 {
		return HandResult{}
	}

	// Count occurrences of each rank and suit
	rankCounts := make(map[Rank]int)
	suitCounts := make(map[Suit]int)
	for _, c := range cards {
		rankCounts[c.Rank]++
		suitCounts[c.Suit]++
	}

	// Check for flush (all 5 cards same suit)
	isFlush := false
	for _, count := range suitCounts {
		if count == 5 {
			isFlush = true
			break
		}
	}

	// Get sorted ranks (descending) for straight check
	ranks := make([]int, 5)
	for i, c := range cards {
		ranks[i] = int(c.Rank)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ranks)))

	// Check for straight
	isStraight, straightHigh := checkStraight(ranks)

	// Categorize ranks by their count (quads, trips, pairs, singles)
	var fours, threes, pairs, singles []int
	for rank, count := range rankCounts {
		r := int(rank)
		switch count {
		case 4:
			fours = append(fours, r)
		case 3:
			threes = append(threes, r)
		case 2:
			pairs = append(pairs, r)
		case 1:
			singles = append(singles, r)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(fours)))
	sort.Sort(sort.Reverse(sort.IntSlice(threes)))
	sort.Sort(sort.Reverse(sort.IntSlice(pairs)))
	sort.Sort(sort.Reverse(sort.IntSlice(singles)))

	// Determine hand rank and build comparison value
	var handRank HandRank
	var value []int
	var orderedCards []Card

	switch {
	case isFlush && isStraight && straightHigh == int(Ace):
		handRank = RoyalFlush
		value = []int{int(RoyalFlush)}
		orderedCards = orderCardsForStraight(cards, straightHigh)

	case isFlush && isStraight:
		handRank = StraightFlush
		value = []int{int(StraightFlush), straightHigh}
		orderedCards = orderCardsForStraight(cards, straightHigh)

	case len(fours) == 1:
		handRank = FourOfAKind
		value = append([]int{int(FourOfAKind), fours[0]}, singles...)
		orderedCards = orderCardsByGroups(cards, rankCounts)

	case len(threes) == 1 && len(pairs) == 1:
		handRank = FullHouse
		value = []int{int(FullHouse), threes[0], pairs[0]}
		orderedCards = orderCardsByGroups(cards, rankCounts)

	case isFlush:
		handRank = Flush
		value = append([]int{int(Flush)}, ranks...)
		orderedCards = orderCardsByRankDesc(cards)

	case isStraight:
		handRank = Straight
		value = []int{int(Straight), straightHigh}
		orderedCards = orderCardsForStraight(cards, straightHigh)

	case len(threes) == 1:
		handRank = ThreeOfAKind
		value = append([]int{int(ThreeOfAKind), threes[0]}, singles...)
		orderedCards = orderCardsByGroups(cards, rankCounts)

	case len(pairs) == 2:
		handRank = TwoPair
		value = append([]int{int(TwoPair), pairs[0], pairs[1]}, singles...)
		orderedCards = orderCardsByGroups(cards, rankCounts)

	case len(pairs) == 1:
		handRank = OnePair
		value = append([]int{int(OnePair), pairs[0]}, singles...)
		orderedCards = orderCardsByGroups(cards, rankCounts)

	default:
		handRank = HighCard
		value = append([]int{int(HighCard)}, ranks...)
		orderedCards = orderCardsByRankDesc(cards)
	}

	return HandResult{
		Rank:  handRank,
		Cards: orderedCards,
		Value: value,
	}
}

// checkStraight checks if sorted ranks (descending) form a straight.
// Returns whether it's a straight and the high card rank value.
func checkStraight(ranks []int) (bool, int) {
	// Normal straight: 5 consecutive ranks
	if ranks[0]-ranks[4] == 4 && allUnique(ranks) {
		return true, ranks[0]
	}
	// Ace-low straight (wheel): A-2-3-4-5
	if ranks[0] == int(Ace) && ranks[1] == int(Five) && ranks[2] == int(Four) &&
		ranks[3] == int(Three) && ranks[4] == int(Two) {
		return true, int(Five) // High card is 5 for ace-low straight
	}
	return false, 0
}

// allUnique returns true if all values in the slice are distinct.
func allUnique(values []int) bool {
	seen := make(map[int]bool, len(values))
	for _, v := range values {
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// orderCardsByRankDesc sorts cards by rank in descending order.
func orderCardsByRankDesc(cards []Card) []Card {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Rank != sorted[j].Rank {
			return sorted[i].Rank > sorted[j].Rank
		}
		return sorted[i].Suit < sorted[j].Suit
	})
	return sorted
}

// orderCardsByGroups orders cards with higher-count groups first (quads > trips > pairs > singles),
// then by rank descending within each group.
func orderCardsByGroups(cards []Card, rankCounts map[Rank]int) []Card {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		ci, cj := rankCounts[sorted[i].Rank], rankCounts[sorted[j].Rank]
		if ci != cj {
			return ci > cj // Higher count groups first
		}
		if sorted[i].Rank != sorted[j].Rank {
			return sorted[i].Rank > sorted[j].Rank // Then by rank descending
		}
		return sorted[i].Suit < sorted[j].Suit
	})
	return sorted
}

// orderCardsForStraight orders cards for a straight in descending rank order.
// For ace-low straights, the Ace is placed last (treated as value 1).
func orderCardsForStraight(cards []Card, highCard int) []Card {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)

	if highCard == int(Five) {
		// Ace-low straight: A acts as 1, sort 5-4-3-2-A
		sort.Slice(sorted, func(i, j int) bool {
			ri, rj := int(sorted[i].Rank), int(sorted[j].Rank)
			if ri == int(Ace) {
				ri = 1
			}
			if rj == int(Ace) {
				rj = 1
			}
			return ri > rj
		})
	} else {
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Rank > sorted[j].Rank
		})
	}
	return sorted
}
