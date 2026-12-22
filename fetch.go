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

const userAgent = "marbella-cli/" + version + " (+https://github.com/wiyarmir/marbella-cli)"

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

func do(req *http.Request) ([]byte, *url.URL, error) {
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%s: HTTP %d", req.URL, resp.StatusCode)
	}
	return body, resp.Request.URL, nil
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
