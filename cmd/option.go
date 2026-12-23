package cmd

import (
	"fmt"
	"strings"
)

func parseOptions(args []string) (map[string]string, error) {
	options := map[string]string{}

	for i := 0; i < len(args); i += 2 {
		key := args[i]

		if !strings.HasPrefix(key, "--") {
			return nil, fmt.Errorf("invalid option %s, must start with --", key)
		}

		// checking if the option have value
		if i+1 >= len(args) {
			return nil, fmt.Errorf("option %s needs a value", key)
		}

		options[strings.TrimPrefix(key, "--")] = args[i+1]
	}

	return options, nil
}
