package proxy

import (
	"log"
	"net"
	"net/http"
	"strings"
	"time"
	"io"

	"github.com/student-ankitpandit/bmo-rp/internal/config"
	loadBalancer "github.com/student-ankitpandit/bmo-rp/internal/loadBalancer"
	"golang.org/x/time/rate"
)

var limiter = rate.NewLimiter(10, 20)

func Proxy(lb *loadBalancer.LoadBalancer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Rate limit exceeded, try again later", http.StatusTooManyRequests)
			return
		}

		token := r.Header.Get("Authorization")
		if token == "" || token != config.LoadConfig().Secret_Token {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if !limiter.Allow() {
			http.Error(w, "Rate limit exceeded, try again later", http.StatusTooManyRequests)
			return
		}

		if lb == nil {
			http.Error(w, "Load balancer not initialized", http.StatusInternalServerError)
			return
		}

		serverUrl, err := lb.GetNextServer()
		if err != nil {
			log.Printf("Error getting next server: %v", err)
			http.Error(w, "Failed to get next server", http.StatusInternalServerError)
			return
		}

		log.Printf("Forwarding request to %s, at %s", serverUrl.String(), time.Now().Format(time.RFC3339))

		targetUrl := serverUrl
		targetUrl.Path = r.URL.Path
		targetUrl.RawQuery = r.URL.RawQuery
		targetUrl.RawPath = r.URL.RawPath

		outgoingReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetUrl.String(), r.Body)
		if err != nil {
			log.Printf("Error creating outgoing request: %v", err)
			http.Error(w, "Failed to create outgoing request", http.StatusInternalServerError)
			return
		}

		outgoingReq.ContentLength = r.ContentLength
		outgoingReq.Header = r.Header.Clone()
		removeHopByHopHeaders(outgoingReq.Header)

		clientIP, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			if prior := outgoingReq.Header.Get("X-Forwarded-For"); prior != "" {
				outgoingReq.Header.Set("X-Forwarded-For", prior+", "+clientIP)
			} else {
				outgoingReq.Header.Set("X-Forwarded-For", clientIP)
			}
		}

		originServerRes, err := http.DefaultClient.Do(outgoingReq)
		if err != nil {
			log.Printf("Error forwarding request to origin server %s: %v", serverUrl.String(), err)
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
			return
		}
		defer originServerRes.Body.Close()

		//removing the headers first because we don't want the unwanted header to be sent in the client response.
		removeHopByHopHeaders(originServerRes.Header)
		
		for header, values := range originServerRes.Header {
			for _, value := range values {
				w.Header().Add(header, value)
			}
		}

		w.WriteHeader(originServerRes.StatusCode)
		if _, err := io.Copy(w, originServerRes.Body); err != nil {
			log.Printf("Error copying response body to client: %v", err)
		}
	}
}

func removeHopByHopHeaders(header http.Header) {
	for _, connectionHeader := range header.Values("Connection") {
		for _, hName := range strings.Split(connectionHeader, ",") {
			header.Del(strings.TrimSpace(hName))
		}
	}
		for _, hName := range []string{
		"Connection",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Authorization",
		"Poor-Connection",
		"TE",
		"Trailer",
		"Transfer-Encoding",
		"Upgrade",
	} {
		header.Del(hName)
	}
}

	