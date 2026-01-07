package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nradojcic/pcheck/internal/scan"
)

func setup(t *testing.T, hosts []string, initList bool) (string, func()) {
	// Create temp file
	tf, err := os.CreateTemp("", "pcheck")
	if err != nil {
		t.Fatal(err)
	}
	tf.Close()
	// Inititialize list if needed
	if initList {
		hl := &scan.HostsList{}
		for _, h := range hosts {
			hl.Add(h)
		}
		if err := hl.Save(tf.Name()); err != nil {
			t.Fatal(err)
		}
	}
	// Return temp file name and cleanup function
	return tf.Name(), func() {
		os.Remove(tf.Name())
	}
}

func TestHostActions(t *testing.T) {
	hosts := []string{
		"host1",
		"host2",
		"host3",
	}

	testCases := []struct {
		name           string
		args           []string
		want           string
		initList       bool
		actionFunction func(io.Writer, string, []string) error
	}{
		{
			name:           "AddAction",
			args:           hosts,
			want:           "Added host: host1\nAdded host: host2\nAdded host: host3\n",
			initList:       false,
			actionFunction: addAction,
		},
		{
			name:           "ListAction",
			want:           "host1\nhost2\nhost3\n",
			initList:       true,
			actionFunction: listAction,
		},
		{
			name:           "DeleteAction",
			args:           []string{"host1", "host2"},
			want:           "Deleted host: host1\nDeleted host: host2\n",
			initList:       true,
			actionFunction: deleteAction,
		},
	}

	for _, tc := range testCases {
		tc := tc // capture range variable
		t.Run(tc.name, func(t *testing.T) {
			// Setup Action test
			tf, cleanup := setup(t, hosts, tc.initList)
			defer cleanup()

			var out bytes.Buffer
			// Execute Action and capture output
			if err := tc.actionFunction(&out, tf, tc.args); err != nil {
				t.Fatalf("Expected no error, got %q\n", err)
			}
			// Test Actions output
			if out.String() != tc.want {
				t.Errorf("Expected output %q, got %q\n", tc.want, out.String())
			}
		})
	}
}

func TestIntegration(t *testing.T) {
	hosts := []string{
		"host1",
		"host2",
		"host3",
	}

	// Setup integration test
	tf, cleanup := setup(t, hosts, false)
	defer cleanup()

	delHost := "host2"
	hostsEnd := []string{
		"host1",
		"host3",
	}

	var out bytes.Buffer

	// Define expected output for all actions before scan
	wantPrefix := ""
	for _, v := range hosts {
		wantPrefix += fmt.Sprintf("Added host: %s\n", v)
	}
	wantPrefix += strings.Join(hosts, "\n")
	wantPrefix += "\n"
	wantPrefix += fmt.Sprintf("Deleted host: %s\n", delHost)
	wantPrefix += strings.Join(hostsEnd, "\n")
	wantPrefix += "\n"

	// Add hosts to the list
	if err := addAction(&out, tf, hosts); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}
	// List hosts
	if err := listAction(&out, tf, nil); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}
	// Delete host2
	if err := deleteAction(&out, tf, []string{delHost}); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}
	// List hosts after delete
	if err := listAction(&out, tf, nil); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}

	gotPrefix := out.String()

	// Scan hosts
	if err := scanAction(&out, tf, nil, "text", 1*time.Second, 100); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}

	// Test integration output
	fullOutput := out.String()
	if !strings.HasPrefix(fullOutput, wantPrefix) {
		t.Errorf("Expected output to start with %q, got %q", wantPrefix, gotPrefix)
	}

	scanOut := strings.TrimPrefix(fullOutput, wantPrefix)

	if !strings.Contains(scanOut, "pcheck scan started at") {
		t.Errorf("scan output should contain start message, got: %s", scanOut)
	}
	if !strings.Contains(scanOut, "host1 (down)") {
		t.Errorf("scan output should contain 'host1 (down)', got: %s", scanOut)
	}
	if !strings.Contains(scanOut, "host3 (down)") {
		t.Errorf("scan output should contain 'host3 (down)', got: %s", scanOut)
	}
	if strings.Count(scanOut, "Error: Host not found") != 2 {
		t.Errorf("scan output should contain 2 'Host not found' errors, got: %s", scanOut)
	}
}

func TestScanAction(t *testing.T) {
	hosts := []string{
		"localhost",
		"unknownhostoutthere",
	}

	// Setup scan test
	tf, cleanup := setup(t, hosts, true)
	defer cleanup()

	ports := []int{}
	// Init ports, 1 open, 1 closed
	for i := 0; i < 2; i++ {
		ln, err := net.Listen("tcp", net.JoinHostPort("localhost", "0"))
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
		if i == 1 {
			ln.Close()
		}
	}

	// Define var to capture scan output
	var out bytes.Buffer
	// Execute scan and capture output
	if err := scanAction(&out, tf, ports, "text", 1*time.Second, 100); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}

	// Test scan output
	scanOut := out.String()
	if !strings.Contains(scanOut, "pcheck scan started at") {
		t.Errorf("scan output should contain start message, got: %s", scanOut)
	}
	if !strings.Contains(scanOut, "localhost (up)") {
		t.Errorf("scan output should contain 'localhost (up)', got: %s", scanOut)
	}
	if !strings.Contains(scanOut, "PORT     STATE") {
		t.Errorf("scan output should contain table header, got: %s", scanOut)
	}
	openPortLine := fmt.Sprintf("  %-8d %-8s", ports[0], "open")
	if !strings.Contains(scanOut, openPortLine) {
		t.Errorf("scan output should contain open port line %q, got: %s", openPortLine, scanOut)
	}
	closedPortLine := fmt.Sprintf("  %-8d %-8s", ports[1], "closed")
	if !strings.Contains(scanOut, closedPortLine) {
		t.Errorf("scan output should contain closed port line %q, got: %s", closedPortLine, scanOut)
	}
	if !strings.Contains(scanOut, "unknownhostoutthere (down)") {
		t.Errorf("scan output should contain 'unknownhostoutthere (down)', got: %s", scanOut)
	}
	if !strings.Contains(scanOut, "Error: Host not found") {
		t.Errorf("scan output should contain 'Error: Host not found', got: %s", scanOut)
	}
}

func Test_parsePorts(t *testing.T) {
	type args struct {
		portsRaw string
	}
	tests := []struct {
		name    string
		args    args
		want    []int
		wantErr bool
	}{
		{
			name: "simple port list",
			args: args{
				portsRaw: "22,80,443",
			},
			want:    []int{22, 80, 443},
			wantErr: false,
		},
		{
			name: "port range",
			args: args{
				portsRaw: "22-25",
			},
			want:    []int{22, 23, 24, 25},
			wantErr: false,
		},
		{
			name: "mixed ports and ranges",
			args: args{
				portsRaw: "22, 80-82, 443",
			},
			want:    []int{22, 80, 81, 82, 443},
			wantErr: false,
		},
		{
			name: "invalid port number",
			args: args{
				portsRaw: "22, 80-82, 443, abc",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid port range (end < start)",
			args: args{
				portsRaw: "22, 80-82, 443, 100-90",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid port range format",
			args: args{
				portsRaw: "22, 80-82-90, 443",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "port out of lower bound",
			args: args{
				portsRaw: "0, 80",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "port out of upper bound",
			args: args{
				portsRaw: "65536, 80",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "port in range out of lower bound",
			args: args{
				portsRaw: "1-5, 0-10",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "port in range out of upper bound",
			args: args{
				portsRaw: "65530-65540, 80",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "duplicate ports handled",
			args: args{
				portsRaw: "22,80,22,443",
			},
			want:    []int{22, 80, 443}, // Expected to be sorted
			wantErr: false,
		},
		{
			name: "duplicate ports in range handled",
			args: args{
				portsRaw: "20-25,22,23",
			},
			want:    []int{20, 21, 22, 23, 24, 25},
			wantErr: false,
		},
		{
			name: "duplicate ranges handled",
			args: args{
				portsRaw: "20-22,21-23",
			},
			want:    []int{20, 21, 22, 23},
			wantErr: false,
		},
		{
			name: "unsorted input, sorted output",
			args: args{
				portsRaw: "80,22,443",
			},
			want:    []int{22, 80, 443},
			wantErr: false,
		},
		{
			name: "complex unsorted input with ranges",
			args: args{
				portsRaw: "100-102,50,52-51,200",
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "complex unsorted input with ranges and duplicates",
			args: args{
				portsRaw: "100-102,50,22,200,50,101",
			},
			want:    []int{22, 50, 100, 101, 102, 200},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePorts(tt.args.portsRaw)
			if (err != nil) != tt.wantErr {
				t.Errorf("parsePorts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parsePorts() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrintResults(t *testing.T) {
	testResults := []scan.Results{
		{
			Host: "host1.example.com",
			PortStates: []scan.PortState{
				{Port: 80, Open: true},
				{Port: 443, Open: false},
			},
		},
		{
			Host:     "host2.example.com",
			NotFound: true,
		},
	}

	testCases := []struct {
		name       string
		format     string
		want       string
		isContains bool
	}{
		{
			name:       "Text format",
			format:     "text",
			want:       "PORT     STATE    SERVICE",
			isContains: true,
		},
		{
			name:       "JSON format",
			format:     "json",
			want:       `"service":`,
			isContains: true,
		},
		{
			name:   "CSV format",
			format: "csv",
			want:   "host,status,port,state,service\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := printResults(&out, testResults, tc.format)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if tc.isContains {
				if !strings.Contains(out.String(), tc.want) {
					t.Errorf("Expected output to contain %q, got %q", tc.want, out.String())
				}
			} else {
				if !strings.HasPrefix(out.String(), tc.want) {
					t.Errorf("Expected output to have prefix %q, got %q", tc.want, out.String())
				}
			}
		})
	}
}

func TestPrintTextResults(t *testing.T) {
	testResults := []scan.Results{
		{
			Host: "host1.example.com",
			PortStates: []scan.PortState{
				{Port: 80, Open: true},
				{Port: 443, Open: false},
				{Port: 9999, Open: true},
			},
		},
		{
			Host:     "host2.example.com",
			NotFound: true,
		},
	}
	var out bytes.Buffer
	err := printTextResults(&out, testResults)
	if err != nil {
		t.Fatalf("Expected no error, got %q", err)
	}

	output := out.String()
	if !strings.Contains(output, "pcheck scan started at") {
		t.Error("Expected output to contain scan start time")
	}
	if !strings.Contains(output, "host1.example.com (up)") {
		t.Error("Expected output to contain host1 status")
	}
	if !strings.Contains(output, "PORT     STATE    SERVICE") {
		t.Error("Expected output to contain SERVICE header")
	}
	if !strings.Contains(output, "80       open     HTTP") {
		t.Error("Expected output to contain host1 port 80 status with service")
	}
	if !strings.Contains(output, "443      closed   HTTPS") {
		t.Error("Expected output to contain host1 port 443 status with service")
	}
	if !strings.Contains(output, "9999     open     unknown") {
		t.Error("Expected output to contain host1 port 9999 status with unknown service")
	}
	if !strings.Contains(output, "host2.example.com (down)") {
		t.Error("Expected output to contain host2 status")
	}
	if !strings.Contains(output, "Error: Host not found") {
		t.Error("Expected output to contain host2 error")
	}
}

func TestPrintJSONResults(t *testing.T) {
	testResults := []scan.Results{
		{
			Host: "host1.example.com",
			PortStates: []scan.PortState{
				{Port: 80, Open: true},
				{Port: 443, Open: false},
				{Port: 9999, Open: true},
			},
		},
		{
			Host:     "host2.example.com",
			NotFound: true,
		},
	}
	var out bytes.Buffer
	err := printJSONResults(&out, testResults)
	if err != nil {
		t.Fatalf("Expected no error, got %q", err)
	}

	var result jsonRoot
	err = json.Unmarshal(out.Bytes(), &result)
	if err != nil {
		t.Fatalf("Failed to unmarshal json: %v", err)
	}

	if result.ToolName != "pcheck" {
		t.Errorf("Expected ToolName to be 'pcheck', got %s", result.ToolName)
	}
	if result.ScanTime == "" {
		t.Error("Expected ScanTime to be set")
	}
	if len(result.Results) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(result.Results))
	}

	res1 := result.Results[0]
	if res1.Host != "host1.example.com" || res1.Status != "up" || len(res1.Ports) != 3 {
		t.Errorf("Unexpected result for host1: %+v", res1)
	}
	if res1.Ports[0].Service != "HTTP" {
		t.Errorf("Expected service for port 80 to be HTTP, got %s", res1.Ports[0].Service)
	}
	if res1.Ports[1].Service != "HTTPS" {
		t.Errorf("Expected service for port 443 to be HTTPS, got %s", res1.Ports[1].Service)
	}
	if res1.Ports[2].Service != "unknown" {
		t.Errorf("Expected service for port 9999 to be unknown, got %s", res1.Ports[2].Service)
	}

	res2 := result.Results[1]
	if res2.Host != "host2.example.com" || res2.Status != "down" || res2.Error != "host not found" {
		t.Errorf("Unexpected result for host2: %+v", res2)
	}
}

func TestPrintCSVResults(t *testing.T) {
	testResults := []scan.Results{
		{
			Host: "host1.example.com",
			PortStates: []scan.PortState{
				{Port: 80, Open: true},
				{Port: 443, Open: false},
			},
		},
		{
			Host:     "host2.example.com",
			NotFound: true,
		},
	}
	var out bytes.Buffer
	err := printCSVResults(&out, testResults)
	if err != nil {
		t.Fatalf("Expected no error, got %q", err)
	}
	wantCSV := `host,status,port,state,service
host1.example.com,up,80,open,HTTP
host1.example.com,up,443,closed,HTTPS
host2.example.com,down,0,none,unknown
`
	if out.String() != wantCSV {
		t.Errorf("Expected CSV output %q, got %q", wantCSV, out.String())
	}
}
