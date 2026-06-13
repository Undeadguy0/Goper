package fileutils

import (
	"GOPER/apperrors"
	"GOPER/types"
	"GOPER/utils"
	"context"
	"math"
	"os"
	"path/filepath"
)

type FileNode struct {
	Name                string
	Path                string
	Category            *string
	FileTypeDescription *string
	FileLang            *string
	IsBinary            *bool
	Size                *float64
	SideDesc            *string
}

func CollectMeta(path string, rules types.FilesMetaSet, context context.Context) (*FileNode, error) {
	select {
	case <-context.Done():
		return nil, nil
	default:
		newNode := FileNode{Path: path, Name: filepath.Base(path)}
		meta, osErr := os.Stat(path)
		if osErr != nil {
			return nil, apperrors.FSEntryOpeningError{Path: path}
		}

		switch rules.FileSize {
		case types.Unset: // просто пропускаем, пусть остается nil
		case types.Undefined:
			return nil, apperrors.WrongFileSizeDivisorEnum
		default:
			newNode.Size = utils.Ptr(math.Round(float64(meta.Size()) / float64(rules.FileSize)))
			newNode.SideDesc = utils.Ptr(rules.FileSize.String())
		}

		// учитывая специфику применения, тут не может пустой вводный путь
		info, _ := GetFileInfoForPath(path)

		if rules.BinFlagEnabled {
			newNode.IsBinary = &info.IsBinary
		}

		if rules.FileDescEnabled {
			newNode.FileTypeDescription = &info.Description
		}

		if rules.LangEnabled {
			newNode.FileLang = &info.Language
		}

		if rules.FileCategoryEnabled {
			newNode.Category = &info.Category
		}

		return &newNode, nil
	}
}
