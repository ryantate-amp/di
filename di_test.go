package di

import (
	"errors"
	"testing"
)

func TestCheckNilDoesNotPanic(t *testing.T) {
	Check(nil)
}

func TestCheckErrorPanics(t *testing.T) {
	want := errors.New("db: connection refused")
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		got, ok := r.(error)
		if !ok || got != want {
			t.Fatalf("expected %v, got %v", want, r)
		}
	}()
	Check(want)
}

func TestMustReturnsValue(t *testing.T) {
	got := Must(42, nil)
	if got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}

func TestMustPanicsOnError(t *testing.T) {
	want := errors.New("redis: LOADING")
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		got, ok := r.(error)
		if !ok || got != want {
			t.Fatalf("expected %v, got %v", want, r)
		}
	}()
	Must(0, want)
}

func TestMustWorksWithPointers(t *testing.T) {
	type DB struct{ Name string }
	got := Must(&DB{Name: "prod"}, nil)
	if got.Name != "prod" {
		t.Fatalf("expected prod, got %s", got.Name)
	}
}

func TestMustWorksWithInterfaces(t *testing.T) {
	got := Must[any]("hello", nil)
	if got != "hello" {
		t.Fatalf("expected hello, got %v", got)
	}
}
