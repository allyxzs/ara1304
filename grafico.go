
package main

import "fmt"

func graficoSVG() string {
	plan, _ := designProject(demoProject)
	max := 0.0
	for _, p := range plan.Phases {
		if p.Hours > max {
			max = p.Hours
		}
	}
	bars := ""
	for i, p := range plan.Phases {
		h := int(180 * p.Hours / max)
		x, y := 90+i*150, 250-h
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%d\" width=\"84\" height=\"%d\" rx=\"8\" fill=\"#fb923c\"/><text x=\"%d\" y=\"%d\" text-anchor=\"middle\" fill=\"#f7f2e9\" font-size=\"15\">%.0f h</text><text x=\"%d\" y=\"278\" text-anchor=\"middle\" fill=\"#d8cfc0\" font-size=\"13\">%s</text>",
			x, y, h, x+42, y-8, p.Hours, x+42, p.Name)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 310\" font-family=\"sans-serif\"><rect width=\"720\" height=\"310\" fill=\"#1c0f08\"/><text x=\"36\" y=\"42\" fill=\"#f7f2e9\" font-size=\"24\" font-weight=\"bold\">ARA 1304 · hours per project phase</text><line x1=\"50\" y1=\"250\" x2=\"690\" y2=\"250\" stroke=\"#fb923c\"/>%s</svg>\n", bars)
}
