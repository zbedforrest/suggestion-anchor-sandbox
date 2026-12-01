package gen

// Consectetur25Page is one generated consectetur page.
type Consectetur25Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// ConsecteturAdipiscing0 fills the consectetur adipiscing section.
func (p *Consectetur25Page) ConsecteturAdipiscing0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AdipiscingSed1 fills the adipiscing sed section.
func (p *Consectetur25Page) AdipiscingSed1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing sed "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ElitTempor2 fills the elit tempor section.
func (p *Consectetur25Page) ElitTempor2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SedLabore3 fills the sed labore section.
func (p *Consectetur25Page) SedLabore3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed labore "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EiusmodMagna4 fills the eiusmod magna section.
func (p *Consectetur25Page) EiusmodMagna4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "eiusmod magna "+p.Title)
		if k%3 == 0 {
			p.Tags["eiusmod"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// TemporEnim5 fills the tempor enim section.
func (p *Consectetur25Page) TemporEnim5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "tempor enim "+p.Title)
		if k%3 == 0 {
			p.Tags["tempor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
