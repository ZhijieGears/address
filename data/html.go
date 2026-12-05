package data

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// tableRows gives the text of the cells of every <tr> of an HTML page, cell markup removed, entities decoded and
// runs of whitespace (no-break spaces included) made one space.
func tableRows(page []byte) [][]string {
	row := regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	cell := regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	tag := regexp.MustCompile(`(?s)<[^>]*>`)
	var out [][]string
	for _, r := range row.FindAllSubmatch(page, -1) {
		var cells []string
		for _, c := range cell.FindAllSubmatch(r[1], -1) {
			t := html.UnescapeString(string(tag.ReplaceAll(c[1], nil)))
			cells = append(cells, strings.Join(strings.Fields(strings.ReplaceAll(t, " ", " ")), " "))
		}
		out = append(out, cells)
	}
	return out
}

// xlsxRows reads the first worksheet of an Office Open XML workbook (ECMA-376 Part 1, sections 18.3 and 18.4:
// sheetData, shared strings) as rows of cell texts by column letter.
func xlsxRows(b []byte) ([]map[string]string, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	read := func(name string) ([]byte, error) {
		f, err := z.Open(name)
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		return io.ReadAll(f)
	}
	var shared struct {
		Items []struct {
			Text string `xml:"t"`
			Runs []struct {
				Text string `xml:"t"`
			} `xml:"r"`
		} `xml:"si"`
	}
	if sb, err := read("xl/sharedStrings.xml"); err == nil {
		if err := xml.Unmarshal(sb, &shared); err != nil {
			return nil, err
		}
	}
	strs := make([]string, len(shared.Items))
	for i, it := range shared.Items {
		s := it.Text
		for _, r := range it.Runs {
			s += r.Text
		}
		strs[i] = s
	}
	sheet, err := read("xl/worksheets/sheet1.xml")
	if err != nil {
		return nil, err
	}
	var ws struct {
		Rows []struct {
			Cells []struct {
				Ref    string `xml:"r,attr"`
				Type   string `xml:"t,attr"`
				Value  string `xml:"v"`
				Inline string `xml:"is>t"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xml.Unmarshal(sheet, &ws); err != nil {
		return nil, err
	}
	out := make([]map[string]string, 0, len(ws.Rows))
	for _, r := range ws.Rows {
		m := map[string]string{}
		for _, c := range r.Cells {
			col := strings.TrimRight(c.Ref, "0123456789")
			switch c.Type {
			case "s":
				i, err := strconv.Atoi(c.Value)
				if err != nil || i < 0 || i >= len(strs) {
					return nil, fmt.Errorf("cell %s: shared string %q", c.Ref, c.Value)
				}
				m[col] = strs[i]
			case "inlineStr":
				m[col] = c.Inline
			default:
				m[col] = c.Value
			}
		}
		out = append(out, m)
	}
	return out, nil
}
