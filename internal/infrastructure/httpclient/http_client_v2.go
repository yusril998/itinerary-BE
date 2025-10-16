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
		SetTimeout(90 * time.Second)
		// SetTimeout(3 * time.Minute)

	for k, v := range headers {
		c.SetHeader(k, v)
	}
	return &ClientV2{resty: c}
}

func (c *ClientV2) R() *resty.Request {
	return c.resty.R()
}
