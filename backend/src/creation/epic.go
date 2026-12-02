package creation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	epicBasic      = "Basic M2Y2OWU1NmM3NjQ5NDkyYzhjYzI5ZjFhZjA4YThhMTI6YjUxZWU5Y2IxMjIzNGY1MGE2OWVmYTY3ZWY1MzgxMmU="
	epicOAuth      = "https://account-public-service-prod.ol.epicgames.com/account/api/oauth/token"
	epicDeviceAuth = "https://account-public-service-prod03.ol.epicgames.com/account/api/public/account/%s/deviceAuth"
	epicMCP        = "https://fngw-mcp-gc-livefn.ol.epicgames.com/fortnite/api/game/v2/profile"
	EpicAuthLink   = "https://www.epicgames.com/id/api/redirect?clientId=3f69e56c7649492c8cc29f1af08a8a12&responseType=code"
)

type EpicClient struct {
	Bearer    string
	AccountID string
	Username  string
	http      *http.Client
}

func NewEpicClient() *EpicClient { return &EpicClient{http: &http.Client{Timeout: 20 * time.Second}} }

func (e *EpicClient) do(method, u, auth, contentType string, body io.Reader) (map[string]any, error) {
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", auth)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := e.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Request Error: %w", err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("Request Error: Fetch Failed: %s %s", res.Status, string(data))
	}
	out := map[string]any{}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (e *EpicClient) token(form url.Values) (map[string]any, error) {
	return e.do(http.MethodPost, epicOAuth, epicBasic, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
}

func (e *EpicClient) Login(code string) error {
	auth, err := e.token(url.Values{"grant_type": {"authorization_code"}, "code": {code}})
	if err != nil {
		return fmt.Errorf("Error in login: %w", err)
	}
	access, _ := auth["access_token"].(string)
	accountID, _ := auth["account_id"].(string)
	if access == "" || accountID == "" {
		return errors.New("Error in login: missing access token")
	}
	device, err := e.do(http.MethodPost, fmt.Sprintf(epicDeviceAuth, accountID), "Bearer "+access, "", nil)
	if err != nil {
		return fmt.Errorf("Error in login: %w", err)
	}
	deviceID, _ := device["deviceId"].(string)
	secret, _ := device["secret"].(string)
	e.AccountID, _ = device["accountId"].(string)
	final, err := e.token(url.Values{
		"grant_type": {"device_auth"}, "device_id": {deviceID}, "secret": {secret}, "account_id": {e.AccountID},
	})
	if err != nil {
		return fmt.Errorf("Error in login: %w", err)
	}
	e.Username, _ = final["displayName"].(string)
	e.Bearer = "bearer " + fmt.Sprint(final["access_token"])
	return nil
}

func (e *EpicClient) queryProfile(profileID string) (map[string]any, error) {
	u := fmt.Sprintf("%s/%s/client/QueryProfile?profileId=%s", epicMCP, e.AccountID, profileID)
	res, err := e.do(http.MethodPost, u, e.Bearer, "application/json", strings.NewReader("{}"))
	if err != nil {
		return nil, err
	}
	changes, _ := res["profileChanges"].([]any)
	if len(changes) == 0 {
		return nil, errors.New("no profile changes")
	}
	first, _ := changes[0].(map[string]any)
	profile, _ := first["profile"].(map[string]any)
	return profile, nil
}

func (e *EpicClient) GetProfile() (athena, commonCore map[string]any, err error) {
	if athena, err = e.queryProfile("athena"); err != nil {
		return nil, nil, fmt.Errorf("Error fetching profiles: %w", err)
	}
	if commonCore, err = e.queryProfile("common_core"); err != nil {
		return nil, nil, fmt.Errorf("Error fetching profiles: %w", err)
	}
	return athena, commonCore, nil
}
