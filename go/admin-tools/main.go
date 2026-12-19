// admin-tools sets up the examples database with the Go admin client:
// it recreates the products collection, adds indexes for the security
// rules and queries, and seeds a product.
//
// Admin credentials bypass security rules, so keep them on servers and in
// scripts, never in apps.
//
//	go run .
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mongorpc/mongorpc-go/v2/mongorpc"
)

func main() {
	admin, err := mongorpc.NewAdminClient(
		env("MONGORPC_ADDRESS", "localhost:50051"),
		env("MONGORPC_ADMIN_KEY", "dev-admin-key"),
		env("MONGORPC_ADMIN_SECRET", "dev-admin-secret"),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer admin.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db := admin.Database("examples")

	// The read rule on todos checks `owner`, and the apps filter on it.
	if _, err := db.Collection("todos").CreateIndex(ctx, mongorpc.Document{"owner": 1, "createdAt": 1}, nil); err != nil {
		log.Fatal("todos index: ", err)
	}
	fmt.Println("Index todos{owner, createdAt} ready.")

	if err := db.DropCollection(ctx, "products"); err != nil {
		fmt.Println("products did not exist:", err)
	}
	if err := db.CreateCollection(ctx, "products", nil); err != nil {
		log.Fatal(err)
	}
	products := db.Collection("products")
	if _, err := products.CreateIndex(ctx, mongorpc.Document{"category": 1}, nil); err != nil {
		log.Fatal(err)
	}
	if _, err := products.CreateIndex(ctx, mongorpc.Document{"sku": 1}, &mongorpc.IndexOptions{Unique: true}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Collection products created with indexes on category and unique sku.")

	if _, err := products.InsertOne(ctx, mongorpc.Document{
		"sku": "ABC-123", "name": "Gaming Mouse", "category": "Electronics", "price": 59.99,
	}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Seeded product ABC-123.")

	if _, err := products.InsertOne(ctx, mongorpc.Document{"sku": "ABC-123", "name": "Duplicate"}); err == nil {
		log.Fatal("duplicate sku was accepted")
	} else {
		fmt.Println("Duplicate sku rejected as expected:", err)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
