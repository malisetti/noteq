package main

import (
	"embed"
	"flag"
	"log"
	"net/http"

	"github.com/onpremlink/onpremlink/out/noteq-v0.1.0/internal/api"
	"github.com/onpremlink/onpremlink/out/noteq-v0.1.0/internal/store"
)

//go:embed test.html
var testHTML embed.FS

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "notes.db", "sqlite database path")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	mux := http.NewServeMux()
	api.Register(mux, st)
	mux.HandleFunc("GET /", serveTestPage)

	log.Printf("noteq listening on %s (db=%s)", *addr, *dbPath)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

func serveTestPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := testHTML.ReadFile("test.html")
	if err != nil {
		http.Error(w, "test page missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}
