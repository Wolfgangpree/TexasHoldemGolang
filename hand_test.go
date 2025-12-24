package main

import (
	"sort"
	"strings"
	"testing"
)

func TestHandValue_RoyalFlush(t *testing.T) {
	hand, err := NewHand("CT CJ CQ CK CA")
	if err != nil {
		t.Fatalf("Failed to create hand: %v", err)
	}
	value := hand.Value()
	if value != RoyalFlush {
		t.Errorf("Expected ROYAL_FLUSH, got %s", value)
	}
}

func TestHandValue_StraightFlush(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Straight Flush 1", "D8 DQ DJ DT D9", StraightFlush},
		{"Straight Flush 2", "H8 HT HJ H7 H9", StraightFlush},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_FourOfAKind(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Four of a Kind 1", "HT SQ ST DT CT", FourOfAKind},
		{"Four of a Kind 2", "HT SK ST DT CT", FourOfAKind},
		{"Four of a Kind 3", "H8 SQ S8 D8 C8", FourOfAKind},
		{"Four of a Kind 4", "H7 SK S7 D7 C7", FourOfAKind},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_FullHouse(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Full House 1", "H2 SQ C2 D2 CQ", FullHouse},
		{"Full House 2", "H2 SJ C2 D2 CJ", FullHouse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_Flush(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Flush 1", "HK HQ H2 H4 H5", Flush},
		{"Flush 2", "D5 D4 D2 DQ DK", Flush},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_Straight(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Straight 1", "H3 S7 H5 D6 H4", Straight},
		{"Straight 2", "C9 CT SJ D7 H8", Straight},
		{"Straight 3 (Wheel)", "H4 S5 HA D3 H2", Straight},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_ThreeOfAKind(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Three of a Kind 1", "H2 SQ S2 D2 CK", ThreeOfAKind},
		{"Three of a Kind 2", "H2 S7 S2 D2 C9", ThreeOfAKind},
		{"Three of a Kind 3", "H2 S8 S2 D2 C9", ThreeOfAKind},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_TwoPair(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"Two Pair 1", "H5 SQ C5 DT CT", TwoPair},
		{"Two Pair 2", "H9 SQ C9 DT CT", TwoPair},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_OnePair(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"One Pair 1", "H3 S8 H5 D8 CA", Pair},
		{"One Pair 2", "S4 DA H3 CA HT", Pair},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

func TestHandValue_HighCard(t *testing.T) {
	tests := []struct {
		name     string
		handStr  string
		expected HandVal
	}{
		{"High Card 1", "H3 S8 H5 DK CA", HighCard},
		{"High Card 2", "H3 S8 H5 DK CT", HighCard},
		{"High Card 3", "H3 S8 H5 DK C2", HighCard},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hand, err := NewHand(tt.handStr)
			if err != nil {
				t.Fatalf("Failed to create hand: %v", err)
			}
			value := hand.Value()
			if value != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, value)
			}
		})
	}
}

// Test to ensure straight flush is not confused with regular flush or straight
func TestHandValue_NotStraightFlush(t *testing.T) {
	// This should be a flush, not a straight flush
	hand, err := NewHand("D2 D5 D7 D9 DK")
	if err != nil {
		t.Fatalf("Failed to create hand: %v", err)
	}
	value := hand.Value()
	if value != Flush {
		t.Errorf("Expected FLUSH, got %s", value)
	}
	if value == StraightFlush {
		t.Error("Should not be a straight flush")
	}
}

// Test to ensure straight is not confused with straight flush
func TestHandValue_NotStraight(t *testing.T) {
	// This should be a straight, not a straight flush
	hand, err := NewHand("H3 S4 D5 C6 H7")
	if err != nil {
		t.Fatalf("Failed to create hand: %v", err)
	}
	value := hand.Value()
	if value != Straight {
		t.Errorf("Expected STRAIGHT, got %s", value)
	}
	if value == StraightFlush {
		t.Error("Should not be a straight flush")
	}
}

// Helper function to parse cards from a space-separated string
func parseCards(s string) ([]*Card, error) {
	if s == "" || s == "–" {
		return []*Card{}, nil
	}
	parts := strings.Fields(s)
	cards := make([]*Card, 0, len(parts))
	for _, part := range parts {
		card, err := NewCard(part)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, nil
}

// Helper function to normalize hand string (sort cards for comparison)
func normalizeHandString(handStr string) string {
	hand, err := NewHand(handStr)
	if err != nil {
		return handStr
	}
	// Sort cards by rank and suit for consistent comparison
	sortedCards := make([]*Card, 5)
	copy(sortedCards, hand.Cards[:])
	sort.Slice(sortedCards, func(i, j int) bool {
		if sortedCards[i].Rank.Value() != sortedCards[j].Rank.Value() {
			return sortedCards[i].Rank.Value() < sortedCards[j].Rank.Value()
		}
		return sortedCards[i].Suit < sortedCards[j].Suit
	})
	var parts []string
	for _, card := range sortedCards {
		parts = append(parts, card.String())
	}
	return strings.Join(parts, " ")
}

// TestBestHand_HighCard tests BestHand with High Card scenarios
func TestBestHand_HighCard(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string // "hand 1 > hand 2", "hand 1 = hand 2", or "hand 2 > hand 1"
		comment        string
	}{
		{
			name:           "SK > SQ",
			community:      "D6 S9 H4 S3 C2",
			player1:        "SK CA",
			expectedHand1:  "CA SK S9 D6 H4",
			player2:        "HA SQ",
			expectedHand2:  "HA SQ S9 D6 H4",
			expectedResult: "hand 1 > hand 2",
			comment:        "SK > SQ",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "D6 CA H4 SK S9",
			player2:        "HA D6 SQ H4 S9",
			expectedHand2:  "HA SQ S9 D6 H4",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Equal high cards",
			community:      "D6 S9 H4 S3 C2",
			player1:        "SK CA",
			expectedHand1:  "CA SK S9 D6 H4",
			player2:        "HA CK",
			expectedHand2:  "HA SK S9 D6 H4",
			expectedResult: "hand 1 = hand 2",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "S9 SK CA D6 H4",
			player2:        "H4 HA S9 D6 SK",
			expectedHand2:  "HA SK S9 D6 H4",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "DQ > DJ",
			community:      "D6 S9 H4 H3 H2",
			player1:        "C7 DQ",
			expectedHand1:  "DQ S9 C7 D6 H4",
			player2:        "C8 DJ",
			expectedHand2:  "DJ S9 C8 D6 H4",
			expectedResult: "hand 1 > hand 2",
			comment:        "DQ > DJ",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "H4 S9 C7 D6 DQ",
			player2:        "C8 D6 DJ S9 H4",
			expectedHand2:  "DJ S9 C8 D6 H4",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				// Test with community cards
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				// Test with direct hand comparison (permutation test)
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			// Verify hand values are HighCard
			if hand1.Value() != HighCard {
				t.Errorf("Hand1 should be HighCard, got %s", hand1.Value())
			}
			if hand2.Value() != HighCard {
				t.Errorf("Hand2 should be HighCard, got %s", hand2.Value())
			}

			// Compare hands
			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_OnePair tests BestHand with One Pair scenarios
func TestBestHand_OnePair(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "K > 8",
			community:      "SK HT C8 C7 D2",
			player1:        "DK C5",
			expectedHand1:  "DK SK HT C8 C7",
			player2:        "H8 D5",
			expectedHand2:  "H8 C8 SK HT C7",
			expectedResult: "hand 1 > hand 2",
			comment:        "K > 8",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "DK HT C8 C7 SK",
			player2:        "HT H8 SK C7 C8",
			expectedHand2:  "H8 C8 SK HT C7",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "K = K",
			community:      "SK HT C8 C7 D2",
			player1:        "DK C4",
			expectedHand1:  "DK SK HT C8 C7",
			player2:        "HK D5",
			expectedHand2:  "HK SK HT C8 C7",
			expectedResult: "hand 1 = hand 2",
			comment:        "K = K, ...",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "C8 DK SK HT C7",
			player2:        "HK C8 C7 SK HT",
			expectedHand2:  "HK SK HT C8 C7",
			expectedResult: "hand 1 = hand 2",
		},
		{
			name:           "7 > 6",
			community:      "HA DA ST C9 D4",
			player1:        "D5 C6",
			expectedHand1:  "HA DA ST C9 C6",
			player2:        "H7 C2",
			expectedHand2:  "HA DA ST C9 H7",
			expectedResult: "hand 2 > hand 1",
			comment:        "7 > 6",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "C6 C9 ST DA HA",
			player2:        "HA DA C9 ST H7",
			expectedHand2:  "HA DA ST C9 H7",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != Pair {
				t.Errorf("Hand1 should be Pair, got %s", hand1.Value())
			}
			if hand2.Value() != Pair {
				t.Errorf("Hand2 should be Pair, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_TwoPair tests BestHand with Two Pair scenarios
func TestBestHand_TwoPair(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "A > Q",
			community:      "SA DQ CK D6 H6",
			player1:        "HA C3",
			expectedHand1:  "HA SA D6 H6 CK",
			player2:        "CQ H4",
			expectedHand2:  "CQ DQ D6 H6 SA",
			expectedResult: "hand 1 > hand 2",
			comment:        "A > Q",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "CK D6 H6 HA SA",
			player2:        "CQ DQ SA D6 H6",
			expectedHand2:  "CQ DQ D6 H6 SA",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Q = Q",
			community:      "SA DQ CK D6 H6",
			player1:        "HQ C3",
			expectedHand1:  "HQ DQ D6 H6 SA",
			player2:        "SQ H4",
			expectedHand2:  "SQ DQ D6 H6 SA",
			expectedResult: "hand 1 = hand 2",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "SA HQ DQ D6 H6",
			player2:        "SQ DQ SA D6 H6",
			expectedHand2:  "SQ DQ D6 H6 SA",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "A > Q (different scenario)",
			community:      "SA DQ CK D6 H5",
			player1:        "HQ C6",
			expectedHand1:  "HQ DQ C6 D6 SA",
			player2:        "CA HK",
			expectedHand2:  "CA SA HK CK DQ",
			expectedResult: "hand 2 > hand 1",
			comment:        "A > Q",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "C6 D6 HQ DQ SA",
			player2:        "DQ HK CK CA SA",
			expectedHand2:  "CA SA HK CK DQ",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != TwoPair {
				t.Errorf("Hand1 should be TwoPair, got %s", hand1.Value())
			}
			if hand2.Value() != TwoPair {
				t.Errorf("Hand2 should be TwoPair, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_ThreeOfAKind tests BestHand with Three of a Kind scenarios
func TestBestHand_ThreeOfAKind(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "J > 3",
			community:      "SA D3 H2 C8 SJ",
			player1:        "HJ SJ",
			expectedHand1:  "HJ SJ SJ SA C8",
			player2:        "C3 H3",
			expectedHand2:  "D3 H3 C3 SA SJ",
			expectedResult: "hand 1 > hand 2",
			comment:        "J > 3",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "SA C8 HJ SJ SJ",
			player2:        "D3 SA SJ H3 C3",
			expectedHand2:  "D3 H3 C3 SA SJ",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "3 = 3",
			community:      "SA D3 H3 C8 SJ",
			player1:        "C3 S2",
			expectedHand1:  "D3 H3 C3 SA SJ",
			player2:        "S3 H2",
			expectedHand2:  "D3 H3 S3 SA SJ",
			expectedResult: "hand 1 = hand 2",
			comment:        "3 = 3, ...",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "D3 SA H3 SJ C3",
			player2:        "SA D3 H3 S3 SJ",
			expectedHand2:  "D3 H3 S3 SA SJ",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "K > T",
			community:      "HA SA DA H3 HT",
			player1:        "S2 S5",
			expectedHand1:  "HA SA DA HT S5",
			player2:        "H2 SK",
			expectedHand2:  "HA SA DA SK HT",
			expectedResult: "hand 2 > hand 1",
			comment:        "K > T",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "HA SA HT S5 DA",
			player2:        "SK HA SA DA HT",
			expectedHand2:  "HA SA DA SK HT",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != ThreeOfAKind {
				t.Errorf("Hand1 should be ThreeOfAKind, got %s", hand1.Value())
			}
			if hand2.Value() != ThreeOfAKind {
				t.Errorf("Hand2 should be ThreeOfAKind, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_Straight tests BestHand with Straight scenarios
func TestBestHand_Straight(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "7 > 6",
			community:      "H3 S4 C5 S6 HT",
			player1:        "D7 HA",
			expectedHand1:  "H3 S4 C5 S6 D7",
			player2:        "H2 SA",
			expectedHand2:  "H2 H3 S4 C5 S6",
			expectedResult: "hand 1 > hand 2",
			comment:        "7 > 6",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "S6 D7 H3 S4 C5",
			player2:        "H3 H2 C5 S4 S6",
			expectedHand2:  "H2 H3 S4 C5 S6",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "7 = 7",
			community:      "H3 S4 C5 S6 HT",
			player1:        "D7 HA",
			expectedHand1:  "H3 S4 C5 S6 D7",
			player2:        "H7 SA",
			expectedHand2:  "H3 S4 C5 S6 H7",
			expectedResult: "hand 1 = hand 2",
			comment:        "7 = 7",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "C5 S6 D7 H3 S4",
			player2:        "H3 S6 H7 S4 C5",
			expectedHand2:  "H3 S4 C5 S6 H7",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "6 > 5",
			community:      "H2 H3 S4 C5 HT",
			player1:        "HA S3",
			expectedHand1:  "HA H2 H3 S4 C5",
			player2:        "H6 SA",
			expectedHand2:  "H2 H3 S4 C5 H6",
			expectedResult: "hand 2 > hand 1",
			comment:        "6 > 5",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "H2 H3 S4 C5 HA",
			player2:        "H3 S4 C5 H6 H2",
			expectedHand2:  "H2 H3 S4 C5 H6",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != Straight {
				t.Errorf("Hand1 should be Straight, got %s", hand1.Value())
			}
			if hand2.Value() != Straight {
				t.Errorf("Hand2 should be Straight, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_Flush tests BestHand with Flush scenarios
func TestBestHand_Flush(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "A > Q",
			community:      "D3 D6 DT C5 HQ",
			player1:        "DK DA",
			expectedHand1:  "D3 D6 DT DK DA",
			player2:        "D2 DQ",
			expectedHand2:  "D3 D6 DT D2 DQ",
			expectedResult: "hand 1 > hand 2",
			comment:        "A > Q",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "D3 D6 DA DT DK",
			player2:        "D3 DQ D6 DT D2",
			expectedHand2:  "D3 D6 DT D2 DQ",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Equal flush",
			community:      "D3 D6 DT DJ DK",
			player1:        "C3 HA",
			expectedHand1:  "D3 D6 DT DJ DK",
			player2:        "S9 HJ",
			expectedHand2:  "D3 D6 DT DJ DK",
			expectedResult: "hand 1 = hand 2",
			comment:        "the specific player cards are in this case irrelevant for the comparison",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "D6 DT DJ DK D3",
			player2:        "D3 DK D6 DT DJ",
			expectedHand2:  "D3 D6 DT DJ DK",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "A > 5",
			community:      "D3 D6 DT C5 HQ",
			player1:        "D2 D5",
			expectedHand1:  "D3 D6 DT D2 D5",
			player2:        "DJ DA",
			expectedHand2:  "D3 D6 DT DJ DA",
			expectedResult: "hand 2 > hand 1",
			comment:        "A > 5",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "D2 D5 D3 D6 DT",
			player2:        "D3 DJ DA D6 DT",
			expectedHand2:  "D3 D6 DT DJ DA",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != Flush {
				t.Errorf("Hand1 should be Flush, got %s", hand1.Value())
			}
			if hand2.Value() != Flush {
				t.Errorf("Hand2 should be Flush, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_FullHouse tests BestHand with Full House scenarios
func TestBestHand_FullHouse(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "3 times Q > 3 times T",
			community:      "HQ SQ HT DT C3",
			player1:        "DQ C2",
			expectedHand1:  "HQ SQ DQ HT DT",
			player2:        "CT C4",
			expectedHand2:  "HQ SQ HT DT CT",
			expectedResult: "hand 1 > hand 2",
			comment:        "3 times Q > 3 times T",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "HQ HT DT SQ DQ",
			player2:        "SQ HT HQ DT CT",
			expectedHand2:  "HQ SQ HT DT CT",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Equal full house",
			community:      "SA HQ SQ HT D8",
			player1:        "HA DQ",
			expectedHand1:  "HA SA DQ HQ SQ",
			player2:        "DA CQ",
			expectedHand2:  "DA SA CQ HQ SQ",
			expectedResult: "hand 1 = hand 2",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "DQ HQ SQ HA SA",
			player2:        "DA HQ SQ SA CQ",
			expectedHand2:  "DA SA CQ HQ SQ",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "3 times Q > 3 times T (reversed)",
			community:      "HQ SQ HT DT C3",
			player1:        "ST C2",
			expectedHand1:  "HQ SQ HT DT ST",
			player2:        "CQ C4",
			expectedHand2:  "HQ SQ CQ HT DT",
			expectedResult: "hand 2 > hand 1",
			comment:        "3 times Q > 3 times T",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "HT DT ST HQ SQ",
			player2:        "HQ HT SQ DT CQ",
			expectedHand2:  "HQ SQ CQ HT DT",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != FullHouse {
				t.Errorf("Hand1 should be FullHouse, got %s", hand1.Value())
			}
			if hand2.Value() != FullHouse {
				t.Errorf("Hand2 should be FullHouse, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_FourOfAKind tests BestHand with Four of a Kind scenarios
func TestBestHand_FourOfAKind(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "A > K",
			community:      "HT ST CT DT HK",
			player1:        "HA S7",
			expectedHand1:  "HT ST CT DT HA",
			player2:        "DJ C5",
			expectedHand2:  "HT ST CT DT HK",
			expectedResult: "hand 1 > hand 2",
			comment:        "A > K",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "HT HA ST CT DT",
			player2:        "ST CT DT HK HT",
			expectedHand2:  "HT ST CT DT HK",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Equal four of a kind",
			community:      "S5 D5 C5 H5 HA",
			player1:        "CT HT",
			expectedHand1:  "S5 D5 C5 H5 HA",
			player2:        "C4 SQ",
			expectedHand2:  "S5 D5 C5 H5 HA",
			expectedResult: "hand 1 = hand 2",
			comment:        "the specific player cards are in this case irrelevant for the comparison",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "HA S5 D5 C5 H5",
			player2:        "S5 D5 C5 H5 HA",
			expectedHand2:  "S5 D5 C5 H5 HA",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "K > 8",
			community:      "HT ST CT DT S8",
			player1:        "C2 C3",
			expectedHand1:  "HT ST CT DT S8",
			player2:        "C5 HK",
			expectedHand2:  "HT ST CT DT HK",
			expectedResult: "hand 2 > hand 1",
			comment:        "K > 8",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "CT DT S8 HT ST",
			player2:        "CT DT HK HT ST",
			expectedHand2:  "HT ST CT DT HK",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != FourOfAKind {
				t.Errorf("Hand1 should be FourOfAKind, got %s", hand1.Value())
			}
			if hand2.Value() != FourOfAKind {
				t.Errorf("Hand2 should be FourOfAKind, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_StraightFlush tests BestHand with Straight Flush scenarios
func TestBestHand_StraightFlush(t *testing.T) {
	tests := []struct {
		name           string
		community      string
		player1        string
		expectedHand1  string
		player2        string
		expectedHand2  string
		expectedResult string
		comment        string
	}{
		{
			name:           "7 > 6",
			community:      "H3 H4 H5 H6 HT",
			player1:        "H7 HA",
			expectedHand1:  "H3 H4 H5 H6 H7",
			player2:        "H2 SA",
			expectedHand2:  "H2 H3 H4 H5 H6",
			expectedResult: "hand 1 > hand 2",
			comment:        "7 > 6",
		},
		{
			name:           "Permutation test 1",
			community:      "",
			player1:        "",
			expectedHand1:  "H3 H4 H5 H7 H6",
			player2:        "H4 H5 H2 H3 H6",
			expectedHand2:  "H2 H3 H4 H5 H6",
			expectedResult: "hand 1 > hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "Equal straight flush",
			community:      "H3 H4 H5 H6 H7",
			player1:        "HA ST",
			expectedHand1:  "H3 H4 H5 H6 H7",
			player2:        "CQ D6",
			expectedHand2:  "H3 H4 H5 H6 H7",
			expectedResult: "hand 1 = hand 2",
			comment:        "the specific player cards are in this case irrelevant for the comparison",
		},
		{
			name:           "Permutation test 2",
			community:      "",
			player1:        "",
			expectedHand1:  "H7 H6 H4 H3 H5",
			player2:        "H3 H7 H4 H5 H6",
			expectedHand2:  "H3 H4 H5 H6 H7",
			expectedResult: "hand 1 = hand 2",
			comment:        "hands are only permutations of previous line",
		},
		{
			name:           "J > T",
			community:      "S7 S8 S9 ST DK",
			player1:        "S6 C2",
			expectedHand1:  "S6 S7 S8 S9 ST",
			player2:        "SJ D5",
			expectedHand2:  "S7 S8 S9 ST SJ",
			expectedResult: "hand 2 > hand 1",
			comment:        "J > T",
		},
		{
			name:           "Permutation test 3",
			community:      "",
			player1:        "",
			expectedHand1:  "S6 ST S7 S8 S9",
			player2:        "S7 S8 SJ S9 ST",
			expectedHand2:  "S7 S8 S9 ST SJ",
			expectedResult: "hand 2 > hand 1",
			comment:        "hands are only permutations of previous line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hand1, hand2 *Hand
			var err error

			if tt.community != "" {
				communityCards, err := parseCards(tt.community)
				if err != nil {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				player1Cards, err := parseCards(tt.player1)
				if err != nil {
					t.Fatalf("Failed to parse player1 cards: %v", err)
				}
				player2Cards, err := parseCards(tt.player2)
				if err != nil {
					t.Fatalf("Failed to parse player2 cards: %v", err)
				}

				hand1, err = BestHand(communityCards, player1Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player1: %v", err)
				}
				hand2, err = BestHand(communityCards, player2Cards)
				if err != nil {
					t.Fatalf("BestHand failed for player2: %v", err)
				}
			} else {
				hand1, err = NewHand(tt.expectedHand1)
				if err != nil {
					t.Fatalf("Failed to create hand1: %v", err)
				}
				hand2, err = NewHand(tt.expectedHand2)
				if err != nil {
					t.Fatalf("Failed to create hand2: %v", err)
				}
			}

			if hand1.Value() != StraightFlush {
				t.Errorf("Hand1 should be StraightFlush, got %s", hand1.Value())
			}
			if hand2.Value() != StraightFlush {
				t.Errorf("Hand2 should be StraightFlush, got %s", hand2.Value())
			}

			result := hand1.Compare(hand2)
			var actualResult string
			if result > 0 {
				actualResult = "hand 1 > hand 2"
			} else if result < 0 {
				actualResult = "hand 2 > hand 1"
			} else {
				actualResult = "hand 1 = hand 2"
			}

			if actualResult != tt.expectedResult {
				t.Errorf("Expected %s, got %s (hand1: %s, hand2: %s)", tt.expectedResult, actualResult, hand1, hand2)
			}
		})
	}
}

// TestBestHand_RoyalFlush tests BestHand with Royal Flush scenarios
func TestBestHand_RoyalFlush(t *testing.T) {
	// Royal Flush test case - player cards are irrelevant when royal flush is in community
	communityCards, err := parseCards("DT DJ DQ DK DA")
	if err != nil {
		t.Fatalf("Failed to parse community cards: %v", err)
	}

	// Use any player cards (they won't matter)
	player1Cards, err := parseCards("C2 C3")
	if err != nil {
		t.Fatalf("Failed to parse player1 cards: %v", err)
	}
	player2Cards, err := parseCards("C4 C5")
	if err != nil {
		t.Fatalf("Failed to parse player2 cards: %v", err)
	}

	hand1, err := BestHand(communityCards, player1Cards)
	if err != nil {
		t.Fatalf("BestHand failed for player1: %v", err)
	}
	hand2, err := BestHand(communityCards, player2Cards)
	if err != nil {
		t.Fatalf("BestHand failed for player2: %v", err)
	}

	if hand1.Value() != RoyalFlush {
		t.Errorf("Hand1 should be RoyalFlush, got %s", hand1.Value())
	}
	if hand2.Value() != RoyalFlush {
		t.Errorf("Hand2 should be RoyalFlush, got %s", hand2.Value())
	}

	result := hand1.Compare(hand2)
	if result != 0 {
		t.Errorf("Expected hand 1 = hand 2 (tie), got %d", result)
	}
}
