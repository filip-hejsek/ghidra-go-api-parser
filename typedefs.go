package main

import "slices"

const (
	TypeDefKind_Struct    = "struct"
	TypeDefKind_Interface = "iface"
	TypeDefKind_Basic     = "basic"
	TypeDefKind_Alias     = "alias"
	TypeDefKind_Func      = "funcdef"
)

type TypeDef interface {
	equalsI
	KindStr() string
}

//----------------------------------------------------------------------------------

type FuncTypeDef struct {
	TypeDef    `json:"-"`
	Kind       string
	Params     []NameTypePair
	Results    []NameTypePair
	TypeParams []string `json:",omitempty"`
	Flags      uint     `json:",omitempty"`
	Position   string   `json:",omitempty"`
}

func (fd FuncTypeDef) equals(other equalsI) bool {
	otherFD, ok := other.(FuncTypeDef)
	return ok &&
		slices.Equal(fd.Params, otherFD.Params) &&
		slices.Equal(fd.Results, otherFD.Results) &&
		slices.Equal(fd.TypeParams, otherFD.TypeParams) &&
		fd.Flags == otherFD.Flags &&
		fd.Position == otherFD.Position
}

func (fd FuncTypeDef) KindStr() string {
	return fd.Kind
}

func NewEmptyFuncTypeDef() FuncTypeDef {
	return FuncTypeDef{
		Kind: TypeDefKind_Func,
	}
}

func NewFuncTypeDef(Params []NameTypePair, Results []NameTypePair, TypeParams []string, Flags uint, pos string) FuncTypeDef {
	return FuncTypeDef{
		Kind:       TypeDefKind_Func,
		Params:     Params,
		Results:    Results,
		TypeParams: TypeParams,
		Flags:      Flags,
		Position:   pos,
	}
}

// ----------------------------------------------------------------------------------
type StructDef struct {
	TypeDef    `json:"-"`
	Kind       string
	Fields     []NameTypePair `json:",omitempty"`
	TypeParams []string       `json:",omitempty"`
	Position   string         `json:",omitempty"`
}

func (sd StructDef) equals(other equalsI) bool {
	otherSD, ok := other.(StructDef)
	return ok &&
		slices.Equal(sd.Fields, otherSD.Fields) &&
		slices.Equal(sd.TypeParams, otherSD.TypeParams) &&
		sd.Position == otherSD.Position
}

func (sd StructDef) KindStr() string {
	return sd.Kind
}

func NewEmptyStructDef() StructDef {
	return StructDef{
		Kind: TypeDefKind_Struct,
	}
}

func NewStructDef(Fields []NameTypePair, TypeParams []string, pos string) StructDef {
	return StructDef{
		Kind:       TypeDefKind_Struct,
		Fields:     Fields,
		TypeParams: TypeParams,
		Position:   pos,
	}
}

//----------------------------------------------------------------------------------

type InterfaceDef struct {
	TypeDef  `json:"-"`
	Kind     string
	Position string `json:",omitempty"`
}

func (id InterfaceDef) equals(other equalsI) bool {
	otherId, ok := other.(InterfaceDef)
	return ok &&
		id.Position == otherId.Position
}

func (id InterfaceDef) KindStr() string {
	return id.Kind
}

func NewInterfaceDef(pos string) InterfaceDef {
	return InterfaceDef{
		Kind:     TypeDefKind_Interface,
		Position: pos,
	}
}

//----------------------------------------------------------------------------------

type AliasDef struct {
	TypeDef  `json:"-"`
	Kind     string
	Target   string
	Position string `json:",omitempty"`
}

func (ad AliasDef) equals(other equalsI) bool {
	otherAD, ok := other.(AliasDef)
	return ok &&
		ad.Target == otherAD.Target &&
		ad.Position == otherAD.Position
}

func (ad AliasDef) KindStr() string {
	return ad.Kind
}

func NewAliasDef(Target string, pos string) AliasDef {
	return AliasDef{
		Kind:     TypeDefKind_Alias,
		Target:   Target,
		Position: pos,
	}
}

//----------------------------------------------------------------------------------
