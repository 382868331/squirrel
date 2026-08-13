package squirrel

import (
	"strings"
	"testing"
)

// TestTaskSQU03NilPointerIsNull is the hidden regression test for SQU03:
// a typed nil pointer wrapped in an interface{} value must be rendered as
// "key IS NULL" with an empty args list, instead of "key = ?" with the nil
// pointer treated as an ordinary placeholder argument.
func TestTaskSQU03NilPointerIsNull(t *testing.T) {
	var nilStr *string
	var nilInt *int
	var nilBool *bool
	var nilFloat *float64

	cases := []struct {
		key string
		val interface{}
	}{
		{"name", nilStr},
		{"id", nilInt},
		{"active", nilBool},
		{"score", nilFloat},
	}

	for _, tc := range cases {
		sql, args, err := Eq{tc.key: tc.val}.ToSql()
		if err != nil {
			t.Fatalf("key %q: unexpected error: %v", tc.key, err)
		}
		if len(args) != 0 {
			t.Fatalf("key %q: expected empty args for typed nil pointer, got %#v", tc.key, args)
		}
		want := tc.key + " IS NULL"
		if sql != want {
			t.Fatalf("key %q: expected %q, got %q", tc.key, want, sql)
		}
		if strings.Contains(sql, "= ?") {
			t.Fatalf("key %q: generated placeholder instead of IS NULL: %q", tc.key, sql)
		}
	}
}

// TestTaskSQU03NilInterfaceIsNull: a plain nil interface value must still
// render as "IS NULL" (this is the pre-existing behavior that must survive).
func TestTaskSQU03NilInterfaceIsNull(t *testing.T) {
	sql, args, err := Eq{"name": nil}.ToSql()
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 0 {
		t.Fatalf("expected empty args, got %#v", args)
	}
	if sql != "name IS NULL" {
		t.Fatalf("expected %q, got %q", "name IS NULL", sql)
	}
}

// TestTaskSQU03NonNilPointerStillPlaceholder: a non-nil pointer must still
// render as "= ?" with the pointer value passed as an argument.
func TestTaskSQU03NonNilPointerStillPlaceholder(t *testing.T) {
	name := "Name"
	sql, args, err := Eq{"name": &name}.ToSql()
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %#v", args)
	}
	if sql != "name = ?" {
		t.Fatalf("expected %q, got %q", "name = ?", sql)
	}
}
