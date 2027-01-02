package tests

import (
	"math/rand"
	"reflect"
	"sync"
	"testing"

	algo "github.com/cem-okulmus/BalancedGo/v2/algorithms"
	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// TestDetKConcurrent runs many searches on the same solver at once. They must not affect each other, and so give the
// same answer as a solver that is used only once.
func TestDetKConcurrent(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 40; round++ {
		graph := getSparseGraph(r, 8+r.Intn(8), 10+r.Intn(10))
		width := 2 + r.Intn(2)

		for _, subEdge := range []bool{false, true} {
			single := algo.DetKDecomp{K: width, Graph: graph, BalFactor: 2, SubEdge: subEdge}
			exists := !reflect.DeepEqual(single.FindDecomp(), lib.Decomp{})

			shared := algo.DetKDecomp{K: width, Graph: graph, BalFactor: 2, SubEdge: subEdge}
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					defer func() {
						if err := recover(); err != nil {
							t.Errorf("search panicked: %v", err)
						}
					}()

					var decomp lib.Decomp
					if i%2 == 0 {
						decomp = shared.FindDecomp()
					} else {
						decomp = shared.FindDecompGraph(graph)
					}

					if found := !reflect.DeepEqual(decomp, lib.Decomp{}); found != exists {
						t.Errorf("found a decomposition: %v, expected: %v", found, exists)
					} else if found {
						decomp.RestoreSubedges()
						if !decomp.Correct(graph) || decomp.CheckWidth() > width {
							t.Errorf("incorrect decomposition of width %v for %v:\n%v", width, graph, decomp)
						}
					}
				}(i)
			}
			wg.Wait()
			if t.Failed() {
				return
			}
		}
	}
}
