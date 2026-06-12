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

func (c Counter) ToString() string {
	return fmt.Sprintf("Total : %d, lastUpdated : %v", c.total, c.lastUpdated)
}

func PocReceiver() {
	// looks unfamiliar ? yeah, this should be null / undefined / anything that 'empty', but in go they initialize with their 'zero' values -> read more here
	var c Counter
	fmt.Println(c.ToString())

	c.Increment()
	fmt.Println(c.ToString())
}
