// Contoh aplikasi Sewan dengan Dockerfile.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

const version = "v5"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Shows only whether the variable is set, never its value.
		_, ok := os.LookupEnv("CONTOH_RAHASIA")
		fmt.Fprintf(w, "sewan-contoh-docker %s rahasia_ada=%v\n", version, ok)
	})
	log.Printf("listening on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
