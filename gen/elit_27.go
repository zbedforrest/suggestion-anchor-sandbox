package gen

// Elit27Page is one generated elit page.
type Elit27Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// ElitSed0 fills the elit sed section.
func (p *Elit27Page) ElitSed0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit sed "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SedTempor1 fills the sed tempor section.
func (p *Elit27Page) SedTempor1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EiusmodLabore2 fills the eiusmod labore section.
func (p *Elit27Page) EiusmodLabore2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod labore "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// TemporMagna3 fills the tempor magna section.
func (p *Elit27Page) TemporMagna3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor magna "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IncididuntEnim4 fills the incididunt enim section.
func (p *Elit27Page) IncididuntEnim4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt enim "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LaboreVeniam5 fills the labore veniam section.
func (p *Elit27Page) LaboreVeniam5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
