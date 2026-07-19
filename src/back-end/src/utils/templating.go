package utils

import (
	"backend/types"
	"bytes"
	"errors"
	"fmt"
	"text/template"
)

/**
 * Delimiters mirror GitHub Actions' ${{ }} so they don't collide with shell $VAR,
 * make $(VAR) or Helm/Go-template {{ }} appearing in user commands.
 *
 * TODO: If someone legit wants to pass ${{}} to an underlying program then this will
 * do all manner of myserious havoc to their command.
 * At best I can think of escaping the delims with more delims
 *
 * Secondly the program will crash if someone does this ${{ TEST }} with no dot, we need to surface the error with a message that explains that the syntax templating is incorrect.
 * ("{{`{{Nested}}`}}")
 */
func TemplateCommand(command string, envVarsDict types.EnvVarsWithNoSecretInfo) (string, error) {

	// NOTE: In Go templates, you need ${{ .VAR }} with a DOT to access map keys
	tmpl, err := template.New("templating").
		Delims("${{", "}}").
		Option("missingkey=error").
		Parse(command)

	if err != nil {
		return "", errors.New(err.Error() + fmt.Sprintf("envVars: %v", envVarsDict) + command)
	}

	var buf bytes.Buffer
	// Pass the map to Execute, not a string
	err = tmpl.Execute(&buf, envVarsDict)
	if err != nil {
		return "", errors.New(err.Error() + fmt.Sprintf("envVars: %v", envVarsDict) + command)
	}

	return buf.String(), nil
}
