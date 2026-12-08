//go:build go1.27

package cli

import "github.com/echocat/cli4g/codec"

// WithValueFlag adds a Set/String value flag, keeping T as the field/value type.
func (this *CommandRequirement[O]) WithValueFlag[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*FlagRequirement[T, []string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[T, []string], error) {
		return codec.NewValue[T, TP]()
	}, name, configure...))
}

// WithValuePFlag adds a Set/String flag with a fresh pointer factory.
func (this *CommandRequirement[O]) WithValuePFlag[T codec.Value](name string, factory func() T, configure ...func(*FlagRequirement[T, []string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[T, []string], error) {
		return codec.NewValueP(factory)
	}, name, configure...))
}

// WithValueSliceFlag adds a standard repeated slice flag of Set/String values.
func (this *CommandRequirement[O]) WithValueSliceFlag[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*FlagRequirement[[]T, [][]string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[[]T, [][]string], error) {
		return codec.NewValueSlice[T, TP]()
	}, name, configure...))
}

// WithValuePSliceFlag adds a repeated slice flag of factory-created pointers.
func (this *CommandRequirement[O]) WithValuePSliceFlag[T codec.Value](name string, factory func() T, configure ...func(*FlagRequirement[[]T, [][]string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[[]T, [][]string], error) {
		return codec.NewValuePSlice(factory)
	}, name, configure...))
}

// WithValueArgument adds a positional Set/String value argument.
func (this *CommandRequirement[O]) WithValueArgument[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*ArgumentRequirement[T, []string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[T, []string], error) {
		return codec.NewValue[T, TP]()
	}, name, configure...))
}

// WithValuePArgument adds a positional value with a fresh pointer factory.
func (this *CommandRequirement[O]) WithValuePArgument[T codec.Value](name string, factory func() T, configure ...func(*ArgumentRequirement[T, []string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[T, []string], error) {
		return codec.NewValueP(factory)
	}, name, configure...))
}

// WithValueSliceArgument adds a final variadic slice of Set/String values.
func (this *CommandRequirement[O]) WithValueSliceArgument[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*ArgumentRequirement[[]T, [][]string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[[]T, [][]string], error) {
		return codec.NewValueSlice[T, TP]()
	}, name, configure...))
}

// WithValuePSliceArgument adds a final variadic slice of factory-created pointers.
func (this *CommandRequirement[O]) WithValuePSliceArgument[T codec.Value](name string, factory func() T, configure ...func(*ArgumentRequirement[[]T, [][]string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[[]T, [][]string], error) {
		return codec.NewValuePSlice(factory)
	}, name, configure...))
}

func (this *CommandRequirement[O]) WithValueMapFlag[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*FlagRequirement[map[string]T, map[string][]string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[map[string]T, map[string][]string], error) {
		return codec.NewValueMap[T, TP]()
	}, name, configure...))
}

func (this *CommandRequirement[O]) WithValuePMapFlag[T codec.Value](name string, factory func() T, configure ...func(*FlagRequirement[map[string]T, map[string][]string])) *CommandRequirement[O] {
	return this.WithFlag(newConfiguredFlagFactory(func() (codec.Codec[map[string]T, map[string][]string], error) {
		return codec.NewValuePMap(factory)
	}, name, configure...))
}

func (this *CommandRequirement[O]) WithValueMapArgument[T any, TP interface {
	*T
	codec.Value
}](name string, configure ...func(*ArgumentRequirement[map[string]T, map[string][]string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[map[string]T, map[string][]string], error) {
		return codec.NewValueMap[T, TP]()
	}, name, configure...))
}

func (this *CommandRequirement[O]) WithValuePMapArgument[T codec.Value](name string, factory func() T, configure ...func(*ArgumentRequirement[map[string]T, map[string][]string])) *CommandRequirement[O] {
	return this.WithArgument(newConfiguredArgumentFactory(func() (codec.Codec[map[string]T, map[string][]string], error) {
		return codec.NewValuePMap(factory)
	}, name, configure...))
}
