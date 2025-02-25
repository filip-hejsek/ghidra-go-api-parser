//go:debug gotypesalias=1

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

func parseDiscardFuncBody(fset *token.FileSet, filename string, src []byte) (*ast.File, error) {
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

func (pkg *pkgData) processFunc(obj *types.Func) {

	name := obj.FullName()
	if _, ok := pkg.Funcs[name]; ok {
		return
	}

	sig := obj.Type().(*types.Signature)
	var funcflags uint = 0
	if sig.Variadic() {
		funcflags |= FuncFlags_VarArg
	}
	typeParams := typeParamsListToSlice(sig.TypeParams())
	if len(typeParams) != 0 {
		funcflags |= FuncFlags_Generic
	}
	if noReturnFuncs.Contains(name) {
		funcflags |= FuncFlags_NoReturn
	}

	pkg.Funcs[name] = FuncDef{
		Params:     tupToSlice(sig.Params()),
		Results:    tupToSlice(sig.Results()),
		TypeParams: typeParams,
		Flags:      funcflags,
	}

	pkg.processSignature(sig)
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
	switch obj := obj.(type) {
	case *types.Func:
		pkg.processFunc(obj)
	case *types.TypeName:
		pkg.processTypeName(obj)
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

func (pkg *pkgData) processTypeName(tn *types.TypeName) {
	pkg.processType(tn.Type())
}

func (pkg *pkgData) processNamedType(name string, tt types.Type) {
	if _, ok := pkg.Types[name]; ok {
		// don't reprocess same type
		return
	}
	if strings.Contains(name, "*Pointer") {
		fmt.Println("atomic pointer")
	}

	typeToProcess := tt
	var typeParamList *types.TypeParamList
	if namedT, ok := typeToProcess.(*types.Named); ok {
		typeToProcess = namedT.Underlying()
		typeParamList = namedT.TypeParams()
	}
	if typeParamList != nil {
		//fmt.Println("sdf")
	}

	var skipMethods bool = false
	switch t := typeToProcess.(type) {
	case *types.Alias:
		aliasTP := typeParamsListToSlice(t.TypeParams())
		if len(aliasTP) != 0 {
			fmt.Println("alias type params: ", aliasTP)
		}
		pkg.processAlias(name, t)
		skipMethods = true
	case *types.Basic:
		pkg.processBasic(name, t)
	case *types.Struct:
		pkg.processStruct(name, t, typeParamList)
	case *types.Interface:
		pkg.processInterface(name, t)
		skipMethods = true
	case *types.Pointer:
		pkg.processType(t.Elem())
	case *types.Array:
		pkg.processType(t.Elem())
	case *types.Slice:
		pkg.processType(t.Elem())
	case *types.Map:
		pkg.processType(t.Key())
		pkg.processType(t.Elem())
	case *types.Chan:
		pkg.processType(t.Elem())
	case *types.Signature:
		pkg.processFuncdef(name, t)
	default:
		_ = tt.Underlying().(*types.Basic)
	}

	if !skipMethods {
		pkg.processMethods(tt)
	}
}

func (pkg *pkgData) processType(t types.Type) {
	switch dt := t.(type) {
	case *types.TypeParam:
		// skip generics type param (eg. data type like "T")
	default:
		tname := getTypeName(dt)
		pkg.processNamedType(tname, t)

	}
}

func (pkg *pkgData) processBasic(name string, t *types.Basic) {
	if name == t.Name() {
		// don't bother to record the identity of a normal basic type
		return
	}
	pkg.Types[name] = NewBasicDef(t.Name())
}

func (pkg *pkgData) processAlias(name string, t *types.Alias) {
	rhsType := t.Rhs()
	rhsName := getTypeName(rhsType)

	pkg.Types[name] = NewAliasDef(rhsName)
}

// false if method comes from embedded struct field
func selfMethod(objT types.Type, f types.Object) bool {
	recvT := f.Type().(*types.Signature).Recv().Type()

	return types.Identical(recvT, objT) || types.Identical(recvT, types.NewPointer(objT))
}

func (pkg *pkgData) processMethods(t types.Type) {
	for _, method := range typeutil.IntuitiveMethodSet(t, nil) {
		methodO := method.Obj()
		if selfMethod(t, methodO) {
			pkg.processMethod(methodO)
		}
	}
}

func (pkg *pkgData) processMethod(method types.Object) {
	sig := method.Type().(*types.Signature)
	recvT := sig.Recv().Type()
	recvVarName := sig.Recv().Name()
	if recvVarName == "" || recvVarName == "_" {
		recvVarName = "self"
	}

	var recvName string
	if t, ok := recvT.Underlying().(*types.Pointer); ok {
		// pointer receiver: {pkg}.(*{receiver_type}).{method_name}, e.g main.(*base).xyzzy
		recvName = fmt.Sprintf("(*%s)", t.Elem().(*types.Named).Obj().Name())
	} else {
		// value receiver: {pkg}.{receiver_type}.{method_name}, e.g main.base.xyzzy
		recvName = recvT.(*types.Named).Obj().Name()
	}

	methodName := fmt.Sprintf("%s.%s.%s", method.Pkg().Path(), recvName, method.Name())

	recvTypeParams := typeParamsListToSlice(sig.RecvTypeParams())
	//typeParams := typeParamsListToSlice(sig.TypeParams())

	baseParams := tupToSlice(sig.Params())
	realParams := make([]NameTypePair, 1, len(baseParams)+1)
	realParams[0] = NameTypePair{
		Name:     recvVarName,
		DataType: getTypeName(recvT),
	}
	realParams = append(realParams, baseParams...)

	results := tupToSlice(sig.Results())

	var methodflags uint = FuncFlags_Method
	if len(recvTypeParams) != 0 {
		methodflags |= FuncFlags_Generic
	}

	pkg.Funcs[methodName] = FuncDef{
		Params:     realParams,
		Results:    results,
		TypeParams: recvTypeParams,
		Flags:      methodflags,
	}

	//pkg.processSignature(sig)
}

func (pkg *pkgData) processInterface(name string, iface *types.Interface) {
	pkg.Types[name] = NewInterfaceDef()
	for i := range iface.NumMethods() {
		method := iface.Method(i)
		pkg.processSignature(method.Signature())
	}
}

func (pkg *pkgData) processStruct(name string, obj *types.Struct, typeParams *types.TypeParamList) {
	// put empty placeholder in global lookup map to avert recursion
	pkg.Types[name] = NewEmptyStructDef()

	numFields := obj.NumFields()
	fields := make([]NameTypePair, numFields)
	for i := range numFields {
		field := obj.Field(i)
		fields[i] = NameTypePair{
			Name:     field.Name(),
			DataType: getTypeName(field.Origin().Type()),
		}
		pkg.processType(field.Origin().Type())
	}

	pkg.Types[name] = NewStructDef(fields, typeParamsListToSlice(typeParams))
}

func (pkg *pkgData) processFuncdef(name string, sig *types.Signature) {
	pkg.Types[name] = NewEmptyFuncTypeDef()

	pkg.processTup(sig.Params())
	pkg.processTup(sig.Results())

	pkg.Types[name] = NewFuncTypeDef(tupToSlice(sig.Params()), tupToSlice(sig.Results()), typeParamsListToSlice(sig.TypeParams()), 0)
}

func typeParamsListToSlice(typeParams *types.TypeParamList) []string {
	if typeParams == nil {
		return []string{}
	}
	tParamsArr := make([]string, typeParams.Len())
	fmt.Println("type params found: ", typeParams.Len())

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
