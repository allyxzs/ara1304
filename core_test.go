
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoPlan(t *testing.T) {
	p, err := designProject(demoProject)
	if err != nil {
		t.Fatal(err)
	}
	if p.MaterialsCost != 694 || p.BudgetLeft != 206 {
		t.Fatalf("cost/budget: %+v", p)
	}
	if len(p.Phases) != 4 || p.Phases[2].Hours != 21 {
		t.Fatalf("phases: %+v", p.Phases)
	}
	if len(p.MissingSkills) != 1 || p.MissingSkills[0] != "sign writing" {
		t.Fatalf("missing: %v", p.MissingSkills)
	}
	if p.LocalMaterialsPct < 60 || p.FeasibilityScore < 60 || p.FeasibilityScore > 100 {
		t.Fatalf("score/local: %+v", p)
	}
}
func TestChecklistEthics(t *testing.T) {
	p, _ := designProject(demoProject)
	joined := strings.Join(p.Checklist, " | ")
	if !strings.Contains(joined, "consent") || !strings.Contains(joined, "photo permissions") {
		t.Fatalf("checklist: %s", joined)
	}
	in := demoProject
	in.ProtectedSite, in.OriginalsHandled = true, true
	p2, _ := designProject(in)
	if len(p2.Warnings) < 3 {
		t.Fatalf("warnings: %v", p2.Warnings)
	}
}
func TestOverBudgetAndValidation(t *testing.T) {
	in := demoProject
	in.Budget = 100
	p, _ := designProject(in)
	found := false
	for _, w := range p.Warnings {
		if strings.HasPrefix(w, "over-budget") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings: %v", p.Warnings)
	}
	if _, err := designProject(ProjectInput{}); err == nil {
		t.Fatal("empty project must fail")
	}
	bad := demoProject
	bad.Materials = []Material{{"", 1, 1, true}}
	if _, err := designProject(bad); err == nil {
		t.Fatal("invalid material must fail")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1304") {
		t.Fatal("grafico")
	}
}
func TestTrilingual(t *testing.T) {
	start := strings.Index(paginaHTML, "const I18N=") + len("const I18N=")
	end := strings.Index(paginaHTML[start:], ";let lang") + start
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start:end]), &d); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"pt", "es"} {
		if len(d[lang]) != len(d["en"]) {
			t.Fatalf("%s keys %d != en %d", lang, len(d[lang]), len(d["en"]))
		}
		for k := range d["en"] {
			if d[lang][k] == "" {
				t.Fatalf("%s missing %s", lang, k)
			}
		}
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage.getItem('ara1304-lang')||'en'", "localStorage.setItem('ara1304-lang'",
		"document.documentElement.lang"} {
		if !strings.Contains(paginaHTML, token) {
			t.Fatalf("missing %s", token)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s links", f)
		}
	}
}
func TestAPI(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	resp.Body.Close()
	if h["ok"] != true || h["agente"] != "ara1304" || h["porta"] != float64(13040) {
		t.Fatalf("health %+v", h)
	}
	body, _ := json.Marshal(demoProject)
	resp, err = http.Post(srv.URL+"/api/design", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	var p ProjectPlan
	_ = json.NewDecoder(resp.Body).Decode(&p)
	resp.Body.Close()
	if p.MaterialsCost != 694 {
		t.Fatalf("design %+v", p)
	}
	resp, err = http.Post(srv.URL+"/api/design", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("bad design status %d", resp.StatusCode)
	}
	resp.Body.Close()
}
