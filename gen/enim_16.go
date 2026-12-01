package gen

// Enim16Page is one generated enim page.
type Enim16Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// EnimMinim0 fills the enim minim section.
func (p *Enim16Page) EnimMinim0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim minim "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MinimNostrud1 fills the minim nostrud section.
func (p *Enim16Page) MinimNostrud1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// VeniamIpsum2 fills the veniam ipsum section.
func (p *Enim16Page) VeniamIpsum2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// NostrudSit3 fills the nostrud sit section.
func (p *Enim16Page) NostrudSit3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud sit "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LoremConsectetur4 fills the lorem consectetur section.
func (p *Enim16Page) LoremConsectetur4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IpsumElit5 fills the ipsum elit section.
func (p *Enim16Page) IpsumElit5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum elit "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
