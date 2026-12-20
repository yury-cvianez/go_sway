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
	Name  string
	Url   url.URL
	State ProxyState
}

type ProxiesList []Proxies

var ProxiesPointer atomic.Pointer[ProxiesList]
var ProxiesAvailablePointer atomic.Pointer[ProxiesList]
