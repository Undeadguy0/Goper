package filesystem

import (
	"GOPER/apperrors"
	fileutils "GOPER/file_utils"
	"GOPER/types"
	"GOPER/utils"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

func GetWD() (string, error) {
	return os.Getwd()
}

// CheckWritePointFree проверяет, можно ли создать/записать файл по указанному пути.
// Возвращает nil, если путь свободен для записи.
func CheckWritePointFree(path string) error {
	if path == "" {
		return apperrors.FSEntryCheckError{
			Path: path,
			Type: apperrors.INVALID_PATH,
		}
	}

	dir := filepath.Dir(path)

	// Проверяем, существует ли родительская директория
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return apperrors.FSEntryCheckError{
				Path: dir,
				Type: apperrors.PARENT_DIR_NOT_EXISTS,
			}
		}
		if os.IsPermission(err) {
			return apperrors.FSEntryCheckError{
				Path: dir,
				Type: apperrors.NO_PERMISSIONS,
			}
		}
		return fmt.Errorf("cannot access parent directory %s: %w", dir, err)
	}

	// Проверяем сам файл
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil // путь свободен — можно создавать
		}
		if os.IsPermission(err) {
			return apperrors.FSEntryCheckError{
				Path: path,
				Type: apperrors.NO_PERMISSIONS,
			}
		}
		return fmt.Errorf("cannot check path %s: %w", path, err)
	}

	// Файл уже существует
	return apperrors.FSEntryCheckError{
		Path: path,
		Type: apperrors.PATH_ALREADY_IN_USE,
	}
}

// Функция нормализации путей (делает их абсолютными по необходимости)
func NormalizePaths(wd string, pathesBanches ...*[]string) {
	for _, banch := range pathesBanches {
		if banch == nil {
			continue
		}

		for idx, path := range *banch {
			if !filepath.IsAbs(path) {
				(*banch)[idx] = filepath.Join(wd, path)
			}
		}
	}
}

// Проверяет пути (абсолютные) на существование + их тип
func CheckPathes(isFile bool, pathes ...[]string) error {
	for _, banch := range pathes {
		for _, path := range banch {
			stats, err := os.Stat(path)
			if err != nil {
				if isFile {
					return apperrors.EntryNotExistsError{Type: apperrors.FILE, Path: path}
				} else {
					return apperrors.EntryNotExistsError{Type: apperrors.DIR, Path: path}
				}
			}

			if stats.IsDir() && isFile {
				return apperrors.WrongEntryType{Type: apperrors.FILE, Path: path}
			} else if !(stats.IsDir() || isFile) {
				return apperrors.WrongEntryType{Type: apperrors.DIR, Path: path}
			}
		}
	}
	return nil
}

// CollectFilesMeta обходит директорию (с учётом глубины) и собирает метаданные файлов
func CollectFilesMeta(
	rules types.FilesMetaSet,
	currentDirectory string,
	ignoringFiles, ignoringDirs *utils.PathSet,
	ctx context.Context,
	maxDepth int, // -1 = без ограничения
) ([]types.FileNode, error) {

	var files []types.FileNode
	var mu sync.Mutex

	g, ctx := errgroup.WithContext(ctx)

	err := filepath.WalkDir(currentDirectory, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Проверка отмены
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		relPath, _ := filepath.Rel(currentDirectory, path)

		if d.IsDir() {
			// Игнорируем директорию
			if ignoringDirs != nil {
				if _, ok := (*ignoringDirs)[path]; ok {
					return filepath.SkipDir
				}
				if _, ok := (*ignoringDirs)[relPath]; ok {
					return filepath.SkipDir
				}
			}

			// Проверка глубины
			currentDepth := strings.Count(relPath, string(filepath.Separator)) + 1
			if maxDepth >= 0 && currentDepth > maxDepth {
				return filepath.SkipDir
			}

			return nil
		}

		// Это файл
		if ignoringFiles != nil {
			if _, ok := (*ignoringFiles)[path]; ok {
				return nil
			}
			if _, ok := (*ignoringFiles)[relPath]; ok {
				return nil
			}
		}

		// Запускаем обработку файла
		g.Go(func() error {
			node, err := fileutils.CollectMeta(path, rules, ctx)
			if err != nil {
				return err
			}
			if node != nil {
				mu.Lock()
				files = append(files, *node)
				mu.Unlock()
			}
			return nil
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Ждём завершения всех горутин
	if err := g.Wait(); err != nil {
		return nil, err
	}

	return files, nil
}

// CollectTargetFilesMeta собирает метаданные для списка файлов (параллельно)
func CollectTargetFilesMeta(
	rules types.FilesMetaSet,
	ctx context.Context,
	files ...string,
) ([]types.FileNode, error) {

	if len(files) == 0 {
		return nil, nil
	}

	metas := make([]types.FileNode, 0, len(files))
	var mu sync.Mutex

	g, ctx := errgroup.WithContext(ctx)

	for _, path := range files {
		p := path
		g.Go(func() error {
			node, err := fileutils.CollectMeta(p, rules, ctx)
			if err != nil {
				return err
			}
			if node != nil {
				mu.Lock()
				metas = append(metas, *node)
				mu.Unlock()
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return metas, nil
}

// GracefullyCollectMeta собирает метаданные из файлов и директорий с поддержкой параллелизма
func GracefullyCollectMeta(
	rules types.FilesMetaSet,
	ignoringFiles, ignoringDirs *utils.PathSet,
	targetDirs, targetFiles *[]string,
	maxDepth int,
) ([]types.FileNode, error) {

	if (targetDirs == nil || len(*targetDirs) == 0) &&
		(targetFiles == nil || len(*targetFiles) == 0) {
		return nil, nil
	}

	var files []types.FileNode
	var mu sync.Mutex

	g, ctx := errgroup.WithContext(context.Background())

	// Собираем конкретные файлы
	if targetFiles != nil && len(*targetFiles) > 0 {
		g.Go(func() error {
			res, err := CollectTargetFilesMeta(rules, ctx, *targetFiles...)
			if err != nil {
				return err
			}
			if len(res) > 0 {
				mu.Lock()
				files = append(files, res...)
				mu.Unlock()
			}
			return nil
		})
	}

	// Собираем из директорий
	if targetDirs != nil {
		for _, dir := range *targetDirs {
			p := dir
			g.Go(func() error {
				res, err := CollectFilesMeta(rules, p, ignoringFiles, ignoringDirs, ctx, maxDepth)
				if err != nil {
					return err
				}
				if len(res) > 0 {
					mu.Lock()
					files = append(files, res...)
					mu.Unlock()
				}
				return nil
			})
		}
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return files, nil
}
