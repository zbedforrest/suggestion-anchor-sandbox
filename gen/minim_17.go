package gen

// Minim17Page is one generated minim page.
type Minim17Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// MinimVeniam0 fills the minim veniam section.
func (p *Minim17Page) MinimVeniam0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "minim veniam "+p.Title)
		if k%3 == 0 {
			p.Tags["minim"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// VeniamLorem1 fills the veniam lorem section.
func (p *Minim17Page) VeniamLorem1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "veniam lorem "+p.Title)
		if k%3 == 0 {
			p.Tags["veniam"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// NostrudDolor2 fills the nostrud dolor section.
func (p *Minim17Page) NostrudDolor2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "nostrud dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["nostrud"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// LoremAmet3 fills the lorem amet section.
func (p *Minim17Page) LoremAmet3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "lorem amet "+p.Title)
		if k%3 == 0 {
			p.Tags["lorem"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// IpsumAdipiscing4 fills the ipsum adipiscing section.
func (p *Minim17Page) IpsumAdipiscing4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DolorSed5 fills the dolor sed section.
func (p *Minim17Page) DolorSed5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor sed "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
