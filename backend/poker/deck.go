package poker

import (
	"math/rand"
)

// Deck represents a deck of playing cards, supporting shuffle and deal operations.
type Deck struct {
	cards []Card
	rng   *rand.Rand
}

// NewDeck creates a standard 52-card deck.
func NewDeck(rng *rand.Rand) *Deck {
	cards := make([]Card, 0, 52)
	for _, suit := range AllSuits() {
		for _, rank := range AllRanks() {
			cards = append(cards, Card{Suit: suit, Rank: rank})
		}
	}
	return &Deck{cards: cards, rng: rng}
}

// NewDeckWithout creates a deck excluding the specified cards.
// This is useful for Monte Carlo simulations where some cards are already known.
func NewDeckWithout(rng *rand.Rand, excludeCards []Card) *Deck {
	excluded := make(map[Card]bool, len(excludeCards))
	for _, c := range excludeCards {
		excluded[c] = true
	}

	cards := make([]Card, 0, 52-len(excludeCards))
	for _, suit := range AllSuits() {
		for _, rank := range AllRanks() {
			c := Card{Suit: suit, Rank: rank}
			if !excluded[c] {
				cards = append(cards, c)
			}
		}
	}
	return &Deck{cards: cards, rng: rng}
}

// Shuffle randomizes the order of cards in the deck using Fisher-Yates shuffle.
func (d *Deck) Shuffle() {
	d.rng.Shuffle(len(d.cards), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

// Deal removes and returns n cards from the top of the deck.
func (d *Deck) Deal(n int) []Card {
	if n > len(d.cards) {
		n = len(d.cards)
	}
	dealt := make([]Card, n)
	copy(dealt, d.cards[:n])
	d.cards = d.cards[n:]
	return dealt
}

// Remaining returns the number of cards left in the deck.
func (d *Deck) Remaining() int {
	return len(d.cards)
}
