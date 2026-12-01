// Command shop runs the in-memory online shop HTTP service.
package main

import (
	"log"
	"net/http"
	"os"

	"ulai-demo/internal/shop"
)

func main() {
	addr := shop.Addr(os.Getenv("PORT"))
	log.Printf("shop listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, shop.NewHandler()))
}
