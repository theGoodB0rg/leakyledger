package server

import (
	"io/fs"

	"github.com/theGoodB0rg/leakyledger/internal/auth"
)

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func newSessionToken() string { return auth.NewSessionToken() }
