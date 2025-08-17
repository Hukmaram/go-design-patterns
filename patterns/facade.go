//Provide a simple interface to a complex subsystem.
//Use: Expose simplified API, hide internal details

package patterns

import "fmt"

//subsystems
type CPU struct {
}

func (c *CPU) Start() {
	fmt.Println("CPU started")
}

type Memory struct {
}

func (m *Memory) Load() {
	fmt.Println("Memory loaded")
}

// Facade

type Computer struct {
	cpu    CPU
	memory Memory
}

func (c *Computer) Start() {
	c.cpu.Start()
	c.memory.Load()
	fmt.Println("Computer ready to use")
}
