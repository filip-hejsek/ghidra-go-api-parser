package main

import (
	"go/types"
	"maps"

	"golang.org/x/tools/go/packages"
)

type buildInfo struct {
	arch string
	path string
}

type pkgArch struct {
	pkg         *types.Package
	parseConfig *packages.Config
	arch        string
}

type pkgData struct {
	Funcs map[string]FuncDef
	Types map[string]TypeDef

	// TODO: enumvalues are captured but not used in pkg arch merge / splitting
	EnumValues map[string]map[string]string `json:"-"` // EnumValues[enumName] -> map[enumValName] -> enumValValueStr

	parseConfig *packages.Config
}

type pkgDataArch struct {
	pkgD        *pkgData
	arch        string
	packageName string
}

func NewEmptyPkgData() *pkgData {
	return &pkgData{
		Funcs:      make(map[string]FuncDef),
		Types:      make(map[string]TypeDef),
		EnumValues: make(map[string]map[string]string),
	}
}

func (pa *pkgArch) NewPkgData() *pkgData {
	return &pkgData{
		Funcs:       make(map[string]FuncDef),
		Types:       make(map[string]TypeDef),
		EnumValues:  make(map[string]map[string]string),
		parseConfig: pa.parseConfig,
	}
}

func (p *pkgData) Clone() *pkgData {
	return &pkgData{
		Funcs:      maps.Clone(p.Funcs),
		Types:      maps.Clone(p.Types),
		EnumValues: maps.Clone(p.EnumValues),
	}
}

// get pkgData with definitions existing in both pkg And y
func (p *pkgData) And(y *pkgData) *pkgData {
	return &pkgData{
		Funcs: MapAnd(p.Funcs, y.Funcs),
		Types: MapAnd(p.Types, y.Types),
		//EnumValues: MapAnd(p.EnumValues, y.EnumValues),
	}
}

// in-place and
func (p *pkgData) AndIn(y *pkgData) {
	MapAndIn(p.Funcs, y.Funcs)
	MapAndIn(p.Types, y.Types)
}

// return map with key-value pairs from pkg that do not have an equal pair in y
func (pkg *pkgData) AndNot(y *pkgData) *pkgData {
	return &pkgData{
		Funcs: MapAndNot(pkg.Funcs, y.Funcs),
		Types: MapAndNot(pkg.Types, y.Types),
	}
}

// in-place version of andNot
func (pkg *pkgData) AndNotIn(y *pkgData) {
	MapAndNotIn(pkg.Funcs, y.Funcs)
	MapAndNotIn(pkg.Types, y.Types)
}

// return merged map with both x and y
func (pkg *pkgData) Merge(y *pkgData) *pkgData {
	return &pkgData{
		Funcs: MapMerge(pkg.Funcs, y.Funcs),
		Types: MapMerge(pkg.Types, y.Types),
	}
}

// in-place version of merge
func (pkg *pkgData) MergeIn(y *pkgData) {
	maps.Copy(pkg.Funcs, y.Funcs)
	maps.Copy(pkg.Types, y.Types)
}

// remove keys existing in y from pkg
func (pkg *pkgData) Not(y *pkgData) *pkgData {
	return &pkgData{
		Funcs: mapNot(pkg.Funcs, y.Funcs),
		Types: mapNot(pkg.Types, y.Types),
	}
}

func (pkg *pkgData) NotIn(y *pkgData) {
	mapNotIn(pkg.Funcs, y.Funcs)
	mapNotIn(pkg.Types, y.Types)
}

func (pkg *pkgData) empty() bool {
	return (len(pkg.Funcs) + len(pkg.Types)) == 0
}
