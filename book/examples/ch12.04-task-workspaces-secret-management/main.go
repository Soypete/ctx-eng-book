package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// fakeTicketAPI stands in for an external service that requires a token.
// The token value is invented.
const fakeToken = "tok_live_INVENTED_9f3c"

func fakeTicketAPI(cred, tool, args string) (string, error) {
	if cred != fakeToken {
		return "", fmt.Errorf("401 unauthorized")
	}
	return fmt.Sprintf("%s(%s): 3 open tickets", tool, args), nil
}

func main() {
	base, err := os.MkdirTemp("", "workspaces-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(base)

	broker := NewBroker(map[string]string{"ticket-api": fakeToken}, fakeTicketAPI)
	w, err := Create(base, "support-team", "support-policy/v7", []string{"summary.md"})
	if err != nil {
		log.Fatal(err)
	}
	h, err := w.AddTool(broker, "list_tickets", "ticket-api")
	if err != nil {
		log.Fatal(err)
	}

	desc, _ := os.ReadFile(filepath.Join(w.Root, "tools", "list_tickets.json"))
	fmt.Printf("model sees tools/list_tickets.json:\n%s\n\n", desc)

	out, err := broker.Invoke(w.TaskID, h, "list_tickets", "customer=c-104")
	fmt.Printf("during task:  %q err=%v\n", out, err)

	_, err = broker.Invoke("task-someone-else", h, "list_tickets", "customer=c-104")
	fmt.Printf("other task:   err=%v\n", err)

	if err := w.Cleanup(broker); err != nil {
		log.Fatal(err)
	}
	_, err = broker.Invoke(w.TaskID, h, "list_tickets", "customer=c-104")
	fmt.Printf("after cleanup: err=%v\n\naudit:\n", err)
	for _, e := range w.Audit() {
		fmt.Println(" ", e)
	}
}
