import json
import os
import tempfile
import pytest

from binaryguard_renderer.rich_cli import RichCLI
from binaryguard_renderer.html_exporter import HTMLExporter


@pytest.fixture
def sample_report():
    return {
        "binary_path": "/test/binary",
        "binary_info": {
            "format": "elf",
            "architecture": "x86_64",
            "bits": 64,
            "entry_point": 0x400000,
            "symbols": [{"Name": "func1", "Kind": "function", "Size": 100}],
            "sections": [],
            "dynamic_libraries": [],
        },
        "analysis": {
            "TotalFunctions": 1,
            "TotalSize": 100,
            "InlineBloatIssues": [],
            "NamespaceConflicts": [],
            "UndefinedSymbols": [],
            "CallDepthHistogram": {"1": 1},
        },
        "largest_functions": [
            {"Name": "func1", "Address": 0x400000, "Size": 100, "IsInline": False}
        ],
    }


def test_html_exporter_export(sample_report):
    with tempfile.TemporaryDirectory() as tmpdir:
        exporter = HTMLExporter(output_dir=tmpdir)
        filepath = exporter.export(sample_report)

        assert os.path.exists(filepath)
        assert filepath.endswith(".html")

        with open(filepath, "r", encoding="utf-8") as f:
            content = f.read()

        assert "BinaryGuard" in content
        assert "func1" in content
        assert "x86_64" in content


def test_html_exporter_graph_only(sample_report):
    with tempfile.TemporaryDirectory() as tmpdir:
        exporter = HTMLExporter(output_dir=tmpdir)
        filepath = exporter.export_graph_only(sample_report)

        assert os.path.exists(filepath)
        assert "graph" in filepath


def test_format_size():
    assert HTMLExporter._format_size(500) == "500 B"
    assert HTMLExporter._format_size(2048) == "2.0 KB"
    assert HTMLExporter._format_size(2 * 1024 * 1024) == "2.0 MB"


def test_get_node_color():
    assert HTMLExporter._get_node_color(20000) == "#ef4444"
    assert HTMLExporter._get_node_color(7000) == "#f59e0b"
    assert HTMLExporter._get_node_color(100) == "#10b981"
