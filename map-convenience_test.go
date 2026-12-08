//go:build go1.27

package cli

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapConvenienceGenericCodecs(t *testing.T) {
	t.Run("Marshaller", mapConvenienceCase(
		(*ApplicationRequirement[NoOptions]).WithMarshallerMapFlag[marshallerConvenienceValue],
		(*CommandRequirement[NoOptions]).WithMarshallerMapFlag[marshallerConvenienceValue],
		(*ApplicationRequirement[NoOptions]).WithMarshallerMapArgument[marshallerConvenienceValue],
		(*CommandRequirement[NoOptions]).WithMarshallerMapArgument[marshallerConvenienceValue],
		[]string{"a=one", "b=two"}, map[string]marshallerConvenienceValue{"a": {Text: "one"}, "b": {Text: "two"}}))
	t.Run("Value", mapConvenienceCase(
		(*ApplicationRequirement[NoOptions]).WithValueMapFlag[flagReceiverValue],
		(*CommandRequirement[NoOptions]).WithValueMapFlag[flagReceiverValue],
		(*ApplicationRequirement[NoOptions]).WithValueMapArgument[flagReceiverValue],
		(*CommandRequirement[NoOptions]).WithValueMapArgument[flagReceiverValue],
		[]string{"a=one", "b=two"}, map[string]flagReceiverValue{"a": {Text: "one", Hidden: 1}, "b": {Text: "two", Hidden: 1}}))
}

type mapFactoryValue struct {
	text   string
	closes *int
}

func (this *mapFactoryValue) String() string { return this.text }
func (this *mapFactoryValue) Set(input string) error {
	this.text = input
	if input == "invalid" {
		return NewValidationErrorf("invalid map value")
	}
	return nil
}
func (this *mapFactoryValue) MarshalText() ([]byte, error) { return []byte(this.text), nil }
func (this *mapFactoryValue) UnmarshalText(input []byte) error {
	return this.Set(string(input))
}
func (this *mapFactoryValue) Close() error { *this.closes++; return nil }

func TestMapPointerFactoriesAndCleanup(t *testing.T) {
	for _, scope := range []string{"application", "command"} {
		for _, kind := range []string{"marshaller-flag", "value-flag", "marshaller-argument", "value-argument"} {
			t.Run(scope+"/"+kind, func(t *testing.T) {
				created, closed := 0, 0
				factory := func() *mapFactoryValue {
					created++
					return &mapFactoryValue{closes: &closed}
				}
				root := NewSimpleApplication("app").
					WithHelp(false)
				child := NewSimpleCommand("run")
				var prefix []string
				if scope == "command" {
					switch kind {
					case "marshaller-flag":
						child.WithMarshallerPMapFlag("values", factory)
					case "value-flag":
						child.WithValuePMapFlag("values", factory)
					case "marshaller-argument":
						child.WithMarshallerPMapArgument("values", factory)
					case "value-argument":
						child.WithValuePMapArgument("values", factory)
					}
					root.WithCommand(child)
					prefix = []string{"run"}
				} else {
					switch kind {
					case "marshaller-flag":
						root.WithMarshallerPMapFlag("values", factory)
					case "value-flag":
						root.WithValuePMapFlag("values", factory)
					case "marshaller-argument":
						root.WithMarshallerPMapArgument("values", factory)
					case "value-argument":
						root.WithValuePMapArgument("values", factory)
					}
				}
				app := root.MustCreate()
				defer func() { assert.NoError(t, app.Close()) }()
				assert.Zero(t, created, "Create must not acquire values")
				isFlag := kind == "marshaller-flag" || kind == "value-flag"
				for _, mode := range []string{"success", "duplicate", "resolve-error"} {
					created, closed = 0, 0
					pairs := []string{"a=one", "b=two"}
					if mode == "duplicate" {
						pairs[1] = "a=two"
					} else if mode == "resolve-error" {
						pairs[1] = "b=invalid"
					}
					args := slices.Clone(prefix)
					for _, pair := range pairs {
						if isFlag {
							pair = "--values=" + pair
						}
						args = append(args, pair)
					}
					invocation, err := app.Parse(nil, nil, args...)
					if mode != "success" {
						require.ErrorIs(t, err, ErrValidation)
						assert.Nil(t, invocation)
						assert.Equal(t, created, closed, "failed parses must release all acquired values")
						if mode == "duplicate" {
							assert.Zero(t, created, "duplicates must fail before resolution")
						} else {
							assert.Equal(t, 2, created)
						}
						continue
					}
					require.NoError(t, err)
					var value any
					if isFlag {
						_, value = invocation.Flag("values")
					} else {
						_, value = invocation.Argument(0)
					}
					values := value.(map[string]*mapFactoryValue)
					assert.Equal(t, "one", values["a"].text)
					assert.Equal(t, "two", values["b"].text)
					assert.NotSame(t, values["a"], values["b"])
					assert.Equal(t, 2, created)
					assert.Zero(t, closed)
					require.NoError(t, invocation.Close())
					require.NoError(t, invocation.Close())
					assert.Equal(t, 2, closed)
				}
			})
		}
	}
}
