package lib

import "sort"

// workspace.go provides the operations det-k-decomp needs for every subproblem and every separator. They do the
// same as the more general functions on graphs, but use arrays indexed by vertex instead of maps and nested loops.

// Workspace holds arrays that are reused between calls. It must not be used by multiple goroutines at once.
type Workspace struct {
	edges    Edges   // the edges a separator can be formed from
	incident [][]int // for each vertex, the positions in edges of all edges containing it

	edgeMark []int // a position in edges is marked if its entry equals round

	DisjointSet
}

// NewWorkspace creates a Workspace, where edges are those that can be used to form separators
func NewWorkspace(edges Edges) *Workspace {
	w := &Workspace{edges: edges, edgeMark: make([]int, edges.Len())}
	w.grow()
	for i, e := range edges.Slice() {
		for _, v := range e.Vertices {
			w.incident[v] = append(w.incident[v], i)
		}
	}
	return w
}

// grow makes sure there is an entry for every vertex, as vertices can be added after parsing
func (w *Workspace) grow() {
	w.DisjointSet.grow()
	if missing := len(w.vertexMark) - len(w.incident); missing > 0 {
		w.incident = append(w.incident, make([][]int, missing)...)
	}
}

// computeVertices fills in the vertices of g and of its edges, unless they are known already
func (w *Workspace) computeVertices(g *Graph) {
	if len(g.vertices) > 0 {
		return
	}
	w.round++
	var output []int
	add := func(vertices []int) {
		for _, v := range vertices {
			if !w.marked(v) {
				w.vertexMark[v] = w.round
				output = append(output, v)
			}
		}
	}

	for _, e := range g.Edges.Slice() {
		add(e.Vertices)
	}
	if len(g.Edges.vertices) == 0 {
		g.Edges.vertices = output[:len(output):len(output)]
	}
	for i := range g.Special {
		add(g.Special[i].Vertices())
	}
	g.vertices = output
}

// Split divides the vertices of g into those inside of oldSep and all others. It also returns the edges that
// contain at least one vertex of the former, in their original order.
func (w *Workspace) Split(g *Graph, oldSep []int) (conn []int, rest []int, bound Edges) {
	w.grow()
	w.computeVertices(g)

	w.mark(oldSep)
	for _, v := range g.vertices {
		if w.marked(v) {
			conn = append(conn, v)
		} else {
			rest = append(rest, v)
		}
	}

	var positions []int
	for _, v := range conn {
		for _, i := range w.incident[v] {
			if w.edgeMark[i] != w.round {
				w.edgeMark[i] = w.round
				positions = append(positions, i)
			}
		}
	}
	sort.Ints(positions)

	return conn, rest, GetSubset(w.edges, positions)
}

// Bag returns the vertices of sep that occur in g or in oldSep. The ones that only occur in oldSep are not needed to
// decompose g. But without them, the special condition can be violated once a hingetree changes the root.
func (w *Workspace) Bag(g *Graph, oldSep []int, sep Edges) []int {
	w.grow()
	w.computeVertices(g)

	w.mark(g.vertices)
	for _, v := range oldSep {
		w.vertexMark[v] = w.round
	}
	var output []int
	for _, v := range sep.Vertices() {
		if w.marked(v) {
			output = append(output, v)
		}
	}
	return output
}

// Components computes the connected components of g relative to sep, just like GetComponents
func (w *Workspace) Components(g *Graph, sep Edges) []Graph {
	return w.components(g, &sep)
}
