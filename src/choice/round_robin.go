package choice

import (
	"sync/atomic"
)

type TicketDispenser struct {
	ticket int64
	count  atomic.Int64 // count of requests
}

func (t *TicketDispenser) GerPassword(nservers int64) int64 {

	var serverPwd int64

	t.count.Add(1)

	crequest := t.count.Load()
	numberRequest := crequest - 1

	if numberRequest < nservers {
		serverPwd = (nservers * 0) + numberRequest
		return serverPwd
	}

	serverPwd = numberRequest - 1%nservers
	//serverPwd = numberRequest - int64(math.Round(float64(numberRequest/nservers)))*nservers

	return serverPwd

}
