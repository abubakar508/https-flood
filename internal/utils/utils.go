// Package utils provides shared utilities for the flood tool:
// random user-agent generation, HTTP header generation, and URL parsing.
package utils

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Global random source
// ---------------------------------------------------------------------------
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// Intn is a convenience wrapper for rand.Intn
func Intn(n int) int {
	return rng.Intn(n)
}

// Choice returns a random element from a string slice.
func Choice(list []string) string {
	return list[rng.Intn(len(list))]
}

// ChoiceBool returns a random boolean.
func ChoiceBool() bool {
	return rng.Intn(2) == 0
}

// ---------------------------------------------------------------------------
// Accept header pool (matches the Python acceptall list)
// ---------------------------------------------------------------------------
var acceptAll = []string{
	"Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8\r\nAccept-Language: en-US,en;q=0.5\r\nAccept-Encoding: gzip, deflate\r\n",
	"Accept-Encoding: gzip, deflate\r\n",
	"Accept-Language: en-US,en;q=0.5\r\nAccept-Encoding: gzip, deflate\r\n",
	"Accept: text/html, application/xhtml+xml, application/xml;q=0.9, */*;q=0.8\r\nAccept-Language: en-US,en;q=0.5\r\nAccept-Charset: iso-8859-1\r\nAccept-Encoding: gzip\r\n",
	"Accept: application/xml,application/xhtml+xml,text/html;q=0.9, text/plain;q=0.8,image/png,*/*;q=0.5\r\nAccept-Charset: iso-8859-1\r\n",
	"Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8\r\nAccept-Encoding: br;q=1.0, gzip;q=0.8, *;q=0.1\r\nAccept-Language: utf-8, iso-8859-1;q=0.5,* ;q=0.1\r\nAccept-Charset: utf-8, iso-8859-1;q=0.5\r\n",
	"Accept: image/jpeg, application/x-ms-application, image/gif, application/xaml+xml, image/pjpeg, application/x-ms-xbap, application/x-shockwave-flash, application/msword, */*\r\nAccept-Language: en-US,en;q=0.5\r\n",
	"Accept: text/html, application/xhtml+xml, image/jxr, */*\r\nAccept-Encoding: gzip\r\nAccept-Charset: utf-8, iso-8859-1;q=0.5\r\nAccept-Language: utf-8, iso-8859-1;q=0.5, *;q=0.1\r\n",
	"Accept: text/html, application/xml;q=0.9, application/xhtml+xml, image/png, image/webp, image/jpeg, image/gif, image/x-xbitmap, */*;q=0.1\r\nAccept-Encoding: gzip\r\nAccept-Language: en-US,en;q=0.5\r\nAccept-Charset: utf-8, iso-8859-1;q=0.5\r\n",
	"Accept: text/html, application/xhtml+xml, application/xml;q=0.9, */*;q=0.8\r\nAccept-Language: en-US,en;q=0.5\r\n",
	"Accept-Charset: utf-8, iso-8859-1;q=0.5\r\nAccept-Language: utf-8, iso-8859-1;q=0.5, *;q=0.1\r\n",
	"Accept: text/html, application/xhtml+xml",
	"Accept-Language: en-US,en;q=0.5\r\n",
	"Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8\r\nAccept-Encoding: br;q=1.0, gzip;q=0.8, *;q=0.1\r\n",
	"Accept: text/plain;q=0.8,image/png,*/*;q=0.5\r\nAccept-Charset: iso-8859-1\r\n",
}

// ---------------------------------------------------------------------------
// Referer pool (matches the Python referers list)
// ---------------------------------------------------------------------------
var referers = []string{
	"https://www.google.com/search?q=",
	"https://check-host.net/",
	"https://www.facebook.com/",
	"https://www.youtube.com/",
	"https://www.fbi.com/",
	"https://www.bing.com/search?q=",
	"https://r.search.yahoo.com/",
	"https://www.cia.gov/index.html",
	"https://vk.com/profile.php?redirect=",
	"https://www.usatoday.com/search/results?q=",
	"https://help.baidu.com/searchResult?keywords=",
	"https://steamcommunity.com/market/search?q=",
	"https://www.ted.com/search?q=",
	"https://play.google.com/store/search?q=",
	"https://www.qwant.com/search?q=",
	"https://soda.demo.socrata.com/resource/4tka-6guv.json?$q=",
	"https://www.google.ad/search?q=",
	"https://www.google.ae/search?q=",
	"https://www.google.com.af/search?q=",
	"https://www.google.com.ag/search?q=",
	"https://www.google.com.ai/search?q=",
	"https://www.google.al/search?q=",
	"https://www.google.am/search?q=",
	"https://www.google.co.ao/search?q=",
}

// ---------------------------------------------------------------------------
// Random URL parameter value (matches Python's randomurl())
// ---------------------------------------------------------------------------

// RandomParam returns a random integer string used as a cache-busting URL parameter.
func RandomParam() string {
	return strconv.Itoa(Intn(271400281257))
}

// ---------------------------------------------------------------------------
// User-Agent generation (matches Python's getuseragent())
// ---------------------------------------------------------------------------

// GetUserAgent generates a random, realistic User-Agent string.
func GetUserAgent() string {
	platform := Choice([]string{"Macintosh", "Windows", "X11"})
	var os string
	switch platform {
	case "Macintosh":
		os = Choice([]string{"68K", "PPC", "Intel Mac OS X"})
	case "Windows":
		os = Choice([]string{
			"Win3.11", "WinNT3.51", "WinNT4.0", "Windows NT 5.0",
			"Windows NT 5.1", "Windows NT 5.2", "Windows NT 6.0",
			"Windows NT 6.1", "Windows NT 6.2", "Win 9x 4.90",
			"WindowsCE", "Windows XP", "Windows 7", "Windows 8",
			"Windows NT 10.0; Win64; x64",
		})
	case "X11":
		os = Choice([]string{"Linux i686", "Linux x86_64"})
	}

	browser := Choice([]string{"chrome", "firefox", "ie"})
	switch browser {
	case "chrome":
		webkit := strconv.Itoa(Intn(100) + 500)
		ver := fmt.Sprintf("%d.0%d.%d", Intn(99), Intn(9999), Intn(999))
		return fmt.Sprintf("Mozilla/5.0 (%s) AppleWebKit/%s.0 (KHTML, like Gecko) Chrome/%s Safari/%s", os, webkit, ver, webkit)
	case "firefox":
		year := Intn(6) + 2020
		month := Intn(12) + 1
		day := Intn(30) + 1
		gecko := fmt.Sprintf("%04d%02d%02d", year, month, day)
		ver := fmt.Sprintf("%d.0", Intn(72)+1)
		return fmt.Sprintf("Mozilla/5.0 (%s; rv:%s) Gecko/%s Firefox/%s", os, ver, gecko, ver)
	default: // ie
		ver := fmt.Sprintf("%d.0", Intn(99)+1)
		engine := fmt.Sprintf("%d.0", Intn(99)+1)
		token := ""
		if ChoiceBool() {
			token = Choice([]string{".NET CLR", "SV1", "Tablet PC", "Win64; IA64", "Win64; x64", "WOW64"}) + "; "
		}
		return fmt.Sprintf("Mozilla/5.0 (compatible; MSIE %s; %s; %sTrident/%s)", ver, os, token, engine)
	}
}

// ---------------------------------------------------------------------------
// Raw HTTP request header generation
// ---------------------------------------------------------------------------

// GenRequestHeader builds a raw HTTP/1.1 request header string.
// method is one of "get", "head", "post" (or "cc" which uses GET semantics).
func GenRequestHeader(method, target, path, cookies, postData string) string {
	switch method {
	case "get", "cc", "head":
		conn := "Connection: Keep-Alive\r\n"
		if cookies != "" {
			conn += "Cookies: " + cookies + "\r\n"
		}
		accept := Choice(acceptAll)
		referer := "Referer: " + Choice(referers) + target + path + "\r\n"
		ua := "User-Agent: " + GetUserAgent() + "\r\n"
		return referer + ua + accept + conn + "\r\n"

	case "post":
		body := postData
		if body == "" {
			buf := make([]byte, 16)
			rng.Read(buf)
			body = string(buf)
		}
		hostLine := "POST " + path + " HTTP/1.1\r\nHost: " + target + "\r\n"
		contentType := "Content-Type: application/x-www-form-urlencoded\r\nX-requested-with: XMLHttpRequest\r\n"
		refer := "Referer: http://" + target + path + "\r\n"
		ua := "User-Agent: " + GetUserAgent() + "\r\n"
		accept := Choice(acceptAll)
		length := fmt.Sprintf("Content-Length: %d\r\nConnection: Keep-Alive\r\n", len(body))
		if cookies != "" {
			length += "Cookies: " + cookies + "\r\n"
		}
		return hostLine + accept + refer + contentType + ua + length + "\r\n" + body + "\r\n\r\n"
	}
	return ""
}

// ---------------------------------------------------------------------------
// URL parsing (matches Python's ParseUrl)
// ---------------------------------------------------------------------------

// ParsedURL holds components extracted from a target URL.
type ParsedURL struct {
	Target   string
	Path     string
	Port     int
	Protocol string // "http" or "https"
}

// ParseURL splits a URL string into its components.
// Accepted forms: http://example.com/path, https://example.com:8443/path
func ParseURL(raw string) (ParsedURL, error) {
	raw = strings.TrimSpace(raw)
	var u ParsedURL
	u.Path = "/"
	u.Port = 80
	u.Protocol = "http"

	rest := raw
	if strings.HasPrefix(raw, "https://") {
		u.Protocol = "https"
		u.Port = 443
		rest = raw[8:]
	} else if strings.HasPrefix(raw, "http://") {
		rest = raw[7:]
	} else {
		return u, fmt.Errorf("that looks like not a correct url: missing http:// or https://")
	}

	parts := strings.SplitN(rest, "/", 2)
	website := parts[0]
	if len(parts) > 1 {
		u.Path = "/" + parts[1]
	}

	hostParts := strings.SplitN(website, ":", 2)
	u.Target = hostParts[0]
	if len(hostParts) > 1 {
		p, err := strconv.Atoi(hostParts[1])
		if err != nil {
			return u, fmt.Errorf("invalid port: %s", hostParts[1])
		}
		u.Port = p
	}

	return u, nil
}
