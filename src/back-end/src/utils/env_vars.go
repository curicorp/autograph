package utils

import (
	"backend/types"
	"fmt"
	"net/http"
	"regexp"
)

func ValidateEnvVarKeys(w http.ResponseWriter, envVars types.EnvVars) bool {
	set := make(map[string]any)

	for _, value := range envVars {
		exp := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
		valid := exp.MatchString(value.Key)
		if !valid {
			http.Error(w, fmt.Sprintf("Only alphanumeric characters and underscores are allowed in env var keys: %s", value.Key), http.StatusBadRequest)
			return false
		}
		if _, ok := set[value.Key]; ok {
			http.Error(w, fmt.Sprintf("Duplicate environment variable keys are not permitted: %s", value.Key), http.StatusBadRequest)
			return false
		} else {
			set[value.Key] = struct{}{}
		}

	}
	return true
}
