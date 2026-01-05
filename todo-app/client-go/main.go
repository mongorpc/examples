package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mongorpc/mongorpc-go/mongorpc"
)

const (
	host = "127.0.0.1:50059"
)

func main() {
	ctx := context.Background()

	// 1. Connect as "Alice" (Engineering)
	// In a real app, this would use a JWT token.
	client, err := mongorpc.NewClient(host)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	fmt.Println("👤 Client A (Alice - Engineering) connected")

	db := client.Database("todo_app")
	tasks := db.Collection("tasks")

	// 2. Start Watching Tasks for Engineering team
	fmt.Println("👀 Alice watching tasks for Engineering team...")

	// Query: teamId == "Engineering"
	query := mongorpc.Filter{"teamId": "Engineering"}

	// Use channel to signal completion of verification
	done := make(chan bool)

	go func() {
		// Listen for snapshots
		err := tasks.OnQuerySnapshot(ctx, query, func(snapshot *mongorpc.QuerySnapshot, err error) {
			if err != nil {
				log.Printf("Snapshot error: %v", err)
				return
			}

			fmt.Printf("📦 Alice received snapshot: %d tasks\n", len(snapshot.Documents))
			for _, doc := range snapshot.Documents {
				// doc is map[string]interface{}
				id := doc["_id"]
				title := doc["title"]
				status := doc["status"]

				fmt.Printf("   - %v: %v [%v]\n", id, title, status)

				// Verification: If we see the updated task
				if status == "In Progress" {
					fmt.Println("✅ Alice sees task updated to 'In Progress'!")
					done <- true
				}
			}
		})
		if err != nil {
			log.Fatalf("Failed to start watch: %v", err)
		}
	}()

	// 3. Create a Task
	time.Sleep(1 * time.Second)

	// 3.1 Verify Rules Engine: Forbidden Task
	fmt.Println("🚫 Alice trying to create 'ForbiddenTask'...")
	_, err = tasks.InsertOne(ctx, mongorpc.Document{
		"title":  "ForbiddenTask",
		"status": "Todo",
		"teamId": "Engineering",
	})
	if err == nil {
		log.Fatalf("❌ ERROR: Allowed to create ForbiddenTask! Rules engine failed.")
	} else {
		fmt.Printf("✅ Safely blocked: %v\n", err)
	}

	fmt.Println("📝 Alice creating task: 'Fix Login Bug'")
	taskID, err := tasks.InsertOne(ctx, mongorpc.Document{
		"title":      "Fix Login Bug",
		"status":     "Todo",
		"teamId":     "Engineering",
		"assigneeId": "alice",
		"createdAt":  time.Now().Unix(),
	})
	if err != nil {
		log.Fatalf("Failed to create task: %v", err)
	}
	fmt.Printf("✅ Task created with ID: %s\n", taskID)

	// 3.2 Verify Rules Engine: Forbidden Update
	fmt.Println("🚫 Alice trying to update status to 'ForbiddenStatus'...")
	_, err = tasks.UpdateOne(ctx, mongorpc.Filter{"_id": taskID.InsertedID}, mongorpc.Update{"$set": mongorpc.Document{"status": "ForbiddenStatus"}})
	if err == nil {
		log.Fatalf("❌ ERROR: Allowed to update to ForbiddenStatus! Rules engine failed.")
	} else {
		fmt.Printf("✅ Safely blocked update: %v\n", err)
	}

	// Wait for verification (or timeout)
	select {
	case <-done:
		fmt.Println("🎉 Alice's verification complete")
	case <-time.After(30 * time.Second):
		fmt.Println("⚠️  Alice timed out waiting for update")
	}
}
