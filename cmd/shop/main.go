// Command shop is an in-memory online shop HTTP service.
package main

import (
	"log"
	"net/http"
)

func newServer() http.Handler {
	return http.NewServeMux()
}

func main() {
	log.Fatal(http.ListenAndServe(":9200", newServer()))
}
