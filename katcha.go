package katcha

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"time"
)

const defaultTimeout = 5 * time.Second

type Website struct {
	SiteKey   string
	SecretKey string

	client    *http.Client
	verifyUrl string
}

type verifyReq struct {
	SiteKey   string `json:"site_key"`
	SecretKey string `json:"secret_key"`
	Response  string `json:"challenge_id"`
}

// VerifyResp represents verify API response
// error codes are available in https://docs.katcha.eu
type VerifyResp struct {
	Success     bool     `json:"success"`
	ChallengeTS string   `json:"challenge_ts,omitempty"`
	Hostname    string   `json:"hostname,omitempty"`
	ErrorCodes  []string `json:"error-codes,omitempty"`
}

// NewWebsite creates a new Website
func NewWebsite(siteKey, secretKey string) *Website {
	return &Website{
		SiteKey:   siteKey,
		SecretKey: secretKey,
		client: &http.Client{Timeout: defaultTimeout, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		verifyUrl: os.Getenv("KATCHA_VERIFY_URL"),
	}
}

func (w *Website) SetVerifyUrl(url string) {
	w.verifyUrl = url
}

func (w *Website) SetTimeout(timeout time.Duration) {
	w.client.Timeout = timeout
}

// Verify calls katcha verify API and returns result.
//
// if an error occurs while sending or receiving the request, returns error.
// server side errors are available in VerifyResp.ErrorCodes.
func (w *Website) Verify(response string) (VerifyResp, error) {
	endpoint, err := url.Parse(w.verifyUrl)
	if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil {
		return VerifyResp{}, fmt.Errorf("configure KATCHA_VERIFY_URL with a full HTTPS verification URL")
	}
	if response == "" || w.SiteKey == "" || w.SecretKey == "" {
		return VerifyResp{}, fmt.Errorf("challenge token and credentials are required")
	}
	data := &verifyReq{
		SiteKey:   w.SiteKey,
		SecretKey: w.SecretKey,
		Response:  response,
	}
	var resp VerifyResp
	err = w.sendRequest(http.MethodPost, w.verifyUrl, data, &resp)
	return resp, err
}

// sendRequest sends http request to 'url' and fill 'resp' by response body
func (w *Website) sendRequest(method, url string, data, resp interface{}) error {
	bin, err := json.Marshal(data)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, url, bytes.NewBuffer(bin))
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/json")
	res, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = res.Body.Close()
	}()
	bin, err = ioutil.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("verification returned %s", res.Status)
	}
	if err = json.Unmarshal(bin, resp); err != nil {
		return err
	}
	return nil
}
