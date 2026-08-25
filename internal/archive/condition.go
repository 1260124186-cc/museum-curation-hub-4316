package archive

import (
	"sort"
	"strings"
)

type ConditionLevel int

const (
	ConditionExcellent ConditionLevel = 1
	ConditionStable    ConditionLevel = 2
	ConditionFragile   ConditionLevel = 3
	ConditionCritical  ConditionLevel = 4
)

type ConditionObservation struct {
	Area   string         `json:"area"`
	Level  ConditionLevel `json:"level"`
	Detail string         `json:"detail"`
}

type ConditionProfile struct {
	Observations []ConditionObservation `json:"observations"`
}

func (p *ConditionProfile) Observe(area string, level ConditionLevel, detail string) error {
	observation := ConditionObservation{Area: Compact(area), Level: level, Detail: CleanNarrative(detail)}
	if observation.Area == "" {
		return Invalid("condition area", "must identify the observed surface")
	}
	if observation.Level < ConditionExcellent || observation.Level > ConditionCritical {
		return Invalid("condition level", "must be between excellent and critical")
	}
	if len(observation.Detail) < 6 {
		return Invalid("condition detail", "must describe the observation")
	}
	for index := range p.Observations {
		if strings.EqualFold(p.Observations[index].Area, observation.Area) {
			p.Observations[index] = observation
			return nil
		}
	}
	p.Observations = append(p.Observations, observation)
	return nil
}

func (p ConditionProfile) HighestLevel() ConditionLevel {
	highest := ConditionExcellent
	for _, item := range p.Observations {
		if item.Level > highest {
			highest = item.Level
		}
	}
	return highest
}

func (p ConditionProfile) NeedsImmediateCare() bool { return p.HighestLevel() >= ConditionCritical }

func (p ConditionProfile) AreasAtOrAbove(level ConditionLevel) []string {
	areas := []string{}
	for _, item := range p.Observations {
		if item.Level >= level {
			areas = append(areas, item.Area)
		}
	}
	sort.Strings(areas)
	return areas
}

func (p ConditionProfile) Label() string {
	switch p.HighestLevel() {
	case ConditionExcellent:
		return "excellent"
	case ConditionStable:
		return "stable"
	case ConditionFragile:
		return "fragile"
	default:
		return "critical"
	}
}

func (p ConditionProfile) Summary() string {
	return p.Label() + " across " + itoa(len(p.Observations)) + " observed areas"
}
