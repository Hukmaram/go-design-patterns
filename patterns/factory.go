// creates objects without exposing the creation logic
// Use: Create different services (e.g., MySQL, Postgres) with one function.

package patterns

import "fmt"

type Shape interface {
	Draw()
}

type Circle struct {
}

func (c Circle) Draw() {
	fmt.Println("Drawing the circle")
}

type Square struct {
}

func (s Square) Draw() {
	fmt.Println("Drawing square")
}

func ShapeFactory(shapeType string) Shape {
	if shapeType == "circle" {
		return Circle{}
	}
	return Square{}
}
