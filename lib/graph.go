package lib

import (
	"bytes"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// A Graph is a collection of (special) edges
type Graph struct {
	Edges    Edges
	Special  []Edges
	vertices []int
}

func (g Graph) String() string {
	var buffer bytes.Buffer
	buffer.WriteString("{")
	for i, e := range g.Edges.Slice() {
		buffer.WriteString(e.String())
		if i != g.Edges.Len()-1 {
			buffer.WriteString(", ")
		}
	}
	buffer.WriteString("}")

	if len(g.Special) > 0 {
		buffer.WriteString(" & Special Edges [")
		for i := range g.Special {
			buffer.WriteString(g.Special[i].String())
			if i != len(g.Special)-1 {
				buffer.WriteString(", ")
			}
		}
		buffer.WriteString(" ]")
	}

	return buffer.String()
}

func (g Graph) equal(other Graph) bool {
	return cmp.Equal(g, other, cmpopts.IgnoreUnexported(g), cmp.Comparer(equalEdges))
}

// Vertices produces the union of all vertices from all edges of the graph
func (g *Graph) Vertices() []int {
	if len(g.vertices) > 0 {
		return g.vertices
	}
	var output []int
	for _, otherE := range g.Edges.Slice() {
		output = append(output, otherE.Vertices...)
	}
	for i := range g.Special {
		output = append(output, g.Special[i].Vertices()...)
	}
	g.vertices = RemoveDuplicates(output)
	return g.vertices
}

// Len returns the number of edges and special edges of the graph
func (g Graph) Len() int {
	return g.Edges.Len() + len(g.Special)
}

// GetSubset produces a selection of edges from slice of integers s
// used as indices. This is used to select new potential separators.
// Note that special edges are ignored here, since they should never be
// considered when choosing a separator
func GetSubset(edges Edges, s []int) Edges {
	var output []Edge
	for _, i := range s {
		output = append(output, edges.Slice()[i])
	}
	return NewEdges(output)
}

// GetSubset is as above, but the first parameter is omitted when used as the method call of a graph
func (g Graph) GetSubset(s []int) Edges {
	return GetSubset(g.Edges, s)
}

// GetComponents computes the connected components of g relative to sep, ordered by their first edge. It also returns a map
// from the name of each edge to the position of its component, and the edges that are fully covered by sep and thus occur
// in no component. The given DisjointSet can be reused, but not by multiple goroutines at once.
func (g Graph) GetComponents(sep Edges, sets *DisjointSet) ([]Graph, map[int]int, []Edge) {
	output := sets.components(&g, &sep)

	var isolatedEdges []Edge
	edgeToComp := make(map[int]int, g.Edges.Len())
	for i, e := range g.Edges.Slice() {
		if c := sets.edgeComp[i]; c != -1 {
			edgeToComp[e.Name] = c
		} else {
			isolatedEdges = append(isolatedEdges, e)
		}
	}

	return output, edgeToComp, isolatedEdges
}

// FilterVertices filters an Edges slice for a given set of vertices.
// Edges are only removed, if they have an empty intersection with the vertex set.
func FilterVertices(edges Edges, vertices []int) Edges {
	var output []Edge

	for _, e := range edges.Slice() {
		if len(Inter(e.Vertices, vertices)) > 0 {
			output = append(output, e)
		}
	}

	return NewEdges(output)
}

// FilterVerticesStrict filters an Edges slice for a given set of vertices.
// Edges are removed if they are not full subsets of the vertex set
func FilterVerticesStrict(edges Edges, vertices []int) Edges {
	var output []Edge

	for _, e := range edges.Slice() {
		if Subset(e.Vertices, vertices) {
			output = append(output, e)
		}
	}

	return NewEdges(output)
}

// CutEdges filters an Edges slice for a given set of vertices.
// Edges are transformed to their intersection against the vertex set,
// producing the induced subgraph
func CutEdges(edges Edges, vertices []int) Edges {
	var output []Edge

	for i := range edges.Slice() {
		inter := Inter(edges.Slice()[i].Vertices, vertices)
		if len(inter) > 0 {
			name := edges.Slice()[i].Name
			output = append(output, Edge{Name: name, Vertices: inter})
		}
	}

	return NewEdges(output)
}

// ComputeSubEdges computes all relevant subedges to produce a GHD of width K
func (g Graph) ComputeSubEdges(K int) Graph {
	var output = g.Edges.Slice()

	for _, e := range g.Edges.Slice() {
		edgesWihoutE := diffEdges(g.Edges, e)
		gen := getCombin(edgesWihoutE.Len(), K)
		for gen.HasNext() {
			subset := GetSubset(edgesWihoutE, gen.Combination)
			var tuple = subset.Vertices()
			output = append(output, Edge{Vertices: Inter(e.Vertices, tuple)}.subedges()...)
			gen.Confirm()
		}
	}

	return Graph{Edges: removeDuplicateEdges(output)}
}

// GetBIP computes the BIP number of the graph
func (g Graph) GetBIP() int {
	var output int

	edges := g.Edges.Slice()

	for i := range edges {
		for j := range edges {
			if j <= i {
				continue
			}
			tmp := len(Inter(edges[i].Vertices, edges[j].Vertices))
			if tmp > output {
				output = tmp
			}
		}
	}

	return output
}

//ToHyberBenchFormat transforms the graph structure to a string in HyperBench Format. This is only relevant for
// generated instances with no existing string representation. Using this with a parsed graph is not the target use
// case, only used for internal testing
func (g Graph) ToHyberBenchFormat() string {
	var buffer bytes.Buffer

	for i, e := range g.Edges.Slice() {
		buffer.WriteString(e.FullStringInt())
		if i != g.Edges.Len()-1 {
			buffer.WriteString(",\n")
		}
	}

	buffer.WriteString(".")
	return buffer.String()
}

// func (b big.Int) CountOnes() int {
// 	tmp := 0
// 	for i := 0; i < b.BitLen(); i++ {
// 		if b.Bit(i) == 1 {
// 			tmp++
// 		}
// 	}
// 	return tmp
// }

func (g *Graph) MakeEdgesDistinct() []int {
	// TODO: check if edges already distinct, skip this if so

	tmp := []int{}
	newEdges := []Edge{}

	for _, e := range g.Edges.Slice() {
		e.Vertices = append(e.Vertices, encode)
		tmp = append(tmp, encode)
		newEdges = append(newEdges, e)
		encode++
	}

	g.Edges = NewEdges(newEdges)

	return tmp
}

func (n *Node) RemoveVertices(vertices []int) {
	n.Bag = Diff(n.Bag, vertices)

	nuEdges := []Edge{}

	for _, e := range n.Cover.Slice() {
		e.Vertices = Diff(e.Vertices, vertices)
		nuEdges = append(nuEdges, e)
	}

	n.Cover = NewEdges(nuEdges)

	for i := range n.Children {
		n.Children[i].RemoveVertices(vertices)
	}

}
