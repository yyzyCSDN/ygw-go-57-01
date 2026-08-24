package validate

import (
	"fmt"

	"schemaregistry/internal/model"
	"schemaregistry/internal/ref"
)

const maxRefDepth = 8

// ValidateValues 按字段定义校验文档值；引用字段递归校验目标版本。
func ValidateValues(version model.Version, doc map[string]any, targets []model.RefTarget, resolver *ref.Resolver, depth int) []string {
	if depth > maxRefDepth {
		return []string{"ref nesting exceeds maximum depth"}
	}
	var issues []string
	for _, field := range version.Fields {
		value, present := doc[field.Name]
		if !present {
			if field.Required {
				issues = append(issues, fmt.Sprintf("missing required field %q", field.Name))
			}
			continue
		}
		if issue := checkType(field, value); issue != "" {
			issues = append(issues, fmt.Sprintf("field %q: %s", field.Name, issue))
			continue
		}
		if field.Type == model.TypeRef {
			target, ok := ref.FindTarget(targets, field.RefName())
			if !ok {
				issues = append(issues, fmt.Sprintf("field %q references unresolved schema %s", field.Name, field.RefName()))
				continue
			}
			targetVersion, ok := resolver.TargetVersion(target.Name, target.Version)
			if !ok {
				issues = append(issues, fmt.Sprintf("field %q references missing version %s", field.Name, target.Describe()))
				continue
			}
			nested, ok := value.(map[string]any)
			if !ok {
				issues = append(issues, fmt.Sprintf("field %q must be an object", field.Name))
				continue
			}
			nestedTargets := resolver.TargetsFor(targetVersion.Name)
			issues = append(issues, ValidateValues(targetVersion, nested, nestedTargets, resolver, depth+1)...)
		}
	}
	return issues
}

func checkType(field model.Field, value any) string {
	switch field.Type {
	case model.TypeString:
		if _, ok := value.(string); !ok {
			return "must be a string"
		}
	case model.TypeInt:
		switch value.(type) {
		case int, int64, float64:
		default:
			return "must be an integer"
		}
	case model.TypeBool:
		if _, ok := value.(bool); !ok {
			return "must be a boolean"
		}
	case model.TypeArray:
		if _, ok := value.([]any); !ok {
			return "must be an array"
		}
	case model.TypeObject:
		if _, ok := value.(map[string]any); !ok {
			return "must be an object"
		}
	case model.TypeRef:
		if _, ok := value.(map[string]any); !ok {
			return "must be an object"
		}
	}
	return ""
}
