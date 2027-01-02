package tests

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	algo "github.com/cem-okulmus/BalancedGo/v2/algorithms"
	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// getCycle produces a cycle with the given number of edges, which has width 2
func getCycle(edges int) lib.Graph {
	var output []string
	for i := 0; i < edges; i++ {
		output = append(output, fmt.Sprintf("e%v(v%v,v%v)", i, i, (i+1)%edges))
	}
	graph, _ := lib.GetGraph(strings.Join(output, ",") + ".")
	return graph
}

// checkHybrids runs the hybrid algorithms with various depths, and checks if they find a decomposition exactly if one
// exists. With depth 0, every component of the first balanced separator is already given to DetKDecomp.
func checkHybrids(t *testing.T, graph lib.Graph, width int, exists bool) {
	for depth := 0; depth <= 2; depth++ {
		solvers := []algo.Algorithm{
			&algo.BalSepHybrid{K: width, Graph: graph, BalFactor: 2, Depth: depth},
			&algo.BalSepHybridSeq{K: width, Graph: graph, BalFactor: 2, Depth: depth},
		}
		for _, solver := range solvers {
			solver.SetGenerator(lib.ParallelSearchGen{})
			decomp := solver.FindDecomp()

			if found := !reflect.DeepEqual(decomp, lib.Decomp{}); found != exists {
				t.Errorf("%T with depth %v found a decomposition of width %v: %v, expected: %v, for %v",
					solver, depth, width, found, exists, graph)
			} else if found {
				decomp.RestoreSubedges()
				if !decomp.Correct(graph) || decomp.CheckWidth() > width {
					t.Errorf("%T with depth %v found an incorrect decomposition of width %v for %v:\n%v",
						solver, depth, width, graph, decomp)
				}
			}
		}
	}
}

func TestHybridCycle(t *testing.T) {
	for edges := 3; edges <= 20; edges++ {
		checkHybrids(t, getCycle(edges), 1, false)
		checkHybrids(t, getCycle(edges), 2, true)
	}
}

// TestHybridRandom compares the hybrid algorithms with BalSepGlobal, which doesn't make use of DetKDecomp
func TestHybridRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	found, rejected := 0, 0

	for round := 0; round < 30; round++ {
		graph := getSparseGraph(r, 8+r.Intn(3), 14+r.Intn(4))
		width := 2

		global := &algo.BalSepGlobal{K: width, Graph: graph, BalFactor: 2}
		global.SetGenerator(lib.ParallelSearchGen{})
		exists := !reflect.DeepEqual(global.FindDecomp(), lib.Decomp{})
		if exists {
			found++
		} else {
			rejected++
		}
		checkHybrids(t, graph, width, exists)
	}

	if found == 0 || rejected == 0 {
		t.Errorf("only one kind of graph was tested: %v with and %v without a decomposition", found, rejected)
	}
	t.Logf("%v graphs with and %v without a decomposition", found, rejected)
}
