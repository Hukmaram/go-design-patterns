// build object step by step
// Use: Configure servers, requests, or complex structs easily.
package patterns

type Burger struct {
	Size   int
	Cheese bool
}

type BuildBurger struct {
	size   int
	cheese bool
}

func (b *BuildBurger) Size(size int) *BuildBurger {
	b.size = size
	return b
}

func (b *BuildBurger) Cheese(cheese bool) *BuildBurger {
	b.cheese = cheese
	return b
}

func (b *BuildBurger) Build() Burger {
	return Burger{Size: b.size, Cheese: b.cheese}
}
