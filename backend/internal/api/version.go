package api

import (
	"encoding/json"
	"net/http"
)

// version reports the deployed build commit without requiring authentication.
func (s *Server) version(w http.ResponseWriter, r *http.Request) {
	commit := s.BuildCommit
	if commit == "" {
		commit = "dev"
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]string{"commit": commit})
}
