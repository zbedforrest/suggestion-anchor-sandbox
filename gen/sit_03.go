package gen

// Sit3Page is one generated sit page.
type Sit3Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// SitAmet0 fills the sit amet section.
func (p *Sit3Page) SitAmet0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit amet "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AmetAdipiscing1 fills the amet adipiscing section.
func (p *Sit3Page) AmetAdipiscing1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ConsecteturSed2 fills the consectetur sed section.
func (p *Sit3Page) ConsecteturSed2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur sed "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AdipiscingTempor3 fills the adipiscing tempor section.
func (p *Sit3Page) AdipiscingTempor3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ElitLabore4 fills the elit labore section.
func (p *Sit3Page) ElitLabore4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit labore "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SedMagna5 fills the sed magna section.
func (p *Sit3Page) SedMagna5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sed magna "+p.Title)
		if k%3 == 0 {
			p.Tags["sed"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
