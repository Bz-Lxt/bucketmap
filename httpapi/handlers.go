package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/web"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	count, _ := s.eng.Nodes(r.Context())
	writeJSON(w, 200, map[string]any{
		"status": "ok",
		"nodes":  len(count),
		"stamp":  s.eng.StampNow(),
	})
}

func (s *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		nodes, err := s.eng.Nodes(r.Context())
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, nodes)
	case http.MethodPost:
		var body struct {
			Node   string `json:"node"`
			Weight int    `json:"weight"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		n, err := s.eng.Join(r.Context(), body.Node, body.Weight)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, n)
	case http.MethodDelete:
		node := strings.TrimSpace(r.URL.Query().Get("node"))
		if node == "" {
			writeJSON(w, 400, map[string]string{"error": "missing node"})
			return
		}
		if err := s.eng.Leave(r.Context(), node); err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "left", "node": node})
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

func (s *Server) handleLocate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	key := r.URL.Query().Get("key")
	if key == "" {
		writeJSON(w, 400, map[string]string{"error": "missing key"})
		return
	}
	if r.URL.Query().Get("batch") != "" {
		keys := splitKeys(r.URL.Query().Get("keys"))
		batch, _ := strconv.Atoi(r.URL.Query().Get("batch"))
		out, err := s.eng.LocateBatch(r.Context(), keys, batch)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, out)
		return
	}
	p, err := s.eng.Locate(r.Context(), key)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, p)
}

func (s *Server) handleMigrate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if from == "" {
		writeJSON(w, 400, map[string]string{"error": "missing from"})
		return
	}
	mig, err := s.eng.Migrate(r.Context(), from, to)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, mig)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(web.Index())
}

func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrExist:
		return 409
	case types.ErrEmpty:
		return 409
	case types.ErrCanceled:
		return 499
	default:
		return 500
	}
}

func splitKeys(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
