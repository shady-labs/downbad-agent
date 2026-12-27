package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	release "github.com/shady-labs/downbad-agent/internal/proberelease"
)

// Only installed service builds enable this channel. No job, URL from the
// coordinator, user token or redirect outside GitHub can select a binary.
var probeReleaseKey string

const (
	tagIndex       = "https://api.github.com/repos/shady-labs/downbad-agent/git/matching-refs/tags/probe-v"
	downloadBase   = "https://github.com/shady-labs/downbad-agent/releases/download/"
	activeManifest = "active-release"
	checkTime      = "release-check"
)

var errUpdate = errors.New("unverified probe update")

type updateFetch func(context.Context, string, int64) ([]byte, error)

func releaseDial(ctx context.Context, network, address string) (net.Conn, error) {
	hostname, port, e := net.SplitHostPort(address)
	if e != nil || network != "tcp" || port != "443" || (hostname != "api.github.com" && hostname != "github.com" && hostname != "release-assets.githubusercontent.com") {
		return nil, errDestination
	}
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", hostname+".")
	if e != nil || len(ips) == 0 {
		return nil, errDestination
	}
	for _, ip := range ips {
		if !public(ip.Unmap()) {
			return nil, errDestination
		}
	}
	d := net.Dialer{Timeout: 8 * time.Second}
	var c net.Conn
	for _, ip := range ips {
		c, e = d.DialContext(ctx, "tcp", netip.AddrPortFrom(ip.Unmap(), 443).String())
		if e == nil {
			break
		}
	}
	if e != nil {
		return nil, e
	}
	return c, nil
}

func fetchUpdate(ctx context.Context, target string, limit int64) ([]byte, error) {
	tr := &http.Transport{DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 32768,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, DialContext: releaseDial}
	c := http.Client{Transport: tr, Timeout: time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) != 1 || via[0].URL.Host != "github.com" || r.URL.Scheme != "https" || r.URL.Host != "release-assets.githubusercontent.com" || r.URL.User != nil {
			return errDestination
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", target, nil)
	if e != nil {
		return nil, errUpdate
	}
	req.Header.Set("User-Agent", "pninefive-probe-updater")
	resp, e := c.Do(req)
	if e != nil {
		return nil, errUpdate
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.ContentLength > limit {
		return nil, errUpdate
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if e != nil || len(data) == 0 || int64(len(data)) > limit {
		return nil, errUpdate
	}
	return data, nil
}

// Use one atomic marker across service restarts. Reserve the daily attempt
// before network I/O, including in the case of partial or failed downloads.
func saveUpdate(root *os.Root, name string, b []byte) error {
	tmp := "update-stage.tmp"
	_ = root.Remove(tmp)
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(tmp, name)
}

type probeBuild struct {
	tag, exe string
	manifest []byte
}

func enabled(root *os.Root) bool {
	_, err := root.Lstat("updates-disabled")
	return errors.Is(err, os.ErrNotExist)
}

func installed(root *os.Root, baseline, pin string) (probeBuild, error) {
	raw, e := root.ReadFile(activeManifest)
	if errors.Is(e, os.ErrNotExist) {
		return probeBuild{release.Current, baseline, nil}, nil
	}
	if e != nil {
		return probeBuild{}, errUpdate
	}
	tag, hash, e := release.Verify(pin, raw)
	if e != nil || !release.Newer(tag, release.Current) {
		return probeBuild{}, errUpdate
	}
	name := tag + ".exe"
	fi, e := root.Lstat(name)
	if e != nil || !fi.Mode().IsRegular() || fi.Size() > 12<<20 {
		return probeBuild{}, errUpdate
	}
	data, e := root.ReadFile(name)
	if e != nil || !release.Matches(hash, data) {
		return probeBuild{}, errUpdate
	}
	return probeBuild{tag, filepath.Join(root.Name(), name), raw}, nil
}

func stageProbe(ctx context.Context, root *os.Root, current, pin string, now time.Time, get updateFetch) (probeBuild, error) {
	var none probeBuild
	if pin == "" || !enabled(root) {
		return none, nil
	}
	old, e := root.ReadFile(checkTime)
	if e == nil {
		last, e := strconv.ParseInt(string(old), 10, 64)
		if e != nil || last <= 0 || now.Unix()-last < 86400 {
			return none, nil
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return none, e
	}
	if e = saveUpdate(root, checkTime, []byte(strconv.FormatInt(now.Unix(), 10))); e != nil {
		return none, e
	}
	data, e := get(ctx, tagIndex, (1<<20)-1024)
	if e != nil {
		return none, e
	}
	var refs []struct {
		Ref string `json:"ref"`
	}
	if json.Unmarshal(data, &refs) != nil {
		return none, errUpdate
	}
	best := current
	for _, ref := range refs {
		if tag, ok := strings.CutPrefix(ref.Ref, "refs/tags/"); ok && release.Newer(tag, best) {
			best = tag
		}
	}
	if best == current {
		return none, nil
	}
	base := downloadBase + best + "/"
	raw, e := get(ctx, base+release.Manifest, 1024)
	if e != nil {
		return none, e
	}
	tag, hash, e := release.Verify(pin, raw)
	if e != nil || tag != best || !enabled(root) {
		return none, errUpdate
	}
	body, e := get(ctx, base+release.Binary, 12<<20)
	if e != nil || !release.Matches(hash, body) || !enabled(root) {
		return none, errUpdate
	}
	if e = saveUpdate(root, tag+".exe", body); e != nil {
		return none, e
	}
	return probeBuild{tag, filepath.Join(root.Name(), tag+".exe"), raw}, nil
}
