// Package main shows two ideas from "Price the Answer, Not the Prompt":
// cost is measured per successful outcome, and the context window is an
// admission boundary that fails explicitly instead of truncating silently.
package main

import (
	"errors"
	"fmt"
)

// Rates is versioned configuration, not a constant in prose. Every number
// here is invented for the example; load real prices from your provider.
type Rates struct {
	Version        string
	InputPerToken  float64
	OutputPerToken float64
	ReviewPerCase  float64
}

// Run is one attempt at a task and what it cost to reach its outcome.
type Run struct {
	Task         string
	InputTokens  int
	OutputTokens int
	Reviewed     bool // a human had to step in
	Success      bool // terminal outcome met the task's requirement
}

// RunCost prices one attempt, including the human review it triggered.
func RunCost(r Run, rates Rates) float64 {
	c := float64(r.InputTokens)*rates.InputPerToken +
		float64(r.OutputTokens)*rates.OutputPerToken
	if r.Reviewed {
		c += rates.ReviewPerCase
	}
	return c
}

// ErrNoSuccesses means the policy never met the requirement, so it has no
// finite cost per success. Report that instead of dividing by zero.
var ErrNoSuccesses = errors.New("no successful outcomes")

// CostPerSuccess divides every attempt's cost, failures included, by the
// number of successful terminal outcomes.
func CostPerSuccess(runs []Run, rates Rates) (float64, error) {
	var total float64
	successes := 0
	for _, r := range runs {
		total += RunCost(r, rates)
		if r.Success {
			successes++
		}
	}
	if successes == 0 {
		return 0, ErrNoSuccesses
	}
	return total / float64(successes), nil
}

// MeanCallCost is the number an invoice dashboard shows: average per call.
func MeanCallCost(runs []Run, rates Rates) float64 {
	var total float64
	for _, r := range runs {
		total += float64(r.InputTokens)*rates.InputPerToken +
			float64(r.OutputTokens)*rates.OutputPerToken
	}
	return total / float64(len(runs))
}

// Item is a candidate for the context window.
type Item struct {
	Name     string
	Tokens   int
	Required bool // the task cannot be done correctly without it
}

// Budget describes the window and the space held back for the answer.
type Budget struct {
	Window        int
	OutputReserve int
}

// ErrRequiredDoesNotFit is the explicit failure that replaces silent truncation.
var ErrRequiredDoesNotFit = errors.New("required context does not fit")

// Admit reserves output space, admits every required item or fails, then
// admits optional items in priority order and reports what it dropped.
func Admit(items []Item, b Budget) (admitted, dropped []Item, err error) {
	left := b.Window - b.OutputReserve
	for _, it := range items {
		if it.Required {
			// Never trim required evidence to fit; refuse the request instead.
			if it.Tokens > left {
				return nil, nil, fmt.Errorf("%w: %s needs %d tokens, %d left",
					ErrRequiredDoesNotFit, it.Name, it.Tokens, left)
			}
			left -= it.Tokens
			admitted = append(admitted, it)
		}
	}
	for _, it := range items {
		if it.Required {
			continue
		}
		if it.Tokens <= left {
			left -= it.Tokens
			admitted = append(admitted, it)
		} else {
			dropped = append(dropped, it)
		}
	}
	return admitted, dropped, nil
}
