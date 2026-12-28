// Package embedding 按批调用本地日语模型，批次结束后释放模型占用的内存。
package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Encoder 使用项目独立环境中的解释器执行向量推理。
type Encoder struct{}

// Encode 只向本地进程传入文本，返回顺序与输入一致。
func (Encoder) Encode(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	python := filepath.Join(".local", "embedding-env", "bin", "python")
	if runtime.GOOS == "windows" {
		python = filepath.Join(".local", "embedding-env", "Scripts", "python.exe")
	}
	if _, err := os.Stat(python); err != nil {
		return nil, fmt.Errorf("请先按 README 安装标签向量依赖: %w", err)
	}
	input, err := json.Marshal(texts)
	if err != nil {
		return nil, fmt.Errorf("encode label input: %w", err)
	}
	cmd := exec.CommandContext(ctx, python, "-I", "-X", "utf8", filepath.Join("tools", "embedding", "encode.py"))
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("compute genre vectors: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var vectors [][]float64
	if err := json.Unmarshal(out, &vectors); err != nil {
		return nil, fmt.Errorf("decode genre vectors: %w", err)
	}
	return vectors, nil
}
