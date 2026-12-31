package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"portfolio/models"
)

// buildStatic renders the same pages the server serves into dir, for a static
// host (Cloudflare Pages):
//
//	index.html   -> /     (English)
//	pt.html      -> /pt   (Pages serves /pt from pt.html)
//	404.html     -> any unknown path gets a real 404 (without it Pages would
//	                answer every path with index.html)
//	static/      -> /static/...
//	_headers     -> the security headers and cache rules of the Go server
func buildStatic(s *server, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	pages := map[string]string{"index.html": "en", "pt.html": "pt"}
	for name, lang := range pages {
		var buf bytes.Buffer
		if err := s.templates.ExecuteTemplate(&buf, "index.html", models.BuildPageData(s.career, lang, localProfileImage)); err != nil {
			return fmt.Errorf("render %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "404.html"), []byte(notFoundHTML), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "_headers"), []byte(headersFile()), 0o644); err != nil {
		return err
	}
	return copyDir(staticDir, filepath.Join(dir, "static"))
}

func headersFile() string {
	return "/*\n" +
		"  X-Content-Type-Options: nosniff\n" +
		"  X-Frame-Options: DENY\n" +
		"  Strict-Transport-Security: " + strictTransportSecurity + "\n" +
		"  Referrer-Policy: strict-origin-when-cross-origin\n" +
		"  Content-Security-Policy: " + contentSecurityPolicy + "\n" +
		"/static/*\n" +
		"  Cache-Control: public, max-age=86400\n"
}

const notFoundHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Page not found</title>
  <link rel="stylesheet" href="/static/css/style.css" />
</head>
<body>
  <main class="not-found">
    <h1>This page does not exist</h1>
    <p><a href="/">Go to the home page</a></p>
    <p lang="pt-BR">Esta página não existe. <a href="/pt">Ir para o início</a></p>
  </main>
</body>
</html>
`

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil // no symlinks or devices in the output
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}
