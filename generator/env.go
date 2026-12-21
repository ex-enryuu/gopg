package generator

import "github.com/ex-enryuu/gopg/model"

func buildEnvGroups(cfg model.ProjectConfig) []model.EnvGroup {
	groups := []model.EnvGroup{
		{
			Name: "App",
			EnvVars: []model.EnvVars{
				{Key: "APP_NAME", Value: cfg.Name},
				{Key: "APP_PORT", Value: "8080"},
				{Key: "TZ", Value: "Asia/Jakarta"},
			},
		},
	}

	if cfg.Database == "postgres" {
		groups = append(groups, model.EnvGroup{
			Name: "Database",
			EnvVars: []model.EnvVars{
				{Key: "DB_POSTGRE_HOST", Value: ""},
				{Key: "DB_POSTGRE_PORT", Value: ""},
				{Key: "DB_POSTGRE_NAME", Value: ""},
				{Key: "DB_POSTGRE_USERNAME", Value: ""},
				{Key: "DB_POSTGRE_PASSWORD", Value: ""},
			},
		})
	}

	return groups
}
