package main

import "fmt"

// Card represents a playing card with a suit and rank
type Card struct {
	Suit Suit
	Rank Rank
}

// NewCard creates a Card from a two-character string (e.g., "D2", "HA", "ST", "CK")
func NewCard(s string) (*Card, error) {
	if len(s) != 2 {
		return nil, fmt.Errorf("card string must be exactly 2 characters: %s", s)
	}

	suit, err := ParseSuit(string(s[0]))
	if err != nil {
		return nil, err
	}

	rank, err := ParseRank(string(s[1]))
	if err != nil {
		return nil, err
	}

	return &Card{Suit: suit, Rank: rank}, nil
}

func (c *Card) String() string {
	return fmt.Sprintf("%s%s", c.Suit.String(), c.Rank.String())
}
