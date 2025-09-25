package usecases

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// generateLicenseKey создаёт случайный ключ в формате MACH-XXXX-XXXX-XXXX
func generateLicenseKey() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())

	genPart := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = charset[rand.Intn(len(charset))]
		}
		return string(b)
	}

	return fmt.Sprintf("MACH-%s-%s-%s", genPart(4), genPart(4), genPart(4))
}

// canonicalJSON сериализует map в JSON с сортировкой ключей
func canonicalJSON(data map[string]interface{}) ([]byte, error) {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	ordered := make(map[string]interface{}, len(data))
	for _, k := range keys {
		ordered[k] = data[k]
	}

	b, err := json.Marshal(ordered)
	if err != nil {
		return nil, fmt.Errorf("canonicalJSON: failed to marshal canonical JSON: %w", err)
	}
	return b, nil
}
