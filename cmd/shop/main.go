// Command shop runs the in-memory online shop HTTP service.
package main

import (
	"log"
	"net/http"

	"ulai-demo/internal/shop"
)

func main() {
	log.Fatal(http.ListenAndServe(":9200", shop.NewHandler()))
}
