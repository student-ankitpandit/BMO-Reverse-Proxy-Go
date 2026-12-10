package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/student-ankitpandit/bmo-rp/internal/config"
	loadBalancer "github.com/student-ankitpandit/bmo-rp/internal/loadBalancer"
	"github.com/student-ankitpandit/bmo-rp/internal/proxy"
)

func main() {
	router := gin.Default()

	if err := godotenv.Load(); err != nil {
		log.Printf("Failed to load .env file: %v", err)
	}

	cfg := config.LoadConfig()

	originServerAddresses := strings.Split(os.Getenv("ORIGIN_SERVERS"), ",")
	if len(originServerAddresses) == 1 && originServerAddresses[0] == "" {
		originServerAddresses = make([]string, 5)
		for i := range originServerAddresses {
			originServerAddresses[i] = fmt.Sprintf("http://localhost:808%d", i)
		}
	}

	originServerUrls := make([]*url.URL, len(originServerAddresses))
	for i, originServerAddress := range originServerAddresses {
		parsedUrl, err := url.Parse(strings.TrimSpace(originServerAddress))
		if err != nil {
			log.Fatalf("Failed to parse origin server URL: %v", err)
			continue
		}
		if parsedUrl.Scheme == "" || parsedUrl.Host == "" {
			log.Fatalf("Origin server address must contain a valid scheme and host: %s", originServerAddress)
		}
		originServerUrls[i] = parsedUrl
	}

	lb := loadBalancer.NewLoadBalancer(originServerUrls)

	//just for testing purpose
	router.GET("/users", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello, World!",
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      proxy.Proxy(lb),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	go func(){
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %s\n", err)
		}
		log.Printf("server running on PORT %v", srv.Addr)
	}()

	quitNotify := make(chan os.Signal, 1)

	signal.Notify(quitNotify, os.Interrupt, syscall.SIGTERM)

	<-quitNotify

	log.Println("Shutting down server...")
}
