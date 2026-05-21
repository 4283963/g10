package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/binaryguard/dependency-analyzer/internal/analyzer"
	"github.com/binaryguard/dependency-analyzer/internal/extractor"
	"github.com/binaryguard/dependency-analyzer/internal/types"
)

var (
	logger        *zap.Logger
	format        string
	outputDir     string
	verbose       bool
	showVersion   bool
	predictStrip  bool
)

type AnalysisReport struct {
	BinaryPath   string                `json:"binary_path"`
	BinaryInfo   interface{}           `json:"binary_info"`
	Analysis     *analyzer.AnalysisResult `json:"analysis"`
	LargestFuncs interface{}           `json:"largest_functions"`
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "binaryguard",
		Short: "BinaryGuard - 二进制安全静态分析工具",
		Long: `BinaryGuard 是一个面向 C++/Rust 开发者的底层二进制安全静态分析工具。
它可以分析二进制文件中的符号依赖、检测内联函数代码膨胀和命名空间冲突。`,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println("BinaryGuard v0.1.0")
				return
			}
			_ = cmd.Help()
		},
	}

	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "启用详细输出")
	rootCmd.PersistentFlags().BoolVar(&showVersion, "version", false, "显示版本信息")

	var analyzeCmd = &cobra.Command{
		Use:   "analyze [binary]",
		Short: "分析二进制文件",
		Args:  cobra.ExactArgs(1),
		Run:   runAnalyze,
	}
	analyzeCmd.Flags().StringVarP(&format, "format", "f", "cli", "输出格式: cli, json, html")
	analyzeCmd.Flags().StringVarP(&outputDir, "output", "o", "", "输出目录")
	analyzeCmd.Flags().BoolVar(&predictStrip, "predict-strip", false, "启用二进制体积削减预估 (Tree-Shaking Simulation)")

	rootCmd.AddCommand(analyzeCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func initLogger() {
	config := zap.NewProductionConfig()
	if verbose {
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	}
	logger, _ = config.Build()
}

func runAnalyze(cmd *cobra.Command, args []string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "错误: 程序发生异常: %v\n", r)
			os.Exit(1)
		}
	}()

	initLogger()
	if logger != nil {
		defer logger.Sync()
	}

	binaryPath := args[0]
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "错误: 二进制文件不存在: %s\n", binaryPath)
		os.Exit(1)
	}

	fmt.Printf("正在分析二进制文件: %s\n", binaryPath)

	client := extractor.NewExtractorClient()
	info, err := client.Extract(binaryPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 提取二进制信息失败: %v\n", err)
		os.Exit(1)
	}

	if info == nil {
		fmt.Fprintf(os.Stderr, "错误: 提取的二进制信息为空\n")
		os.Exit(1)
	}

	fmt.Printf("✓ 解析完成 - 格式: %s, 架构: %s, 符号数: %d\n",
		info.Format, info.Architecture, len(info.Symbols))

	graph := client.BuildGraph(info)
	analyzerInstance := analyzer.NewAnalyzer(graph)
	result := analyzerInstance.Analyze()

	if result == nil {
		fmt.Fprintf(os.Stderr, "错误: 分析结果为空\n")
		os.Exit(1)
	}

	if predictStrip {
		fmt.Println("正在执行体积削减预估 (Tree-Shaking Simulation)...")
		result.StripPrediction = analyzerInstance.PredictStrip()
	}

	largestFuncs := analyzerInstance.GetLargestFunctions(10)

	report := AnalysisReport{
		BinaryPath:   binaryPath,
		BinaryInfo:   info,
		Analysis:     result,
		LargestFuncs: largestFuncs,
	}

	switch format {
	case "json":
		outputJSON(report)
	case "html":
		outputHTML(report)
	default:
		outputCLI(report)
	}
}

func outputJSON(report AnalysisReport) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: JSON 序列化失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}

func outputHTML(report AnalysisReport) {
	dir := outputDir
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 创建输出目录失败: %v\n", err)
		os.Exit(1)
	}

	filename := filepath.Join(dir, fmt.Sprintf("binaryguard-report-%d.html", os.Getpid()))
	data, err := json.Marshal(report)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: JSON 序列化失败: %v\n", err)
		os.Exit(1)
	}

	html := generateHTML(string(data), report.BinaryPath)
	if err := os.WriteFile(filename, []byte(html), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 写入 HTML 报告失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ HTML 报告已生成: %s\n", filename)
}

func outputCLI(report AnalysisReport) {
	fmt.Println("\n╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  BinaryGuard 分析报告                        ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")

	info, ok := report.BinaryInfo.(*types.BinaryInfo)
	if !ok {
		fmt.Fprintf(os.Stderr, "错误: 二进制信息类型无效\n")
		os.Exit(1)
	}
	fmt.Printf("\n📦 二进制信息:\n")
	fmt.Printf("   格式: %-10s 架构: %-10s 位数: %d\n", info.Format, info.Architecture, info.Bits)
	fmt.Printf("   入口点: 0x%x\n", info.EntryPoint)
	fmt.Printf("   符号数: %d, 段数: %d, 动态库: %d\n",
		len(info.Symbols), len(info.Sections), len(info.DynamicLibraries))

	analysis := report.Analysis
	fmt.Printf("\n📊 统计信息:\n")
	fmt.Printf("   函数总数: %d, 总代码大小: %d bytes\n", analysis.TotalFunctions, analysis.TotalSize)

	if len(analysis.InlineBloatIssues) > 0 {
		fmt.Printf("\n⚠️  内联函数代码膨胀检测 (%d 个问题):\n", len(analysis.InlineBloatIssues))
		for i, issue := range analysis.InlineBloatIssues {
			if i >= 5 {
				fmt.Printf("   ... 还有 %d 个问题\n", len(analysis.InlineBloatIssues)-5)
				break
			}
			fmt.Printf("   %d. %s\n", i+1, issue.FunctionName)
			fmt.Printf("      原始大小: %d bytes, 内联次数: %d, 总大小: %d bytes (膨胀率: %.1fx)\n",
				issue.OriginalSize, issue.InlineCount, issue.TotalSize, issue.BloatRatio)
		}
	} else {
		fmt.Printf("\n✓ 未检测到严重的内联代码膨胀问题\n")
	}

	if len(analysis.NamespaceConflicts) > 0 {
		fmt.Printf("\n⚠️  命名空间符号冲突检测 (%d 个冲突):\n", len(analysis.NamespaceConflicts))
		for i, conflict := range analysis.NamespaceConflicts {
			if i >= 5 {
				fmt.Printf("   ... 还有 %d 个冲突\n", len(analysis.NamespaceConflicts)-5)
				break
			}
			fmt.Printf("   %d. 符号 '%s' 在以下位置冲突:\n", i+1, conflict.SymbolName)
			for _, entry := range conflict.Conflicts {
				fmt.Printf("      - %s: %s (0x%x, %s)\n",
					entry.Library, entry.Symbol, entry.Address, entry.Binding)
			}
		}
	} else {
		fmt.Printf("\n✓ 未检测到命名空间符号冲突\n")
	}

	if analysis.StripPrediction != nil {
		printStripPrediction(analysis.StripPrediction)
	}

	fmt.Println("\n✓ 分析完成")
}

func printStripPrediction(prediction *analyzer.StripPrediction) {
	fmt.Println("\n" + colorize("╔══════════════════════════════════════════════════════════════╗", "magenta"))
	fmt.Println(colorize("║              🎯 二进制体积削减预估报告                         ║", "magenta"))
	fmt.Println(colorize("╚══════════════════════════════════════════════════════════════╝", "magenta"))

	fmt.Printf("\n%s\n", colorize("📊 体积分析:", "bold_cyan"))
	fmt.Printf("   原始总大小: %s\n", colorize(fmtSize(prediction.OriginalTotalSize), "white"))
	fmt.Printf("   预估缩减后: %s\n", colorize(fmtSize(prediction.EstimatedStrippedSize), "green"))
	fmt.Printf("   预估节省:   %s (%.1f%%)\n",
		colorize("-"+fmtSize(prediction.EstimatedSavings), "green_bold"),
		prediction.SavingsPercentage)

	if prediction.SavingsPercentage > 0 {
		bar := generateProgressBar(prediction.SavingsPercentage, 30)
		fmt.Printf("   缩减比例:   [%s] %.1f%%\n", bar, prediction.SavingsPercentage)
	}

	summary := prediction.OptimizationSummary

	highCat := summary[analyzer.PriorityHigh]
	if highCat.Count > 0 {
		fmt.Printf("\n%s  %s\n",
			colorize("🔴", "red"),
			colorize(fmt.Sprintf("HIGH 优先级优化 (%d 项, 共 %s):",
				highCat.Count, fmtSize(highCat.TotalSize)), "red_bold"))
		for i, item := range highCat.Items {
			if i >= 5 {
				fmt.Printf("     ... 还有 %d 项\n", len(highCat.Items)-5)
				break
			}
			fmt.Printf("   %d. %-40s %8s  %s\n",
				i+1, truncate(item.SymbolName, 40),
				colorize(fmtSize(item.Size), "yellow"),
				colorize(item.Reason, "dim"))
		}
	}

	mediumCat := summary[analyzer.PriorityMedium]
	if mediumCat.Count > 0 {
		fmt.Printf("\n%s  %s\n",
			colorize("🟡", "yellow"),
			colorize(fmt.Sprintf("MEDIUM 优先级优化 (%d 项, 共 %s):",
				mediumCat.Count, fmtSize(mediumCat.TotalSize)), "yellow_bold"))
		for i, item := range mediumCat.Items {
			if i >= 5 {
				fmt.Printf("     ... 还有 %d 项\n", len(mediumCat.Items)-5)
				break
			}
			fmt.Printf("   %d. %-40s %8s  %s\n",
				i+1, truncate(item.SymbolName, 40),
				colorize(fmtSize(item.Size), "yellow"),
				colorize(item.Reason, "dim"))
		}
	}

	lowCat := summary[analyzer.PriorityLow]
	if lowCat.Count > 0 {
		fmt.Printf("\n%s  %s\n",
			colorize("🟢", "green"),
			colorize(fmt.Sprintf("LOW 优先级优化 (%d 项, 共 %s):",
				lowCat.Count, fmtSize(lowCat.TotalSize)), "green_bold"))
		for i, item := range lowCat.Items {
			if i >= 3 {
				fmt.Printf("     ... 还有 %d 项\n", len(lowCat.Items)-3)
				break
			}
			fmt.Printf("   %d. %-40s %8s  %s\n",
				i+1, truncate(item.SymbolName, 40),
				colorize(fmtSize(item.Size), "green"),
				colorize(item.Reason, "dim"))
		}
	}

	if len(prediction.InlineBloatCandidates) > 0 {
		fmt.Printf("\n%s\n", colorize("💡 内联膨胀优化建议:", "bold_magenta"))
		for i, candidate := range prediction.InlineBloatCandidates {
			if i >= 5 {
				fmt.Printf("   ... 还有 %d 个建议\n", len(prediction.InlineBloatCandidates)-5)
				break
			}
			fmt.Printf("   %d. %s\n", i+1, colorize(candidate.FunctionName, "magenta"))
			fmt.Printf("      原始大小: %s, 内联次数: %d, 可节省: %s\n",
				fmtSize(candidate.OriginalSize),
				candidate.InlineCount,
				colorize(fmtSize(candidate.Savings), "green"))
		}
	}

	deadCodeCount := len(prediction.DeadCodeItems)
	if deadCodeCount > 0 {
		fmt.Printf("\n%s 发现 %d 个死代码函数，总大小: %s\n",
			colorize("⚠️", "yellow"),
			deadCodeCount,
			colorize(fmtSize(prediction.EstimatedSavings), "yellow_bold"))
	} else {
		fmt.Printf("\n%s 未发现明显的死代码\n", colorize("✓", "green"))
	}
}

func fmtSize(size uint64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024.0)
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1024.0*1024.0))
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func generateProgressBar(percentage float64, width int) string {
	filled := int(percentage / 100 * float64(width))
	if filled > width {
		filled = width
	}
	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			if i < width/3 {
				bar += colorize("█", "green")
			} else if i < 2*width/3 {
				bar += colorize("█", "yellow")
			} else {
				bar += colorize("█", "red")
			}
		} else {
			bar += colorize("░", "dim")
		}
	}
	return bar
}

func colorize(text, style string) string {
	colors := map[string]string{
		"black":         "\033[30m",
		"red":           "\033[31m",
		"green":         "\033[32m",
		"yellow":        "\033[33m",
		"blue":          "\033[34m",
		"magenta":       "\033[35m",
		"cyan":          "\033[36m",
		"white":         "\033[37m",
		"red_bold":      "\033[1;31m",
		"green_bold":    "\033[1;32m",
		"yellow_bold":   "\033[1;33m",
		"blue_bold":     "\033[1;34m",
		"magenta_bold":  "\033[1;35m",
		"cyan_bold":     "\033[1;36m",
		"white_bold":    "\033[1;37m",
		"bold":          "\033[1m",
		"dim":           "\033[2m",
		"underline":     "\033[4m",
		"blink":         "\033[5m",
		"reverse":       "\033[7m",
		"reset":         "\033[0m",
	}
	if color, ok := colors[style]; ok {
		return color + text + "\033[0m"
	}
	return text
}

func generateHTML(jsonData string, binaryPath string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>BinaryGuard 分析报告 - %s</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #0f172a; color: #e2e8f0; padding: 20px; }
        .container { max-width: 1400px; margin: 0 auto; }
        .header { background: linear-gradient(135deg, #1e40af 0%, #7c3aed 100%); padding: 24px 32px; border-radius: 12px; margin-bottom: 24px; }
        .header h1 { font-size: 28px; margin-bottom: 8px; }
        .header .meta { opacity: 0.8; font-size: 14px; }
        .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; margin-bottom: 24px; }
        .stat-card { background: #1e293b; padding: 20px; border-radius: 10px; border-left: 4px solid #3b82f6; }
        .stat-card .label { font-size: 12px; text-transform: uppercase; letter-spacing: 0.5px; color: #94a3b8; margin-bottom: 8px; }
        .stat-card .value { font-size: 24px; font-weight: 700; color: #f1f5f9; }
        .section { background: #1e293b; padding: 24px; border-radius: 10px; margin-bottom: 20px; }
        .section h2 { font-size: 18px; margin-bottom: 16px; color: #f1f5f9; display: flex; align-items: center; gap: 10px; }
        .section h2::before { content: ''; width: 4px; height: 20px; background: #8b5cf6; border-radius: 2px; }
        .issue-list { list-style: none; }
        .issue-item { background: #334155; padding: 16px; border-radius: 8px; margin-bottom: 12px; border-left: 3px solid #f59e0b; }
        .issue-item.warning { border-left-color: #ef4444; }
        .issue-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; }
        .issue-title { font-weight: 600; color: #fbbf24; }
        .issue-badge { background: #475569; padding: 4px 10px; border-radius: 20px; font-size: 12px; }
        .conflict-item { padding: 12px; background: #475569; border-radius: 6px; margin-top: 8px; }
        .tabs { display: flex; gap: 4px; margin-bottom: 20px; background: #1e293b; padding: 4px; border-radius: 8px; }
        .tab { flex: 1; padding: 12px; background: transparent; border: none; color: #94a3b8; cursor: pointer; border-radius: 6px; font-size: 14px; transition: all 0.2s; }
        .tab.active { background: #334155; color: #f1f5f9; }
        .tab-content { display: none; }
        .tab-content.active { display: block; }
        table { width: 100%%; border-collapse: collapse; }
        th, td { padding: 12px; text-align: left; border-bottom: 1px solid #334155; }
        th { background: #334155; font-weight: 600; color: #e2e8f0; }
        tr:hover { background: #334155; }
        .ok { color: #10b981; }
        .warn { color: #f59e0b; }
        .err { color: #ef4444; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔒 BinaryGuard 分析报告</h1>
            <div class="meta">分析时间: %s | 二进制文件: %s</div>
        </div>

        <div class="tabs">
            <button class="tab active" onclick="showTab('overview')">概览</button>
            <button class="tab" onclick="showTab('bloat')">内联膨胀</button>
            <button class="tab" onclick="showTab('conflicts')">符号冲突</button>
            <button class="tab" onclick="showTab('raw')">原始数据</button>
        </div>

        <div id="overview" class="tab-content active">
            <div id="stats-container" class="stats"></div>
            <div class="section">
                <h2>二进制信息</h2>
                <div id="binary-info"></div>
            </div>
        </div>

        <div id="bloat" class="tab-content">
            <div class="section">
                <h2>内联函数代码膨胀</h2>
                <div id="bloat-list"></div>
            </div>
        </div>

        <div id="conflicts" class="tab-content">
            <div class="section">
                <h2>命名空间符号冲突</h2>
                <div id="conflict-list"></div>
            </div>
        </div>

        <div id="raw" class="tab-content">
            <div class="section">
                <h2>原始 JSON 数据</h2>
                <pre id="raw-data" style="background: #0f172a; padding: 20px; border-radius: 8px; overflow-x: auto; font-size: 12px; max-height: 600px; overflow-y: auto;"></pre>
            </div>
        </div>
    </div>

    <script>
        const reportData = %s;

        function showTab(tabName) {
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            document.querySelector('.' + tabName + '.tab').classList.add('active');
            document.getElementById(tabName).classList.add('active');
        }

        function renderStats() {
            const info = reportData.binary_info;
            const analysis = reportData.analysis;
            const stats = [
                { label: '函数总数', value: analysis.TotalFunctions },
                { label: '总代码大小 (bytes)', value: analysis.TotalSize },
                { label: '符号数', value: info.symbols.length },
                { label: '动态库数', value: info.dynamic_libraries.length },
                { label: '内联膨胀问题', value: analysis.InlineBloatIssues.length, warn: analysis.InlineBloatIssues.length > 0 },
                { label: '符号冲突', value: analysis.NamespaceConflicts.length, warn: analysis.NamespaceConflicts.length > 0 },
            ];
            const container = document.getElementById('stats-container');
            container.innerHTML = stats.map(s => `
                <div class="stat-card">
                    <div class="label">${s.label}</div>
                    <div class="value ${s.warn ? 'warn' : ''}">${s.value}</div>
                </div>
            `).join('');
        }

        function renderBinaryInfo() {
            const info = reportData.binary_info;
            document.getElementById('binary-info').innerHTML = `
                <table>
                    <tr><th>属性</th><th>值</th></tr>
                    <tr><td>格式</td><td>${info.format}</td></tr>
                    <tr><td>架构</td><td>${info.architecture}</td></tr>
                    <tr><td>位数</td><td>${info.bits}</td></tr>
                    <tr><td>入口点</td><td>0x${info.entry_point.toString(16)}</td></tr>
                    <tr><td>段数</td><td>${info.sections.length}</td></tr>
                </table>
            `;
        }

        function renderBloat() {
            const issues = reportData.analysis.InlineBloatIssues;
            const container = document.getElementById('bloat-list');
            if (issues.length === 0) {
                container.innerHTML = '<div class="ok">✓ 未检测到严重的内联代码膨胀问题</div>';
                return;
            }
            container.innerHTML = '<ul class="issue-list">' + issues.map((issue, i) => `
                <li class="issue-item">
                    <div class="issue-header">
                        <span class="issue-title">${i + 1}. ${issue.FunctionName}</span>
                        <span class="issue-badge">膨胀率: ${issue.BloatRatio.toFixed(1)}x</span>
                    </div>
                    <div style="font-size: 13px; color: #94a3b8; margin-top: 8px;">
                        原始大小: ${issue.OriginalSize} bytes | 内联次数: ${issue.InlineCount} | 总大小: ${issue.TotalSize} bytes
                    </div>
                    <div style="margin-top: 8px;">
                        <strong>调用者:</strong> ${issue.Callers.slice(0, 5).join(', ')}${issue.Callers.length > 5 ? '...' : ''}
                    </div>
                </li>
            `).join('') + '</ul>';
        }

        function renderConflicts() {
            const conflicts = reportData.analysis.NamespaceConflicts;
            const container = document.getElementById('conflict-list');
            if (conflicts.length === 0) {
                container.innerHTML = '<div class="ok">✓ 未检测到命名空间符号冲突</div>';
                return;
            }
            container.innerHTML = '<ul class="issue-list">' + conflicts.map((conflict, i) => `
                <li class="issue-item warning">
                    <div class="issue-header">
                        <span class="issue-title" style="color: #ef4444;">${i + 1}. 符号 "${conflict.SymbolName}" 冲突</span>
                        <span class="issue-badge">${conflict.Conflicts.length} 处冲突</span>
                    </div>
                    ${conflict.Conflicts.map(entry => `
                        <div class="conflict-item">
                            <strong>${entry.Library}</strong>: ${entry.Symbol} (0x${entry.Address.toString(16)}, ${entry.Binding})
                        </div>
                    `).join('')}
                </li>
            `).join('') + '</ul>';
        }

        document.getElementById('raw-data').textContent = JSON.stringify(reportData, null, 2);
        renderStats();
        renderBinaryInfo();
        renderBloat();
        renderConflicts();
    </script>
</body>
</html>`, binaryPath, timestamp, binaryPath, jsonData)
}
