
package proxy

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/abubakar508/https-flood/internal/utils"
	"golang.org/x/net/proxy"
)

const (
	TypeSOCKS5 = iota
	TypeSOCKS4
	TypeHTTP
)

var TypeNames = map[int]string{
	TypeSOCKS5: "socks5",
	TypeSOCKS4: "socks4",
	TypeHTTP:   "http",
}


type List struct {
	mu      sync.RWMutex
	entries []string
}

func NewListFromFile(path string) (*List, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read proxy file %s: %w", path, err)
	}
	lines := strings.Split(string(data), "\n")
	seen := make(map[string]bool)
	var cleaned []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, ":", 2)
		if len(parts) != 2 {
			continue
		}
		if net.ParseIP(parts[0]) == nil {
			continue
		}
		if !seen[l] {
			seen[l] = true
			cleaned = append(cleaned, l)
		}
	}
	if err := os.WriteFile(path, []byte(strings.Join(cleaned, "\n")), 0644); err != nil {
		return nil, fmt.Errorf("write cleaned proxies: %w", err)
	}
	return &List{entries: cleaned}, nil
}

func (pl *List) Random() string {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	if len(pl.entries) == 0 {
		return ""
	}
	return pl.entries[utils.Intn(len(pl.entries))]
}

// Remove deletes a specific entry by value.
func (pl *List) Remove(entry string) {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	for i, p := range pl.entries {
		if p == entry {
			pl.entries = append(pl.entries[:i], pl.entries[i+1:]...)
			return
		}
	}
}

// Len returns the number of proxies.
func (pl *List) Len() int {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	return len(pl.entries)
}

// All returns a copy of all entries.
func (pl *List) All() []string {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	out := make([]string, len(pl.entries))
	copy(out, pl.entries)
	return out
}

// Save writes the list to a file.
func (pl *List) Save(path string) error {
	pl.mu.RLock()
	defer pl.mu.RUnlock()
	return os.WriteFile(path, []byte(strings.Join(pl.entries, "\n")), 0644)
}


// Dial opens a connection to target:port through the given proxy.
func Dial(proxyAddr string, proxyType int, target string, port int) (net.Conn, error) {
	switch proxyType {
	case TypeSOCKS5:
		return dialSOCKS5(proxyAddr, target, port)
	case TypeSOCKS4:
		return dialSOCKS4(proxyAddr, target, port)
	case TypeHTTP:
		return dialHTTPConnect(proxyAddr, target, port)
	default:
		return nil, fmt.Errorf("unknown proxy type %d", proxyType)
	}
}

// ---------------------------------------------------------------------------
// SOCKS5
// ---------------------------------------------------------------------------

func dialSOCKS5(proxyAddr, target string, port int) (net.Conn, error) {
	d := &net.Dialer{Timeout: 10 * time.Second}
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, d)
	if err != nil {
		return nil, fmt.Errorf("socks5 init: %w", err)
	}
	conn, err := dialer.Dial("tcp", fmt.Sprintf("%s:%d", target, port))
	if err != nil {
		return nil, fmt.Errorf("socks5 dial: %w", err)
	}
	return conn, nil
}

// ---------------------------------------------------------------------------
// SOCKS4
// ---------------------------------------------------------------------------

func dialSOCKS4(proxyAddr, target string, port int) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", proxyAddr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("socks4 connect: %w", err)
	}

	ip := net.ParseIP(target)
	if ip == nil {
		ips, lookupErr := net.LookupIP(target)
		if lookupErr != nil || len(ips) == 0 {
			conn.Close()
			return nil, fmt.Errorf("socks4 resolve %s: %w", target, lookupErr)
		}
		ip = ips[0]
	}
	ip4 := ip.To4()
	if ip4 == nil {
		conn.Close()
		return nil, fmt.Errorf("socks4 requires IPv4, got %s", target)
	}

	req := make([]byte, 9)
	req[0] = 4                                              // VN
	req[1] = 1                                              // CD = CONNECT
	binary.BigEndian.PutUint16(req[2:4], uint16(port))
	copy(req[4:8], ip4)                                     // DSTIP
	// req[8] = 0 (USERID empty terminator, already zero)

	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, fmt.Errorf("socks4 write: %w", err)
	}

	resp := make([]byte, 8)
	if _, err := io.ReadFull(conn, resp); err != nil {
		conn.Close()
		return nil, fmt.Errorf("socks4 read response: %w", err)
	}
	if resp[1] != 90 { // 90 = GRANTED
		conn.Close()
		return nil, fmt.Errorf("socks4 request denied (code %d)", resp[1])
	}
	return conn, nil
}

// ---------------------------------------------------------------------------
// HTTP CONNECT
// ---------------------------------------------------------------------------

func dialHTTPConnect(proxyAddr, target string, port int) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", proxyAddr, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("http proxy connect: %w", err)
	}

	reqStr := fmt.Sprintf("CONNECT %s:%d HTTP/1.1\r\nHost: %s:%d\r\n\r\n", target, port, target, port)
	if _, err := fmt.Fprint(conn, reqStr); err != nil {
		conn.Close()
		return nil, fmt.Errorf("http proxy write CONNECT: %w", err)
	}

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("http proxy read response: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		conn.Close()
		return nil, fmt.Errorf("http proxy CONNECT refused: %s", resp.Status)
	}
	return conn, nil
}

// ---------------------------------------------------------------------------
// Download proxies from public lists
// ---------------------------------------------------------------------------

// Download fetches proxy lists and saves them to a file.
func Download(proxyType int, outFile string) error {
	var urls []string
	switch proxyType {
	case TypeSOCKS4:
		urls = []string{
			"https://api.proxyscrape.com/v2/?request=getproxies&protocol=socks4",
			"https://openproxylist.xyz/socks4.txt",
			"https://proxyspace.pro/socks4.txt",
			"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks4.txt",
			"https://raw.githubusercontent.com/ShiftyTR/Proxy-List/master/socks4.txt",
			"https://www.proxy-list.download/api/v1/get?type=socks4",
			"https://api.proxyscrape.com/?request=displayproxies&proxytype=socks4&country=all",
			"https://api.openproxylist.xyz/socks4.txt",
		}
	case TypeSOCKS5:
		urls = []string{
			"https://api.proxyscrape.com/v2/?request=getproxies&protocol=socks5&timeout=10000&country=all&simplified=true",
			"https://www.proxy-list.download/api/v1/get?type=socks5",
			"https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/socks5.txt",
			"https://raw.githubusercontent.com/ShiftyTR/Proxy-List/master/socks5.txt",
			"https://api.openproxylist.xyz/socks5.txt",
			"https://proxyspace.pro/socks5.txt",
			"https://raw.githubusercontent.com/hookzof/socks5_list/master/proxy.txt",
		}
	default: // HTTP
		urls = []string{
			"https://api.proxyscrape.com/?request=displayproxies&proxytype=http",
			"https://www.proxy-list.download/api/v1/get?type=http",
			"https://raw.githubusercontent.com/TheSpeedX/SOCKS-List/master/http.txt",
			"https://api.openproxylist.xyz/http.txt",
			"https://raw.githubusercontent.com/shiftytr/proxy-list/master/proxy.txt",
			"https://raw.githubusercontent.com/jetkai/proxy-list/main/online-proxies/txt/proxies-http.txt",
			"https://raw.githubusercontent.com/clarketm/proxy-list/master/proxy-list-raw.txt",
			"https://multiproxy.org/txt_all/proxy.txt",
			"https://www.proxy-list.download/api/v1/get?type=https",
		}
	}

	client := &http.Client{Timeout: 8 * time.Second}
	var buf strings.Builder
	for _, u := range urls {
		resp, err := client.Get(u)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		buf.Write(body)
		buf.WriteString("\n")
	}
	if buf.Len() == 0 {
		return fmt.Errorf("no proxies could be downloaded from any source")
	}
	return os.WriteFile(outFile, []byte(buf.String()), 0644)
}

// ---------------------------------------------------------------------------
// Proxy checker
// ---------------------------------------------------------------------------

// Check verifies each proxy in the list by connecting to 1.1.1.1:80.
// Dead proxies are removed.
func (pl *List) Check(proxyType int, threads int) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, threads)
	checked := 0
	var mu sync.Mutex

	all := pl.All()
	for _, entry := range all {
		wg.Add(1)
		sem <- struct{}{}
		go func(e string) {
			defer wg.Done()
			defer func() { <-sem }()

			alive := checkSingle(e, proxyType)
			mu.Lock()
			checked++
			fmt.Printf("\r> Checked %d proxies", checked)
			mu.Unlock()
			if !alive {
				pl.Remove(e)
			}
		}(entry)
		time.Sleep(10 * time.Millisecond)
	}
	wg.Wait()
	fmt.Printf("\n\r> Checked all proxies, Total Working: %d\n", pl.Len())
}

func checkSingle(entry string, proxyType int) bool {
	parts := strings.SplitN(entry, ":", 2)
	if len(parts) != 2 {
		return false
	}
	for attempt := 0; attempt < 3; attempt++ {
		conn, err := Dial(entry, proxyType, "1.1.1.1", 80)
		if err != nil {
			continue
		}
		_, writeErr := fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: 1.1.1.1\r\n\r\n")
		conn.Close()
		if writeErr == nil {
			return true
		}
	}
	return false
}

var _ = rand.New(rand.NewSource(time.Now().UnixNano()))
