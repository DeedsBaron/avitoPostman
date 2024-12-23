package briefrpc

import "testing"

func requireNoError(t testing.TB, err error, message string, args ...any) {
	if err != nil {
		t.Logf("error: %v", err)
		t.Fatalf(message, args...)
	}
}
