package mapper

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

// mergeEnvironment applies recognized process environment variables after data.
// It resolves aliases by field identity, rejects conflicting values, and leaves
// the supplied data unchanged.
func mergeEnvironment(data map[string]any, targetType reflect.Type, prefix string) (map[string]any, error) {
	if strings.TrimSpace(prefix) == "" || strings.Contains(prefix, "=") {
		return nil, zenitherrors.NewInvalidValue("", "environment prefix must be non-empty and cannot contain '='")
	}
	if !strings.HasSuffix(prefix, "_") {
		prefix += "_"
	}

	overlay := make(map[string]any)
	for _, entry := range os.Environ() {
		name, value, _ := strings.Cut(entry, "=")
		key, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		segments := strings.Split(key, "__")
		identities := make([]mergeKey, 0, len(segments))
		parentTypes := make([]reflect.Type, 0, len(segments))
		fieldType := targetType
		for _, segment := range segments {
			for fieldType != nil && fieldType.Kind() == reflect.Pointer {
				fieldType = fieldType.Elem()
			}
			id, childType := mergeIdentity(segment, fieldType)
			if id.field < 0 {
				fieldType = nil
				break
			}
			identities = append(identities, id)
			parentTypes = append(parentTypes, fieldType)
			fieldType = childType
		}
		if fieldType == nil {
			continue
		}
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		var decoded any = value
		if fieldType.Kind() == reflect.Slice && !reflect.PointerTo(fieldType).Implements(textUnmarshalerType) {
			var items []any
			if err := json.Unmarshal([]byte(value), &items); err != nil || items == nil {
				return nil, zenitherrors.NewInvalidValue(strings.Join(segments, "."), "environment value must be a JSON array")
			}
			decoded = items
		}
		object := overlay
		for i, segment := range segments {
			for existing := range object {
				id, _ := mergeIdentity(existing, parentTypes[i])
				if id == identities[i] {
					segment = existing
					break
				}
			}
			existing, exists := object[segment]
			if i == len(segments)-1 {
				if exists {
					return nil, zenitherrors.NewInvalidValue(segment, "conflicting environment values")
				}
				object[segment] = decoded
				break
			}
			if !exists {
				next := make(map[string]any)
				object[segment] = next
				object = next
				continue
			}
			next, ok := existing.(map[string]any)
			if !ok {
				return nil, zenitherrors.NewInvalidValue(segment, "conflicting environment values")
			}
			object = next
		}
	}
	if len(overlay) == 0 {
		return data, nil
	}
	merged, err := mergeObject(make(map[string]any), data, targetType, "")
	if err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}
	return mergeObject(merged, overlay, targetType, "")
}
