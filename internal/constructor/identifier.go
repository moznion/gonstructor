package constructor

import "go/token"

// localNames returns, for each field that is not ignored, the identifier used
// for the generated parameter (and builder field) that carries its value.
// The identifier is the lower camel case of the field name, unless that is a
// Go keyword (e.g. a field named "Type" becomes "type"), in which case
// underscores are appended until the name is valid and does not clash with
// another field's identifier.
func localNames(fields []*Field) map[*Field]string {
	names := make(map[*Field]string, len(fields))
	used := make(map[string]bool, len(fields))

	for _, field := range fields {
		if field.ShouldIgnore {
			continue
		}
		name := toLowerCamel(field.FieldName)
		if !token.IsKeyword(name) {
			names[field] = name
			used[name] = true
		}
	}

	for _, field := range fields {
		if field.ShouldIgnore {
			continue
		}
		if _, ok := names[field]; ok {
			continue
		}
		name := toLowerCamel(field.FieldName)
		for token.IsKeyword(name) || used[name] {
			name += "_"
		}
		names[field] = name
		used[name] = true
	}

	return names
}
