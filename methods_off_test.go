//go:build pongo2_nomethods

package pongo2

import "testing"

type methodTestUser struct{ Name string }

func (methodTestUser) Secret() string { return "secret" }

func TestTemplatesCannotCallMethods(t *testing.T) {
	ctx := Context{
		"user":  methodTestUser{Name: "Ada"},
		"greet": func(name string) string { return "Hi " + name },
	}
	for template, want := range map[string]string{
		"{{ user.Secret }}":      "",
		"{{ user.Name }}":        "Ada",
		"{{ greet(user.Name) }}": "Hi Ada", // functions in the context still work
	} {
		got, err := Must(FromString(template)).Execute(ctx)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v; want %q", template, got, err, want)
		}
	}
}
