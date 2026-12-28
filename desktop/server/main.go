package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sharellm/core"
)

func main() {
	addr := flag.String("listen", "127.0.0.1:8080", "HTTP listen address")
	token := os.Getenv("SHARELLM_NODE_TOKEN")
	gen := flag.Bool("generate-token", false, "Print a new node token and exit")
	flag.Parse()
	if *gen {
		fmt.Println(core.Secret())
		return
	}
	if token == "" {
		token = core.Secret()
		fmt.Println("Temporary node token:", token)
	}
	srv := core.Server(core.New(token))
	srv.Addr = *addr
	log.Print("ShareLLM listening on ", *addr)
	log.Fatal(srv.ListenAndServe())
}
