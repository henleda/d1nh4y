package main

import (
	"log"
	"net/http"
	"os"

	api "github.com/example/d1nh4y/apps/policyservice/internal/api"
	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
)

func main() {
	addr := getAddr()
	store := policy.NewInMemoryStore()
	server := api.NewServer(store)

	log.Printf("policy-service listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Router()); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func getAddr() string {
	if addr := os.Getenv("POLICY_SERVICE_ADDR"); addr != "" {
		return addr
	}
	return ":8080"
}

