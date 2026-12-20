package backends

import (
	"net/url"
	"sync/atomic"
)

type Proxies struct {
	Name string
	Url  url.URL
}

type ProxiesList []Proxies

var ProxiesPointer atomic.Pointer[ProxiesList]

func GetProxiesList() ProxiesList {

	var proxies ProxiesList
	proxiesPtr := ProxiesPointer.Load()

	if proxiesPtr != nil {
		proxies = append(proxies, (*proxiesPtr)...)
		return proxies
	}

	return proxies
}
