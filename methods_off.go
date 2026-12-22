//go:build pongo2_nomethods

package pongo2

import "reflect"

// methodByName finds nothing: templates cannot call methods in this build.
func methodByName(reflect.Value, string) reflect.Value { return reflect.Value{} }
