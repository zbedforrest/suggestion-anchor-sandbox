package gen

// Incididunt31Page is one generated incididunt page.
type Incididunt31Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// IncididuntLabore0 fills the incididunt labore section.
func (p *Incididunt31Page) IncididuntLabore0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "incididunt labore "+p.Title)
		if k%3 == 0 {
			p.Tags["incididunt"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LaboreMagna1 fills the labore magna section.
func (p *Incididunt31Page) LaboreMagna1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore magna "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DoloreEnim2 fills the dolore enim section.
func (p *Incididunt31Page) DoloreEnim2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore enim "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MagnaVeniam3 fills the magna veniam section.
func (p *Incididunt31Page) MagnaVeniam3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AliquaLorem4 fills the aliqua lorem section.
func (p *Incididunt31Page) AliquaLorem4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EnimDolor5 fills the enim dolor section.
func (p *Incididunt31Page) EnimDolor5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
