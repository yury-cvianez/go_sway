package machine

import "fmt"

type TicketMachine struct {
	dispenser TicketDispenser
}

func (m *TicketMachine) Chosen(proxysAvailables int) int64 {

	serverIndex := m.dispenser.GerPassword(int64(proxysAvailables))

	fmt.Printf("\nChosen Id Server: %d", serverIndex)

	return serverIndex
}
