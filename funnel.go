package main

import (
	"fmt"
)

type Input struct {
	Steps    []string   `json:"steps"`
	Journeys [][]string `json:"journeys"`
}

// Funnel measures how many shopper journeys reach each checkout step in order.
func Funnel(in Input) ([]int, error) {
	var zero []int
	if len(in.Steps) == 0 {
		return zero, fmt.Errorf("empty funnel")
	}
	for _, s := range in.Steps {
		if s == "" {
			return zero, fmt.Errorf("empty step")
		}
	}
	counts := make([]int, len(in.Steps))
	for _, events := range in.Journeys {
		next := 0
		for _, event := range events {
			if event == in.Steps[next] {
				counts[next]++
				next++
				if next == len(counts) {
					break
				}
			}
		}
	}
	return counts, nil
}
