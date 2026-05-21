from typing import Optional, Dict, Any, List
from rich.console import Console
from rich.panel import Panel
from rich.table import Table
from rich.tree import Tree
from rich.text import Text
from rich.syntax import Syntax
from rich.progress import Progress, SpinnerColumn, TextColumn
from rich import box
import json


class RichCLI:
    def __init__(self, console: Optional[Console] = None):
        self.console = console or Console()

    def render(self, report_data: Dict[str, Any]) -> None:
        self._print_header(report_data)
        self._print_binary_info(report_data.get("binary_info", {}))
        self._print_stats(report_data.get("analysis", {}))
        self._print_inline_bloat(report_data.get("analysis", {}))
        self._print_namespace_conflicts(report_data.get("analysis", {}))

        analysis = report_data.get("analysis", {})
        if analysis.get("StripPrediction"):
            self._print_strip_prediction(analysis["StripPrediction"])

        self._print_largest_functions(report_data.get("largest_functions", []))
        self._print_call_graph(report_data)

    def _print_header(self, report_data: Dict[str, Any]) -> None:
        title = Text("🔒 BinaryGuard 分析报告", style="bold magenta")
        subtitle = Text(f"分析文件: {report_data.get('binary_path', 'N/A')}", style="dim")
        panel = Panel(
            Text.assemble(title, "\n", subtitle),
            border_style="blue",
            box=box.DOUBLE,
            expand=False,
        )
        self.console.print(panel)

    def _print_binary_info(self, info: Dict[str, Any]) -> None:
        table = Table(title="📦 二进制信息", show_header=True, header_style="bold cyan", box=box.ROUNDED)
        table.add_column("属性", style="cyan", no_wrap=True)
        table.add_column("值", style="white")

        table.add_row("格式", str(info.get("format", "N/A")))
        table.add_row("架构", str(info.get("architecture", "N/A")))
        table.add_row("位数", str(info.get("bits", "N/A")))
        table.add_row("入口点", f"0x{info.get('entry_point', 0):x}")
        table.add_row("符号数", str(len(info.get("symbols", []))))
        table.add_row("段数", str(len(info.get("sections", []))))
        table.add_row("动态库数", str(len(info.get("dynamic_libraries", []))))

        self.console.print(table)

    def _print_stats(self, analysis: Dict[str, Any]) -> None:
        stats_table = Table(title="📊 统计信息", show_header=True, header_style="bold green", box=box.ROUNDED)
        stats_table.add_column("指标", style="green")
        stats_table.add_column("数值", style="white", justify="right")

        stats_table.add_row("函数总数", str(analysis.get("TotalFunctions", 0)))
        total_size = analysis.get("TotalSize", 0)
        stats_table.add_row("总代码大小", self._format_size(total_size))

        histogram = analysis.get("CallDepthHistogram", {})
        if histogram:
            max_depth = max(map(int, histogram.keys()))
            hist_text = self._render_histogram(histogram, max_depth)
            stats_table.add_row("调用深度分布", hist_text)

        self.console.print(stats_table)

    def _print_inline_bloat(self, analysis: Dict[str, Any]) -> None:
        issues = analysis.get("InlineBloatIssues", [])
        if not issues:
            self.console.print(Panel("[green]✓ 未检测到严重的内联代码膨胀问题[/green]", border_style="green"))
            return

        table = Table(
            title=f"⚠️  内联函数代码膨胀 ({len(issues)} 个问题)",
            show_header=True,
            header_style="bold yellow",
            box=box.ROUNDED,
        )
        table.add_column("#", style="dim", justify="right")
        table.add_column("函数名", style="yellow")
        table.add_column("原始大小", justify="right")
        table.add_column("内联次数", justify="right")
        table.add_column("总大小", justify="right")
        table.add_column("膨胀率", justify="right")

        for i, issue in enumerate(issues[:10], 1):
            ratio = issue.get("BloatRatio", 0)
            ratio_style = "red" if ratio >= 5.0 else "yellow" if ratio >= 3.0 else "white"
            table.add_row(
                str(i),
                issue.get("FunctionName", "N/A"),
                self._format_size(issue.get("OriginalSize", 0)),
                str(issue.get("InlineCount", 0)),
                self._format_size(issue.get("TotalSize", 0)),
                Text(f"{ratio:.1f}x", style=ratio_style),
            )

        self.console.print(table)

    def _print_namespace_conflicts(self, analysis: Dict[str, Any]) -> None:
        conflicts = analysis.get("NamespaceConflicts", [])
        if not conflicts:
            self.console.print(Panel("[green]✓ 未检测到命名空间符号冲突[/green]", border_style="green"))
            return

        table = Table(
            title=f"⚠️  命名空间符号冲突 ({len(conflicts)} 个冲突)",
            show_header=True,
            header_style="bold red",
            box=box.ROUNDED,
        )
        table.add_column("#", style="dim", justify="right")
        table.add_column("符号名", style="red")
        table.add_column("冲突详情")

        for i, conflict in enumerate(conflicts[:10], 1):
            entries = conflict.get("Conflicts", [])
            detail_lines = []
            for entry in entries:
                detail_lines.append(
                    f"[cyan]{entry.get('Library', '?')}[/cyan]: "
                    f"{entry.get('Symbol', '?')} "
                    f"[dim](0x{entry.get('Address', 0):x}, {entry.get('Binding', '?')})[/dim]"
                )
            table.add_row(str(i), conflict.get("SymbolName", "N/A"), "\n".join(detail_lines))

        self.console.print(table)

    def _print_largest_functions(self, funcs: List[Dict[str, Any]]) -> None:
        if not funcs:
            return

        table = Table(title="📈 最大的 10 个函数", show_header=True, header_style="bold magenta", box=box.ROUNDED)
        table.add_column("#", style="dim", justify="right")
        table.add_column("函数名", style="magenta")
        table.add_column("地址", style="cyan")
        table.add_column("大小", justify="right")

        for i, func in enumerate(funcs[:10], 1):
            table.add_row(
                str(i),
                func.get("Name", "N/A"),
                f"0x{func.get('Address', 0):x}",
                self._format_size(func.get("Size", 0)),
            )

        self.console.print(table)

    def _print_call_graph(self, report_data: Dict[str, Any]) -> None:
        funcs = report_data.get("largest_functions", [])
        if not funcs:
            return

        root_func = funcs[0] if funcs else None
        if not root_func:
            return

        tree = Tree(f"[bold blue]调用图 (根函数: {root_func.get('Name', 'N/A')})[/bold blue]", guide_style="blue")
        callees = root_func.get("Callees", [])
        for callee in callees[:5]:
            callee_node = tree.add(f"[cyan]{callee.get('Name', 'N/A')}[/cyan]")
            sub_callees = callee.get("Callees", [])
            for sub in sub_callees[:3]:
                callee_node.add(f"[dim]{sub.get('Name', 'N/A')}[/dim]")
            if len(sub_callees) > 3:
                callee_node.add(f"[dim]... 还有 {len(sub_callees) - 3} 个调用[/dim]")

        if len(callees) > 5:
            tree.add(f"[dim]... 还有 {len(callees) - 5} 个子节点[/dim]")

        self.console.print(tree)

    def print_progress(self, message: str) -> Progress:
        return Progress(
            SpinnerColumn(),
            TextColumn("[progress.description]{task.description}"),
            console=self.console,
        )

    def print_json(self, data: Dict[str, Any]) -> None:
        json_str = json.dumps(data, indent=2, ensure_ascii=False)
        syntax = Syntax(json_str, "json", theme="monokai", line_numbers=True)
        self.console.print(syntax)

    def _format_size(self, size: int) -> str:
        if size < 1024:
            return f"{size} B"
        elif size < 1024 * 1024:
            return f"{size / 1024:.1f} KB"
        else:
            return f"{size / (1024 * 1024):.1f} MB"

    def _render_histogram(self, histogram: Dict[str, int], max_depth: int) -> Text:
        result = Text()
        total = sum(histogram.values())
        for depth in range(1, min(max_depth + 1, 6)):
            count = histogram.get(str(depth), 0)
            bar_length = int((count / total) * 20) if total > 0 else 0
            bar = "█" * bar_length + "░" * (20 - bar_length)
            result.append(f"{depth}: {bar} ({count})\n")
        return result

    def _print_strip_prediction(self, prediction: Dict[str, Any]) -> None:
        header = Text("🎯 二进制体积削减预估 (Tree-Shaking Simulation)", style="bold magenta")
        panel = Panel(header, border_style="magenta", box=box.DOUBLE)
        self.console.print(panel)

        stats_table = Table(show_header=False, box=box.ROUNDED, padding=(0, 2))
        stats_table.add_column("指标", style="cyan", no_wrap=True)
        stats_table.add_column("数值", style="white")

        original_size = prediction.get("OriginalTotalSize", 0)
        stripped_size = prediction.get("EstimatedStrippedSize", 0)
        savings = prediction.get("EstimatedSavings", 0)
        percentage = prediction.get("SavingsPercentage", 0.0)

        stats_table.add_row("原始总大小", self._format_size(original_size))
        stats_table.add_row("预估缩减后", Text(self._format_size(stripped_size), style="green"))
        stats_table.add_row(
            "预估节省",
            Text(f"-{self._format_size(savings)} ({percentage:.1f}%)", style="bold green")
        )

        if percentage > 0:
            bar = self._generate_progress_bar(percentage, 40)
            stats_table.add_row("缩减比例", bar)

        self.console.print(stats_table)

        summary = prediction.get("OptimizationSummary", {})

        high_cat = summary.get("HIGH", {})
        if high_cat.get("Count", 0) > 0:
            self._print_optimization_category(
                "🔴 HIGH 优先级优化",
                "red",
                high_cat,
                max_items=5
            )

        medium_cat = summary.get("MEDIUM", {})
        if medium_cat.get("Count", 0) > 0:
            self._print_optimization_category(
                "🟡 MEDIUM 优先级优化",
                "yellow",
                medium_cat,
                max_items=5
            )

        low_cat = summary.get("LOW", {})
        if low_cat.get("Count", 0) > 0:
            self._print_optimization_category(
                "🟢 LOW 优先级优化",
                "green",
                low_cat,
                max_items=3
            )

        inline_candidates = prediction.get("InlineBloatCandidates", [])
        if inline_candidates:
            self._print_inline_bloat_candidates(inline_candidates)

        dead_code_count = len(prediction.get("DeadCodeItems", []))
        if dead_code_count > 0:
            self.console.print(
                Panel(
                    f"⚠️  发现 [bold]{dead_code_count}[/bold] 个死代码函数，"
                    f"可节省 [bold yellow]{self._format_size(savings)}[/bold]",
                    border_style="yellow"
                )
            )
        else:
            self.console.print(
                Panel("[green]✓ 未发现明显的死代码[/green]", border_style="green")
            )

    def _print_optimization_category(
        self,
        title: str,
        color: str,
        category: Dict[str, Any],
        max_items: int = 5
    ) -> None:
        count = category.get("Count", 0)
        total_size = category.get("TotalSize", 0)
        items = category.get("Items", [])

        table_title = f"{title} ({count} 项, 共 {self._format_size(total_size)})"
        table = Table(title=table_title, show_header=True, header_style=f"bold {color}", box=box.ROUNDED)
        table.add_column("#", style="dim", justify="right", width=4)
        table.add_column("符号名", style=color, overflow="fold")
        table.add_column("大小", justify="right")
        table.add_column("原因", style="dim")

        for i, item in enumerate(items[:max_items], 1):
            table.add_row(
                str(i),
                item.get("SymbolName", "N/A"),
                self._format_size(item.get("Size", 0)),
                item.get("Reason", "")
            )

        if len(items) > max_items:
            table.add_row("", f"... 还有 {len(items) - max_items} 项", "", "")

        self.console.print(table)

    def _print_inline_bloat_candidates(self, candidates: List[Dict[str, Any]]) -> None:
        table = Table(
            title="💡 内联膨胀优化建议",
            show_header=True,
            header_style="bold magenta",
            box=box.ROUNDED
        )
        table.add_column("#", style="dim", justify="right", width=4)
        table.add_column("函数名", style="magenta")
        table.add_column("原始大小", justify="right")
        table.add_column("内联次数", justify="right")
        table.add_column("可节省", justify="right")

        for i, candidate in enumerate(candidates[:5], 1):
            table.add_row(
                str(i),
                candidate.get("FunctionName", "N/A"),
                self._format_size(candidate.get("OriginalSize", 0)),
                str(candidate.get("InlineCount", 0)),
                Text(self._format_size(candidate.get("Savings", 0)), style="green")
            )

        if len(candidates) > 5:
            table.add_row("", f"... 还有 {len(candidates) - 5} 个建议", "", "", "")

        self.console.print(table)

    def _generate_progress_bar(self, percentage: float, width: int) -> Text:
        filled = int(percentage / 100 * width)
        if filled > width:
            filled = width

        bar = Text()
        for i in range(width):
            if i < filled:
                if i < width / 3:
                    bar.append("█", style="green")
                elif i < 2 * width / 3:
                    bar.append("█", style="yellow")
                else:
                    bar.append("█", style="red")
            else:
                bar.append("░", style="dim")
        bar.append(f" {percentage:.1f}%")
        return bar
