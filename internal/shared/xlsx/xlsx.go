// Package xlsx provides a minimal dependency-free xlsx builder and reader for
// admin import/export flows (single worksheet, inlineStr/sharedStrings).
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Build creates a single-sheet xlsx workbook from rows.
func Build(sheetName string, rows [][]string) ([]byte, error) {
	if sheetName == "" {
		sheetName = "Sheet1"
	}
	sheetXML := buildSheetXML(rows)
	files := []struct {
		name string
		body string
	}{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
			`</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
			`</Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="` + xmlEscape(sheetName) + `" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
			`</Relationships>`},
		{"xl/worksheets/sheet1.xml", sheetXML},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildSheetXML(rows [][]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for r, row := range rows {
		b.WriteString(fmt.Sprintf(`<row r="%d">`, r+1))
		for c, val := range row {
			b.WriteString(`<c r="`)
			b.WriteString(fmt.Sprintf("%s%d", columnName(c), r+1))
			b.WriteString(`" t="inlineStr"><is><t xml:space="preserve">`)
			b.WriteString(xmlEscape(val))
			b.WriteString(`</t></is></c>`)
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

func columnName(index int) string {
	name := ""
	for i := index + 1; i > 0; i = (i - 1) / 26 {
		name = string(rune('A'+(i-1)%26)) + name
	}
	return name
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

const (
	maxXlsxEntries    = 512
	maxXlsxEntryBytes = int64(16 << 20)
	maxXlsxTotalBytes = int64(64 << 20)
)

// ReadFirstSheet parses the first worksheet of an xlsx file into rows.
func ReadFirstSheet(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("xlsx: open: %w", err)
	}
	if len(zr.File) > maxXlsxEntries {
		return nil, fmt.Errorf("xlsx: too many archive entries")
	}
	files := make(map[string][]byte, len(zr.File))
	var totalBytes int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("xlsx: open %s: %w", f.Name, err)
		}
		body, rerr := io.ReadAll(io.LimitReader(rc, maxXlsxEntryBytes+1))
		_ = rc.Close()
		if rerr != nil {
			return nil, fmt.Errorf("xlsx: read %s: %w", f.Name, rerr)
		}
		if int64(len(body)) > maxXlsxEntryBytes {
			return nil, fmt.Errorf("xlsx: entry too large: %s", f.Name)
		}
		totalBytes += int64(len(body))
		if totalBytes > maxXlsxTotalBytes {
			return nil, fmt.Errorf("xlsx: archive too large")
		}
		files[f.Name] = body
	}
	shared := readSharedStrings(files["xl/sharedStrings.xml"])
	sheetPath := firstSheetPath(files)
	sheet, ok := files[sheetPath]
	if !ok {
		if sheet, ok = files["xl/worksheets/sheet1.xml"]; !ok {
			return nil, fmt.Errorf("xlsx: worksheet not found")
		}
	}
	return readWorksheet(sheet, shared)
}

func firstSheetPath(files map[string][]byte) string {
	rels, ok := files["xl/_rels/workbook.xml.rels"]
	if !ok {
		return "xl/worksheets/sheet1.xml"
	}
	type rel struct {
		Type   string `xml:"Type,attr"`
		Target string `xml:"Target,attr"`
	}
	var doc struct {
		Rels []rel `xml:"Relationship"`
	}
	if err := xml.Unmarshal(rels, &doc); err != nil {
		return "xl/worksheets/sheet1.xml"
	}
	for _, r := range doc.Rels {
		if strings.Contains(r.Type, "/worksheet") && r.Target != "" {
			target := strings.TrimPrefix(r.Target, "/")
			if !strings.HasPrefix(target, "xl/") {
				target = "xl/" + target
			}
			return target
		}
	}
	return "xl/worksheets/sheet1.xml"
}

func readSharedStrings(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	var out []string
	inSI, inT := false, false
	var cur strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				cur.Reset()
			case "t":
				if inSI {
					inT = true
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "si":
				if inSI {
					out = append(out, cur.String())
					inSI = false
				}
			}
		case xml.CharData:
			if inSI && inT {
				cur.Write([]byte(t))
			}
		}
	}
	return out
}

func readWorksheet(b []byte, shared []string) ([][]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(b))
	var rows [][]string
	var curRow []string
	var cellVal strings.Builder
	inV, inIs, inCell := false, false, false
	cellType, cellRef := "", ""
	for {
		tok, err := dec.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("xlsx: parse sheet: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				curRow = nil
			case "c":
				inCell = true
				cellVal.Reset()
				cellType, cellRef = "", ""
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "t":
						cellType = a.Value
					case "r":
						cellRef = a.Value
					}
				}
			case "v":
				if inCell {
					inV = true
				}
			case "is":
				if inCell {
					inIs = true
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				inV = false
			case "is":
				inIs = false
			case "c":
				if inCell {
					val := cellVal.String()
					if cellType == "s" {
						if idx, perr := strconv.Atoi(strings.TrimSpace(val)); perr == nil && idx >= 0 && idx < len(shared) {
							val = shared[idx]
						}
					}
					col := columnIndex(cellRef)
					for len(curRow) <= col {
						curRow = append(curRow, "")
					}
					curRow[col] = val
					inCell = false
				}
			case "row":
				rows = append(rows, curRow)
				curRow = nil
			}
		case xml.CharData:
			if inCell && (inV || inIs) {
				cellVal.Write([]byte(t))
			}
		}
	}
	return rows, nil
}

func columnIndex(ref string) int {
	col := 0
	for _, r := range ref {
		if r >= 'A' && r <= 'Z' {
			col = col*26 + int(r-'A'+1)
		} else if r >= 'a' && r <= 'z' {
			col = col*26 + int(r-'a'+1)
		} else {
			break
		}
	}
	if col <= 0 {
		return 0
	}
	return col - 1
}
