package auth

import (
	"strings"
	"unicode"

	"bostalite/internal/platform"
)

type registerInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (in *registerInput) normalize() {
	in.Name = platform.CollapseSpaces(in.Name)
	in.Email = platform.NormalizeEmail(in.Email)
	in.Phone = platform.NormalizeEgyptPhone(in.Phone)
	in.Role = strings.TrimSpace(in.Role)
}

func passwordError(p string) string {
	hasLetter, hasDigit := false, false
	for _, r := range p {
		hasLetter = hasLetter || unicode.IsLetter(r)
		hasDigit = hasDigit || unicode.IsDigit(r)
	}
	switch {
	case p == "":
		return "Password is required"
	case len(p) < 8:
		return "Password must be at least 8 characters"
	case len(p) > 72:
		return "Password must be at most 72 characters"
	case strings.TrimSpace(p) != p:
		return "Password cannot start or end with a space"
	case !hasLetter || !hasDigit:
		return "Password must contain at least one letter and one number"
	}
	return ""
}

func addError(errs map[string]string, field, msg string) {
	if msg != "" {
		errs[field] = msg
	}
}

func (in registerInput) validate() map[string]string {
	errs := map[string]string{}
	addError(errs, "name", platform.PersonNameError("Name", in.Name))
	addError(errs, "email", platform.EmailError(in.Email))
	addError(errs, "phone", platform.EgyptPhoneError("Phone", in.Phone))
	addError(errs, "password", passwordError(in.Password))
	if in.Role != RoleUser && in.Role != RoleCourier {
		errs["role"] = "Choose either business owner or courier"
	}
	return errs
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (in *loginInput) normalize() {
	in.Email = platform.NormalizeEmail(in.Email)
}

func (in loginInput) validate() map[string]string {
	errs := map[string]string{}
	addError(errs, "email", platform.EmailError(in.Email))
	if in.Password == "" {
		errs["password"] = "Password is required"
	}
	return errs
}
