package main

import (
	"go/types"
	"slices"
)

const (
	FuncFlags_VarArg        uint = 1
	FuncFlags_Generic       uint = 2
	FuncFlags_Method        uint = 4
	FuncFlags_NoReturn      uint = 8
	FuncFlags_InterfaceFunc uint = 16
)

type FuncDef struct {
	Params     []NameTypePair `json:",omitempty"`
	Results    []NameTypePair `json:",omitempty"`
	TypeParams []string       `json:",omitempty"`
	Flags      uint           `json:",omitempty"`
	Position   string         `json:",omitempty"`
}

func NewFuncDef(funcObj *types.Func, pos string) *FuncDef {

	name := funcObj.FullName()
	sig := funcObj.Type().(*types.Signature)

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

	return &FuncDef{
		Params:     tupToSlice(sig.Params()),
		Results:    tupToSlice(sig.Results()),
		TypeParams: typeParams,
		Flags:      funcflags,
		Position:   pos,
	}
}

func (fd FuncDef) equals(other equalsI) bool {
	otherFD, ok := other.(FuncDef)
	return ok &&
		slices.Equal(fd.Params, otherFD.Params) &&
		slices.Equal(fd.Results, otherFD.Results) &&
		slices.Equal(fd.TypeParams, otherFD.TypeParams) &&
		fd.Flags == otherFD.Flags &&
		fd.Position == otherFD.Position
}
