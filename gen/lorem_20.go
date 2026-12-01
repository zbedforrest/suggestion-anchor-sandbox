package gen

// Lorem20Page is one generated lorem page.
type Lorem20Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// LoremIpsum0 fills the lorem ipsum section.
func (p *Lorem20Page) LoremIpsum0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IpsumSit1 fills the ipsum sit section.
func (p *Lorem20Page) IpsumSit1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum sit "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DolorConsectetur2 fills the dolor consectetur section.
func (p *Lorem20Page) DolorConsectetur2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SitElit3 fills the sit elit section.
func (p *Lorem20Page) SitElit3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit elit "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AmetEiusmod4 fills the amet eiusmod section.
func (p *Lorem20Page) AmetEiusmod4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ConsecteturIncididunt5 fills the consectetur incididunt section.
func (p *Lorem20Page) ConsecteturIncididunt5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur incididunt "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
