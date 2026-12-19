// todo-cli is a small todo list on MongoRPC, using the Go SDK.
//
//	export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
//	go run .                    # interactive
//	go run . add "Buy milk"     # or one command at a time
//	go run . list
//	go run . done <id>
//	go run . delete <id>
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/mongorpc/mongorpc-go/v2/mongorpc"
)

func main() {
	token := os.Getenv("MONGORPC_TOKEN")
	user := subject(token)
	if user == "" {
		log.Fatal("set MONGORPC_TOKEN to a JWT, for example: export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)")
	}

	client, err := mongorpc.NewClient(env("MONGORPC_ADDRESS", "localhost:50051"), mongorpc.WithToken(token))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	todos := client.Database("examples").Collection("todos")

	if len(os.Args) > 1 {
		if err := run(todos, user, os.Args[1], strings.Join(os.Args[2:], " ")); err != nil {
			log.Fatal(err)
		}
		return
	}

	fmt.Printf("Todo CLI, signed in as %s\nCommands: list, add <text>, done <id>, delete <id>, exit\n", user)
	scanner := bufio.NewScanner(os.Stdin)
	for fmt.Print("> "); scanner.Scan(); fmt.Print("> ") {
		cmd, arg, _ := strings.Cut(strings.TrimSpace(scanner.Text()), " ")
		if cmd == "exit" {
			return
		}
		if err := run(todos, user, cmd, arg); err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func run(todos *mongorpc.Collection, user, cmd, arg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	switch cmd {
	case "list":
		// The read rule only returns this user's todos. Filtering on the
		// owner as well lets MongoDB use an index instead of scanning.
		docs, err := todos.Find(ctx, mongorpc.Filter{"owner": user}, mongorpc.FindOptions{Sort: map[string]int{"createdAt": 1}})
		if err != nil {
			return err
		}
		if len(docs) == 0 {
			fmt.Println("No todos yet.")
		}
		for _, d := range docs {
			box := " "
			if d["done"] == true {
				box = "x"
			}
			fmt.Printf("[%s] %v  (%v)\n", box, d["title"], d["_id"])
		}
	case "add":
		if arg == "" {
			return fmt.Errorf("usage: add <text>")
		}
		res, err := todos.InsertOne(ctx, mongorpc.Document{
			"title":     arg,
			"done":      false,
			"owner":     user, // the create rule requires owner == your user id
			"createdAt": time.Now(),
		})
		if err != nil {
			return err
		}
		fmt.Println("Added", res.InsertedID)
	case "done":
		// An idempotency key makes the write safe to retry: the server
		// applies it at most once and returns the first result to retries.
		_, err := todos.UpdateByID(ctx, arg, mongorpc.Update{"$set": mongorpc.Document{"done": true}},
			mongorpc.WithIdempotencyKey(newKey()))
		if err != nil {
			return err
		}
		fmt.Println("Done.")
	case "delete":
		if _, err := todos.DeleteByID(ctx, arg); err != nil {
			return err
		}
		fmt.Println("Deleted.")
	default:
		return fmt.Errorf("unknown command %q (list, add, done, delete, exit)", cmd)
	}
	return nil
}

// subject returns the JWT's "sub" claim without verifying it (the server
// verifies the token; the client only needs to know who it is).
func subject(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims struct {
		Sub string `json:"sub"`
	}
	_ = json.Unmarshal(raw, &claims)
	return claims.Sub
}

func newKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
