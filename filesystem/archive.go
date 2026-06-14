package filesystem

import (
	"GOPER/types"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
)

// BuildArchive собирает содержимое файлов
func BuildArchive(nodes []types.FileNode, ctx context.Context) (*types.Archive, error) {
	archive := &types.Archive{
		Files: make([]types.FileContent, 0, len(nodes)),
	}

	g, ctx := errgroup.WithContext(ctx)

	for _, node := range nodes {
		n := node
		g.Go(func() error {
			content, err := readFileContent(n.Path, ctx)
			if err != nil {
				return fmt.Errorf("failed to read %s: %w", n.Path, err)
			}

			archive.Files = append(archive.Files, types.FileContent{
				Meta:    n,
				Content: content,
			})
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return archive, nil
}

func readFileContent(path string, ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteArchive записывает архив в нужный формат и место
func WriteArchive(archive *types.Archive, target types.OutputTarget, format types.SerializationType) error {
	var data []byte
	var err error

	switch format {
	case types.JSON:
		data, err = json.MarshalIndent(archive, "", "  ")
	case types.YAML:
		data, err = yaml.Marshal(archive)
	case types.TOML:
		data, err = toml.Marshal(archive)
	case types.XML:
		data, err = xml.MarshalIndent(archive, "", "  ")
		if err == nil {
			data = append([]byte(xml.Header), data...)
		}
	default:
		return fmt.Errorf("unsupported serialization type: %s", format)
	}

	if err != nil {
		return fmt.Errorf("failed to marshal archive: %w", err)
	}

	_, err = target.Writer.Write(data)
	return err
}
