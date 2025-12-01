// Author: William Provost
// Version: 1.0.0
// Date: 2025-11-30
// Fileoverview: This program is a Shopping Cart Simulation in GO

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// get number of items
	fmt.Print("How many items are you purchasing? ")
	scanner.Scan()
	numInput := scanner.Text()
	numberOfItems, _ := strconv.Atoi(strings.TrimSpace(numInput))

	// declare arrays
	var itemNames = make([]string, numberOfItems)
	var itemPrices = make([]float64, numberOfItems)

	// input items
	for i := 0; i < numberOfItems; i++ {
		fmt.Printf("Enter name of item %d: ", i+1)
		scanner.Scan()
		itemNames[i] = scanner.Text()

		fmt.Printf("Enter price of %s: ", itemNames[i])
		scanner.Scan()
		priceInput := scanner.Text()
		priceValue, _ := strconv.ParseFloat(strings.TrimSpace(priceInput), 64)
		itemPrices[i] = priceValue
	}

	// calculate subtotal
	var subtotal float64 = 0
	for i := 0; i < numberOfItems; i++ {
		subtotal += itemPrices[i]
	}

	// calculate discount
	var discount float64 = 0
	if subtotal > 350 {
		discount = subtotal * 0.10
	}

	// calculate HST
	tax := (subtotal - discount) * 0.13

	// calculate total
	total := (subtotal - discount) + tax

	// display output
	fmt.Println("\nYour shopping cart includes:")
	for i := 0; i < numberOfItems; i++ {
		fmt.Print(itemNames[i])
		if i < numberOfItems-1 {
			fmt.Print(", ")
		}
	}

	fmt.Printf("\nThe total amount of items in your shopping cart is %d\n\n", numberOfItems)
	fmt.Printf("The subtotal cost of your shopping trip was $%.2f\n", subtotal)
	fmt.Printf("You are eligible for a discount of $%.2f\n", discount)
	fmt.Printf("The HST is $%.2f\n", tax)
	fmt.Printf("The total is $%.2f\n\n", total)

	fmt.Println("Done.")
}
