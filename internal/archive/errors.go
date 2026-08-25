package archive

import "fmt"

type RuleError struct {
	Rule   string
	Detail string
}

func (e *RuleError) Error() string {
	if e.Detail == "" {
		return e.Rule
	}
	return fmt.Sprintf("%s: %s", e.Rule, e.Detail)
}
func Invalid(field, detail string) error { return &RuleError{Rule: "invalid " + field, Detail: detail} }
func Missing(kind, id string) error      { return &RuleError{Rule: kind + " not found", Detail: id} }
func Conflict(detail string) error       { return &RuleError{Rule: "conflict", Detail: detail} }
func Forbidden(detail string) error      { return &RuleError{Rule: "state rule rejected", Detail: detail} }
func IsRule(err error, rule string) bool {
	value, ok := err.(*RuleError)
	return ok && value.Rule == rule
}
