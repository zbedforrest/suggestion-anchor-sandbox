package gen

// Amet24Page is one generated amet page.
type Amet24Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// AmetConsectetur0 fills the amet consectetur section.
func (p *Amet24Page) AmetConsectetur0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ConsecteturElit1 fills the consectetur elit section.
func (p *Amet24Page) ConsecteturElit1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur elit "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AdipiscingEiusmod2 fills the adipiscing eiusmod section.
func (p *Amet24Page) AdipiscingEiusmod2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ElitIncididunt3 fills the elit incididunt section.
func (p *Amet24Page) ElitIncididunt3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SedDolore4 fills the sed dolore section.
func (p *Amet24Page) SedDolore4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EiusmodAliqua5 fills the eiusmod aliqua section.
func (p *Amet24Page) EiusmodAliqua5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
