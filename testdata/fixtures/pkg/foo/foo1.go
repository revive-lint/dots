package foo

import "github.com/revive-lint/dots/testdata/fixtures/pkg/foo/bar"

func foo() bar.Bar {
	var b bar.Bar
	return b
}
