package analyzer

import (
	"fmt"
	"sort"

	"github.com/binaryguard/dependency-analyzer/internal/graph"
	"github.com/binaryguard/dependency-analyzer/internal/types"
)

type InlineBloatIssue struct {
	FunctionName   string
	SourceFile     *string
	OriginalSize   uint64
	InlineCount    int
	TotalSize      uint64
	BloatRatio     float64
	Callers        []string
}

type NamespaceConflict struct {
	SymbolName   string
	Conflicts    []ConflictEntry
}

type ConflictEntry struct {
	Library  string
	Symbol   string
	Address  uint64
	Binding  types.SymbolBinding
}

type OptimizationPriority string

const (
	PriorityHigh   OptimizationPriority = "HIGH"
	PriorityMedium OptimizationPriority = "MEDIUM"
	PriorityLow    OptimizationPriority = "LOW"
)

type DeadCodeItem struct {
	SymbolName string
	Size       uint64
	Reason     string
	Address    uint64
	IsFunction bool
}

type InlineBloatCandidate struct {
	FunctionName   string
	OriginalSize   uint64
	InlineCount    int
	TotalSize      uint64
	Savings        uint64
	Callers        []string
}

type StripPrediction struct {
	OriginalTotalSize    uint64
	EstimatedStrippedSize uint64
	EstimatedSavings     uint64
	SavingsPercentage    float64
	DeadCodeItems        []DeadCodeItem
	InlineBloatCandidates []InlineBloatCandidate
	OptimizationSummary  map[OptimizationPriority]OptimizationCategory
}

type OptimizationCategory struct {
	Count      int
	TotalSize  uint64
	Items      []DeadCodeItem
}

type AnalysisResult struct {
	TotalFunctions     int
	TotalSize          uint64
	InlineBloatIssues  []InlineBloatIssue
	NamespaceConflicts []NamespaceConflict
	UndefinedSymbols   []string
	CallDepthHistogram map[int]int
	StripPrediction    *StripPrediction
}

type Analyzer struct {
	graph *graph.DependencyGraph
}

func NewAnalyzer(g *graph.DependencyGraph) *Analyzer {
	return &Analyzer{graph: g}
}

func (a *Analyzer) Analyze() *AnalysisResult {
	result := &AnalysisResult{
		CallDepthHistogram: make(map[int]int),
	}

	funcs := a.graph.Functions()
	result.TotalFunctions = len(funcs)

	for _, fn := range funcs {
		result.TotalSize += fn.Size
		depth := fn.CallDepth()
		result.CallDepthHistogram[depth]++
	}

	result.InlineBloatIssues = a.detectInlineBloat()
	result.NamespaceConflicts = a.detectNamespaceConflicts()
	result.UndefinedSymbols = a.findUndefinedSymbols()

	return result
}

func (a *Analyzer) detectInlineBloat() []InlineBloatIssue {
	var issues []InlineBloatIssue
	thresholdRatio := 2.0

	for _, fn := range a.graph.Functions() {
		if fn.IsInline && len(fn.Callers) > 1 {
			totalSize := fn.Size * uint64(len(fn.Callers))
			ratio := float64(totalSize) / float64(fn.Size)

			if ratio >= thresholdRatio && fn.Size > 64 {
				callers := make([]string, 0, len(fn.Callers))
				for _, caller := range fn.Callers {
					callers = append(callers, caller.Name)
				}

				issues = append(issues, InlineBloatIssue{
					FunctionName: fn.Name,
					SourceFile:   fn.SourceFile,
					OriginalSize: fn.Size,
					InlineCount:  len(fn.Callers),
					TotalSize:    totalSize,
					BloatRatio:   ratio,
					Callers:      callers,
				})
			}
		}
	}

	sort.Slice(issues, func(i, j int) bool {
		return issues[i].TotalSize > issues[j].TotalSize
	})

	return issues
}

func (a *Analyzer) detectNamespaceConflicts() []NamespaceConflict {
	var conflicts []NamespaceConflict

	rawConflicts := a.graph.DetectNamespaceConflicts()
	for name, nodes := range rawConflicts {
		entries := make([]ConflictEntry, 0, len(nodes))
		for _, node := range nodes {
			lib := "binary"
			if node.Library != nil {
				lib = *node.Library
			}
			entries = append(entries, ConflictEntry{
				Library:  lib,
				Symbol:   node.Name,
				Address:  node.Address,
				Binding:  node.Binding,
			})
		}

		conflicts = append(conflicts, NamespaceConflict{
			SymbolName: name,
			Conflicts:  entries,
		})
	}

	sort.Slice(conflicts, func(i, j int) bool {
		return len(conflicts[i].Conflicts) > len(conflicts[j].Conflicts)
	})

	return conflicts
}

func (a *Analyzer) findUndefinedSymbols() []string {
	undefined := make([]string, 0)
	for _, node := range a.graph.UndefinedSymbols() {
		if node.Kind == types.SymbolKindFunction {
			undefined = append(undefined, node.Name)
		}
	}
	sort.Strings(undefined)
	return undefined
}

func (a *Analyzer) GetLargestFunctions(limit int) []*graph.SymbolNode {
	funcs := a.graph.Functions()
	if limit > 0 && limit < len(funcs) {
		return funcs[:limit]
	}
	return funcs
}

func (a *Analyzer) GetCallGraph(root string, maxDepth int) *graph.SymbolNode {
	node, exists := a.graph.GetNode(root)
	if !exists {
		return nil
	}
	return node
}

func (a *Analyzer) PredictStrip() *StripPrediction {
	allFuncs := a.graph.Functions()
	originalSize := uint64(0)
	for _, fn := range allFuncs {
		originalSize += fn.Size
	}

	reachable := a.findReachableFunctions()
	deadCode := a.findDeadCode(reachable)
	inlineCandidates := a.findInlineBloatCandidates()

	deadCodeSavings := uint64(0)
	for _, item := range deadCode {
		deadCodeSavings += item.Size
	}

	inlineSavings := uint64(0)
	for _, candidate := range inlineCandidates {
		inlineSavings += candidate.Savings
	}

	totalSavings := deadCodeSavings + inlineSavings
	strippedSize := originalSize - totalSavings
	if strippedSize > originalSize {
		strippedSize = originalSize
		totalSavings = 0
	}

	savingsPercentage := 0.0
	if originalSize > 0 {
		savingsPercentage = float64(totalSavings) / float64(originalSize) * 100
	}

	return &StripPrediction{
		OriginalTotalSize:     originalSize,
		EstimatedStrippedSize: strippedSize,
		EstimatedSavings:      totalSavings,
		SavingsPercentage:     savingsPercentage,
		DeadCodeItems:         deadCode,
		InlineBloatCandidates: inlineCandidates,
		OptimizationSummary:   a.categorizeOptimizations(deadCode, inlineCandidates),
	}
}

func (a *Analyzer) findReachableFunctions() map[string]bool {
	reachable := make(map[string]bool)
	entryPoints := a.findEntryPoints()

	for _, entry := range entryPoints {
		if node, exists := a.graph.GetNode(entry); exists {
			a.markReachable(node, reachable)
		}
	}

	exportedFuncs := a.findExportedFunctions()
	for _, name := range exportedFuncs {
		if !reachable[name] {
			if node, exists := a.graph.GetNode(name); exists {
				a.markReachable(node, reachable)
			}
		}
	}

	return reachable
}

func (a *Analyzer) findEntryPoints() []string {
	entries := []string{"main", "_main", "_start", "__libc_start_main"}
	var result []string
	for _, name := range entries {
		if _, exists := a.graph.GetNode(name); exists {
			result = append(result, name)
		}
	}
	return result
}

func (a *Analyzer) findExportedFunctions() []string {
	var exported []string
	for name, node := range a.graph.Nodes {
		if node.Kind == types.SymbolKindFunction &&
			node.Binding == types.SymbolBindingGlobal &&
			node.IsDefined {
			exported = append(exported, name)
		}
	}
	return exported
}

func (a *Analyzer) markReachable(node *graph.SymbolNode, reachable map[string]bool) {
	if node == nil || reachable[node.Name] {
		return
	}
	reachable[node.Name] = true

	for _, callee := range node.Callees {
		a.markReachable(callee, reachable)
	}
}

func (a *Analyzer) findDeadCode(reachable map[string]bool) []DeadCodeItem {
	var deadCode []DeadCodeItem

	for name, node := range a.graph.Nodes {
		if node.Kind == types.SymbolKindFunction && node.IsDefined && !reachable[name] {
			reason := a.classifyDeadCodeReason(node)
			deadCode = append(deadCode, DeadCodeItem{
				SymbolName: name,
				Size:       node.Size,
				Reason:     reason,
				Address:    node.Address,
				IsFunction: true,
			})
		}
	}

	sort.Slice(deadCode, func(i, j int) bool {
		return deadCode[i].Size > deadCode[j].Size
	})

	return deadCode
}

func (a *Analyzer) classifyDeadCodeReason(node *graph.SymbolNode) string {
	if len(node.Callees) == 0 && len(node.Callers) == 0 {
		return "孤立函数 - 无调用者也无被调用者"
	}
	if len(node.Callers) == 0 {
		return "未被引用 - 没有任何调用者"
	}
	if node.Binding == types.SymbolBindingLocal {
		return "静态函数 - 可能仅用于调试"
	}
	return "不可达代码 - 从入口点无法访问"
}

func (a *Analyzer) findInlineBloatCandidates() []InlineBloatCandidate {
	var candidates []InlineBloatCandidate

	for _, fn := range a.graph.Functions() {
		if fn.IsInline && len(fn.Callers) >= 2 && fn.Size > 128 {
			totalSize := fn.Size * uint64(len(fn.Callers))
			savings := totalSize - fn.Size

			callers := make([]string, 0, len(fn.Callers))
			for _, caller := range fn.Callers {
				callers = append(callers, caller.Name)
			}

			candidates = append(candidates, InlineBloatCandidate{
				FunctionName: fn.Name,
				OriginalSize: fn.Size,
				InlineCount:  len(fn.Callers),
				TotalSize:    totalSize,
				Savings:      savings,
				Callers:      callers,
			})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Savings > candidates[j].Savings
	})

	return candidates
}

func (a *Analyzer) categorizeOptimizations(
	deadCode []DeadCodeItem,
	inlineCandidates []InlineBloatCandidate,
) map[OptimizationPriority]OptimizationCategory {
	summary := make(map[OptimizationPriority]OptimizationCategory)
	summary[PriorityHigh] = OptimizationCategory{Items: make([]DeadCodeItem, 0)}
	summary[PriorityMedium] = OptimizationCategory{Items: make([]DeadCodeItem, 0)}
	summary[PriorityLow] = OptimizationCategory{Items: make([]DeadCodeItem, 0)}

	for _, item := range deadCode {
		var priority OptimizationPriority
		switch {
		case item.Size >= 64*1024:
			priority = PriorityHigh
		case item.Size >= 8*1024:
			priority = PriorityMedium
		default:
			priority = PriorityLow
		}

		cat := summary[priority]
		cat.Count++
		cat.TotalSize += item.Size
		cat.Items = append(cat.Items, item)
		summary[priority] = cat
	}

	for _, candidate := range inlineCandidates {
		if candidate.Savings < 1024 {
			continue
		}
		var priority OptimizationPriority
		switch {
		case candidate.Savings >= 64*1024:
			priority = PriorityHigh
		case candidate.Savings >= 8*1024:
			priority = PriorityMedium
		default:
			priority = PriorityLow
		}

		item := DeadCodeItem{
			SymbolName: candidate.FunctionName + " (inline)",
			Size:       candidate.Savings,
			Reason:     "内联膨胀 - 建议改为非内联函数",
			Address:    0,
			IsFunction: true,
		}

		cat := summary[priority]
		cat.Count++
		cat.TotalSize += candidate.Savings
		cat.Items = append(cat.Items, item)
		summary[priority] = cat
	}

	return summary
}

func FormatSize(size uint64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024.0)
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1024.0*1024.0))
}
