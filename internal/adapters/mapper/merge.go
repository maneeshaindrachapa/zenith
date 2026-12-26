package mapper

import (
	"fmt"
	"reflect"
	"sort"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

type mergeKey struct {
	field int
	name  string
}

// MapSourcesToStruct merges decoded sources in order before mapping once.
// Later sources override earlier values, while nested objects merge recursively.
func (mapper Reflect) MapSourcesToStruct(sources []map[string]any, target any) error {
	merged := make(map[string]any)
	targetType := reflect.TypeOf(target)
	for i, source := range sources {
		var err error
		merged, err = mergeObject(merged, source, targetType, "")
		if err != nil {
			return fmt.Errorf("source %d: %w", i+1, err)
		}
	}
	return mapper.MapToStruct(merged, target)
}

// mergeObject applies overlay to base, resolving field aliases and rejecting
// ambiguous keys within the overlay. It updates base in place.
func mergeObject(base, overlay map[string]any, targetType reflect.Type, path string) (map[string]any, error) {
	for targetType != nil && targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	keys := make(map[mergeKey]string, len(base))
	for key := range base {
		id, _ := mergeIdentity(key, targetType)
		keys[id] = key
	}
	sorted := make([]string, 0, len(overlay))
	for key := range overlay {
		sorted = append(sorted, key)
	}
	sort.Strings(sorted)
	seen := make(map[mergeKey]string, len(overlay))
	for _, key := range sorted {
		id, childType := mergeIdentity(key, targetType)
		if previous, ok := seen[id]; ok {
			return nil, zenitherrors.NewInvalidValue(joinPath(path, key), fmt.Sprintf("ambiguous keys %q and %q", previous, key))
		}
		seen[id] = key
		value := overlay[key]
		previousKey, exists := keys[id]
		if object, ok := value.(map[string]any); ok {
			var old map[string]any
			if exists {
				old, _ = base[previousKey].(map[string]any)
			}
			if old == nil {
				old = make(map[string]any)
			}
			var err error
			value, err = mergeObject(old, object, childType, joinPath(path, key))
			if err != nil {
				return nil, err
			}
		}
		if exists {
			delete(base, previousKey)
		}
		base[key] = value
		keys[id] = key
	}
	return base, nil
}

// mergeIdentity identifies the exported target field for key, or falls back to
// its normalized name when no field matches.
func mergeIdentity(key string, targetType reflect.Type) (mergeKey, reflect.Type) {
	normalized := normalizeKey(key)
	if targetType != nil && targetType.Kind() == reflect.Struct {
		for i := 0; i < targetType.NumField(); i++ {
			field := targetType.Field(i)
			if field.PkgPath != "" {
				continue
			}
			for _, name := range fieldNames(field) {
				if normalizeKey(name) == normalized {
					return mergeKey{field: i}, field.Type
				}
			}
		}
	}
	return mergeKey{field: -1, name: normalized}, nil
}
