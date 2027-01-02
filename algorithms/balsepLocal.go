package algorithms

import (
	"runtime"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// BalSepLocal implements the local Balanced Separator algorithm for computing GHDs.
// This will look for subedges locally, i.e. create them for each subgraph as needed.
type BalSepLocal struct {
	K         int
	Graph     lib.Graph
	BalFactor int
	Generator lib.SearchGenerator
}

// SetGenerator defines the type of Search to use
func (b *BalSepLocal) SetGenerator(Gen lib.SearchGenerator) {
	b.Generator = Gen
}

// SetWidth sets the current width parameter of the algorithm
func (b *BalSepLocal) SetWidth(K int) {
	b.K = K
}

func (b BalSepLocal) findGHD(K int) lib.Decomp {
	return b.findDecomp(b.Graph, nil)
}

// FindDecomp finds a decomp
func (b BalSepLocal) FindDecomp() lib.Decomp {
	return b.findDecomp(b.Graph, nil)
}

// FindDecompGraph finds a decomp, for an explicit graph
func (b BalSepLocal) FindDecompGraph(G lib.Graph) lib.Decomp {
	return b.findDecomp(G, nil)
}

// Name returns the name of the algorithm
func (b BalSepLocal) Name() string {
	return "BalSep Local"
}

func searchSubEdge(g *BalSepLocal, H *lib.Graph, balsepOrig lib.Edges, sepSub *lib.SepSub) lib.Edges {
	balsep := balsepOrig

	// log.Printf("\n\nCurrent SubGraph: %v\n", H)
	// log.Printf("Current Special Edges: %v\n\n", Sp)
	if sepSub == nil {
		balsep = lib.CutEdges(balsep, H.Vertices())
		sepSub = lib.GetSepSub(g.Graph.Edges, balsep, g.K)
	}
	nextBalsepFound := false
	pred := lib.BalancedCheck{}
	sets := lib.NewDisjointSet()

	for !nextBalsepFound {
		if sepSub.HasNext() {
			balsep = sepSub.GetCurrent()
			// log.Printf("Testing SSSep: %v of %v , Special Edges %v \n", Graph{Edges: balsep},
			//        Graph{Edges: balsepOrig}, Sp)
			if pred.Check(H, &balsep, g.BalFactor, sets) {
				nextBalsepFound = true
			}
		} else {
			return lib.NewEdges([]lib.Edge{})
		}
	}
	// log.Println("Sub Sep chosen: ", balsep)
	return balsep
}

// findDecomp decomposes H. The result has no meaning if stop is set before it returns.
func (b BalSepLocal) findDecomp(H lib.Graph, stop *stopSignal) lib.Decomp {
	// log.Printf("\n\nCurrent SubGraph: %v\n", H)

	//stop if there are at most two special edges left
	if H.Len() <= 2 {
		return baseCaseSmart(b.Graph, H)
	}

	//Early termination
	if H.Edges.Len() <= b.K && len(H.Special) == 1 {
		return earlyTermination(H)
	}
	var balsep lib.Edges

	edges := lib.CutEdges(b.Graph.Edges, append(H.Vertices()))
	generators := lib.SplitCombin(edges.Len(), b.K, runtime.GOMAXPROCS(-1), true)
	parallelSearch := b.Generator.GetSearch(&H, &edges, b.BalFactor, generators)
	useStopSignal(parallelSearch, stop)
	pred := lib.BalancedCheck{}
	sets := lib.NewDisjointSet()
	parallelSearch.FindNext(pred) // initial Search

	var cache map[uint32]struct{}
	cache = make(map[uint32]struct{})

	for ; !parallelSearch.SearchEnded(); parallelSearch.FindNext(pred) {

		balsep = lib.GetSubset(edges, parallelSearch.GetResult())

		var sepSub *lib.SepSub
		// balsepOrig := balsep
		// log.Printf("Balanced Sep chosen: %v for H %v \n", balsep, H)

		exhaustedSubedges := false

	INNER:
		for !exhaustedSubedges {
			comps, _, _ := H.GetComponents(balsep, sets)

			// log.Printf("Comps of Sep: %v for H %v \n", comps, H)

			SepSpecial := lib.NewEdges(balsep.Slice())

			subtrees, ok := decomposeAll(comps, stop, func(comp lib.Graph, stop *stopSignal) lib.Decomp {
				comp.Special = append(comp.Special, SepSpecial)
				return b.findDecomp(comp, stop)
			})
			if !ok {
				if stop.isSet() {
					return lib.Decomp{}
				}
				if sepSub == nil {
					sepSub = lib.GetSepSub(b.Graph.Edges, balsep, b.K)
				}
				nextBalsepFound := false
			thisLoop:
				for !nextBalsepFound {
					if stop.isSet() {
						return lib.Decomp{}
					}
					if sepSub.HasNext() {
						balsep = sepSub.GetCurrent()
						if len(balsep.Vertices()) == 0 {
							continue thisLoop
						}
						_, seen := cache[lib.IntHash(balsep.Vertices())]
						if seen { //skip since already seen
							continue thisLoop
						}
						if pred.Check(&H, &balsep, b.BalFactor, sets) {
							cache[lib.IntHash(balsep.Vertices())] = lib.Empty
							nextBalsepFound = true
						}
					} else {
						// log.Printf("No SubSep found for %v with Sp %v  \n", Graph{Edges: balsepOrig}, Sp)
						exhaustedSubedges = true
						continue INNER
					}
				}
				// log.Println("Sub Sep chosen: ", balsep, "Vertices: ", PrintVertices(balsep.Vertices()), " of ",
				// 	balsepOrig, " , ", Sp)
				continue INNER
			}

			return rerooting(H, balsep, subtrees)
		}
	}

	// log.Printf("REJECT: Couldn't find balsep for H %v SP %v\n", H, Sp)
	return lib.Decomp{} // empty Decomp signifying reject
}
