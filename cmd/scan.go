package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/nradojcic/pcheck/internal/scan"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// scanCmd represents the scan command
var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Run a port scan on the hosts",
	RunE: func(cmd *cobra.Command, args []string) error {
		hostsFile := viper.GetString("hosts-file")

		portsRaw, err := cmd.Flags().GetString("ports")
		if err != nil {
			return err
		}
		ports, err := parsePorts(portsRaw)
		if err != nil {
			return err
		}
		format, err := cmd.Flags().GetString("output")
		if err != nil {
			return err
		}
		timeout, err := cmd.Flags().GetDuration("timeout")
		if err != nil {
			return err
		}
		concurrency, err := cmd.Flags().GetInt("concurrency")
		if err != nil {
			return err
		}

		return scanAction(os.Stdout, hostsFile, ports, format, timeout, concurrency)
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// scanCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// scanCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	scanCmd.Flags().StringP("ports", "p", "20-25,80,443", "ports to scan")
	scanCmd.Flags().StringP("output", "o", "text", "output format (text, json, csv)")
	scanCmd.Flags().DurationP("timeout", "t", 1*time.Second, "timeout for each port scan")
	scanCmd.Flags().IntP("concurrency", "c", 100, "number of concurrent scans")
}

func scanAction(out io.Writer, hostsFile string, ports []int, format string, timeout time.Duration, concurrency int) error {
	hl := &scan.HostsList{}
	if err := hl.Load(hostsFile); err != nil {
		return err
	}
	results := scan.Run(hl, ports, timeout, concurrency)
	return printResults(out, results, format)
}

func printResults(out io.Writer, results []scan.Results, format string) error {
	f := strings.TrimSpace(strings.ToLower(format))

	switch f {
	case "json":
		return printJSONResults(out, results)
	case "csv":
		return printCSVResults(out, results)
	default:
		return printTextResults(out, results)
	}
}

var wellKnownPorts = map[int]string{
	// --- File Transfer ---
	20:  "FTP-data",
	21:  "FTP",
	22:  "SSH",
	69:  "TFTP",
	445: "SMB",

	// --- Email ---
	25:  "SMTP",
	110: "POP3",
	143: "IMAP",
	465: "SMTPS",
	587: "SMTP-submission",
	993: "IMAPS",
	995: "POP3S",

	// --- Web ---
	80:   "HTTP",
	443:  "HTTPS",
	8000: "HTTP-alt",
	8080: "HTTP-proxy",
	8443: "HTTPS-alt",

	// --- Naming, Directory & Time ---
	53:  "DNS",
	123: "NTP",
	389: "LDAP",
	636: "LDAPS",

	// --- Remote Access & Management ---
	23:   "Telnet",
	992:  "TelnetS",
	3389: "RDP",
	5900: "VNC",

	// --- Databases ---
	1433:  "MSSQL",
	1521:  "Oracle",
	3306:  "MySQL",
	5432:  "PostgreSQL",
	6379:  "Redis",
	27017: "MongoDB",

	// --- Development & Containers ---
	2375:  "Docker",
	2376:  "Docker-TLS",
	3000:  "Dev-App-Server",
	5000:  "Dev-App-Server",
	6443:  "Kubernetes-API",
	10250: "Kubernetes-kubelet",
}

func printTextResults(out io.Writer, results []scan.Results) error {
	message := fmt.Sprintf("pcheck scan started at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	message += "------------------------------------------\n"

	for _, r := range results {
		status := "up"
		if r.NotFound {
			status = "down"
		}
		message += fmt.Sprintf("%s (%s)\n", r.Host, status)

		if r.NotFound {
			message += "  Error: Host not found\n\n"
			continue
		}

		message += "  PORT     STATE    SERVICE\n"
		for _, p := range r.PortStates {
			service := wellKnownPorts[p.Port]
			if service == "" {
				service = "unknown"
			}
			message += fmt.Sprintf("  %-8d %-8s %-8s\n", p.Port, p.Open.String(), service)
		}
		message += "\n"
	}

	_, err := fmt.Fprint(out, message)
	return err
}

type jsonRoot struct {
	ToolName string       `json:"tool_name"`
	ScanTime string       `json:"scan_time"`
	Results  []jsonResult `json:"results"`
}

type jsonResult struct {
	Host   string     `json:"host"`
	Status string     `json:"status"`
	Error  string     `json:"error,omitempty"`
	Ports  []jsonPort `json:"ports"`
}

type jsonPort struct {
	Port    int    `json:"port"`
	State   string `json:"state"`
	Service string `json:"service"`
}

func printJSONResults(out io.Writer, results []scan.Results) error {
	root := jsonRoot{
		ToolName: "pcheck",
		ScanTime: time.Now().UTC().Format(time.RFC3339),
	}

	for _, r := range results {
		jr := jsonResult{
			Host:  r.Host,
			Ports: []jsonPort{},
		}
		if r.NotFound {
			jr.Status = "down"
			jr.Error = "host not found"
		} else {
			jr.Status = "up"
			for _, p := range r.PortStates {
				service := wellKnownPorts[p.Port]
				if service == "" {
					service = "unknown"
				}
				jp := jsonPort{
					Port:    p.Port,
					State:   p.Open.String(),
					Service: service,
				}
				jr.Ports = append(jr.Ports, jp)
			}
		}
		root.Results = append(root.Results, jr)
	}

	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

func printCSVResults(out io.Writer, results []scan.Results) error {
	w := csv.NewWriter(out)
	defer w.Flush()

	err := w.Write([]string{"host", "status", "port", "state", "service"})
	if err != nil {
		return err
	}
	for _, r := range results {
		if r.NotFound {
			err = w.Write([]string{r.Host, "down", "0", "none", "unknown"})
			if err != nil {
				return err
			}
			continue
		}
		for _, p := range r.PortStates {
			service := wellKnownPorts[p.Port]
			if service == "" {
				service = "unknown"
			}
			err = w.Write([]string{r.Host, "up", strconv.Itoa(p.Port), p.Open.String(), service})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func parsePorts(portsRaw string) ([]int, error) {
	var ports []int
	seenPorts := make(map[int]bool) // track unique ports

	// first split by comma
	portsSplit := strings.Split(portsRaw, ",")

	for _, p := range portsSplit {
		p = strings.TrimSpace(p)

		if strings.Contains(p, "-") {
			// for ports range
			pr := strings.Split(p, "-")
			if len(pr) != 2 {
				return nil, fmt.Errorf("invalid port range format: %s", p)
			}
			start, err := strconv.Atoi(pr[0])
			if err != nil {
				return nil, fmt.Errorf("invalid port number in range: %s", pr[0])
			}
			end, err := strconv.Atoi(pr[1])
			if err != nil {
				return nil, fmt.Errorf("invalid port number in range: %s", pr[1])
			}
			if start > end {
				return nil, fmt.Errorf("invalid port range: start port %d is greater than end port %d in %s", start, end, p)
			}
			for i := start; i <= end; i++ {
				if i < 1 || i > 65535 {
					return nil, fmt.Errorf("port %d out of valid range (1-65535) in range %s", i, p)
				}
				if !seenPorts[i] {
					ports = append(ports, i)
					seenPorts[i] = true
				}
			}
		} else {
			// for single port
			port, err := strconv.Atoi(p)
			if err != nil {
				return nil, fmt.Errorf("invalid port number: %s", p)
			}
			if port < 1 || port > 65535 {
				return nil, fmt.Errorf("port %d out of valid range (1-65535)", port)
			}
			if !seenPorts[port] {
				ports = append(ports, port)
				seenPorts[port] = true
			}
		}
	}

	sort.Ints(ports)
	return ports, nil
}
