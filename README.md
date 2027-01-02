# BalancedGo
[![Actions Status](https://github.com/cem-okulmus/BalancedGo/workflows/Go/badge.svg)](https://github.com/cem-okulmus/BalancedGo/actions)
[![](https://img.shields.io/github/v/tag/cem-okulmus/BalancedGo?sort=semver)](https://github.com/cem-okulmus/BalancedGo/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/cem-okulmus/BalancedGo.svg)](https://pkg.go.dev/github.com/cem-okulmus/BalancedGo)
[![Go Report Card](https://goreportcard.com/badge/github.com/cem-okulmus/BalancedGo)](https://goreportcard.com/report/github.com/cem-okulmus/BalancedGo)

Compute Generalized Hypertree Decompositions via the use of balanced separators, in Go with a focus on parallelism. 

Takes as input a hypergraph in [HyperBench format](http://hyperbench.dbai.tuwien.ac.at/downloads/manual.pdf) or [PACE Challenge 2019 format](https://pacechallenge.org/2019/htd/htd_format/), and a width parameter (positive non-zero integer). 
[HyperBench](http://hyperbench.dbai.tuwien.ac.at/) is a benchmark library, containing over 3000 hypergraphs from CQ and CSP instances, from industry and research. 

## Installation
Needs Go >= 1.20, look [here](https://golang.org/dl/) for Linux, MacOS or Windows versions.   
Simply run `make`, alternatively on platforms without the make tool, run `go build`
  


## Usage 
No fixed command-line interface. Use "BalancedGo -h" to see the currently supported commands. 
Generally, any run will require 1) a valid hypergraph, according to the formats specified above, 2) a specified width (unless the "exact" or "approx" flags are used) and 3) an algorithm to actually compute an HD or GHD (depending on the type of algorithm). 

## Use of generative AI
Parts of this project were developed with the assistance of generative AI, namely [Claude Code](https://claude.com/claude-code) by Anthropic. This concerns the following changes, including their tests:
- the performance improvements to det-k-decomp: computing components, covers and hashes with fewer allocations (`lib/workspace.go`, `lib/cover.go`, `lib/hash.go`, `algorithms/detKDecomp.go`)
- the faster computation of the maximum cardinality search ordering (`lib/heuristics.go`), and its use by default for `-det`
- the fix for `-seqBalDet` rejecting graphs that have a decomposition (`algorithms/balsepHybridSeq.go`)
- the fixes for rare crashes of the hybrid algorithms (`algorithms/balsepHybrid.go`, `lib/node.go`)
- the replacement of the `disjoint` package by a faster computation of connected components (`lib/disjoint.go`)
- stopping goroutines whose result is not needed anymore (`algorithms/parallel.go`, `lib/search.go`)

Commits and co-authorship are attributed only to people, who are responsible for the code. The use of AI is documented here instead.
