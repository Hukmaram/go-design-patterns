//One event triggers many listeners.
//Use: Event-driven systems, microservices.

package patterns

import "fmt"

type Observer interface {
	Update(data string)
}

type EmailNotifier struct {
}

func (e EmailNotifier) Update(data string) {
	fmt.Println("Email: ", data)
}

type SMSNotifier struct {
}

func (s SMSNotifier) Update(data string) {
	fmt.Println("SMS: ", data)
}

type Publisher struct {
	subs []Observer
}

func (p *Publisher) Subscribe(o Observer) {
	p.subs = append(p.subs, o)
}

func (p *Publisher) Notify(data string) {
	for _, sub := range p.subs {
		sub.Update(data)
	}
}
