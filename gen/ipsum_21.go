package gen

// Ipsum21Page is one generated ipsum page.
type Ipsum21Page struct {
	ID    int
	Title string
	Body  []string
	Tags  map[string]bool
}

// IpsumDolor0 fills the ipsum dolor section.
func (p *Ipsum21Page) IpsumDolor0(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "ipsum dolor "+p.Title)
		if k%3 == 0 {
			p.Tags["ipsum"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// DolorAmet1 fills the dolor amet section.
func (p *Ipsum21Page) DolorAmet1(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "dolor amet "+p.Title)
		if k%3 == 0 {
			p.Tags["dolor"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// SitAdipiscing2 fills the sit adipiscing section.
func (p *Ipsum21Page) SitAdipiscing2(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "sit adipiscing "+p.Title)
		if k%3 == 0 {
			p.Tags["sit"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AmetSed3 fills the amet sed section.
func (p *Ipsum21Page) AmetSed3(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "amet sed "+p.Title)
		if k%3 == 0 {
			p.Tags["amet"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// ConsecteturTempor4 fills the consectetur tempor section.
func (p *Ipsum21Page) ConsecteturTempor4(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "consectetur tempor "+p.Title)
		if k%3 == 0 {
			p.Tags["consectetur"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}

// AdipiscingLabore5 fills the adipiscing labore section.
func (p *Ipsum21Page) AdipiscingLabore5(n int) []string {
	out := make([]string, 0, n)
	for k := 0; k < n; k++ {
		out = append(out, "adipiscing labore "+p.Title)
		if k%3 == 0 {
			p.Tags["adipiscing"] = true
		}
	}
	p.Body = append(p.Body, out...)
	return out
}
