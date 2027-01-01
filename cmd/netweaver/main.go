package main

import (
	"flag"
	"github.com/linuxsuren/netweaver/internal/api"
	"github.com/linuxsuren/netweaver/internal/config"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/store"
	"log"
	"net/http"
	"time"
)

func main() {
	path := flag.String("config", "configs/example.yaml", "config file")
	flag.Parse()
	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	srv := &api.Server{Store: store.New(), Scanner: discovery.Scanner{Rules: cfg.AllowedTargets, Timeout: time.Duration(cfg.ProbeTimeoutMs) * time.Millisecond}}
	log.Printf("netweaver listening on %s", cfg.Listen)
	log.Fatal(http.ListenAndServe(cfg.Listen, srv.Handler()))
}
