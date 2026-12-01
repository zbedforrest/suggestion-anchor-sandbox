package gen

// Veniam18Page is one generated veniam page.
type Veniam18Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// VeniamNostrud0 fills the veniam nostrud section.
func (p *Veniam18Page) VeniamNostrud0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// NostrudIpsum1 fills the nostrud ipsum section.
func (p *Veniam18Page) NostrudIpsum1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LoremSit2 fills the lorem sit section.
func (p *Veniam18Page) LoremSit2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem sit "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IpsumConsectetur3 fills the ipsum consectetur section.
func (p *Veniam18Page) IpsumConsectetur3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DolorElit4 fills the dolor elit section.
func (p *Veniam18Page) DolorElit4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor elit "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SitEiusmod5 fills the sit eiusmod section.
func (p *Veniam18Page) SitEiusmod5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit eiusmod "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
