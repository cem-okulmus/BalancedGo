package lib

// disjoint.go implements a disjoint-set data structure on vertices, used to compute connected components

// DisjointSet is used to compute the connected components of graphs. It holds arrays indexed by vertex, which are
// reused between calls. It never changes a graph, so the same graph can be used by multiple goroutines at once. But each
// of them needs its own DisjointSet.
type DisjointSet struct {
	round      int   // increased instead of clearing the two slices below
	vertexMark []int // a vertex is marked if its entry equals round
	vertexSeen []int // parent and comp are only valid for a vertex if its entry equals round

	parent []int // union-find structure on the vertices
	comp   []int // the component of each representative in parent, or -1

	edgeComp  []int // the component of each edge, followed by those of the special edges. It is -1 if fully covered
	sizes     []int // number of edges in each component
	sizesSp   []int // number of special edges in each component
	coveredSp int   // number of special edges that are fully covered
}

// NewDisjointSet creates a DisjointSet, which can be used for any graph
func NewDisjointSet() *DisjointSet {
	return &DisjointSet{}
}

// grow makes sure there is an entry for every vertex, as vertices can be added after parsing
func (d *DisjointSet) grow() {
	missing := encode + 1 - len(d.vertexMark)
	if missing <= 0 {
		return
	}
	d.vertexMark = append(d.vertexMark, make([]int, missing)...)
	d.vertexSeen = append(d.vertexSeen, make([]int, missing)...)
	d.parent = append(d.parent, make([]int, missing)...)
	d.comp = append(d.comp, make([]int, missing)...)
}

// mark marks the given vertices, and unmarks all others
func (d *DisjointSet) mark(vertices []int) {
	d.round++
	for _, v := range vertices {
		d.vertexMark[v] = d.round
	}
}

func (d *DisjointSet) marked(v int) bool {
	return d.vertexMark[v] == d.round
}

// find returns the representative of v
func (d *DisjointSet) find(v int) int {
	for d.parent[v] != v {
		d.parent[v] = d.parent[d.parent[v]]
		v = d.parent[v]
	}
	return v
}

// union connects all vertices that are not marked with the representative rep, and returns it. If rep is -1, the
// representative of the first such vertex is used. It returns -1 if there is none.
func (d *DisjointSet) union(rep int, vertices []int) int {
	for _, v := range vertices {
		if d.marked(v) {
			continue
		}
		if d.vertexSeen[v] != d.round {
			d.vertexSeen[v] = d.round
			d.parent[v] = v
			d.comp[v] = -1
		}
		if rep == -1 {
			rep = d.find(v)
		} else {
			d.parent[d.find(v)] = rep
		}
	}
	return rep
}

// assign computes to which component of g relative to sep each edge belongs, and the sizes of the components. They are
// ordered by their first edge, followed by the ones that consist only of special edges.
func (d *DisjointSet) assign(g *Graph, sep *Edges) {
	d.grow()
	d.round++
	for _, e := range sep.slice {
		for _, v := range e.Vertices {
			d.vertexMark[v] = d.round
		}
	}

	// Merge the vertices of each edge, and remember one of them to later find the component of the edge
	d.edgeComp = d.edgeComp[:0]
	for i := range g.Edges.slice {
		d.edgeComp = append(d.edgeComp, d.union(-1, g.Edges.slice[i].Vertices))
	}
	for i := range g.Special {
		rep := -1
		for _, e := range g.Special[i].slice {
			rep = d.union(rep, e.Vertices)
		}
		d.edgeComp = append(d.edgeComp, rep)
	}

	// Number the components and count their edges
	d.sizes, d.sizesSp, d.coveredSp = d.sizes[:0], d.sizesSp[:0], 0
	for i, v := range d.edgeComp {
		special := i >= len(g.Edges.slice)
		if v == -1 {
			if special {
				d.coveredSp++
			}
			continue
		}
		rep := d.find(v)
		c := d.comp[rep]
		if c == -1 {
			c = len(d.sizes)
			d.comp[rep] = c
			d.sizes = append(d.sizes, 0)
			d.sizesSp = append(d.sizesSp, 0)
		}
		d.edgeComp[i] = c
		if special {
			d.sizesSp[c]++
		} else {
			d.sizes[c]++
		}
	}
}

// components computes the connected components of g relative to sep. After this, edgeComp holds the position in the
// output for each edge.
func (d *DisjointSet) components(g *Graph, sep *Edges) []Graph {
	d.assign(g, sep)

	// All components are stored in a single slice. Their capacity is limited, so appending to one can't affect another.
	total := 0
	for _, size := range d.sizes {
		total += size
	}
	storage := make([]Edge, total)
	compEdges := make([][]Edge, len(d.sizes))
	start := 0
	for c, size := range d.sizes {
		compEdges[c] = storage[start : start : start+size]
		start += size
	}
	edges := g.Edges.slice
	for i := range edges {
		if c := d.edgeComp[i]; c != -1 {
			compEdges[c] = append(compEdges[c], edges[i])
		}
	}

	output := make([]Graph, len(d.sizes), len(d.sizes)+d.coveredSp)
	for c := range output {
		output[c].Edges = NewEdges(compEdges[c])
	}
	for i, c := range d.edgeComp[len(edges):] {
		if c != -1 {
			output[c].Special = append(output[c].Special, g.Special[i])
		} else { // covered special edges still need to occur in the decomposition
			output = append(output, Graph{Edges: NewEdges([]Edge{}), Special: []Edges{g.Special[i]}})
		}
	}
	return output
}

// balanced checks if no component of g relative to sep has more than limit edges, without creating the components
func (d *DisjointSet) balanced(g *Graph, sep *Edges, limit int) bool {
	d.assign(g, sep)

	if d.coveredSp > 0 && limit < 1 { // each covered special edge is a component of its own
		return false
	}
	for c := range d.sizes {
		if d.sizes[c]+d.sizesSp[c] > limit {
			return false
		}
	}
	return true
}
