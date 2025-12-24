package main

import "fmt"

func main() {
	// Example 1: Create cards from strings
	card1, _ := NewCard("D2")
	card2, _ := NewCard("HA")
	card3, _ := NewCard("ST")
	card4, _ := NewCard("CK")
	fmt.Printf("Card 1: %s (Diamond Two)\n", card1)
	fmt.Printf("Card 2: %s (Heart Ace)\n", card2)
	fmt.Printf("Card 3: %s (Spade Ten)\n", card3)
	fmt.Printf("Card 4: %s (Club King)\n", card4)
	fmt.Println()

	// Example 2: Create a hand from a string
	hand1, _ := NewHand("D3 H3 C3 SA SJ")
	fmt.Printf("Hand 1: %s\n", hand1)
	fmt.Printf("Hand Value: %s\n", hand1.Value())
	fmt.Println()

	// Example 3: Create different hands and compare them
	hand2, _ := NewHand("DA DK DQ DJ DT") // Royal Flush
	hand3, _ := NewHand("H2 H3 H4 H5 H6") // Straight Flush
	hand4, _ := NewHand("CA CK CQ CJ CT") // Royal Flush (different suit)
	hand5, _ := NewHand("S9 ST SJ SQ SK") // Straight Flush (Spades, 9-high)

	fmt.Printf("Hand 2 (Royal Flush Diamonds): %s = %s\n", hand2, hand2.Value())
	fmt.Printf("Hand 3 (Straight Flush Hearts): %s = %s\n", hand3, hand3.Value())
	fmt.Printf("Hand 4 (Royal Flush Clubs): %s = %s\n", hand4, hand4.Value())
	fmt.Printf("Hand 5 (Royal Flush Spades): %s = %s\n", hand5, hand5.Value())
	fmt.Println()

	// Compare hands
	fmt.Printf("Hand 2 vs Hand 3: %d (1=hand2 wins, -1=hand3 wins, 0=tie)\n", hand2.Compare(hand3))
	fmt.Printf("Hand 2 vs Hand 4: %d (Royal Flushes tie)\n", hand2.Compare(hand4))
	fmt.Println()

	// Example 4: Find best hand from 7 cards (Texas Hold'em scenario)
	communityCards := []*Card{
		mustNewCard("D3"),
		mustNewCard("H3"),
		mustNewCard("C3"),
		mustNewCard("SA"),
		mustNewCard("SJ"),
	}
	playerCards := []*Card{
		mustNewCard("D2"),
		mustNewCard("H2"),
	}

	bestHand, _ := BestHand(communityCards, playerCards)
	fmt.Printf("Community Cards: D3 H3 C3 SA SJ\n")
	fmt.Printf("Player Cards: D2 H2\n")
	fmt.Printf("Best Hand: %s = %s\n", bestHand, bestHand.Value())
	fmt.Println()

	// Example 5: More hand examples
	examples := []struct {
		name string
		hand string
	}{
		{"Pair", "D2 H2 C3 S4 S5"},
		{"Two Pair", "D2 H2 C3 S3 S4"},
		{"Three of a Kind", "D2 H2 C2 S3 S4"},
		{"Straight", "D2 H3 C4 S5 S6"},
		{"Flush", "D2 D3 D4 D5 D7"},
		{"Full House", "D2 H2 C2 S3 H3"},
		{"Four of a Kind", "D2 H2 C2 S2 S3"},
		{"Straight Flush", "D2 D3 D4 D5 D6"},
		{"Royal Flush", "DA DK DQ DJ DT"},
	}

	fmt.Println("Hand Examples:")
	for _, ex := range examples {
		hand, _ := NewHand(ex.hand)
		fmt.Printf("  %s: %s = %s\n", ex.name, hand, hand.Value())
	}
}

func mustNewCard(s string) *Card {
	card, err := NewCard(s)
	if err != nil {
		panic(err)
	}
	return card
}
