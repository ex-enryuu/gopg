package generator

import (
	"strings"

	"github.com/ex-enryuu/gopg/constants"
	"github.com/ex-enryuu/gopg/model"
)

func buildEnvGroups(cfg model.ProjectConfig) []model.EnvGroup {
	groups := []model.EnvGroup{appEnvGroup(cfg)}

	if cfg.Database != "" {
		groups = append(groups, databaseEnvGroup(cfg.Database))
		groups = append(groups, gormEnvGroup())
	}

	return groups
}

func appEnvGroup(cfg model.ProjectConfig) model.EnvGroup {
	vars := []model.EnvVars{
		{Key: "APP_NAME", Value: cfg.Name},
		{Key: "APP_PORT", Value: "8080"},
		{Key: "TZ", Value: "Asia/Jakarta"},
	}
	return model.EnvGroup{
		Name:    "App",
		EnvVars: vars,
	}
}

func gormEnvGroup() model.EnvGroup {
	vars := []model.EnvVars{
		{Key: "GORM_LOG_LEVEL", Value: "warn"},
	}
	return model.EnvGroup{
		Name:    "GORM",
		EnvVars: vars,
	}
}

func databaseEnvGroup(database string) model.EnvGroup {
	prefix := "DB_" + strings.ToUpper(database) + "_"

	vars := []model.EnvVars{
		{Key: prefix + "HOST", Value: ""},
		{Key: prefix + "PORT", Value: ""},
		{Key: prefix + "NAME", Value: ""},
		{Key: prefix + "USERNAME", Value: ""},
		{Key: prefix + "PASSWORD", Value: ""},
		{Key: "DB_MAX_OPEN_CONNS", Value: "10"},
		{Key: "DB_MAX_IDLE_CONNS", Value: "2"},
		{Key: "DB_CONN_MAX_LIFETIME_MINUTES", Value: "30"},
	}

	if database == constants.DatabasePostgres {
		vars = append(vars, model.EnvVars{
			Key: prefix + "SSLMODE", Value: "disable",
		})
	}

	return model.EnvGroup{
		Name:    "Database",
		EnvVars: vars,
	}
}
