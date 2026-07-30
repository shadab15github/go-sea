package main

import (
	"fmt"
	"os"

	"github.com/tidwall/gjson"
)

func runInspect(path, query string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if !gjson.ValidBytes(raw) {
		return fmt.Errorf("%s: not valid JSON", path)
	}

	res := gjson.GetBytes(raw, query)
	if !res.Exists() {
		return fmt.Errorf("path %q not found in %s", query, path)
	}

	if res.IsArray() {
		items := res.Array()
		keys := make([]string, 0, len(items))
		values := make(map[string]string, len(items))
		for i, item := range items {
			k := fmt.Sprintf("[%d]", i)
			keys = append(keys, k)
			values[k] = item.String()
		}
		renderKV(query, keys, values)
		return nil
	}

	fmt.Println(res.String())
	return nil
}
