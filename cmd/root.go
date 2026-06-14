package cmd

import (
	"GOPER/filesystem"
	"GOPER/types"
	"GOPER/utils"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func SetFromFlags() types.FilesMetaSet {
	newMeta := types.FilesMetaSet{}
	if allMeta {
		newMeta.BinFlagEnabled = true
		newMeta.FileDescEnabled = true
		newMeta.LangEnabled = true
		newMeta.FileCategoryEnabled = true
	} else {
		newMeta.BinFlagEnabled = enableBinaryFlag
		newMeta.FileDescEnabled = enableFileDescription
		newMeta.LangEnabled = enableFileLang
		newMeta.FileCategoryEnabled = enableCategory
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
	depth int

	//мета
	allMeta               bool
	enableFileLang        bool
	enableFileDescription bool
	enableBinaryFlag      bool
	enableSize            string
	enableCategory        bool

	//политика сборки
	collectBinaries   bool
	serializationType string

	rootCmd = &cobra.Command{
		Use: "goper",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && len(filePaths) == 0 && len(dirsPaths) == 0 {
				return errors.New("Требуется хотя бы один входной файл/папка")
			}
			return nil
		},
		Short: "goper - cat c поддержкой сериализации и метаданных",
		Long: `goper — современный cat с поддержкой метаданных и разных форматов вывода.

Поддерживает два режима работы:

  1. Простой (cat-like):
     goper file1.txt file2.go result.txt
     goper *.go output.json

  2. Расширенный (с флагами):
     goper archive -d src -o result.yaml --all-meta
     goper -f main.go -f utils.go -o archive.json`,
		Version: "1.0.0",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if verbose {
				fmt.Println("[VERBOSE] режим подробного вывода включен")
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Получем текущую директорию
			workDir, err := filesystem.GetWD()
			if err != nil {
				return errors.New("Ошибка определения рабочей директории!")
			}

			var targetOutput types.OutputTarget
			var targetFilesMetas []types.FileNode
			var targetSerealization types.SerializationType
			var metaSet types.FilesMetaSet

			// собираем набор метаданных из флагов
			metaSet = SetFromFlags()

			// Нормализуем пути
			filesystem.NormalizePaths(workDir, &ignoringDirsPaths, &ignoringFilePaths, &dirsPaths, &filePaths)

			// Проверяем все указанные пути
			if err := filesystem.CheckPathes(false, ignoringDirsPaths, dirsPaths); err != nil {
				return err
			}

			if err := filesystem.CheckPathes(true, ignoringFilePaths, filePaths); err != nil {
				return err
			}

			// Определяем сериализацию
			if serializationType == "" {
				targetSerealization = types.JSON
			} else {
				detected, err := types.ParseSerializationType(serializationType)
				if err != nil {
					fmt.Println(os.Stderr, err.Error())
					os.Exit(1)
				}

				targetSerealization = detected
			}
			// сat-like режим
			if len(dirsPaths) == 0 && len(filePaths) == 0 {
				if len(args) == 1 {
					// он априори вернет stdout, ошибки быть не может
					targetOutput, _ = types.SelectOutput(workDir, "")
				} else {
					tOut, err := types.SelectOutput(workDir, args[len(args)-1])
					if err != nil {
						return err
					}
					targetOutput = tOut
				}

				filePaths = append(filePaths, args[:len(args)-1]...)
				filesystem.NormalizePaths(workDir, &filePaths)
				collected, err := filesystem.CollectTargetFilesMeta(metaSet, context.Background(), filePaths...)

				if err != nil {
					return err
				}

				targetFilesMetas = append(targetFilesMetas, collected...)
			} else {
				// Определяем тип операции
				switch args[0] {
				case "extract":
					panic("TODO: implement extract")
				case "archive":
					//делаем из игнорируемых множества для удобства
					ignoringFilesSet := utils.IntoSet(ignoringFilePaths)
					ignoringDirsPaths := utils.IntoSet(ignoringDirsPaths)

					collected, err := filesystem.GracefullyCollectMeta(metaSet, &ignoringFilesSet, &ignoringDirsPaths, &dirsPaths, &filePaths, depth)
					if err != nil {
						return err
					}

					targetFilesMetas = append(targetFilesMetas, collected...)

					//	fmt.Println("hello from archive")
				}
			}

			// === Сборка архива ===
			archive, err := filesystem.BuildArchive(targetFilesMetas, context.Background())
			if err != nil {
				return err
			}

			// === Запись ===
			if targetOutput.Writer == nil {
				// Определяем вывод, если ещё не определили
				tOut, err := types.SelectOutput(workDir, output)
				if err != nil {
					return err
				}
				targetOutput = tOut
			}

			if err := filesystem.WriteArchive(archive, targetOutput, targetSerealization); err != nil {
				return fmt.Errorf("failed to write output: %w", err)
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
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "включить подробный вывод")

	// Пути
	rootCmd.Flags().StringArrayVarP(&ignoringDirsPaths, "ignore-dirs", "I", []string{}, "директории, которые нужно игнорировать")
	rootCmd.Flags().StringArrayVarP(&dirsPaths, "start-dirs", "d", []string{}, "директории для обработки (по умолчанию — текущая)")
	rootCmd.Flags().StringArrayVarP(&ignoringFilePaths, "ignore-files", "F", []string{}, "файлы, которые нужно игнорировать")
	rootCmd.Flags().StringArrayVarP(&filePaths, "files", "f", []string{}, "конкретные файлы для обработки")

	// Вывод
	rootCmd.Flags().StringVarP(&output, "output", "o", "", "путь для сохранения результата (по умолчанию — stdout)")

	// Глубина
	rootCmd.Flags().IntVarP(&depth, "max-depth", "D", -1, "максимальная глубина рекурсии (-1 = без ограничений)")

	// Метаданные
	rootCmd.Flags().BoolVarP(&allMeta, "all-meta", "a", false, "включить все доступные метаданные")
	rootCmd.Flags().BoolVarP(&enableFileLang, "enable-lang", "l", false, "добавлять язык файла")
	rootCmd.Flags().BoolVarP(&enableFileDescription, "enable-desc", "e", false, "добавлять описание типа файла")
	rootCmd.Flags().BoolVarP(&enableBinaryFlag, "enable-bin", "b", false, "добавлять признак бинарного файла")
	rootCmd.Flags().StringVarP(&enableSize, "enable-size", "s", "-", "добавлять размер файла (b/kb/mb/gb)")
	rootCmd.Flags().BoolVarP(&enableCategory, "enable-category", "c", false, "добавлять категорию файла")

	// Сериализация
	rootCmd.Flags().StringVarP(&serializationType, "format", "t", "json", "формат вывода (json|yaml|toml|xml)")

	rootCmd.ValidArgs = []string{"archive", "extract"}
}
