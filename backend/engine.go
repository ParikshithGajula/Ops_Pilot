package main

import (
	"fmt"
	"sync"
)

type Step struct {
	Name  string
	After []string
	Run   func() error
}

// Validate every dependency before starting any side effects.
func plan(nodes []Step) ([][]Step, error) {
	seen := map[string]bool{}
	for _, n := range nodes {
		if seen[n.Name] {
			return nil, fmt.Errorf("duplicate step")
		}
		seen[n.Name] = true
	}
	done := map[string]bool{}
	var levels [][]Step
	for len(done) < len(nodes) {
		var batch []Step
	outer:
		for _, n := range nodes {
			if done[n.Name] {
				continue
			}
			for _, d := range n.After {
				if !done[d] {
					continue outer
				}
			}
			batch = append(batch, n)
		}
		if len(batch) == 0 {
			return nil, fmt.Errorf("cycle or unknown dependency")
		}
		for _, n := range batch {
			done[n.Name] = true
		}
		levels = append(levels, batch)
	}
	return levels, nil
}
func execute(nodes []Step) error {
	levels, e := plan(nodes)
	if e != nil {
		return e
	}
	for _, batch := range levels {
		var wg sync.WaitGroup
		errs := make(chan error, len(batch))
		for _, n := range batch {
			wg.Go(func() {
				if err := n.Run(); err != nil {
					errs <- fmt.Errorf("%s: %w", n.Name, err)
				}
			})
		}
		wg.Wait()
		close(errs)
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}
