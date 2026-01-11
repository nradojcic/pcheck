package scan_test

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/nradojcic/pcheck/internal/scan"
)

func TestStateString(t *testing.T) {
	ps := scan.PortState{}
	if ps.Open.String() != "closed" {
		t.Errorf("Expected %q, got %q instead\n", "closed", ps.Open.String())
	}
	ps.Open = true
	if ps.Open.String() != "open" {
		t.Errorf("Expected %q, got %q instead\n", "open", ps.Open.String())
	}
}

func TestRunHostFound(t *testing.T) {
	testCases := []struct {
		name      string
		wantState string
	}{
		{"OpenPort", "open"},
		{"ClosedPort", "closed"},
	}

	host := "localhost"
	hl := &scan.HostsList{}
	hl.Add(host)

	ports := []int{}
	// Init ports, 1 open, 1 closed
	for _, tc := range testCases {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		_, portStr, err := net.SplitHostPort(ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.Atoi(portStr)
		if err != nil {
			t.Fatal(err)
		}
		ports = append(ports, port)
		if tc.name == "ClosedPort" {
			ln.Close()
		}
	}

	res := scan.Run(hl, ports, 1*time.Second, 100)

	if len(res) != 1 {
		t.Fatalf("Expected 1 results, got %d instead\n", len(res))
	}
	if res[0].Host != host {
		t.Errorf("Expected host %q, got %q instead\n", host, res[0].Host)
	}
	if res[0].NotFound {
		t.Errorf("Expected host %q to be found\n", host)
	}

	if len(res[0].PortStates) != 2 {
		t.Fatalf("Expected 2 port states, got %d instead\n", len(res[0].PortStates))
	}

	resultsMap := make(map[int]string)
	for _, ps := range res[0].PortStates {
		resultsMap[ps.Port] = ps.Open.String()
	}

	for i, tc := range testCases {
		port := ports[i]
		state, actualExists := resultsMap[port]

		if !actualExists {
			t.Errorf("Port %d was not found in the scan results", port)
			continue
		}

		if state != tc.wantState {
			t.Errorf("Expected port %d to be %s, but got %s", port, tc.wantState, state)
		}
	}
}

func TestRunHostNotFound(t *testing.T) {
	host := "389.389.389.389"
	hl := &scan.HostsList{}
	hl.Add(host)

	got := scan.Run(hl, []int{}, 1*time.Second, 100)

	if len(got) != 1 {
		t.Fatalf("Expected 1 results, got %d instead\n", len(got))
	}
	if got[0].Host != host {
		t.Errorf("Expected host %q, got %q instead\n", host, got[0].Host)
	}
	if !got[0].NotFound {
		t.Errorf("Expected host %q NOT to be found\n", host)
	}
	if len(got[0].PortStates) != 0 {
		t.Fatalf("Expected 0 port states, got %d instead\n", len(got[0].PortStates))
	}
}
