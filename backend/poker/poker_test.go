package poker

import (
	"math/rand"
	"testing"
)

// Helper to parse cards or panic (for test convenience).
func mustParseCards(strs ...string) []Card {
	cards, err := ParseCards(strs)
	if err != nil {
		panic("mustParseCards: " + err.Error())
	}
	return cards
}

// =============================================================================
// Card parsing and formatting tests
// =============================================================================

func TestParseCard(t *testing.T) {
	tests := []struct {
		input   string
		suit    Suit
		rank    Rank
		wantErr bool
	}{
		{"HA", Hearts, Ace, false},
		{"S7", Spades, Seven, false},
		{"CT", Clubs, Ten, false},
		{"DK", Diamonds, King, false},
		{"HQ", Hearts, Queen, false},
		{"SJ", Spades, Jack, false},
		{"C2", Clubs, Two, false},
		{"D9", Diamonds, Nine, false},
		// Error cases
		{"XX", 0, 0, true},
		{"H", 0, 0, true},
		{"HAA", 0, 0, true},
		{"", 0, 0, true},
		{"1A", 0, 0, true},
	}

	for _, tt := range tests {
		card, err := ParseCard(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseCard(%q): expected error, got %v", tt.input, card)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseCard(%q): unexpected error: %v", tt.input, err)
			continue
		}
		if card.Suit != tt.suit || card.Rank != tt.rank {
			t.Errorf("ParseCard(%q) = {Suit:%v, Rank:%v}, want {Suit:%v, Rank:%v}",
				tt.input, card.Suit, card.Rank, tt.suit, tt.rank)
		}
	}
}

func TestCardString(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{Card{Hearts, Ace}, "HA"},
		{Card{Spades, Seven}, "S7"},
		{Card{Clubs, Ten}, "CT"},
		{Card{Diamonds, King}, "DK"},
	}
	for _, tt := range tests {
		if got := tt.card.String(); got != tt.want {
			t.Errorf("Card{%v, %v}.String() = %q, want %q", tt.card.Suit, tt.card.Rank, got, tt.want)
		}
	}
}

func TestParseCardRoundTrip(t *testing.T) {
	for _, suit := range AllSuits() {
		for _, rank := range AllRanks() {
			card := Card{suit, rank}
			s := card.String()
			parsed, err := ParseCard(s)
			if err != nil {
				t.Errorf("Round-trip failed for %v: %v", card, err)
				continue
			}
			if parsed != card {
				t.Errorf("Round-trip: %v -> %q -> %v", card, s, parsed)
			}
		}
	}
}

func TestValidateDuplicates(t *testing.T) {
	// No duplicates
	cards := mustParseCards("HA", "SA", "DA")
	if err := ValidateDuplicates(cards); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// With duplicate
	cards = mustParseCards("HA", "SA", "HA")
	if err := ValidateDuplicates(cards); err == nil {
		t.Error("expected error for duplicate cards")
	}
}

// =============================================================================
// Deck tests
// =============================================================================

func TestNewDeck(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	deck := NewDeck(rng)
	if deck.Remaining() != 52 {
		t.Errorf("NewDeck: expected 52 cards, got %d", deck.Remaining())
	}
}

func TestDeckDeal(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	deck := NewDeck(rng)
	dealt := deck.Deal(2)
	if len(dealt) != 2 {
		t.Errorf("Deal(2): expected 2 cards, got %d", len(dealt))
	}
	if deck.Remaining() != 50 {
		t.Errorf("After dealing 2: expected 50 remaining, got %d", deck.Remaining())
	}
}

func TestDeckWithout(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	excluded := mustParseCards("HA", "SA")
	deck := NewDeckWithout(rng, excluded)
	if deck.Remaining() != 50 {
		t.Errorf("NewDeckWithout(2 cards): expected 50, got %d", deck.Remaining())
	}
}

func TestDeckShuffle(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	deck := NewDeck(rng)
	deck.Shuffle()
	// After shuffle, first card should not always be Hearts-Two
	first := deck.Deal(1)[0]
	if first.Suit == Hearts && first.Rank == Two {
		// This could theoretically happen, but is extremely unlikely with a fixed seed
		t.Log("Warning: first card after shuffle is H2 (could be coincidence)")
	}
}

// =============================================================================
// Combinations test
// =============================================================================

func TestCombinations(t *testing.T) {
	cards := mustParseCards("HA", "SA", "DA", "CA", "HK", "SK", "DK")
	combos := combinations(cards, 5)
	// C(7,5) = 21
	if len(combos) != 21 {
		t.Errorf("combinations(7,5): expected 21, got %d", len(combos))
	}
}

func TestCombinationsSmall(t *testing.T) {
	cards := mustParseCards("HA", "SA", "DA", "CA", "HK")
	combos := combinations(cards, 5)
	// C(5,5) = 1
	if len(combos) != 1 {
		t.Errorf("combinations(5,5): expected 1, got %d", len(combos))
	}
}

// =============================================================================
// Hand evaluation tests (5-card hands)
// =============================================================================

func TestEvaluateHighCard(t *testing.T) {
	cards := mustParseCards("CA", "SK", "S9", "D6", "H4")
	result := EvaluateFiveCards(cards)
	if result.Rank != HighCard {
		t.Errorf("expected High Card, got %s", result.Rank)
	}
}

func TestEvaluateOnePair(t *testing.T) {
	cards := mustParseCards("DK", "SK", "HT", "C8", "C7")
	result := EvaluateFiveCards(cards)
	if result.Rank != OnePair {
		t.Errorf("expected One Pair, got %s", result.Rank)
	}
}

func TestEvaluateTwoPair(t *testing.T) {
	cards := mustParseCards("HA", "SA", "D6", "H6", "CK")
	result := EvaluateFiveCards(cards)
	if result.Rank != TwoPair {
		t.Errorf("expected Two Pair, got %s", result.Rank)
	}
}

func TestEvaluateThreeOfAKind(t *testing.T) {
	cards := mustParseCards("HA", "SA", "DA", "HT", "S5")
	result := EvaluateFiveCards(cards)
	if result.Rank != ThreeOfAKind {
		t.Errorf("expected Three of a Kind, got %s", result.Rank)
	}
}

func TestEvaluateStraight(t *testing.T) {
	cards := mustParseCards("H3", "S4", "C5", "S6", "D7")
	result := EvaluateFiveCards(cards)
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %s", result.Rank)
	}
	if result.Value[1] != 7 {
		t.Errorf("expected straight high card 7, got %d", result.Value[1])
	}
}

func TestEvaluateAceLowStraight(t *testing.T) {
	cards := mustParseCards("HA", "H2", "S3", "D4", "C5")
	result := EvaluateFiveCards(cards)
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %s", result.Rank)
	}
	if result.Value[1] != int(Five) {
		t.Errorf("expected ace-low straight high card 5, got %d", result.Value[1])
	}
}

func TestEvaluateAceHighStraight(t *testing.T) {
	cards := mustParseCards("HT", "SJ", "DQ", "CK", "HA")
	result := EvaluateFiveCards(cards)
	// Not flush (mixed suits), so it's a regular straight
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %s", result.Rank)
	}
	if result.Value[1] != int(Ace) {
		t.Errorf("expected ace-high straight, got high %d", result.Value[1])
	}
}

func TestEvaluateFlush(t *testing.T) {
	cards := mustParseCards("D3", "D6", "DT", "DK", "DA")
	result := EvaluateFiveCards(cards)
	if result.Rank != Flush {
		t.Errorf("expected Flush, got %s", result.Rank)
	}
}

func TestEvaluateFullHouse(t *testing.T) {
	cards := mustParseCards("HQ", "SQ", "DQ", "HT", "DT")
	result := EvaluateFiveCards(cards)
	if result.Rank != FullHouse {
		t.Errorf("expected Full House, got %s", result.Rank)
	}
}

func TestEvaluateFourOfAKind(t *testing.T) {
	cards := mustParseCards("HT", "ST", "CT", "DT", "HA")
	result := EvaluateFiveCards(cards)
	if result.Rank != FourOfAKind {
		t.Errorf("expected Four of a Kind, got %s", result.Rank)
	}
}

func TestEvaluateStraightFlush(t *testing.T) {
	cards := mustParseCards("H3", "H4", "H5", "H6", "H7")
	result := EvaluateFiveCards(cards)
	if result.Rank != StraightFlush {
		t.Errorf("expected Straight Flush, got %s", result.Rank)
	}
}

func TestEvaluateRoyalFlush(t *testing.T) {
	cards := mustParseCards("DT", "DJ", "DQ", "DK", "DA")
	result := EvaluateFiveCards(cards)
	if result.Rank != RoyalFlush {
		t.Errorf("expected Royal Flush, got %s", result.Rank)
	}
}

// =============================================================================
// Hand comparison tests from the Excel test data
// =============================================================================

// --- High Card tests ---

func TestCompareHighCard_P1Wins(t *testing.T) {
	// Community: D6 S9 H4 S3 C2
	// Player 1: SK CA -> best: CA SK S9 D6 H4 (High Card, A K 9 6 4)
	// Player 2: HA SQ -> best: HA SQ S9 D6 H4 (High Card, A Q 9 6 4)
	// Result: player 1 wins (K > Q)
	community := mustParseCards("D6", "S9", "H4", "S3", "C2")
	p1 := mustParseCards("SK", "CA")
	p2 := mustParseCards("HA", "SQ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != HighCard {
		t.Errorf("Player 1: expected High Card, got %s", r1.Rank)
	}
	if r2.Rank != HighCard {
		t.Errorf("Player 2: expected High Card, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (K > Q)")
	}
}

func TestCompareHighCard_Equal(t *testing.T) {
	// Community: D6 S9 H4 S3 C2
	// Player 1: SK CA -> best: CA SK S9 D6 H4
	// Player 2: HA CK -> best: HA CK S9 D6 H4
	// Result: tie (same rank values: A K 9 6 4)
	community := mustParseCards("D6", "S9", "H4", "S3", "C2")
	p1 := mustParseCards("SK", "CA")
	p2 := mustParseCards("HA", "CK")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareHighCard_P1WinsKicker(t *testing.T) {
	// Community: D6 S9 H4 H3 H2
	// Player 1: C7 DQ -> best: DQ S9 C7 D6 H4 (Q 9 7 6 4)
	// Player 2: C8 DJ -> best: DJ S9 C8 D6 H4 (J 9 8 6 4)
	// Result: player 1 wins (Q > J)
	community := mustParseCards("D6", "S9", "H4", "H3", "H2")
	p1 := mustParseCards("C7", "DQ")
	p2 := mustParseCards("C8", "DJ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != HighCard {
		t.Errorf("Player 1: expected High Card, got %s", r1.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (Q > J)")
	}
}

// --- One Pair tests ---

func TestCompareOnePair_P1Wins(t *testing.T) {
	// Community: SK HT C8 C7 D2
	// Player 1: DK C5 -> Pair of Kings (K K T 8 7)
	// Player 2: H8 D5 -> Pair of 8s (8 8 K T 7)
	// Result: player 1 wins (K pair > 8 pair)
	community := mustParseCards("SK", "HT", "C8", "C7", "D2")
	p1 := mustParseCards("DK", "C5")
	p2 := mustParseCards("H8", "D5")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != OnePair {
		t.Errorf("Player 1: expected One Pair, got %s", r1.Rank)
	}
	if r2.Rank != OnePair {
		t.Errorf("Player 2: expected One Pair, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (Kings > 8s)")
	}
}

func TestCompareOnePair_Equal(t *testing.T) {
	// Community: SK HT C8 C7 D2
	// Player 1: DK C4 -> Pair of Kings, kickers: T 8 7
	// Player 2: HK D5 -> Pair of Kings, kickers: T 8 7
	// Result: tie
	community := mustParseCards("SK", "HT", "C8", "C7", "D2")
	p1 := mustParseCards("DK", "C4")
	p2 := mustParseCards("HK", "D5")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareOnePair_P2Wins(t *testing.T) {
	// Community: HA DA ST C9 D4
	// Player 1: D5 C6 -> Pair of Aces, kickers: T 9 6
	// Player 2: H7 C2 -> Pair of Aces, kickers: T 9 7
	// Result: player 2 wins (7 > 6 kicker)
	community := mustParseCards("HA", "DA", "ST", "C9", "D4")
	p1 := mustParseCards("D5", "C6")
	p2 := mustParseCards("H7", "C2")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != OnePair {
		t.Errorf("Player 1: expected One Pair, got %s", r1.Rank)
	}
	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (7 kicker > 6 kicker)")
	}
}

// --- Two Pair tests ---

func TestCompareTwoPair_P1Wins(t *testing.T) {
	// Community: SA DQ CK D6 H6
	// Player 1: HA C3 -> Two Pair: Aces and 6s, kicker K
	// Player 2: CQ H4 -> Two Pair: Queens and 6s, kicker A
	// Result: player 1 wins (Aces > Queens as high pair)
	community := mustParseCards("SA", "DQ", "CK", "D6", "H6")
	p1 := mustParseCards("HA", "C3")
	p2 := mustParseCards("CQ", "H4")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != TwoPair {
		t.Errorf("Player 1: expected Two Pair, got %s", r1.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (Aces pair > Queens pair)")
	}
}

func TestCompareTwoPair_Equal(t *testing.T) {
	// Community: SA DQ CK D6 H6
	// Player 1: HQ C3 -> Two Pair: Queens and 6s, kicker A
	// Player 2: SQ H4 -> Two Pair: Queens and 6s, kicker A
	// Result: tie
	community := mustParseCards("SA", "DQ", "CK", "D6", "H6")
	p1 := mustParseCards("HQ", "C3")
	p2 := mustParseCards("SQ", "H4")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareTwoPair_P2Wins(t *testing.T) {
	// Community: SA DQ CK D6 H5
	// Player 1: HQ C6 -> Two Pair: Queens and 6s, kicker A
	// Player 2: CA HK -> Two Pair: Aces and Kings, kicker Q
	// Result: player 2 wins (Aces > Queens as high pair)
	community := mustParseCards("SA", "DQ", "CK", "D6", "H5")
	p1 := mustParseCards("HQ", "C6")
	p2 := mustParseCards("CA", "HK")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (Aces pair > Queens pair)")
	}
}

// --- Three of a Kind tests ---

func TestCompareThreeOfAKind_P1Wins(t *testing.T) {
	// Community: SA D3 H2 C8 SJ
	// Player 1: HJ DJ -> Three Jacks (HJ DJ SJ), kickers: A 8
	// Player 2: C3 H3 -> Three 3s (D3 H3 C3), kickers: A J
	// Result: player 1 wins (J > 3)
	community := mustParseCards("SA", "D3", "H2", "C8", "SJ")
	p1 := mustParseCards("HJ", "DJ")
	p2 := mustParseCards("C3", "H3")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != ThreeOfAKind {
		t.Errorf("Player 1: expected Three of a Kind, got %s", r1.Rank)
	}
	if r2.Rank != ThreeOfAKind {
		t.Errorf("Player 2: expected Three of a Kind, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (Jacks > 3s)")
	}
}

func TestCompareThreeOfAKind_Equal(t *testing.T) {
	// Community: SA D3 H3 C8 SJ
	// Player 1: C3 S2 -> Three 3s, kickers: A J
	// Player 2: S3 H2 -> Three 3s, kickers: A J
	// Result: tie
	community := mustParseCards("SA", "D3", "H3", "C8", "SJ")
	p1 := mustParseCards("C3", "S2")
	p2 := mustParseCards("S3", "H2")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != ThreeOfAKind {
		t.Errorf("Player 1: expected Three of a Kind, got %s", r1.Rank)
	}
	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareThreeOfAKind_P2Wins(t *testing.T) {
	// Community: HA SA DA H3 HT
	// Player 1: S2 S5 -> Three Aces, kickers: T 5
	// Player 2: H2 SK -> Three Aces, kickers: K T
	// Result: player 2 wins (K > 5 as first kicker... wait, both have T as kicker?)
	// P1 best: HA SA DA HT S5 -> value [3, 14, 10, 5]
	// P2 best: HA SA DA SK HT -> value [3, 14, 13, 10]
	// Player 2 wins (13 > 10 for second kicker... actually first kicker: 13 vs 10)
	// Wait: P1 kickers are sorted desc: T(10), 5 -> [3, 14, 10, 5]
	// P2 kickers sorted desc: K(13), T(10) -> [3, 14, 13, 10]
	// So 14==14, then 13 > 10, player 2 wins.
	community := mustParseCards("HA", "SA", "DA", "H3", "HT")
	p1 := mustParseCards("S2", "S5")
	p2 := mustParseCards("H2", "SK")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (K kicker > 5 kicker)")
	}
}

// --- Straight tests ---

func TestCompareStraight_P1Wins(t *testing.T) {
	// Community: H3 S4 C5 S6 HT
	// Player 1: D7 HA -> best straight: 3-4-5-6-7 (7-high)
	// Player 2: H2 SA -> best straight: 2-3-4-5-6 (6-high)
	// Result: player 1 wins (7 > 6)
	community := mustParseCards("H3", "S4", "C5", "S6", "HT")
	p1 := mustParseCards("D7", "HA")
	p2 := mustParseCards("H2", "SA")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != Straight {
		t.Errorf("Player 1: expected Straight, got %s", r1.Rank)
	}
	if r2.Rank != Straight {
		t.Errorf("Player 2: expected Straight, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (7-high > 6-high)")
	}
}

func TestCompareStraight_Equal(t *testing.T) {
	// Community: H3 S4 C5 S6 HT
	// Player 1: D7 HA -> 3-4-5-6-7 straight
	// Player 2: H7 SA -> 3-4-5-6-7 straight
	// Result: tie
	community := mustParseCards("H3", "S4", "C5", "S6", "HT")
	p1 := mustParseCards("D7", "HA")
	p2 := mustParseCards("H7", "SA")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareStraight_P2Wins_Wheel(t *testing.T) {
	// Community: H2 H3 S4 C5 HT
	// Player 1: HA S3 -> best: A-2-3-4-5 straight (5-high, wheel)
	// Player 2: H6 SA -> best: 2-3-4-5-6 straight (6-high)
	// Result: player 2 wins (6 > 5)
	community := mustParseCards("H2", "H3", "S4", "C5", "HT")
	p1 := mustParseCards("HA", "S3")
	p2 := mustParseCards("H6", "SA")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != Straight {
		t.Errorf("Player 1: expected Straight, got %s", r1.Rank)
	}
	if r2.Rank != Straight {
		t.Errorf("Player 2: expected Straight, got %s", r2.Rank)
	}
	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (6-high > 5-high wheel)")
	}
}

// --- Flush tests ---

func TestCompareFlush_P1Wins(t *testing.T) {
	// Community: D3 D6 DT C5 HQ
	// Player 1: DK DA -> Flush: D3 D6 DT DK DA (A K T 6 3)
	// Player 2: D2 DQ -> Flush: D3 D6 DT D2 DQ (Q T 6 3 2)
	// Result: player 1 wins (A > Q)
	community := mustParseCards("D3", "D6", "DT", "C5", "HQ")
	p1 := mustParseCards("DK", "DA")
	p2 := mustParseCards("D2", "DQ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != Flush {
		t.Errorf("Player 1: expected Flush, got %s", r1.Rank)
	}
	if r2.Rank != Flush {
		t.Errorf("Player 2: expected Flush, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (Ace-high > Queen-high)")
	}
}

func TestCompareFlush_Equal(t *testing.T) {
	// Community: D3 D6 DT DJ DK (5 diamonds in community)
	// Player 1: C3 HA -> best: D3 D6 DT DJ DK (flush from community)
	// Player 2: S9 HJ -> best: D3 D6 DT DJ DK (same flush)
	// Result: tie
	community := mustParseCards("D3", "D6", "DT", "DJ", "DK")
	p1 := mustParseCards("C3", "HA")
	p2 := mustParseCards("S9", "HJ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareFlush_P2Wins(t *testing.T) {
	// Community: D3 D6 DT C5 HQ
	// Player 1: D2 D5 -> Flush: D2 D3 D5 D6 DT (T 6 5 3 2)
	// Player 2: DJ DA -> Flush: D3 D6 DT DJ DA (A J T 6 3)
	// Result: player 2 wins (A > T)
	community := mustParseCards("D3", "D6", "DT", "C5", "HQ")
	p1 := mustParseCards("D2", "D5")
	p2 := mustParseCards("DJ", "DA")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (Ace-high > Ten-high)")
	}
}

// --- Full House tests ---

func TestCompareFullHouse_P1Wins(t *testing.T) {
	// Community: HQ SQ HT DT C3
	// Player 1: DQ C2 -> Full House: QQQ TT (Q-full-of-T)
	// Player 2: CT C4 -> Full House: TTT QQ (T-full-of-Q)
	// Result: player 1 wins (QQQ > TTT)
	community := mustParseCards("HQ", "SQ", "HT", "DT", "C3")
	p1 := mustParseCards("DQ", "C2")
	p2 := mustParseCards("CT", "C4")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != FullHouse {
		t.Errorf("Player 1: expected Full House, got %s", r1.Rank)
	}
	if r2.Rank != FullHouse {
		t.Errorf("Player 2: expected Full House, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (QQQ > TTT)")
	}
}

func TestCompareFullHouse_Equal(t *testing.T) {
	// Community: SA HQ SQ HT D8
	// Player 1: HA DQ -> Full House: QQQ AA
	// Player 2: DA CQ -> Full House: QQQ AA
	// Result: tie
	community := mustParseCards("SA", "HQ", "SQ", "HT", "D8")
	p1 := mustParseCards("HA", "DQ")
	p2 := mustParseCards("DA", "CQ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != FullHouse {
		t.Errorf("Player 1: expected Full House, got %s", r1.Rank)
	}
	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareFullHouse_P2Wins(t *testing.T) {
	// Community: HQ SQ HT DT C3
	// Player 1: ST C2 -> Full House: TTT QQ
	// Player 2: CQ C4 -> Full House: QQQ TT
	// Result: player 2 wins (QQQ > TTT)
	community := mustParseCards("HQ", "SQ", "HT", "DT", "C3")
	p1 := mustParseCards("ST", "C2")
	p2 := mustParseCards("CQ", "C4")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (QQQ > TTT)")
	}
}

// --- Four of a Kind tests ---

func TestCompareFourOfAKind_P1Wins(t *testing.T) {
	// Community: HT ST CT DT HK
	// Player 1: HA S7 -> Four Tens, kicker A
	// Player 2: DJ C5 -> Four Tens, kicker K
	// Result: player 1 wins (A kicker > K kicker)
	community := mustParseCards("HT", "ST", "CT", "DT", "HK")
	p1 := mustParseCards("HA", "S7")
	p2 := mustParseCards("DJ", "C5")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != FourOfAKind {
		t.Errorf("Player 1: expected Four of a Kind, got %s", r1.Rank)
	}
	if r2.Rank != FourOfAKind {
		t.Errorf("Player 2: expected Four of a Kind, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (A kicker > K kicker)")
	}
}

func TestCompareFourOfAKind_Equal(t *testing.T) {
	// Community: S5 D5 C5 H5 HA
	// Player 1: CT HT -> Four 5s, kicker A (community hand)
	// Player 2: C4 SQ -> Four 5s, kicker A (community hand)
	// Result: tie
	community := mustParseCards("S5", "D5", "C5", "H5", "HA")
	p1 := mustParseCards("CT", "HT")
	p2 := mustParseCards("C4", "SQ")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != FourOfAKind {
		t.Errorf("Player 1: expected Four of a Kind, got %s", r1.Rank)
	}
	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareFourOfAKind_P2Wins(t *testing.T) {
	// Community: HT ST CT DT S8
	// Player 1: C2 C3 -> Four Tens, kicker 8
	// Player 2: C5 HK -> Four Tens, kicker K
	// Result: player 2 wins (K kicker > 8 kicker)
	community := mustParseCards("HT", "ST", "CT", "DT", "S8")
	p1 := mustParseCards("C2", "C3")
	p2 := mustParseCards("C5", "HK")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (K kicker > 8 kicker)")
	}
}

// --- Straight Flush tests ---

func TestCompareStraightFlush_P1Wins(t *testing.T) {
	// Community: H3 H4 H5 H6 HT
	// Player 1: H7 HA -> Straight Flush: H3-H4-H5-H6-H7 (7-high)
	// Player 2: H2 SA -> Straight Flush: H2-H3-H4-H5-H6 (6-high)
	// Result: player 1 wins (7 > 6)
	community := mustParseCards("H3", "H4", "H5", "H6", "HT")
	p1 := mustParseCards("H7", "HA")
	p2 := mustParseCards("H2", "SA")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != StraightFlush {
		t.Errorf("Player 1: expected Straight Flush, got %s", r1.Rank)
	}
	if r2.Rank != StraightFlush {
		t.Errorf("Player 2: expected Straight Flush, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) <= 0 {
		t.Errorf("Expected player 1 to win (7-high > 6-high)")
	}
}

func TestCompareStraightFlush_Equal(t *testing.T) {
	// Community: H3 H4 H5 H6 H7 (straight flush in community)
	// Player 1: HA ST -> best from community: H3 H4 H5 H6 H7
	// Player 2: CQ D6 -> best from community: H3 H4 H5 H6 H7
	// Result: tie
	community := mustParseCards("H3", "H4", "H5", "H6", "H7")
	p1 := mustParseCards("HA", "ST")
	p2 := mustParseCards("CQ", "D6")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

func TestCompareStraightFlush_P2Wins(t *testing.T) {
	// Community: S7 S8 S9 ST DK
	// Player 1: S6 C2 -> Straight Flush: S6-S7-S8-S9-ST (T-high)
	// Player 2: SJ D5 -> Straight Flush: S7-S8-S9-ST-SJ (J-high)
	// Result: player 2 wins (J > T)
	community := mustParseCards("S7", "S8", "S9", "ST", "DK")
	p1 := mustParseCards("S6", "C2")
	p2 := mustParseCards("SJ", "D5")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != StraightFlush {
		t.Errorf("Player 1: expected Straight Flush, got %s", r1.Rank)
	}
	if r2.Rank != StraightFlush {
		t.Errorf("Player 2: expected Straight Flush, got %s", r2.Rank)
	}
	if r2.CompareTo(r1) <= 0 {
		t.Errorf("Expected player 2 to win (J-high > T-high)")
	}
}

// --- Royal Flush tests ---

func TestCompareRoyalFlush_Equal(t *testing.T) {
	// Community: DT DJ DQ DK DA (Royal Flush in community)
	// Both players have the same Royal Flush
	// Result: tie
	community := mustParseCards("DT", "DJ", "DQ", "DK", "DA")
	p1 := mustParseCards("H2", "S3")
	p2 := mustParseCards("C4", "C5")

	r1 := FindBestHand(p1, community)
	r2 := FindBestHand(p2, community)

	if r1.Rank != RoyalFlush {
		t.Errorf("Player 1: expected Royal Flush, got %s", r1.Rank)
	}
	if r2.Rank != RoyalFlush {
		t.Errorf("Player 2: expected Royal Flush, got %s", r2.Rank)
	}
	if r1.CompareTo(r2) != 0 {
		t.Errorf("Expected tie, got comparison %d", r1.CompareTo(r2))
	}
}

// =============================================================================
// Hand rank ordering tests (verify each rank beats the one below it)
// =============================================================================

func TestHandRankOrdering(t *testing.T) {
	hands := []struct {
		name  string
		cards []string
		rank  HandRank
	}{
		{"High Card", []string{"CA", "SK", "S9", "D6", "H4"}, HighCard},
		{"One Pair", []string{"DK", "SK", "HT", "C8", "C7"}, OnePair},
		{"Two Pair", []string{"HA", "SA", "D6", "H6", "CK"}, TwoPair},
		{"Three of a Kind", []string{"HA", "SA", "DA", "HT", "S5"}, ThreeOfAKind},
		{"Straight", []string{"H3", "S4", "C5", "S6", "D7"}, Straight},
		{"Flush", []string{"D3", "D6", "DT", "DK", "DA"}, Flush},
		{"Full House", []string{"HQ", "SQ", "DQ", "HT", "DT"}, FullHouse},
		{"Four of a Kind", []string{"HT", "ST", "CT", "DT", "HA"}, FourOfAKind},
		{"Straight Flush", []string{"H3", "H4", "H5", "H6", "H7"}, StraightFlush},
		{"Royal Flush", []string{"DT", "DJ", "DQ", "DK", "DA"}, RoyalFlush},
	}

	for i, h := range hands {
		cards := mustParseCards(h.cards...)
		result := EvaluateFiveCards(cards)
		if result.Rank != h.rank {
			t.Errorf("%s: expected rank %s, got %s", h.name, h.rank, result.Rank)
		}

		// Each hand should beat the one before it
		if i > 0 {
			prevCards := mustParseCards(hands[i-1].cards...)
			prevResult := EvaluateFiveCards(prevCards)
			if result.CompareTo(prevResult) <= 0 {
				t.Errorf("%s should beat %s", h.name, hands[i-1].name)
			}
		}
	}
}

// =============================================================================
// Permutation tests (card order should not affect evaluation)
// =============================================================================

func TestPermutationInvariance(t *testing.T) {
	// The same 5-card hand in different orders should evaluate to the same value
	order1 := mustParseCards("CA", "SK", "S9", "D6", "H4")
	order2 := mustParseCards("D6", "CA", "H4", "SK", "S9")

	r1 := EvaluateFiveCards(order1)
	r2 := EvaluateFiveCards(order2)

	if r1.CompareTo(r2) != 0 {
		t.Errorf("Same hand in different order should be equal, got comparison %d", r1.CompareTo(r2))
	}
	if r1.Rank != r2.Rank {
		t.Errorf("Ranks should match: %s vs %s", r1.Rank, r2.Rank)
	}
}

// =============================================================================
// Monte Carlo simulation tests
// =============================================================================

func TestSimulatorBasic(t *testing.T) {
	sim := NewSimulator()

	// Pocket Aces pre-flop should win more than 50% of the time heads-up
	holeCards := mustParseCards("HA", "SA")
	result := sim.Simulate(holeCards, nil, 2, 1000)

	if result.WinProbability < 0.5 {
		t.Errorf("Pocket Aces pre-flop heads-up: expected >50%% win rate, got %.1f%%",
			result.WinProbability*100)
	}

	// Probabilities should sum to approximately 1.0
	total := result.WinProbability + result.TieProbability + result.LoseProbability
	if total < 0.99 || total > 1.01 {
		t.Errorf("Probabilities should sum to ~1.0, got %.4f", total)
	}
}

func TestSimulatorWithCommunity(t *testing.T) {
	sim := NewSimulator()

	// With a made straight on the flop, should still have decent winning chances
	holeCards := mustParseCards("H5", "H6")
	community := mustParseCards("S7", "D8", "C9")
	result := sim.Simulate(holeCards, community, 2, 1000)

	// A made straight on the flop should win quite often heads-up
	if result.WinProbability < 0.3 {
		t.Errorf("Made straight on flop: expected >30%% win rate, got %.1f%%",
			result.WinProbability*100)
	}
}

func TestSimulatorRiver(t *testing.T) {
	sim := NewSimulator()

	// All 5 community cards known (river) - deterministic community
	holeCards := mustParseCards("HA", "SA")
	community := mustParseCards("DA", "CA", "HK", "SK", "DK")
	// We have four Aces - should win almost every time
	result := sim.Simulate(holeCards, community, 2, 1000)

	if result.WinProbability < 0.95 {
		t.Errorf("Four Aces on river: expected >95%% win rate, got %.1f%%",
			result.WinProbability*100)
	}
}
