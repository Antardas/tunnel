package main

import (
	"antardas/tcp-tunnel/internal/client"
	"flag"
	"fmt"
	"os"
)

func main() {
	clientId := flag.String("id", "", "Tunnel Client ID")
	token := flag.String("token", "", "Tunnel token")
	flag.Parse()

	if *clientId == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "Error: client ID & Token is required")
		os.Exit(1)
	}
	client.Connect(*clientId, *token)

}
