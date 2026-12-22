//go:build !pongo2_nomethods

package pongo2

// methodCalls lets templates call methods. Looking methods up by a name that is
// only known at run time makes Go's linker keep every exported method of the
// program; the build tag pongo2_nomethods avoids that.
const methodCalls = true
