package poker

import (
	"fmt"
	"strings"
	"unicode"
)

// Suit represents a playing card suit.
type Suit int

const (
	Hearts   Suit = 0
	Diamonds Suit = 1
	Spades   Suit = 2
	Clubs    Suit = 3
)

var suitNames = map[Suit]string{
	Hearts: "Hearts", Diamonds: "Diamonds", Spades: "Spades", Clubs: "Clubs",
}

var suitChars = map[Suit]byte{
	Hearts: 'H', Diamonds: 'D', Spades: 'S', Clubs: 'C',
}

var charToSuit = map[byte]Suit{
	'H': Hearts, 'D': Diamonds, 'S': Spades, 'C': Clubs,
}

// String returns the single-character representation of the suit.
func (s Suit) String() string {
	return string(suitChars[s])
}

// Name returns the full name of the suit.
func (s Suit) Name() string {
	return suitNames[s]
}

// Rank represents a playing card rank (value).
type Rank int

const (
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

var rankChars = map[Rank]byte{
	Two: '2', Three: '3', Four: '4', Five: '5', Six: '6', Seven: '7',
	Eight: '8', Nine: '9', Ten: 'T', Jack: 'J', Queen: 'Q', King: 'K', Ace: 'A',
}

var charToRank = map[byte]Rank{
	'2': Two, '3': Three, '4': Four, '5': Five, '6': Six, '7': Seven,
	'8': Eight, '9': Nine, 'T': Ten, 'J': Jack, 'Q': Queen, 'K': King, 'A': Ace,
}

// String returns the single-character representation of the rank.
func (r Rank) String() string {
	return string(rankChars[r])
}

// Card represents a playing card with a suit and rank.
type Card struct {
	Suit Suit
	Rank Rank
}

// ParseCard parses a 2-character card string like "HA" (Heart Ace) or "S7" (Spade 7).
// The first character is the suit (H/D/S/C), the second is the rank (2-9/T/J/Q/K/A).
func ParseCard(s string) (Card, error) {
	s = strings.TrimFunc(s, unicode.IsSpace)
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card format '%s': must be exactly 2 characters (e.g., 'HA', 'S7')", s)
	}

	suit, ok := charToSuit[s[0]]
	if !ok {
		return Card{}, fmt.Errorf("invalid suit '%c' in card '%s': must be H (Hearts), D (Diamonds), S (Spades), or C (Clubs)", s[0], s)
	}

	rank, ok := charToRank[s[1]]
	if !ok {
		return Card{}, fmt.Errorf("invalid rank '%c' in card '%s': must be 2-9, T (Ten), J (Jack), Q (Queen), K (King), or A (Ace)", s[1], s)
	}

	return Card{Suit: suit, Rank: rank}, nil
}

// ParseCards parses multiple card strings into a slice of Card values.
func ParseCards(strs []string) ([]Card, error) {
	cards := make([]Card, len(strs))
	for i, s := range strs {
		c, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		cards[i] = c
	}
	return cards, nil
}

// String returns the 2-character representation of the card (e.g., "HA" for Heart Ace).
func (c Card) String() string {
	return string([]byte{suitChars[c.Suit], rankChars[c.Rank]})
}

// CardsToStrings converts a slice of cards to their string representations.
func CardsToStrings(cards []Card) []string {
	strs := make([]string, len(cards))
	for i, c := range cards {
		strs[i] = c.String()
	}
	return strs
}

// AllSuits returns all four suits.
func AllSuits() []Suit {
	return []Suit{Hearts, Diamonds, Spades, Clubs}
}

// AllRanks returns all thirteen ranks from Two to Ace.
func AllRanks() []Rank {
	return []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}
}

// ValidateDuplicates checks for duplicate cards and returns an error if found.
func ValidateDuplicates(cards []Card) error {
	seen := make(map[Card]bool, len(cards))
	for _, c := range cards {
		if seen[c] {
			return fmt.Errorf("duplicate card: %s", c.String())
		}
		seen[c] = true
	}
	return nil
}
