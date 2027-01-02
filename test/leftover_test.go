package tests

import (
	"math/rand"
	"reflect"
	"runtime"
	"testing"
	"time"

	algo "github.com/cem-okulmus/BalancedGo/v2/algorithms"
	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// getParallelSolvers returns all algorithms that decompose the components of a separator in parallel
func getParallelSolvers(graph lib.Graph, width int) []algo.Algorithm {
	// every combination of edges that could be selected needs a cost
	if width != 2 {
		panic("join costs are only set up for width 2")
	}
	var costs lib.EdgesCostMap
	costs.Init()
	for i, e := range graph.Edges.Slice() {
		costs.Put([]int{e.Name}, float64(i))
		for j, e2 := range graph.Edges.Slice() {
			if i != j {
				costs.Put([]int{e.Name, e2.Name}, float64(i+j))
			}
		}
	}

	solvers := []algo.Algorithm{
		&algo.BalSepGlobal{K: width, Graph: graph, BalFactor: 2},
		&algo.BalSepLocal{K: width, Graph: graph, BalFactor: 2},
		&algo.JCostBalSepLocal{K: width, Graph: graph, BalFactor: 2, JCosts: costs},
		&algo.BalSepHybrid{K: width, Graph: graph, BalFactor: 2, Depth: 0},
		&algo.BalSepHybrid{K: width, Graph: graph, BalFactor: 2, Depth: 1},
	}
	for _, solver := range solvers {
		solver.SetGenerator(lib.ParallelSearchGen{})
	}
	return solvers
}

// TestNoLeftovers checks that no goroutine is still running once an algorithm has returned. They would take up time and
// memory, and could fail when another graph is parsed.
func TestNoLeftovers(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	rejected := 0

	for round := 0; round < 25; round++ {
		width := 2
		graph := getSparseGraph(r, 8+r.Intn(4), 13+r.Intn(5))

		for _, solver := range getParallelSolvers(graph, width) {
			before := runtime.NumGoroutine()
			decomp := solver.FindDecomp()

			// a goroutine might still be counted right after its last statement
			after := runtime.NumGoroutine()
			for wait := 0; after > before && wait < 20; wait++ {
				time.Sleep(time.Millisecond)
				after = runtime.NumGoroutine()
			}
			if after > before {
				t.Fatalf("round %v: %v left %v goroutines behind", round, solver.Name(), after-before)
			}

			if reflect.DeepEqual(decomp, lib.Decomp{}) {
				rejected++
				continue
			}
			decomp.RestoreSubedges()
			if !decomp.Correct(graph) || decomp.CheckWidth() > width {
				t.Errorf("round %v: %v found an incorrect decomposition for %v:\n%v", round, solver.Name(), graph, decomp)
			}
		}
	}

	if rejected == 0 {
		t.Error("no graph without a decomposition was tested")
	}
}

// TestSearchStop checks that a search ends without a result once it is told to stop
func TestSearchStop(t *testing.T) {
	graph := getCycle(40)
	stopped := false
	search := lib.ParallelSearchGen{}.GetSearch(&graph, &graph.Edges, 2, lib.SplitCombin(graph.Edges.Len(), 2, 1, false))
	search.(lib.StoppableSearch).SetStop(func() bool { return stopped })

	search.FindNext(lib.BalancedCheck{})
	if search.SearchEnded() || len(search.GetResult()) == 0 {
		t.Fatal("found no balanced separator of a cycle")
	}
	stopped = true
	search.FindNext(lib.BalancedCheck{})
	if !search.SearchEnded() {
		t.Error("the search continued after being stopped")
	}
}
