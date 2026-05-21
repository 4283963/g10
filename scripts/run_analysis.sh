#!/usr/bin/env bash
set -euo pipefail

BINARY="${1:-}"
FORMAT="${2:-cli}"
TIMEOUT_SECONDS="${3:-900}"

cleanup() {
    local exit_code=$?
    echo ""
    if [ $exit_code -ne 0 ]; then
        echo "⚠️  分析异常退出 (代码: $exit_code)"
    fi
    if [ -n "${TMP_DIR:-}" ] && [ -d "$TMP_DIR" ]; then
        rm -rf "$TMP_DIR"
    fi
    exit $exit_code
}

trap cleanup EXIT INT TERM

if [ -z "$BINARY" ]; then
    echo "用法: $0 <binary_path> [format] [timeout_seconds]"
    echo "  format: cli, json, html, graph (默认: cli)"
    echo "  timeout_seconds: 超时时间秒数 (默认: 900)"
    exit 1
fi

if [ ! -f "$BINARY" ]; then
    echo "错误: 二进制文件不存在: $BINARY"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ ! -f "$PROJECT_ROOT/build/binaryguard" ]; then
    echo "正在构建项目..."
    cd "$PROJECT_ROOT" && make build
fi

TMP_DIR=$(mktemp -d -t binaryguard-XXXXXX)
echo "临时目录: $TMP_DIR"

echo "正在分析二进制文件: $BINARY (超时: ${TIMEOUT_SECONDS}s)"
cd "$PROJECT_ROOT"

case "$FORMAT" in
    cli|json)
        timeout "$TIMEOUT_SECONDS" ./build/binaryguard analyze --format "$FORMAT" "$BINARY"
        ;;
    html)
        mkdir -p ./reports
        timeout "$TIMEOUT_SECONDS" ./build/binaryguard analyze --format json "$BINARY" | \
            binaryguard-render --format html --output-dir ./reports
        ;;
    graph)
        mkdir -p ./reports
        timeout "$TIMEOUT_SECONDS" ./build/binaryguard analyze --format json "$BINARY" | \
            binaryguard-render --format graph --output-dir ./reports
        ;;
    *)
        echo "错误: 不支持的格式: $FORMAT"
        exit 1
        ;;
esac

echo "✓ 分析完成"
