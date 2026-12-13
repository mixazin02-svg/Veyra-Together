package main

import (
	"os"
	"testing"
)

func TestRestore(t *testing.T) {
	root := os.Getenv("TOGETHER_TEST_ROOT")
	if root == "" {
		t.Skip("requires a disposable portable package")
	}
	if _, err := restore(root); err != nil {
		t.Fatal(err)
	}
}
