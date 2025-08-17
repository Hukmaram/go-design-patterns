//Make one type look like another.
//Use: Switching from Mongo to Postgres without changing core code.

package patterns

import "fmt"

type OldPrinter interface {
	PrintOld(msg string)
}

type NewPrinter interface {
	Print(msg string)
}

type MyPrinter struct {
}

func (m MyPrinter) PrintOld(msg string) {
	fmt.Println("Old:", msg)
}

//Adaptor
type PrinterAdaptor struct {
	OldPrinter OldPrinter
}

func (p PrinterAdaptor) Print(msg string) {
	p.OldPrinter.PrintOld(msg)
}
