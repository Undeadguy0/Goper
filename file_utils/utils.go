package fileutils

import (
	"path/filepath"
	"strings"
)

type FileInfo struct {
	Description string
	Language    string
	Category    string // "code" | "conf" | "doc" | "data" | "other"
	IsBinary    bool
}

// extToInfo — основная карта расширение → информация.
// Ключи в нижнем регистре и с ведущей точкой.
var extToInfo = map[string]FileInfo{
	// === Языки программирования (code) ===
	".go":    {Description: "Go source file", Language: "Go", Category: "code"},
	".rs":    {Description: "Rust source file", Language: "Rust", Category: "code"},
	".java":  {Description: "Java source file", Language: "Java", Category: "code"},
	".kt":    {Description: "Kotlin source file", Language: "Kotlin", Category: "code"},
	".kts":   {Description: "Kotlin script", Language: "Kotlin", Category: "code"},
	".scala": {Description: "Scala source file", Language: "Scala", Category: "code"},
	".js":    {Description: "JavaScript source", Language: "JavaScript", Category: "code"},
	".jsx":   {Description: "React JSX source", Language: "JavaScript", Category: "code"},
	".ts":    {Description: "TypeScript source", Language: "TypeScript", Category: "code"},
	".tsx":   {Description: "React TSX source", Language: "TypeScript", Category: "code"},
	".mjs":   {Description: "JavaScript ES module", Language: "JavaScript", Category: "code"},
	".cjs":   {Description: "JavaScript CommonJS module", Language: "JavaScript", Category: "code"},
	".py":    {Description: "Python source file", Language: "Python", Category: "code"},
	".pyi":   {Description: "Python type stub", Language: "Python", Category: "code"},
	".rb":    {Description: "Ruby source file", Language: "Ruby", Category: "code"},
	".php":   {Description: "PHP source file", Language: "PHP", Category: "code"},
	".swift": {Description: "Swift source file", Language: "Swift", Category: "code"},
	".c":     {Description: "C source file", Language: "C", Category: "code"},
	".h":     {Description: "C/C++ header", Language: "C", Category: "code"},
	".cpp":   {Description: "C++ source file", Language: "C++", Category: "code"},
	".cc":    {Description: "C++ source file", Language: "C++", Category: "code"},
	".cxx":   {Description: "C++ source file", Language: "C++", Category: "code"},
	".hpp":   {Description: "C++ header", Language: "C++", Category: "code"},
	".hh":    {Description: "C++ header", Language: "C++", Category: "code"},
	".cs":    {Description: "C# source file", Language: "C#", Category: "code"},
	".fs":    {Description: "F# source file", Language: "F#", Category: "code"},
	".fsx":   {Description: "F# script", Language: "F#", Category: "code"},
	".vb":    {Description: "Visual Basic source", Language: "VB.NET", Category: "code"},
	".dart":  {Description: "Dart source file", Language: "Dart", Category: "code"},
	".lua":   {Description: "Lua source file", Language: "Lua", Category: "code"},
	".r":     {Description: "R source file", Language: "R", Category: "code"},
	".jl":    {Description: "Julia source file", Language: "Julia", Category: "code"},
	".hs":    {Description: "Haskell source file", Language: "Haskell", Category: "code"},
	".ex":    {Description: "Elixir source file", Language: "Elixir", Category: "code"},
	".exs":   {Description: "Elixir script", Language: "Elixir", Category: "code"},
	".erl":   {Description: "Erlang source file", Language: "Erlang", Category: "code"},
	".hrl":   {Description: "Erlang header", Language: "Erlang", Category: "code"},
	".clj":   {Description: "Clojure source file", Language: "Clojure", Category: "code"},
	".cljs":  {Description: "ClojureScript source", Language: "ClojureScript", Category: "code"},
	".elm":   {Description: "Elm source file", Language: "Elm", Category: "code"},
	".nim":   {Description: "Nim source file", Language: "Nim", Category: "code"},
	".zig":   {Description: "Zig source file", Language: "Zig", Category: "code"},
	".v":     {Description: "V source file", Language: "V", Category: "code"},
	".odin":  {Description: "Odin source file", Language: "Odin", Category: "code"},
	".cr":    {Description: "Crystal source file", Language: "Crystal", Category: "code"},
	".d":     {Description: "D source file", Language: "D", Category: "code"},

	// === Веб / UI (code) ===
	".html":   {Description: "HTML document", Language: "HTML", Category: "code"},
	".htm":    {Description: "HTML document", Language: "HTML", Category: "code"},
	".css":    {Description: "CSS stylesheet", Language: "CSS", Category: "code"},
	".scss":   {Description: "Sass stylesheet", Language: "Sass", Category: "code"},
	".sass":   {Description: "Sass stylesheet", Language: "Sass", Category: "code"},
	".less":   {Description: "Less stylesheet", Language: "Less", Category: "code"},
	".styl":   {Description: "Stylus stylesheet", Language: "Stylus", Category: "code"},
	".vue":    {Description: "Vue single-file component", Language: "Vue", Category: "code"},
	".svelte": {Description: "Svelte component", Language: "Svelte", Category: "code"},
	".astro":  {Description: "Astro component", Language: "Astro", Category: "code"},

	// Составные веб-расширения (для точности)
	".d.ts":       {Description: "TypeScript declaration file", Language: "TypeScript", Category: "code"},
	".d.mts":      {Description: "TypeScript declaration (ESM)", Language: "TypeScript", Category: "code"},
	".test.js":    {Description: "JavaScript test file", Language: "JavaScript", Category: "code"},
	".spec.js":    {Description: "JavaScript test/spec file", Language: "JavaScript", Category: "code"},
	".test.ts":    {Description: "TypeScript test file", Language: "TypeScript", Category: "code"},
	".spec.ts":    {Description: "TypeScript test/spec file", Language: "TypeScript", Category: "code"},
	".cy.ts":      {Description: "Cypress test", Language: "TypeScript", Category: "code"},
	".stories.ts": {Description: "Storybook stories (TS)", Language: "TypeScript", Category: "code"},
	".stories.js": {Description: "Storybook stories (JS)", Language: "JavaScript", Category: "code"},

	// === Конфиги, сборка, инфраструктура (conf) ===
	".json":         {Description: "JSON data or configuration", Language: "JSON", Category: "conf"},
	".jsonc":        {Description: "JSON with comments", Language: "JSON", Category: "conf"},
	".json5":        {Description: "JSON5 configuration", Language: "JSON", Category: "conf"},
	".yaml":         {Description: "YAML configuration", Language: "YAML", Category: "conf"},
	".yml":          {Description: "YAML configuration", Language: "YAML", Category: "conf"},
	".toml":         {Description: "TOML configuration", Language: "TOML", Category: "conf"},
	".ini":          {Description: "INI configuration", Language: "INI", Category: "conf"},
	".conf":         {Description: "Configuration file", Language: "", Category: "conf"},
	".cfg":          {Description: "Configuration file", Language: "", Category: "conf"},
	".properties":   {Description: "Java properties file", Language: "Properties", Category: "conf"},
	".xml":          {Description: "XML data or configuration", Language: "XML", Category: "conf"},
	".env":          {Description: "Environment variables", Language: "", Category: "conf"},
	".editorconfig": {Description: "EditorConfig settings", Language: "EditorConfig", Category: "conf"},
	".gitignore":    {Description: "Git ignore rules", Language: "Git", Category: "conf"},
	".dockerignore": {Description: "Docker ignore rules", Language: "Docker", Category: "conf"},
	".mod":          {Description: "Go module file", Language: "Go", Category: "conf"},
	".sum":          {Description: "Go module checksums", Language: "Go", Category: "conf"},
	".lock":         {Description: "Dependency lock file", Language: "", Category: "conf"},
	".gradle":       {Description: "Gradle build script", Language: "Gradle", Category: "conf"},
	".maven":        {Description: "Maven POM", Language: "XML", Category: "conf"},

	// === Документация (doc) ===
	".md":       {Description: "Markdown documentation", Language: "Markdown", Category: "doc"},
	".markdown": {Description: "Markdown documentation", Language: "Markdown", Category: "doc"},
	".rst":      {Description: "reStructuredText documentation", Language: "reST", Category: "doc"},
	".txt":      {Description: "Plain text file", Language: "", Category: "doc"},
	".adoc":     {Description: "AsciiDoc documentation", Language: "AsciiDoc", Category: "doc"},
	".org":      {Description: "Org-mode file", Language: "Org", Category: "doc"},
	".tex":      {Description: "LaTeX source", Language: "LaTeX", Category: "doc"},
	".mdx":      {Description: "MDX documentation (React)", Language: "MDX", Category: "doc"},

	// === Данные, схемы, запросы (data) ===
	".sql":     {Description: "SQL script or query", Language: "SQL", Category: "data"},
	".csv":     {Description: "CSV data file", Language: "CSV", Category: "data"},
	".tsv":     {Description: "TSV data file", Language: "TSV", Category: "data"},
	".jsonl":   {Description: "JSON Lines data", Language: "JSON", Category: "data"},
	".ndjson":  {Description: "Newline-delimited JSON", Language: "JSON", Category: "data"},
	".proto":   {Description: "Protocol Buffers schema", Language: "Protobuf", Category: "data"},
	".graphql": {Description: "GraphQL schema/query", Language: "GraphQL", Category: "data"},
	".gql":     {Description: "GraphQL schema/query", Language: "GraphQL", Category: "data"},
	".avro":    {Description: "Avro schema", Language: "Avro", Category: "data"},

	// === Скрипты (code) ===
	".sh":   {Description: "Shell script (Bash/sh)", Language: "Shell", Category: "code"},
	".bash": {Description: "Bash script", Language: "Shell", Category: "code"},
	".zsh":  {Description: "Z shell script", Language: "Shell", Category: "code"},
	".fish": {Description: "Fish shell script", Language: "Fish", Category: "code"},
	".ps1":  {Description: "PowerShell script", Language: "PowerShell", Category: "code"},
	".bat":  {Description: "Windows batch script", Language: "Batch", Category: "code"},
	".cmd":  {Description: "Windows command script", Language: "Batch", Category: "code"},
	".awk":  {Description: "AWK script", Language: "AWK", Category: "code"},
	".sed":  {Description: "sed script", Language: "sed", Category: "code"},

	// === Прочее / бинарные ===
	".log":   {Description: "Log file", Language: "", Category: "other"}, // текст
	".pdf":   {Description: "PDF document", Language: "", Category: "other", IsBinary: true},
	".png":   {Description: "PNG image", Language: "", Category: "other", IsBinary: true},
	".jpg":   {Description: "JPEG image", Language: "", Category: "other", IsBinary: true},
	".jpeg":  {Description: "JPEG image", Language: "", Category: "other", IsBinary: true},
	".gif":   {Description: "GIF image", Language: "", Category: "other", IsBinary: true},
	".svg":   {Description: "SVG vector image", Language: "SVG", Category: "other"}, // текст (XML)
	".ico":   {Description: "Icon file", Language: "", Category: "other", IsBinary: true},
	".webp":  {Description: "WebP image", Language: "", Category: "other", IsBinary: true},
	".zip":   {Description: "ZIP archive", Language: "", Category: "other", IsBinary: true},
	".tar":   {Description: "TAR archive", Language: "", Category: "other", IsBinary: true},
	".gz":    {Description: "Gzip compressed file", Language: "", Category: "other", IsBinary: true},
	".bz2":   {Description: "Bzip2 compressed file", Language: "", Category: "other", IsBinary: true},
	".7z":    {Description: "7z archive", Language: "", Category: "other", IsBinary: true},
	".exe":   {Description: "Windows executable", Language: "", Category: "other", IsBinary: true},
	".dll":   {Description: "Windows dynamic library", Language: "", Category: "other", IsBinary: true},
	".so":    {Description: "Shared object (binary)", Language: "", Category: "other", IsBinary: true},
	".dylib": {Description: "macOS dynamic library", Language: "", Category: "other", IsBinary: true},
}

// specialNameToInfo — файлы, которые определяются по имени, а не по расширению
// (Makefile, Dockerfile, requirements.txt и т.д.).
var specialNameToInfo = map[string]FileInfo{
	"makefile":          {Description: "Makefile (build rules)", Language: "Makefile", Category: "conf"},
	"dockerfile":        {Description: "Dockerfile", Language: "Docker", Category: "conf"},
	"justfile":          {Description: "Just command runner", Language: "Just", Category: "conf"},
	"cmakelists.txt":    {Description: "CMake build configuration", Language: "CMake", Category: "conf"},
	"cmakelists":        {Description: "CMake build configuration", Language: "CMake", Category: "conf"},
	"requirements.txt":  {Description: "Python requirements list", Language: "Python", Category: "conf"},
	"pipfile":           {Description: "Pipenv configuration", Language: "Python", Category: "conf"},
	"pyproject.toml":    {Description: "Python project metadata", Language: "Python", Category: "conf"},
	"cargo.toml":        {Description: "Rust Cargo manifest", Language: "Rust", Category: "conf"},
	"package.json":      {Description: "Node.js package manifest", Language: "JSON", Category: "conf"},
	"package-lock.json": {Description: "npm lock file", Language: "JSON", Category: "conf"},
	"go.mod":            {Description: "Go module definition", Language: "Go", Category: "conf"},
	"go.sum":            {Description: "Go module checksums", Language: "Go", Category: "conf"},
	"license":           {Description: "License file", Language: "", Category: "doc"},
	"license.md":        {Description: "License file", Language: "", Category: "doc"},
	"readme":            {Description: "README documentation", Language: "Markdown", Category: "doc"},
	"readme.md":         {Description: "README documentation", Language: "Markdown", Category: "doc"},
}

// DetectFileType возвращает краткое описание типа файла по расширению.
// Нормализует регистр и ведущую точку. При пустом вводе — nil. Неизвестные → "Text file".
func DetectFileType(extension string) *string {
	if extension == "" {
		return nil
	}

	ext := normalizeExtension(extension)

	if info, ok := extToInfo[ext]; ok {
		desc := info.Description
		return &desc
	}

	// fallback для неизвестных расширений (большинство — текст)
	fallback := "Text file"
	return &fallback
}

func normalizeExtension(ext string) string {
	ext = strings.ToLower(strings.TrimSpace(ext))
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}

// GetFileInfo возвращает полную структуру (Language, Category, IsBinary и т.д.).
// Предпочтительнее DetectFileType, когда нужны метаданные для статистики или фильтров.
func GetFileInfo(extension string) (FileInfo, bool) {
	ext := normalizeExtension(extension)
	info, ok := extToInfo[ext]
	if !ok {
		return FileInfo{
			Description: "Text file",
			Category:    "other",
		}, false
	}
	return info, true
}

// GetFileInfoForPath — GetFileInfo по полному пути/имени.
// Лучше всего использовать для реальных файлов (учитывает спец.имена и .d.ts и т.п.).
func GetFileInfoForPath(path string) (FileInfo, bool) {
	if path == "" {
		return FileInfo{}, false
	}

	base := strings.ToLower(filepath.Base(path))

	if info, ok := specialNameToInfo[base]; ok {
		return info, true
	}

	if dot := strings.LastIndex(base, "."); dot > 0 {
		last := base[dot:]
		if info, ok := extToInfo[last]; ok {
			return info, true
		}
		if prev := strings.LastIndex(base[:dot], "."); prev != -1 {
			compound := base[prev:]
			if info, ok := extToInfo[compound]; ok {
				return info, true
			}
		}
	}

	ext := filepath.Ext(base)
	return GetFileInfo(ext)
}

// IsBinary сообщает, считается ли расширение бинарным по умолчанию.
// Для точности используй IsBinaryPath (учитывает Makefile, .d.ts и т.д.).
func IsBinary(extension string) bool {
	info, _ := GetFileInfo(extension)
	return info.IsBinary
}

// IsBinaryPath — рекомендуемая функция для фильтрации бинарных файлов.
// Корректно обрабатывает специальные имена и составные расширения.
func IsBinaryPath(path string) bool {
	// переиспользуем логику GetFileInfoForPath
	base := strings.ToLower(filepath.Base(path))

	if info, ok := specialNameToInfo[base]; ok {
		return info.IsBinary
	}

	if dot := strings.LastIndex(base, "."); dot > 0 {
		last := base[dot:]
		if info, ok := extToInfo[last]; ok {
			return info.IsBinary
		}
		if prev := strings.LastIndex(base[:dot], "."); prev != -1 {
			compound := base[prev:]
			if info, ok := extToInfo[compound]; ok {
				return info.IsBinary
			}
		}
	}

	ext := filepath.Ext(base)
	info, _ := GetFileInfo(ext)
	return info.IsBinary
}

// DetectFileTypeForPath — самый точный вариант.
// Учитывает Makefile/Dockerfile, .d.ts, .test.ts и т.п. Принимает путь или имя файла.
func DetectFileTypeForPath(path string) *string {
	if path == "" {
		return nil
	}

	base := strings.ToLower(filepath.Base(path))

	// 1. специальные имена (Makefile, Dockerfile и т.д.)
	if info, ok := specialNameToInfo[base]; ok {
		desc := info.Description
		return &desc
	}

	// 2. составные расширения (.d.ts, .test.ts и т.п.)
	if dot := strings.LastIndex(base, "."); dot > 0 {
		last := base[dot:]
		if info, ok := extToInfo[last]; ok {
			desc := info.Description
			return &desc
		}

		if prev := strings.LastIndex(base[:dot], "."); prev != -1 {
			compound := base[prev:]
			if info, ok := extToInfo[compound]; ok {
				desc := info.Description
				return &desc
			}
		}
	}

	// 3. обычное расширение
	ext := filepath.Ext(base)
	return DetectFileType(ext)
}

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
