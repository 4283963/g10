package types

type BinaryFormat string

const (
	FormatElf   BinaryFormat = "elf"
	FormatMachO BinaryFormat = "macho"
	FormatPE    BinaryFormat = "pe"
	FormatUnknown BinaryFormat = "unknown"
)

type SymbolKind string

const (
	SymbolKindFunction SymbolKind = "function"
	SymbolKindVariable SymbolKind = "variable"
	SymbolKindSection  SymbolKind = "section"
	SymbolKindDynamic  SymbolKind = "dynamic"
	SymbolKindUnknown  SymbolKind = "unknown"
)

type SymbolBinding string

const (
	BindingLocal   SymbolBinding = "local"
	BindingGlobal  SymbolBinding = "global"
	BindingWeak    SymbolBinding = "weak"
	BindingUnknown SymbolBinding = "unknown"
)

type SymbolInfo struct {
	Name         string        `json:"name"`
	MangledName  *string       `json:"mangled_name,omitempty"`
	Address      uint64        `json:"address"`
	Size         uint64        `json:"size"`
	Kind         SymbolKind    `json:"kind"`
	Binding      SymbolBinding `json:"binding"`
	SectionIndex *int          `json:"section_index,omitempty"`
	IsInline     bool          `json:"is_inline"`
	IsDefined    bool          `json:"is_defined"`
	SourceFile   *string       `json:"source_file,omitempty"`
	LineNumber   *uint32       `json:"line_number,omitempty"`
	Column       *uint32       `json:"column,omitempty"`
}

type InlineSite struct {
	FunctionName string `json:"function_name"`
	Address      uint64 `json:"address"`
	SourceFile   string `json:"source_file"`
	LineNumber   uint32 `json:"line_number"`
	Column       uint32 `json:"column"`
	CallDepth    uint32 `json:"call_depth"`
}

type VariableInfo struct {
	Name        string  `json:"name"`
	TypeName    *string `json:"type_name,omitempty"`
	Offset      int64   `json:"offset"`
	Size        uint64  `json:"size"`
	IsParameter bool    `json:"is_parameter"`
}

type FunctionDebugInfo struct {
	Name        string       `json:"name"`
	Address     uint64       `json:"address"`
	Size        uint64       `json:"size"`
	InlineSites []InlineSite `json:"inline_sites"`
	Variables   []VariableInfo `json:"variables"`
}

type SectionInfo struct {
	Name    string `json:"name"`
	Address uint64 `json:"address"`
	Size    uint64 `json:"size"`
	Flags   uint64 `json:"flags"`
}

type DynamicLibrary struct {
	Name string  `json:"name"`
	Path *string `json:"path,omitempty"`
}

type BinaryInfo struct {
	Format             BinaryFormat            `json:"format"`
	Architecture       string                  `json:"architecture"`
	Bits               uint32                  `json:"bits"`
	EntryPoint         uint64                  `json:"entry_point"`
	Symbols            []SymbolInfo            `json:"symbols"`
	Sections           []SectionInfo           `json:"sections"`
	DynamicLibraries   []DynamicLibrary        `json:"dynamic_libraries"`
	FunctionDebugInfo  map[string]FunctionDebugInfo `json:"function_debug_info"`
}
