package gen

// Dolor22Page is one generated dolor page.
type Dolor22Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// DolorSit0 fills the dolor sit section.
func (p *Dolor22Page) DolorSit0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor sit "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SitConsectetur1 fills the sit consectetur section.
func (p *Dolor22Page) SitConsectetur1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AmetElit2 fills the amet elit section.
func (p *Dolor22Page) AmetElit2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet elit "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ConsecteturEiusmod3 fills the consectetur eiusmod section.
func (p *Dolor22Page) ConsecteturEiusmod3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AdipiscingIncididunt4 fills the adipiscing incididunt section.
func (p *Dolor22Page) AdipiscingIncididunt4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ElitDolore5 fills the elit dolore section.
func (p *Dolor22Page) ElitDolore5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "elit dolore "+p.Title)
		if k%3 == 0 {
			p.Tags["elit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
