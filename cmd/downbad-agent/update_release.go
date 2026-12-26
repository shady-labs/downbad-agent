package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/shady-labs/downbad-agent/internal/agentrelease"
)

const (
	releaseRoot   = "https://github.com/shady-labs/downbad-agent/releases/"
	updateKey     = "NGtk7y4nPrziWr48Qk5ur/PPiY+gLv2p1xixeSMsLLs="
	maxAgentBytes = 64 << 20
)

func validTag(tag string) bool {
	if len(tag) > 32 || !agentrelease.Stable.MatchString(tag) {
		return false
	}
	for _, part := range strings.Split(tag[1:], ".") {
		if _, err := strconv.ParseUint(part, 10, 32); err != nil || len(part) > 6 {
			return false
		}
	}
	return true
}

// Both arguments must already be validated canonical stable release tags.
func newerTag(tag, prior string) bool {
	if !validTag(tag) || !validTag(prior) {
		return false
	}
	a, b := strings.Split(tag[1:], "."), strings.Split(prior[1:], ".")
	for i, part := range a {
		x, _ := strconv.ParseUint(part, 10, 32)
		y, _ := strconv.ParseUint(b[i], 10, 32)
		if x != y {
			return x > y
		}
	}
	return false
}

type signedRelease struct {
	tag  string
	sums agentrelease.Manifest
}

func assetRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > 3 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Host != "release-assets.githubusercontent.com" {
		return errors.New("unexpected agent download redirect")
	}
	return nil
}

// No host credentials, redirects to arbitrary origins, configurable trust key,
// or API-supplied code locations. Only a locally verified manifest is actionable.
func latestTag(ctx context.Context) (string, error) {
	client := reportingClient(15 * time.Second)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, releaseRoot+"latest", nil)
	res, err := client.Do(req)
	if err != nil {
		return "", errors.New("could not check stable agent release")
	}
	defer res.Body.Close()
	location, err := res.Location()
	if err == nil && res.StatusCode == http.StatusFound {
		tag := strings.TrimPrefix(location.String(), releaseRoot+"tag/")
		if validTag(tag) {
			return tag, nil
		}
	}
	return "", errors.New("no stable agent release found")
}

func readAsset(ctx context.Context, tag, name string, limit int64) ([]byte, error) {
	if !validTag(tag) || name == "" || url.PathEscape(name) != name {
		return nil, errors.New("invalid release asset")
	}
	client := &http.Client{Timeout: 90 * time.Second, CheckRedirect: assetRedirect}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, releaseRoot+"download/"+tag+"/"+name, nil)
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("release download failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength > limit {
		return nil, errors.New("release asset unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, errors.New("incomplete or oversized release asset")
	}
	return data, nil
}

func checkRelease(ctx context.Context, pin string) (signedRelease, error) {
	var r signedRelease
	tag := pin
	if tag == "" {
		var err error
		tag, err = latestTag(ctx)
		if err != nil {
			return r, err
		}
	}
	sums, err := readAsset(ctx, tag, "SHA256SUMS", 4096)
	if err != nil {
		return r, err
	}
	sig, err := readAsset(ctx, tag, "SHA256SUMS.sig", 256)
	if err != nil {
		return r, err
	}
	m, err := agentrelease.Verify(updateKey, tag, sums, string(sig))
	if err != nil {
		return r, err
	}
	return signedRelease{tag, m}, nil
}

func (r signedRelease) download(ctx context.Context) ([]byte, error) {
	name := agentrelease.Binary(runtime.GOOS, runtime.GOARCH)
	data, err := readAsset(ctx, r.tag, name, maxAgentBytes)
	if err != nil {
		return nil, err
	}
	if err = r.sums.Check(name, data); err != nil {
		return nil, err
	}
	return data, nil
}
