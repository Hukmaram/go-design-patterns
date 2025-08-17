//Choose an algorithm at runtime
//Use: Retry policies, sorting methods, payment methods.

package patterns

import "fmt"

type PaymentStrategy interface {
	Pay(amount int)
}

type Cash struct{}

func (c Cash) Pay(amount int) {
	fmt.Printf("Pay with cash: %v", amount)
}

type Card struct{}

func (c Card) Pay(amount int) {
	fmt.Printf("Pay with card: %v", amount)
}
