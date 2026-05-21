import argparse
import json
import sys
from pathlib import Path

from .rich_cli import RichCLI
from .html_exporter import HTMLExporter


def render_report(report_data: dict, output_format: str = "cli", output_dir: str = ".") -> None:
    if output_format == "cli":
        cli = RichCLI()
        cli.render(report_data)
    elif output_format == "json":
        print(json.dumps(report_data, indent=2, ensure_ascii=False))
    elif output_format == "html":
        exporter = HTMLExporter(output_dir)
        filepath = exporter.export(report_data)
        print(f"✓ HTML 报告已生成: {filepath}")
    elif output_format == "graph":
        exporter = HTMLExporter(output_dir)
        filepath = exporter.export_graph_only(report_data)
        print(f"✓ 交互式依赖图已生成: {filepath}")
    else:
        print(f"错误: 不支持的输出格式 '{output_format}'", file=sys.stderr)
        sys.exit(1)


def main() -> None:
    parser = argparse.ArgumentParser(
        prog="binaryguard-render",
        description="BinaryGuard 报告渲染器 - 富文本终端输出和 HTML 可视化"
    )
    parser.add_argument(
        "input",
        type=str,
        nargs="?",
        help="分析结果 JSON 文件路径，如未指定则从标准输入读取"
    )
    parser.add_argument(
        "-f", "--format",
        type=str,
        default="cli",
        choices=["cli", "json", "html", "graph"],
        help="输出格式 (默认: cli)"
    )
    parser.add_argument(
        "-o", "--output-dir",
        type=str,
        default=".",
        help="HTML/Graph 输出目录 (默认: 当前目录)"
    )
    parser.add_argument(
        "--version",
        action="version",
        version="binaryguard-render 0.1.0"
    )

    args = parser.parse_args()

    if args.input:
        input_path = Path(args.input)
        if not input_path.exists():
            print(f"错误: 文件不存在: {args.input}", file=sys.stderr)
            sys.exit(1)
        with open(input_path, "r", encoding="utf-8") as f:
            report_data = json.load(f)
    else:
        if sys.stdin.isatty():
            parser.print_help()
            sys.exit(1)
        report_data = json.load(sys.stdin)

    render_report(report_data, args.format, args.output_dir)


if __name__ == "__main__":
    main()
