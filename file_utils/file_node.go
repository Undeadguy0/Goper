package fileutils

import (
	"GOPER/apperrors"
	"GOPER/cmd"
	"GOPER/utils"
	"errors"
	"path/filepath"
)

type FileNode struct {
	Name                string
	Path                string
	FileTypeDescription *string
	FileLang            *string
	IsBinary            *bool
	Size                *float64
	SideDesc            *string
}

func WithRules(metaRules cmd.FilesMetaSet, fullPath string, meta FileInfo, fileSize float64) (*FileNode, error) {
	name := filepath.Base(fullPath)
	if name == "." {
		return nil, errors.New("Пустой путь!")
	}
	newNode := FileNode{Name: name, Path: fullPath}

	if metaRules.BinFlagEnabled {
		newNode.IsBinary = &meta.IsBinary
	}

	switch metaRules.FileSize {
	case cmd.Undefined:
		return nil, apperrors.WrongFileSizeDivisorEnum
	case cmd.Unset:
		newNode.Size = nil
	default:
		newNode.Size = utils.Ptr(fileSize / float64(metaRules.FileSize))
	}

	if metaRules.FileDescEnabled {
		newNode.FileTypeDescription = &meta.Description
	}

	if metaRules.LangEnabled {
		newNode.FileLang = &meta.Language
	}

	return &newNode, nil
}
