package annotation

// PathValue is the value of an annotation about one part of a parameter, such
// as a single address inside an array of structs. Renderers can show it next to
// that part instead of next to the whole parameter.
type PathValue struct {
	// Path names struct fields with dots and array items with [i], e.g.
	// "[0].OnRamp" or "Config.Signers[2]". Empty means the whole parameter.
	Path  string
	Value any
}

// NewAtPath creates an annotation about the part of a parameter at path.
func NewAtPath(name, atype, path string, value any) Annotation {
	return New(name, atype, PathValue{Path: path, Value: value})
}
