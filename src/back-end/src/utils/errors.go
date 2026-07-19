package utils

import "errors"

var ErrorNotGithubToken = errors.New("GITHUB_TOKEN_MISSING")
var ErrorGithubTokenCannotAccessProject = errors.New("GITHUB_TOKEN_INVALID_FOR_PROJECT")
