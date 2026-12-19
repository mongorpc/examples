// chat-stream is a terminal chat room: every line you type is inserted
// into examples.messages, and a resumable Watch prints everyone's messages
// as they arrive.
//
// The latest resume token is saved to .resume-token after each message is
// printed, so a restarted client first catches up on everything it missed
// while it was away, then continues live.
//
//	export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
//	go run .
package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/mongorpc/mongorpc-go/v2/mongorpc"
)

const tokenFile = ".resume-token"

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
	messages := client.Database("examples").Collection("messages")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	opts := mongorpc.ChangeStreamOptions{
		// Reported only after the previous event was handled, so a saved
		// token never skips a message.
		OnResumeToken: func(t []byte) { _ = os.WriteFile(tokenFile, t, 0o600) },
		OnError:       func(err error) { log.Println("watch stopped:", err) },
	}
	if saved, err := os.ReadFile(tokenFile); err == nil && len(saved) > 0 {
		opts.ResumeAfter = saved
		fmt.Println("(catching up on messages since you left)")
	}

	// Only inserts matter here. Callers subject to rules may use $match
	// stages only.
	pipeline := []mongorpc.Document{{"$match": mongorpc.Document{"operationType": "insert"}}}
	events, err := messages.Watch(ctx, pipeline, opts)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		for ev := range events {
			if ev.OperationType == "resync" {
				// Away longer than the oplog keeps history: start fresh.
				fmt.Println("(missed too much to catch up; showing new messages from now)")
				continue
			}
			fmt.Printf("[%v] %v\n", ev.FullDocument["sender"], ev.FullDocument["text"])
		}
		stop()
	}()

	fmt.Printf("Chat as %s. Type a message and press Enter; Ctrl+C to quit.\n", user)
	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-lines:
			if !ok {
				return
			}
			if strings.TrimSpace(line) == "" {
				continue
			}
			_, err := messages.InsertOne(ctx, mongorpc.Document{
				"sender": user, // the create rule requires sender == your user id
				"text":   line,
				"sentAt": time.Now(),
			})
			if err != nil {
				fmt.Println("Error sending:", err)
			}
		}
	}
}

// subject returns the JWT's "sub" claim without verifying it.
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

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
