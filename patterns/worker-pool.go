//Many workers share tasks from a queue.
//Use: Handle high loads without too many goroutines.
//A worker pool allows multiple workers (goroutines) to process tasks from a shared queue (channel). This makes the system efficient and scalable.

package patterns

import (
	"fmt"
	"time"
)

func Worker(id int, jobs <-chan int, result chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d started job %d\n", id, job)
		time.Sleep(time.Second)
		fmt.Printf("Worker %d finished job %d\n", id, job)
		result <- job * 2
	}
}
