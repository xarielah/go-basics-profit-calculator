package main

import "fmt"

func main() {
	var revenue float64
	var expanses float64
	var taxRate float64

	fmt.Print("Enter revenue: ")
	fmt.Scan(&revenue)

	fmt.Print("Enter expanses: ")
	fmt.Scan(&expanses)

	fmt.Print("Enter tax rate: ")
	fmt.Scan(&taxRate)

	earningsBeforeTax := revenue - expanses

	earningsAfterTax := earningsBeforeTax * (1 - taxRate/100)

	ratio := earningsBeforeTax / earningsAfterTax

	fmt.Printf("Earnings before tax: %.2f\n", earningsBeforeTax)
	fmt.Printf("Earnings after tax (profit): %.2f\n", earningsAfterTax)
	fmt.Printf("Profit margin ratio: %.2f\n", ratio)
}
