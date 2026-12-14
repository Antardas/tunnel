package main

import (
	"antardas/tcp-tunnel/internal/client"
	"flag"
	"fmt"
	"os"
)

func main() {
	clientId := flag.String("id", "", "Tunnel Client ID")
	flag.Parse()

	if *clientId == "" {
		fmt.Fprintln(os.Stderr, "Error: client ID is required")
		os.Exit(1)
	}
	client.Connect(*clientId)

}
