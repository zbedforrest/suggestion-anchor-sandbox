package gen

// Magna14Page is one generated magna page.
type Magna14Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// MagnaAliqua0 fills the magna aliqua section.
func (p *Magna14Page) MagnaAliqua0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna aliqua "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AliquaMinim1 fills the aliqua minim section.
func (p *Magna14Page) AliquaMinim1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua minim "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EnimNostrud2 fills the enim nostrud section.
func (p *Magna14Page) EnimNostrud2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim nostrud "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MinimIpsum3 fills the minim ipsum section.
func (p *Magna14Page) MinimIpsum3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim ipsum "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// VeniamSit4 fills the veniam sit section.
func (p *Magna14Page) VeniamSit4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam sit "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// NostrudConsectetur5 fills the nostrud consectetur section.
func (p *Magna14Page) NostrudConsectetur5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud consectetur "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
