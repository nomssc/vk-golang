package solution

import (
	"fmt"
	"reflect"
)

func I2s(data, out any) error {
	target := reflect.ValueOf(out)
	if target.Kind() != reflect.Ptr || target.IsNil() {
		return fmt.Errorf("out must be a non-nil pointer")
	}

	if data == nil {
		return nil
	}

	elem := target.Elem()

	switch elem.Kind() {
	case reflect.Struct:
		m, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("expected map[string]any for struct, got %T", data)
		}

		tt := elem.Type()

		for i := 0; i < tt.NumField(); i++ {
			field := tt.Field(i)

			if !field.IsExported() {
				continue
			}

			val, ok := m[field.Name]
			if !ok {
				continue
			}

			err := I2s(val, elem.Field(i).Addr().Interface())
			if err != nil {
				return err
			}
		}
	case reflect.Int:
		num, ok := data.(float64)
		if !ok {
			return fmt.Errorf("expected float64 for int, got %T", data)
		}

		elem.SetInt(int64(num))
	case reflect.String:
		s, ok := data.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", data)
		}

		elem.SetString(s)
	case reflect.Bool:
		boo, ok := data.(bool)
		if !ok {
			return fmt.Errorf("expected bool, got %T", data)
		}

		elem.SetBool(boo)
	case reflect.Slice:
		ss, ok := data.([]any)
		if !ok {
			return fmt.Errorf("expected slice, got %T", data)
		}

		tt := reflect.MakeSlice(elem.Type(), len(ss), len(ss))

		for i, s := range ss {
			err := I2s(s, tt.Index(i).Addr().Interface())
			if err != nil {
				return err
			}
		}

		elem.Set(tt)
	default:
		return fmt.Errorf("unsupported type: %s", elem.Kind())
	}

	return nil
}
