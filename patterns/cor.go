//cor==> chain of responsibility
//Pass request along a chain of handlers.
//Use: HTTP middleware (net/http in Go works like this).

package patterns

import "fmt"

// Handler type
type Handler func(string) string

// Middleware functions

func Auth(next Handler) Handler {
	return func(req string) string {
		if req == "forbidden" {
			return "Access Denied"
		}
		return next(req)
	}
}

func Logger(next Handler) Handler {
	return func(req string) string {
		fmt.Println("Logging: ", req)
		return next(req)
	}
}
