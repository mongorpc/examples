package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mongorpc/mongorpc-go/mongorpc"
)

func main() {
	// Connect to MongoRPC Server
	client, err := mongorpc.NewClient("localhost:50051")
	if err != nil {
		panic(err)
	}
	defer client.Close()

	db := client.Database("example_db")
	col := db.Collection("messages")

	// Start a goroutine to listen for messages
	go func() {
		fmt.Println("🎧 Listening for messages...")
		stream, err := col.OnQuerySnapshot(context.Background(), mongorpc.Filter{}, mongorpc.FindOptions{
			Sort: mongorpc.Document{"timestamp": 1},
		})
		if err != nil {
			fmt.Printf("Error starting stream: %v\n", err)
			return
		}

		for snapshot := range stream {
			// Clear screen or just print updates? Let's just print updates for simplicity
			// In a real app we might diff the snapshot or just show new ones.
			// Since OnQuerySnapshot returns the *entire* result set each time (like Firestore),
			// we will just print the count or the last message.
			// Ideally we would want a diff, but for this demo let's just print all messages.

			// Simple console clear (works on most unix terminals)
			fmt.Print("\033[H\033[2J")
			fmt.Println("💬 Chat Room")
			fmt.Println("----------------")

			for _, msg := range snapshot {
				sender := msg["sender"]
				text := msg["text"]
				fmt.Printf("[%s]: %s\n", sender, text)
			}
			fmt.Println("----------------")
			fmt.Println("Type message (format: <name>: <text>) > ")
		}
	}()

	// Main loop to send messages
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "exit" {
			return
		}

		// Simple parsing: "Name: Message"
		// If no colon, treat as "Anonymous: Message"
		var sender, text string
		if idx := 0; idx < len(line) { // dumb check
			// better parsing
		}

		// Just take the whole line as text for simplicity, use a fixed sender or ask for it.
		// Let's assume the user runs with `go run main.go <username>`
		sender = "Guest"
		if len(os.Args) > 1 {
			sender = os.Args[1]
		}
		text = line

		_, err := col.InsertOne(context.Background(), mongorpc.Document{
			"sender":    sender,
			"text":      text,
			"timestamp": time.Now().UnixMilli(),
		})
		if err != nil {
			fmt.Printf("Error sending: %v\n", err)
		}
	}
}
