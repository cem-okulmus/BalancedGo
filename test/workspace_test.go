package tests

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/cem-okulmus/BalancedGo/lib"
	"github.com/cem-okulmus/disjoint"
)

// getSparseGraph produces a random graph that usually has many components relative to a small separator
func getSparseGraph(r *rand.Rand, vertices int, edges int) lib.Graph {
	var output []string
	for i := 0; i < edges; i++ {
		var names []string
		for _, v := range r.Perm(vertices)[:1+r.Intn(3)] {
			names = append(names, fmt.Sprint("v", v))
		}
		output = append(output, fmt.Sprintf("e%v(%v)", i, strings.Join(names, ",")))
	}
	graph, _ := lib.GetGraph(strings.Join(output, ",") + ".")
	return graph
}

// getSubproblem selects some edges of a graph, and adds special edges
func getSubproblem(r *rand.Rand, graph lib.Graph) lib.Graph {
	output := lib.Graph{Edges: getSelection(r, graph, r.Intn(graph.Edges.Len()+1))}
	for i := r.Intn(4); i > 0; i-- {
		output.Special = append(output.Special, getSelection(r, graph, 1+r.Intn(2)))
	}
	return output
}

func getSelection(r *rand.Rand, graph lib.Graph, size int) lib.Edges {
	return lib.GetSubset(graph.Edges, r.Perm(graph.Edges.Len())[:size])
}

func sorted(vertices []int) []int {
	output := append([]int{}, vertices...)
	sort.Ints(output)
	return output
}

// describe lists the components in a way that doesn't depend on any order
func describe(comps []lib.Graph) []string {
	var output []string
	for _, c := range comps {
		var edges, special []string
		for _, e := range c.Edges.Slice() {
			edges = append(edges, fmt.Sprint(e.Name))
		}
		for _, s := range c.Special {
			special = append(special, fmt.Sprint(sorted(s.Vertices())))
		}
		sort.Strings(edges)
		sort.Strings(special)
		output = append(output, fmt.Sprint(edges, special, sorted(c.Vertices())))
	}
	sort.Strings(output)
	return output
}

// TestWorkspace makes sure that a Workspace, used many times, gives the same results as the general functions,
// also for graphs with special edges.
func TestWorkspace(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 200; round++ {
		graph := getSparseGraph(r, 5+r.Intn(30), 3+r.Intn(30))
		workspace := lib.NewWorkspace(graph.Edges)

		for i := 0; i < 20; i++ {
			sub := getSubproblem(r, graph)
			sep := getSelection(r, graph, r.Intn(3))
			plain := lib.Graph{Edges: sub.Edges, Special: sub.Special} // nothing computed yet

			comps := workspace.Components(&sub, sep)
			expected, _, _ := plain.GetComponents(sep, make(map[int]*disjoint.Element))
			if !reflect.DeepEqual(describe(comps), describe(expected)) {
				t.Fatalf("components of %v without %v:\n%v\nexpected:\n%v", plain, sep, comps, expected)
			}

			// use a component when possible, as the search does
			if len(comps) > 0 {
				sub = comps[r.Intn(len(comps))]
			} else {
				sub = lib.Graph{Edges: sub.Edges, Special: sub.Special}
			}
			plain = lib.Graph{Edges: sub.Edges, Special: sub.Special}
			vertices := plain.Vertices()

			conn, rest, bound := workspace.Split(&sub, sep.Vertices())
			if expected := lib.Inter(vertices, sep.Vertices()); !reflect.DeepEqual(sorted(conn), sorted(expected)) {
				t.Fatalf("conn is %v, expected %v", conn, expected)
			}
			if expected := lib.Diff(vertices, sep.Vertices()); !reflect.DeepEqual(sorted(rest), sorted(expected)) {
				t.Fatalf("rest is %v, expected %v", rest, expected)
			}
			if expected := lib.FilterVertices(graph.Edges, conn); bound.String() != expected.String() {
				t.Fatalf("bound is %v, expected %v", bound, expected)
			}
			edges := lib.NewEdges(sub.Edges.Slice())
			if !reflect.DeepEqual(sorted(sub.Edges.Vertices()), sorted(edges.Vertices())) {
				t.Fatalf("vertices of the edges are %v, expected %v", sub.Edges.Vertices(), edges.Vertices())
			}

			other := getSelection(r, graph, 1+r.Intn(3))
			extended := append(append([]int{}, vertices...), sep.Vertices()...)
			bag, expectedBag := workspace.Bag(&sub, sep.Vertices(), other), lib.Inter(other.Vertices(), extended)
			if !reflect.DeepEqual(bag, expectedBag) {
				t.Fatalf("bag is %v, expected %v", bag, expectedBag)
			}
		}
	}
}
