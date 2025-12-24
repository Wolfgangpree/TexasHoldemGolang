package main

import (
	"fmt"
	"strings"
)

// Suit represents the suit of a playing card
type Suit int

const (
	Diamond Suit = iota
	Heart
	Spade
	Club
)

func (s Suit) String() string {
	switch s {
	case Diamond:
		return "D"
	case Heart:
		return "H"
	case Spade:
		return "S"
	case Club:
		return "C"
	default:
		return "?"
	}
}

// ParseSuit parses a suit from a single character string
func ParseSuit(s string) (Suit, error) {
	switch strings.ToUpper(s) {
	case "D":
		return Diamond, nil
	case "H":
		return Heart, nil
	case "S":
		return Spade, nil
	case "C":
		return Club, nil
	default:
		return 0, fmt.Errorf("invalid suit: %s", s)
	}
}
