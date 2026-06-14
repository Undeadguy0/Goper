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
	return fmt.Sprintf("Ошибка открытия/получения метаданных элемента ФС %q", e.Path)
}

type FSEntryCheckType int

const (
	PATH_ALREADY_IN_USE FSEntryCheckType = iota
	PARENT_DIR_NOT_EXISTS
	NO_PERMISSIONS
	INVALID_PATH
)

type FSEntryCheckError struct {
	Path string
	Type FSEntryCheckType
}

func (e FSEntryCheckError) Error() string {
	switch e.Type {
	case PARENT_DIR_NOT_EXISTS:
		return fmt.Sprintf("Ошибка, родительская директория %q в пути записи не существует", e.Path)
	case PATH_ALREADY_IN_USE:
		return fmt.Sprintf("Ошибка, путь %q уже занят", e.Path)
	case NO_PERMISSIONS:
		return fmt.Sprintf("Ошибка, недостаточно прав для проверки/записи в папку %q", e.Path)
	case INVALID_PATH:
		return fmt.Sprintf("Ошибка, невалидный путь записи '%q'", e.Path)
	}

	return ""
}
