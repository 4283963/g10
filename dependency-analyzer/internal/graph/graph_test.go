package graph

import (
	"testing"

	"github.com/binaryguard/dependency-analyzer/internal/types"
)

func TestNewDependencyGraph(t *testing.T) {
	g := NewDependencyGraph()
	if g == nil {
		t.Fatal("Expected non-nil graph")
	}
	if len(g.Nodes) != 0 {
		t.Errorf("Expected empty nodes map, got %d", len(g.Nodes))
	}
}

func TestAddSymbol(t *testing.T) {
	g := NewDependencyGraph()
	sym := types.SymbolInfo{
		Name:    "test_func",
		Address: 0x1000,
		Size:    100,
		Kind:    types.SymbolKindFunction,
		Binding: types.SymbolBindingGlobal,
	}

	node := g.AddSymbol(sym)
	if node == nil {
		t.Fatal("Expected non-nil node")
	}
	if node.Name != "test_func" {
		t.Errorf("Expected name 'test_func', got '%s'", node.Name)
	}
	if node.Address != 0x1000 {
		t.Errorf("Expected address 0x1000, got 0x%x", node.Address)
	}

	node2 := g.AddSymbol(sym)
	if node != node2 {
		t.Error("Expected same node for duplicate symbol")
	}
}

func TestAddEdge(t *testing.T) {
	g := NewDependencyGraph()
	g.AddSymbol(types.SymbolInfo{Name: "caller", Kind: types.SymbolKindFunction})
	g.AddSymbol(types.SymbolInfo{Name: "callee", Kind: types.SymbolKindFunction})

	g.AddEdge("caller", "callee")

	caller, _ := g.GetNode("caller")
	callee, _ := g.GetNode("callee")

	if len(caller.Callees) != 1 {
		t.Errorf("Expected 1 callee, got %d", len(caller.Callees))
	}
	if len(callee.Callers) != 1 {
		t.Errorf("Expected 1 caller, got %d", len(callee.Callers))
	}
}

func TestFunctions(t *testing.T) {
	g := NewDependencyGraph()
	g.AddSymbol(types.SymbolInfo{Name: "func1", Kind: types.SymbolKindFunction, Size: 200})
	g.AddSymbol(types.SymbolInfo{Name: "func2", Kind: types.SymbolKindFunction, Size: 100})
	g.AddSymbol(types.SymbolInfo{Name: "var1", Kind: types.SymbolKindVariable})

	funcs := g.Functions()
	if len(funcs) != 2 {
		t.Errorf("Expected 2 functions, got %d", len(funcs))
	}
	if funcs[0].Size != 200 {
		t.Errorf("Expected largest function first")
	}
}
