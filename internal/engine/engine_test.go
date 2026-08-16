package engine

import (
	"testing"

	"ga-framework/internal/genome"
)

func TestEngine_RunsToConvergence(t *testing.T) {
	res, err := Run(Config{
		Size: 40, Genes: 6, Generations: 300, TournamentK: 2,
		MutateRate: 0.05, Elite: 2, Seed: 42,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.BestFit != float64(6) {
		t.Fatalf("expected best fitness 6, got %v", res.BestFit)
	}
}

func TestEngine_InvalidConfig(t *testing.T) {
	if _, err := Run(Config{Size: 0}); err == nil {
		t.Fatalf("expected error for zero size")
	}
	if _, err := Run(Config{Size: 10, Genes: 0}); err == nil {
		t.Fatalf("expected error for zero genes")
	}
}

func TestRun_RejectsNonPositiveGenerations(t *testing.T) {
	if _, err := Run(Config{Size: 10, Genes: 4, Generations: 0}); err == nil {
		t.Fatalf("expected error for zero generations")
	}
	if _, err := Run(Config{Size: 10, Genes: 4, Generations: -1}); err == nil {
		t.Fatalf("expected error for negative generations")
	}
}

func TestPickElite_KeepsHighestFitness(t *testing.T) {
	pop := []genome.Genome{
		{Genes: []int{0}, Fitness: 1},
		{Genes: []int{1}, Fitness: 9},
		{Genes: []int{0}, Fitness: 3},
		{Genes: []int{1}, Fitness: 7},
	}
	got := pickElite(pop, 2)
	if len(got) != 2 {
		t.Fatalf("expected 2 elites, got %d", len(got))
	}
	if got[0].Fitness != 9 || got[1].Fitness != 7 {
		t.Fatalf("expected fitness 9 then 7, got %v and %v", got[0].Fitness, got[1].Fitness)
	}
}
