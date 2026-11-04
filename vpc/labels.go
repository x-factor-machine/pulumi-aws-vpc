package vpc

import (
	"fmt"
	"strings"
)

var validRegions = map[string]bool{
	"us-east-1": true,
	"us-east-2": true,
	"us-west-1": true,
	"sa-east-1": true,
}

var validEnvs = map[string]bool{
	"all":    true,
	"dev":    true,
	"qa":     true,
	"prod":   true,
	"stg":    true,
	"test":   true,
	"lab":    true,
	"shared": true,
	"sdlc":   true,
}

type Labels struct {
	Owner string

	Region string

	Env string

	Suffix string
}

func (l Labels) Validate() error {
	if l.Owner == "" {
		return fmt.Errorf("owner label is required")
	}

	if !validRegions[l.Region] {
		return fmt.Errorf("invalid region label: %s", l.Region)
	}

	if !validEnvs[l.Env] {
		return fmt.Errorf("invalid env label: %s", l.Env)
	}

	return nil
}

func (l Labels) prefix() string {
	return strings.Join([]string{l.Owner, l.Region}, "-")
}

func (l Labels) prefixWith(name string) string {
	return strings.Join([]string{l.Owner, l.Region, name}, "-")
}

func (l Labels) suffixPart() string {
	if l.Suffix != "" {
		return "-" + l.Suffix
	}
	return ""
}

func azLetter(azName string) string {
	if azName == "" {
		return ""
	}
	return azName[len(azName)-1:]
}
