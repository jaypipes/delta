package cmp_test

import (
	"math/rand"
	"reflect"
	"testing"

	gogocmp "github.com/google/go-cmp/cmp"
	"github.com/jaypipes/delta/cmp"
)

const (
	tinySize   = 2
	mediumSize = 100
	largeSize  = 10000
)

var (
	ss1Tiny   []string
	ss2Tiny   []string
	ss1Medium []string
	ss2Medium []string
	ss1Large  []string
	ss2Large  []string
	ms1Tiny   map[string]string
	ms2Tiny   map[string]string
	ms1Medium map[string]string
	ms2Medium map[string]string
	ms1Large  map[string]string
	ms2Large  map[string]string
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateRandomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func init() {
	ss1Tiny = make([]string, tinySize)
	ss2Tiny = make([]string, tinySize)
	ms1Tiny = make(map[string]string, tinySize)
	ms2Tiny = make(map[string]string, tinySize)
	for x := range tinySize {
		ss1Tiny[x] = generateRandomString(10)
		ms1Tiny[generateRandomString(5)] = generateRandomString(5)
		ss2Tiny[x] = generateRandomString(10)
		ms2Tiny[generateRandomString(5)] = generateRandomString(5)
	}
	ss1Medium = make([]string, mediumSize)
	ss2Medium = make([]string, mediumSize)
	ms1Medium = make(map[string]string, mediumSize)
	ms2Medium = make(map[string]string, mediumSize)
	for x := range mediumSize {
		ss1Medium[x] = generateRandomString(10)
		ms1Medium[generateRandomString(5)] = generateRandomString(5)
		ss2Medium[x] = generateRandomString(10)
		ms2Medium[generateRandomString(5)] = generateRandomString(5)
	}
	ss1Large = make([]string, largeSize)
	ss2Large = make([]string, largeSize)
	ms1Large = make(map[string]string, largeSize)
	ms2Large = make(map[string]string, largeSize)
	for x := range largeSize {
		ss1Large[x] = generateRandomString(10)
		ms1Large[generateRandomString(5)] = generateRandomString(5)
		ss2Large[x] = generateRandomString(10)
		ms2Large[generateRandomString(5)] = generateRandomString(5)
	}
}

func BenchmarkReflectDeepEqual_SliceString_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ss1Tiny, ss2Tiny)
	}
}

func BenchmarkDeltaEqual_SliceString_NoOptions_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Tiny, ss2Tiny)
	}
}

func BenchmarkDeltaEqual_SliceString_NoCast_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Tiny, ss2Tiny, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_SliceString_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ss1Tiny, ss2Tiny)
	}
}

func BenchmarkReflectDeepEqual_MapScalar_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ms1Tiny, ms2Tiny)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoOptions_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Tiny, ms2Tiny)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoCast_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Tiny, ms2Tiny, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_MapScalar_Tiny(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ms1Tiny, ms2Tiny)
	}
}

func BenchmarkReflectDeepEqual_SliceString_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ss1Medium, ss2Medium)
	}
}

func BenchmarkDeltaEqual_SliceString_NoOptions_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Medium, ss2Medium)
	}
}

func BenchmarkDeltaEqual_SliceString_NoCast_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Medium, ss2Medium, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_SliceString_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ss1Medium, ss2Medium)
	}
}

func BenchmarkReflectDeepEqual_MapScalar_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ms1Medium, ms2Medium)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoOptions_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Medium, ms2Medium)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoCast_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Medium, ms2Medium, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_MapScalar_Medium(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ms1Medium, ms2Medium)
	}
}

func BenchmarkReflectDeepEqual_SliceString_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ss1Large, ss2Large)
	}
}

func BenchmarkDeltaEqual_SliceString_NoOptions_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Large, ss2Large)
	}
}

func BenchmarkDeltaEqual_SliceString_NoCast_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ss1Large, ss2Large, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_SliceString_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ss1Large, ss2Large)
	}
}

func BenchmarkReflectDeepEqual_MapScalar_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = reflect.DeepEqual(ms1Large, ms2Large)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoOptions_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Large, ms2Large)
	}
}

func BenchmarkDeltaEqual_MapScalar_NoCast_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = cmp.Equal(ms1Large, ms2Large, cmp.NoCast)
	}
}

func BenchmarkGoGoCmpEqual_MapScalar_Large(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		_ = gogocmp.Equal(ms1Large, ms2Large)
	}
}
