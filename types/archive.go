package types

type FileContent struct {
	Meta    FileNode `json:"meta" yaml:"meta" toml:"meta" xml:"meta"`
	Content string   `json:"content" yaml:"content" toml:"content" xml:",chardata"`
}

type Archive struct {
	Files []FileContent `json:"files" yaml:"files" toml:"files" xml:"files"`
}
