package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	target, _ := url.Parse("https://jsonplaceholder.typicode.com/users/1")
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Save original director
	originalDirector := proxy.Director

	proxy.Director = func(req *http.Request) {
		originalDirector(req) // keep default behavior

		req.Header.Set("X-Proxy-By", "My-Go-Proxy")
		req.Header.Set("User-Agent", "Mozilla/5.0") // helps bypass some CF rules
		req.Host = target.Host
	}

	// Modify Response BEFORE sending back to client
	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set("X-Modified-By", "My-Go-Proxy")
		return nil
	}

	log.Println("Proxy running on :8080")
	http.ListenAndServe(":8080", proxy)
}
