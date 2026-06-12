package cmd

import (
	"GOPER/apperrors"
	"GOPER/utils"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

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

type SerializationType string

const (
	XML  SerializationType = "xml"
	JSON SerializationType = "json"
	TOML SerializationType = "toml"
	YAML SerializationType = "yaml"
)

var SUPPORTED_TYPES = []string{"json", "toml", "yaml", "xml"}

func ParseSerializationType(s string) (SerializationType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json", "js":
		return JSON, nil
	case "xml":
		return XML, nil
	case "toml":
		return TOML, nil
	case "yaml", "yml":
		return YAML, nil
	default:
		return "", apperrors.SerializationTypeError{Value: s, Supported: SUPPORTED_TYPES}
	}
}

func (t SerializationType) IsValid() bool {
	switch t {
	case XML, JSON, TOML, YAML:
		return true
	}
	return false
}

func (t SerializationType) String() string {
	return string(t)
}

type FilesMetaSet struct {
	LangEnabled     bool
	FileDescEnabled bool
	BinFlagEnabled  bool
	FileSize        SizeDesc
}

func setFromFlags() FilesMetaSet {
	newMeta := FilesMetaSet{}
	if allMeta {
		newMeta.BinFlagEnabled = true
		newMeta.FileDescEnabled = true
		newMeta.LangEnabled = true
	} else {
		newMeta.BinFlagEnabled = enableBinaryFlag
		newMeta.FileDescEnabled = enableFileDescription
		newMeta.LangEnabled = enableFileLang
	}
	return newMeta
}

var (

	//отображение ошибок
	verbose bool

	//пути
	ignoringDirsPaths []string
	dirsPaths         []string
	ignoringFilePaths []string
	filePaths         []string

	//вывод
	output string

	//глубина
	depth uint16

	//мета
	allMeta               bool
	enableFileLang        bool
	enableFileDescription bool
	enableBinaryFlag      bool
	enableSize            string

	//политика сборки
	collectBinaries   bool
	serializationType string

	rootCmd = &cobra.Command{
		Use:     "goper",
		Args:    cobra.ExactArgs(1),
		Short:   "goper - cat c поддержкой сериализации и метаданных",
		Long:    "goper - утилита для объединения текстовых файлов с сохранением метаданных и сериализацией на GO",
		Version: "1.0.0",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if verbose {
				fmt.Println("[VERBOSE] режим подробного вывода включен")
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Получем текущую директорию
			workDir, err := utils.GetWD()
			if err != nil {
				return errors.New("Ошибка определения рабочей директории!")
			}

			// Определяем тип операции
			switch args[0] {
			case "extract":
				panic("TODO: implement extract")
			case "archive":
				// собираем набор метаданных из флагов
				metaSet := setFromFlags()

				// Определяем сериализацию
				var selectedSerType SerializationType
				if serializationType == "" {
					selectedSerType = JSON
				} else {
					detected, err := ParseSerializationType(serializationType)
					if err != nil {
						fmt.Println(os.Stderr, err.Error())
						os.Exit(1)
					}

					selectedSerType = detected
				}

				// Нормализуем пути
				utils.NormalizePaths(workDir, &ignoringDirsPaths, &ignoringFilePaths, &dirsPaths, &filePaths)

				// Проверяем все указанные пути
				if err := utils.CheckPathes(false, ignoringDirsPaths, dirsPaths); err != nil {
					return err
				}

				if err := utils.CheckPathes(true, ignoringFilePaths, filePaths); err != nil {
					return err
				}

				//делаем из игнорируемых множества для удобства
				ignoringFilesSet := utils.IntoSet(ignoringFilePaths)
				ignoringDirsPaths := utils.IntoSet(ignoringDirsPaths)

				fmt.Println("hello from archive")
			}

			return nil
		},
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "включить режим подробного вывода")

	rootCmd.Flags().StringArrayVarP(&ignoringDirsPaths, "ignore-dirs", "id", []string{}, "Пути к директориям, которые следует игнорировать")
	rootCmd.Flags().StringArrayVarP(&dirsPaths, "start-dirs", "d", []string{}, "Пути к директориям, в которых следует производить склеивание файлов. По-умолчанию производится из директории запуска")
	rootCmd.Flags().StringArrayVarP(&ignoringFilePaths, "ignore-files", "if", []string{}, "Пути к файлам, которые следует игнорировать")
	rootCmd.Flags().StringArrayVarP(&filePaths, "files", "f", []string{}, "Пути к файлам, которые следует склеивать")

	rootCmd.Flags().StringVarP(&output, "output", "o", "", "Путь вывода итогового файла. По-умолчанию вывод происходит в stdout. Также есть алиасы для остальных потоков: stdin - \"in\", \"0\", \"stdin\"; stdout - \"out\", \"1\", \"stdout\"; stderr - \"err\", \"2\", \"stderr\"")

	rootCmd.Flags().Uint16Var(&depth, "max-depth", 0, "Максимальная глубина поиска файлов для склейки. По-умолчанию производит полный поиск")

	rootCmd.Flags().BoolVarP(&allMeta, "all-meta", "a", false, "Отображать все метаданные о файле")
	rootCmd.Flags().BoolVarP(&enableFileLang, "enable-lang", "el", false, "Отображать ЯП файла")
	rootCmd.Flags().BoolVarP(&enableFileDescription, "enable-desc", "ed", false, "Отображать пояснение по файлу")
	rootCmd.Flags().BoolVarP(&enableBinaryFlag, "enable-bin-fl", "eb", false, "Отображать, является ли файл бинарным")
	rootCmd.Flags().StringVarP(&enableSize, "enable-size", "s", "-", "Отображать размер файла. Поддерживает расширения: b(байты), kb(килобайты), mb(мегабайты), gb(гигабайты). Регистр не важен, если флаг указан, но без расширения, используются байты")

	rootCmd.ValidArgs = []string{"extract", "archive"}
}
