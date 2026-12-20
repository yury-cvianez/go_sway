package checker

import (
	"fmt"
	"go_away/src/backends"
	"net/url"
	"slices"
	"sync/atomic"
)

type ProxiesBlock struct {
	Url   url.URL
	State backends.ProxyState
}

type BlockList []ProxiesBlock

var ProxiesBlockPointer atomic.Pointer[BlockList]

var NoBlock = []backends.ProxyState{backends.Alive}

func SignBlocks() BlockList {

	var blocks BlockList

	blocksPtr := ProxiesBlockPointer.Load()
	if blocksPtr != nil {
		blocks = append(blocks, (*blocksPtr)...)
	}

	return blocks
}

func SetBlocks(url url.URL, state backends.ProxyState, blocks BlockList) {

	// remove became active
	if state == backends.Alive {
		blocks = slices.DeleteFunc(blocks, func(b ProxiesBlock) bool {
			return b.Url.String() == url.String() && b.State != backends.Alive
		})
	}

	// add if not healthy avoid duplicates
	if !slices.Contains(NoBlock, state) {
		exists := slices.ContainsFunc(blocks, func(b ProxiesBlock) bool {
			return b.Url.String() == url.String()
		})

		if !exists {
			blocks = append(blocks, ProxiesBlock{
				Url:   url,
				State: state,
			})
		}
	}

	// update block list
	ProxiesBlockPointer.Store(&blocks)

	fmt.Printf("Proxies Block : %v\n", blocks)
}
