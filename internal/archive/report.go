package archive

import "strings"

type CurationReport struct {
	Accession    string `json:"accession"`
	Headline     string `json:"headline"`
	NoteCount    int    `json:"note_count"`
	ReviewStatus string `json:"review_status"`
	CheckStatus  string `json:"check_status"`
	Attention    bool   `json:"attention"`
}

func (c *Catalog) Report(accession string) (CurationReport, error) {
	view, err := c.Get(accession)
	if err != nil {
		return CurationReport{}, err
	}
	report := CurationReport{Accession: view.Artifact.Accession, Headline: view.Artifact.Title, NoteCount: len(view.Notes), Attention: view.Artifact.NeedsAttention, ReviewStatus: "not submitted", CheckStatus: "not scheduled"}
	if len(view.Reviews) > 0 {
		last := view.Reviews[len(view.Reviews)-1]
		report.ReviewStatus = last.Status
		if last.Decision != "" {
			report.ReviewStatus = string(last.Decision)
		}
	}
	if len(view.Checks) > 0 {
		report.CheckStatus = string(view.Checks[len(view.Checks)-1].Status)
	}
	return report, nil
}
func (r CurationReport) Narrative() string {
	parts := []string{r.Headline, "notes:" + itoa(r.NoteCount), "review:" + r.ReviewStatus, "check:" + r.CheckStatus}
	if r.Attention {
		parts = append(parts, "attention required")
	}
	return strings.Join(parts, " | ")
}
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	return digits
}
func (c *Catalog) Reports() []CurationReport {
	views := c.List("")
	reports := make([]CurationReport, 0, len(views))
	for _, artifact := range views {
		report, err := c.Report(artifact.Accession)
		if err == nil {
			reports = append(reports, report)
		}
	}
	return reports
}
