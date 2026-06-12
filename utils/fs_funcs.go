package utils

import (
	"GOPER/apperrors"
	"os"
	"path/filepath"
)

func GetWD() (string, error) {
	return os.Getwd()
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
