package main

import (
	"context"
	"fmt"

	"github.com/mongorpc/mongorpc-go/mongorpc"
)

func main() {
	// 1. Connect using Admin Key
	fmt.Println("🔑 Connecting as Admin...")
	// Use NewAdminClient for privileged access
	admin, err := mongorpc.NewAdminClient("localhost:50051", "secret", "secret")
	if err != nil {
		panic(err)
	}
	defer admin.Close()

	ctx := context.Background()
	adminDB := admin.Database("example_db")

	// 2. Drop Collection (Cleanup)
	fmt.Println("🗑️  Cleaning up old collection 'products'...")
	err = adminDB.DropCollection(ctx, "products")
	if err == nil {
		fmt.Println("   Collection dropped.")
	} else {
		// Ignore not found error or print
		fmt.Printf("   Drop info: %v\n", err)
	}

	// 3. Create Collection
	fmt.Println("✨ Creating collection 'products'...")
	err = adminDB.CreateCollection(ctx, "products", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("   Collection created.")

	// 4. Create Indexes
	fmt.Println("⚡ Creating indexes...")

	adminCol := adminDB.Collection("products")

	// Create index on 'category' (ascending)
	_, err = adminCol.CreateIndex(ctx, map[string]interface{}{
		"category": 1,
	}, nil) // no options
	if err != nil {
		panic(err)
	}
	fmt.Println("   Index 'category_1' created.")

	// Create unique index on 'sku'
	_, err = adminCol.CreateIndex(ctx, map[string]interface{}{
		"sku": 1,
	}, &mongorpc.IndexOptions{Unique: true})
	// Note: Check if IndexOptions is available/exported. admin.go step 4019 shows it is.
	// Also CreateIndex signature: func (c *AdminCollection) CreateIndex(ctx context.Context, keys Document, opts *IndexOptions)
	if err != nil {
		panic(err)
	}
	fmt.Println("   Unique Index 'sku_1' created.")

	// 5. Verify by inserting a document via standard client
	fmt.Println("🧪 Verifying schema...")
	client, err := mongorpc.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	db := client.Database("example_db")
	col := db.Collection("products")

	_, err = col.InsertOne(ctx, mongorpc.Document{
		"sku":      "ABC-123",
		"name":     "Gaming Mouse",
		"category": "Electronics",
		"price":    59.99,
	})
	if err != nil {
		fmt.Printf("   Error inserting: %v\n", err)
	} else {
		fmt.Println("   Product inserted successfully.")
	}

	// Try inserting duplicate SKU
	_, err = col.InsertOne(ctx, mongorpc.Document{
		"sku":      "ABC-123", // Duplicate!
		"name":     "Another Mouse",
		"category": "Electronics",
	})
	if err != nil {
		fmt.Printf("   ✅ Duplicate SKU correctly blocked: %v\n", err)
	} else {
		fmt.Println("   ❌ Error: Duplicate SKU allowed!")
	}
}
