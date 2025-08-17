package main

import (
	"fmt"
	"go-practice-project/patterns"
)

//Trick to remember the patterns
// "Some Funny Brave Adventurers Decorate Old Strong Palaces, Providing Weapons, Prototype Facades, Chained States & Templates."
// S F B A D O S P P W P F C S T
// Some → Singleton
// Funny → Factory
// Brave → Builder
// Adventurers → Adapter
// Decorate → Decorator
// Old → Observer
// Strong → Strategy
// Palaces → Proxy
// Providing → Pipeline
// Weapons → Worker Pool
// Prototype → Prototype.
// Facades → facade
// Chained → Chain of Responsibility.
// States → state.
// Templates → Template Method.

func main() {

	//1. singleton pattern
	config := patterns.GetConfig()
	fmt.Printf("application config %v", config)

	//2. factory pattern
	shape := patterns.ShapeFactory("circle")
	shape.Draw()

	//3. builder pattern
	burger := (&patterns.BuildBurger{}).Size(6).Cheese(true).Build()
	fmt.Println("burger", burger)

	//4. strategy pattern
	var ps patterns.PaymentStrategy
	ps = patterns.Cash{}
	ps.Pay(100)
	ps = patterns.Card{}
	ps.Pay(200)

	//5. Observer(pub-sub)
	p := &patterns.Publisher{}
	p.Subscribe(patterns.EmailNotifier{})
	p.Subscribe(patterns.SMSNotifier{})
	p.Notify("Order shipped!")

	//6. Decorator pattern
	var pt patterns.Printer
	pt = patterns.SimplePrinter{}
	pt = patterns.FancyPrinter{Printer: pt}
	pt.Print()

	//7. Adaptor pattern
	old := patterns.MyPrinter{}
	adaptor := patterns.PrinterAdaptor{OldPrinter: old}
	adaptor.Print("Hello")

	//8. Proxy pattern
	rs := patterns.RealService{}
	proxy := patterns.ProxyService{RealService: rs}
	proxy.Request()

	//9. Pipeline pattern
	nums := patterns.Generate(1, 2, 3, 4, 5, 6)
	squaredNums := patterns.GenerateSquaredNum(nums)
	for sqn := range squaredNums {
		fmt.Println(sqn)
	}

	//10 worker pool pattern
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	// Start 3 workers
	for w := 1; w <= 3; w++ {
		go patterns.Worker(w, jobs, results)
	}
	// Send 5 jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	// Collect results
	for r := 1; r <= 5; r++ {
		fmt.Println("Result: ", <-results)
	}

	//11. Prototype pattern
	doc1 := patterns.Document{Text: "Original"}
	doc2 := doc1.Clone() // new copy
	fmt.Println("doc1: ", doc1)
	fmt.Println("doc2: ", doc2)

	//12. Facade pattern
	comp := &patterns.Computer{}
	comp.Start() // hides complexity

	//13. cor pattern
	//final handler
	final := func(req string) string {
		return "Request processed: " + req
	}
	// Chain: Logger → Auth → Final
	handler := patterns.Logger(patterns.Auth(final))
	fmt.Println(handler("Success call"))
	fmt.Println(handler("forbidden"))

	//14. state pattern
	d := &patterns.Device{}
	d.SetState(patterns.On{})
	d.Request() // ON

	d.SetState(patterns.Off{})
	d.Request() //OFF

	//15. Template Method pattern
	base := patterns.Base{}
	base.Run(patterns.CleanTask{}) // Run with specific task
}
