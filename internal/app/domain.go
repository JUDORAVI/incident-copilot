package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "incident-copilot"
const ProjectName = "Incident Copilot"
const ProjectTagline = "Turn noisy incident channels into clean timelines and postmortems"
const ProjectDescription = "Track incidents, append timeline events, and generate a deterministic postmortem draft when the dust settles."
const ResourceName = "Incident"

var Actions = []Action{
	{Key: "ack", Label: "Ack"},
	{Key: "note", Label: "Note"},
	{Key: "mitigate", Label: "Mitigate"},
	{Key: "resolve", Label: "Resolve"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout errors spike", Owner: "payments", Fields: map[string]any{"severity": "SEV1", "service": "checkout-api", "timeline": 4, "mttrMin": 0, "state": "OPEN"}},
		{Name: "search latency", Owner: "discovery", Fields: map[string]any{"severity": "SEV2", "service": "search-api", "timeline": 2, "mttrMin": 0, "state": "INVESTIGATING"}},
		{Name: "nightly batch delay", Owner: "data", Fields: map[string]any{"severity": "SEV3", "service": "ledger-worker", "timeline": 6, "mttrMin": 38, "state": "MITIGATED"}},
	}
}

func Defaults(it *Item) {
	if Str(it, "severity") == "" {
		SetStr(it, "severity", "SEV3")
	}
	if Str(it, "state") == "" {
		SetStr(it, "state", "OPEN")
	}
	if Num(it, "timeline") == 0 {
		SetNum(it, "timeline", 1)
	}
}

func Evaluate(it *Item) error {
	weight := 1.0
	switch Str(it, "severity") {
	case "SEV1":
		weight = 4
	case "SEV2":
		weight = 3
	case "SEV3":
		weight = 2
	}
	risk := Clamp(weight*20-Num(it, "timeline")*2, 0, 100)
	state := Str(it, "state")
	if state == "" {
		state = "OPEN"
		SetStr(it, "state", state)
	}
	it.Status = state
	it.Score = Round(risk, 1)
	SetNum(it, "riskScore", Round(risk, 1))
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "ack":
		SetStr(it, "state", "INVESTIGATING")
		SetNum(it, "timeline", Num(it, "timeline")+1)
		return "incident acknowledged", nil
	case "note":
		SetNum(it, "timeline", Num(it, "timeline")+1)
		return "timeline event appended", nil
	case "mitigate":
		SetStr(it, "state", "MITIGATED")
		if Num(it, "mttrMin") == 0 {
			SetNum(it, "mttrMin", 30)
		}
		return "mitigation recorded", nil
	case "resolve":
		SetStr(it, "state", "RESOLVED")
		if Num(it, "mttrMin") == 0 {
			SetNum(it, "mttrMin", 45)
		}
		return "incident resolved", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	SetNum(it, "timeline", Num(it, "timeline")+1)
	if rand.Float64() < 0.3 {
		SetStr(it, "state", "MITIGATED")
	}
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	mttr := 0.0
	for _, it := range items {
		counts[it.Status]++
		mttr += Num(&it, "mttrMin")
	}
	for k, v := range counts {
		out[k] = v
	}
	if len(items) > 0 {
		out["avgMttrMin"] = Round(mttr/float64(len(items)), 1)
	}
	return out
}
