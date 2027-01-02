package tests

import (
	"math/rand"
	"testing"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// TestMSCOrder checks that each edge has the maximum number of neighbours among the edges before it
func TestMSCOrder(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 100; round++ {
		graph := getSparseGraph(r, 5+r.Intn(20), 1+r.Intn(30))
		order := lib.GetMSCOrder(graph.Edges).Slice()

		names := make(map[int]bool)
		for _, e := range order {
			names[e.Name] = true
		}
		if len(order) != graph.Edges.Len() || len(names) != len(order) {
			t.Fatalf("%v is not a permutation of %v", order, graph.Edges)
		}

		neighbours := func(i int, last int) (output int) {
			for _, e := range order[:last] {
				if len(lib.Inter(e.Vertices, order[i].Vertices)) > 0 {
					output++
				}
			}
			return output
		}
		for i := range order {
			for j := i + 1; j < len(order); j++ {
				if neighbours(j, i) > neighbours(i, i) {
					t.Fatalf("%v should come before %v in %v", order[j], order[i], order)
				}
			}
		}
	}
}
