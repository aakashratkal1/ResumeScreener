package linkedin

import "time"

// Profile represents a LinkedIn profile with relevant candidate information.
type Profile struct {
	FullName    string
	Headline    string
	Location    string
	About       string
	Experience  []Experience
	Education   []Education
	Skills      []string
	Languages   []string
	ProfileURL  string
	ScrapedAt   time.Time
}

// Experience represents a work experience entry from a LinkedIn profile.
type Experience struct {
	Title       string
	Company     string
	Location    string
	StartDate   string
	EndDate     string
	Description string
	Duration    string
}

// Education represents an education entry from a LinkedIn profile.
type Education struct {
	School      string
	Degree      string
	FieldOfStudy string
	StartDate   string
	EndDate     string
	Description string
}

// ToText converts a LinkedIn profile to a text format suitable for LLM evaluation.
// This format mimics a resume structure for consistency with existing evaluation logic.
func (p *Profile) ToText() string {
	var text string

	// Header
	text += "=== CANDIDATE PROFILE ===\n\n"
	text += "Name: " + p.FullName + "\n"
	if p.Headline != "" {
		text += "Title: " + p.Headline + "\n"
	}
	if p.Location != "" {
		text += "Location: " + p.Location + "\n"
	}
	text += "Source: LinkedIn Profile (" + p.ProfileURL + ")\n\n"

	// About/Summary
	if p.About != "" {
		text += "=== SUMMARY ===\n"
		text += p.About + "\n\n"
	}

	// Experience
	if len(p.Experience) > 0 {
		text += "=== EXPERIENCE ===\n\n"
		for _, exp := range p.Experience {
			text += exp.Title
			if exp.Company != "" {
				text += " at " + exp.Company
			}
			text += "\n"

			if exp.Duration != "" {
				text += exp.Duration
			} else if exp.StartDate != "" {
				text += exp.StartDate
				if exp.EndDate != "" {
					text += " - " + exp.EndDate
				} else {
					text += " - Present"
				}
			}
			if exp.Location != "" {
				text += " | " + exp.Location
			}
			text += "\n"

			if exp.Description != "" {
				text += exp.Description + "\n"
			}
			text += "\n"
		}
	}

	// Education
	if len(p.Education) > 0 {
		text += "=== EDUCATION ===\n\n"
		for _, edu := range p.Education {
			text += edu.School + "\n"
			if edu.Degree != "" {
				text += edu.Degree
				if edu.FieldOfStudy != "" {
					text += " in " + edu.FieldOfStudy
				}
				text += "\n"
			}
			if edu.StartDate != "" {
				text += edu.StartDate
				if edu.EndDate != "" {
					text += " - " + edu.EndDate
				}
				text += "\n"
			}
			if edu.Description != "" {
				text += edu.Description + "\n"
			}
			text += "\n"
		}
	}

	// Skills
	if len(p.Skills) > 0 {
		text += "=== SKILLS ===\n"
		for i, skill := range p.Skills {
			if i > 0 {
				text += ", "
			}
			text += skill
		}
		text += "\n\n"
	}

	// Languages
	if len(p.Languages) > 0 {
		text += "=== LANGUAGES ===\n"
		for i, lang := range p.Languages {
			if i > 0 {
				text += ", "
			}
			text += lang
		}
		text += "\n"
	}

	return text
}
