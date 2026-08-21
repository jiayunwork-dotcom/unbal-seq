package main

import (
	"embed"
	"flag"
	"log"
	"net/http"

	"unbal-seq/internal/web"
)

//go:embed web
var webFS embed.FS

//go:embed example/balanced.json
var balancedJSON []byte

//go:embed example/open-b.json
var openBJSON []byte

func main() {
	httpAddr := flag.String("http", ":8080", "serve the web console on this address (e.g. :8080)")
	flag.Parse()
	handler := web.NewServer(web.Assets{
		WebFS: webFS,
		Examples: map[string][]byte{
			"balanced": balancedJSON,
			"open-b":   openBJSON,
		},
	})
	log.Printf("unbal-seq web console on http://localhost%s", *httpAddr)
	if err := http.ListenAndServe(*httpAddr, handler); err != nil {
		log.Fatal(err)
	}
}
