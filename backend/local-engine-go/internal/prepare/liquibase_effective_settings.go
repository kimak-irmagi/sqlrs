package prepare

import (
	"fmt"
	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"os"
	"path/filepath"
	"strings"
)

// readAdmittedLiquibaseSettings reuses an already verified admitted source view;
// recovery must validate its immutable bytes before calling this reader.
func readAdmittedLiquibaseSettings(materialized string, prepared preparedRequest) (map[string]string, string, error) {
	containerPath, explicit, err := projectDefaultsPath(prepared.normalizedArgs, prepared.liquibaseContainerWorkDir)
	if err != nil {
		return nil, "", err
	}
	if containerPath == "" {
		return boundLiquibaseEffectiveInputs(map[string]string{}, prepared)
	}
	const prefix = "/sqlrs/view/"
	if !strings.HasPrefix(containerPath, prefix) {
		return nil, "", fmt.Errorf("Liquibase defaults file is outside admitted inputs")
	}
	relative := strings.TrimPrefix(containerPath, prefix)
	if relative == "" || strings.Contains(relative, "\\") || strings.Contains("/"+relative+"/", "/../") || strings.Contains("/"+relative+"/", "/./") {
		return nil, "", fmt.Errorf("invalid Liquibase defaults path")
	}
	path := filepath.Join(materialized, filepath.FromSlash(relative))
	info, err := os.Stat(path)
	if os.IsNotExist(err) && !explicit {
		return boundLiquibaseEffectiveInputs(map[string]string{}, prepared)
	}
	if err != nil || info.IsDir() {
		return nil, "", fmt.Errorf("admitted Liquibase defaults file is unavailable")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	properties, err := effectiveconfig.ParseFileBearingProperties(file)
	if err != nil {
		return nil, "", err
	}
	return boundLiquibaseEffectiveInputs(properties, prepared)
}

// boundLiquibaseEffectiveInputs composes ordinary settings with the versioned
// ordered search binding. Mount/host locators, flag spelling and diagnostic
// provenance do not enter this representation; replay authority is unchanged.
// Original defaults bytes remain in the source bundle (amendment В§5, SP13вЂ“14).
func boundLiquibaseEffectiveInputs(properties map[string]string, prepared preparedRequest) (map[string]string, string, error) {
	if prepared.liquibaseSearchBinding == nil {
		return nil, "", fmt.Errorf("admitted Liquibase search binding is unavailable")
	}
	if err := verifyCapturedLiquibaseSearch(properties, prepared); err != nil {
		return nil, "", err
	}
	ordinary := projectedOrdinaryLiquibaseProperties(properties, prepared.normalizedArgs)
	search := digestLiquibaseValues("lb-search-path-v1", prepared.liquibaseSearchBinding)
	return ordinary, digestLiquibaseValues("lb-effective-inputs-v2", digestLiquibaseValues(ordinary), search), nil
}

func projectDefaultsPath(args []string, workDir string) (string, bool, error) {
	defaults := ""
	explicit := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--defaults-file" {
			if i+1 >= len(args) || explicit {
				return "", false, fmt.Errorf("invalid repeated Liquibase defaults flag")
			}
			defaults, explicit = args[i+1], true
			i++
		} else if strings.HasPrefix(arg, "--defaults-file=") {
			if explicit {
				return "", false, fmt.Errorf("repeated Liquibase defaults flag")
			}
			defaults, explicit = strings.TrimPrefix(arg, "--defaults-file="), true
		}
	}
	if !explicit && workDir != "" {
		defaults = strings.TrimSuffix(workDir, "/") + "/liquibase.properties"
	}
	return defaults, explicit, nil
}
