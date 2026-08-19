package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/bucketmap/engine"
)

// Server 是 bucketmap 的 HTTP 服务，挂载在固定的 5 个端点上。
type Server struct {
	eng  *engine.Engine
	addr string
	http *http.Server
}

// New 构造服务。addr 为空退化为 :8080。
func New(e *engine.Engine, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{eng: e, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/nodes", s.handleNodes)
	mux.HandleFunc("/v1/locate", s.handleLocate)
	mux.HandleFunc("/v1/migrate", s.handleMigrate)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// ListenAndServe 启动 HTTP 服务。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Addr 返回监听地址。
func (s *Server) Addr() string { return s.addr }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeText(w http.ResponseWriter, code int, v string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(v))
}
