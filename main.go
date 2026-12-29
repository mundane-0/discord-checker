package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	ENDPOINT           = "https://discord.com/api/v9/unique-username/username-attempt-unauthed"
	PROXY_FILE         = "proxy.txt"
	PROXY_URL          = "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/protocols/http/data.txt"
	PROXIFLY_HTTPS_URL = "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/protocols/https/data.txt"
	PROXIFLY_S5_URL    = "https://raw.githubusercontent.com/proxifly/free-proxy-list/main/proxies/protocols/socks5/data.txt"
	FUSION_URL         = "https://raw.githubusercontent.com/FusionProxies/free-proxy-list/main/proxies/http.txt"
	FREE_PROXY_URL     = "https://raw.githubusercontent.com/proxy-free/free-proxy-list/main/all.txt"
	JETKAI_URL         = "https://raw.githubusercontent.com/jetkai/proxy-list/main/online-proxies/txt/proxies-http.txt"
	PROXYMINT_URL      = "https://raw.githubusercontent.com/proxmint/free-proxy-list/main/proxies/all.txt"
	HOOKZOF_S5_URL     = "https://raw.githubusercontent.com/hookzof/socks5_list/master/proxy.txt"
	CLARKETM_URL       = "https://raw.githubusercontent.com/clarketm/proxy-list/master/proxy-list-raw.txt"
	// Extra sources (checked/updated frequently)
	PROXYSCRAPE_URL       = "https://raw.githubusercontent.com/proxyscrape/free-proxy-list/main/proxies/protocols/http/data.txt"
	PROXYSCRAPE_HTTPS_URL = "https://raw.githubusercontent.com/proxyscrape/free-proxy-list/main/proxies/protocols/https/data.txt"
	PROXYSCRAPE_S5_URL    = "https://raw.githubusercontent.com/proxyscrape/free-proxy-list/main/proxies/protocols/socks5/data.txt"
	MONOSANS_URL          = "https://raw.githubusercontent.com/monosans/proxy-list/main/proxies/http.txt"
	MONOSANS_S5_URL       = "https://raw.githubusercontent.com/monosans/proxy-list/main/proxies/socks5.txt"
	THESPEEDX_URL         = "https://raw.githubusercontent.com/TheSpeedX/PROXY-List/master/http.txt"
	THESPEEDX_S5_URL      = "https://raw.githubusercontent.com/TheSpeedX/SOCKS-List/master/socks5.txt"
	MMPX12_HTTP_URL       = "https://raw.githubusercontent.com/mmpx12/proxy-list/master/http.txt"
	MMPX12_HTTPS_URL      = "https://raw.githubusercontent.com/mmpx12/proxy-list/master/https.txt"
	MMPX12_S5_URL         = "https://raw.githubusercontent.com/mmpx12/proxy-list/master/socks5.txt"
	ROOSTERKID_URL        = "https://raw.githubusercontent.com/roosterkid/openproxylist/main/HTTPS_RAW.txt"
	ROOSTERKID_S5_URL     = "https://raw.githubusercontent.com/roosterkid/openproxylist/main/SOCKS5_RAW.txt"
	VAKHOV_URL            = "https://raw.githubusercontent.com/vakhov/fresh-proxy-list/master/http.txt"
	VAKHOV_HTTPS_URL      = "https://raw.githubusercontent.com/vakhov/fresh-proxy-list/master/https.txt"
	VAKHOV_S5_URL         = "https://raw.githubusercontent.com/vakhov/fresh-proxy-list/master/socks5.txt"
	SUNNY9577_URL         = "https://raw.githubusercontent.com/sunny9577/proxy-scraper/master/proxies.txt"
	ZLOI_USER_URL         = "https://raw.githubusercontent.com/zloi-user/hideip.me/main/http.txt"
	ZLOI_USER_HTTPS_URL   = "https://raw.githubusercontent.com/zloi-user/hideip.me/main/https.txt"
	ZLOI_USER_CONNECT_URL = "https://raw.githubusercontent.com/zloi-user/hideip.me/main/connect.txt"
	ZLOI_USER_S5_URL      = "https://raw.githubusercontent.com/zloi-user/hideip.me/main/socks5.txt"
	JETKAI_HTTPS_URL      = "https://raw.githubusercontent.com/jetkai/proxy-list/main/online-proxies/txt/proxies-https.txt"
	JETKAI_S5_URL         = "https://raw.githubusercontent.com/jetkai/proxy-list/main/online-proxies/txt/proxies-socks5.txt"

	LIST_FILE   = "list.txt"
	OUTPUT_FILE = "available.txt"
	CONFIG_FILE = "config.json"
	WORDS_FILE  = "words.txt"

	// Tuning
	DEFAULT_CONCURRENCY  = 600
	DIRECT_CONCURRENCY   = 3
	RETRIES_PER_NAME     = 1
	REQUEST_TIMEOUT_SECS = 4
	BATCH_FLUSH          = 50
	BACKOFF_BASE         = 0.05
)

// Colors
const (
	W = "\033[97;1m" // White
	G = "\033[92;1m" // Green
	R = "\033[91;1m" // Red
	X = "\033[0m"    // Reset
)

func cAvailable(u string) string {
	return fmt.Sprintf("%s[+] %s%s", G, u, X)
}

func cTaken(u string) string {
	return fmt.Sprintf("%s[-] %s%s", R, u, X)
}

func cInfo(msg string) string {
	return fmt.Sprintf("%s[i]%s %s", W, X, msg)
}

func stepLine(symbol, tag, msg string, r, g, b, r2, g2, b2 int) string {
	return fmt.Sprintf("  %s%s%s %s%s%s %s%s", rgb(r, g, b), symbol, X, rgb(r, g, b), tag, X, fade(msg, r, g, b, r2, g2, b2), X)
}

var stdin = bufio.NewReader(os.Stdin)

func readLine() string {
	line, _ := stdin.ReadString('\n')
	return strings.TrimSpace(line)
}

func waitExit() {
	fmt.Printf("\n  Press Enter to exit...")
	_, _ = stdin.ReadBytes('\n')
	os.Exit(1)
}

func rgb(r, g, b int) string {
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

func fade(text string, r1, g1, b1, r2, g2, b2 int) string {
	var result string
	runes := []rune(text)
	n := len(runes)
	if n == 0 {
		return ""
	}
	for i, r := range runes {
		ratio := float64(i) / float64(n)
		currR := int(float64(r1) + ratio*float64(r2-r1))
		currG := int(float64(g1) + ratio*float64(g2-g1))
		currB := int(float64(b1) + ratio*float64(b2-b1))
		result += rgb(currR, currG, currB) + string(r)
	}
	return result + X
}

func enableANSIColors() {
	return
}

func setTitle(title string) {
	fmt.Printf("\033]0;%s\007", title)
}

// Data types
type Config struct {
	WebhookURL string `json:"webhook_url"`
}

type DiscordResp struct {
	Taken *bool `json:"taken"`
}

type ProxyPool struct {
	mu      sync.Mutex
	proxies []string
	idx     int
	dead    map[string]bool
}

type Stats struct {
	Available int32
	Taken     int32
	Errors    int32
	Checked   int32
	Skipped   int32
}

// App utils
func (p *ProxyPool) Next() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := len(p.proxies)
	if n == 0 {
		return ""
	}
	for i := 0; i < n; i++ {
		v := p.proxies[p.idx%len(p.proxies)]
		p.idx = (p.idx + 1) % len(p.proxies)
		if !p.dead[v] {
			return v
		}
	}
	// All proxies marked bad: reset and reshuffle so they get another chance.
	// Many "bad" proxies are just temporarily slow/blocked.
	p.dead = make(map[string]bool)
	rand.Shuffle(len(p.proxies), func(i, j int) { p.proxies[i], p.proxies[j] = p.proxies[j], p.proxies[i] })
	p.idx = 0
	if len(p.proxies) == 0 {
		return ""
	}
	v := p.proxies[0]
	p.idx = 1 % len(p.proxies)
	return v
}

func (p *ProxyPool) MarkBad(proxy string) {
	if proxy == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.dead == nil {
		p.dead = make(map[string]bool)
	}
	if p.dead[proxy] {
		return
	}
	p.dead[proxy] = true
	// keep proxies slice as-is; Next() skips dead entries
}

func (p *ProxyPool) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	alive := 0
	for _, v := range p.proxies {
		if !p.dead[v] {
			alive++
		}
	}
	return alive
}

func (p *ProxyPool) Reload(proxies []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.proxies = append([]string(nil), proxies...)
	p.dead = make(map[string]bool)
	p.idx = 0
}

func loadConfig() Config {
	var cfg Config
	f, err := os.Open(CONFIG_FILE)
	if err != nil {
		fmt.Println(stepLine("!", "WARN", "config.json not found - continuing without webhook.", 255, 170, 60, 255, 120, 60))
		return cfg
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		fmt.Println(stepLine("!", "WARN", "config.json invalid - continuing without webhook.", 255, 170, 60, 255, 120, 60))
		return Config{}
	}
	return cfg
}

func normalizeProxyLine(line string) (string, bool) {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "\xef\xbb\xbf") // UTF-8 BOM
	if line == "" || strings.HasPrefix(line, "#") {
		return "", false
	}
	lower := strings.ToLower(line)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "socks5://") {
		return line, true
	}
	// socks4 is less consistently supported for this use; skip.
	if strings.HasPrefix(lower, "socks4://") {
		return "", false
	}
	if strings.Contains(line, "@") {
		// user:pass@host:port
		return "http://" + line, true
	}
	parts := strings.Split(line, ":")
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return "http://" + line, true
	}
	if len(parts) == 4 && parts[0] != "" && parts[1] != "" && parts[2] != "" {
		// host:port:user:pass -> user:pass@host:port
		host, port, user, pass := parts[0], parts[1], parts[2], parts[3]
		return "http://" + user + ":" + pass + "@" + host + ":" + port, true
	}
	return "", false
}

func loadProxies() []string {
	f, err := os.Open(PROXY_FILE)
	if err != nil {
		return nil
	}
	defer f.Close()

	seen := make(map[string]struct{})
	var proxies []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		p, ok := normalizeProxyLine(line)
		if !ok {
			continue
		}
		if _, exists := seen[p]; exists {
			continue
		}
		seen[p] = struct{}{}
		proxies = append(proxies, p)
	}
	return proxies
}

// parseProxyBody normalizes a raw proxy list body into unique host:port entries.
func parseProxyBody(body []byte) []string {
	lines := strings.Split(string(body), "\n")
	seen := make(map[string]struct{})
	var clean []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "\xef\xbb\xbf")
		// skip blank lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "socks4://") {
			continue
		}
		scheme := "http://"
		switch {
		case strings.HasPrefix(lower, "socks5://"):
			scheme = "socks5://"
			line = line[len("socks5://"):]
		case strings.HasPrefix(lower, "https://"):
			scheme = "https://"
			line = line[len("https://"):]
		case strings.HasPrefix(lower, "http://"):
			line = line[len("http://"):]
		}
		line = strings.TrimSpace(line)
		line = strings.Trim(line, "/")
		// Handle formats like ip:port:Country or ip:port extra-fields (e.g. zloi-user/hideip.me)
		// Keep only host:port (first two colon-separated parts) when the line looks like IP:port:...
		parts := strings.Split(line, ":")
		if len(parts) >= 3 {
			// Could be host:port:user:pass OR ip:port:Country etc.
			// If 3rd part looks like a port-country (non-numeric or contains letters) treat as ip:port:extra
			if _, err := strconv.Atoi(parts[2]); err != nil {
				// third part is not numeric -> likely ip:port:Country, keep ip:port
				line = parts[0] + ":" + parts[1]
			} else if len(parts) == 3 {
				// ip:port:??? numeric third part is ambiguous; keep as ip:port
				line = parts[0] + ":" + parts[1]
			}
			// if 4 parts (host:port:user:pass) leave as-is for normalizeProxyLine
		}
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, ":") {
			continue
		}
		// basic sanity: must start with digit or letter (host)
		first := line[0]
		if !((first >= '0' && first <= '9') || (first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z')) {
			continue
		}
		normalized := scheme + line
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		clean = append(clean, normalized)
	}
	return clean
}

func fetchProxySource(url string) ([]string, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("proxy download: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return nil, err
	}
	return parseProxyBody(body), nil
}

// refreshProxies periodically re-downloads the merged proxy list in the background.
func refreshProxies(pool *ProxyPool) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		if err := downloadProxies(); err != nil {
			fmt.Println(stepLine("!", "WARN", "Proxy refresh failed: "+err.Error(), 255, 170, 60, 255, 120, 60))
			continue
		}
		proxies := loadProxies()
		if len(proxies) > 0 {
			pool.Reload(proxies)
			fmt.Println(stepLine("✓", "SYNC", fmt.Sprintf("Proxy list refreshed (%d proxies)", len(proxies)), 46, 220, 120, 200, 255, 220))
		}
	}
}

// downloadProxies merges fresh proxies from multiple GitHub sources into proxy.txt.
func downloadProxies() error {
	sources := []string{
		PROXY_URL, PROXIFLY_HTTPS_URL, PROXIFLY_S5_URL,
		FUSION_URL, FREE_PROXY_URL, JETKAI_URL, JETKAI_HTTPS_URL, JETKAI_S5_URL, PROXYMINT_URL,
		HOOKZOF_S5_URL, CLARKETM_URL,
		PROXYSCRAPE_URL, PROXYSCRAPE_HTTPS_URL, PROXYSCRAPE_S5_URL,
		MONOSANS_URL, MONOSANS_S5_URL,
		THESPEEDX_URL, THESPEEDX_S5_URL,
		MMPX12_HTTP_URL, MMPX12_HTTPS_URL, MMPX12_S5_URL,
		ROOSTERKID_URL, ROOSTERKID_S5_URL,
		VAKHOV_URL, VAKHOV_HTTPS_URL, VAKHOV_S5_URL,
		SUNNY9577_URL,
		ZLOI_USER_URL, ZLOI_USER_HTTPS_URL, ZLOI_USER_CONNECT_URL, ZLOI_USER_S5_URL,
	}

	type result struct {
		proxies []string
		err     error
		src     string
	}
	results := make([]result, len(sources))
	var wg sync.WaitGroup
	for i, src := range sources {
		wg.Add(1)
		go func(i int, src string) {
			defer wg.Done()
			proxies, err := fetchProxySource(src)
			results[i] = result{proxies, err, src}
		}(i, src)
	}
	wg.Wait()

	allSeen := make(map[string]struct{})
	var all []string
	var failed []string
	for _, r := range results {
		if r.err != nil {
			failed = append(failed, r.src)
			continue
		}
		for _, p := range r.proxies {
			if _, ok := allSeen[p]; ok {
				continue
			}
			allSeen[p] = struct{}{}
			all = append(all, p)
		}
	}

	if len(all) == 0 {
		return fmt.Errorf("proxy download: no valid proxies found (sources failed: %v)", failed)
	}

	content := strings.Join(all, "\n") + "\n"
	tmp := PROXY_FILE + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, PROXY_FILE)
}

var usernameRe = regexp.MustCompile(`^[a-z0-9._]{2,32}$`)

func allowedUsername(u string) bool {
	return usernameRe.MatchString(u)
}

func sendWebhook(client *http.Client, webhookURL, username string) {
	if webhookURL == "" {
		return
	}
	payload := map[string]interface{}{
		"embeds": []map[string]interface{}{
			{
				"description": fmt.Sprintf("``%s`` *is * ***available***", username),
				"color":       2829617,
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	req, err := http.NewRequest("POST", webhookURL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
}

func proxyForClient(pool *ProxyPool) (*url.URL, string) {
	p := pool.Next()
	if p == "" {
		return nil, ""
	}
	u, err := url.Parse(p)
	if err != nil {
		pool.MarkBad(p)
		return nil, ""
	}
	return u, p
}

func makeHTTPClient(proxyURL *url.URL) *http.Client {
	transport := &http.Transport{
		Proxy: func(r *http.Request) (*url.URL, error) {
			return proxyURL, nil
		},
		DialContext: (&net.Dialer{
			Timeout:   4 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   4 * time.Second,
		ResponseHeaderTimeout: time.Duration(REQUEST_TIMEOUT_SECS) * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DisableKeepAlives:     false,
	}
	return &http.Client{
		Timeout:   time.Duration(REQUEST_TIMEOUT_SECS) * time.Second,
		Transport: transport,
	}
}

func isProxyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"proxyconnect",
		"proxy authentication",
		"bad gateway",
		"forbidden",
		"tunnel",
		"connect:",
		"connection refused",
		"connection reset",
		"no route to host",
		"network is unreachable",
		"i/o timeout",
		"eof",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

func checkOnce(ctx context.Context, client *http.Client, username string) (available *bool, retryable bool, badProxy bool) {
	body := []byte(fmt.Sprintf("{\"username\":%q}", username))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ENDPOINT, bytes.NewReader(body))
	if err != nil {
		return nil, false, false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36")
	req.Header.Set("Origin", "https://discord.com")
	req.Header.Set("Referer", "https://discord.com/")

	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, false, false
		}
		return nil, true, isProxyError(err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case 200:
		var dr DiscordResp
		if err := json.NewDecoder(resp.Body).Decode(&dr); err != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			return nil, true, false
		}
		if dr.Taken == nil {
			return nil, true, false
		}
		v := !*dr.Taken
		return &v, false, false

	case 400:
		// Invalid username (reserved word, bad length/chars, etc.). Not retryable.
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, false, false

	case 401, 403, 407:
		// bad proxy/auth/block
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, true, true

	case 429:
		ra := strings.TrimSpace(resp.Header.Get("Retry-After"))
		_, _ = io.Copy(io.Discard, resp.Body)
		if secs, err := strconv.Atoi(ra); err == nil && secs > 0 {
			if secs > 15 {
				secs = 15
			}
			select {
			case <-ctx.Done():
				return nil, false, false
			case <-time.After(time.Duration(secs) * time.Second):
			}
		}
		return nil, true, false

	case 409, 500, 502, 503, 504, 520, 521, 522, 523, 524:
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, true, false

	default:
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, true, false
	}
}

func appendToFile(path string, lines []string) {
	if len(lines) == 0 {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, l := range lines {
		_, _ = w.WriteString(l + "\n")
	}
	_ = w.Flush()
}

// List iteration
func iterFromList() []string {
	f, err := os.Open(LIST_FILE)
	if err != nil {
		fmt.Println(cInfo(fmt.Sprintf("`%s` not found. Put one username per line.", LIST_FILE)))
		return nil
	}
	defer f.Close()
	seen := make(map[string]struct{})
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		u := strings.ToLower(strings.TrimSpace(sc.Text()))
		if u == "" {
			continue
		}
		if !allowedUsername(u) {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	return out
}

func loadListInteractive() bool {
	home, _ := os.UserHomeDir()
	dirs := []string{".", home + "/Downloads"}
	type candidate struct {
		path  string
		lines int
	}
	var found []candidate
	seen := make(map[string]bool)

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".txt") {
				continue
			}
			base := e.Name()
			if strings.EqualFold(base, PROXY_FILE) || strings.EqualFold(base, OUTPUT_FILE) ||
				strings.EqualFold(base, WORDS_FILE) || strings.EqualFold(base, LIST_FILE) {
				continue
			}
			p := filepath.Join(dir, base)
			abs, _ := filepath.Abs(p)
			if seen[abs] {
				continue
			}
			seen[abs] = true

			lines := 0
			first := ""
			if f, err := os.Open(p); err == nil {
				sc := bufio.NewScanner(f)
				sc.Buffer(make([]byte, 1024*64), 1024*64)
				for sc.Scan() {
					line := strings.TrimSpace(sc.Text())
					if line == "" {
						continue
					}
					if first == "" {
						first = line
					}
					lines++
				}
				f.Close()
			}
			// Skip files that look like proxy lists (ip:port)
			if strings.Contains(first, ":") && !strings.Contains(first, "@") && !strings.Contains(first, " ") {
				// heuristic: looks like host:port
				parts := strings.SplitN(first, ":", 2)
				if len(parts) == 2 && len(parts[0]) >= 1 {
					// likely proxy list; skip
					continue
				}
			}
			found = append(found, candidate{p, lines})
		}
	}

	if len(found) == 0 {
		fmt.Println(stepLine("!", "NONE", "No .txt files found in current folder or Downloads.", 255, 170, 60, 255, 120, 60))
		return false
	}

	fmt.Println(stepLine("◆", "LOAD", "Choose a list file:", 0, 200, 255, 170, 220, 255))
	fmt.Println()
	fmt.Printf("  %s[0]%s   %s (current)\n", rgb(0, 255, 128), X, LIST_FILE)
	for i, c := range found {
		fmt.Printf("  %s[%d]%s   %-45s %s%d lines%s\n", rgb(0, 255, 128), i+1, X, filepath.Base(c.path), rgb(150, 150, 150), c.lines, X)
	}
	fmt.Printf("\n  %s choice (0 to keep list.txt, q to cancel) > %s", rgb(0, 255, 128), X)

	in := readLine()
	if in == "" || in == "0" {
		fmt.Println(stepLine("=", "KEEP", "Keeping current list.txt", 140, 140, 155, 190, 190, 205))
		return true
	}
	if strings.EqualFold(in, "q") {
		return false
	}
	idx, err := strconv.Atoi(in)
	if err != nil || idx < 1 || idx > len(found) {
		fmt.Println(stepLine("!", "BAD", "Invalid choice.", 255, 90, 90, 255, 160, 120))
		return false
	}

	data, err := os.ReadFile(found[idx-1].path)
	if err != nil {
		fmt.Println(stepLine("!", "ERR", "Could not read that file.", 255, 90, 90, 255, 160, 120))
		return false
	}
	if err := os.WriteFile(LIST_FILE, data, 0644); err != nil {
		fmt.Println(stepLine("!", "ERR", "Could not write list.txt.", 255, 90, 90, 255, 160, 120))
		return false
	}
	fmt.Println(stepLine("✓", "LOAD", "list.txt loaded from "+filepath.Base(found[idx-1].path)+" ("+strconv.Itoa(found[idx-1].lines)+" lines)", 46, 220, 120, 200, 255, 220))
	return true
}

func sourceFromSlice(slice []string) func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		for _, u := range slice {
			select {
			case <-ctx.Done():
				return
			case ch <- u:
			}
		}
	}
}

func shuffleAndStream(ctx context.Context, ch chan<- string, combos []string, label string) {
	fmt.Println(cInfo(fmt.Sprintf("Generating %s...", label)))
	fmt.Println(cInfo("Shuffling..."))
	rand.Shuffle(len(combos), func(i, j int) {
		combos[i], combos[j] = combos[j], combos[i]
	})
	for _, u := range combos {
		select {
		case <-ctx.Done():
			return
		case ch <- u:
		}
	}
}

func allCombos(alphabet string, length int) []string {
	n := len(alphabet)
	total := 1
	for i := 0; i < length; i++ {
		total *= n
	}
	combos := make([]string, 0, total)
	idx := make([]int, length)
	buf := make([]byte, length)
	for i := range buf {
		buf[i] = alphabet[0]
	}
	for {
		combos = append(combos, string(buf))
		// increment
		p := length - 1
		for p >= 0 {
			idx[p]++
			if idx[p] < n {
				buf[p] = alphabet[idx[p]]
				break
			}
			idx[p] = 0
			buf[p] = alphabet[0]
			p--
		}
		if p < 0 {
			break
		}
	}
	return combos
}

func sourceAll4CharRandom() func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		shuffleAndStream(ctx, ch, allCombos("abcdefghijklmnopqrstuvwxyz0123456789", 4), "1,679,616 combinations")
	}
}

func sourceAll4LettersRandom() func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		shuffleAndStream(ctx, ch, allCombos("abcdefghijklmnopqrstuvwxyz", 4), "456,976 combinations")
	}
}

func sourceAll3CharRandom() func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		shuffleAndStream(ctx, ch, allCombos("abcdefghijklmnopqrstuvwxyz0123456789._", 3), "54,872 combinations")
	}
}

func sourceAll3LettersRandom() func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		shuffleAndStream(ctx, ch, allCombos("abcdefghijklmnopqrstuvwxyz", 3), "17,576 combinations")
	}
}

func sourceEnglishWords() func(context.Context, chan<- string) {
	return func(ctx context.Context, ch chan<- string) {
		if _, err := os.Stat(WORDS_FILE); os.IsNotExist(err) {
			fmt.Println(cInfo("Downloading English wordlist (approx 4MB)..."))
			dlClient := &http.Client{Timeout: 60 * time.Second}
			resp, err := dlClient.Get("https://raw.githubusercontent.com/dwyl/english-words/master/words_alpha.txt")
			if err != nil {
				fmt.Println(cInfo("Error downloading wordlist: " + err.Error()))
				return
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				io.Copy(io.Discard, resp.Body)
				fmt.Println(cInfo(fmt.Sprintf("Error downloading wordlist: HTTP %d", resp.StatusCode)))
				return
			}
			tmp := WORDS_FILE + ".tmp"
			f, err := os.Create(tmp)
			if err != nil {
				io.Copy(io.Discard, resp.Body)
				fmt.Println(cInfo("Error creating words.txt: " + err.Error()))
				return
			}
			_, copyErr := io.Copy(f, resp.Body)
			closeErr := f.Close()
			if copyErr != nil || closeErr != nil {
				os.Remove(tmp)
				fmt.Println(cInfo("Error downloading wordlist."))
				return
			}
			if err := os.Rename(tmp, WORDS_FILE); err != nil {
				os.Remove(tmp)
				fmt.Println(cInfo("Error saving words.txt: " + err.Error()))
				return
			}
			fmt.Println(cInfo("Download complete."))
		}

		f, err := os.Open(WORDS_FILE)
		if err != nil {
			fmt.Println(cInfo("Error opening words.txt: " + err.Error()))
			return
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		for sc.Scan() {
			u := strings.ToLower(strings.TrimSpace(sc.Text()))
			if u == "" || !allowedUsername(u) {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case ch <- u:
			}
		}
	}
}

// Core logic
func runChecker(usernameSource func(context.Context, chan<- string), total int, proxies *ProxyPool, webhookURL string) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	workers := DEFAULT_CONCURRENCY
	direct := proxies.Len() == 0
	if direct {
		workers = DIRECT_CONCURRENCY
		fmt.Println(stepLine("!", "WARN", "No working proxies loaded. Running in direct mode (slow & rate-limit prone).", 255, 170, 60, 255, 120, 60))
	}

	var stats Stats
	var outMu sync.Mutex
	availBuf := make([]string, 0, BATCH_FLUSH)
	retryBuf := make([]string, 0, 1024)

	webhookClient := &http.Client{
		Timeout: time.Duration(REQUEST_TIMEOUT_SECS) * time.Second,
	}

	start := time.Now()

	if total > 0 {
		fmt.Println(cInfo(fmt.Sprintf("Checking %d usernames with %d workers and %d proxies...", total, workers, proxies.Len())))
	} else {
		fmt.Println(cInfo(fmt.Sprintf("Checking usernames with %d workers and %d proxies...", workers, proxies.Len())))
	}

	runPass := func(names []string, passWorkers int, useDirect bool, maxAttempts int) []string {
		if len(names) == 0 || ctx.Err() != nil {
			return nil
		}
		jobs := make(chan string, passWorkers*4)
		var wg sync.WaitGroup
		var unresolvedMu sync.Mutex
		var unresolved []string

		worker := func() {
			defer wg.Done()
			var client *http.Client
			var currentProxy string

			newClient := func() {
				if useDirect {
					client = makeHTTPClient(nil)
					currentProxy = ""
					return
				}
				u, p := proxyForClient(proxies)
				currentProxy = p
				client = makeHTTPClient(u)
			}
			newClient()

			for {
				select {
				case <-ctx.Done():
					return
				case u, ok := <-jobs:
					if !ok {
						return
					}

					var result *bool
					var retryable bool
					var badProxy bool

					for attempt := 0; attempt < maxAttempts; attempt++ {
						if ctx.Err() != nil {
							return
						}
						if !useDirect && currentProxy == "" {
							newClient()
							if currentProxy == "" {
								client = makeHTTPClient(nil)
							}
						}

						result, retryable, badProxy = checkOnce(ctx, client, u)
						if result != nil || !retryable {
							break
						}

						if badProxy && !useDirect && currentProxy != "" {
							proxies.MarkBad(currentProxy)
							newClient()
							continue
						}

						if !useDirect {
							// rotate immediately, no sleep: another proxy may work now
							newClient()
							continue
						}

						if ctx.Err() != nil {
							return
						}
						backoff := 0.8 + rand.Float64()*0.8 + float64(attempt)*0.4
						select {
						case <-ctx.Done():
							return
						case <-time.After(time.Duration(backoff * float64(time.Second))):
						}
					}

					if result == nil {
						if retryable {
							unresolvedMu.Lock()
							unresolved = append(unresolved, u)
							unresolvedMu.Unlock()
						} else {
							atomic.AddInt32(&stats.Checked, 1)
							atomic.AddInt32(&stats.Skipped, 1)
						}
						continue
					}

					atomic.AddInt32(&stats.Checked, 1)
					if *result {
						atomic.AddInt32(&stats.Available, 1)
						outMu.Lock()
						fmt.Println(cAvailable(u))
						availBuf = append(availBuf, u)
						if len(availBuf) >= BATCH_FLUSH {
							appendToFile(OUTPUT_FILE, availBuf)
							availBuf = availBuf[:0]
						}
						outMu.Unlock()
						if webhookURL != "" {
							go sendWebhook(webhookClient, webhookURL, u)
						}
					} else {
						atomic.AddInt32(&stats.Taken, 1)
						outMu.Lock()
						fmt.Println(cTaken(u))
						outMu.Unlock()
					}
				}
			}
		}

		for i := 0; i < passWorkers; i++ {
			wg.Add(1)
			go worker()
		}
		go func() {
			defer close(jobs)
			for _, u := range names {
				select {
				case <-ctx.Done():
					return
				case jobs <- u:
				}
			}
		}()
		wg.Wait()
		return unresolved
	}

	// Pass 1: consume source in chunks to keep memory bounded.
	const chunkSize = 5000
	chunk := make([]string, 0, chunkSize)
	flushChunk := func() {
		if len(chunk) == 0 || ctx.Err() != nil {
			chunk = chunk[:0]
			return
		}
		unresolved := runPass(chunk, workers, direct, 5)
		if len(unresolved) > 0 {
			outMu.Lock()
			retryBuf = append(retryBuf, unresolved...)
			outMu.Unlock()
		}
		chunk = chunk[:0]
	}

	// Feed from source

	// Stream source directly into chunks
	srcChan := make(chan string, workers*4)
	go func() {
		defer close(srcChan)
		usernameSource(ctx, srcChan)
	}()
	for u := range srcChan {
		chunk = append(chunk, u)
		if len(chunk) >= chunkSize {
			flushChunk()
		}
	}
	flushChunk()

	// Retry unresolved names until resolved or interrupted.
	outMu.Lock()
	unresolved := append([]string(nil), retryBuf...)
	retryBuf = retryBuf[:0]
	outMu.Unlock()

	round := 0
	for len(unresolved) > 0 && ctx.Err() == nil {
		round++
		if !direct {
			fmt.Println(cInfo(fmt.Sprintf("Retry round %d: %d unresolved, refreshing proxies...", round, len(unresolved))))
			if err := downloadProxies(); err == nil {
				fresh := loadProxies()
				if len(fresh) > 0 {
					proxies.Reload(fresh)
				}
			}
			prev := len(unresolved)
			unresolved = runPass(unresolved, 400, false, 8)
			if len(unresolved) == 0 {
				break
			}

			// If proxy rounds are stuck, make slow direct progress on a small batch.
			if len(unresolved) == prev {
				batchSize := len(unresolved)
				if batchSize > 200 {
					batchSize = 200
				}
				fmt.Println(cInfo(fmt.Sprintf("Direct probe for %d unresolved names...", batchSize)))
				probe := append([]string(nil), unresolved[:batchSize]...)
				rest := append([]string(nil), unresolved[batchSize:]...)
				still := runPass(probe, DIRECT_CONCURRENCY, true, 5)
				unresolved = append(rest, still...)
			}

			if len(unresolved) > 0 {
				select {
				case <-ctx.Done():
				case <-time.After(3 * time.Second):
				}
			}
		} else {
			fmt.Println(cInfo(fmt.Sprintf("Retry round %d: %d unresolved (direct mode)...", round, len(unresolved))))
			prev := len(unresolved)
			unresolved = runPass(unresolved, DIRECT_CONCURRENCY, true, 5)
			if len(unresolved) > 0 && len(unresolved) == prev {
				select {
				case <-ctx.Done():
				case <-time.After(10 * time.Second):
				}
			}
		}
	}

	// Anything still unresolved after interruption counts as error.
	if len(unresolved) > 0 {
		atomic.AddInt32(&stats.Errors, int32(len(unresolved)))
		atomic.AddInt32(&stats.Checked, int32(len(unresolved)))
	}

	outMu.Lock()
	if len(availBuf) > 0 {
		appendToFile(OUTPUT_FILE, availBuf)
	}
	checked := atomic.LoadInt32(&stats.Checked)
	avail := atomic.LoadInt32(&stats.Available)
	taken := atomic.LoadInt32(&stats.Taken)
	errs := atomic.LoadInt32(&stats.Errors)
	skipped := atomic.LoadInt32(&stats.Skipped)
	elapsed := time.Since(start).Seconds()
	rate := 0.0
	if elapsed > 0 {
		rate = float64(checked) / elapsed
	}
	fmt.Println()
	fmt.Println(G + " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" + X)
	if ctx.Err() != nil {
		fmt.Println(cInfo("Stopped."))
	} else {
		fmt.Println(cInfo("Done."))
	}
	fmt.Println(cInfo(fmt.Sprintf("Checked: %d | Available: %d | Taken: %d | Errors: %d | Skipped: %d | Time: %.1fs | %.0f/s", checked, avail, taken, errs, skipped, elapsed, rate)))
	fmt.Println(cInfo(fmt.Sprintf("Results saved to %s", OUTPUT_FILE)))
	outMu.Unlock()
}

// Main entry
func countNonEmptyLines(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n := 0
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			n++
		}
	}
	return n
}

func main() {
	enableANSIColors()
	rand.Seed(time.Now().UnixNano())

	cfg := loadConfig()
	webhookURL := strings.TrimSpace(cfg.WebhookURL)

	oldCount := countNonEmptyLines(PROXY_FILE)

	fmt.Println(stepLine("◆", "SYNC", "Updating proxy list from GitHub...", 0, 200, 255, 170, 220, 255))
	if err := downloadProxies(); err != nil {
		fmt.Println(stepLine("!", "WARN", "Failed to download proxies, using local file: "+err.Error(), 255, 170, 60, 255, 120, 60))
	} else {
		newCount := countNonEmptyLines(PROXY_FILE)
		diff := newCount - oldCount
		fmt.Println(stepLine("✓", "DONE", fmt.Sprintf("Proxy list updated (%d total)", newCount), 46, 220, 120, 200, 255, 220))
		if diff > 0 {
			fmt.Println(stepLine("+", "ADD", fmt.Sprintf("%d proxies added", diff), 46, 220, 120, 200, 255, 220))
		} else if diff < 0 {
			fmt.Println(stepLine("-", "DEL", fmt.Sprintf("%d proxies removed", -diff), 255, 90, 90, 255, 160, 120))
		} else {
			fmt.Println(stepLine("=", "SAME", "No changes", 140, 140, 155, 190, 190, 205))
		}
	}

	proxies := loadProxies()
	pp := &ProxyPool{proxies: proxies, dead: make(map[string]bool)}

	// Refresh proxies every 5 minutes (like proxifly/free-proxy-list)
	go refreshProxies(pp)

	// truncate output file
	_ = os.WriteFile(OUTPUT_FILE, []byte{}, 0644)

	fmt.Println()
	banner := `
  ___    ___ ________  ________  ________   ___  ________  _______   ________     
 |\  \  /  /|\   __  \|\   ____\|\   ___  \|\  \|\   __  \|\  ___ \ |\   ___ \    
 \ \  \/  / | \  \|\  \ \  \___|\ \  \\ \  \ \  \ \  \|\  \ \   __/|\ \  \_|\ \   
  \ \    / / \ \   ____\ \_____  \ \  \\ \  \ \  \ \   ____\ \  \_|/_\ \  \ \\ \  
   /     \/   \ \  \___|\|____|\  \ \  \\ \  \ \  \ \  \___|\ \  \_|\ \ \  \_\\ \ 
  /  /\   \    \ \__\     ____\_\  \ \__\\ \__\ \__\ \__\    \ \_______\ \_______\
 /__/ /\ __\    \|__|    |\_________\|__| \|__|\|__|\|__|     \|_______|\|_______|
 |__|/ \|__|             \|_________|                                             `

	lines := strings.Split(banner, "\n")
	for _, line := range lines {
		// Gradient from Green (0, 255, 0) to White (255, 255, 255)
		fmt.Println("  " + fade(line, 0, 255, 128, 255, 255, 255))
	}

	fmt.Println("\n  " + rgb(100, 100, 100) + "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" + X)
	fmt.Printf("                                     %sdev by @ykgtteh%s\n", rgb(150, 150, 150), X)

	fmt.Printf("\n  %s Select Mode:%s\n", rgb(0, 255, 128), X)

	fmt.Printf("  %s[0]%s %-30s\n", rgb(255, 200, 60), X, "Load a list file")

	options := []string{
		"Check from list.txt",
		"Check ALL 4-char [a-z0-9]",
		"Check ONLY 4-letter [a-z]",
		"English Words Mode",
		"Check ALL 3-char [a-z0-9._]",
		"Check ONLY 3-letter [a-z]",
	}

	for i, opt := range options {
		fmt.Printf("  %s[%d]%s %-30s", rgb(0, 255, 128), i+1, X, opt)
		if (i+1)%2 == 0 {
			fmt.Println()
		}
	}

	fmt.Printf("\n\n  %s choice > %s", rgb(0, 255, 128), X)

	choice := readLine()

	fmt.Println()
	fmt.Println(G + " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" + X)
	fmt.Println()

	switch choice {
	case "0":
		if loadListInteractive() {
			usernames := iterFromList()
			if len(usernames) == 0 {
				fmt.Println(stepLine("!", "EMPTY", "No valid usernames found in list.txt", 255, 90, 90, 255, 160, 120))
				return
			}
			runChecker(sourceFromSlice(usernames), len(usernames), pp, webhookURL)
		}
	case "1":
		usernames := iterFromList()
		if len(usernames) == 0 {
			fmt.Println(cInfo("No valid usernames found in list.txt"))
			return
		}
		runChecker(sourceFromSlice(usernames), len(usernames), pp, webhookURL)
	case "2":
		fmt.Println(cInfo("This will stream through 1,679,616 combos in random order. You can Ctrl+C anytime."))
		runChecker(sourceAll4CharRandom(), 1679616, pp, webhookURL)
	case "3":
		fmt.Println(cInfo("This will stream through 456,976 combos in random order. You can Ctrl+C anytime."))
		runChecker(sourceAll4LettersRandom(), 456976, pp, webhookURL)
	case "4":
		fmt.Println(cInfo("Loading English dictionary. This might take a second..."))
		runChecker(sourceEnglishWords(), 0, pp, webhookURL)
	case "5":
		fmt.Println(cInfo("This will stream through 54,872 combos in random order. You can Ctrl+C anytime."))
		runChecker(sourceAll3CharRandom(), 54872, pp, webhookURL)
	case "6":
		fmt.Println(cInfo("This will stream through 17,576 combos in random order. You can Ctrl+C anytime."))
		runChecker(sourceAll3LettersRandom(), 17576, pp, webhookURL)
	default:
		fmt.Println(cInfo("Invalid choice, defaulting to option 1 (list.txt)."))
		usernames := iterFromList()
		if len(usernames) == 0 {
			fmt.Println(cInfo("No valid usernames found in list.txt"))
			return
		}
		runChecker(sourceFromSlice(usernames), len(usernames), pp, webhookURL)
	}
}
