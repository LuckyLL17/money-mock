package service

import (
	"sync"
	"testing"

	"currency-generator/internal/model"
)

// POST /api/v1/systems/generate -> CurrencyService.Generate -> Generator.Generate.
func TestConcurrentGeneratorStateIsSafe(t *testing.T) {
	originalProfile := profiles["medieval_fantasy"]
	profiles["medieval_fantasy"] = civilizationProfile{
		Name:         originalProfile.Name,
		BaseUnitName: originalProfile.BaseUnitName,
		BaseUnitSym:  originalProfile.BaseUnitSym,
	}
	defer func() {
		profiles["medieval_fantasy"] = originalProfile
	}()

	g := NewGenerator(23)
	const workers = 2
	start := make(chan struct{})
	results := make(chan *model.CurrencySystem, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- g.Generate(&model.SystemGenerateRequest{
				Name: "parallel", Civilization: "medieval_fantasy", Radix: 10, CurrencyCount: 3,
			})
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	seen := make(map[uint64]bool, workers)
	for system := range results {
		if system.GenerationID == 0 || seen[system.GenerationID] {
			t.Fatalf("generation batch identity was reused under concurrency: id=%d", system.GenerationID)
		}
		seen[system.GenerationID] = true
		if len(system.Currencies) != 3 || system.Name != "parallel" {
			t.Fatalf("parallel generation returned corrupted content: %+v", system)
		}
	}
	if len(seen) != workers {
		t.Fatalf("parallel generation returned %d results, want %d", len(seen), workers)
	}
}

func TestSequentialGeneratorRegression(t *testing.T) {
	g := NewGenerator(23)
	var previous uint64
	for i := 0; i < 4; i++ {
		system := g.Generate(&model.SystemGenerateRequest{
			Name: "serial", Civilization: "medieval_fantasy", Radix: 10, CurrencyCount: 3,
		})
		if system.GenerationID <= previous || len(system.Currencies) != 3 {
			t.Fatalf("sequential generation regression failed: previous=%d current=%d", previous, system.GenerationID)
		}
		previous = system.GenerationID
	}
}
