package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	installer "github.com/shady-labs/downbad-agent"
)

func init() { agentVersion = installer.Version() }

// Control traffic is separate from metrics. The service never needs write
// access to the installed binaries or permission to change its supervisor.
type policy struct {
	Automatic  bool   `json:"automatic"`
	Pin        string `json:"pin"`
	WindowUTC  string `json:"windowUTC"`
	CheckID    int64  `json:"checkId"`
	Version    string `json:"version"`
	ReportedAt int64  `json:"reportedAt"`
}

type updateState struct {
	Managed   bool   `json:"managed"`
	Kind      string `json:"kind"`
	State     string `json:"state"`
	Latest    string `json:"latest,omitempty"`
	CheckedAt int64  `json:"checkedAt,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
	CheckID   int64  `json:"checkId,omitempty"`
}

var reportToken = regexp.MustCompile(`^ova_[A-Za-z0-9_-]{43}$`)

func validOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Hostname() != "" && u.User == nil && origin == u.Scheme+"://"+u.Host &&
		(u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")))
}

func lifecycleRequest(origin, token string, state *updateState) (policy, error) {
	var p policy
	origin = strings.TrimSuffix(origin, "/")
	if !validOrigin(origin) || !reportToken.MatchString(token) {
		return p, errors.New("invalid agent configuration")
	}
	method := http.MethodGet
	var body io.Reader
	if state != nil {
		method = http.MethodPost
		data, err := json.Marshal(state)
		if err != nil {
			return p, err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, origin+"/v1/agent/updates", body)
	if err != nil {
		return p, errors.New("invalid update endpoint")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if state != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := reportingClient(10 * time.Second).Do(req)
	if err != nil {
		return p, errors.New("update settings unavailable")
	}
	defer res.Body.Close()
	if state != nil && res.StatusCode == 204 {
		return p, nil
	}
	if state != nil || res.StatusCode != 200 {
		return p, fmt.Errorf("update settings unavailable (HTTP %d)", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	var required struct {
		Automatic  *bool   `json:"automatic"`
		Pin        *string `json:"pin"`
		Window     *string `json:"windowUTC"`
		CheckID    *int64  `json:"checkId"`
		Version    *string `json:"version"`
		ReportedAt *int64  `json:"reportedAt"`
	}
	if err != nil || len(data) > 4096 || json.Unmarshal(data, &required) != nil || required.Automatic == nil ||
		required.Pin == nil || required.Window == nil || required.CheckID == nil || required.Version == nil || required.ReportedAt == nil {
		return policy{}, errors.New("invalid update settings")
	}
	p = policy{Automatic: *required.Automatic, Pin: *required.Pin, WindowUTC: *required.Window,
		CheckID: *required.CheckID, Version: *required.Version, ReportedAt: *required.ReportedAt}
	if p.CheckID < 0 || p.ReportedAt < 0 || (p.Pin != "" && !validTag(p.Pin)) || (p.Version != "" && !validTag(p.Version)) || !validWindowUTC(p.WindowUTC) {
		return policy{}, errors.New("invalid update settings")
	}
	return p, nil
}

func validWindowUTC(window string) bool {
	if window == "" {
		return true
	}
	start, end, ok := strings.Cut(window, "-")
	if !ok || len(start) != 5 || len(end) != 5 || start == end {
		return false
	}
	from, a := time.Parse("15:04", start)
	until, b := time.Parse("15:04", end)
	return a == nil && b == nil && (until.Sub(from)+24*time.Hour)%(24*time.Hour) >= 5*time.Minute
}
func lifecyclePolicy(origin, token string) (policy, error) {
	return lifecycleRequest(origin, token, nil)
}
func lifecycleState(origin, token string, s updateState) error {
	_, err := lifecycleRequest(origin, token, &s)
	return err
}

func setupUpdates() {
	if os.Getenv("DOWNBAD_AUTO_UPDATE") == "0" {
		fmt.Println("Automatic updates disabled locally.")
		return
	}
	if lifecycleCommand == nil || lifecycleCommand([]string{"setup"}) != nil {
		fmt.Println("Monitoring is installed. Automatic updates could not be scheduled. Use Enable updates in Infrastructure.")
		return
	}
	fmt.Println("Stable updates scheduled. Manage automatic updates in Infrastructure.")
}
