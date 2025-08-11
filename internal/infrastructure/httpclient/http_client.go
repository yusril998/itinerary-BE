package httpclient

import (
	"encoding/json"
	"io"
	"net/http"
)

type HttpClient struct {
	baseURL string
	Client  http.Client
}

func New(baseURL string, headers map[string]string) *HttpClient {
	return &HttpClient{
		Client:  http.Client{},
		baseURL: baseURL,
	}
}

func (http *HttpClient) GetAndUnmarshal(url string, v interface{}) error {
	var res, err = http.Client.Get(http.baseURL + url)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, v)
	if err != nil {
		return err
	}
	return nil
}
