package zstd

import (
	"fmt"
	"reflect"
	"testing"
)

func assertEqual(t testing.TB, expected, actual interface{}) {
	if (expected == nil && actual == nil) || reflect.DeepEqual(expected, actual) {
		return
	}
	t.Helper()
	t.Errorf("Not equal:\nexpected: %#v\nactual  : %#v", expected, actual)
}

func requireNoError(t testing.TB, err error, args ...interface{}) {
	if err != nil {
		t.Helper()
		t.Fatalf("Received unexpected error:\n%+v\n%s", err, fmt.Sprint(args...))
	}
}
