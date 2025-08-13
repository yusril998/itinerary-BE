package utils

import (
	"encoding/json"
	"fmt"
	"strings"
)

// StructToString converts a struct to a JSON string.
func StructToString(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	jsonStr := string(b)
	jsonStr = strings.ReplaceAll(jsonStr, "\\", "")
	return jsonStr, nil
}

func CleanJSONResponse(raw string) (string, error) {
	// 1. Hilangkan triple backticks
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```jsonn")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")

	// 2. Hilangkan whitespace di awal/akhir
	raw = strings.TrimSpace(raw)

	// 3. Parse ulang ke map untuk validasi dan bersihin
	var temp interface{}
	if err := json.Unmarshal([]byte(raw), &temp); err != nil {
		return "", fmt.Errorf("invalid JSON after cleaning: %w", err)
	}

	// 4. Kembalikan dalam bentuk compact JSON
	clean, err := json.Marshal(temp)
	if err != nil {
		return "", err
	}

	return string(clean), nil
}
