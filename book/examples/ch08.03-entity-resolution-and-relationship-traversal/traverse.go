package main

// Node is a graph node owned by one tenant.
type Node struct {
	ID     string
	Tenant string
}

// Edge is a typed, directed relationship with the source that asserted it.
type Edge struct {
	From, To, Type string
	Source         string // provenance: which system asserted this edge
}

// Graph is an in-memory adjacency list.
type Graph struct {
	Nodes map[string]Node
	Out   map[string][]Edge
}

// Plan scopes a traversal: who is asking, which relationships may be
// followed, and how much the walk may cost.
type Plan struct {
	Tenant   string          // authenticated scope
	Allowed  map[string]bool // relationship types the task may follow
	MaxDepth int             // hops from the start
	MaxNodes int             // total nodes the walk may visit
}

// Path is a sequence of edges from the start node.
type Path []Edge

// Exclusion records why the walk did not follow an edge, so a missing answer
// can be diagnosed later.
type Exclusion struct {
	Edge   Edge
	Reason string
}

// Traverse walks the graph breadth-first under the plan. Authorization is
// checked before a node is expanded, not after the subgraph is assembled.
func Traverse(g Graph, starts []string, p Plan) ([]Path, []Exclusion) {
	type item struct {
		id   string
		path Path
	}
	var (
		paths    []Path
		excluded []Exclusion
		queue    []item
		visited  = map[string]bool{}
	)
	for _, s := range starts {
		if g.Nodes[s].Tenant == p.Tenant && !visited[s] {
			visited[s] = true
			queue = append(queue, item{id: s})
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if len(cur.path) >= p.MaxDepth {
			continue
		}
		for _, e := range g.Out[cur.id] {
			// Decide before expanding; filtering the final subgraph is too late.
			switch {
			case !p.Allowed[e.Type]:
				excluded = append(excluded, Exclusion{e, "type not allowed"})
				continue
			case g.Nodes[e.To].Tenant != p.Tenant:
				excluded = append(excluded, Exclusion{e, "unauthorized node"})
				continue
			case visited[e.To]:
				continue // cycle or duplicate
			case len(visited) >= p.MaxNodes:
				excluded = append(excluded, Exclusion{e, "node budget"})
				continue
			}
			visited[e.To] = true
			next := append(append(Path{}, cur.path...), e)
			paths = append(paths, next)
			queue = append(queue, item{id: e.To, path: next})
		}
	}
	return paths, excluded
}
