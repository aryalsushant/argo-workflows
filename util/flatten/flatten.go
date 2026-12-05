package flatten

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

// toMap converts in to a map via JSON. Numbers are decoded as json.Number so
// they keep their original digits; decoding them as float64 would print large
// values in scientific notation (e.g. 1e+06), which the server cannot parse.
func toMap(in any) map[string]any {
	out := make(map[string]any)
	data, err := json.Marshal(in)
	if err != nil {
		return out
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	_ = decoder.Decode(&out)
	return out
}

func flattenWithPrefix(in map[string]any, out map[string]string, prefix string) {
	for k, v := range in {
		if v == nil {
			continue
		}
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			flattenWithPrefix(toMap(v), out, prefix+k+".")
		default:
			out[prefix+k] = fmt.Sprintf("%v", v)
		}
	}
}

// Flatten converts a struct into a map[string]string using dot-notation.
// E.g. listOptions.continue="10"
func Flatten(in any) map[string]string {
	out := make(map[string]string)
	flattenWithPrefix(toMap(in), out, "")
	return out
}
