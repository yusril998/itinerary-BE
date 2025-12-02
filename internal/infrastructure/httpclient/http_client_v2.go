// package httpclient

// import (
// 	"net"
// 	"net/http"
// 	"time"

// 	"github.com/go-resty/resty/v2"
// )

// type ClientV2 struct {
// 	resty *resty.Client
// }

// func NewClientV2(baseURL string, headers map[string]string) *ClientV2 {
// 	// Custom transport — ini yang menghindari timeout reading body
// 	transport := &http.Transport{
// 		Proxy: http.ProxyFromEnvironment,
// 		DialContext: (&net.Dialer{
// 			Timeout:   30 * time.Second, // timeout membuka koneksi
// 			KeepAlive: 30 * time.Second,
// 		}).DialContext,
// 		ForceAttemptHTTP2:     true,
// 		MaxIdleConns:          100,
// 		IdleConnTimeout:       90 * time.Second, // timeout idle
// 		TLSHandshakeTimeout:   10 * time.Second,
// 		ExpectContinueTimeout: 1 * time.Second,
// 	}

// 	c := resty.New().
// 		SetBaseURL(baseURL).
// 		SetTransport(transport).     // <== ini kunci
// 		SetTimeout(3 * time.Minute). // timeout total request
// 		EnableTrace()

// 	for k, v := range headers {
// 		c.SetHeader(k, v)
// 	}

// 	return &ClientV2{resty: c}
// }

// func (c *ClientV2) R() *resty.Request {
// 	return c.resty.R()
// }

package httpclient

import (
	"time"

	"github.com/go-resty/resty/v2"
)

type ClientV2 struct {
	resty *resty.Client
}

func NewClientV2(baseURL string, headers map[string]string) *ClientV2 {
	c := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(120 * time.Second).EnableTrace()
	// SetTimeout(3 * time.Minute)

	for k, v := range headers {
		c.SetHeader(k, v)
	}
	return &ClientV2{resty: c}
}

func (c *ClientV2) R() *resty.Request {
	return c.resty.R()
}
