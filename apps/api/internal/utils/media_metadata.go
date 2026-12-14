package utils

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// ExtractedMediaMetadata stores forensic capture, device, GPS, and file metadata extracted from images, videos, or PDFs.
type ExtractedMediaMetadata struct {
	CapturedAt         string   `json:"captured_at,omitempty"`
	DeviceModel        string   `json:"device_model,omitempty"`
	Make               string   `json:"make,omitempty"`
	Model              string   `json:"model,omitempty"`
	Software           string   `json:"software,omitempty"`
	Creator            string   `json:"creator,omitempty"`
	Producer           string   `json:"producer,omitempty"`
	Author             string   `json:"author,omitempty"`
	Title              string   `json:"title,omitempty"`
	MimeType           string   `json:"mime_type,omitempty"`
	FileName           string   `json:"file_name,omitempty"`
	SizeBytes          int64    `json:"size_bytes,omitempty"`
	Width              int      `json:"width,omitempty"`
	Height             int      `json:"height,omitempty"`
	DurationSeconds    *float64 `json:"duration_seconds,omitempty"`
	Latitude           *float64 `json:"latitude,omitempty"`
	Longitude          *float64 `json:"longitude,omitempty"`
	FileLastModified   string   `json:"file_last_modified,omitempty"`
	DateTimeOriginal   string   `json:"date_time_original,omitempty"`
	OffsetTimeOriginal string   `json:"offset_time_original,omitempty"`
}

// watZone defaults camera wall-clock EXIF timestamps without an explicit offset to WAT (UTC+1).
var watZone = time.FixedZone("WAT", 3600)

// NormalizeAgentMediaMetadata parses JSON metadata submitted by the frontend and promotes captured_at and device_model.
func NormalizeAgentMediaMetadata(raw json.RawMessage) (pgtype.Timestamptz, pgtype.Text, []byte) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return pgtype.Timestamptz{}, pgtype.Text{}, nil
	}

	var metaMap map[string]any
	if err := json.Unmarshal(trimmed, &metaMap); err != nil || len(metaMap) == 0 {
		return pgtype.Timestamptz{}, pgtype.Text{}, nil
	}

	var parsed ExtractedMediaMetadata
	_ = json.Unmarshal(trimmed, &parsed)

	var capturedAt pgtype.Timestamptz
	if ts := strings.TrimSpace(parsed.CapturedAt); ts != "" {
		if t, err := parseFlexibleTimestamp(ts, parsed.OffsetTimeOriginal); err == nil {
			capturedAt = pgtype.Timestamptz{Time: t.UTC(), Valid: true}
		}
	} else if dto := strings.TrimSpace(parsed.DateTimeOriginal); dto != "" {
		if t, err := parseFlexibleTimestamp(dto, parsed.OffsetTimeOriginal); err == nil {
			capturedAt = pgtype.Timestamptz{Time: t.UTC(), Valid: true}
			metaMap["captured_at"] = t.UTC().Format(time.RFC3339)
		}
	}

	deviceModel := buildDeviceModel(parsed.DeviceModel, parsed.Make, parsed.Model, parsed.Creator, parsed.Producer)
	var deviceText pgtype.Text
	if deviceModel != "" {
		deviceText = pgtype.Text{String: deviceModel, Valid: true}
		if _, ok := metaMap["device_model"]; !ok {
			metaMap["device_model"] = deviceModel
		}
	}

	compact, err := json.Marshal(metaMap)
	if err != nil {
		return capturedAt, deviceText, nil
	}
	return capturedAt, deviceText, compact
}

// ExtractDocumentMetadata extracts forensic EXIF, dimensions, and PDF metadata from raw downloaded bytes before re-encoding.
func ExtractDocumentMetadata(data []byte, contentType string) *ExtractedMediaMetadata {
	if len(data) == 0 {
		return nil
	}

	detected := contentType
	if detected == "" {
		detected = http.DetectContentType(data)
	}

	meta := &ExtractedMediaMetadata{
		MimeType:  detected,
		SizeBytes: int64(len(data)),
	}

	if detected == "application/pdf" || bytes.HasPrefix(data, []byte("%PDF-")) {
		meta.MimeType = "application/pdf"
		extractPDFMetadata(data, meta)
		// Also inspect embedded JPEG EXIF inside scanned IReV PDFs if camera info is missing.
		if meta.Make == "" && meta.Model == "" && meta.Latitude == nil {
			extractEmbeddedPDFJpegEXIF(data, meta)
		}
	} else {
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
			meta.Width = cfg.Width
			meta.Height = cfg.Height
		}
		extractJPEGEXIF(data, meta)
	}

	meta.DeviceModel = buildDeviceModel(meta.DeviceModel, meta.Make, meta.Model, meta.Creator, meta.Producer)
	if meta.CapturedAt == "" && meta.DateTimeOriginal != "" {
		if t, err := parseFlexibleTimestamp(meta.DateTimeOriginal, meta.OffsetTimeOriginal); err == nil {
			meta.CapturedAt = t.UTC().Format(time.RFC3339)
		}
	}

	return meta
}

// ToDBMetadata converts ExtractedMediaMetadata into promoted SQL columns and JSONB bytes.
func (m *ExtractedMediaMetadata) ToDBMetadata() (pgtype.Timestamptz, pgtype.Text, []byte) {
	if m == nil {
		return pgtype.Timestamptz{}, pgtype.Text{}, nil
	}
	var capturedAt pgtype.Timestamptz
	if m.CapturedAt != "" {
		if t, err := parseFlexibleTimestamp(m.CapturedAt, m.OffsetTimeOriginal); err == nil {
			capturedAt = pgtype.Timestamptz{Time: t.UTC(), Valid: true}
		}
	}
	var deviceModel pgtype.Text
	if dm := truncateStr(strings.TrimSpace(m.DeviceModel), 150); dm != "" {
		deviceModel = pgtype.Text{String: dm, Valid: true}
	}
	b, err := json.Marshal(m)
	if err != nil {
		return capturedAt, deviceModel, nil
	}
	return capturedAt, deviceModel, b
}

func buildDeviceModel(explicit, makeName, modelName, creator, producer string) string {
	candidates := []string{strings.TrimSpace(explicit)}
	mk := strings.TrimSpace(makeName)
	md := strings.TrimSpace(modelName)
	if mk != "" && md != "" {
		if strings.HasPrefix(strings.ToLower(md), strings.ToLower(mk)) {
			candidates = append(candidates, md)
		} else {
			candidates = append(candidates, mk+" "+md)
		}
	} else if md != "" {
		candidates = append(candidates, md)
	} else if mk != "" {
		candidates = append(candidates, mk)
	}
	candidates = append(candidates, strings.TrimSpace(creator), strings.TrimSpace(producer))

	for _, c := range candidates {
		if c != "" {
			return truncateStr(c, 150)
		}
	}
	return ""
}

func truncateStr(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxRunes])
}

func parseFlexibleTimestamp(raw, offset string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, strconv.ErrSyntax
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}
	// EXIF format: "2006:01:02 15:04:05"
	if len(raw) >= 19 && raw[4] == ':' && raw[7] == ':' {
		offset = strings.TrimSpace(offset)
		if offset != "" && (strings.HasPrefix(offset, "+") || strings.HasPrefix(offset, "-")) {
			if t, err := time.Parse("2006:01:02 15:04:05-07:00", raw[:19]+offset); err == nil {
				return t, nil
			}
		}
		if t, err := time.ParseInLocation("2006:01:02 15:04:05", raw[:19], watZone); err == nil {
			return t, nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}

// ── Pure-Go PDF Info Dictionary & XMP Parser ──────────────────────────────

var pdfDateRe = regexp.MustCompile(`^(?:D:)?(\d{4})(\d{2})?(\d{2})?(\d{2})?(\d{2})?(\d{2})?([Zz+-].*)?$`)

func extractPDFMetadata(data []byte, meta *ExtractedMediaMetadata) {
	// Read literal PDF Info dictionary values: /Key (Value)
	extractKey := func(key string) string {
		prefix := []byte("/" + key)
		idx := 0
		for idx < len(data) {
			pos := bytes.Index(data[idx:], prefix)
			if pos < 0 {
				return ""
			}
			after := idx + pos + len(prefix)
			// Skip whitespace before '('
			for after < len(data) && (data[after] == ' ' || data[after] == '\t' || data[after] == '\r' || data[after] == '\n') {
				after++
			}
			if after < len(data) && data[after] == '(' {
				if val := readPDFLiteralString(data[after:]); val != "" {
					return val
				}
			}
			idx += pos + len(prefix)
		}
		return ""
	}

	meta.Creator = cleanMetadataString(extractKey("Creator"))
	meta.Producer = cleanMetadataString(extractKey("Producer"))
	meta.Author = cleanMetadataString(extractKey("Author"))
	meta.Title = cleanMetadataString(extractKey("Title"))

	creationDate := cleanMetadataString(extractKey("CreationDate"))
	modDate := cleanMetadataString(extractKey("ModDate"))

	// Fallback to XMP XML tags when Info dictionary strings are compressed or absent.
	if meta.Creator == "" {
		meta.Creator = extractXMPValue(data, "xmp:CreatorTool")
	}
	if meta.Producer == "" {
		meta.Producer = extractXMPValue(data, "pdf:Producer")
	}
	if creationDate == "" {
		creationDate = extractXMPValue(data, "xmp:CreateDate")
	}
	if modDate == "" {
		modDate = extractXMPValue(data, "xmp:ModifyDate")
	}

	if creationDate != "" {
		meta.DateTimeOriginal = creationDate
		if t, err := parsePDFDate(creationDate); err == nil {
			meta.CapturedAt = t.UTC().Format(time.RFC3339)
		} else if t, err := parseFlexibleTimestamp(creationDate, ""); err == nil {
			meta.CapturedAt = t.UTC().Format(time.RFC3339)
		}
	} else if modDate != "" {
		meta.DateTimeOriginal = modDate
		if t, err := parsePDFDate(modDate); err == nil {
			meta.CapturedAt = t.UTC().Format(time.RFC3339)
		} else if t, err := parseFlexibleTimestamp(modDate, ""); err == nil {
			meta.CapturedAt = t.UTC().Format(time.RFC3339)
		}
	}
}

func readPDFLiteralString(buf []byte) string {
	if len(buf) < 2 || buf[0] != '(' {
		return ""
	}
	var out []byte
	depth := 0
	for i := 0; i < len(buf) && len(out) < 512; i++ {
		c := buf[i]
		if c == '(' {
			depth++
			if depth > 1 {
				out = append(out, c)
			}
			continue
		}
		if c == ')' {
			depth--
			if depth == 0 {
				break
			}
			out = append(out, c)
			continue
		}
		if c == '\\' && i+1 < len(buf) {
			i++
			out = append(out, buf[i])
			continue
		}
		out = append(out, c)
	}
	// Strip UTF-16BE BOM (\xFE\xFF) if present in PDF string
	if len(out) >= 2 && out[0] == 0xFE && out[1] == 0xFF {
		var ascii []byte
		for i := 2; i+1 < len(out); i += 2 {
			if out[i] == 0 && out[i+1] >= 0x20 && out[i+1] < 0x7F {
				ascii = append(ascii, out[i+1])
			}
		}
		return string(ascii)
	}
	return string(out)
}

func extractXMPValue(data []byte, tag string) string {
	openTag := []byte("<" + tag + ">")
	closeTag := []byte("</" + tag + ">")
	start := bytes.Index(data, openTag)
	if start < 0 {
		return ""
	}
	rest := data[start+len(openTag):]
	end := bytes.Index(rest, closeTag)
	if end < 0 || end > 512 {
		return ""
	}
	return cleanMetadataString(string(rest[:end]))
}

func parsePDFDate(raw string) (time.Time, error) {
	m := pdfDateRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return time.Time{}, strconv.ErrSyntax
	}
	numOrDefault := func(s string, def int) int {
		if s == "" {
			return def
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			return def
		}
		return v
	}
	year := numOrDefault(m[1], 1970)
	month := time.Month(numOrDefault(m[2], 1))
	day := numOrDefault(m[3], 1)
	hour := numOrDefault(m[4], 0)
	min := numOrDefault(m[5], 0)
	sec := numOrDefault(m[6], 0)

	loc := time.UTC
	tz := strings.TrimSpace(m[7])
	if tz != "" && (tz[0] == '+' || tz[0] == '-') {
		sign := 1
		if tz[0] == '-' {
			sign = -1
		}
		digits := strings.NewReplacer("'", "", ":", "", "+", "", "-", "").Replace(tz)
		if len(digits) >= 2 {
			oh, _ := strconv.Atoi(digits[:2])
			om := 0
			if len(digits) >= 4 {
				om, _ = strconv.Atoi(digits[2:4])
			}
			loc = time.FixedZone("PDF", sign*(oh*3600+om*60))
		}
	}
	return time.Date(year, month, day, hour, min, sec, 0, loc), nil
}

func extractEmbeddedPDFJpegEXIF(data []byte, meta *ExtractedMediaMetadata) {
	exifSig := []byte("Exif\x00\x00")
	pos := bytes.Index(data, exifSig)
	if pos < 0 {
		return
	}
	tiffStart := pos + len(exifSig)
	if tiffStart+8 <= len(data) {
		parseTIFFEXIF(data[tiffStart:], meta)
	}
}

// ── Pure-Go JPEG EXIF Parser ─────────────────────────────────────────────

func extractJPEGEXIF(data []byte, meta *ExtractedMediaMetadata) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			break
		}
		// Skip fill bytes
		for i < len(data) && data[i] == 0xFF {
			i++
		}
		if i >= len(data) {
			break
		}
		marker := data[i]
		i++
		if marker == 0xDA || marker == 0xD9 {
			break // Start of Scan or End of Image
		}
		if i+2 > len(data) {
			break
		}
		segLen := int(binary.BigEndian.Uint16(data[i : i+2]))
		if segLen < 2 || i+segLen > len(data) {
			break
		}
		payload := data[i+2 : i+segLen]
		if marker == 0xE1 && bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
			parseTIFFEXIF(payload[6:], meta)
			return
		}
		i += segLen
	}
}

func parseTIFFEXIF(tiff []byte, meta *ExtractedMediaMetadata) {
	if len(tiff) < 8 {
		return
	}
	var order binary.ByteOrder
	switch string(tiff[0:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return
	}
	ifd0Offset := int(order.Uint32(tiff[4:8]))
	var exifIFDOffset, gpsIFDOffset int
	var fallbackDate string

	readIFD(tiff, ifd0Offset, order, func(tag, typ uint16, count, valOrOff uint32, entryOff int) {
		switch tag {
		case 0x010F: // Make
			meta.Make = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
		case 0x0110: // Model
			meta.Model = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
		case 0x0131: // Software
			meta.Software = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
		case 0x0132: // DateTime
			fallbackDate = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
		case 0x8769: // ExifIFDPointer
			exifIFDOffset = int(valOrOff)
		case 0x8825: // GPSInfoIFDPointer
			gpsIFDOffset = int(valOrOff)
		}
	})

	if exifIFDOffset > 0 {
		var digitized string
		readIFD(tiff, exifIFDOffset, order, func(tag, typ uint16, count, valOrOff uint32, entryOff int) {
			switch tag {
			case 0x9003: // DateTimeOriginal
				meta.DateTimeOriginal = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
			case 0x9004: // DateTimeDigitized
				digitized = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
			case 0x9011: // OffsetTimeOriginal
				meta.OffsetTimeOriginal = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
			}
		})
		if meta.DateTimeOriginal == "" {
			meta.DateTimeOriginal = digitized
		}
	}
	if meta.DateTimeOriginal == "" {
		meta.DateTimeOriginal = fallbackDate
	}

	if gpsIFDOffset > 0 {
		var latRef, lonRef string
		var latVals, lonVals []float64
		readIFD(tiff, gpsIFDOffset, order, func(tag, typ uint16, count, valOrOff uint32, entryOff int) {
			switch tag {
			case 0x0001:
				latRef = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
			case 0x0002:
				latVals = readEXIFRationals(tiff, typ, count, valOrOff, order)
			case 0x0003:
				lonRef = cleanMetadataString(readEXIFASCII(tiff, typ, count, valOrOff, entryOff))
			case 0x0004:
				lonVals = readEXIFRationals(tiff, typ, count, valOrOff, order)
			}
		})
		if lat, ok := dmsToDecimal(latVals, latRef); ok {
			meta.Latitude = &lat
		}
		if lon, ok := dmsToDecimal(lonVals, lonRef); ok {
			meta.Longitude = &lon
		}
	}
}

func readIFD(tiff []byte, offset int, order binary.ByteOrder, cb func(tag, typ uint16, count, valOrOff uint32, entryOff int)) {
	if offset <= 0 || offset+2 > len(tiff) {
		return
	}
	numEntries := int(order.Uint16(tiff[offset : offset+2]))
	for i := 0; i < numEntries; i++ {
		entryOff := offset + 2 + i*12
		if entryOff+12 > len(tiff) {
			break
		}
		tag := order.Uint16(tiff[entryOff : entryOff+2])
		typ := order.Uint16(tiff[entryOff+2 : entryOff+4])
		count := order.Uint32(tiff[entryOff+4 : entryOff+8])
		valOrOff := order.Uint32(tiff[entryOff+8 : entryOff+12])
		cb(tag, typ, count, valOrOff, entryOff)
	}
}

func readEXIFASCII(tiff []byte, typ uint16, count, valOrOff uint32, entryOff int) string {
	if typ != 2 || count == 0 || count > 512 {
		return ""
	}
	if count <= 4 {
		return string(bytes.TrimRight(tiff[entryOff+8:entryOff+8+int(count)], "\x00"))
	}
	off := int(valOrOff)
	if off < 0 || off+int(count) > len(tiff) {
		return ""
	}
	return string(bytes.TrimRight(tiff[off:off+int(count)], "\x00"))
}

func readEXIFRationals(tiff []byte, typ uint16, count, valOrOff uint32, order binary.ByteOrder) []float64 {
	if (typ != 5 && typ != 10) || count != 3 {
		return nil
	}
	off := int(valOrOff)
	if off < 0 || off+24 > len(tiff) {
		return nil
	}
	vals := make([]float64, 3)
	for i := 0; i < 3; i++ {
		num := order.Uint32(tiff[off+i*8 : off+i*8+4])
		den := order.Uint32(tiff[off+i*8+4 : off+i*8+8])
		if den == 0 {
			return nil
		}
		vals[i] = float64(num) / float64(den)
	}
	return vals
}

func dmsToDecimal(dms []float64, ref string) (float64, bool) {
	if len(dms) != 3 {
		return 0, false
	}
	dec := dms[0] + dms[1]/60.0 + dms[2]/3600.0
	if math.IsNaN(dec) || math.IsInf(dec, 0) {
		return 0, false
	}
	ref = strings.ToUpper(strings.TrimSpace(ref))
	if ref == "S" || ref == "W" {
		dec = -dec
	}
	return math.Round(dec*1e6) / 1e6, true
}

func cleanMetadataString(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if !utf8.ValidString(s) {
		return ""
	}
	return s
}
