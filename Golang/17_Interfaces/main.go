package main

import "fmt"

// An interface in Go is a set of method signatures.
// A type implements an interface implicitly by defining those methods.
// There is no "implements" keyword in Go.

// Payment interface defines the behavior every payment method must provide.
type Payment interface {
	Pay(amount float32) string
}

// CreditCard implements the Payment interface.
type CreditCard struct {
	number string
	holder string
}

func (c CreditCard) Pay(amount float32) string {
	return fmt.Sprintf("Paid %.2f using Credit Card %s held by %s", amount, c.number, c.holder)
}

// PayPal implements the Payment interface.
type PayPal struct {
	email string
}

func (p PayPal) Pay(amount float32) string {
	return fmt.Sprintf("Paid %.2f using PayPal (%s)", amount, p.email)
}

// UPI implements the Payment interface.
type UPI struct {
	vpa string
}

func (u UPI) Pay(amount float32) string {
	return fmt.Sprintf("Paid %.2f using UPI (%s)", amount, u.vpa)
}

// ProcessPayment works with any type that satisfies the Payment interface.
// This is polymorphism: the same function handles different concrete types.
func ProcessPayment(p Payment, amount float32) {
	fmt.Println(p.Pay(amount))
}

func main() {
	fmt.Println("<== Interfaces in Golang ==>")

	creditCard := CreditCard{number: "1234-5678-9012", holder: "Chirag"}
	paypal := PayPal{email: "chirag@example.com"}
	upi := UPI{vpa: "chirag@upi"}

	// Each concrete type can be used where the Payment interface is expected.
	ProcessPayment(creditCard, 1200.50)
	ProcessPayment(paypal, 750.00)
	ProcessPayment(upi, 320.75)

	// A slice of the interface type holds different concrete values polymorphically.
	payments := []Payment{
		CreditCard{number: "3456-7890-1234", holder: "Adele"},
		PayPal{email: "adele@example.com"},
		UPI{vpa: "adele@upi"},
	}

	fmt.Println("\nProcessing multiple payments polymorphically:")
	for _, p := range payments {
		ProcessPayment(p, 100.00)
	}

	// Type assertion: retrieve the underlying concrete value from an interface.
	var p Payment = UPI{vpa: "test@upi"}
	if upi, ok := p.(UPI); ok {
		fmt.Printf("\nType assertion succeeded: UPI VPA = %s\n", upi.vpa)
	}

	// Type switch: handle multiple possible concrete types.
	describe := func(p Payment) {
		switch v := p.(type) {
		case CreditCard:
			fmt.Printf("CreditCard holder: %s\n", v.holder)
		case PayPal:
			fmt.Printf("PayPal email: %s\n", v.email)
		case UPI:
			fmt.Printf("UPI VPA: %s\n", v.vpa)
		default:
			fmt.Println("Unknown payment type")
		}
	}

	describe(creditCard)
	describe(paypal)
	describe(upi)
}
