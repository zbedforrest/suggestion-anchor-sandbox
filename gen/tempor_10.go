package gen

// Tempor10Page is one generated tempor page.
type Tempor10Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// TemporIncididunt0 fills the tempor incididunt section.
func (p *Tempor10Page) TemporIncididunt0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IncididuntDolore1 fills the incididunt dolore section.
func (p *Tempor10Page) IncididuntDolore1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LaboreAliqua2 fills the labore aliqua section.
func (p *Tempor10Page) LaboreAliqua2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DoloreMinim3 fills the dolore minim section.
func (p *Tempor10Page) DoloreMinim3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore minim "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MagnaNostrud4 fills the magna nostrud section.
func (p *Tempor10Page) MagnaNostrud4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AliquaIpsum5 fills the aliqua ipsum section.
func (p *Tempor10Page) AliquaIpsum5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
