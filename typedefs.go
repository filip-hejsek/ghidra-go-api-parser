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
	TypeParams []string
	Flags      uint
}

func (fd FuncTypeDef) equals(other equalsI) bool {
	otherFD, ok := other.(FuncTypeDef)
	return ok && slices.Equal(fd.Params, otherFD.Params) &&
		slices.Equal(fd.Results, otherFD.Results) && slices.Equal(fd.TypeParams, otherFD.TypeParams) && fd.Flags == otherFD.Flags
}

func (fd FuncTypeDef) KindStr() string {
	return fd.Kind
}

func NewEmptyFuncTypeDef() FuncTypeDef {
	return FuncTypeDef{
		Kind: TypeDefKind_Func,
	}
}

func NewFuncTypeDef(Params []NameTypePair, Results []NameTypePair, TypeParams []string, Flags uint) FuncTypeDef {
	return FuncTypeDef{
		Kind:       TypeDefKind_Func,
		Params:     Params,
		Results:    Results,
		TypeParams: TypeParams,
		Flags:      Flags,
	}
}

// ----------------------------------------------------------------------------------
type StructDef struct {
	TypeDef    `json:"-"`
	Kind       string
	Fields     []NameTypePair
	TypeParams []string
}

func (sd StructDef) equals(other equalsI) bool {
	otherSD, ok := other.(StructDef)
	return ok && slices.Equal(sd.Fields, otherSD.Fields) && slices.Equal(sd.TypeParams, otherSD.TypeParams)
}

func (sd StructDef) KindStr() string {
	return sd.Kind
}

func NewEmptyStructDef() StructDef {
	return StructDef{
		Kind: TypeDefKind_Struct,
	}
}

func NewStructDef(Fields []NameTypePair, TypeParams []string) StructDef {
	return StructDef{
		Kind:       TypeDefKind_Struct,
		Fields:     Fields,
		TypeParams: TypeParams,
	}
}

//----------------------------------------------------------------------------------

type InterfaceDef struct {
	TypeDef `json:"-"`
	Kind    string
}

func (id InterfaceDef) equals(other equalsI) bool {
	_, ok := other.(InterfaceDef)
	return ok
}

func (id InterfaceDef) KindStr() string {
	return id.Kind
}

func NewInterfaceDef() InterfaceDef {
	return InterfaceDef{
		Kind: TypeDefKind_Interface,
	}
}

//----------------------------------------------------------------------------------

type AliasDef struct {
	TypeDef `json:"-"`
	Kind    string
	Target  string
}

func (ad AliasDef) equals(other equalsI) bool {
	otherAD, ok := other.(AliasDef)
	return ok && ad == otherAD
}

func (ad AliasDef) KindStr() string {
	return ad.Kind
}

func NewAliasDef(Target string) AliasDef {
	return AliasDef{
		Kind:   TypeDefKind_Alias,
		Target: Target,
	}
}

//----------------------------------------------------------------------------------

type BasicDef struct {
	TypeDef    `json:"-"`
	Kind       string
	DataType   string
	EnumValues map[string]string `json:"-"`
}

func NewBasicDef(DataType string) BasicDef {
	return BasicDef{
		Kind:     TypeDefKind_Basic,
		DataType: DataType,
	}
}

func (bd BasicDef) equals(other equalsI) bool {
	otherBD, ok := other.(BasicDef)
	return ok && bd.DataType == otherBD.DataType
}

func (bd BasicDef) KindStr() string {
	return bd.Kind
}

//----------------------------------------------------------------------------------
