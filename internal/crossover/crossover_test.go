package crossover

import (
	"math/rand"
	"testing"

	"ga-framework/internal/genome"
)

func TestSinglePointCross_SplitsAtPoint(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	a := genome.Genome{Genes: []int{0, 0, 0, 0}}
	b := genome.Genome{Genes: []int{1, 1, 1, 1}}
	c1, c2 := SinglePoint(a, b, rnd)
	if c1.Genes[0] != 0 || c1.Genes[3] != 1 {
		t.Fatalf("c1 gene boundaries wrong: %v", c1.Genes)
	}
	if c2.Genes[0] != 1 || c2.Genes[3] != 0 {
		t.Fatalf("c2 gene boundaries wrong: %v", c2.Genes)
	}
}

func TestSinglePoint_DoesNotAliasParentGenes(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	a := genome.Genome{Genes: []int{0, 0, 0, 0, 0, 0}}
	b := genome.Genome{Genes: []int{1, 1, 1, 1, 1, 1}}
	aCopy := append([]int(nil), a.Genes...)
	bCopy := append([]int(nil), b.Genes...)
	c1, c2 := SinglePoint(a, b, rnd)
	for i, v := range a.Genes {
		if v != aCopy[i] {
			t.Fatalf("parent a changed during crossover: %v", a.Genes)
		}
	}
	for i, v := range b.Genes {
		if v != bCopy[i] {
			t.Fatalf("parent b changed during crossover: %v", b.Genes)
		}
	}
	c1.Genes[0] = 7
	c2.Genes[0] = 8
	for i, v := range a.Genes {
		if v != aCopy[i] {
			t.Fatalf("writing child aliased parent a: %v", a.Genes)
		}
	}
	for i, v := range b.Genes {
		if v != bCopy[i] {
			t.Fatalf("writing child aliased parent b: %v", b.Genes)
		}
	}
}
