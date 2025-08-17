// Control access to another object.
// Use: Caching, rate-limiting, security checks.
package patterns

import "fmt"

type Service interface {
	Request()
}

type RealService struct {
}

func (rs RealService) Request() {
	fmt.Println("Real Service Request")
}

type ProxyService struct {
	RealService RealService
}

func (ps ProxyService) Request() {
	fmt.Println("Checking permissions...")
	ps.RealService.Request()
}
