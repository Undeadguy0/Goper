package apperrors

import "fmt"

type SerializationTypeError struct {
	Value     string
	Supported []string
}

func (e SerializationTypeError) Error() string {
	return fmt.Sprintf("неопознанный тип сериализации %q, поддерживается: %v", e.Value, e.Supported)
}

type EntryType string

const (
	FILE EntryType = "файл"
	DIR  EntryType = "директории"
)

type EntryNotExistsError struct {
	Path string
	Type EntryType
}

func (e EntryNotExistsError) Error() string {
	return fmt.Sprintf("такого пути к %q не существует: %q", e.Type, e.Path)
}

type WrongEntryType struct {
	Path string
	Type EntryType
}

func (e WrongEntryType) Error() string {
	return fmt.Sprintf("неверный тип элемента ФС по пути %q, ожидался/лась %q", e.Path, e.Type)
}

type FSEntryOpeningError struct {
	Path string
}

func (e FSEntryOpeningError) Error() string {
	return fmt.Sprintf("Ошбибка открытия/получения метаданных элемента ФС %q", e.Path)
}
