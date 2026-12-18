package backends

import (
	"net/url"
	"sync/atomic"
)

type ProxyState string

const (
	Pending ProxyState = "pending"
	Dead    ProxyState = "dead"
	Alive   ProxyState = "alive"
)

type Proxies struct {
	Name   string
	Url    url.URL
	Status ProxyState
}

type ListProxies []Proxies

var ProxysPointer atomic.Pointer[ListProxies]
