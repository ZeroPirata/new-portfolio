package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"portfolio/models"
)

const (
	localProfileImage = "/static/images/profile.jpg"
	careerJSONPath    = "career.json"
	templatesGlob     = "templates/*.html"
	staticDir         = "static"

	// Shared by the Go server and the static build's _headers file.
	contentSecurityPolicy = "default-src 'self'; " +
		"style-src 'self'; " +
		"font-src 'self'; " +
		"img-src 'self' https://media.licdn.com; " +
		"script-src 'self'"

	// Um ano de HTTPS obrigatório neste domínio (sem os subdomínios).
	strictTransportSecurity = "max-age=31536000"
)

func listenAddr() string {
	if p := os.Getenv("PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}

type server struct {
	career    models.Career
	templates *template.Template
}

func main() {
	buildDir := flag.String("build", "", "generate the static site into this directory and exit (Cloudflare Pages)")
	flag.Parse()

	raw, err := os.ReadFile(careerJSONPath)
	if err != nil {
		log.Fatalf("read %s: %v", careerJSONPath, err)
	}

	var career models.Career
	if err := json.Unmarshal(raw, &career); err != nil {
		log.Fatalf("parse career.json: %v", err)
	}
	career.Contact.Phone = os.Getenv("PHONE_NUMBER")

	tmpl, err := template.New("").Funcs(templateFuncs()).ParseGlob(templatesGlob)
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	s := &server{career: career, templates: tmpl}

	if *buildDir != "" {
		if err := buildStatic(s, *buildDir); err != nil {
			log.Fatalf("build: %v", err)
		}
		log.Printf("static site written to %s", *buildDir)
		return
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler(staticDir)))
	mux.HandleFunc("/pt", s.handlePT)
	mux.HandleFunc("/", s.handleEN)

	addr := listenAddr()
	log.Printf("listening on http://localhost%s", addr)
	srv := &http.Server{
		Addr:         addr,
		Handler:      requestLogger(securityHeaders(mux)),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func (s *server) handleEN(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	s.render(w, models.BuildPageData(s.career, "en", localProfileImage))
}

func (s *server) handlePT(w http.ResponseWriter, r *http.Request) {
	s.render(w, models.BuildPageData(s.career, "pt", localProfileImage))
}

func (s *server) render(w http.ResponseWriter, data models.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	if err := s.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func staticHandler(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fs.ServeHTTP(w, r)
	})
}

func realIP(r *http.Request) string {
	if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", realIP(r), r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Strict-Transport-Security", strictTransportSecurity)
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"safeURL": func(s string) template.URL { return template.URL(s) },
		"asset":   assetURL,
		"photo":   photoURL,
		"join":    strings.Join,
	}
}

// photoURL versions the local photo like any other asset, so replacing the file is
// enough to change it for everyone. The external fallback is used as is.
func photoURL(src string) (template.URL, error) {
	path, local := strings.CutPrefix(src, "/static/")
	if !local {
		return template.URL(src), nil
	}
	url, err := assetURL(path)
	return template.URL(url), err
}

// assetURL adds a content hash to a static file's URL, so a new deploy is not
// served with the CSS or JS the browser cached from the previous one.
func assetURL(path string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(staticDir, path))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/static/%s?v=%x", path, sha256.Sum256(raw))[:len("/static/"+path+"?v=")+10], nil
}
