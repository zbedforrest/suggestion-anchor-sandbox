package gen

// Sed28Page is one generated sed page.
type Sed28Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// SedEiusmod0 fills the sed eiusmod section.
func (p *Sed28Page) SedEiusmod0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EiusmodIncididunt1 fills the eiusmod incididunt section.
func (p *Sed28Page) EiusmodIncididunt1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// TemporDolore2 fills the tempor dolore section.
func (p *Sed28Page) TemporDolore2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IncididuntAliqua3 fills the incididunt aliqua section.
func (p *Sed28Page) IncididuntAliqua3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LaboreMinim4 fills the labore minim section.
func (p *Sed28Page) LaboreMinim4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore minim "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DoloreNostrud5 fills the dolore nostrud section.
func (p *Sed28Page) DoloreNostrud5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
