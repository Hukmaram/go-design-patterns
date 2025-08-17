//Object behavior changes based on internal state
//Use: Workflow engines, toggles, FSMs (games, IoT).

package patterns

import "fmt"

type State interface {
	Handle()
}

type On struct {
}

func (On) Handle() {
	fmt.Println("Device is ON")
}

type Off struct {
}

func (Off) Handle() {
	fmt.Println("Device is OFF")
}

type Device struct {
	state State
}

func (d *Device) SetState(s State) {
	d.state = s
}

func (d *Device) Request() {
	d.state.Handle()
}
