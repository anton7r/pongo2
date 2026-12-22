//go:build !pongo2_nomethods

package pongo2

import "reflect"

// methodByName finds the method a template calls. Looking methods up by a name
// that is only known at run time makes Go's linker keep every exported method
// of the program; the build tag pongo2_nomethods avoids that.
func methodByName(v reflect.Value, name string) reflect.Value { return v.MethodByName(name) }
