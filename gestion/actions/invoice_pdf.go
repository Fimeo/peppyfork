package actions

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"app/models"
)

// MethodLabels names the payment methods as the box's documents print them.
var MethodLabels = map[string]string{"sepa": "Prélèvement SEPA", "online": "Paiement en ligne", "card": "Carte bancaire",
	"cash": "Espèces", "transfer": "Virement", "check": "Chèque", "free": "Offert"}

// InvoicePDF lays an invoice or a credit note out on A4 pages. It writes the PDF itself with the
// standard Helvetica fonts every reader has, so no library or font file is needed...
func InvoicePDF(inv models.Invoice, loc *time.Location) []byte {
	doc := &pdfDoc{}
	page := doc.newPage()
	seller := inv.Seller.V
	sign := int64(1)
	if inv.IsCreditNote() {
		sign = -1
	}
	money := func(cents int64) string { return pdfEuros(sign * cents) }
	const left, right = 50.0, 545.0

	y := 790.0
	page.text(left, y, 16, true, seller.Name)
	page.textRight(right, y, 22, true, strings.ToUpper(inv.Title()))
	y -= 18
	sellerLines := []string{}
	if seller.LegalName != "" && seller.LegalName != seller.Name {
		sellerLines = append(sellerLines, seller.LegalName)
	}
	sellerLines = append(sellerLines, seller.LegalForm, seller.Address, strings.TrimSpace(seller.Zip+" "+seller.City))
	if seller.Siret != "" {
		sellerLines = append(sellerLines, "SIRET : "+seller.Siret)
	}
	if seller.VatNumber != "" && !seller.VatExempt {
		sellerLines = append(sellerLines, "N° TVA intracommunautaire : "+seller.VatNumber)
	}
	sellerLines = append(sellerLines, strings.Join(nonEmpty(seller.Email, seller.Phone), " · "))
	sy := y
	for _, l := range nonEmpty(sellerLines...) {
		page.text(left, sy, 9, false, l)
		sy -= 12
	}
	ry := y - 4
	page.textRight(right, ry, 11, true, "N° "+inv.Number)
	ry -= 14
	page.textRight(right, ry, 9, false, "Date : "+inv.IssuedAt.In(loc).Format("02/01/2006"))
	if inv.CreditedInvoice != nil {
		ry -= 12
		page.textRight(right, ry, 9, false, "Facture d'origine : "+inv.CreditedInvoice.Number+" du "+inv.CreditedInvoice.IssuedAt.In(loc).Format("02/01/2006"))
	}
	if inv.Reason != "" {
		ry -= 12
		page.textRight(right, ry, 9, false, "Motif : "+inv.Reason)
	}

	y = min(sy, ry) - 24
	page.gray(left, y-4, 250, 1, 0.75)
	y -= 16
	page.text(left, y, 8, true, "CLIENT")
	y -= 14
	page.text(left, y, 11, true, inv.CustomerName)
	for _, l := range nonEmpty(inv.CustomerAddress, inv.CustomerEmail) {
		y -= 12
		page.text(left, y, 9, false, l)
	}

	cols := []struct {
		label string
		x     float64
	}{{"Qté", 320}, {"PU TTC", 385}, {"TVA", 430}, {"Total HT", 490}, {"Total TTC", right}}
	header := func(y float64) {
		page.gray(left-4, y-5, right-left+8, 17, 0.92)
		page.text(left, y, 8, true, "DÉSIGNATION")
		for _, c := range cols {
			page.textRight(c.x, y, 8, true, strings.ToUpper(c.label))
		}
	}
	y -= 36
	header(y)
	y -= 20
	for _, l := range inv.Lines.V {
		wrapped := wrapText(l.Label, 9, 230)
		if y-float64(len(wrapped)*12) < 150 {
			page = doc.newPage()
			y = 790
			header(y)
			y -= 20
		}
		values := []string{fmt.Sprint(l.Quantity), pdfEuros(sign * l.UnitInclCents), VatRateLabel(l.VatRate),
			money(l.TotalExclCents), money(l.TotalInclCents)}
		for i, c := range cols {
			page.textRight(c.x, y, 9, false, values[i])
		}
		for _, w := range wrapped {
			page.text(left, y, 9, false, w)
			y -= 12
		}
		y -= 4
		page.gray(left, y+6, right-left, 0.5, 0.85)
	}

	y -= 10
	totals := [][2]string{{"Total HT", money(inv.TotalExclCents)}}
	for _, t := range inv.VatTotals() {
		if seller.VatExempt {
			break
		}
		totals = append(totals, [2]string{"TVA " + VatRateLabel(t.Rate) + " sur " + money(t.ExclCents), money(t.VatCents)})
	}
	for _, t := range totals {
		page.text(340, y, 9, false, t[0])
		page.textRight(right, y, 9, false, t[1])
		y -= 13
	}
	page.gray(340, y+4, right-340, 0.8, 0.3)
	y -= 6
	page.text(340, y, 11, true, "Total TTC")
	page.textRight(right, y, 11, true, money(inv.TotalInclCents))
	y -= 26

	if seller.VatExempt {
		page.text(left, y, 9, false, models.VatExemptMention)
		y -= 13
	}
	method := MethodLabels[inv.PaymentMethod]
	if inv.IsCreditNote() {
		page.text(left, y, 9, false, "Montant remboursé ou déduit : "+pdfEuros(inv.TotalInclCents))
	} else if method != "" {
		page.text(left, y, 9, false, "Acquittée le "+inv.IssuedAt.In(loc).Format("02/01/2006")+" · "+method)
	}

	footer := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(seller.Footer, "\r\n", "\n"), "\n") {
		footer = append(footer, wrapText(l, 7.5, right-left)...)
	}
	legal := strings.Join(nonEmpty(seller.LegalName, seller.LegalForm, prefixed("SIRET ", seller.Siret)), " · ")
	footer = nonEmpty(append(footer, legal)...)
	for i, p := range doc.pages {
		fy := 40.0 + float64(len(footer))*10
		for _, l := range footer {
			p.text(left, fy, 7.5, false, l)
			fy -= 10
		}
		p.textRight(right, 30, 7.5, false, fmt.Sprintf("%s · page %d/%d", inv.Number, i+1, len(doc.pages)))
	}
	return doc.bytes()
}

func prefixed(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

func pdfEuros(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	units := fmt.Sprint(cents / 100)
	var grouped []string
	for len(units) > 3 {
		grouped = append([]string{units[len(units)-3:]}, grouped...)
		units = units[:len(units)-3]
	}
	grouped = append([]string{units}, grouped...)
	return fmt.Sprintf("%s%s,%02d €", sign, strings.Join(grouped, " "), cents%100)
}

type pdfDoc struct{ pages []*pdfPage }

type pdfPage struct{ content bytes.Buffer }

func (d *pdfDoc) newPage() *pdfPage {
	p := &pdfPage{}
	d.pages = append(d.pages, p)
	return p
}

func (p *pdfPage) text(x, y, size float64, bold bool, s string) {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(&p.content, "BT /%s %.1f Tf %.2f %.2f Td (%s) Tj ET\n", font, size, x, y, pdfString(s))
}

func (p *pdfPage) textRight(x, y, size float64, bold bool, s string) {
	p.text(x-textWidth(s, size, bold), y, size, bold, s)
}

// gray fills a rectangle, for the table header and the rules between lines.
func (p *pdfPage) gray(x, y, w, h, level float64) {
	fmt.Fprintf(&p.content, "%.2f g %.2f %.2f %.2f %.2f re f 0 g\n", level, x, y, w, h)
}

func (d *pdfDoc) bytes() []byte {
	var out bytes.Buffer
	var offsets []int
	object := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	kids := make([]string, len(d.pages))
	for i := range d.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(d.pages)))
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	for i, p := range d.pages {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", 6+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.content.Len(), p.content.String()))
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}

// winAnsi maps the characters French text uses onto the fonts' WinAnsi encoding.
var winAnsi = map[rune]byte{'€': 0x80, '‚': 0x82, '„': 0x84, '…': 0x85, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94,
	'•': 0x95, '–': 0x96, '—': 0x97, 'œ': 0x9c, 'Œ': 0x8c, 'Ÿ': 0x9f, ' ': ' ', ' ': ' '}

func pdfString(s string) string {
	var b strings.Builder
	for _, r := range s {
		c, ok := winAnsi[r]
		switch {
		case ok:
		case r < 0x80 && r >= 0x20:
			c = byte(r)
		case r >= 0xa0 && r <= 0xff:
			c = byte(r)
		default:
			c = '?'
		}
		if c == '(' || c == ')' || c == '\\' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// helvetica holds the widths of Helvetica's ASCII characters, in thousandths of the font size.
var helvetica = []float64{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
	556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
	1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
	667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
	333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584}

// textWidth measures text in points; accented letters count as their base letter, and bold text
// a little wider except for figures, which keep the same width in both fonts...
func textWidth(s string, size float64, bold bool) float64 {
	total := 0.0
	for _, r := range s {
		w := 556.0
		if r >= 0x20 && r <= 0x7e {
			w = helvetica[r-0x20]
		}
		if bold && (r < '0' || r > '9') && r != ' ' && r != ',' && r != '.' {
			w *= 1.07
		}
		total += w
	}
	return total * size / 1000
}

func wrapText(s string, size, width float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + word)
		if line != "" && textWidth(next, size, false) > width {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	if line != "" || len(lines) == 0 {
		lines = append(lines, line)
	}
	return lines
}
