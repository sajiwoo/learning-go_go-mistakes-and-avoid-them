package pointer

import (
	"fmt"
	"time"
)

type Counter struct {
	total       int
	lastUpdated time.Time
}

func (c *Counter) Increment() {
	c.total++
	c.lastUpdated = time.Now()
}

func (c Counter) TryIncrement() {
	c.total++
}

func (c Counter) ToString() string {
	return fmt.Sprintf("Total : %d, lastUpdated : %v", c.total, c.lastUpdated)
}

func PocReceiver() {
	// looks unfamiliar ? yeah, this should be null / undefined / anything that 'empty', but in go they initialize with their 'zero' values -> read more here
	var c Counter
	fmt.Println(c.ToString())

	// calling c.Increment() will affect the c variable, because of the c variable is local variable (live in the stack), since it's live in the stack the compiler know where exactly the address of c variable is
	fmt.Println(c.ToString())

	tryToCallReceiverPointerFromValueType(c)
	fmt.Println(c.ToString())
}

// this will not affect because of the value is a copy of c variable
func tryToCallReceiverPointerFromValueType(c Counter) {
	c.Increment()
}
