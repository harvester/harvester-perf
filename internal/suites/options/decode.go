package options

import (
	"fmt"
	"reflect"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"k8s.io/apimachinery/pkg/api/resource"
)

func DecodeKey(key string, out any) error {
	return viper.UnmarshalKey(key, out, ErrorUnused, TagNames, Squash, DecodeHooks())
}

// ErrorUnused is a viper.DecoderConfigOption that sets the ErrorUnused field
// to true.
func ErrorUnused(d *mapstructure.DecoderConfig) {
	d.ErrorUnused = true
}

// TagNames is a viper.DecoderConfigOption that sets the TagName field. These are
// tags that mapstructure reads for field names. The first matching non-empty tag
// will be used.
func TagNames(d *mapstructure.DecoderConfig) {
	d.TagName = "mapstructure,yaml"
}

// Squash is a viper.DecoderConfigOption that sets the Squash field to true. It
// squashes embedded structs.
func Squash(d *mapstructure.DecoderConfig) {
	d.Squash = true
}

// DecodeHooks returns a viper.DecodeHooks that includes custom
// decode hooks for resource.Quantity, and viper's default time.Duration, and
// string slices hooks.
func DecodeHooks() viper.DecoderConfigOption {
	return viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
		StringToQuantityHookFunc(),
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
	))
}

// StringToQuantityHookFunc returns a mapstructure.DecodeHookFuncType that
// converts strings to resource.Quantity. It is used in viper's decoder
// configuration to handle Kubernetes resource.Quantity types.
func StringToQuantityHookFunc() mapstructure.DecodeHookFuncType {
	return func(f, t reflect.Type, data any) (any, error) {
		// skip if it is not a resource.Quantity type
		if t != reflect.TypeFor[resource.Quantity]() {
			return data, nil
		}

		switch f.Kind() {
		case reflect.String:
			if data == "" {
				return resource.Quantity{}, nil
			}
			fallthrough
		case reflect.Int, reflect.Int64, reflect.Float64:
			return resource.ParseQuantity(fmt.Sprint(data))
		}
		return data, nil
	}
}
