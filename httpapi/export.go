package httpapi

import (
	"net/http"
)

// HealthHandler 暴露 /health 处理函数，供测试与自定义路由复用。
func (s *Server) HealthHandler(w http.ResponseWriter, r *http.Request) { s.handleHealth(w, r) }

// NodesHandler 暴露 /v1/nodes 处理函数。
func (s *Server) NodesHandler(w http.ResponseWriter, r *http.Request) { s.handleNodes(w, r) }

// LocateHandler 暴露 /v1/locate 处理函数。
func (s *Server) LocateHandler(w http.ResponseWriter, r *http.Request) { s.handleLocate(w, r) }

// MigrateHandler 暴露 /v1/migrate 处理函数。
func (s *Server) MigrateHandler(w http.ResponseWriter, r *http.Request) { s.handleMigrate(w, r) }

// IndexHandler 暴露 / 处理函数。
func (s *Server) IndexHandler(w http.ResponseWriter, r *http.Request) { s.handleIndex(w, r) }

// Handler 返回内部 mux，供测试与需要整体注入中间件的场景使用。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/nodes", s.handleNodes)
	mux.HandleFunc("/v1/locate", s.handleLocate)
	mux.HandleFunc("/v1/migrate", s.handleMigrate)
	mux.HandleFunc("/", s.handleIndex)
	return mux
}
