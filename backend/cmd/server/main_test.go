package main

import (
	"strings"
	"testing"
)

func TestDatabaseTarget(t *testing.T) {
	got := databaseTarget("postgres://user:s3cret@db.example.com:6543/postgres?sslmode=require")
	if got != "db.example.com/postgres" {
		t.Errorf("got %q", got)
	}
	if strings.Contains(got, "s3cret") || strings.Contains(got, "user") {
		t.Errorf("秘密情報が含まれている: %q", got)
	}
	if got := databaseTarget("::bad::s3cret"); got != "unknown" {
		t.Errorf("got %q", got)
	}
}
