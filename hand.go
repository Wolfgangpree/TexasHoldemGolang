package main

import (
	"fmt"
	"sort"
	"strings"
)

// Hand represents a poker hand consisting of 5 cards
type Hand struct {
	Cards [5]*Card
}

// NewHand creates a Hand from a string of 5 card descriptions (e.g., "D3 H3 C3 SA SJ")
func NewHand(s string) (*Hand, error) {
	parts := strings.Fields(s)
	if len(parts) != 5 {
		return nil, fmt.Errorf("hand must contain exactly 5 cards, got %d", len(parts))
	}

	hand := &Hand{}
	for i, part := range parts {
		card, err := NewCard(part)
		if err != nil {
			return nil, fmt.Errorf("invalid card at position %d: %v", i, err)
		}
		hand.Cards[i] = card
	}

	return hand, nil
}

func (h *Hand) String() string {
	var parts []string
	for _, card := range h.Cards {
		parts = append(parts, card.String())
	}
	return strings.Join(parts, " ")
}

// Value calculates and returns the value of the hand
func (h *Hand) Value() HandVal {
	// Sort cards by rank for easier evaluation
	sortedCards := make([]*Card, 5)
	copy(sortedCards, h.Cards[:])
	sort.Slice(sortedCards, func(i, j int) bool {
		return sortedCards[i].Rank.Value() < sortedCards[j].Rank.Value()
	})

	// Check for flush
	isFlush := h.isFlush()

	// Check for straight
	isStraight, highCard := h.isStraight()

	// Check for royal flush
	if isFlush && isStraight && highCard == Ace {
		return RoyalFlush
	}

	// Check for straight flush
	if isFlush && isStraight {
		return StraightFlush
	}

	// Count ranks
	rankCounts := make(map[Rank]int)
	for _, card := range sortedCards {
		rankCounts[card.Rank]++
	}

	// Count pairs, three of a kind, four of a kind
	var pairs []Rank
	var threeKind Rank
	var fourKind Rank

	for rank, count := range rankCounts {
		switch count {
		case 2:
			pairs = append(pairs, rank)
		case 3:
			threeKind = rank
		case 4:
			fourKind = rank
		}
	}

	// Sort pairs by rank (descending)
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Value() > pairs[j].Value()
	})

	// Determine hand value
	if fourKind != 0 {
		return FourOfAKind
	}

	if threeKind != 0 && len(pairs) > 0 {
		return FullHouse
	}

	if isFlush {
		return Flush
	}

	if isStraight {
		return Straight
	}

	if threeKind != 0 {
		return ThreeOfAKind
	}

	if len(pairs) >= 2 {
		return TwoPair
	}

	if len(pairs) == 1 {
		return Pair
	}

	return HighCard
}

// isFlush checks if all cards have the same suit
func (h *Hand) isFlush() bool {
	suit := h.Cards[0].Suit
	for i := 1; i < 5; i++ {
		if h.Cards[i].Suit != suit {
			return false
		}
	}
	return true
}

// isStraight checks if the cards form a straight and returns the high card
func (h *Hand) isStraight() (bool, Rank) {
	ranks := make([]int, 5)
	for i, card := range h.Cards {
		ranks[i] = card.Rank.Value()
	}
	sort.Ints(ranks)

	// Check for regular straight
	isStraight := true
	for i := 1; i < 5; i++ {
		if ranks[i] != ranks[i-1]+1 {
			isStraight = false
			break
		}
	}

	if isStraight {
		return true, Rank(ranks[4])
	}

	// Check for A-2-3-4-5 straight (wheel)
	if ranks[0] == 2 && ranks[1] == 3 && ranks[2] == 4 && ranks[3] == 5 && ranks[4] == int(Ace) {
		return true, Five
	}

	return false, 0
}

// BestHand finds the best 5-card hand from 7 cards (5 community + 2 player cards)
func BestHand(communityCards []*Card, playerCards []*Card) (*Hand, error) {
	if len(communityCards) != 5 {
		return nil, fmt.Errorf("must provide exactly 5 community cards, got %d", len(communityCards))
	}
	if len(playerCards) != 2 {
		return nil, fmt.Errorf("must provide exactly 2 player cards, got %d", len(playerCards))
	}

	allCards := append(communityCards, playerCards...)

	// Generate all combinations of 5 cards from 7
	bestHand := (*Hand)(nil)
	bestValue := HighCard
	var bestTieBreakers []int

	// Try all combinations of 5 cards from 7
	for i := 0; i < 7; i++ {
		for j := i + 1; j < 7; j++ {
			// Select 5 cards excluding i and j
			selected := make([]*Card, 0, 5)
			for k := 0; k < 7; k++ {
				if k != i && k != j {
					selected = append(selected, allCards[k])
				}
			}

			hand := &Hand{}
			copy(hand.Cards[:], selected)

			value := hand.Value()
			tieBreakers := hand.getTieBreakers()

			// Compare with current best
			if bestHand == nil || compareHandValues(value, tieBreakers, bestValue, bestTieBreakers) > 0 {
				bestHand = hand
				bestValue = value
				bestTieBreakers = tieBreakers
			}
		}
	}

	return bestHand, nil
}

// getTieBreakers returns tie-breaking values for comparing hands of the same type
func (h *Hand) getTieBreakers() []int {
	sortedCards := make([]*Card, 5)
	copy(sortedCards, h.Cards[:])
	sort.Slice(sortedCards, func(i, j int) bool {
		return sortedCards[i].Rank.Value() < sortedCards[j].Rank.Value()
	})

	rankCounts := make(map[Rank]int)
	for _, card := range sortedCards {
		rankCounts[card.Rank]++
	}

	value := h.Value()

	switch value {
	case RoyalFlush:
		// All royal flushes are equal
		return []int{int(Ace)}

	case StraightFlush, Straight:
		_, highCard := h.isStraight()
		// Handle A-2-3-4-5 straight (wheel)
		if highCard == Five && rankCounts[Ace] > 0 {
			return []int{int(Five)}
		}
		return []int{int(highCard)}

	case FourOfAKind:
		// Four of a kind rank, then kicker
		var fourKind Rank
		var kicker Rank
		for rank, count := range rankCounts {
			if count == 4 {
				fourKind = rank
			} else {
				kicker = rank
			}
		}
		return []int{int(fourKind), int(kicker)}

	case FullHouse:
		// Three of a kind rank, then pair rank
		var threeKind Rank
		var pair Rank
		for rank, count := range rankCounts {
			if count == 3 {
				threeKind = rank
			} else if count == 2 {
				pair = rank
			}
		}
		return []int{int(threeKind), int(pair)}

	case Flush, HighCard:
		// All ranks in descending order
		ranks := make([]int, 5)
		for i, card := range sortedCards {
			ranks[i] = card.Rank.Value()
		}
		// Reverse to descending order
		for i := 0; i < 5/2; i++ {
			ranks[i], ranks[4-i] = ranks[4-i], ranks[i]
		}
		return ranks

	case ThreeOfAKind:
		// Three of a kind rank, then two kickers in descending order
		var threeKind Rank
		var kickers []int
		for rank, count := range rankCounts {
			if count == 3 {
				threeKind = rank
			} else {
				kickers = append(kickers, int(rank))
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(kickers)))
		return append([]int{int(threeKind)}, kickers...)

	case TwoPair:
		// Higher pair, lower pair, then kicker
		var pairs []int
		var kicker int
		for rank, count := range rankCounts {
			if count == 2 {
				pairs = append(pairs, int(rank))
			} else {
				kicker = int(rank)
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(pairs)))
		return append(pairs, kicker)

	case Pair:
		// Pair rank, then three kickers in descending order
		var pair Rank
		var kickers []int
		for rank, count := range rankCounts {
			if count == 2 {
				pair = rank
			} else {
				kickers = append(kickers, int(rank))
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(kickers)))
		return append([]int{int(pair)}, kickers...)
	}

	return []int{}
}

// compareHandValues compares two hands and returns:
// 1 if hand1 > hand2, -1 if hand1 < hand2, 0 if equal
func compareHandValues(val1 HandVal, tieBreakers1 []int, val2 HandVal, tieBreakers2 []int) int {
	if val1 > val2 {
		return 1
	}
	if val1 < val2 {
		return -1
	}

	// Same hand value, compare tie breakers
	maxLen := len(tieBreakers1)
	if len(tieBreakers2) > maxLen {
		maxLen = len(tieBreakers2)
	}

	for i := 0; i < maxLen; i++ {
		var v1, v2 int
		if i < len(tieBreakers1) {
			v1 = tieBreakers1[i]
		}
		if i < len(tieBreakers2) {
			v2 = tieBreakers2[i]
		}

		if v1 > v2 {
			return 1
		}
		if v1 < v2 {
			return -1
		}
	}

	return 0
}

// Compare compares this hand with another hand
// Returns: 1 if this hand wins, -1 if other hand wins, 0 if tie
func (h *Hand) Compare(other *Hand) int {
	val1 := h.Value()
	val2 := other.Value()
	tieBreakers1 := h.getTieBreakers()
	tieBreakers2 := other.getTieBreakers()

	return compareHandValues(val1, tieBreakers1, val2, tieBreakers2)
}
