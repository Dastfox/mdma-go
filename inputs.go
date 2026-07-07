package mdma

// Public helpers to inspect and validate a template's @inputs without rendering.

// GetInputs parses an .mdma source string and returns its @inputs declarations.
func GetInputs(source string) ([]InputDecl, error) {
	tmpl, err := ParseFile(source)
	if err != nil {
		return nil, err
	}
	return tmpl.Inputs, nil
}

// ValidateInputs checks an inputs map against an .mdma source's @inputs
// declarations without rendering. Returns the resolved inputs (declared
// defaults applied). Returns *MissingInputError when a required input is
// absent and *TypeError when a value does not match its declared type.
func ValidateInputs(source string, inputs map[string]any) (map[string]any, error) {
	tmpl, err := ParseFile(source)
	if err != nil {
		return nil, err
	}
	return validateInputs(tmpl.Inputs, inputs)
}
