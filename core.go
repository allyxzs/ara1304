
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type Material struct {
	Name     string  `json:"name"`
	Qty      float64 `json:"qty"`
	UnitCost float64 `json:"unitCost"`
	Local    bool    `json:"local"`
}
type ProjectInput struct {
	Theme            string     `json:"theme"`
	Audience         string     `json:"audience"`
	Hours            float64    `json:"hours"`
	Budget           float64    `json:"budget"`
	AudienceSize     int        `json:"audienceSize"`
	Materials        []Material `json:"materials"`
	Skills           []string   `json:"skills"`
	RequiredSkills   []string   `json:"requiredSkills"`
	UsesOralStories  bool       `json:"usesOralStories"`
	UsesPhotos       bool       `json:"usesPhotos"`
	ProtectedSite    bool       `json:"protectedSite"`
	OriginalsHandled bool       `json:"originalsHandled"`
}
type Phase struct {
	Name  string  `json:"name"`
	Share float64 `json:"sharePct"`
	Hours float64 `json:"hours"`
	Goal  string  `json:"goal"`
}
type ProjectPlan struct {
	Theme             string   `json:"theme"`
	Audience          string   `json:"audience"`
	Phases            []Phase  `json:"phases"`
	TotalHours        float64  `json:"totalHours"`
	MaterialsCost     float64  `json:"materialsCost"`
	Budget            float64  `json:"budget"`
	BudgetLeft        float64  `json:"budgetLeft"`
	LocalMaterialsPct int      `json:"localMaterialsPct"`
	CostPerVisitor    float64  `json:"costPerVisitor"`
	MissingSkills     []string `json:"missingSkills"`
	FeasibilityScore  int      `json:"feasibilityScore"`
	Checklist         []string `json:"checklist"`
	Warnings          []string `json:"warnings"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func designProject(in ProjectInput) (ProjectPlan, error) {
	if strings.TrimSpace(in.Theme) == "" {
		return ProjectPlan{}, fmt.Errorf("theme is required")
	}
	if in.Hours <= 0 || in.Budget < 0 {
		return ProjectPlan{}, fmt.Errorf("hours must be > 0 and budget >= 0")
	}
	if len(in.Materials) == 0 {
		return ProjectPlan{}, fmt.Errorf("materials must be a non-empty array")
	}
	var cost, localCost float64
	for _, m := range in.Materials {
		if strings.TrimSpace(m.Name) == "" || m.Qty <= 0 || m.UnitCost < 0 {
			return ProjectPlan{}, fmt.Errorf("invalid material: %q", m.Name)
		}
		c := m.Qty * m.UnitCost
		cost += c
		if m.Local {
			localCost += c
		}
	}
	phaseDefs := []Phase{
		{"research", 25, 0, "sources, interviews, permissions"},
		{"prototype", 20, 0, "small model, test with audience"},
		{"build", 35, 0, "make it, document the process"},
		{"exhibit", 20, 0, "install, open, gather feedback"},
	}
	for i := range phaseDefs {
		phaseDefs[i].Hours = r2(in.Hours * phaseDefs[i].Share / 100)
	}
	have := map[string]bool{}
	for _, s := range in.Skills {
		have[strings.ToLower(strings.TrimSpace(s))] = true
	}
	missing := []string{}
	for _, s := range in.RequiredSkills {
		if !have[strings.ToLower(strings.TrimSpace(s))] {
			missing = append(missing, s)
		}
	}
	sort.Strings(missing)
	localPct := 0
	if cost > 0 {
		localPct = int(math.Round(100 * localCost / cost))
	}
	skillScore := 25.0
	if len(in.RequiredSkills) > 0 {
		skillScore = 25 * float64(len(in.RequiredSkills)-len(missing)) / float64(len(in.RequiredSkills))
	}
	budgetScore := 30.0
	if cost > in.Budget {
		budgetScore = math.Max(0, 30*(1-(cost-in.Budget)/math.Max(cost, 1)))
	} else if in.Budget > 0 && cost/in.Budget > 0.9 {
		budgetScore = 22
	}
	hoursScore := 20.0
	if in.Hours < 20 {
		hoursScore = 10
	}
	score := int(math.Round(budgetScore + skillScore + hoursScore + 25*float64(localPct)/100))
	if score > 100 {
		score = 100
	}
	checklist := []string{"credit every source by name", "keep a process log with dates"}
	warnings := []string{}
	if in.UsesOralStories {
		checklist = append(checklist, "written consent from every storyteller", "offer interviewees a copy of the result")
	}
	if in.UsesPhotos {
		checklist = append(checklist, "photo permissions and photographer credit")
	}
	if in.ProtectedSite {
		checklist = append(checklist, "permission from the site custodian / heritage body")
		warnings = append(warnings, "protected-site: do not start build before written permission")
	}
	if in.OriginalsHandled {
		checklist = append(checklist, "handle originals with gloves, work from copies")
		warnings = append(warnings, "originals: plan conservation-safe handling")
	}
	if cost > in.Budget {
		warnings = append(warnings, fmt.Sprintf("over-budget by %.2f", cost-in.Budget))
	}
	if len(missing) > 0 {
		warnings = append(warnings, "missing skills: "+strings.Join(missing, ", "))
	}
	cpv := 0.0
	if in.AudienceSize > 0 {
		cpv = r2(cost / float64(in.AudienceSize))
	}
	return ProjectPlan{Theme: in.Theme, Audience: in.Audience, Phases: phaseDefs,
		TotalHours: in.Hours, MaterialsCost: r2(cost), Budget: in.Budget,
		BudgetLeft: r2(in.Budget - cost), LocalMaterialsPct: localPct, CostPerVisitor: cpv,
		MissingSkills: missing, FeasibilityScore: score, Checklist: checklist, Warnings: warnings}, nil
}

var demoProject = ProjectInput{Theme: "River trade memory mural",
	Audience: "school students and market visitors", Hours: 60, Budget: 900, AudienceSize: 300,
	Materials: []Material{{"reclaimed timber", 12, 18, true}, {"natural pigments", 8, 14, true},
		{"canvas panels", 6, 35, false}, {"archival photo prints", 20, 6, true},
		{"screws and brackets", 4, 9, false}},
	Skills:         []string{"oral history interviews", "carpentry", "painting"},
	RequiredSkills: []string{"oral history interviews", "carpentry", "painting", "sign writing"},
	UsesOralStories: true, UsesPhotos: true}
