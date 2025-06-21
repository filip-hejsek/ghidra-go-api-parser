package main

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"
)

type NameTypePair struct {
	Name     string `json:",omitempty"`
	DataType string
}

func getDeclPosition(t types.Type) token.Pos {
	switch dt := t.(type) {
	case *types.Named:
		return dt.Obj().Pos()
	case *types.Alias:
		dt.Obj().Pos()
	case *types.TypeParam:
		dt.Obj().Pos()
	}
	return token.NoPos
}

func isAnonType(t types.Type) bool {
	switch dt := t.(type) {
	case *types.Alias, *types.Named, *types.Basic, *types.Pointer, *types.Array, *types.Map, *types.Chan, *types.Slice, *types.TypeParam:
		return dt == nil // is there a better way to avoid error because dt is not used?
	default:
		return true
	}
}

func getTypeName(t types.Type) string {
	switch dt := t.(type) {
	case *types.Named:
		obj := dt.Obj()
		if obj.Pkg() == nil {
			return obj.Name()
		}
		return fmt.Sprintf("%s.%s", obj.Pkg().Path(), obj.Name())

	case *types.Basic:
		return dt.String() // or dt.Name()
	case *types.Pointer:
		return "*" + getTypeName(dt.Elem())
	case *types.Slice:
		return "[]" + getTypeName(dt.Elem())
	case *types.Array:
		return fmt.Sprintf("[%d]%s", dt.Len(), getTypeName(dt.Elem()))
	case *types.Map:
		return fmt.Sprintf("map[%s]%s", getTypeName(dt.Key()), getTypeName(dt.Elem()))
	case *types.Interface:
		return anonInterfaceAsString(dt)
	case *types.Signature:
		return getFuncDeclAsString("", dt)
	case *types.Chan:
		elemName := getTypeName(dt.Elem())
		if dt.Dir() == types.RecvOnly {
			return "<-chan " + elemName
		} else if dt.Dir() == types.SendOnly {
			return "chan<- " + elemName
		} else {
			return "chan " + elemName
		}
	case *types.Struct:
		anonStructName := anonStructAsString(dt)
		return anonStructName
	case *types.Alias:
		return getTypeNameName(dt.Obj())
	case *types.TypeParam:
		return dt.String()
	default:
		_ = dt.(*types.Named)
		panic("unreachable")
	}
}

func getTypeNameName(tn *types.TypeName) string {
	pkg := tn.Pkg()
	if pkg == nil {
		// universe scope
		return tn.Name()
	}
	return fmt.Sprintf("%s.%s", pkg.Path(), tn.Name())
}

func anonStructAsString(anonStruct *types.Struct) string {
	// struct { x int32 }
	numFields := anonStruct.NumFields()
	if numFields == 0 {
		return "struct {}"
	}
	var sb strings.Builder
	sb.WriteString("struct { ")
	for fieldNum := range numFields {
		if fieldNum != 0 {
			sb.WriteString("; ")
		}
		field := anonStruct.Field(fieldNum)
		sb.WriteString(field.Name())
		sb.WriteString(" ")
		sb.WriteString(getTypeName(field.Type()))
	}
	sb.WriteString(" }")
	return sb.String()
}

func anonInterfaceAsString(iface *types.Interface) string {
	//"interface { F(bool) struct { x int32 }; F2(); F3(int, string) string }"
	numMethods := iface.NumMethods()
	if numMethods == 0 {
		return "interface {}"
	}
	var sb strings.Builder
	sb.WriteString("interface { ")
	for methodNum := range numMethods {
		if methodNum != 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(getAnonInterfaceMethodAsString(iface.Method(methodNum)))
	}
	sb.WriteString(" }")
	return sb.String()
}

func getAnonInterfaceMethodAsString(imethod *types.Func) string {
	if sig, ok := imethod.Type().(*types.Signature); ok {
		return getFuncDeclAsString(imethod.Name(), sig)
	}
	return "unexpected_interface_method_type_" + imethod.String()
}

func getFuncDeclAsString(funcName string, sig *types.Signature) string {
	var sb strings.Builder
	if funcName == "" {
		funcName = "func"
	}
	sb.WriteString(funcName + "(")
	paramCount := sig.Params().Len()
	for paramNum := range paramCount {
		param := sig.Params().At(paramNum)
		paramType := getTypeName(param.Type())
		if paramNum != 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(paramType)
	}
	sb.WriteString(")")
	resultCount := sig.Results().Len()
	for resultNum := range resultCount {
		result := sig.Results().At(resultNum)
		if resultNum != 0 {
			sb.WriteString(",")
		}
		sb.WriteString(" ")
		sb.WriteString(getTypeName(result.Type()))
	}
	return sb.String()
}
