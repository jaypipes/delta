package cmp_test

import (
	"reflect"
	"testing"

	gogocmp "github.com/google/go-cmp/cmp"
	"github.com/jaypipes/delta/cmp"
)

var (
	ss1 = []string{
		"foo",
		"bar",
	}
	ss2 = []string{
		"bar",
		"baz",
	}
	ms1 = map[string]string{
		"foo": "bar",
		"baz": "bizzle",
	}
	ms2 = map[string]string{
		"bar":    "baz",
		"bizzle": "foo",
	}
)

func BenchmarkReflectDeepEqual_SliceString(b *testing.B) {
	for b.Loop() {
		_ = reflect.DeepEqual(ss1, ss2)
	}
}

func BenchmarkDeltaEqual_SliceString_NoOptions(b *testing.B) {
	for b.Loop() {
		_ = cmp.Equal(ss1, ss2)
	}
}

func BenchmarkDeltaEqual_SliceString_NoCast(b *testing.B) {
	for b.Loop() {
		_ = cmp.Equal(ss1, ss2, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_SliceString(b *testing.B) {
	for b.Loop() {
		_ = gogocmp.Equal(ss1, ss2)
	}
}

func BenchmarkReflectDeepEqual_MapScalar(b *testing.B) {
	for b.Loop() {
		_ = reflect.DeepEqual(ms1, ms2)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoOptions(b *testing.B) {
	for b.Loop() {
		_ = cmp.Equal(ms1, ms2)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoCast(b *testing.B) {
	for b.Loop() {
		_ = cmp.Equal(ms1, ms2, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_MapScalar(b *testing.B) {
	for b.Loop() {
		_ = gogocmp.Equal(ms1, ms2)
	}
}
