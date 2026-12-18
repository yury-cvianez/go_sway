package machine

import (
	"sync/atomic"
)

type TicketDispenser struct {
	Ticket int64
	Count  atomic.Int64 // count of requests
}

func (t *TicketDispenser) GerPassword(nservers int64) int64 {

	var serverPwd int64

	crequest := t.Count.Add(1)
	numberRequest := crequest - 1

	if numberRequest < nservers {
		serverPwd = (nservers * 0) + numberRequest
		return serverPwd
	}

	serverPwd = numberRequest % nservers
	//serverPwd = numberRequest - int64(math.Round(float64(numberRequest/nservers)))*nservers

	return serverPwd

}
