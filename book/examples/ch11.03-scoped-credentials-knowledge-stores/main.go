package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ResourceServer stands in for a protected API. It checks the credential it
// receives; the model never sees that credential.
type ResourceServer struct {
	Audience string
	Secret   string
	Docs     map[string]string
}

// Get returns one document if the bearer secret matches.
func (s ResourceServer) Get(secret, resource string) (string, error) {
	if secret != s.Secret {
		return "", errors.New("401 unauthorized")
	}
	doc, ok := s.Docs[resource]
	if !ok {
		return "", errors.New("404 not found")
	}
	return doc, nil
}

// Proposal is what the model emits: an operation, never a credential.
type Proposal struct {
	Action   string `json:"action"`
	Resource string `json:"resource"`
}

// Result is the only thing that goes back into language-visible context.
type Result struct {
	Resource string `json:"resource"`
	Text     string `json:"text,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Host validates the proposal against the authenticated session, asks the
// broker for a handle, and lets the executor make the call.
type Host struct {
	Actor, Task, Purpose string
	Broker               *Broker
	Server               ResourceServer
}

// Execute runs one proposal and returns a model-safe result.
func (h Host) Execute(p Proposal) Result {
	req := Request{Actor: h.Actor, Task: h.Task, Purpose: h.Purpose, Audience: h.Server.Audience,
		Action: p.Action, Resource: p.Resource, TTL: 2 * time.Minute, OneTime: true}
	handle, err := h.Broker.Issue(req)
	if err != nil { // denied or broker down: fail closed, no call
		return Result{Resource: p.Resource, Error: err.Error()}
	}
	return h.executor(handle, p)
}

// executor is the only code that touches the secret, and only for the call.
func (h Host) executor(handle Handle, p Proposal) Result {
	secret, err := h.Broker.Redeem(handle, h.Server.Audience, p.Action, p.Resource)
	if err != nil {
		return Result{Resource: p.Resource, Error: err.Error()}
	}
	text, err := h.Server.Get(secret, p.Resource)
	if err != nil {
		// Server errors can echo headers; return a fixed message, not err.
		return Result{Resource: p.Resource, Error: "resource call failed"}
	}
	return Result{Resource: p.Resource, Text: text}
}

// supportPolicy allows the support agent to read tickets for its own task.
func supportPolicy(r Request) bool {
	return r.Actor == "user:ana" && r.Purpose == "answer-ticket" &&
		r.Action == "read" && strings.HasPrefix(r.Resource, "tickets/acme/")
}

func demo() (Host, []Result) {
	server := ResourceServer{Audience: "tickets-api", Secret: "sk_live_INVENTED_9f2c",
		Docs: map[string]string{"tickets/acme/42": "Printer offline since Tuesday.",
			"billing/acme/cards": "card ending 0000"}}
	broker := NewBroker(supportPolicy, map[string]string{"tickets-api": server.Secret}, time.Now)
	host := Host{Actor: "user:ana", Task: "task-7", Purpose: "answer-ticket", Broker: broker, Server: server}
	return host, []Result{
		host.Execute(Proposal{Action: "read", Resource: "tickets/acme/42"}),
		host.Execute(Proposal{Action: "read", Resource: "billing/acme/cards"}),
	}
}

func main() {
	host, results := demo()
	for _, r := range results {
		b, _ := json.Marshal(r)
		fmt.Println("to model:", string(b))
	}
	for _, rec := range host.Broker.Log {
		fmt.Printf("audit: handle=%s action=%s resource=%s outcome=%s\n",
			rec.HandleHash, rec.Action, rec.Resource, rec.Outcome)
	}
}
