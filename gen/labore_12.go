package gen

// Labore12Page is one generated labore page.
type Labore12Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// LaboreDolore0 fills the labore dolore section.
func (p *Labore12Page) LaboreDolore0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "labore dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["labore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DoloreAliqua1 fills the dolore aliqua section.
func (p *Labore12Page) DoloreAliqua1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MagnaMinim2 fills the magna minim section.
func (p *Labore12Page) MagnaMinim2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna minim "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AliquaNostrud3 fills the aliqua nostrud section.
func (p *Labore12Page) AliquaNostrud3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EnimIpsum4 fills the enim ipsum section.
func (p *Labore12Page) EnimIpsum4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MinimSit5 fills the minim sit section.
func (p *Labore12Page) MinimSit5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim sit "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
