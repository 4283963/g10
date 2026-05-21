import os
import json
from datetime import datetime
from typing import Dict, Any, List, Optional
from pathlib import Path
import networkx as nx
from pyvis.network import Network
from jinja2 import Environment, FileSystemLoader, select_autoescape


class HTMLExporter:
    def __init__(self, output_dir: str = "."):
        self.output_dir = Path(output_dir)
        self.output_dir.mkdir(parents=True, exist_ok=True)

    def export(self, report_data: Dict[str, Any], filename: Optional[str] = None) -> str:
        if filename is None:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            filename = f"binaryguard_report_{timestamp}.html"

        filepath = self.output_dir / filename
        self._generate_full_report(report_data, filepath)
        return str(filepath)

    def export_graph_only(self, report_data: Dict[str, Any], filename: Optional[str] = None) -> str:
        if filename is None:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            filename = f"binaryguard_graph_{timestamp}.html"

        filepath = self.output_dir / filename
        self._generate_interactive_graph(report_data, filepath)
        return str(filepath)

    def _generate_full_report(self, report_data: Dict[str, Any], filepath: Path) -> None:
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        binary_info = report_data.get("binary_info", {})
        analysis = report_data.get("analysis", {})
        funcs = report_data.get("largest_functions", [])
        strip_prediction = analysis.get("StripPrediction")

        graph_html = self._generate_graph_html(report_data)
        strip_html = self._render_strip_prediction(strip_prediction) if strip_prediction else ""
        strip_tab_button = ""
        if strip_prediction:
            strip_tab_button = '<button class="tab" onclick="showTab(\'strip\')">🎯 体积预估</button>'

        savings_badge = ""
        if strip_prediction and strip_prediction.get("EstimatedSavings", 0) > 0:
            savings = strip_prediction.get("EstimatedSavings", 0)
            savings_badge = f'<div class="stat-card warning"><div class="label">预估可节省</div><div class="value">-{self._format_size(savings)}</div></div>'

        html = f"""<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>BinaryGuard 分析报告 - {report_data.get('binary_path', 'N/A')}</title>
    <style>
        * {{ margin: 0; padding: 0; box-sizing: border-box; }}
        body {{
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
            color: #e2e8f0;
            min-height: 100vh;
            padding: 24px;
        }}
        .container {{ max-width: 1600px; margin: 0 auto; }}
        .header {{
            background: linear-gradient(135deg, #1e40af 0%, #7c3aed 100%);
            padding: 32px;
            border-radius: 16px;
            margin-bottom: 24px;
            box-shadow: 0 10px 40px rgba(124, 58, 237, 0.3);
        }}
        .header h1 {{ font-size: 32px; font-weight: 700; margin-bottom: 8px; }}
        .header .meta {{ opacity: 0.9; font-size: 14px; }}
        .stats-grid {{
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 16px;
            margin-bottom: 24px;
        }}
        .stat-card {{
            background: #1e293b;
            padding: 24px;
            border-radius: 12px;
            border-left: 4px solid #3b82f6;
            transition: transform 0.2s, box-shadow 0.2s;
        }}
        .stat-card:hover {{ transform: translateY(-2px); box-shadow: 0 8px 25px rgba(0,0,0,0.3); }}
        .stat-card .label {{
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            color: #94a3b8;
            margin-bottom: 8px;
        }}
        .stat-card .value {{ font-size: 28px; font-weight: 700; color: #f1f5f9; }}
        .stat-card.warning {{ border-left-color: #f59e0b; }}
        .stat-card.warning .value {{ color: #fbbf24; }}
        .stat-card.danger {{ border-left-color: #ef4444; }}
        .stat-card.danger .value {{ color: #f87171; }}

        .tabs {{
            display: flex;
            gap: 4px;
            margin-bottom: 20px;
            background: #1e293b;
            padding: 6px;
            border-radius: 12px;
            overflow-x: auto;
        }}
        .tab {{
            flex: 1;
            min-width: 120px;
            padding: 14px 20px;
            background: transparent;
            border: none;
            color: #94a3b8;
            cursor: pointer;
            border-radius: 8px;
            font-size: 14px;
            font-weight: 500;
            transition: all 0.2s;
            white-space: nowrap;
        }}
        .tab:hover {{ background: #334155; color: #e2e8f0; }}
        .tab.active {{ background: #334155; color: #f1f5f9; }}
        .tab-content {{ display: none; animation: fadeIn 0.3s ease; }}
        .tab-content.active {{ display: block; }}
        @keyframes fadeIn {{ from {{ opacity: 0; transform: translateY(10px); }} to {{ opacity: 1; transform: translateY(0); }} }}

        .section {{
            background: #1e293b;
            padding: 28px;
            border-radius: 12px;
            margin-bottom: 20px;
        }}
        .section h2 {{
            font-size: 20px;
            margin-bottom: 20px;
            color: #f1f5f9;
            display: flex;
            align-items: center;
            gap: 12px;
        }}
        .section h2::before {{
            content: '';
            width: 4px;
            height: 24px;
            background: linear-gradient(180deg, #8b5cf6 0%, #6366f1 100%);
            border-radius: 2px;
        }}

        table {{ width: 100%; border-collapse: collapse; margin-top: 16px; }}
        th, td {{
            padding: 14px 16px;
            text-align: left;
            border-bottom: 1px solid #334155;
        }}
        th {{
            background: #334155;
            font-weight: 600;
            color: #e2e8f0;
            font-size: 13px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }}
        tr:hover {{ background: #334155; }}
        .badge {{
            display: inline-block;
            padding: 4px 10px;
            border-radius: 20px;
            font-size: 12px;
            font-weight: 500;
        }}
        .badge.ok {{ background: rgba(16, 185, 129, 0.2); color: #10b981; }}
        .badge.warn {{ background: rgba(245, 158, 11, 0.2); color: #fbbf24; }}
        .badge.err {{ background: rgba(239, 68, 68, 0.2); color: #f87171; }}

        .issue-item {{
            background: #334155;
            padding: 20px;
            border-radius: 10px;
            margin-bottom: 12px;
            border-left: 3px solid #f59e0b;
        }}
        .issue-item.warning {{ border-left-color: #ef4444; }}
        .issue-header {{
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 12px;
        }}
        .issue-title {{ font-weight: 600; color: #fbbf24; font-size: 15px; }}
        .conflict-detail {{
            padding: 12px;
            background: #475569;
            border-radius: 6px;
            margin-top: 8px;
            font-size: 13px;
        }}
        .graph-container {{
            width: 100%;
            height: 600px;
            border-radius: 10px;
            overflow: hidden;
            background: #0f172a;
        }}
        pre {{
            background: #0f172a;
            padding: 20px;
            border-radius: 10px;
            overflow-x: auto;
            font-size: 12px;
            max-height: 500px;
            overflow-y: auto;
        }}
        code {{ font-family: 'SF Mono', 'Monaco', 'Inconsolata', monospace; }}
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔒 BinaryGuard 二进制分析报告</h1>
            <div class="meta">
                分析时间: {timestamp} | 二进制文件: {report_data.get('binary_path', 'N/A')}
            </div>
        </div>

        <div class="stats-grid">
            <div class="stat-card">
                <div class="label">函数总数</div>
                <div class="value">{analysis.get('TotalFunctions', 0)}</div>
            </div>
            <div class="stat-card">
                <div class="label">总代码大小</div>
                <div class="value">{self._format_size(analysis.get('TotalSize', 0))}</div>
            </div>
            <div class="stat-card">
                <div class="label">符号数</div>
                <div class="value">{len(binary_info.get('symbols', []))}</div>
            </div>
            <div class="stat-card">
                <div class="label">动态库依赖</div>
                <div class="value">{len(binary_info.get('dynamic_libraries', []))}</div>
            </div>
            <div class="stat-card {'warning' if analysis.get('InlineBloatIssues', []) else ''}">
                <div class="label">内联膨胀问题</div>
                <div class="value">{len(analysis.get('InlineBloatIssues', []))}</div>
            </div>
            <div class="stat-card {'danger' if analysis.get('NamespaceConflicts', []) else ''}">
                <div class="label">符号冲突</div>
                <div class="value">{len(analysis.get('NamespaceConflicts', []))}</div>
            </div>
            {savings_badge}
        </div>

        <div class="tabs">
            <button class="tab active" onclick="showTab('overview')">📊 概览</button>
            <button class="tab" onclick="showTab('bloat')">⚠️ 内联膨胀</button>
            <button class="tab" onclick="showTab('conflicts')">🔴 符号冲突</button>
            <button class="tab" onclick="showTab('functions')">📈 函数列表</button>
            {strip_tab_button}
            <button class="tab" onclick="showTab('graph')">🕸️ 依赖图</button>
            <button class="tab" onclick="showTab('raw')">📋 原始数据</button>
        </div>

        <div id="overview" class="tab-content active">
            <div class="section">
                <h2>二进制基本信息</h2>
                <table>
                    <tr><th>属性</th><th>值</th></tr>
                    <tr><td>格式</td><td>{binary_info.get('format', 'N/A')}</td></tr>
                    <tr><td>架构</td><td>{binary_info.get('architecture', 'N/A')}</td></tr>
                    <tr><td>位数</td><td>{binary_info.get('bits', 'N/A')}</td></tr>
                    <tr><td>入口点</td><td><code>0x{binary_info.get('entry_point', 0):x}</code></td></tr>
                    <tr><td>段数</td><td>{len(binary_info.get('sections', []))}</td></tr>
                </table>
            </div>
        </div>

        <div id="bloat" class="tab-content">
            <div class="section">
                <h2>内联函数代码膨胀检测</h2>
                {self._render_bloat_issues(analysis.get('InlineBloatIssues', []))}
            </div>
        </div>

        <div id="conflicts" class="tab-content">
            <div class="section">
                <h2>命名空间符号冲突检测</h2>
                {self._render_conflicts(analysis.get('NamespaceConflicts', []))}
            </div>
        </div>

        <div id="functions" class="tab-content">
            <div class="section">
                <h2>最大的函数 (Top 20)</h2>
                {self._render_functions_table(funcs[:20])}
            </div>
        </div>

        {f'<div id="strip" class="tab-content"><div class="section"><h2>🎯 二进制体积削减预估</h2>{strip_html}</div></div>' if strip_prediction else ''}

        <div id="graph" class="tab-content">
            <div class="section">
                <h2>交互式符号依赖图</h2>
                <div class="graph-container">{graph_html}</div>
            </div>
        </div>

        <div id="raw" class="tab-content">
            <div class="section">
                <h2>原始 JSON 数据</h2>
                <pre><code>{json.dumps(report_data, indent=2, ensure_ascii=False)}</code></pre>
            </div>
        </div>
    </div>

    <script>
        function showTab(tabName) {{
            document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            const tabs = document.querySelectorAll('.tab');
            const contents = document.querySelectorAll('.tab-content');
            const names = ['overview', 'bloat', 'conflicts', 'functions', 'graph', 'raw'];
            const idx = names.indexOf(tabName);
            if (idx >= 0) {{
                tabs[idx].classList.add('active');
                contents[idx].classList.add('active');
            }}
        }}
    </script>
</body>
</html>"""

        with open(filepath, "w", encoding="utf-8") as f:
            f.write(html)

    def _generate_graph_html(self, report_data: Dict[str, Any]) -> str:
        G = nx.DiGraph()
        funcs = report_data.get("largest_functions", [])

        for func in funcs[:50]:
            name = func.get("Name", "unknown")
            size = func.get("Size", 0)
            G.add_node(
                name,
                size=max(10, min(50, size / 100)),
                title=f"{name}\\n大小: {self._format_size(size)}",
                color=self._get_node_color(size),
            )
            for callee in func.get("Callees", [])[:10]:
                callee_name = callee.get("Name", "unknown")
                if callee_name not in G:
                    G.add_node(
                        callee_name,
                        size=15,
                        title=callee_name,
                        color="#64748b",
                    )
                G.add_edge(name, callee_name)

        if len(G.nodes) == 0:
            return "<div style='display:flex;align-items:center;justify-content:center;height:100%;color:#64748b;'>暂无足够数据生成依赖图</div>"

        net = Network(
            height="100%",
            width="100%",
            bgcolor="#0f172a",
            font_color="#e2e8f0",
            directed=True,
        )
        net.from_nx(G)
        net.set_options("""{
            "physics": {
                "forceAtlas2Based": {
                    "gravitationalConstant": -50,
                    "centralGravity": 0.01,
                    "springLength": 100,
                    "springConstant": 0.08
                },
                "maxVelocity": 50,
                "solver": "forceAtlas2Based",
                "timestep": 0.35,
                "stabilization": {
                    "enabled": true,
                    "iterations": 150,
                    "updateInterval": 25
                }
            },
            "nodes": {
                "font": { "color": "#e2e8f0" },
                "borderWidth": 2,
                "borderWidthSelected": 4
            },
            "edges": {
                "color": { "color": "#475569", "highlight": "#8b5cf6" },
                "width": 1.5,
                "arrows": { "to": { "enabled": true, "scaleFactor": 0.5 } }
            }
        }""")

        graph_html = net.generate_html()
        start = graph_html.find("<body>") + 6
        end = graph_html.find("</body>")
        return graph_html[start:end]

    def _generate_interactive_graph(self, report_data: Dict[str, Any], filepath: Path) -> None:
        G = nx.DiGraph()
        funcs = report_data.get("largest_functions", [])
        symbols = report_data.get("binary_info", {}).get("symbols", [])

        func_map = {f.get("Name"): f for f in funcs}
        for sym in symbols[:200]:
            if sym.get("Kind") == "function":
                name = sym.get("Name", "unknown")
                size = sym.get("Size", 0)
                if name not in G:
                    G.add_node(
                        name,
                        size=max(10, min(40, size / 200 + 10)),
                        title=f"{name}\\n地址: 0x{sym.get('Address', 0):x}\\n大小: {self._format_size(size)}",
                        color=self._get_node_color(size),
                    )

        net = Network(
            height="900px",
            width="100%",
            bgcolor="#0f172a",
            font_color="#e2e8f0",
            directed=True,
        )
        net.from_nx(G)
        net.write_html(str(filepath))

    def _render_strip_prediction(self, prediction: Dict[str, Any]) -> str:
        if not prediction:
            return '<div class="badge ok">未启用体积削减预估</div>'

        original_size = prediction.get("OriginalTotalSize", 0)
        stripped_size = prediction.get("EstimatedStrippedSize", 0)
        savings = prediction.get("EstimatedSavings", 0)
        percentage = prediction.get("SavingsPercentage", 0.0)

        html = f"""
        <div style="background: linear-gradient(135deg, #1e293b 0%, #334155 100%); padding: 24px; border-radius: 12px; margin-bottom: 24px;">
            <h3 style="color: #a78bfa; margin-bottom: 16px; font-size: 18px;">📊 体积分析概览</h3>
            <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 16px; margin-bottom: 20px;">
                <div style="background: #1e293b; padding: 16px; border-radius: 8px; border-left: 4px solid #3b82f6;">
                    <div style="font-size: 12px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px;">原始大小</div>
                    <div style="font-size: 24px; font-weight: 700; color: #f1f5f9;">{self._format_size(original_size)}</div>
                </div>
                <div style="background: #1e293b; padding: 16px; border-radius: 8px; border-left: 4px solid #10b981;">
                    <div style="font-size: 12px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px;">预估缩减后</div>
                    <div style="font-size: 24px; font-weight: 700; color: #10b981;">{self._format_size(stripped_size)}</div>
                </div>
                <div style="background: #1e293b; padding: 16px; border-radius: 8px; border-left: 4px solid #f59e0b;">
                    <div style="font-size: 12px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px;">预估节省</div>
                    <div style="font-size: 24px; font-weight: 700; color: #fbbf24;">-{self._format_size(savings)}</div>
                </div>
                <div style="background: #1e293b; padding: 16px; border-radius: 8px; border-left: 4px solid #8b5cf6;">
                    <div style="font-size: 12px; color: #94a3b8; text-transform: uppercase; letter-spacing: 0.5px;">节省比例</div>
                    <div style="font-size: 24px; font-weight: 700; color: #a78bfa;">{percentage:.1f}%</div>
                </div>
            </div>
        </div>
        """

        summary = prediction.get("OptimizationSummary", {})

        for priority in ["HIGH", "MEDIUM", "LOW"]:
            category = summary.get(priority, {})
            count = category.get("Count", 0)
            if count == 0:
                continue

            total_size = category.get("TotalSize", 0)
            items = category.get("Items", [])

            color_map = {"HIGH": "#ef4444", "MEDIUM": "#f59e0b", "LOW": "#10b981"}
            color = color_map.get(priority, "#3b82f6")

            html += f"""
            <div class="issue-item" style="border-left-color: {color};">
                <div class="issue-header">
                    <span class="issue-title" style="color: {color};">
                        {'🔴' if priority == 'HIGH' else '🟡' if priority == 'MEDIUM' else '🟢'}
                        {priority} 优先级优化 ({count} 项, 共 {self._format_size(total_size)})
                    </span>
                </div>
                <table style="margin-top: 12px;">
                    <tr><th>#</th><th>符号名</th><th>大小</th><th>原因</th></tr>
            """

            for i, item in enumerate(items[:10], 1):
                html += f"""
                    <tr>
                        <td>{i}</td>
                        <td><code>{item.get('SymbolName', 'N/A')}</code></td>
                        <td>{self._format_size(item.get('Size', 0))}</td>
                        <td style="color: #94a3b8;">{item.get('Reason', '')}</td>
                    </tr>
                """

            if len(items) > 10:
                html += f'<tr><td colspan="4" style="text-align: center; color: #64748b;">... 还有 {len(items) - 10} 项</td></tr>'

            html += "</table></div>"

        inline_candidates = prediction.get("InlineBloatCandidates", [])
        if inline_candidates:
            html += """
            <div style="margin-top: 24px;">
                <h3 style="color: #a78bfa; margin-bottom: 16px; font-size: 18px;">💡 内联膨胀优化建议</h3>
                <table>
                    <tr><th>#</th><th>函数名</th><th>原始大小</th><th>内联次数</th><th>可节省</th></tr>
            """
            for i, candidate in enumerate(inline_candidates[:10], 1):
                html += f"""
                    <tr>
                        <td>{i}</td>
                        <td><code>{candidate.get('FunctionName', 'N/A')}</code></td>
                        <td>{self._format_size(candidate.get('OriginalSize', 0))}</td>
                        <td>{candidate.get('InlineCount', 0)}</td>
                        <td style="color: #10b981;">-{self._format_size(candidate.get('Savings', 0))}</td>
                    </tr>
                """
            if len(inline_candidates) > 10:
                html += f'<tr><td colspan="5" style="text-align: center; color: #64748b;">... 还有 {len(inline_candidates) - 10} 个建议</td></tr>'
            html += "</table></div>"

        dead_code_count = len(prediction.get("DeadCodeItems", []))
        if dead_code_count > 0:
            html += f"""
            <div style="margin-top: 24px; background: rgba(245, 158, 11, 0.1); padding: 16px; border-radius: 8px; border-left: 3px solid #f59e0b;">
                <strong>⚠️  发现 {dead_code_count} 个死代码函数，可节省 {self._format_size(savings)}</strong>
            </div>
            """
        else:
            html += '<div class="badge ok" style="margin-top: 24px; display: inline-block;">✓ 未发现明显的死代码</div>'

        return html

    def _render_bloat_issues(self, issues: List[Dict[str, Any]]) -> str:
        if not issues:
            return '<div class="badge ok">✓ 未检测到严重的内联代码膨胀问题</div>'

        rows = []
        for i, issue in enumerate(issues, 1):
            ratio = issue.get("BloatRatio", 0)
            badge_class = "err" if ratio >= 5.0 else "warn"
            rows.append(f"""
            <div class="issue-item">
                <div class="issue-header">
                    <span class="issue-title">{i}. {issue.get('FunctionName', 'N/A')}</span>
                    <span class="badge {badge_class}">膨胀率: {ratio:.1f}x</span>
                </div>
                <div style="color: #94a3b8; font-size: 13px; margin-top: 8px;">
                    原始大小: {self._format_size(issue.get('OriginalSize', 0))} |
                    内联次数: {issue.get('InlineCount', 0)} |
                    总大小: {self._format_size(issue.get('TotalSize', 0))}
                </div>
                <div style="margin-top: 12px;">
                    <strong style="color: #cbd5e1;">调用者:</strong>
                    <span style="color: #94a3b8;">{', '.join(issue.get('Callers', [])[:8])}</span>
                </div>
            </div>
            """)
        return "\n".join(rows)

    def _render_conflicts(self, conflicts: List[Dict[str, Any]]) -> str:
        if not conflicts:
            return '<div class="badge ok">✓ 未检测到命名空间符号冲突</div>'

        rows = []
        for i, conflict in enumerate(conflicts, 1):
            entries = conflict.get("Conflicts", [])
            detail_rows = []
            for entry in entries:
                detail_rows.append(f"""
                <div class="conflict-detail">
                    <strong style="color: #60a5fa;">{entry.get('Library', '?')}</strong>:
                    {entry.get('Symbol', '?')}
                    <span style="color: #64748b;">(0x{entry.get('Address', 0):x}, {entry.get('Binding', '?')})</span>
                </div>
                """)
            rows.append(f"""
            <div class="issue-item warning">
                <div class="issue-header">
                    <span class="issue-title" style="color: #f87171;">{i}. 符号 "{conflict.get('SymbolName', 'N/A')}" 冲突</span>
                    <span class="badge err">{len(entries)} 处冲突</span>
                </div>
                {''.join(detail_rows)}
            </div>
            """)
        return "\n".join(rows)

    def _render_functions_table(self, funcs: List[Dict[str, Any]]) -> str:
        if not funcs:
            return '<div class="badge ok">暂无函数数据</div>'

        rows = []
        for i, func in enumerate(funcs, 1):
            rows.append(f"""
            <tr>
                <td>{i}</td>
                <td><code>{func.get('Name', 'N/A')}</code></td>
                <td><code>0x{func.get('Address', 0):x}</code></td>
                <td>{self._format_size(func.get('Size', 0))}</td>
                <td><span class="badge {'warn' if func.get('IsInline', False) else 'ok'}">
                    {'内联' if func.get('IsInline', False) else '普通'}
                </span></td>
            </tr>
            """)

        return f"""
        <table>
            <tr>
                <th>#</th>
                <th>函数名</th>
                <th>地址</th>
                <th>大小</th>
                <th>类型</th>
            </tr>
            {''.join(rows)}
        </table>
        """

    @staticmethod
    def _format_size(size: int) -> str:
        if size < 1024:
            return f"{size} B"
        elif size < 1024 * 1024:
            return f"{size / 1024:.1f} KB"
        else:
            return f"{size / (1024 * 1024):.1f} MB"

    @staticmethod
    def _get_node_color(size: int) -> str:
        if size > 10000:
            return "#ef4444"
        elif size > 5000:
            return "#f59e0b"
        elif size > 1000:
            return "#8b5cf6"
        elif size > 500:
            return "#3b82f6"
        else:
            return "#10b981"
