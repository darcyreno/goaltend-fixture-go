package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		who := r.Header.Get("X-Goaltend-User-Email") // set by the Goaltend proxy for signed-in members
		if who == "" {
			who = "(no Goaltend identity)"
		}
		log.Printf("GET %s from %s", r.URL.Path, who)
		fmt.Fprintf(w, "Goaltend Go fixture (push-to-deploy test)\nSigned in as: %s\nRequest: %s\n", who, uuid.NewString())
	})
	log.Printf("goaltend-fixture-go listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
