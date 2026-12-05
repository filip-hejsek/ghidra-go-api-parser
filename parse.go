//go:debug gotypesalias=1

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

func parseDiscardFuncBody(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
	//fmt.Printf("parse func bodies: %s\n", filename)
	f, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, err
	}

	for _, decl := range f.Decls {
		if funcDecl, ok := decl.(*ast.FuncDecl); ok {
			funcDecl.Body = nil
		}
	}

	return f, nil
}

func (pkg *pkgData) typeExists(name string) bool {
	if name == "" {
		return false
	}
	if _, exists := pkg.Types[name]; exists {
		return true
	}
	return false
}

func (pkg *pkgData) processSignature(sig *types.Signature) {
	pkg.processTup(sig.Params())
	pkg.processTup(sig.Results())
}

func (pkg *pkgData) processTup(tup *types.Tuple) {
	for i := range tup.Len() {
		pkg.processType(tup.At(i).Type())
	}
}

func (pkg *pkgData) processIntEnumConst(constDef *types.Const) {
	if enumType, ok := constDef.Type().(*types.Named); ok {
		enumName := getTypeName(enumType)
		enumVals, ok := pkg.EnumValues[enumName]
		if !ok {
			enumVals = make(map[string]string)
			pkg.EnumValues[enumName] = enumVals
		}
		enumVals[constDef.Name()] = fmt.Sprint(constDef.Val())
	}
}

func (pkg *pkgData) processObject(obj types.Object) {
	//fmt.Printf("processObject: %s - %s, %T: %s\n", getTypeName(obj.Type()), obj.Type(), obj, obj)

	switch obj := obj.(type) {
	case *types.Func:
		pkg.processFunc(obj)
	case *types.TypeName:
		pkg.processType(obj.Type())
	case *types.Builtin:
		// nothing
	case *types.Const:
		if basicType, ok := obj.Type().Underlying().(*types.Basic); ok && (basicType.Info()&types.IsInteger) != 0 {
			pkg.processIntEnumConst(obj)
		}
	case types.Object:
		// mainly global var decls
	default:
		// nothing
	}
}

func (pkg *pkgData) processFunc(f *types.Func) {
	name := f.FullName()
	//fmt.Printf("processFunc: %s: %s\n", name, f)
	if _, alreadyPresent := pkg.Funcs[name]; !alreadyPresent {
		pkg.Funcs[name] = *NewFuncDef(f, pkg.getSourcePosition(f.Pos()))
		pkg.processSignature(f.Type().(*types.Signature))
	}
}

func (pkg *pkgData) processType(origType types.Type) {
	//fmt.Printf("processType %s(%T)(isanon=%t)=%s\n", getTypeName(origType), origType, isAnonType(origType), origType)

	if _, matches := origType.(*types.TypeParam); matches {
		// skip generics type param (eg. data type like "T")
		return
	}

	var skipMethods bool = false
	var typeParamList *types.TypeParamList
	var name string = ""
	var typeToRecurse = origType

	switch specificType := origType.(type) {
	case *types.Named:
		name = getTypeName(origType)
		typeParamList = specificType.TypeParams()
		typeToRecurse = specificType.Underlying()
	case *types.Alias:
		name = getTypeName(origType)
	case *types.Struct, *types.Interface, *types.Signature:
		// generate an anon name for struct/iface/sig.
		name = getTypeName(origType)
	}

	if pkg.typeExists(name) {
		// don't reprocess same named type
		//fmt.Printf("skip %s\n", name)
		return
	}

	pos := pkg.getTypeSourcePosition(origType)

	switch t := typeToRecurse.(type) {
	case *types.Alias:
		//fmt.Printf("alias %s %s\n", name, t.Rhs())
		aliasTP := typeParamsListToSlice(t.TypeParams())
		if len(aliasTP) != 0 {
			//fmt.Println("alias type params: ", aliasTP)
		}
		rhsType := t.Rhs()
		rhsName := getTypeName(rhsType)
		//fmt.Printf("processAlias: %s=%s(%T)\n", name, rhsName, rhsType)
		// TODO: use aliasType.typeArgs / typeParams
		pkg.Types[name] = NewAliasDef(rhsName, pkg.getTypeSourcePosition(t))

		pkg.processType(rhsType)

	case *types.Basic:
		if name != "" {
			// should only get here for a named basic types, not undecorated basic types
			pkg.Types[name] = NewAliasDef(t.Name(), pkg.getTypeSourcePosition(origType))
			//fmt.Printf("newbasic: %s=%s, orig=%s(%T)\n", name, t.Name(), origType, origType)
		}
	case *types.Struct:
		pkg.processStruct(name, t, typeParamList, pos)
	case *types.Interface:
		pkg.processInterface(name, t)
		//skipMethods = true
	case *types.Pointer:
		pkg.processType(t.Elem())
		if name != "" {
			pkg.Types[name] = NewAliasDef(getTypeName(t), pos)
		}
	case *types.Array:
		pkg.processType(t.Elem())
		if name != "" {
			pkg.Types[name] = NewAliasDef(getTypeName(t), pos)
		}
	case *types.Slice:
		pkg.processType(t.Elem())
		if name != "" {
			pkg.Types[name] = NewAliasDef(getTypeName(t), pos)
		}
	case *types.Map:
		pkg.processType(t.Key())
		pkg.processType(t.Elem())
		if name != "" {
			pkg.Types[name] = NewAliasDef(getTypeName(t.Underlying()), pos)
		}
	case *types.Chan:
		pkg.processType(t.Elem())
	case *types.Signature:
		pkg.processFuncdef(name, t, pos)
	default:
		fmt.Printf("unhandled type %s(%T), %s\n", name, t, t)
		//_ = tt.Underlying().(*types.Basic)
	}

	if _, matches := origType.(*types.Named); !skipMethods && matches {
		//fmt.Printf("processType methods %s(%T)\n", origType, origType)
		pkg.processMethods(origType)
	}
}

func (pkg *pkgData) getTypeSourcePosition(t types.Type) string {
	switch t := t.(type) {
	case *types.Named:
		return pkg.getSourcePosition(t.Obj().Pos())
	case *types.Alias:
		return pkg.getSourcePosition(t.Obj().Pos())
	}
	return ""
}

func (pkg *pkgData) getSourcePosition(pos token.Pos) string {
	position := pkg.parseConfig.Fset.Position(pos)
	posStr := position.String()
	if posStr == "-" {
		return ""
	} else if cutStr, found := strings.CutPrefix(posStr, sourceRoot); found {
		return "$GOROOT/" + cutStr
	} else if cutStr, found := strings.CutPrefix(posStr, goModCacheDir); found {
		if toolChainStr, found2 := strings.CutPrefix(cutStr, "golang.org/toolchain@"); found2 {
			// with 1.24+, catch when golang toolchain source is is compiled under the mod directory and coerce it to look like it was under GOROOT
			srcSlashStr := string(os.PathSeparator) + "src" + string(os.PathSeparator)
			slashIndex := strings.Index(toolChainStr, srcSlashStr)
			if slashIndex >= 0 {
				return "$GOROOT/" + toolChainStr[slashIndex+len(srcSlashStr):]
			}
		} else {
			return "$GOMODROOT/" + cutStr
		}
	}
	return ""
}

// false if method comes from embedded struct field
func selfMethod(objT types.Type, f types.Object) bool {
	recvT := f.Type().(*types.Signature).Recv().Type()

	return types.Identical(recvT, objT) || types.Identical(recvT, types.NewPointer(objT))
}

func (pkg *pkgData) processMethods(t types.Type) {
	for _, method := range typeutil.IntuitiveMethodSet(t, nil) {
		methodObj := method.Obj()
		//fmt.Printf("processMethods: %s(%T), method=%s\n", t, t, methodObj)
		//if selfMethod(t, methodO) {
		pkg.processMethod(methodObj)
		//}
	}
}

func (pkg *pkgData) processMethod(method types.Object) {
	// A method reached through an instantiated type (e.g. HashTrieMap[any, any])
	// has no receiver type params, but is recorded under the same name as the
	// generic method, so whichever form is seen first (or merged last) would win.
	// Always describe the generic method declaration instead.
	if f, ok := method.(*types.Func); ok {
		method = f.Origin()
	}
	sig := method.Type().(*types.Signature)
	recvT := sig.Recv().Type()

	if aliasType, ok := recvT.(*types.Alias); ok {
		// this controls how a method defined for AliasType ("type AliasType = BaseType", and "func (AliasType) foo()")
		// as just being defined as "func (BaseType) foo()" instead of refering to the AliasType
		recvT = aliasType.Rhs()
	}

	var methodflags uint = 0
	var recvName string

	switch specificRecvT := recvT.(type) {
	case *types.Pointer:
		// pointer receiver: {pkg}.(*{receiver_type}).{method_name}, e.g main.(*base).xyzzy
		methodflags = FuncFlags_Method
		recvName = fmt.Sprintf("(%s)", getTypeName(specificRecvT))
	// case *types.Interface:
	// 	// 'interface' receiver (ie. fake recv string, doesn't happen in real life): {pkg}.(ifacename).{method_name}
	// 	methodflags = FuncFlags_InterfaceFunc
	// 	recvName = fmt.Sprintf("(%s)", getTypeName(specificRecvT))
	case *types.Named:
		if _, isIFace := specificRecvT.Underlying().(*types.Interface); isIFace {
			methodflags = FuncFlags_InterfaceFunc
			recvName = fmt.Sprintf("(%s)", getTypeName(specificRecvT))
		} else {
			// value receiver: {pkg}.{receiver_type}.{method_name}, e.g main.base.xyzzy
			methodflags = FuncFlags_Method
			recvName = specificRecvT.Obj().Name() // don't use full package path string for the recv name because the method's package name will already be directly in front of this name
		}
	default:
		//fmt.Print("sdfasdf")
	}
	// we are not constructing the pkg path for the recv type based on the method obj info... hopefully it won't be in conflict
	var pkgPath = ""
	if method.Pkg() != nil {
		pkgPath = method.Pkg().Path() + "."
	}
	methodName := fmt.Sprintf("%s%s.%s", pkgPath, recvName, method.Name())

	if _, alreadyExists := pkg.Funcs[methodName]; alreadyExists {
		return
	}

	// receiver type params (generic receiver type) followed by the method's own
	// type params (generic methods, Go 1.27+)
	typeParams := append(typeParamsListToSlice(sig.RecvTypeParams()), typeParamsListToSlice(sig.TypeParams())...)

	recvVarName := sig.Recv().Name()
	if recvVarName == "" || recvVarName == "_" {
		recvVarName = "self"
	}

	baseParams := tupToSlice(sig.Params())
	realParams := make([]NameTypePair, 1, len(baseParams)+1)
	realParams[0] = NameTypePair{
		Name:     recvVarName,
		DataType: getTypeName(recvT),
	}
	realParams = append(realParams, baseParams...)

	results := tupToSlice(sig.Results())

	if len(typeParams) != 0 {
		methodflags |= FuncFlags_Generic
	}

	pkg.Funcs[methodName] = FuncDef{
		Params:     realParams,
		Results:    results,
		TypeParams: typeParams,
		Flags:      methodflags,
	}

	//pkg.processSignature(sig)
}

func (pkg *pkgData) processInterface(name string, iface *types.Interface) {
	pkg.Types[name] = NewInterfaceDef("")
	for i := range iface.NumMethods() {
		method := iface.Method(i)
		pkg.processSignature(method.Signature())
	}
}

func (pkg *pkgData) processStruct(name string, structType *types.Struct, typeParams *types.TypeParamList, pos string) {
	// put empty placeholder in global lookup map to avert recursion
	pkg.Types[name] = NewEmptyStructDef()

	numFields := structType.NumFields()
	fields := make([]NameTypePair, numFields)
	for i := range numFields {
		field := structType.Field(i)
		fields[i] = NameTypePair{
			Name:     field.Name(),
			DataType: getTypeName(field.Origin().Type()),
		}
		pkg.processType(field.Origin().Type())
	}

	pkg.Types[name] = NewStructDef(fields, typeParamsListToSlice(typeParams), pos)
}

func (pkg *pkgData) processFuncdef(name string, sig *types.Signature, pos string) {
	pkg.Types[name] = NewEmptyFuncTypeDef()

	pkg.processTup(sig.Params())
	pkg.processTup(sig.Results())

	pkg.Types[name] = NewFuncTypeDef(tupToSlice(sig.Params()), tupToSlice(sig.Results()), typeParamsListToSlice(sig.TypeParams()), 0, pos)
}

func typeParamsListToSlice(typeParams *types.TypeParamList) []string {
	if typeParams == nil {
		return []string{}
	}
	tParamsArr := make([]string, typeParams.Len())
	//fmt.Println("type params found: ", typeParams.Len())

	for i := range typeParams.Len() {
		tParamsArr[i] = typeParams.At(i).String()
	}

	return tParamsArr
}

func tupToSlice(tup *types.Tuple) []NameTypePair {
	tupLen := tup.Len()
	out := make([]NameTypePair, tupLen)
	for i := range tupLen {
		param := tup.At(i)

		out[i] = NameTypePair{
			Name:     param.Name(),
			DataType: getTypeName(param.Origin().Type()),
		}
	}

	return out
}
