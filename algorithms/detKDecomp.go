package algorithms

import (
	"log"
	"reflect"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// DetKDecomp computes for a graph and some width K a HD of width K if it exists
type DetKDecomp struct {
	K         int
	Graph     lib.Graph
	BalFactor int
	SubEdge   bool
	cache     lib.Cache
	counters  *Counters
	stop      *stopSignal // used to end a search early, nil if not needed
}

// SetGenerator defines the type of Search to use
func (d *DetKDecomp) SetGenerator(Gen lib.SearchGenerator) {
	// detkdecomp doesn't use parallel search, this stub is needed to fit the general interface
}

// SetWidth sets the current width parameter of the algorithm
func (d *DetKDecomp) SetWidth(K int) {
	d.cache.Reset() // reset the cache as the new width might invalidate any old results

	d.K = K
}

func (d *DetKDecomp) findHD(currentGraph lib.Graph) lib.Decomp {
	d.cache.Init()
	return d.findDecomp(lib.NewWorkspace(d.Graph.Edges), currentGraph, []int{}, 0)
}

// FindDecomp finds a decomp
func (d *DetKDecomp) FindDecomp() lib.Decomp {
	return d.findHD(d.Graph)
}

// Name returns the name of the algorithm
func (d *DetKDecomp) Name() string {
	if d.SubEdge {
		return "DetK with local BIP"
	}
	return "DetK"
}

// FindDecompGraph finds a decomp, for an explicit graph
func (d *DetKDecomp) FindDecompGraph(G lib.Graph) lib.Decomp {
	return d.findHD(G)
}

func connectingSep(sep []int, conn []int, comp []int) bool {
	if !lib.Subset(conn, sep) {
		return false
	}

	if len(lib.Inter(sep, comp)) == 0 {
		return false
	}

	return true
}

//Note: as implemented this breaks Special Condition (bag must be limited by oldSep)
func baseCaseDetK(H lib.Graph) lib.Decomp {
	// log.Printf("Base case reached. Number of Special Edges %d\n", len(Sp))
	var children lib.Node

	switch len(H.Special) {
	case 0:
		return lib.Decomp{Graph: H, Root: lib.Node{Bag: H.Vertices(), Cover: H.Edges}}

	case 1:
		sp1 := H.Special[0]
		children = lib.Node{Bag: sp1.Vertices(), Cover: sp1}
	}

	if H.Edges.Len() == 0 {
		return lib.Decomp{Graph: H, Root: children}
	}
	return lib.Decomp{Graph: H, Root: lib.Node{Bag: H.Vertices(), Cover: H.Edges, Children: []lib.Node{children}}}
}

// findDecomp decomposes H below a node with bag oldSep. The workspace has to be created from the edges of d.Graph, and
// must not be shared with any search running at the same time.
func (d *DetKDecomp) findDecomp(workspace *lib.Workspace, H lib.Graph, oldSep []int, recDepth int) lib.Decomp {
	recDepth = recDepth + 1 // increase the recursive depth

	conn, compVertices, bound := workspace.Split(&H, oldSep)

	// log.Printf("\n\nD Current oldSep: %v, Conn: %v\n", lib.PrintVertices(oldSep), lib.PrintVertices(conn))
	// log.Printf("D Current SubGraph: %v ( %v hash) \n", H, H.Edges.Hash())
	// log.Printf("D Current SubGraph: %v ( %v edges) (hash: %v )\n", H, H.Edges.Len(), H.Edges.Hash())
	// log.Println("D Hedges ", H)
	// log.Println("D Comp Vertices: ", lib.PrintVertices(compVertices))

	// Base case if H <= K
	if H.Edges.Len() == 0 && len(H.Special) <= 1 {
		return baseCaseDetK(H)
	}

	gen := lib.NewCover(d.K, conn, bound, H.Edges.Vertices())

OUTER:
	for gen.HasNext {
		if d.stop.isSet() {
			return lib.Decomp{}
		}
		out := gen.NextSubset()

		if out == -1 {
			if gen.HasNext {
				log.Panicln(" -1 but hasNext not false!")
			}
			continue
		}

		var sep lib.Edges
		sep = lib.GetSubset(bound, gen.Subset)

		// if !Subset(conn, sep.Vertices()) {
		//  log.Panicln("Cover messed up! 137")
		// }
		// log.Println("Next Cover ", sep)

		//check if sep "makes some progress" into separating H
		addEdges := true
		for _, i := range gen.Subset {
			if gen.InComp[i] {
				addEdges = false
				break
			}
		}
		// InComp doesn't consider vertices that only occur in special edges
		if addEdges && len(H.Special) > 0 && len(lib.Inter(sep.Vertices(), compVertices)) > 0 {
			addEdges = false
		}

		if !addEdges || d.K-sep.Len() > 0 {
			iAdd := 0

		addingEdges:
			for !addEdges || iAdd < H.Edges.Len() {
				var sepActual lib.Edges

				if addEdges {
					sepActual = lib.NewEdges(append(sep.Slice(), H.Edges.Slice()[iAdd]))
				} else {
					sepActual = sep
				}

				// sepActualOrigin := sepActual
				var sepSub *lib.SepSub
				var sepConst []lib.Edge
				var sepChanging []lib.Edge
				if d.SubEdge {
					for i, v := range gen.Subset {
						if gen.InComp[v] {
							sepChanging = append(sepChanging, sep.Slice()[i])
						} else {
							sepConst = append(sepConst, sep.Slice()[i])
						}
					}
					if addEdges {
						sepChanging = append(sepChanging, H.Edges.Slice()[iAdd])
					}
				}

			subEdges:
				for true {
					if d.stop.isSet() { // the result and the cache are not used in this case
						return lib.Decomp{}
					}

					// log.Println("Sep chosen ", sepActual, " out ", out)
					comps := workspace.Components(&H, sepActual)

					//check cache for previous encounters
					if d.cache.CheckNegative(sepActual, comps) {
						// log.Println("Skipping sep", sepActual, "due to cache.")
						if addEdges {
							iAdd++
							continue addingEdges
						} else {
							continue OUTER
						}
					}

					// log.Printf("Comps of Sep: %v, len: %v\n", comps, len(comps))

					var subtrees []lib.Node
					bag := workspace.Bag(&H, oldSep, sepActual)

					for i := range comps {
						decomp := d.findDecomp(workspace, comps[i], bag, recDepth)
						if reflect.DeepEqual(decomp, lib.Decomp{}) {
							if d.counters != nil {
								d.counters.AddBacktrack(recDepth)
							}

							d.cache.AddNegative(sepActual, comps[i])
							// log.Printf("detK REJECTING %v: couldn't decompose %v  \n",
							// 	lib.Graph{Edges: sepActual}, comps[i])
							// log.Printf("\n\nCurrent oldSep: %v\n", lib.PrintVertices(oldSep))
							// log.Printf("Current SubGraph: %v ( %v edges) %v\n", H, H.Edges.Len(), H.Edges.Hash())

							if d.SubEdge {
								if sepSub == nil {
									sepSub = lib.GetSepSub(d.Graph.Edges, lib.NewEdges(sepChanging), d.K)
								}

								nextBalsepFound := false

								for !nextBalsepFound {
									if sepSub.HasNext() {
										sepActual = sepSub.GetCurrent()
										sepActual = lib.NewEdges(append(sepActual.Slice(), sepConst...))
										if connectingSep(sepActual.Vertices(), conn, compVertices) {
											nextBalsepFound = true
										}
									} else {
										// log.Printf("No SubSep found for %v  \n", Graph{Edges: sepActualOrigin})
										if addEdges {
											iAdd++
											continue addingEdges
										} else {
											continue OUTER
										}
									}
								}
								// log.Printf("Sub Sep chosen: %vof %v \n", lib.Graph{Edges: sepActual},
								// 	lib.Graph{Edges: sepActualOrigin})
								continue subEdges
							}

							if addEdges {
								iAdd++
								continue addingEdges
							} else {
								continue OUTER
							}
						}
						//d.Cache.AddPositive(sepActual, comps[i])
						// log.Printf("Produced Decomp: %v\n", decomp)
						subtrees = append(subtrees, decomp.Root)
					}

					return lib.Decomp{Graph: H, Root: lib.Node{Bag: bag, Cover: sepActual, Children: subtrees}}
				}
			}
		}
	}

	return lib.Decomp{} // Reject if no separator could be found
}
