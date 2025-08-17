//Add features without changing original code
//Use: Logging, caching, authentication wrappers.

package patterns

import "fmt"

type Printer interface {
	Print()
}

type SimplePrinter struct {
}

func (s SimplePrinter) Print() {
	fmt.Println("Simple Printer")
}

type FancyPrinter struct {
	Printer Printer
}

func (f FancyPrinter) Print() {
	fmt.Println("Fancy Printer addon")
	f.Printer.Print()
}
