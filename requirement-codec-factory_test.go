package cli

import (
	"errors"
	"testing"

	"github.com/echocat/cli4g/codec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequirementCodecFactoryIsDeferredAndLastSetterWins(t *testing.T) {
	for _, kind := range []string{"flag", "argument"} {
		for _, selected := range []string{"factory", "codec"} {
			t.Run(kind+"/"+selected, func(t *testing.T) {
				root := NewSimpleApplication("app").
					WithHelp(false)
				calls := 0
				factory := func() (codec.Codec[string, string], error) { calls++; return codec.NewString(), nil }
				var args []string
				if kind == "flag" {
					flag := NewFlag(codec.NewString(), "value").
						WithCodecFactory(factory)
					if selected == "codec" {
						flag.WithCodec(codec.NewString())
					}
					root.WithFlag(flag)
					args = []string{"--value=input"}
				} else {
					argument := NewArgument(codec.NewString(), "value").
						WithCodecFactory(factory)
					if selected == "codec" {
						argument.WithCodec(codec.NewString())
					}
					root.WithArgument(argument)
					args = []string{"input"}
				}
				assert.Zero(t, calls)
				app, err := root.Create()
				require.NoError(t, err)
				defer func() { assert.NoError(t, app.Close()) }()
				expected := 0
				if selected == "factory" {
					expected = 1
				}
				assert.Equal(t, expected, calls)
				for range 2 {
					invocation, err := app.Parse(nil, nil, args...)
					require.NoError(t, err)
					require.NoError(t, invocation.Close())
				}
				assert.Equal(t, expected, calls, "Parse must use the captured codec, not its schema factory")
			})
		}
	}
}

func TestRequirementCodecFactoryErrorsAndNilResults(t *testing.T) {
	primary := errors.New("schema factory failed")
	for _, kind := range []string{"flag", "argument"} {
		for _, failure := range []string{"error", "nil"} {
			t.Run(kind+"/"+failure, func(t *testing.T) {
				root := NewSimpleApplication("app").
					WithHelp(false)
				factory := func() (codec.Codec[string, string], error) {
					if failure == "error" {
						return nil, primary
					}
					return nil, nil
				}
				if kind == "flag" {
					root.WithFlag(NewFlag[string, string](nil, "value").
						WithCodecFactory(factory))
				} else {
					root.WithArgument(NewArgument[string, string](nil, "value").
						WithCodecFactory(factory))
				}
				var app *Application[NoOptions]
				var err error
				require.NotPanics(t, func() { app, err = root.Create() })
				assert.Nil(t, app)
				if failure == "error" {
					require.ErrorIs(t, err, primary)
				} else {
					require.ErrorIs(t, err, codec.ErrInvalid)
				}
				require.ErrorContains(t, err, "value")
			})
		}
	}
}
