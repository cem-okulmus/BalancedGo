package lib

import "sort"

// workspace.go provides the operations det-k-decomp needs for every subproblem and every separator. They do the
// same as the more general functions on graphs, but use arrays indexed by vertex instead of maps and nested loops.

// Workspace holds arrays that are reused between calls. It must not be used by multiple goroutines at once.
type Workspace struct {
	edges    Edges   // the edges a separator can be formed from
	incident [][]int // for each vertex, the positions in edges of all edges containing it

	round      int   // increased instead of clearing the two slices below
	vertexMark []int // a vertex is marked if its entry equals round
	edgeMark   []int // same for the positions in edges

	parent []int // union-find structure on the vertices
	comp   []int // the component of each representative in parent, or -1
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
	missing := encode + 1 - len(w.vertexMark)
	if missing <= 0 {
		return
	}
	w.incident = append(w.incident, make([][]int, missing)...)
	w.vertexMark = append(w.vertexMark, make([]int, missing)...)
	w.parent = append(w.parent, make([]int, missing)...)
	w.comp = append(w.comp, make([]int, missing)...)
}

// mark marks the given vertices, and unmarks all others
func (w *Workspace) mark(vertices []int) {
	w.round++
	for _, v := range vertices {
		w.vertexMark[v] = w.round
	}
}

func (w *Workspace) marked(v int) bool {
	return w.vertexMark[v] == w.round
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

// find returns the representative of v
func (w *Workspace) find(v int) int {
	for w.parent[v] != v {
		w.parent[v] = w.parent[w.parent[v]]
		v = w.parent[v]
	}
	return v
}

// union connects all vertices that are not marked, and returns one of them, or -1 if there are none
func (w *Workspace) union(vertices []int) int {
	first := -1
	for _, v := range vertices {
		if w.marked(v) {
			continue
		}
		if first == -1 {
			first = w.find(v)
		} else {
			w.parent[w.find(v)] = first
		}
	}
	return first
}

// Components computes the connected components of g relative to sep, just like GetComponents. Components are ordered
// by their first edge, followed by the ones that consist only of special edges.
func (w *Workspace) Components(g *Graph, sep Edges) []Graph {
	w.grow()
	w.computeVertices(g)

	for _, v := range g.vertices {
		w.parent[v] = v
		w.comp[v] = -1
	}
	w.round++
	for _, e := range sep.Slice() {
		for _, v := range e.Vertices {
			w.vertexMark[v] = w.round
		}
	}

	// Merge the vertices of each edge, and remember one of them to later find the component of the edge
	edges := g.Edges.Slice()
	reps := make([]int, len(edges)+len(g.Special))
	repsSp := reps[len(edges):]
	for i := range edges {
		reps[i] = w.union(edges[i].Vertices)
	}
	for i := range g.Special {
		repsSp[i] = w.union(g.Special[i].Vertices())
	}

	// Number the components and count their edges, to be able to store all of them in a single slice
	var sizes []int
	total := 0
	for i, v := range reps {
		if v == -1 {
			continue // fully covered by sep
		}
		r := w.find(v)
		if w.comp[r] == -1 {
			w.comp[r] = len(sizes)
			sizes = append(sizes, 0)
		}
		reps[i] = w.comp[r]
		if i < len(edges) {
			sizes[w.comp[r]]++
			total++
		}
	}

	storage := make([]Edge, total)
	compEdges := make([][]Edge, len(sizes))
	start := 0
	for c, size := range sizes {
		compEdges[c] = storage[start : start : start+size]
		start += size
	}
	for i := range edges {
		if c := reps[i]; c != -1 {
			compEdges[c] = append(compEdges[c], edges[i])
		}
	}

	output := make([]Graph, len(sizes))
	for c := range output {
		output[c].Edges = NewEdges(compEdges[c])
	}
	for i, c := range repsSp {
		if c != -1 {
			output[c].Special = append(output[c].Special, g.Special[i])
		} else { // covered special edges still need to occur in the decomposition
			output = append(output, Graph{Edges: NewEdges([]Edge{}), Special: []Edges{g.Special[i]}})
		}
	}
	return output
}
