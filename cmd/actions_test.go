package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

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

	// Define expected output for all actions
	want := ""
	for _, v := range hosts {
		want += fmt.Sprintf("Added host: %s\n", v)
	}
	want += strings.Join(hosts, "\n")
	want += fmt.Sprintln()
	want += fmt.Sprintf("Deleted host: %s\n", delHost)
	want += strings.Join(hostsEnd, "\n")
	want += fmt.Sprintln()

	for _, v := range hostsEnd {
		want += fmt.Sprintf("%s: Host not found\n", v)
		want += fmt.Sprintln()
	}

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

	// Scan hosts
	if err := scanAction(&out, tf, nil); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}

	// Test integration output
	if out.String() != want {
		t.Errorf("Expected output %q, got %q\n", want, out.String())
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

	// Define expected output for scan action
	want := fmt.Sprintln("localhost:")
	want += fmt.Sprintf("\t%d: open\n", ports[0])
	want += fmt.Sprintf("\t%d: closed\n", ports[1])
	want += fmt.Sprintln()
	want += fmt.Sprintln("unknownhostoutthere: Host not found")
	want += fmt.Sprintln()

	// Define var to capture scan output
	var out bytes.Buffer
	// Execute scan and capture output
	if err := scanAction(&out, tf, ports); err != nil {
		t.Fatalf("Expected no error, got %q\n", err)
	}
	// Test scan output
	if out.String() != want {
		t.Errorf("Expected output %q, got %q\n", want, out.String())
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
