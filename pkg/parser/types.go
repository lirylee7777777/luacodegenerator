package parser

import "go/types"

type ParseResult struct {
	Package *PackageInfo `json:"package"`
	Errors  []error      `json:"errors,omitempty"`
}

type PackageInfo struct {
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	Doc       string     `json:"doc"`
	Types     []*VarInfo `json:"types"`
	Functions []*VarInfo `json:"functions"`
	Variables []*VarInfo `json:"variables"`
	Constants []*VarInfo `json:"constants"`
	Files     []string   `json:"files"`
}

type VarType string

const (
	VarTypeVar       VarType = "var"       // 普通类型
	VarTypeStruct    VarType = "struct"    // 结构体类型
	VarTypeInterface VarType = "interface" // 接口类型
	VarTypeArray     VarType = "array"     // 数组/切片类型
	VarTypeFunc      VarType = "func"      // 函数类型
	VarTypePointer   VarType = "pointer"   // 指针类型
)

type VarInfo struct {
	VarType    VarType     `json:"varType"`
	CommonInfo *CommonInfo `json:"commonInfo"`

	StructInfo    *StructInfo    `json:"structInfo,omitempty"`
	InterfaceInfo *InterfaceInfo `json:"interfaceInfo,omitempty"`
	ArrayInfo     *ArrayInfo     `json:"arrayInfo,omitempty"`
	FuncInfo      *FuncInfo      `json:"funcInfo,omitempty"`
	PointerInfo   *PointerInfo   `json:"pointerInfo,omitempty"`
}

type CommonInfo struct {
	Name          string     `json:"name"`
	PackageName   string     `json:"packageName"`
	Doc           string     `json:"doc"`
	IsExported    bool       `json:"isExported"`
	Type          types.Type `json:"-"`
	TypeName      string     `json:"typeName"`
	BasicTypeName string     `json:"basicTypeName"`
	Tags          string     `json:"tags,omitempty"`
	GoTypeName    string     `json:"goTypeName"`
	LuaTypeName   string     `json:"luaTypeName"`
}

type StructInfo struct {
	Fields  []*VarInfo `json:"fields,omitempty"`
	Methods []*VarInfo `json:"methods,omitempty"`
}

type InterfaceInfo struct {
	Methods []*VarInfo `json:"methods,omitempty"`
}

type ArrayInfo struct {
	ItemInfo *VarInfo `json:"itemInfo,omitempty"`
}

type FuncInfo struct {
	ParamsInfo  []*VarInfo `json:"paramsInfo,omitempty"`
	ResultsInfo []*VarInfo `json:"resultsInfo,omitempty"`
	IsVariadic  bool       `json:"isVariadic"`
}

type PointerInfo struct {
	ElemInfo *VarInfo `json:"elemInfo,omitempty"`
}
