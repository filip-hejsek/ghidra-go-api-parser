package main

import (
	"log"
	"maps"
	"slices"
)

type equalsI interface {
	equals(equalsI) bool
}

type Set[T comparable] struct {
	m map[T]struct{}
}

type stack[T any] struct {
	l []T
}

func (s Set[T]) Contains(e T) bool {
	_, ok := s.m[e]
	return ok
}

func makeSet[T comparable](arr []T) Set[T] {
	m := make(map[T]struct{})
	for _, e := range arr {
		m[e] = struct{}{}
	}
	return Set[T]{m: m}
}

func (s *stack[T]) pushMultipleRev(l []T) {
	// reverse sorted order, to pop in "the right" order
	slices.Reverse(l)
	s.l = append(s.l, l...)
}

func (s *stack[T]) push(e T) {
	s.l = append(s.l, e)
}

func (s *stack[T]) pop() (T, bool) {
	var top T
	size := len(s.l)
	if size == 0 {
		return top, false
	}

	top = s.l[size-1]
	s.l = s.l[:size-1]
	return top, true
}

func check(err error) {
	if err != nil {
		log.Panicln(err)
	}
}

func check1[T any](arg1 T, err error) T {
	check(err)
	return arg1
}

func MapAnd[V equalsI](x, y map[string]V) map[string]V {
	out := make(map[string]V)
	if len(x) > len(y) {
		// swap to iterate over shorter map
		// (order is irrelevant here)
		x, y = y, x
	}
	for name, xV := range x {
		if yV, ok := y[name]; ok && xV.equals(yV) {
			out[name] = xV
		}
	}

	return out
}

func MapAndIn[V equalsI](x, y map[string]V) {
	for name, xV := range x {
		if yV, ok := y[name]; !(ok && xV.equals(yV)) {
			delete(x, name)
		}
	}
}

func MapAndNot[V equalsI](x, y map[string]V) map[string]V {
	out := make(map[string]V)
	for name, xV := range x {
		if yV, ok := y[name]; !(ok && xV.equals(yV)) {
			out[name] = xV
		}
	}

	return out
}

func MapAndNotIn[V equalsI](x, y map[string]V) {
	for name, xV := range x {
		if yV, ok := y[name]; ok && xV.equals(yV) {
			delete(x, name)
		}
	}
}

func MapMerge[T any](x, y map[string]T) map[string]T {
	out := maps.Clone(x)
	maps.Copy(out, y)
	return out
}

func mapNot[T any](x, y map[string]T) map[string]T {
	out := make(map[string]T)
	for k, v := range x {
		if _, ok := y[k]; !ok {
			out[k] = v
		}
	}

	return out
}

func mapNotIn[T any](x, y map[string]T) {
	for k := range y {
		delete(x, k)
	}
}
