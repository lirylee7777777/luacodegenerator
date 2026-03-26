package parser

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"sort"
	"strings"
)

func GoQualifier(p *types.Package) string {
	return p.Name()
}

func LuaQualifier(p *types.Package) string {
	return p.Name()
}

// Parser Go 代码解析器
type Parser struct {
	fset   *token.FileSet
	info   *types.Info
	config *types.Config
	errors []error

	// 添加循环引用检测
	processedTypes  map[types.Type]bool
	processingStack []types.Type
}

// NewParser 创建新的解析器
func NewParser() *Parser {
	return &Parser{
		fset:            token.NewFileSet(),
		errors:          make([]error, 0),
		processedTypes:  make(map[types.Type]bool),
		processingStack: make([]types.Type, 0),
	}
}

func (p *Parser) ParsePackage(pkgPath string) (*ParseResult, error) {
	// 重置循环引用检测缓存
	p.processedTypes = make(map[types.Type]bool)
	p.processingStack = make([]types.Type, 0)

	// 解析包的 AST

	pkgs, err := parser.ParseDir(p.fset, pkgPath, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse directory: %w", err)
	}

	// 获取测试包以外的包
	var astPkg *ast.Package
	for name, pkg := range pkgs {
		if !strings.HasSuffix(name, "_test") && name != "main" {
			astPkg = pkg
			break
		}
	}

	if astPkg == nil {
		return nil, fmt.Errorf("no non-test package found in %s", pkgPath)
	}

	if len(astPkg.Files) == 0 {
		return nil, fmt.Errorf("package %s has no Go source files", pkgPath)
	}

	// 类型检查
	p.info = &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}

	// 收集所有文件
	var files []*ast.File
	filePaths := []string{}
	for filename, file := range astPkg.Files {
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}
		files = append(files, file)
		filePaths = append(filePaths, filename)
	}

	// 创建类型检查配置
	p.config = &types.Config{
		Importer: importer.ForCompiler(p.fset, "source", nil),
		// Importer:                 importer.Default(),
		DisableUnusedImportCheck: true,
		IgnoreFuncBodies:         true, // 忽略函数体，大幅加速
		Error: func(err error) {
			// 记录类型检查错误但不中断
			p.errors = append(p.errors, fmt.Errorf("type check warning: %w", err))
		},
	}

	// 进行类型检查
	var tpkg *types.Package
	defer func() {
		if r := recover(); r != nil {
			p.errors = append(p.errors, fmt.Errorf("type check panic (possibly missing go.mod): %v", r))
			tpkg = nil
		}
	}()

	tpkg, err = p.config.Check(pkgPath, p.fset, files, p.info)
	if err != nil {
		// 类型检查失败不一定是致命错误，可能是部分类型问题
		p.errors = append(p.errors, fmt.Errorf("type check error: %w", err))
	}

	// 构建包信息
	pkgInfo := p.buildPackageInfo(astPkg, tpkg, filePaths)

	// 名称格式化
	for _, v := range pkgInfo.Types {
		v.CommonInfo.Name = formatName(v.CommonInfo.Name)
		if v.StructInfo != nil {
			for _, v := range v.StructInfo.Fields {
				v.CommonInfo.Name = formatName(v.CommonInfo.Name)
			}
			for _, v := range v.StructInfo.Methods {
				v.CommonInfo.Name = formatName(v.CommonInfo.Name)
			}
		}
		if v.InterfaceInfo != nil {
			for _, v := range v.InterfaceInfo.Methods {
				v.CommonInfo.Name = formatName(v.CommonInfo.Name)
			}
		}
	}

	// 去重
	pkgInfo.Types = deduplication(pkgInfo.Types, func(a, b *VarInfo) bool {
		return a.CommonInfo.Name == b.CommonInfo.Name
	})
	pkgInfo.Functions = deduplication(pkgInfo.Functions, func(a, b *VarInfo) bool {
		return a.CommonInfo.Name == b.CommonInfo.Name
	})
	for _, typ := range pkgInfo.Types {
		if typ.StructInfo != nil {
			typ.StructInfo.Methods = deduplication(typ.StructInfo.Methods, func(a, b *VarInfo) bool {
				return a.CommonInfo.Name == b.CommonInfo.Name
			})
		}
		if typ.InterfaceInfo != nil {
			typ.InterfaceInfo.Methods = deduplication(typ.InterfaceInfo.Methods, func(a, b *VarInfo) bool {
				return a.CommonInfo.Name == b.CommonInfo.Name
			})
		}
	}

	return &ParseResult{
		Package: pkgInfo,
		Errors:  p.errors,
	}, nil
}

func (p *Parser) buildPackageInfo(astPkg *ast.Package, tpkg *types.Package, filePaths []string) *PackageInfo {
	pkgInfo := &PackageInfo{
		Name:      astPkg.Name,
		Path:      tpkg.Path(),
		Types:     make([]*VarInfo, 0),
		Functions: make([]*VarInfo, 0),
		Variables: make([]*VarInfo, 0),
		Constants: make([]*VarInfo, 0),
		Files:     filePaths,
	}

	names := []string{}
	for n, _ := range astPkg.Files {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		return names[i] < names[j]
	})

	// 1. 处理注释与采集类型
	for _, name := range names {
		file := astPkg.Files[name]
		if file.Doc != nil {
			pkgInfo.Doc += fmt.Sprintf("file: %s\n%s\n", name, p.extractDoc(file.Doc))
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				p.processGenDecl(d, tpkg, pkgInfo)
			}
		}
	}

	// 2. 再收集函数
	for _, name := range names {
		file := astPkg.Files[name]
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				p.processFuncDecl(d, tpkg, pkgInfo)
			}
		}
	}

	return pkgInfo
}

// extractDoc 提取文档注释
func (p *Parser) extractDoc(docGroup *ast.CommentGroup) string {
	if docGroup == nil {
		return ""
	}
	list := strings.Split(strings.TrimSpace(docGroup.Text()), "\n")
	for i := 0; i < len(list); i++ {
		list[i] = "// " + list[i]
	}
	return strings.Join(list, "\n")
}

// processGenDecl 处理通用声明（类型、变量、常量）
func (p *Parser) processGenDecl(decl *ast.GenDecl, tpkg *types.Package, pkgInfo *PackageInfo) {
	doc := ""
	if decl.Doc != nil {
		doc = p.extractDoc(decl.Doc)
	}

	for _, spec := range decl.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if s.Name.IsExported() {
				typeInfo := p.buildTypeInfo(s, tpkg, doc)
				if typeInfo != nil {
					pkgInfo.Types = append(pkgInfo.Types, typeInfo)
				}
			}
		case *ast.ValueSpec:
			for _, name := range s.Names {
				if name.IsExported() {
					obj, exists := p.info.Defs[name]
					if !exists || obj == nil {
						continue
					}

					valueDoc := doc
					if s.Doc != nil {
						valueDoc = p.extractDoc(s.Doc)
					}

					varInfo := p.buildValueInfo(name.Name, obj.Type(), tpkg.Name())
					varInfo.CommonInfo.Doc = valueDoc
					varInfo.CommonInfo.IsExported = true

					if decl.Tok == token.VAR {
						pkgInfo.Variables = append(pkgInfo.Variables, varInfo)
					} else if decl.Tok == token.CONST {
						pkgInfo.Constants = append(pkgInfo.Constants, varInfo)
					}
				}
			}
		}
	}
}

// processFuncDecl 处理函数声明
func (p *Parser) processFuncDecl(decl *ast.FuncDecl, tpkg *types.Package, pkgInfo *PackageInfo) {
	if !decl.Name.IsExported() {
		return
	}

	doc := ""
	if decl.Doc != nil {
		doc = p.extractDoc(decl.Doc)
	}

	obj, exists := p.info.Defs[decl.Name]
	if !exists || obj == nil {
		return
	}

	funcType, ok := obj.Type().(*types.Signature)
	if !ok {
		return
	}

	funcInfo := &VarInfo{
		VarType: VarTypeFunc,
		CommonInfo: &CommonInfo{
			Name:          decl.Name.Name,
			PackageName:   tpkg.Name(),
			Doc:           doc,
			IsExported:    true,
			Type:          obj.Type(),
			TypeName:      p.getTypeName(obj.Type()),
			BasicTypeName: p.getBasicTypeName(obj.Type()),
			GoTypeName:    p.toGoType(obj.Type(), tpkg.Name()),
			LuaTypeName:   p.toLuaType(obj.Type(), tpkg.Name()),
		},
		FuncInfo: p.buildFuncInfoFromSignature(funcType, tpkg.Name()),
	}

	if decl.Recv == nil {
		pkgInfo.Functions = append(pkgInfo.Functions, funcInfo)
	} else {
		if len(decl.Recv.List) > 0 {
			recvField := decl.Recv.List[0]
			if len(recvField.Names) > 0 {
				recvType := p.getTypeNameFromExpr(recvField.Type, tpkg)
				formatRecvType := formatName(recvType)
				for i, typeInfo := range pkgInfo.Types {
					if typeInfo.CommonInfo.Name == recvType || typeInfo.CommonInfo.Name == formatRecvType {
						if typeInfo.StructInfo != nil {
							pkgInfo.Types[i].StructInfo.Methods = append(pkgInfo.Types[i].StructInfo.Methods, funcInfo)
							break
						}
						if typeInfo.InterfaceInfo != nil {
							pkgInfo.Types[i].InterfaceInfo.Methods = append(pkgInfo.Types[i].InterfaceInfo.Methods, funcInfo)
							break
						}
					}
				}
			}
		}
	}
}

func (p *Parser) buildTypeInfo(spec *ast.TypeSpec, tpkg *types.Package, doc string) *VarInfo {
	if p.info == nil {
		return &VarInfo{
			VarType: VarTypeVar,
			CommonInfo: &CommonInfo{
				Name:        spec.Name.Name,
				Doc:         doc,
				Type:        nil,
				IsExported:  spec.Name.IsExported(),
				PackageName: tpkg.Name(),
				GoTypeName:  "",
				LuaTypeName: "",
			},
		}
	}

	obj, exists := p.info.Defs[spec.Name]
	if !exists || obj == nil {
		return nil
	}

	typeInfo := &VarInfo{
		CommonInfo: &CommonInfo{
			Name:          spec.Name.Name,
			Doc:           doc,
			Type:          obj.Type(),
			IsExported:    true,
			PackageName:   tpkg.Name(),
			TypeName:      p.getTypeName(obj.Type()),
			BasicTypeName: p.getBasicTypeName(obj.Type()),
			GoTypeName:    p.toGoType(obj.Type(), spec.Name.Name),
			LuaTypeName:   p.toLuaType(obj.Type(), spec.Name.Name),
		},
	}

	// 提取文档
	if spec.Doc != nil {
		typeInfo.CommonInfo.Doc = p.extractDoc(spec.Doc)
	}

	var underlying = p.getUnderlyingType(obj.Type())
	if underlying == "struct" {
		typeInfo.VarType = VarTypeStruct
		typeInfo.StructInfo = &StructInfo{}
		p.extractStructFields(spec, typeInfo)
	} else if underlying == "interface" {
		typeInfo.VarType = VarTypeInterface
		typeInfo.InterfaceInfo = &InterfaceInfo{}
		p.extractInterfaceMethods(spec, typeInfo)
	}

	return typeInfo
}

func (p *Parser) extractStructFields(spec *ast.TypeSpec, typeInfo *VarInfo) {
	structType, ok := spec.Type.(*ast.StructType)
	if !ok {
		return
	}

	if structType.Fields == nil {
		return
	}

	for _, field := range structType.Fields.List {
		var fieldType types.Type
		if p.info != nil && field.Type != nil {
			if tv, ok := p.info.Types[field.Type]; ok {
				fieldType = tv.Type
			}
		}

		fieldDoc := ""
		if field.Doc != nil {
			fieldDoc = p.extractDoc(field.Doc)
		} else if field.Comment != nil {
			fieldDoc = p.extractDoc(field.Comment)
		}

		fieldTags := ""
		if field.Tag != nil {
			fieldTags = field.Tag.Value
		}

		if len(field.Names) == 0 {
			if fieldType != nil {
				embeddedField := &VarInfo{
					VarType: VarTypeVar,
					CommonInfo: &CommonInfo{
						Name:          p.getTypeName(fieldType),
						PackageName:   typeInfo.CommonInfo.PackageName,
						Doc:           fieldDoc,
						IsExported:    true,
						Type:          fieldType,
						TypeName:      p.getTypeName(fieldType),
						BasicTypeName: p.getBasicTypeName(fieldType),
						Tags:          fieldTags,
						GoTypeName:    p.toGoType(fieldType, p.getTypeName(fieldType)),
						LuaTypeName:   p.toLuaType(fieldType, p.getTypeName(fieldType)),
					},
				}
				p.identificationValueInfo(embeddedField, embeddedField.CommonInfo.Name, fieldType, typeInfo.CommonInfo.PackageName)
				typeInfo.StructInfo.Fields = append(typeInfo.StructInfo.Fields, embeddedField)

				if namedType, ok := fieldType.(*types.Named); ok {
					// 获取内嵌类型的方法
					methods := p.extractMethodsFromNamedType(namedType, typeInfo.CommonInfo.PackageName)
					// 将方法添加到结构体的方法列表中
					typeInfo.StructInfo.Methods = append(typeInfo.StructInfo.Methods, methods...)
				}
			}
			continue
		}

		for _, name := range field.Names {
			if !name.IsExported() {
				continue
			}

			fieldInfo := &VarInfo{
				VarType: VarTypeVar,
				CommonInfo: &CommonInfo{
					Name:          name.Name,
					PackageName:   typeInfo.CommonInfo.PackageName,
					Doc:           fieldDoc,
					IsExported:    name.IsExported(),
					Type:          fieldType,
					TypeName:      p.getTypeName(fieldType),
					BasicTypeName: p.getBasicTypeName(fieldType),
					Tags:          fieldTags,
					GoTypeName:    p.toGoType(fieldType, name.Name),
					LuaTypeName:   p.toLuaType(fieldType, name.Name),
				},
			}

			p.identificationValueInfo(fieldInfo, name.Name, fieldType, typeInfo.CommonInfo.PackageName)
			typeInfo.StructInfo.Fields = append(typeInfo.StructInfo.Fields, fieldInfo)
		}
	}
}

func (p *Parser) extractMethodsFromNamedType(namedType *types.Named, pkgName string) []*VarInfo {
	methods := make([]*VarInfo, 0)

	// 获取该类型的所有方法
	for i := 0; i < namedType.NumMethods(); i++ {
		method := namedType.Method(i)
		if !method.Exported() {
			continue
		}

		methodInfo := &VarInfo{
			VarType: VarTypeFunc,
			CommonInfo: &CommonInfo{
				Name:          method.Name(),
				PackageName:   pkgName,
				IsExported:    method.Exported(),
				Type:          method.Type(),
				TypeName:      p.getTypeName(method.Type()),
				BasicTypeName: p.getBasicTypeName(method.Type()),
				GoTypeName:    p.toGoType(method.Type(), method.Name()),
				LuaTypeName:   p.toLuaType(method.Type(), method.Name()),
			},
		}

		if sig, ok := method.Type().(*types.Signature); ok {
			methodInfo.FuncInfo = p.buildFuncInfoFromSignature(sig, pkgName)
		}

		methods = append(methods, methodInfo)
	}

	return methods
}

func (p *Parser) extractInterfaceMethods(spec *ast.TypeSpec, typeInfo *VarInfo) {
	// 用于检测循环引用，避免无限递归
	processedInterfaces := make(map[types.Type]bool)

	// 首先检查是否是直接的接口类型
	interfaceType, ok := spec.Type.(*ast.InterfaceType)
	if ok {
		if interfaceType.Methods == nil {
			return
		}
		p.extractInterfaceMethodsRecursive(interfaceType, typeInfo, processedInterfaces)
		return
	}

	// 处理类型别名（如 type FileInfo = fs.FileInfo）
	if p.info != nil {
		if tv, ok := p.info.Types[spec.Type]; ok {
			// 检查底层类型是否是接口
			var underlyingInterface *types.Interface
			switch t := tv.Type.(type) {
			case *types.Interface:
				underlyingInterface = t
			case *types.Named:
				if underlying, ok := t.Underlying().(*types.Interface); ok {
					underlyingInterface = underlying
				}
			case *types.Alias:
				if underlying, ok := types.Unalias(t).(*types.Interface); ok {
					underlyingInterface = underlying
				}
			}

			if underlyingInterface != nil {
				p.extractInterfaceMethodsFromTypesInterface(underlyingInterface, typeInfo, "", processedInterfaces)
			}
		}
	}
}

// extractInterfaceMethodsRecursive 递归提取接口方法（包括嵌入接口的方法）
func (p *Parser) extractInterfaceMethodsRecursive(interfaceType *ast.InterfaceType, typeInfo *VarInfo, processedInterfaces map[types.Type]bool) {
	// 遍历接口的方法列表
	for _, method := range interfaceType.Methods.List {
		methodDoc := ""
		if method.Doc != nil {
			methodDoc = p.extractDoc(method.Doc)
		} else if method.Comment != nil {
			methodDoc = p.extractDoc(method.Comment)
		}

		// 处理嵌入接口（没有方法名）
		if len(method.Names) == 0 {
			if p.info != nil && method.Type != nil {
				if tv, ok := p.info.Types[method.Type]; ok {
					// 检查是否已经处理过此接口类型，避免循环引用
					if !processedInterfaces[tv.Type] {
						processedInterfaces[tv.Type] = true
						p.extractEmbeddedInterfaceMethods(tv.Type, typeInfo, methodDoc, processedInterfaces)
					}
				}
			}
			continue
		}

		// 处理普通方法
		for _, name := range method.Names {
			if !name.IsExported() {
				continue
			}

			var methodType types.Type
			if p.info != nil && method.Type != nil {
				if tv, ok := p.info.Types[method.Type]; ok {
					methodType = tv.Type
				}
			}

			methodInfo := &VarInfo{
				VarType: VarTypeFunc,
				CommonInfo: &CommonInfo{
					Name:          name.Name,
					PackageName:   typeInfo.CommonInfo.PackageName,
					Doc:           methodDoc,
					IsExported:    name.IsExported(),
					Type:          methodType,
					TypeName:      p.getTypeName(methodType),
					BasicTypeName: p.getBasicTypeName(methodType),
					GoTypeName:    p.toGoType(methodType, name.Name),
					LuaTypeName:   p.toLuaType(methodType, name.Name),
				},
			}

			if sig, ok := methodType.(*types.Signature); ok {
				methodInfo.FuncInfo = p.buildFuncInfoFromSignature(sig, typeInfo.CommonInfo.PackageName)
			}

			typeInfo.InterfaceInfo.Methods = append(typeInfo.InterfaceInfo.Methods, methodInfo)
		}
	}
}

// extractInterfaceMethodsFromTypesInterface 从 types.Interface 提取方法
func (p *Parser) extractInterfaceMethodsFromTypesInterface(interfaceType *types.Interface, typeInfo *VarInfo, doc string, processedInterfaces map[types.Type]bool) {
	if interfaceType == nil {
		return
	}

	// 提取接口的所有方法
	for i := 0; i < interfaceType.NumMethods(); i++ {
		method := interfaceType.Method(i)
		if !method.Exported() {
			continue
		}

		methodInfo := &VarInfo{
			VarType: VarTypeFunc,
			CommonInfo: &CommonInfo{
				Name:          method.Name(),
				PackageName:   typeInfo.CommonInfo.PackageName,
				Doc:           doc,
				IsExported:    method.Exported(),
				Type:          method.Type(),
				TypeName:      p.getTypeName(method.Type()),
				BasicTypeName: p.getBasicTypeName(method.Type()),
				GoTypeName:    p.toGoType(method.Type(), method.Name()),
				LuaTypeName:   p.toLuaType(method.Type(), method.Name()),
			},
		}

		if sig, ok := method.Type().(*types.Signature); ok {
			methodInfo.FuncInfo = p.buildFuncInfoFromSignature(sig, typeInfo.CommonInfo.PackageName)
		}

		typeInfo.InterfaceInfo.Methods = append(typeInfo.InterfaceInfo.Methods, methodInfo)
	}

	// 递归处理嵌入接口
	for embedded := range interfaceType.EmbeddedTypes() {
		if !processedInterfaces[embedded] {
			processedInterfaces[embedded] = true
			p.extractEmbeddedInterfaceMethods(embedded, typeInfo, doc, processedInterfaces)
		}
	}
}

// extractEmbeddedInterfaceMethods 提取嵌入接口的方法
func (p *Parser) extractEmbeddedInterfaceMethods(embeddedType types.Type, typeInfo *VarInfo, doc string, processedInterfaces map[types.Type]bool) {
	// 获取底层的接口类型
	var underlyingInterface *types.Interface

	switch t := embeddedType.(type) {
	case *types.Interface:
		underlyingInterface = t
	case *types.Named:
		if underlying, ok := t.Underlying().(*types.Interface); ok {
			underlyingInterface = underlying
		}
	case *types.Alias:
		if underlying, ok := types.Unalias(t).(*types.Interface); ok {
			underlyingInterface = underlying
		}
	}

	if underlyingInterface == nil {
		return
	}

	// 递归提取嵌入接口的方法
	for i := 0; i < underlyingInterface.NumMethods(); i++ {
		method := underlyingInterface.Method(i)
		if !method.Exported() {
			continue
		}

		methodInfo := &VarInfo{
			VarType: VarTypeFunc,
			CommonInfo: &CommonInfo{
				Name:          method.Name(),
				PackageName:   typeInfo.CommonInfo.PackageName,
				Doc:           doc,
				IsExported:    method.Exported(),
				Type:          method.Type(),
				TypeName:      p.getTypeName(method.Type()),
				BasicTypeName: p.getBasicTypeName(method.Type()),
				GoTypeName:    p.toGoType(method.Type(), method.Name()),
				LuaTypeName:   p.toLuaType(method.Type(), method.Name()),
			},
		}

		if sig, ok := method.Type().(*types.Signature); ok {
			methodInfo.FuncInfo = p.buildFuncInfoFromSignature(sig, typeInfo.CommonInfo.PackageName)
		}

		typeInfo.InterfaceInfo.Methods = append(typeInfo.InterfaceInfo.Methods, methodInfo)
	}

	// 处理嵌入接口的嵌入接口（递归）
	for embedded := range underlyingInterface.EmbeddedTypes() {
		if !processedInterfaces[embedded] {
			processedInterfaces[embedded] = true
			p.extractEmbeddedInterfaceMethods(embedded, typeInfo, doc, processedInterfaces)
		}
	}
}

func (p *Parser) buildValueInfo(name string, typ types.Type, pkgName string) *VarInfo {
	varInfo := &VarInfo{
		CommonInfo: &CommonInfo{
			Name:          name,
			Type:          typ,
			PackageName:   pkgName,
			TypeName:      p.getTypeName(typ),
			BasicTypeName: p.getBasicTypeName(typ),
			GoTypeName:    p.toGoType(typ, name),
			LuaTypeName:   p.toLuaType(typ, name),
		},
	}

	p.identificationValueInfo(varInfo, name, typ, pkgName)

	return varInfo
}

func (p *Parser) identificationValueInfo(varInfo *VarInfo, name string, typ types.Type, pkgName string) {
	// 检查是否已经在处理此类型
	for _, t := range p.processingStack {
		if types.Identical(t, typ) {
			// 发现循环引用，跳过进一步处理
			return
		}
	}

	// 检查是否已经处理过此类型
	// if p.processedTypes[typ] {
	// 	return
	// }

	// 标记为正在处理
	p.processingStack = append(p.processingStack, typ)
	defer func() {
		// 处理完成后移除
		p.processingStack = p.processingStack[:len(p.processingStack)-1]
	}()

	// 标记为已处理
	// p.processedTypes[typ] = true

	switch t := typ.(type) {
	case *types.Alias:
		p.identificationValueInfo(varInfo, name, types.Unalias(t), pkgName)
	case *types.Named:
		p.identificationValueInfo(varInfo, name, t.Underlying(), pkgName)
	case *types.Pointer:
		varInfo.VarType = VarTypePointer
		varInfo.PointerInfo = p.buildPointerInfo(name, t.Elem(), pkgName)
	case *types.Struct:
		varInfo.VarType = VarTypeStruct
		varInfo.StructInfo = p.buildStructInfo(name, typ, pkgName)
	case *types.Interface:
		varInfo.VarType = VarTypeInterface
		varInfo.InterfaceInfo = p.buildInterfaceInfo(name, typ, pkgName)
	case *types.Slice:
		varInfo.VarType = VarTypeArray
		varInfo.ArrayInfo = p.buildArrayInfo(name, t.Elem(), pkgName)
	case *types.Array:
		varInfo.VarType = VarTypeArray
		varInfo.ArrayInfo = p.buildArrayInfo(name, t.Elem(), pkgName)
	case *types.Signature:
		varInfo.VarType = VarTypeFunc
		varInfo.FuncInfo = p.buildFuncInfo(name, typ, pkgName)
	}
}

func (p *Parser) buildStructInfo(name string, typ types.Type, pkgName string) *StructInfo {

	// 检查是否已经在处理此结构体
	for _, t := range p.processingStack {
		if types.Identical(t, typ) {
			return &StructInfo{
				Fields:  make([]*VarInfo, 0),
				Methods: make([]*VarInfo, 0),
			}
		}
	}

	p.processingStack = append(p.processingStack, typ)
	defer func() {
		p.processingStack = p.processingStack[:len(p.processingStack)-1]
	}()

	structInfo := &StructInfo{
		Fields:  make([]*VarInfo, 0),
		Methods: make([]*VarInfo, 0),
	}

	var structType *types.Struct
	switch t := typ.(type) {
	case *types.Struct:
		structType = t
	case *types.Named:
		if underlying, ok := t.Underlying().(*types.Struct); ok {
			structType = underlying
		}
	case *types.Alias:
		if underlying, ok := types.Unalias(t).(*types.Struct); ok {
			structType = underlying
		}
	}

	if structType == nil {
		return structInfo
	}

	for i := 0; i < structType.NumFields(); i++ {
		field := structType.Field(i)
		if !field.Exported() {
			continue
		}

		fieldInfo := &VarInfo{
			VarType: VarTypeVar,
			CommonInfo: &CommonInfo{
				Name:          field.Name(),
				PackageName:   pkgName,
				IsExported:    field.Exported(),
				Type:          field.Type(),
				TypeName:      p.getTypeName(field.Type()),
				BasicTypeName: p.getBasicTypeName(field.Type()),
				Tags:          structType.Tag(i),
				GoTypeName:    p.toGoType(field.Type(), field.Name()),
				LuaTypeName:   p.toLuaType(field.Type(), field.Name()),
			},
		}

		p.identificationValueInfo(fieldInfo, field.Name(), field.Type(), pkgName)
		structInfo.Fields = append(structInfo.Fields, fieldInfo)

		if field.Embedded() {
			// 如果是内嵌字段，提取其方法
			if namedType, ok := field.Type().(*types.Named); ok {
				methods := p.extractMethodsFromNamedType(namedType, pkgName)
				structInfo.Methods = append(structInfo.Methods, methods...)
			}
		}
	}

	return structInfo
}

func (p *Parser) buildInterfaceInfo(name string, typ types.Type, pkgName string) *InterfaceInfo {

	// // 检查是否已经在处理此接口类型
	// for _, t := range p.processingStack {
	// 	if types.Identical(t, typ) {
	// 		return &InterfaceInfo{
	// 			Methods: make([]*VarInfo, 0),
	// 		}
	// 	}
	// }

	// p.processingStack = append(p.processingStack, typ)
	// defer func() {
	// 	p.processingStack = p.processingStack[:len(p.processingStack)-1]
	// }()

	interfaceInfo := &InterfaceInfo{
		Methods: make([]*VarInfo, 0),
	}

	var interfaceType *types.Interface
	switch t := typ.(type) {
	case *types.Interface:
		interfaceType = t
	case *types.Named:
		if underlying, ok := t.Underlying().(*types.Interface); ok {
			interfaceType = underlying
		}
	case *types.Alias:
		if underlying, ok := types.Unalias(t).(*types.Interface); ok {
			interfaceType = underlying
		}
	}

	if interfaceType == nil {
		return interfaceInfo
	}

	for i := 0; i < interfaceType.NumMethods(); i++ {
		method := interfaceType.Method(i)
		if !method.Exported() {
			continue
		}

		methodInfo := &VarInfo{
			VarType: VarTypeFunc,
			CommonInfo: &CommonInfo{
				Name:          method.Name(),
				PackageName:   pkgName,
				IsExported:    method.Exported(),
				Type:          method.Type(),
				TypeName:      p.getTypeName(method.Type()),
				BasicTypeName: p.getBasicTypeName(method.Type()),
				GoTypeName:    p.toGoType(method.Type(), method.Name()),
				LuaTypeName:   p.toLuaType(method.Type(), method.Name()),
			},
		}

		if sig, ok := method.Type().(*types.Signature); ok {
			methodInfo.FuncInfo = p.buildFuncInfoFromSignature(sig, pkgName)
		}

		interfaceInfo.Methods = append(interfaceInfo.Methods, methodInfo)
	}

	return interfaceInfo
}

func (p *Parser) buildArrayInfo(name string, typ types.Type, pkgName string) *ArrayInfo {

	// // 检查是否已经在处理此数组类型
	// for _, t := range p.processingStack {
	// 	if types.Identical(t, typ) {
	// 		return &ArrayInfo{}
	// 	}
	// }

	// p.processingStack = append(p.processingStack, typ)
	// defer func() {
	// 	p.processingStack = p.processingStack[:len(p.processingStack)-1]
	// }()

	itemInfo := &VarInfo{
		VarType: VarTypeVar,
		CommonInfo: &CommonInfo{
			Name:          name,
			PackageName:   pkgName,
			Type:          typ,
			TypeName:      p.getTypeName(typ),
			BasicTypeName: p.getBasicTypeName(typ),
			GoTypeName:    p.toGoType(typ, name),
			LuaTypeName:   p.toLuaType(typ, name),
		},
	}

	p.identificationValueInfo(itemInfo, name, typ, pkgName)

	arrayInfo := &ArrayInfo{
		ItemInfo: itemInfo,
	}

	// _ = length

	return arrayInfo
}

func (p *Parser) buildFuncInfo(name string, typ types.Type, pkgName string) *FuncInfo {
	sig, ok := typ.(*types.Signature)
	if !ok {
		return &FuncInfo{}
	}

	return p.buildFuncInfoFromSignature(sig, pkgName)
}

func (p *Parser) buildFuncInfoFromSignature(sig *types.Signature, pkgName string) *FuncInfo {
	funcInfo := &FuncInfo{
		ParamsInfo:  make([]*VarInfo, 0),
		ResultsInfo: make([]*VarInfo, 0),
		IsVariadic:  sig.Variadic(),
	}

	params := sig.Params()
	for i := 0; i < params.Len(); i++ {
		param := params.At(i)
		paramInfo := &VarInfo{
			VarType: VarTypeVar,
			CommonInfo: &CommonInfo{
				Name:          param.Name(),
				PackageName:   pkgName,
				Type:          param.Type(),
				TypeName:      p.getTypeName(param.Type()),
				BasicTypeName: p.getBasicTypeName(param.Type()),
			},
		}
		if sig.Variadic() && i == params.Len()-1 {
			paramInfo.CommonInfo.Name = "..." + param.Name()
		}
		paramInfo.CommonInfo.GoTypeName = p.toGoType(paramInfo.CommonInfo.Type, paramInfo.CommonInfo.Name)
		paramInfo.CommonInfo.LuaTypeName = p.toLuaType(paramInfo.CommonInfo.Type, paramInfo.CommonInfo.Name)
		p.identificationValueInfo(paramInfo, param.Name(), param.Type(), pkgName)
		funcInfo.ParamsInfo = append(funcInfo.ParamsInfo, paramInfo)
	}

	results := sig.Results()
	for i := 0; i < results.Len(); i++ {
		result := results.At(i)
		resultInfo := &VarInfo{
			VarType: VarTypeVar,
			CommonInfo: &CommonInfo{
				Name:          result.Name(),
				PackageName:   pkgName,
				Type:          result.Type(),
				TypeName:      p.getTypeName(result.Type()),
				BasicTypeName: p.getBasicTypeName(result.Type()),
				GoTypeName:    p.toGoType(result.Type(), result.Name()),
				LuaTypeName:   p.toLuaType(result.Type(), result.Name()),
			},
		}
		p.identificationValueInfo(resultInfo, result.Name(), result.Type(), pkgName)
		funcInfo.ResultsInfo = append(funcInfo.ResultsInfo, resultInfo)
	}

	return funcInfo
}

func (p *Parser) buildPointerInfo(name string, typ types.Type, pkgName string) *PointerInfo {

	// // 检查是否已经在处理此指针类型
	// for _, t := range p.processingStack {
	// 	if types.Identical(t, typ) {
	// 		return &PointerInfo{}
	// 	}
	// }

	// p.processingStack = append(p.processingStack, typ)
	// defer func() {
	// 	p.processingStack = p.processingStack[:len(p.processingStack)-1]
	// }()

	// pointerType, ok := typ.(*types.Pointer)
	// if !ok {
	// 	return &PointerInfo{}
	// }

	// elemType := pointerType.Elem()
	elemInfo := &VarInfo{
		VarType: VarTypeVar,
		CommonInfo: &CommonInfo{
			Name:          name,
			PackageName:   pkgName,
			Type:          typ,
			TypeName:      p.getTypeName(typ),
			BasicTypeName: p.getBasicTypeName(typ),
			GoTypeName:    p.toGoType(typ, name),
			LuaTypeName:   p.toLuaType(typ, name),
		},
	}

	p.identificationValueInfo(elemInfo, name, typ, pkgName)

	return &PointerInfo{
		ElemInfo: elemInfo,
	}
}

func (p *Parser) getUnderlyingType(t types.Type) string {
	switch t := t.(type) {
	case *types.Basic:
		return t.Name()
	case *types.Alias:
		return p.getUnderlyingType(types.Unalias(t))
	case *types.Named:
		// if _, ok := t.Underlying().(*types.Basic); ok {
		// 	return "struct"
		// }
		underlying := t.Underlying()
		switch underlying.(type) {
		case *types.Basic:
			return "struct"
		case *types.Slice:
			return "interface"
		case *types.Array:
			return "interface"
		case *types.Map:
			return "interface"
		}
		return p.getUnderlyingType(t.Underlying())
		// underlying := t.Underlying()
		// switch tt := underlying.(type) {
		// case *types.Named:
		// 	return p.getUnderlyingType(tt)
		// case *types.Struct:
		// 	return "struct"
		// case *types.Interface:
		// 	return "interface"
		// case *types.Basic:
		// 	return "struct"
		// }
	case *types.Struct:
		return "struct"
	case *types.Interface:
		return "interface"
	case *types.Pointer:
		return "*" + p.getUnderlyingType(t.Elem())
	case *types.Slice:
		return "[]" + p.getUnderlyingType(t.Elem())
	case *types.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), p.getUnderlyingType(t.Elem()))
	case *types.Map:
		return fmt.Sprintf("map[%s]%s", p.getUnderlyingType(t.Key()), p.getUnderlyingType(t.Elem()))
	case *types.Chan:
		return "chan"
	default:
		return "any"
	}
}

func (p *Parser) getTypeName(t types.Type) string {
	if t == nil {
		return "any"
	}

	switch tt := t.(type) {
	case *types.Basic:
		return tt.Name()
	case *types.Pointer:
		return "*" + p.getTypeName(tt.Elem())
	case *types.Slice:
		return "[]" + p.getTypeName(tt.Elem())
	case *types.Array:
		return fmt.Sprintf("[%d]%s", tt.Len(), p.getTypeName(tt.Elem()))
	case *types.Map:
		return fmt.Sprintf("map[%s]%s", p.getTypeName(tt.Key()), p.getTypeName(tt.Elem()))
	case *types.Chan:
		switch tt.Dir() {
		case types.SendOnly:
			return "chan<- " + p.getTypeName(tt.Elem())
		case types.RecvOnly:
			return "<-chan " + p.getTypeName(tt.Elem())
		default:
			return "chan " + p.getTypeName(tt.Elem())
		}
	case *types.Signature:
		return p.buildSignatureString(tt)
	case *types.Named:
		if tt.Obj() != nil {
			pkg := tt.Obj().Pkg()
			if pkg != nil {
				return pkg.Name() + "." + tt.Obj().Name()
			}
			return tt.Obj().Name()
		}
		return "any"
	case *types.Alias:
		return p.getTypeName(types.Unalias(t))
	case *types.Struct:
		return "struct"
	case *types.Interface:
		return "any"
	case *types.Tuple:
		var parts []string
		for i := 0; i < tt.Len(); i++ {
			parts = append(parts, p.getTypeName(tt.At(i).Type()))
		}
		return strings.Join(parts, ", ")
	default:
		return "any"
	}
}

func (p *Parser) getBasicTypeName(t types.Type) string {
	if t == nil {
		return "any"
	}
	switch tt := t.(type) {
	case *types.Basic:
		return tt.Name()
	case *types.Pointer:
		return "*" + p.getBasicTypeName(tt.Elem())
	case *types.Slice:
		return "[]" + p.getBasicTypeName(tt.Elem())
	case *types.Array:
		return fmt.Sprintf("[%d]%s", tt.Len(), p.getBasicTypeName(tt.Elem()))
	case *types.Map:
		return fmt.Sprintf("map[%s]%s", p.getBasicTypeName(tt.Key()), p.getBasicTypeName(tt.Elem()))
	case *types.Chan:
		switch tt.Dir() {
		case types.SendOnly:
			return "chan<- " + p.getBasicTypeName(tt.Elem())
		case types.RecvOnly:
			return "<-chan " + p.getBasicTypeName(tt.Elem())
		default:
			return "chan " + p.getBasicTypeName(tt.Elem())
		}
	case *types.Signature:
		return p.buildBasicSignatureString(tt)
	case *types.Named:
		return p.getBasicTypeName(t.Underlying())
	case *types.Alias:
		return p.getBasicTypeName(types.Unalias(t))
	case *types.Struct:
		return "struct"
	case *types.Interface:
		return "any"
	case *types.Tuple:
		var parts []string
		for i := 0; i < tt.Len(); i++ {
			parts = append(parts, p.getBasicTypeName(tt.At(i).Type()))
		}
		return strings.Join(parts, ", ")
	default:
		return "any"
	}
}

func (p *Parser) buildSignatureString(sig *types.Signature) string {
	var params []string
	paramsTuple := sig.Params()
	for i := 0; i < paramsTuple.Len(); i++ {
		params = append(params, p.getTypeName(paramsTuple.At(i).Type()))
	}

	var results []string
	resultsTuple := sig.Results()
	for i := 0; i < resultsTuple.Len(); i++ {
		results = append(results, p.getTypeName(resultsTuple.At(i).Type()))
	}

	paramStr := strings.Join(params, ", ")
	if sig.Variadic() && len(params) > 0 {
		paramStr = strings.Join(params[:len(params)-1], ", ")
		if len(params) > 1 {
			paramStr += ", "
		}
		paramStr += "..." + strings.TrimPrefix(params[len(params)-1], "[]")
	}

	resultStr := strings.Join(results, ", ")
	if len(results) > 1 {
		resultStr = "(" + resultStr + ")"
	}

	if len(results) == 0 {
		return fmt.Sprintf("func(%s)", paramStr)
	}
	return fmt.Sprintf("func(%s) %s", paramStr, resultStr)
}

func (p *Parser) buildBasicSignatureString(sig *types.Signature) string {
	var params []string
	paramsTuple := sig.Params()
	for i := 0; i < paramsTuple.Len(); i++ {
		params = append(params, p.getBasicTypeName(paramsTuple.At(i).Type()))
	}

	var results []string
	resultsTuple := sig.Results()
	for i := 0; i < resultsTuple.Len(); i++ {
		results = append(results, p.getBasicTypeName(resultsTuple.At(i).Type()))
	}

	paramStr := strings.Join(params, ", ")
	if sig.Variadic() && len(params) > 0 {
		paramStr = strings.Join(params[:len(params)-1], ", ")
		if len(params) > 1 {
			paramStr += ", "
		}
		paramStr += "..." + strings.TrimPrefix(params[len(params)-1], "[]")
	}

	resultStr := strings.Join(results, ", ")
	if len(results) > 1 {
		resultStr = "(" + resultStr + ")"
	}

	if len(results) == 0 {
		return fmt.Sprintf("func(%s)", paramStr)
	}
	return fmt.Sprintf("func(%s) %s", paramStr, resultStr)
}

func (p *Parser) getTypeNameFromExpr(expr ast.Expr, tpkg *types.Package) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return p.getTypeNameFromExpr(e.X, tpkg)
	case *ast.SelectorExpr:
		if ident, ok := e.X.(*ast.Ident); ok {
			return ident.Name + "." + e.Sel.Name
		}
		return e.Sel.Name
	default:
		if p.info != nil {
			if tv, ok := p.info.Types[expr]; ok {
				return p.getTypeName(tv.Type)
			}
		}
		return "unknown"
	}
}

func (p *Parser) GetGoTypeName(varInfo *VarInfo) string {
	var t = varInfo.CommonInfo.Type
	return p.toGoType(t, varInfo.CommonInfo.Name)
}

func (p *Parser) toGoType(t types.Type, name string) string {
	if named, ok := t.(*types.Named); ok {
		// if named.Obj().Pkg() != nil && named.Obj().Pkg().Name() != "" {
		// 	return named.Obj().Pkg().Name() + "." + named.Obj().Name()
		// }
		return named.Obj().Name()
	}

	switch t := t.(type) {
	case *types.Basic:
		return t.Name()
	case *types.Pointer:
		// return "*" + p.toGoType(t.Elem())
		return p.toGoType(t.Elem(), name)
	case *types.Slice:
		if strings.HasPrefix(name, "...") {
			return "..." + p.toGoType(t.Elem(), name)
		}
		return "[]" + p.toGoType(t.Elem(), name)
	case *types.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), p.toGoType(t.Elem(), name))
	case *types.Map:
		return fmt.Sprintf("map[%s]%s", p.toGoType(t.Key(), name), p.toGoType(t.Elem(), name))
	case *types.Chan:
		return fmt.Sprintf("chan %s", p.toGoType(t.Elem(), name))
	case *types.Struct:
		// return "struct{}"
		return types.TypeString(t, GoQualifier)
	case *types.Interface:
		// return "interface{}"
		return types.TypeString(t, GoQualifier)
	case *types.Signature:
		return types.TypeString(t, GoQualifier)
	case *types.Tuple:
		return "tuple"
	case *types.Alias:
		return p.toGoType(types.Unalias(t), name)
	default:
		return "any"
	}
}

func (p *Parser) GetLuaTypeName(varInfo *VarInfo) string {
	var t = varInfo.CommonInfo.Type
	return p.toLuaType(t, varInfo.CommonInfo.Name)
}

func (p *Parser) toLuaType(t types.Type, name string) string {
	if t.String() == "error" {
		return "string|nil"
	}

	switch t := t.(type) {
	case *types.Basic:
		return p.basicTypeToLua(t)
	case *types.Pointer:
		// return "userdata"
		if _, ok := t.Elem().(*types.Basic); ok {
			return "userdata"
		}
		return types.TypeString(t.Elem(), LuaQualifier)
	case *types.Slice:
		if t.String() == "[]byte" {
			return "string"
		} else {
			if strings.HasPrefix(name, "...") {
				return fmt.Sprintf("%s", strings.TrimPrefix(types.TypeString(t.Elem(), LuaQualifier), "*"))
			} else {
				return fmt.Sprintf("%s[]", strings.TrimPrefix(types.TypeString(t.Elem(), LuaQualifier), "*"))
			}
		}
	case *types.Array:
		if t.String() == "[]byte" {
			return "string"
		} else {
			if strings.HasPrefix(name, "...") {
				return fmt.Sprintf("%s", strings.TrimPrefix(types.TypeString(t.Elem(), LuaQualifier), "*"))
			} else {
				return fmt.Sprintf("%s[]", strings.TrimPrefix(types.TypeString(t.Elem(), LuaQualifier), "*"))
			}
		}
	case *types.Map:
		return "table"
	case *types.Chan:
		return "chan"
	case *types.Struct:
		// return "userdata"
		return types.TypeString(t, LuaQualifier)
	case *types.Interface:
		// return "userdata"
		return types.TypeString(t, LuaQualifier)
	case *types.Named:
		if b, ok := t.Underlying().(*types.Basic); ok {
			return p.toLuaType(b, name)
		}
		return types.TypeString(t, LuaQualifier)
	case *types.Signature:
		return "function"
	case *types.Tuple:
		return "table"
	case *types.Alias:
		if b, ok := types.Unalias(t).(*types.Basic); ok {
			return p.toLuaType(b, name)
		}
		return types.TypeString(t, LuaQualifier)
	default:
		return "any"
	}
}

func (p *Parser) basicTypeToLua(t *types.Basic) string {
	switch t.Kind() {
	case types.Bool, types.UntypedBool:
		return "boolean"
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64, types.UntypedInt, types.UntypedRune,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Uintptr, types.Float32, types.Float64, types.UntypedFloat:
		return "number"
	case types.String, types.UntypedString:
		return "string"
	case types.Invalid, types.UntypedNil:
		return "nil"
	default:
		return "any"
	}
}

func formatName(name string) string {
	name = strings.TrimPrefix(name, "*")
	if strings.Contains(name, ".") {
		name = strings.Split(name, ".")[1]
	}
	return name
}

func include[T any](value T, array []T, eq func(a T, b T) bool) bool {
	for _, v := range array {
		if eq(v, value) {
			return true
		}
	}
	return false
}

func deduplication[T any](array []T, eq func(a T, b T) bool) []T {
	var newArray = []T{}
	for _, v := range array {
		if !include(v, newArray, eq) {
			newArray = append(newArray, v)
		}
	}
	return newArray
}
