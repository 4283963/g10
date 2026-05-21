package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/binaryguard/dependency-analyzer/internal/graph"
	"github.com/binaryguard/dependency-analyzer/internal/types"
)

const (
	ExtractorTimeout       = 600 * time.Second
	MaxOutputSize          = 512 * 1024 * 1024
	MaxConcurrentExtractors = 4
)

var (
	activeExtractors int32
	extractorMutex   sync.Mutex
)

type ExtractorClient struct {
	extractorPath string
}

func NewExtractorClient() *ExtractorClient {
	return &ExtractorClient{
		extractorPath: findExtractorBinary(),
	}
}

func findExtractorBinary() string {
	candidates := []string{
		"../build/binary-extractor",
		"./build/binary-extractor",
		"./binary-extractor/target/release/binary-extractor",
		"../binary-extractor/target/release/binary-extractor",
	}
	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			if _, err := exec.LookPath(abs); err == nil {
				return abs
			}
		}
	}
	return "binary-extractor"
}

func (c *ExtractorClient) Extract(binaryPath string) (*types.BinaryInfo, error) {
	extractorMutex.Lock()
	if activeExtractors >= MaxConcurrentExtractors {
		extractorMutex.Unlock()
		return nil, fmt.Errorf("too many concurrent extractors (max: %d)", MaxConcurrentExtractors)
	}
	activeExtractors++
	extractorMutex.Unlock()

	defer func() {
		extractorMutex.Lock()
		activeExtractors--
		extractorMutex.Unlock()
		runtime.GC()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), ExtractorTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.extractorPath, "extract", binaryPath, "--dwarf", "--json")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		stdout.Close()
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		stdout.Close()
		stderr.Close()
		return nil, fmt.Errorf("failed to start extractor: %w", err)
	}

	var output []byte
	var errBytes []byte
	var readErr error
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		defer stdout.Close()
		limitedReader := io.LimitReader(stdout, MaxOutputSize)
		output, readErr = io.ReadAll(limitedReader)
	}()

	go func() {
		defer wg.Done()
		defer stderr.Close()
		limitedReader := io.LimitReader(stderr, 64*1024)
		errBytes, _ = io.ReadAll(limitedReader)
	}()

	readDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(readDone)
	}()

	select {
	case <-readDone:
	case <-ctx.Done():
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil, fmt.Errorf("extractor timed out after %v: %s", ExtractorTimeout, string(errBytes))
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	select {
	case err := <-waitDone:
		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return nil, fmt.Errorf("extractor timed out after %v: %s", ExtractorTimeout, string(errBytes))
			}
			if exitErr, ok := err.(*exec.ExitError); ok {
				return nil, fmt.Errorf("extractor exited with code %d: %s",
					exitErr.ExitCode(), string(errBytes))
			}
			return nil, fmt.Errorf("extractor failed: %w, stderr: %s", err, string(errBytes))
		}
	case <-time.After(10 * time.Second):
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil, fmt.Errorf("extractor process did not exit gracefully: %s", string(errBytes))
	}

	if readErr != nil {
		return nil, fmt.Errorf("failed to read extractor output: %w", readErr)
	}

	if len(output) == 0 {
		return nil, fmt.Errorf("extractor produced no output: %s", string(errBytes))
	}

	var info types.BinaryInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return nil, fmt.Errorf("failed to parse extractor output: %w (first 500 bytes: %s)",
			err, truncateString(string(output), 500))
	}

	return &info, nil
}

func (c *ExtractorClient) BuildGraph(info *types.BinaryInfo) *graph.DependencyGraph {
	g := graph.NewDependencyGraph()

	for _, sym := range info.Symbols {
		g.AddSymbol(sym)
	}

	return g
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func init() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	syscall.Umask(0022)
}

var _ = os.Environ
