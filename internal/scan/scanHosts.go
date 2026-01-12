package scan

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

// PortState represents the state of a single TCP port
type PortState struct {
	Port int
	Open state
}

type state bool

// String converts the boolean value of state to a human readable string
func (s state) String() string {
	if !s {
		return "closed"
	}
	return "open"
}

func scanPort(host string, port int, timeout time.Duration) PortState {
	p := PortState{
		Port: port,
	}

	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	scanConn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return p
	}

	scanConn.Close()
	p.Open = true
	return p
}

// Results represents the scan results for a single host
type Results struct {
	Host       string
	NotFound   bool
	PortStates []PortState
}

type scanJob struct {
	host string
	port int
}

type scanResult struct {
	host      string
	portState PortState
}

// Run performs a port scan on the hosts list
func Run(hl *HostsList, ports []int, timeout time.Duration, concurrency int) []Results {
	resMap := make(map[string]*Results)
	var validHosts []string
	for _, h := range hl.Hosts {
		if _, err := net.LookupHost(h); err != nil {
			resMap[h] = &Results{Host: h, NotFound: true}
		} else {
			resMap[h] = &Results{Host: h}
			validHosts = append(validHosts, h)
		}
	}

	jobs := make(chan scanJob, len(validHosts)*len(ports))
	results := make(chan scanResult, len(validHosts)*len(ports))
	var wg sync.WaitGroup

	// limit user provided values
	if concurrency < 1 {
		concurrency = 1
	}

	const maxConcurrency = 1000 // cap user provided concurrency value to prevent resource exhaustion
	if concurrency > maxConcurrency {
		concurrency = maxConcurrency
	}

	// start workers
	for i := 0; i < concurrency; i++ {
		go func() {
			for job := range jobs {
				ps := scanPort(job.host, job.port, timeout)
				results <- scanResult{host: job.host, portState: ps}
				wg.Done()
			}
		}()
	}

	// send jobs
	for _, h := range validHosts {
		for _, p := range ports {
			wg.Add(1)
			jobs <- scanJob{host: h, port: p}
		}
	}
	close(jobs)

	wg.Wait()
	close(results)

	for res := range results {
		resMap[res.host].PortStates = append(resMap[res.host].PortStates, res.portState)
	}

	var scanResults []Results
	for _, r := range resMap {
		sort.Slice(r.PortStates, func(i, j int) bool {
			return r.PortStates[i].Port < r.PortStates[j].Port
		})
		scanResults = append(scanResults, *r)
	}

	sort.Slice(scanResults, func(i, j int) bool {
		return scanResults[i].Host < scanResults[j].Host
	})

	return scanResults
}
