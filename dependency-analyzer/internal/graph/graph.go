package graph

import (
	"sort"
	"strings"

	"github.com/binaryguard/dependency-analyzer/internal/types"
)

type SymbolNode struct {
	Name         string
	Address      uint64
	Size         uint64
	Kind         types.SymbolKind
	Binding      types.SymbolBinding
	IsInline     bool
	IsDefined    bool
	SourceFile   *string
	LineNumber   *uint32
	InlineCount  int
	Callers      []*SymbolNode
	Callees      []*SymbolNode
	Library      *string
}

type DependencyGraph struct {
	Nodes map[string]*SymbolNode
	Edges map[string]map[string]struct{}
}

func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		Nodes: make(map[string]*SymbolNode),
		Edges: make(map[string]map[string]struct{}),
	}
}

func (g *DependencyGraph) AddSymbol(sym types.SymbolInfo) *SymbolNode {
	if node, exists := g.Nodes[sym.Name]; exists {
		return node
	}

	node := &SymbolNode{
		Name:       sym.Name,
		Address:    sym.Address,
		Size:       sym.Size,
		Kind:       sym.Kind,
		Binding:    sym.Binding,
		IsInline:   sym.IsInline,
		IsDefined:  sym.IsDefined,
		SourceFile: sym.SourceFile,
		LineNumber: sym.LineNumber,
		Callers:    make([]*SymbolNode, 0),
		Callees:    make([]*SymbolNode, 0),
	}
	g.Nodes[sym.Name] = node
	return node
}

func (g *DependencyGraph) AddEdge(caller, callee string) {
	callerNode, callerExists := g.Nodes[caller]
	calleeNode, calleeExists := g.Nodes[callee]

	if !callerExists || !calleeExists {
		return
	}

	key := caller + "->" + callee
	if _, exists := g.Edges[key]; !exists {
		if g.Edges[caller] == nil {
			g.Edges[caller] = make(map[string]struct{})
		}
		g.Edges[caller][callee] = struct{}{}
		callerNode.Callees = append(callerNode.Callees, calleeNode)
		calleeNode.Callers = append(calleeNode.Callers, callerNode)
	}
}

func (g *DependencyGraph) GetNode(name string) (*SymbolNode, bool) {
	node, exists := g.Nodes[name]
	return node, exists
}

func (g *DependencyGraph) Functions() []*SymbolNode {
	funcs := make([]*SymbolNode, 0, len(g.Nodes))
	for _, node := range g.Nodes {
		if node.Kind == types.SymbolKindFunction {
			funcs = append(funcs, node)
		}
	}
	sort.Slice(funcs, func(i, j int) bool {
		return funcs[i].Size > funcs[j].Size
	})
	return funs
}

func (g *DependencyGraph) UndefinedSymbols() []*SymbolNode {
	undefined := make([]*SymbolNode, 0)
	for _, node := range g.Nodes {
		if !node.IsDefined {
			undefined = append(undefined, node)
		}
	}
	return undefined
}

func (n *SymbolNode) CallDepth() int {
	visited := make(map[string]bool)
	return n.maxDepth(visited)
}

func (n *SymbolNode) maxDepth(visited map[string]bool) int {
	if visited[n.Name] {
		return 0
	}
	visited[n.Name] = true
	defer delete(visited, n.Name)

	if len(n.Callees) == 0 {
		return 1
	}
	max := 0
	for _, callee := range n.Callees {
		d := callee.maxDepth(visited)
		if d > max {
			max = d
		}
	}
	return max + 1
}

func (n *SymbolNode) TransitiveCallees() []*SymbolNode {
	visited := make(map[string]bool)
	result := make([]*SymbolNode, 0)
	n.collectCallees(visited, &result)
	return result
}

func (n *SymbolNode) collectCallees(visited map[string]bool, result *[]*SymbolNode) {
	if visited[n.Name] {
		return
	}
	visited[n.Name] = true
	for _, callee := range n.Callees {
		if !visited[callee.Name] {
			*result = append(*result, callee)
			callee.collectCallees(visited, result)
		}
	}
}

func (g *DependencyGraph) DetectNamespaceConflicts() map[string][]*SymbolNode {
	conflicts := make(map[string][]*SymbolNode)
	nameMap := make(map[string][]*SymbolNode)

	for _, node := range g.Nodes {
		if node.Binding == types.SymbolBindingGlobal || node.Binding == types.SymbolBindingWeak {
			baseName := node.Name
			if idx := strings.LastIndex(node.Name, "::"); idx != -1 {
				baseName = node.Name[idx+2:]
			}
			nameMap[baseName] = append(nameMap[baseName], node)
		}
	}

	for name, nodes := range nameMap {
		if len(nodes) > 1 {
			libs := make(map[string]bool)
			for _, node := range nodes {
				if node.Library != nil {
					libs[*node.Library] = true
				}
			}
			if len(libs) > 1 {
				conflicts[name] = nodes
			}
		}
	}

	return conflicts
}
