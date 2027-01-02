package tests

import (
	"math/rand"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// naiveComponents computes the components of g relative to sep by repeatedly collecting everything that shares a vertex
// outside of sep. It is used to check the faster versions. It also returns the edges that are fully covered by sep.
func naiveComponents(g lib.Graph, sep lib.Edges) ([]lib.Graph, []lib.Edge) {
	var output []lib.Graph
	var covered []lib.Edge
	usedEdge, usedSpecial := make([]bool, g.Edges.Len()), make([]bool, len(g.Special))

	// collect extends a component until nothing can be added to it
	collect := func(comp lib.Graph, reached []int) lib.Graph {
		for changed := true; changed; {
			changed = false
			for i, e := range g.Edges.Slice() {
				if !usedEdge[i] && len(lib.Inter(e.Vertices, reached)) > 0 {
					usedEdge[i], changed = true, true
					comp.Edges = lib.NewEdges(append(comp.Edges.Slice(), e))
					reached = append(reached, lib.Diff(e.Vertices, sep.Vertices())...)
				}
			}
			for i := range g.Special {
				special := lib.NewEdges(g.Special[i].Slice())
				if !usedSpecial[i] && len(lib.Inter(special.Vertices(), reached)) > 0 {
					usedSpecial[i], changed = true, true
					comp.Special = append(comp.Special, special)
					reached = append(reached, lib.Diff(special.Vertices(), sep.Vertices())...)
				}
			}
		}
		return comp
	}

	for i, e := range g.Edges.Slice() {
		if outside := lib.Diff(e.Vertices, sep.Vertices()); len(outside) == 0 {
			covered = append(covered, e)
		} else if !usedEdge[i] {
			output = append(output, collect(lib.Graph{Edges: lib.NewEdges(nil)}, outside))
		}
	}
	for i := range g.Special {
		special := lib.NewEdges(g.Special[i].Slice())
		if outside := lib.Diff(special.Vertices(), sep.Vertices()); len(outside) == 0 {
			output = append(output, lib.Graph{Edges: lib.NewEdges(nil), Special: []lib.Edges{special}})
		} else if !usedSpecial[i] {
			output = append(output, collect(lib.Graph{Edges: lib.NewEdges(nil)}, outside))
		}
	}

	return output, covered
}

// connected checks if g is a single component relative to sep
func connected(g lib.Graph, sep lib.Edges) bool {
	comps, covered := naiveComponents(g, sep)
	return len(comps) == 1 && len(covered) == 0
}

// TestGetComponents compares all results of GetComponents and BalancedCheck with the naive computation, while the same
// DisjointSet is used many times and for different graphs.
func TestGetComponents(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	sets := lib.NewDisjointSet()
	balanced, unbalanced := 0, 0

	for round := 0; round < 300; round++ {
		graph := getSparseGraph(r, 5+r.Intn(30), 3+r.Intn(30))

		for i := 0; i < 20; i++ {
			sub := getSubproblem(r, graph)
			sep := getSelection(r, graph, r.Intn(4))

			comps, edgeToComp, covered := sub.GetComponents(sep, sets)
			expected, expectedCovered := naiveComponents(sub, sep)
			if !reflect.DeepEqual(describe(comps), describe(expected)) {
				t.Fatalf("components of %v without %v:\n%v\nexpected:\n%v", sub, sep, comps, expected)
			}
			if !reflect.DeepEqual(covered, expectedCovered) {
				t.Fatalf("covered edges of %v without %v are %v, expected %v", sub, sep, covered, expectedCovered)
			}

			inComps := 0
			for c := range comps {
				for _, e := range comps[c].Edges.Slice() {
					inComps++
					if pos, ok := edgeToComp[e.Name]; !ok || pos != c {
						t.Fatalf("edge %v is in component %v, but mapped to %v (%v)", e, c, pos, ok)
					}
				}
			}
			if len(edgeToComp) != inComps {
				t.Fatalf("%v edges are mapped to a component, expected %v", len(edgeToComp), inComps)
			}

			isBalanced := true
			for c := range expected {
				if expected[c].Len() > sub.Len()/2 {
					isBalanced = false
				}
			}
			for c := range sub.Special { // special edges can't be used as separators
				if reflect.DeepEqual(sorted(sub.Special[c].Vertices()), sorted(sep.Vertices())) {
					isBalanced = false
				}
			}
			if result := (lib.BalancedCheck{}).Check(&sub, &sep, 2, sets); result != isBalanced {
				t.Fatalf("%v is a balanced separator of %v: %v, expected %v", sep, sub, result, isBalanced)
			}
			if isBalanced {
				balanced++
			} else {
				unbalanced++
			}
		}
	}

	if balanced < 100 || unbalanced < 100 {
		t.Errorf("tested only %v balanced and %v unbalanced separators", balanced, unbalanced)
	}
}

// TestGetComponentsAppend makes sure that adding an edge to one component doesn't change the others
func TestGetComponentsAppend(t *testing.T) {
	graph, _ := lib.GetGraph("a(x,w),b(y,w),c(z,w),d(w).")
	edges := graph.Edges.Slice()
	comps, _, _ := graph.GetComponents(lib.NewEdges(edges[3:]), lib.NewDisjointSet())
	before := describe(comps[1:])
	_ = append(comps[0].Edges.Slice(), edges[3])
	if after := describe([]lib.Graph{{Edges: lib.NewEdges(comps[1].Edges.Slice())}, comps[2]}); !reflect.DeepEqual(after, before) {
		t.Errorf("components changed from %v to %v", before, after)
	}
}

// TestGetComponentsShared uses the same graph in multiple goroutines, as the parallel search does. Any change to the
// graph is reported when running this with the race detector.
func TestGetComponentsShared(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	graph := getSparseGraph(r, 20, 30)
	sub := lib.Graph{Edges: lib.NewEdges(graph.Edges.Slice())}
	for i := 0; i < 3; i++ {
		sub.Special = append(sub.Special, getSelection(r, graph, 2))
	}
	sep := getSelection(r, graph, 3)
	expected, _ := naiveComponents(sub, sep)
	expectedText := describe(expected)

	var wg sync.WaitGroup
	results := make([][]lib.Graph, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sets := lib.NewDisjointSet()
			for j := 0; j < 20; j++ {
				results[i], _, _ = sub.GetComponents(lib.NewEdges(sep.Slice()), sets)
			}
		}(i)
	}
	wg.Wait()
	for i := range results {
		if text := describe(results[i]); !reflect.DeepEqual(text, expectedText) {
			t.Errorf("components are %v, expected %v", text, expectedText)
		}
	}
}

// TestComponent makes sure the calculation of connected components works. This is done by  generating a random instance of a graph and a separator, and making sure the produced components fulfill th properties of being components of the seperator.
func TestComponents(t *testing.T) {

	s := rand.NewSource(time.Now().UnixNano())
	r := rand.New(s)

	graphInitial, _ := getRandomGraph(30)

	width := r.Intn(6) + 1
	sep := getRandomSep(graphInitial, width)

	// get components
	comps, _, _ := graphInitial.GetComponents(sep, lib.NewDisjointSet())

	// number of components must be >1

	if len(comps) == 0 && !lib.Subset(graphInitial.Vertices(), sep.Vertices()) {
		t.Error(" Compnent calculation error: empty number of components")
	}

	// Edges of sep must not occur in any of its components

	for _, c := range comps {
		for _, e := range c.Edges.Slice() {
			for _, s := range sep.Slice() {
				if reflect.DeepEqual(e, s) {
					t.Error("Component calculation error: contains edge of seperator")
				}
			}
		}
	}

	//  Check if components are vertex distinct, save for intersection with sep
	for i, c := range comps {
		for j, c2 := range comps {
			if i == j {
				continue
			}

			intersection := lib.Inter(c.Vertices(), c2.Vertices())

			if !lib.Subset(intersection, sep.Vertices()) {
				t.Error("Component calculation error: intersection components")
			}

		}
	}

	// Check if all components are connected

	for _, c := range comps {
		if !connected(c, sep) {
			t.Error("Component calculation error: found component that's not connected")
		}
	}

}
