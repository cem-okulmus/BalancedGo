package lib

// hash.go implements hashes for basic types (used for hash table implementations)

// mix maps an integer to a pseudorandom one. This is the finaliser of the splitmix64 generator.
func mix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// hashInts hashes a slice of integers. As a sum it doesn't depend on their order, and unlike with XOR, equal
// integers don't cancel each other out.
func hashInts(vertices []int) uint64 {
	output := mix(uint64(len(vertices)))
	for _, v := range vertices {
		output += mix(uint64(v))
	}
	return output
}

// IntHash computes a hash for slices of integers
func IntHash(vertices []int) uint32 {
	return uint32(hashInts(vertices))
}

// Hash computes a (non-cryptographic) hash. This hash is the same for all permutations of this edge
func (e Edge) Hash() uint64 {
	return hashInts(e.Vertices)
}

// Hash computes a (non-cryptographic) hash. This hash is the same for all permutations of edges
func (e *Edges) Hash() uint64 {
	if e.hash != nil {
		return *e.hash
	}

	e.hashMux.Lock() // ensure that hash is computed only on one goroutine at a time
	if e.hash == nil {
		output := mix(uint64(len(e.slice)))
		for i := range e.slice {
			output += mix(e.slice[i].Hash())
		}
		e.hash = &output
	}
	e.hashMux.Unlock()

	return *e.hash
}

// Hash computes a (non-cryptographic) hash. This hash is the same for all permutations of edges
func (g *Graph) Hash() uint64 {
	output := g.Edges.Hash() // start with hash on Edges itself

	for i := range g.Special {
		output += mix(^g.Special[i].Hash()) // inverted to differ from normal edges
	}

	return output
}
