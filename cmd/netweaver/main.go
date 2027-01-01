package main

import (
	"flag"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/api"
	"github.com/linuxsuren/netweaver/internal/config"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/store"
	"github.com/linuxsuren/netweaver/internal/version"
	"log"
	"net/http"
	"time"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	path := flag.String("config", "configs/example.yaml", "config file")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.String())
		return
	}
	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(cfg.DataFile)
	if err != nil {
		log.Fatal(err)
	}
	srv := &api.Server{Store: st, Scanner: discovery.Scanner{Rules: cfg.AllowedTargets, Timeout: time.Duration(cfg.ProbeTimeoutMs) * time.Millisecond}, EnrollmentSecret: cfg.EnrollmentSecret, OperatorToken: cfg.OperatorToken}
	log.Printf("netweaver listening on %s", cfg.Listen)
	log.Fatal(http.ListenAndServe(cfg.Listen, srv.Handler()))
}
