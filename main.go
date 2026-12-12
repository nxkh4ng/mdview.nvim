package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mdview.nvim/broker"
	"mdview.nvim/render"
	"mdview.nvim/web"
)

var version = "dev"

func main() {
	host := flag.String("host", "127.0.0.1", "listen host")
	port := flag.Int("port", 0, "listen port (0 = random)")
	browser := flag.String("browser", "", "browser command")
	maxBodySize := flag.Int("max-body-size", 10, "max request body size in MB")
	renderTimeout := flag.Int("render-timeout", 10, "max render time in seconds")
	versionFlag := flag.Bool("version", false, "print current version")

	flag.Parse()

	if *versionFlag {
		fmt.Printf("mdview %s\n", version)
		os.Exit(0)
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	if *port == 0 {
		tcpAddr, ok := listener.Addr().(*net.TCPAddr)
		if !ok {
			log.Fatal("unexpected address type")
		}
		*port = tcpAddr.Port
	}
	fmt.Printf("PORT:%d\n", *port)

	// Open browser
	url := fmt.Sprintf("http://%s:%d", *host, *port)
	openBrowser(url, *browser)

	hub := broker.New()
	renderer := render.New()

	srv := &http.Server{
		Handler: web.New(hub, renderer, web.Config{
			MaxBodyMB:     *maxBodySize,
			RenderTimeout: time.Duration(*renderTimeout) * time.Second,
		}),
		// SSE streams are long-lived, so only the header read is bounded.
		ReadHeaderTimeout: 5 * time.Second,
	}
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-quit
		fmt.Println("shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
