package environment

import "os"

// DeleteConfig removes the saved settings called name.
func DeleteConfig(name string) error {
	if err := ValidateConfigName(name); err != nil {
		return err
	}
	return os.Remove(configPath(name))
}
