package gen

// Adipiscing26Page is one generated adipiscing page.
type Adipiscing26Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// AdipiscingElit0 fills the adipiscing elit section.
func (p *Adipiscing26Page) AdipiscingElit0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing elit "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ElitEiusmod1 fills the elit eiusmod section.
func (p *Adipiscing26Page) ElitEiusmod1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SedIncididunt2 fills the sed incididunt section.
func (p *Adipiscing26Page) SedIncididunt2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EiusmodDolore3 fills the eiusmod dolore section.
func (p *Adipiscing26Page) EiusmodDolore3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// TemporAliqua4 fills the tempor aliqua section.
func (p *Adipiscing26Page) TemporAliqua4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IncididuntMinim5 fills the incididunt minim section.
func (p *Adipiscing26Page) IncididuntMinim5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt minim "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
