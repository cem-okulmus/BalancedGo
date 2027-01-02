package tests

import (
	"reflect"
	"testing"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// TestRerootCached checks that Reroot finds a node no matter which values have been computed and cached for the covers
func TestRerootCached(t *testing.T) {
	graph, _ := lib.GetGraph("a(x,y),b(y,z),c(z,w).")

	// getCover produces a new cover each time, so that nothing is cached for it yet
	getCover := func(i int, cached bool) lib.Edges {
		cover := lib.NewEdges([]lib.Edge{graph.Edges.Slice()[i]})
		if cached {
			cover.Vertices()
			cover.Hash()
		}
		return cover
	}
	getNode := func(i int, cached bool, children ...lib.Node) lib.Node {
		return lib.Node{Bag: graph.Edges.Slice()[i].Vertices, Cover: getCover(i, cached), Children: children}
	}

	for _, inTree := range []bool{false, true} {
		for _, inChild := range []bool{false, true} {
			tree := getNode(0, inTree, getNode(1, inTree, getNode(2, inTree)))
			output := tree.Reroot(getNode(2, inChild))

			// the path a - b - c has to be reversed, without losing or repeating a node
			var names []string
			for node := output; ; node = node.Children[0] {
				names = append(names, node.Cover.String())
				if len(node.Children) != 1 {
					if len(node.Children) > 1 {
						t.Errorf("too many children after rerooting: %v", output)
					}
					break
				}
			}
			if expected := []string{"{c}", "{b}", "{a}"}; !reflect.DeepEqual(names, expected) {
				t.Errorf("cached in tree: %v, in child: %v, got %v, expected %v", inTree, inChild, names, expected)
			}
		}
	}
}

// TestRerootMissing checks that Reroot still refuses a node that is not part of the tree
func TestRerootMissing(t *testing.T) {
	graph, _ := lib.GetGraph("a(x,y),b(y,z),c(z,w).")
	edges := graph.Edges.Slice()
	node := func(bag int, cover int) lib.Node {
		return lib.Node{Bag: edges[bag].Vertices, Cover: lib.NewEdges([]lib.Edge{edges[cover]})}
	}
	tree := node(0, 0)
	tree.Children = []lib.Node{node(1, 1)}

	for _, missing := range []lib.Node{node(2, 2), node(1, 2), node(2, 1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("rerooted at a node that is not part of the tree: %v", missing)
				}
			}()
			tree.Reroot(missing)
		}()
	}
}
