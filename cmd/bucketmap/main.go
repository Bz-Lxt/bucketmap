package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/engine"
	"github.com/Bz-Lxt/bucketmap/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
		web  = flag.String("web", "web", "static ui directory (reserved, embedded page is served)")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr, Web: *web}))
	if err != nil {
		log.Fatal(err)
	}
	eng, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer eng.Close()
	srv := httpapi.New(eng, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("bucketmap listen %s data=%s", cfg.Addr, cfg.Dir)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
