package algorithms

// Combination of BalSep and DetKDecomp, executing Balsep first (for constant number of rounds) then switching to
// DetKDecomp

import (
	"reflect"
	"runtime"
	"strconv"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// BalSepHybrid implements a hybridised algorithm, using BalSep Local and DetKDecomp in tandem
type BalSepHybrid struct {
	K         int
	Graph     lib.Graph
	BalFactor int
	Depth     int // how many rounds of balSep are used
	Generator lib.SearchGenerator
}

// SetGenerator defines the type of Search to use
func (b *BalSepHybrid) SetGenerator(Gen lib.SearchGenerator) {
	b.Generator = Gen
}

// SetWidth sets the current width parameter of the algorithm
func (b *BalSepHybrid) SetWidth(K int) {
	b.K = K
}

func (b BalSepHybrid) findGHD(currentGraph lib.Graph) lib.Decomp {
	return b.findDecomp(b.Depth, currentGraph, nil)
}

// FindDecomp finds a decomp
func (b BalSepHybrid) FindDecomp() lib.Decomp {
	return b.findGHD(b.Graph)
}

// FindDecompGraph finds a decomp, for an explicit graph
func (b BalSepHybrid) FindDecompGraph(G lib.Graph) lib.Decomp {
	return b.findGHD(G)
}

// Name returns the name of the algorithm
func (b BalSepHybrid) Name() string {
	return "BalSep / DetK - Hybrid with Depth " + strconv.Itoa(b.Depth+1)
}

func decrease(count int) int {
	output := count - 1
	if output < 1 {
		return 0
	}
	return output
}

// findDecomp decomposes H. The result has no meaning if stop is set before it returns.
func (b BalSepHybrid) findDecomp(currentDepth int, H lib.Graph, stop *stopSignal) lib.Decomp {
	// log.Println("Current Depth: ", (b.Depth - currentDepth))
	// log.Printf("Current SubGraph: %+v\n", H)
	// log.Printf("Current Special Edges: %+v\n\n", Sp)

	//stop if there are at most two special edges left
	if H.Len() <= 2 {
		return baseCaseSmart(b.Graph, H)
	}

	//Early termination
	if H.Edges.Len() <= b.K && len(H.Special) == 1 {
		return earlyTermination(H)
	}

	var balsep lib.Edges

	//find a balanced separator
	edges := lib.CutEdges(b.Graph.Edges, append(H.Vertices()))
	generators := lib.SplitCombin(edges.Len(), b.K, runtime.GOMAXPROCS(-1), true)
	parallelSearch := b.Generator.GetSearch(&H, &edges, b.BalFactor, generators)
	useStopSignal(parallelSearch, stop)
	pred := lib.BalancedCheck{}
	sets := lib.NewDisjointSet()
	parallelSearch.FindNext(pred) // initial Search

	var cache map[uint32]struct{}
	cache = make(map[uint32]struct{})

	// OUTER:
	for ; !parallelSearch.SearchEnded(); parallelSearch.FindNext(pred) {
		balsep = lib.GetSubset(edges, parallelSearch.GetResult())

		//  balsepOrig := balsep
		var sepSub *lib.SepSub

		// log.Printf("Balanced Sep chosen: %+v\n", Graph{Edges: balsep})
		exhaustedSubedges := false

	INNER:
		for !exhaustedSubedges {
			comps, _, _ := H.GetComponents(balsep, sets)

			// log.Printf("Comps of Sep: %+v\n", comps)

			SepSpecial := lib.NewEdges(balsep.Slice())
			sepVertices := balsep.Vertices()

			subtrees, ok := decomposeAll(comps, stop, func(comp lib.Graph, stop *stopSignal) lib.Decomp {
				if currentDepth > 0 {
					comp.Special = append(comp.Special, SepSpecial)
					return b.findDecomp(decrease(currentDepth), comp, stop)
				}

				// Base case handling
				//stop if there are at most two special edges left
				if comp.Len() <= 1 {
					comp.Special = append(comp.Special, SepSpecial)
					return baseCaseSmart(b.Graph, comp)
				}

				//Early termination
				if comp.Edges.Len() <= b.K && len(comp.Special) == 0 {
					comp.Special = append(comp.Special, SepSpecial)
					return earlyTermination(comp)
				}

				det := DetKDecomp{K: b.K, Graph: b.Graph, BalFactor: b.BalFactor, SubEdge: true, stop: stop}
				det.cache.Init()

				result := det.findDecomp(lib.NewWorkspace(b.Graph.Edges), comp, sepVertices, 0)
				if !reflect.DeepEqual(result, lib.Decomp{}) {
					result.SkipRerooting = true
				}
				return result
			})
			if !ok {
				// log.Printf("balDet REJECTING %v: couldn't decompose a component of H %v \n",
				//        Graph{Edges: balsep}, H)
				// log.Println("\n\nCurrent Depth: ", (b.Depth - currentDepth))
				// log.Printf("Current SubGraph: %+v\n", H)
				// log.Printf("Current Special Edges: %+v\n\n", Sp)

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
						_, seen := cache[lib.IntHash(balsep.Vertices())]
						if seen { //skip since already seen
							continue thisLoop
						}

						if pred.Check(&H, &balsep, b.BalFactor, sets) {
							cache[lib.IntHash(balsep.Vertices())] = lib.Empty
							nextBalsepFound = true
						}
					} else {
						exhaustedSubedges = true
						continue INNER
					}
				}
				continue INNER
			}

			output := lib.Node{Bag: balsep.Vertices(), Cover: balsep}

			for _, s := range subtrees {
				if currentDepth == 0 && s.SkipRerooting {
					// log.Println("\nFrom detK on", decomp.Graph, ":\n", decomp)
					// local := BalSepGlobal{Graph: b.Graph, BalFactor: b.BalFactor}
					// decomp_deux := local.findDecomp(K, comps[i], append(compsSp[i], SepSpecial))
					// fmt.Println("Output from Balsep: ", decomp_deux)
				} else {
					s.Root = s.Root.Reroot(lib.Node{Bag: balsep.Vertices(), Cover: balsep})
					s.Root = s.Root.Children[0]
					// log.Printf("Produced Decomp (with balsep %v): %+v\n", balsep, decomp)
				}

				output.Children = append(output.Children, s.Root)
			}

			return lib.Decomp{Graph: H, Root: output}
		}
	}

	// log.Printf("REJECT: Couldn't find balsep for H %v SP %v\n", H, Sp)
	return lib.Decomp{} // empty Decomp signifying reject
}
