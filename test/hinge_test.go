package tests

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// oneNode puts the entire graph into a single node. This always covers every edge, so joining the
// hinges can only fail if the hingetree is wrong.
type oneNode struct{}

func (oneNode) Name() string           { return "oneNode" }
func (oneNode) SetWidth(K int)         {}
func (oneNode) FindDecomp() lib.Decomp { return lib.Decomp{} }
func (oneNode) FindDecompGraph(G lib.Graph) lib.Decomp {
	return lib.Decomp{Graph: G, Root: lib.Node{Bag: G.Vertices(), Cover: G.Edges}}
}

func checkHinges(t *testing.T, input string) {
	t.Helper()
	defer func() {
		if err := recover(); err != nil {
			t.Fatalf("can't join the hinges of %v: %v", input, err)
		}
	}()
	graph, _ := lib.GetGraph(input)
	for i := 0; i < 20; i++ { // the order of the hinges is random
		if d := lib.GetHingeTree(graph).DecompHinge(oneNode{}, graph); !d.Correct(graph) {
			t.Fatalf("wrong decomposition for %v: %v", input, d)
		}
	}
}

// TestHingeCoveredEdge splits at f, then at e, which covers f, and then at g. The hinge below f must
// stay connected to a.
func TestHingeCoveredEdge(t *testing.T) {
	checkHinges(t, "f(a), p(a,x), e(a,b), q(b,y), g(b,c), r(c,d), s(d,z).")
}

func TestHingeRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 300; round++ {
		var edges []string
		for i := 0; i < 4+r.Intn(12); i++ {
			var vertices []string
			for _, v := range r.Perm(12)[:1+r.Intn(3)] {
				vertices = append(vertices, fmt.Sprint("v", v))
			}
			edges = append(edges, fmt.Sprintf("e%v(%v)", i, strings.Join(vertices, ",")))
		}
		checkHinges(t, strings.Join(edges, ", ")+".")
	}
}
