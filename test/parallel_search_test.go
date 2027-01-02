package tests

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// acceptAll accepts every selection of edges, so that all workers of a search always find something at the same time
type acceptAll struct{}

func (acceptAll) Check(H *lib.Graph, sep *lib.Edges, balFactor int, sets *lib.DisjointSet) bool {
	return true
}

// TestSearchComplete checks that a parallel search returns every result exactly once, even if many workers find one at
// the same time and only one of them can be returned
func TestSearchComplete(t *testing.T) {
	for edges := 1; edges <= 12; edges++ {
		graph := getCycle(edges)
		for width := 1; width <= 3; width++ {
			for _, pred := range []lib.Predicate{acceptAll{}, lib.BalancedCheck{}} {
				// determine the expected results without a search
				expected := make(map[string]int)
				for _, gen := range lib.SplitCombin(edges, width, 1, false) {
					for gen.HasNext() {
						sep := graph.GetSubset(gen.GetNext())
						if pred.Check(&graph, &sep, 2, lib.NewDisjointSet()) {
							expected[fmt.Sprint(gen.GetNext())]++
						}
						gen.Confirm()
					}
				}

				found := make(map[string]int)
				search := lib.ParallelSearchGen{}.GetSearch(&graph, &graph.Edges, 2, lib.SplitCombin(edges, width, 8, false))
				for search.FindNext(pred); !search.SearchEnded(); search.FindNext(pred) {
					found[fmt.Sprint(search.GetResult())]++
				}

				if fmt.Sprint(found) != fmt.Sprint(expected) {
					t.Fatalf("%v edges, width %v, %T: found %v, expected %v", edges, width, pred, found, expected)
				}
			}
		}
	}
}

// panicking fails like a check with a bug would
type panicking struct{}

func (panicking) Check(H *lib.Graph, sep *lib.Edges, balFactor int, sets *lib.DisjointSet) bool {
	panic("bug in check")
}

// TestSearchPanic checks that a bug in a check isn't hidden. Otherwise, the search would just end, and a graph could be
// rejected even though it has a decomposition. As the panic ends the program, this is run as a separate process.
func TestSearchPanic(t *testing.T) {
	if os.Getenv("TEST_SEARCH_PANIC") != "" {
		graph := getCycle(5)
		search := lib.ParallelSearchGen{}.GetSearch(&graph, &graph.Edges, 2, lib.SplitCombin(5, 2, 2, false))
		search.FindNext(panicking{})
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestSearchPanic$")
	cmd.Env = append(os.Environ(), "TEST_SEARCH_PANIC=1")
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "bug in check") {
		t.Errorf("the panic was hidden, error: %v, output:\n%s", err, output)
	}
}
