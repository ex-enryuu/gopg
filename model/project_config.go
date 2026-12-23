package model

type ProjectConfig struct {
	Name      string
	GoVersion string
	Database  string
	EnvGroups []EnvGroup
}
