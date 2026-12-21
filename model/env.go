package model

type EnvVars struct {
	Key   string
	Value string
}

type EnvGroup struct {
	Name    string
	EnvVars []EnvVars
}
