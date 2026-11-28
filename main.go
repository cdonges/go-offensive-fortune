package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

type pageData struct {
	Fortune template.HTML
}

func main() {
	fortuneDir := flag.String("dir", "/usr/share/games/fortunes/off/", "fortune directory")
	addr := flag.String("addr", ":6724", "listen address")
	flag.Parse()

	tmpl := template.Must(template.New("index").Parse(`<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <title>Offensive Fortune</title>
  <style>
    body {
      margin: 0;
      background-color: #101010;
      color: #ffffff;
      font-family: "Lucida Console", "Courier New", monospace;
      font-size: x-large;
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
    }
    .fortune {
      max-width: 80ch;
      padding: 2rem;
      line-height: 1.6;
      white-space: pre-wrap;
      text-align: center;
    }
  </style>
</head>
<body>
  <div class="fortune">{{.Fortune}}</div>
</body>
</html>`))

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		fortune, err := GetRandomFortune(*fortuneDir)
		if err != nil {
			http.Error(w, "failed to read fortune: "+err.Error(), http.StatusInternalServerError)
			return
		}

		data := pageData{
			Fortune: template.HTML(strings.ReplaceAll(fortune, "\n", "<br>")),
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("render template: %v", err)
		}
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:         *addr,
		Handler:      withRequestLogging(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Printf("listening on %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(body)
}

func withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}
		log.Printf("hit remote=%q method=%s path=%q status=%d duration=%s",
			r.RemoteAddr, r.Method, r.URL.RequestURI(), recorder.status, time.Since(started))
	})
}
