// Contoh aplikasi Sewan dengan Dockerfile.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

const version = "v3"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		// v3 is broken on purpose: the health check always fails.
		http.Error(w, "rusak", http.StatusInternalServerError)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Shows only whether the variable is set, never its value.
		_, ok := os.LookupEnv("CONTOH_RAHASIA")
		fmt.Fprintf(w, "sewan-contoh-docker %s rahasia_ada=%v\n", version, ok)
	})
	log.Printf("listening on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
