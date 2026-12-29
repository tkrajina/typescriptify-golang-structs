package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGetGolangFileStructsSkipsInlineFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.go")
	source := `package models
type DashboardMetrics struct {
	BusinessDailyTotal struct { Monday float64 }
}
type (
	private struct{}
	Alias = DashboardMetrics
	InlineAlias = struct{ Field struct{ Count int } }
	Other struct{ DashboardMetrics }
)
type Last struct{}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := GetGolangFileStructs(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"DashboardMetrics", "private", "InlineAlias", "Other", "Last"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetGolangFileStructs() = %v, want %v", got, want)
	}
}
