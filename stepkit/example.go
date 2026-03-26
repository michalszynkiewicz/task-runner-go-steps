package stepkit

import (
	"fmt"
	"strings"

	"github.com/invopop/jsonschema"
)

// ExampleYAML generates an example YAML snippet from a JSON Schema.
// It uses defaults, enum values, and type information to produce
// realistic placeholder values, with descriptions as comments.
func ExampleYAML(schema *jsonschema.Schema) string {
	var b strings.Builder
	props := resolveProperties(schema)
	writeObject(&b, props, schema, "")
	return b.String()
}

func writeObject(b *strings.Builder, props *jsonschema.Schema, root *jsonschema.Schema, indent string) {
	if props == nil || props.Properties == nil {
		return
	}
	for pair := props.Properties.Oldest(); pair != nil; pair = pair.Next() {
		name := pair.Key
		prop := pair.Value

		// Resolve $ref
		prop = resolveRef(prop, root)

		// Write description as comment
		if prop.Description != "" {
			for _, line := range strings.Split(prop.Description, "\n") {
				fmt.Fprintf(b, "%s# %s\n", indent, line)
			}
		}

		writeField(b, name, prop, root, indent)
	}
}

func writeField(b *strings.Builder, name string, prop *jsonschema.Schema, root *jsonschema.Schema, indent string) {
	prop = resolveRef(prop, root)

	// Nested object — recurse
	if prop.Type == "object" && prop.Properties != nil && prop.Properties.Len() > 0 {
		fmt.Fprintf(b, "%s%s:\n", indent, name)
		writeObject(b, prop, root, indent+"  ")
		return
	}

	// Array of objects — recurse per item
	if prop.Type == "array" && prop.Items != nil {
		items := resolveRef(prop.Items, root)
		if items.Type == "object" && items.Properties != nil && items.Properties.Len() > 0 {
			fmt.Fprintf(b, "%s%s:\n", indent, name)
			fmt.Fprintf(b, "%s  -\n", indent)
			writeObject(b, items, root, indent+"    ")
			return
		}
	}

	val := exampleValue(prop, root, indent)
	fmt.Fprintf(b, "%s%s: %s\n", indent, name, val)
}

func exampleValue(prop *jsonschema.Schema, root *jsonschema.Schema, indent string) string {
	prop = resolveRef(prop, root)

	// Use default if available
	if prop.Default != nil {
		return fmt.Sprintf("%v", prop.Default)
	}

	// Use first enum value
	if len(prop.Enum) > 0 {
		return fmt.Sprintf("%v", prop.Enum[0])
	}

	switch prop.Type {
	case "string":
		if prop.Pattern != "" {
			return fmt.Sprintf(`"<pattern: %s>"`, prop.Pattern)
		}
		return `"example"`
	case "boolean":
		return "true"
	case "integer":
		if prop.Minimum != "" {
			return string(prop.Minimum)
		}
		return "0"
	case "number":
		if prop.Minimum != "" {
			return string(prop.Minimum)
		}
		return "0.0"
	case "array":
		if prop.Items != nil {
			itemVal := exampleValue(prop.Items, root, indent+"  ")
			return fmt.Sprintf("\n%s  - %s", indent, itemVal)
		}
		return "[]"
	case "object":
		return "{}"
	}
	return `""`
}

// resolveProperties finds the properties definition, following $ref if needed.
func resolveProperties(schema *jsonschema.Schema) *jsonschema.Schema {
	if schema.Properties != nil && schema.Properties.Len() > 0 {
		return schema
	}
	// Follow $ref into $defs
	if schema.Ref != "" && schema.Definitions != nil {
		refName := strings.TrimPrefix(schema.Ref, "#/$defs/")
		if def, ok := schema.Definitions[refName]; ok {
			return def
		}
	}
	return schema
}

// resolveRef follows a $ref pointer to its definition.
func resolveRef(prop *jsonschema.Schema, root *jsonschema.Schema) *jsonschema.Schema {
	if prop.Ref != "" && root.Definitions != nil {
		refName := strings.TrimPrefix(prop.Ref, "#/$defs/")
		if def, ok := root.Definitions[refName]; ok {
			return def
		}
	}
	return prop
}
