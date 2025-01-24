// Code generated - DO NOT EDIT.
package paas_api

type CritLevel string

const (
	CritLevel_LEVEL_CRITICAL CritLevel = "critical"
	CritLevel_LEVEL_HIGH     CritLevel = "high"
	CritLevel_LEVEL_MEDIUM   CritLevel = "medium"
	CritLevel_LEVEL_NOIMPACT CritLevel = "noimpact"
)

var CritLevel_All = map[CritLevel]struct{}{
	CritLevel_LEVEL_CRITICAL: {},
	CritLevel_LEVEL_HIGH:     {},
	CritLevel_LEVEL_MEDIUM:   {},
	CritLevel_LEVEL_NOIMPACT: {},
}

func (v CritLevel) Valid() bool {
	_, ok := CritLevel_All[v]
	return ok
}
