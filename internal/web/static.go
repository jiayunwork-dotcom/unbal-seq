package web

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

var errNotFound = errors.New("example not found")

type examplesResponse struct {
	Balanced json.RawMessage `json:"balanced"`
	OpenB    json.RawMessage `json:"open-b"`
}

func (s *Server) handleExamples(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	balanced, ok := s.assets.Examples["balanced"]
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	openB, ok := s.assets.Examples["open-b"]
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, examplesResponse{
		Balanced: balanced,
		OpenB:    openB,
	})
}

func staticHandler(webFS fs.FS) http.Handler {
	if webFS == nil {
		return http.NotFoundHandler()
	}
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if clean == "." {
			clean = "index.html"
		}
		if _, err := fs.Stat(sub, clean); err != nil {
			clean = "index.html"
		}
		serveFile(w, r, sub, clean)
	})
}

func serveFile(w http.ResponseWriter, r *http.Request, root fs.FS, name string) {
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), rs)
}
