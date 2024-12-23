package transport

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func assertEqual(t *testing.T, expected, actual interface{}) {
	if (expected == nil && actual == nil) || reflect.DeepEqual(expected, actual) {
		return
	}
	t.Helper()
	t.Errorf("Not equal:\nexpected: %#v\nactual  : %#v", expected, actual)
}

func requireNoError(t *testing.T, err error, args ...interface{}) {
	if err != nil {
		t.Helper()
		t.Fatalf("Received unexpected error:\n%+v\n%s", err, fmt.Sprint(args...))
	}
}

func requireErrorIs(t *testing.T, expected error, err error) {
	if !errors.Is(err, expected) {
		t.Helper()
		t.Fatalf("Error \"%v\" expected, but got:\n%+v", expected, err)
	}
}

func requireErrorNot(t *testing.T, notExpected error, err error) {
	if errors.Is(err, notExpected) {
		t.Helper()
		t.Fatalf("Error \"%v\" not expected, but got it:\n%+v", notExpected, err)
	}
}

func requireErrorAs(t *testing.T, expected any, err error) {
	//goland:noinspection GoErrorsAs
	if !errors.As(err, expected) {
		t.Helper()
		t.Fatalf("Error \"%T\" expected, but got:\n%+v", expected, err)
	}
}

func requireError(t *testing.T, err error) {
	if err == nil {
		t.Helper()
		t.Fatalf("An error is expected but got nil")
	}
}
