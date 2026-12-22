package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

func userAgent() string {
	return "marbella-cli/" + version + " (+https://github.com/wiyarmir/marbella-cli)"
}

// Hosts. Variables so the tests can point them at a local server.
var (
	baseWeb  = "https://www.marbella.es"          // portal: noticias, agenda
	baseAyto = "https://ayuntamiento.marbella.es" // web corporativa: empleo, comunicados, normativa
	baseSede = "https://marbella.sedelectronica.es"
	baseCita = "https://citaprevia.marbella.es"
)

// The sede answers its front page with a redirect loop unless cookies are kept,
// and cita previa ties its form token to the session cookie.
var client = func() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Timeout: 30 * time.Second, Jar: jar}
}()

// maxBody caps what is read from a response; the largest page seen is under 1 MB.
const maxBody = 16 << 20

// do sends a request, trying once more after a network error or a 5xx. Every
// request here is a read, so repeating it is safe.
func do(req *http.Request) ([]byte, *url.URL, error) {
	req.Header.Set("User-Agent", userAgent())
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
			if req.GetBody != nil {
				req.Body, _ = req.GetBody()
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
		resp.Body.Close()
		switch {
		case err != nil:
			lastErr = err
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("%s: HTTP %d", req.URL, resp.StatusCode)
		case resp.StatusCode != http.StatusOK:
			return nil, nil, fmt.Errorf("%s: HTTP %d", req.URL, resp.StatusCode)
		default:
			return body, resp.Request.URL, nil
		}
	}
	return nil, nil, lastErr
}

// get returns the body and the final URL after redirects.
func get(u string) ([]byte, *url.URL, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, err
	}
	return do(req)
}

func postForm(u, referer string, form url.Values) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, u, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Referer", referer)
	body, _, err := do(req)
	return body, err
}
