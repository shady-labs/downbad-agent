package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInterfaceOptIn(t *testing.T) {
	dir := t.TempDir()
	if v := readInterfaces(dir); v.invalid || len(v.selected) != 0 {
		t.Fatal("missing file must opt out")
	}
	p := filepath.Join(dir, "interfaces")
	if err := os.WriteFile(p, []byte("1 1Gbps fixture-nic\n8 - Ethernet 2\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	v := readInterfaces(dir)
	if v.invalid || len(v.selected) != 2 || v.selected[0].capacity != 1e9 || v.selected[1].name != "Ethernet 2" || v.selected[1].capacity != 0 {
		t.Fatal(v)
	}
	ok := parseInterfaces("# sample\n1 5bps e1\n2 7Kbps e2\n3 100Mbps e3\n4 1000Tbps e4\n5 1Gbps e5\n6 - e6\n7 - e7\n8 - e8")
	if ok.invalid || len(ok.selected) != 8 || ok.selected[0].capacity != 5 || ok.selected[1].capacity != 7000 || ok.selected[2].capacity != 1e8 || ok.selected[3].capacity != maxBps {
		t.Fatal(ok)
	}
	for _, bad := range []string{"1 - a\n1 - b", "1 - a\n2 - a", "0 - e", "9 - e", "1 0bps e", "1 1 e", "1 1MBps e", "1 1.5Gbps e", "1 +1Mbps e", "1 1001Tbps e", "1 1000000000000001bps e", "1 1Gbps", "1 - a\x00b", "1 - a\xff", strings.Repeat("#", 4097)} {
		if v := parseInterfaces(bad); !v.invalid || len(v.selected) > 0 {
			t.Error("invalid configuration accepted")
		}
	}
}

func TestSelectedInterfaceCounters(t *testing.T) {
	now := time.Unix(100, 0)
	old := parseInterfaces("1 5Mbps private-name\n2 - ethernet")
	next := parseInterfaces("2 - ethernet\n1 5Mbps private-name")
	for _, s := range []networkSnapshot{old, next} {
		for i := range s.selected {
			s.selected[i].index = s.selected[i].slot
			s.selected[i].hardware = "secret-hardware"
		}
		s.add("private-name", 1000, 500)
		s.add("ethernet", 30, 20)
		s.add("unselected", 1000000, 200000)
	}
	next.add("private-name", 2500, 500)
	data := next.delta(old, now, now.Add(2*time.Second))
	raw, _ := json.Marshal(data)
	if string(raw) != `[{"slot":2,"state":"ok","rxBps":0,"txBps":0},{"slot":1,"state":"ok","rxBps":6000,"txBps":0,"capacityBps":5000000}]` {
		t.Fatal(string(raw))
	}
	if len((networkSnapshot{}).delta(old, now, now.Add(time.Second))) != 0 {
		t.Fatal("opt-out retained prior slots")
	}
	oldNIC := old.selected[0]
	nextNIC := next.selected[1]
	for _, tc := range []struct {
		state   string
		change  func(*localInterface)
		seconds int
	}{
		{"missing", func(n *localInterface) { n.index = 0 }, 1},
		{"unavailable", func(n *localInterface) { n.index = -1 }, 1},
		{"unavailable", func(n *localInterface) { n.seen = false }, 1},
		{"unavailable", func(n *localInterface) { n.tx = ^uint64(0) }, 1},
		{"unavailable", nil, 0}, {"unavailable", nil, 61},
		{"reset", func(n *localInterface) { n.rx = 5 }, 1},
		{"reset", func(n *localInterface) { n.tx-- }, 1},
		{"reset", func(n *localInterface) { n.index++ }, 1},
		{"reset", func(n *localInterface) { n.hardware = "replaced" }, 1},
		{"reset", func(n *localInterface) { n.name = "renamed" }, 1},
		{"reset", func(n *localInterface) { n.capacity = 0 }, 1},
	} {
		n := nextNIC
		if tc.change != nil {
			tc.change(&n)
		}
		got := n.measure(oldNIC, time.Second*time.Duration(tc.seconds))
		if got.State != tc.state || got.RX != nil || got.TX != nil {
			t.Errorf("%s got %+v", tc.state, got)
		}
	}
	if r := nextNIC.measure(localInterface{}, time.Second); r.State != "warming" || r.RX != nil {
		t.Fatal(r)
	}
}

func TestReportNegotiation(t *testing.T) {
	var calls atomic.Int32
	steps := []struct {
		capability string
		status     int
		want       bool
	}{
		{"", 204, false}, {"", 204, false}, {"1", 204, false},
		{"1", 400, true}, {"1", 204, false}, {"", 204, true},
		{"2", 204, false}, {"1", 503, false}, {"1", 204, false}, {"1", 204, true},
	}
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		i := int(calls.Add(1)) - 1
		if i >= len(steps) {
			t.Error("unexpected retry")
			w.WriteHeader(503)
			return
		}
		step := steps[i]
		var body struct {
			Interfaces []interfaceReport
			RX, TX     int
			Services   map[string]any
		}
		if json.NewDecoder(req.Body).Decode(&body) != nil || body.RX != 10 || body.TX != 20 || body.Services["dockerComplete"] == nil || (len(body.Interfaces) == 1) != step.want {
			t.Errorf("attempt %d sent incorrect fields", i)
		}
		w.Header().Set("Pninefive-Interfaces", step.capability)
		if step.status == 400 {
			http.Error(w, `{"error":"Unsupported report field."}`, 400)
			return
		}
		w.WriteHeader(step.status)
	}))
	defer receiver.Close()
	var r sender
	s := sample{RX: 10, TX: 20, Services: collectServices(t.TempDir()), Interfaces: []interfaceReport{{Slot: 1, State: "missing"}}}
	for i, step := range steps {
		err := r.send(t.Context(), receiver.Client(), receiver.URL, "fixture", s)
		if (err == nil) != (step.status == 204) || calls.Load() != int32(i+1) || step.status == 400 && !errors.Is(err, errInterfacesUnsupported) {
			t.Fatalf("attempt %d failed: %v", i, err)
		}
	}
}

func TestRedactedDiagnostics(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := sample{Services: collectServices(t.TempDir())}
	s.Services.Checks = []serviceCheck{{Name: "secret", target: "secret"}}
	s.Services.Containers = []containerStatus{{Name: "secret"}}
	var d diagnostics
	var lines []string
	emit := func(warn bool, line string) {
		if strings.Contains(line, "secret") {
			t.Fatal("sensitive output")
		}
		lines = append(lines, line)
	}
	d.observe(now, s, false, nil, emit)
	d.observe(now.Add(time.Minute), s, false, nil, emit)
	s.Services.DockerIssue = "permission"
	s.Services.ChecksIssue = "secret"
	d.observe(now.Add(2*time.Minute), s, true, errors.New("secret"), emit)
	d.observe(now.Add(3*time.Minute), s, true, errors.New("secret"), emit)
	if len(lines) != 2 || !strings.Contains(lines[1], "version="+agentVersion+" last_success=2026-01-01T00:01:00Z report=collection docker=permission checks=unknown interfaces=invalid") {
		t.Fatal(lines)
	}
	d.observe(now.Add(4*time.Minute), s, false, reportRejection(401), emit)
	d.observe(now.Add(5*time.Minute), s, false, errConnection, emit)
	d.observe(now.Add(6*time.Minute), s, false, nil, emit)
	if len(lines) != 5 || !strings.Contains(lines[2], "report=http_401") || !strings.Contains(lines[3], "report=connection") || !strings.Contains(lines[4], "last_success=2026-01-01T00:06:00Z report=ok") {
		t.Fatal(lines)
	}
}

func TestDiagnosticPrioritizesInterfaceFault(t *testing.T) {
	for _, state := range []string{"missing", "unavailable", "reset"} {
		s := sample{Services: collectServices(t.TempDir()), Interfaces: []interfaceReport{
			{Slot: 1, State: "warming"}, {Slot: 2, State: "ok"}, {Slot: 3, State: state},
		}}
		var d diagnostics
		var warned bool
		d.observe(time.Now(), s, false, nil, func(warn bool, line string) { warned = warn && strings.Contains(line, "interfaces="+state) })
		if !warned {
			t.Errorf("warming slot hid %s", state)
		}
	}
}
