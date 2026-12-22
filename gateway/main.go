package main

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"log"
	"net/http"
	"os"
	"radar/adapters"
	"radar/application"
	"radar/domain"
	"time"
)

func respond(w http.ResponseWriter, code int, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		switch err {
		case domain.Invalid:
			code = 422
		case domain.Conflict:
			code = 409
		case domain.Missing:
			code = 404
		default:
			log.Print(err)
			code = 503
			err = http.ErrServerClosed
		}
		v = map[string]string{"detail": err.Error()}
	}
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func main() {
	url := os.Getenv("GATEWAY_DATABASE_URL")
	if url == "" {
		url = "postgres://lab:localdemo@127.0.0.1:15432/lab?sslmode=disable"
	}
	store, err := adapters.Open(url)
	if err != nil {
		log.Fatal(err)
	}
	store.Start("127.0.0.1:9092")
	app := application.Service{Orders: store}
	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}, nil) })
	r.Post("/payments", func(w http.ResponseWriter, r *http.Request) {
		var o domain.Order
		if json.NewDecoder(r.Body).Decode(&o) != nil || uuid.Validate(o.ID) != nil {
			respond(w, 422, nil, domain.Invalid)
			return
		}
		o.ID = uuid.MustParse(o.ID).String()
		p, e := app.Submit(o)
		respond(w, 202, p, e)
	})
	r.Get("/payments", func(w http.ResponseWriter, r *http.Request) { p, e := store.List(); respond(w, 200, p, e) })
	r.Get("/payments/{key}", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "key")
		if uuid.Validate(id) != nil {
			respond(w, 422, nil, domain.Invalid)
			return
		}
		p, e := store.Find(id)
		respond(w, 200, p, e)
	})
	r.Post("/payments/{key}/review", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Decision string }
		id := chi.URLParam(r, "key")
		if json.NewDecoder(r.Body).Decode(&body) != nil || uuid.Validate(id) != nil {
			respond(w, 422, nil, domain.Invalid)
			return
		}
		p, e := app.Review(id, body.Decision)
		respond(w, 200, p, e)
	})
	server := http.Server{Addr: "127.0.0.1:8080", Handler: r, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
