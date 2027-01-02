package algorithms

// parallel.go is used to decompose the components of a separator in parallel

import (
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/cem-okulmus/BalancedGo/v2/lib"
)

// A stopSignal tells a computation that its result isn't needed anymore. It also counts as set if the one it was created
// from is set. A nil pointer is a signal that is never set.
type stopSignal struct {
	parent *stopSignal
	set    atomic.Bool
}

func (s *stopSignal) isSet() bool {
	for ; s != nil; s = s.parent {
		if s.set.Load() {
			return true
		}
	}
	return false
}

// useStopSignal makes a search end early once stop is set, if this type of search supports it
func useStopSignal(search lib.Search, stop *stopSignal) {
	if s, ok := search.(lib.StoppableSearch); ok && stop != nil {
		s.SetStop(stop.isSet)
	}
}

// decomposeAll runs decompose for each component in its own goroutine, and returns the results in the same order. If one
// of them is rejected, the others are told to stop, and false is returned. In any case, all goroutines have ended by then.
func decomposeAll(comps []lib.Graph, stop *stopSignal,
	decompose func(comp lib.Graph, stop *stopSignal) lib.Decomp) ([]lib.Decomp, bool) {
	rejected := &stopSignal{parent: stop}
	output := make([]lib.Decomp, len(comps))

	var wg sync.WaitGroup
	wg.Add(len(comps))
	for i := range comps {
		go func(i int) {
			defer wg.Done()
			output[i] = decompose(comps[i], rejected)
			if reflect.DeepEqual(output[i], lib.Decomp{}) {
				rejected.set.Store(true)
			}
		}(i)
	}
	wg.Wait()

	return output, !rejected.isSet()
}
