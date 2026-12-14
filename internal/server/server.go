package server

import (
	"antardas/tcp-tunnel/internal/auth"
	"antardas/tcp-tunnel/internal/protocol"
	"antardas/tcp-tunnel/internal/tunnel"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	tunnelConn = make(map[string]*TunnelConnection)
	tunnelMu   sync.Mutex
)

func Start(repo *tunnel.Repository) {
	listener, err := net.Listen("tcp", ":5135")
	if err != nil {
		panic(err)
	}

	go startHTTPServer(repo)

	defer listener.Close()

	fmt.Println("Server is listening 5135")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error", err)
			continue
		}
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		meta, _, err := protocol.ReadMessage(conn)
		if err != nil {
			fmt.Println("Error reading message from client:")
			conn.Close()
			continue
		}

		if meta.Type != "init" {
			fmt.Println("Rejected: expected init message")
			conn.Close()
			continue
		}

		if meta.ClientId == "" || meta.Token == "" {
			fmt.Println("Rejected: ClientId and Token are required")
			conn.Close()
			continue
		}

		hashedToken := auth.HashToken(meta.Token)
		tunnel, err := repo.GetTunnelByTokenHash(context.Background(), hashedToken)
		if err != nil {
			fmt.Println("Tunnel authentication failed:", err)
			conn.Close()
			continue
		}
		if tunnel.Status != "active" {
			fmt.Println("Tunnel is disabled")
			conn.Close()
			continue
		}
		tc := &TunnelConnection{
			Conn:    conn,
			Pending: make(map[string]chan Response),
		}

		connectionKey := tunnel.ID.String()

		tunnelMu.Lock()
		tunnelConn[connectionKey] = tc
		tunnelMu.Unlock()
		conn.SetReadDeadline(time.Time{})
		go tc.ReadLoop(connectionKey)

		fmt.Println("Tunnel client connected: ", meta.ClientId)
	}

}

func startHTTPServer(repo *tunnel.Repository) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleHTTP(repo, w, r)
	})
	fmt.Println("HTTP server listen on :5136")

	if err := http.ListenAndServe(":5136", mux); err != nil {
		fmt.Println("HTTP server error: ", err)
	}
}

func handleHTTP(repo *tunnel.Repository, w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	requestID := uuid.NewString()
	defer func() {
		log.Printf("[SERVER %s] HTTP handler total=%v method=%s path=%s", requestID, time.Since(started), r.Method, r.URL.Path)
	}()

	host := r.Host
	hostname, _, err := net.SplitHostPort(host)
	if err == nil {
		host = hostname
	}

	localHost, err := repo.GetRouteByHostname(r.Context(), host)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Unknown host", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	hostPort := localHost.LocalPort
	if hostPort == 0 {
		http.Error(w, "Port not configured", http.StatusNotFound)
		return
	}

	bodyStarted := time.Now()
	r.Body = http.MaxBytesReader(w, r.Body, int64(protocol.MaxBodySize))
	body, err := io.ReadAll(r.Body)
	log.Printf("[SERVER %s] request body read=%v bytes=%d", requestID, time.Since(bodyStarted), len(body))
	if err != nil {
		if _, ok := err.(*http.MaxBytesError); ok {
			http.Error(w, "Big Request Body", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	meta := protocol.Metadata{
		ID:         requestID,
		Type:       "request",
		ClientHost: host,
		ClientPort: strconv.Itoa(hostPort),
		Method:     r.Method,
		Path:       r.URL.Path,
		RawQuery:   r.URL.RawQuery,
		Headers:    r.Header,
	}

	tunnelMu.Lock()
	tunnelConnClient, ok := tunnelConn[localHost.TunnelID.String()]
	tunnelMu.Unlock()
	if !ok {
		http.Error(w, "Client has not established a connection", http.StatusBadGateway)
		return
	}

	responseCh := make(chan Response, 1)
	tunnelConnClient.PendingMu.Lock()
	if tunnelConnClient.Closed {
		tunnelConnClient.PendingMu.Unlock()
		http.Error(w, "Tunnel connection is closed", http.StatusBadGateway)
		return
	}
	tunnelConnClient.Pending[meta.ID] = responseCh
	tunnelConnClient.PendingMu.Unlock()

	lockStarted := time.Now()
	tunnelConnClient.WriteMu.Lock()
	log.Printf("[SERVER %s] TCP write lock wait=%v", requestID, time.Since(lockStarted))
	writeStarted := time.Now()
	err = protocol.WriteMessage(tunnelConnClient.Conn, meta, bytes.NewReader(body), uint32(len(body)))
	log.Printf("[SERVER %s] TCP request write=%v bytes=%d", requestID, time.Since(writeStarted), len(body))
	tunnelConnClient.WriteMu.Unlock()

	if err != nil {
		tunnelConnClient.PendingMu.Lock()
		delete(tunnelConnClient.Pending, meta.ID)
		tunnelConnClient.PendingMu.Unlock()
		log.Printf("[SERVER %s] request write error=%v", requestID, err)
		_ = tunnelConnClient.Conn.Close()
		http.Error(w, "Failed to send request to tunnel", http.StatusBadGateway)
		return
	}

	responseStarted := time.Now()
	log.Printf("[SERVER %s] waiting for client response", requestID)
	select {
	case response := <-responseCh:
		log.Printf("[SERVER %s] response wait=%v", requestID, time.Since(responseStarted))
		if response.Err != nil {
			log.Printf("[SERVER %s] response error=%v", requestID, response.Err)
			http.Error(w, "Failed to receive tunnel response", http.StatusBadGateway)
			return
		}

		if meta.ID != response.Meta.ID {
			log.Printf("[SERVER %s] response ID mismatch got=%s", requestID, response.Meta.ID)
			http.Error(w, "Tunnel response mismatch", http.StatusBadGateway)
			return
		}

		for key, values := range response.Meta.Headers {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		status := response.Meta.StatusCode
		if status == 0 {
			status = http.StatusBadGateway
		}

		w.WriteHeader(status)
		responseWriteStarted := time.Now()
		_, err = w.Write(response.Body)
		log.Printf("[SERVER %s] HTTP response write=%v bytes=%d status=%d err=%v", requestID, time.Since(responseWriteStarted), len(response.Body), status, err)
	case <-r.Context().Done():
		tunnelConnClient.PendingMu.Lock()
		delete(tunnelConnClient.Pending, meta.ID)
		tunnelConnClient.PendingMu.Unlock()

	}

}
