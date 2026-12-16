package choice

import (
	"sync"
	"sync/atomic"

	"golang.org/x/telemetry/counter"
)

type ControlRequest struct {
	Count atomic.Int64
}

type TicketDispenser struct {
	ticket int64
}

func countRequestAtomic() int64 {

	var count ControlRequest

	wg := sync.WaitGroup()
	counter.Add(1)

}
