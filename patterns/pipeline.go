// Process data in stages with channels.
// Use: Streaming logs, ETL, data processing.
//A pipeline lets you process data through multiple stages, one after another, using channels to pass results between stages.

package patterns

func Generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, num := range nums {
			out <- num
		}
		close(out)
	}()
	return out
}

func GenerateSquaredNum(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)

	}()
	return out
}
