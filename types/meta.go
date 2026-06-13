package types

import "strings"

type SizeDesc float64 // делитель

const (
	_     SizeDesc = iota
	Bytes SizeDesc = 1 << (10 * (iota - 1))
	KBytes
	MBytes
	GBytes

	Undefined SizeDesc = -1
	Unset     SizeDesc = 0
)

func (sd SizeDesc) String() string {
	switch sd {
	case Bytes:
		return "b"
	case KBytes:
		return "kb"
	case MBytes:
		return "mb"
	case GBytes:
		return "gb"
	default:
		return "uknown"
	}
}

func FromStr(s string) SizeDesc {
	switch strings.ToLower(s) {
	case "b":
		return Bytes
	case "kb":
		return KBytes
	case "mb":
		return MBytes
	case "gb":
		return GBytes
	default:
		return Undefined
	}
}

type FilesMetaSet struct {
	LangEnabled         bool
	FileDescEnabled     bool
	BinFlagEnabled      bool
	FileCategoryEnabled bool
	FileSize            SizeDesc
}
