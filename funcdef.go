package main

import (
	"slices"
)

const (
	FuncFlags_VarArg   uint = 1
	FuncFlags_Generic  uint = 2
	FuncFlags_Method   uint = 4
	FuncFlags_NoReturn uint = 8
)

type FuncDef struct {
	Params     []NameTypePair
	Results    []NameTypePair
	TypeParams []string
	Flags      uint
}

func (fd FuncDef) equals(other equalsI) bool {
	otherFD, ok := other.(FuncDef)
	return ok && slices.Equal(fd.Params, otherFD.Params) &&
		slices.Equal(fd.Results, otherFD.Results) && slices.Equal(fd.TypeParams, otherFD.TypeParams) && fd.Flags == otherFD.Flags
}
