package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mongorpc/mongorpc-go/mongorpc"
)

const (
	host        = "127.0.0.1:50059"
	adminKey    = "secret"
	adminSecret = "secret"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("🚀 Initializing E2E Environment...")

	// 1. Connect as Admin
	admin, err := mongorpc.NewAdminClient(host, adminKey, adminSecret)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer admin.Close()

	db := admin.Database("todo_app")

	// 2. Clean up existing collections
	collections := []string{"tasks", "users", "teams"}
	for _, name := range collections {
		// Try to drop, ignore error if not exists (or handle properly)
		// For simplicity, we just try to drop.
		fmt.Printf("Cleaning collection: %s\n", name)
		_ = db.DropCollection(ctx, name)
	}

	// 3. Create Collections
	for _, name := range collections {
		fmt.Printf("Creating collection: %s\n", name)
		if err := db.CreateCollection(ctx, name, nil); err != nil {
			log.Fatalf("Failed to create collection %s: %v", name, err)
		}
	}

	// 4. Create Indexes
	fmt.Println("Creating indexes...")
	tasks := db.Collection("tasks")

	// Index on teamId for fast querying/filtering
	_, err = tasks.CreateIndex(ctx, mongorpc.Document{"teamId": 1}, nil)
	if err != nil {
		log.Fatalf("Failed to create index on teamId: %v", err)
	}

	// Index on status
	_, err = tasks.CreateIndex(ctx, mongorpc.Document{"status": 1}, nil)
	if err != nil {
		log.Fatalf("Failed to create index on status: %v", err)
	}

	// 5. Seed Teams
	fmt.Println("Seeding teams...")
	teams := db.Collection("teams")

	seedTeams := []mongorpc.Document{
		{"id": "Engineering", "name": "Engineering"},
		{"id": "Design", "name": "Design"},
	}

	for _, team := range seedTeams {
		_, err := teams.InsertOne(ctx, team)
		if err != nil {
			log.Fatalf("Failed to insert team: %v", err)
		}
	}

	fmt.Println("✅ Environment setup complete!")
}
