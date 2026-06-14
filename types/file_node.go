package types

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
