// Package conv provides type conversion utility functions.
package conv

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

// Utils provides type conversion utility functions.
type Utils struct{}

// ToInt converts a string to int.
func (Utils) ToInt(s string) (int, error) {
	return strconv.Atoi(s)
}

// ToIntOr converts a string to int, returning default on error.
func (Utils) ToIntOr(s string, defaultVal int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToInt64 converts a string to int64.
func (Utils) ToInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// ToInt64Or converts a string to int64, returning default on error.
func (Utils) ToInt64Or(s string, defaultVal int64) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToUint converts a string to uint.
func (Utils) ToUint(s string) (uint, error) {
	v, err := strconv.ParseUint(s, 10, 64)
	return uint(v), err
}

// ToUintOr converts a string to uint, returning default on error.
func (Utils) ToUintOr(s string, defaultVal uint) uint {
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return defaultVal
	}
	return uint(v)
}

// ToFloat64 converts a string to float64.
func (Utils) ToFloat64(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}

// ToFloat64Or converts a string to float64, returning default on error.
func (Utils) ToFloat64Or(s string, defaultVal float64) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToBool converts a string to bool.
func (Utils) ToBool(s string) (bool, error) {
	return strconv.ParseBool(s)
}

// ToBoolOr converts a string to bool, returning default on error.
func (Utils) ToBoolOr(s string, defaultVal bool) bool {
	v, err := strconv.ParseBool(s)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToUintSlice converts a string slice to uint slice.
func (Utils) ToUintSlice(arr []string) []uint {
	result := make([]uint, 0, len(arr))
	for _, item := range arr {
		num, err := strconv.ParseUint(item, 10, 64)
		if err != nil {
			continue
		}
		result = append(result, uint(num))
	}
	return result
}

// ToInt64Slice converts a string slice to int64 slice.
func (Utils) ToInt64Slice(arr []string) []int64 {
	result := make([]int64, 0, len(arr))
	for _, item := range arr {
		num, err := strconv.ParseInt(item, 10, 64)
		if err != nil {
			continue
		}
		result = append(result, num)
	}
	return result
}

// ToStringSlice converts an int slice to string slice.
func (Utils) ToStringSlice(arr []int) []string {
	result := make([]string, len(arr))
	for i, v := range arr {
		result[i] = strconv.Itoa(v)
	}
	return result
}

// ToJSON converts a value to JSON bytes.
func (Utils) ToJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}

// ToJSONString converts a value to JSON string.
func (Utils) ToJSONString(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ToJSONPretty converts a value to pretty-printed JSON.
func (Utils) ToJSONPretty(v any) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FromJSON converts JSON bytes to a value.
func (Utils) FromJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// FromJSONString converts a JSON string to a value.
func (Utils) FromJSONString(data string, v any) error {
	return json.Unmarshal([]byte(data), v)
}

// StructToMap converts a struct to a map using JSON tags.
func (Utils) StructToMap(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// MapToStruct converts a map to a struct.
func (Utils) MapToStruct(m map[string]any, v any) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// ToString converts any value to string.
func (Utils) ToString(v any) string {
	if v == nil {
		return ""
	}

	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%v", val)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// Pointer returns a pointer to the value.
func Pointer[T any](v T) *T {
	return &v
}

// Value returns the value of a pointer, or zero value if nil.
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// ValueOr returns the value of a pointer, or the default if nil.
func ValueOr[T any](p *T, defaultVal T) T {
	if p == nil {
		return defaultVal
	}
	return *p
}

// IsNil checks if a value is nil (handles interface nil).
func (Utils) IsNil(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Slice, reflect.Chan, reflect.Func, reflect.Interface:
		return rv.IsNil()
	}
	return false
}
