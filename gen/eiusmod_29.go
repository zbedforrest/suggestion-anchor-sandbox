package gen

// Eiusmod29Page is one generated eiusmod page.
type Eiusmod29Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// EiusmodTempor0 fills the eiusmod tempor section.
func (p *Eiusmod29Page) EiusmodTempor0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// TemporLabore1 fills the tempor labore section.
func (p *Eiusmod29Page) TemporLabore1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor labore "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IncididuntMagna2 fills the incididunt magna section.
func (p *Eiusmod29Page) IncididuntMagna2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt magna "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LaboreEnim3 fills the labore enim section.
func (p *Eiusmod29Page) LaboreEnim3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore enim "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DoloreVeniam4 fills the dolore veniam section.
func (p *Eiusmod29Page) DoloreVeniam4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MagnaLorem5 fills the magna lorem section.
func (p *Eiusmod29Page) MagnaLorem5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
