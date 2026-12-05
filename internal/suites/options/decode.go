package options

import (
	"fmt"
	"reflect"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"k8s.io/apimachinery/pkg/api/resource"
)

func DecodeKey(key string, out any) error {
	return viper.UnmarshalKey(key, out, ErrorUnused, DecodeHooks())
}

// ErrorUnused is a viper.DecoderConfigOption that sets the ErrorUnused field
// to true.
func ErrorUnused(d *mapstructure.DecoderConfig) {
	d.ErrorUnused = true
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
