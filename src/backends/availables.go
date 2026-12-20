package backends

import (
	"net/url"
	"sync/atomic"
)

type ProxyHealth string

const (
	Healthy   ProxyHealth = "healthy"
	Unhealthy ProxyHealth = "unhealthy"
)

type ProxiesAvailable struct {
	Name  string
	Url   url.URL
	State ProxyHealth
}

type ProxiesAvailableList []ProxiesAvailable

var ProxiesAvailablePointer atomic.Pointer[ProxiesAvailableList]

func GetProxiesAvailableList() ProxiesAvailableList {

	var proxies ProxiesAvailableList
	proxiesPtr := ProxiesAvailablePointer.Load()

	if proxiesPtr != nil {
		proxies = append(proxies, (*proxiesPtr)...)
		return proxies
	}

	return proxies
}
