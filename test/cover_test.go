package tests

import (
	"math/rand"
	"testing"
	"time"

	"github.com/cem-okulmus/BalancedGo/lib"
)

//TestCover simply checks if cover can still run to the end, for a random input graph
func TestCover(t *testing.T) {
	s := rand.NewSource(time.Now().UnixNano())
	r := rand.New(s)

	graph, _ := getRandomGraph(100)

	k := r.Intn(10) + 1

	c := lib.NewCover(k, []int{}, graph.Edges, graph.Vertices())

	for c.HasNext {
		c.NextSubset()
	}

}

func shuffle(input lib.Edges) lib.Edges {
	rand.Seed(time.Now().UTC().UnixNano())
	a := make([]lib.Edge, len(input.Slice()))
	copy(a, input.Slice())

	for i := len(a) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		a[i], a[j] = a[j], a[i]
	}

	return lib.NewEdges(a)
}

//TestCover2 also checks if Cover works for non-empty Conn
func TestCover2(t *testing.T) {
	graph, _ := getRandomGraph(100)
	oldSep := getRandomSep(graph, 10)

	conn := lib.Inter(oldSep.Vertices(), graph.Vertices())
	bound := lib.FilterVertices(graph.Edges, oldSep.Vertices())

	gen := lib.NewCover(oldSep.Len(), conn, bound, graph.Vertices())

	for gen.HasNext {
		gen.NextSubset()
	}
}

// TestCoverComplete compares Cover with a brute-force search. It must only return covers of conn, and must find every
// minimal cover that leaves room for, or already contains, an edge from inside the component.
func TestCoverComplete(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 500; round++ {
		graph := getSparseGraph(r, 4+r.Intn(6), 3+r.Intn(7))
		var conn, comp []int
		for _, v := range graph.Vertices() {
			if r.Intn(2) == 0 {
				conn = append(conn, v)
			}
			if r.Intn(2) == 0 {
				comp = append(comp, v)
			}
		}
		bound := lib.FilterVertices(graph.Edges, conn)
		k := 1 + r.Intn(4)

		found := make(map[int]bool)
		gen := lib.NewCover(k, conn, bound, comp) // this also sorts bound, so positions stay valid
		for gen.HasNext {
			if gen.NextSubset() == -1 {
				continue
			}
			set := 0
			for _, i := range gen.Subset {
				set |= 1 << uint(i)
			}
			sep := lib.GetSubset(bound, gen.Subset)
			if sep.Len() > k || !lib.Subset(conn, sep.Vertices()) {
				t.Fatalf("not a cover of %v with at most %v edges: %v", conn, k, sep.FullString())
			}
			if found[set] {
				t.Fatalf("returned twice: %v", sep.FullString())
			}
			found[set] = true
		}

		covers := func(set int) (sep lib.Edges, ok bool) {
			var selection []int
			for i := 0; i < bound.Len(); i++ {
				if set&(1<<uint(i)) != 0 {
					selection = append(selection, i)
				}
			}
			sep = lib.GetSubset(bound, selection)
			return sep, lib.Subset(conn, sep.Vertices())
		}
	SETS:
		for set := 0; set < 1<<uint(bound.Len()); set++ {
			sep, ok := covers(set)
			if !ok || sep.Len() > k {
				continue
			}
			for i := 0; i < bound.Len(); i++ {
				if set&(1<<uint(i)) != 0 {
					if _, ok := covers(set &^ (1 << uint(i))); ok {
						continue SETS // not minimal
					}
				}
			}
			inside := len(lib.Inter(lib.Diff(sep.Vertices(), conn), comp)) > 0
			if (inside || sep.Len() < k) && !found[set] {
				t.Fatalf("missing cover of %v for k=%v: %v", conn, k, sep.FullString())
			}
		}
	}
}
