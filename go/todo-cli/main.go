package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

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
	col := db.Collection("todos")

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("🚀 MongoRPC Todo CLI")
	fmt.Println("Commands: list, add <text>, done <id>, delete <id>, exit")

	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		parts := strings.SplitN(line, " ", 2)
		cmd := parts[0]

		ctx := context.Background()

		switch cmd {
		case "list":
			todos, err := col.Find(ctx, mongorpc.Filter{})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			if len(todos) == 0 {
				fmt.Println("No todos found.")
			}
			for _, todo := range todos {
				status := " "
				if todo["completed"] == true {
					status = "x"
				}
				fmt.Printf("[%s] %s (ID: %s)\n", status, todo["text"], todo["_id"])
			}

		case "add":
			if len(parts) < 2 {
				fmt.Println("Usage: add <text>")
				continue
			}
			text := parts[1]
			res, err := col.InsertOne(ctx, mongorpc.Document{
				"text":      text,
				"completed": false,
			})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Todo added with ID: %s\n", res.InsertedID)
			}

		case "done":
			if len(parts) < 2 {
				fmt.Println("Usage: done <id>")
				continue
			}
			id := parts[1]
			_, err := col.UpdateOne(ctx, mongorpc.Filter{"_id": id}, mongorpc.Update{
				"$set": mongorpc.Document{"completed": true},
			})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Todo marked as done.")
			}

		case "delete":
			if len(parts) < 2 {
				fmt.Println("Usage: delete <id>")
				continue
			}
			id := parts[1]
			_, err := col.DeleteOne(ctx, mongorpc.Filter{"_id": id})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Todo deleted.")
			}

		case "exit":
			return

		default:
			fmt.Println("Unknown command.")
		}
	}
}
