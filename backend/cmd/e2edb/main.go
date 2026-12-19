// Command e2edb recreates the end-to-end test database, so every run starts empty.
package main

import (
	"context"
	"log"
	"os"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/scratchdb"
)

func main() {
	if err := scratchdb.Recreate(context.Background(), os.Getenv("TEST_DATABASE_URL"), scratchdb.E2E); err != nil {
		log.Fatal(err)
	}
}
