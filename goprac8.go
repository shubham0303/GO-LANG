package main

import "fmt"

type PaymentProcessor interface {
	ProcessPayment(amount float64)
}

type CreditCard struct {
	CardHolder string
}

type PayPal struct {
	Email string
}

type Crypto struct {
	WalletAddress string
}

func (c CreditCard) ProcessPayment(amount float64) {
	fmt.Printf("Credit Card payment of Rs. %.2f by %s\n",
		amount, c.CardHolder)
}

func (p PayPal) ProcessPayment(amount float64) {
	fmt.Printf("PayPal payment of Rs. %.2f using %s\n",
		amount, p.Email)
}

func (c Crypto) ProcessPayment(amount float64) {
	fmt.Printf("Crypto payment of Rs. %.2f from wallet %s\n",
		amount, c.WalletAddress)
}

func makePayment(p PaymentProcessor, amount float64) {
	p.ProcessPayment(amount)
}

func main() {
	card := CreditCard{CardHolder: "Rahul"}
	paypal := PayPal{Email: "rahul@example.com"}
	crypto := Crypto{WalletAddress: "0xABC123"}

	makePayment(card, 1000)
	makePayment(paypal, 2000)
	makePayment(crypto, 3000)
}
