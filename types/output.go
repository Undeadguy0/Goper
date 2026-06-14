package types

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type OutputTarget struct {
	Writer io.Writer
	Name   string // для логов/сообщений
}

func SelectOutput(wd, outputPath string) (OutputTarget, error) {
	switch strings.ToLower(strings.TrimSpace(outputPath)) {
	case "", "1", "stdout", "out", "o":
		return OutputTarget{
			Writer: os.Stdout,
			Name:   "stdout",
		}, nil

	case "2", "stderr", "err", "e":
		return OutputTarget{
			Writer: os.Stderr,
			Name:   "stderr",
		}, nil

	case "stdin", "i":
		return OutputTarget{
			Writer: os.Stdin,
			Name:   "stdin",
		}, nil

	default:
		// считаем, что это путь к файлу
		if !filepath.IsAbs(outputPath) {
			outputPath = filepath.Join(wd, outputPath)
		}
		f, err := os.Create(outputPath)
		if err != nil {
			return OutputTarget{}, fmt.Errorf("не получается создать файл для вывода %s: %w", outputPath, err)
		}
		return OutputTarget{
			Writer: f,
			Name:   outputPath,
		}, nil
	}
}
