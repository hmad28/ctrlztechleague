package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	ledongpdf "github.com/ledongthuc/pdf"
)

func (s *Server) handleExtractBriefFile(c fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "file brief wajib diunggah (field: file)",
		})
	}
	data, err := readUploadedBytes(fh, 5<<20)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	detected := http.DetectContentType(data)
	isPDF := ext == ".pdf" || bytes.HasPrefix(data, []byte("%PDF-"))
	isText := ext == ".txt" || ext == ".md" || ext == ".csv" || strings.HasPrefix(detected, "text/plain")

	if !isPDF && !isText {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "format brief harus .pdf, .txt, .md, atau .csv",
		})
	}

	var extracted string
	pages := 1
	if isPDF {
		extracted, pages, err = extractPDFText(data)
		if err != nil {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"error": "gagal membaca teks PDF: " + err.Error(),
			})
		}
	} else {
		if !utf8.Valid(data) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "file teks harus menggunakan encoding UTF-8",
			})
		}
		extracted = normalizeExtractedText(string(data))
	}

	if extracted == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "PDF tidak berisi teks yang dapat dibaca (kemungkinan hasil scan gambar). Silakan tempel ringkasan brief di kolom teks.",
		})
	}

	return c.JSON(fiber.Map{
		"filename":   fh.Filename,
		"text":       extracted,
		"page_count": pages,
		"char_count": len(extracted),
	})
}

func extractPDFText(data []byte) (text string, pageCount int, err error) {
	// Third-party Go PDF parsers may panic on malformed xref tables.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("struktur PDF tidak didukung (%v)", r)
		}
	}()

	reader, err := ledongpdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", 0, err
	}
	pageCount = reader.NumPage()
	if pageCount <= 0 {
		return "", 0, nil
	}

	var out strings.Builder
	maxPages := pageCount
	if maxPages > 30 {
		maxPages = 30
	}
	for i := 1; i <= maxPages; i++ {
		p := reader.Page(i)
		if p.V.IsNull() {
			continue
		}
		pageText, perr := p.GetPlainText(nil)
		if perr != nil {
			continue
		}
		trimmed := strings.TrimSpace(pageText)
		if trimmed != "" {
			if out.Len() > 0 {
				out.WriteString("\n\n")
			}
			out.WriteString(trimmed)
		}
	}
	return normalizeExtractedText(out.String()), pageCount, nil
}

func normalizeExtractedText(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	prevEmpty := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if len(cleaned) > 0 && !prevEmpty {
				cleaned = append(cleaned, "")
				prevEmpty = true
			}
			continue
		}
		cleaned = append(cleaned, line)
		prevEmpty = false
	}
	res := strings.TrimSpace(strings.Join(cleaned, "\n"))
	const maxBriefChars = 12000
	if len(res) > maxBriefChars {
		res = res[:maxBriefChars]
	}
	return res
}
