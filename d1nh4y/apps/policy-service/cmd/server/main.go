package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	api "github.com/example/d1nh4y/apps/policyservice/internal/api"
	evidence "github.com/example/d1nh4y/apps/policyservice/internal/evidence"
	policy "github.com/example/d1nh4y/apps/policyservice/internal/policy"
	sim "github.com/example/d1nh4y/apps/policyservice/internal/simulator"

	_ "modernc.org/sqlite"
)

func main() {
	addr := getAddr()
	dbPath := getDBPath()

	db, err := openDB(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	store, err := policy.NewSQLiteStore(db)
	if err != nil {
		log.Fatalf("failed to init store: %v", err)
	}

	evidenceStore, err := evidence.NewSQLiteStore(db)
	if err != nil {
		log.Fatalf("failed to init evidence store: %v", err)
	}

	simulatorClient := initSimulatorClient()
	server := api.NewServer(store, evidenceStore, simulatorClient)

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

func getDBPath() string {
	if path := os.Getenv("POLICY_SERVICE_DB_PATH"); path != "" {
		return path
	}
	return filepath.Join("data", "policy.db")
}

func openDB(path string) (*sql.DB, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func initSimulatorClient() sim.Client {
	url := strings.TrimSpace(os.Getenv("POLICY_SIMULATOR_URL"))
	if url == "" {
		url = "http://127.0.0.1:9000"
	}

	if strings.EqualFold(url, "disable") || strings.EqualFold(url, "disabled") {
		log.Println("simulator client disabled via configuration")
		return nil
	}

	log.Printf("simulator client configured for %s", url)
	return sim.NewHTTPClient(url)
}
