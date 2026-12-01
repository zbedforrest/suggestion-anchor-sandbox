package gen

// Dolore13Page is one generated dolore page.
type Dolore13Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// DoloreMagna0 fills the dolore magna section.
func (p *Dolore13Page) DoloreMagna0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolore magna "+p.Title)
		if k%3 == 0 {
			p.Tags["dolore"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MagnaEnim1 fills the magna enim section.
func (p *Dolore13Page) MagnaEnim1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "magna enim "+p.Title)
		if k%3 == 0 {
			p.Tags["magna"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AliquaVeniam2 fills the aliqua veniam section.
func (p *Dolore13Page) AliquaVeniam2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "aliqua veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["aliqua"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// EnimLorem3 fills the enim lorem section.
func (p *Dolore13Page) EnimLorem3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "enim lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["enim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// MinimDolor4 fills the minim dolor section.
func (p *Dolore13Page) MinimDolor4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// VeniamAmet5 fills the veniam amet section.
func (p *Dolore13Page) VeniamAmet5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam amet "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
