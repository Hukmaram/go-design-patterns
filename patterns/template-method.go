//Define skeleton of algorithm, let subclasses fill details
//Use: Reusable algorithm skeletons (ETL, report generation).

package patterns

import "fmt"

// Abstract algorithm
type Task interface {
	Execute() // step to be implemented
}

type Base struct {
}

func (b Base) Run(t Task) {
	fmt.Println("Start")
	t.Execute()
	fmt.Println("End")
}

type CleanTask struct{}

func (c CleanTask) Execute() {
	fmt.Println("Cleaning in progress...")
}
