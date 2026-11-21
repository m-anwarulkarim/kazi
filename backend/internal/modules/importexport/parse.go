package importexport

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Import limits.
const (
	MaxFileBytes  = 5 << 20
	MaxImportRows = 10_000
)

// importError is a user-facing problem with the whole file (not one row).
type importError struct {
	Code   string
	En, Bn string
}

func (e *importError) Error() string { return e.Code + ": " + e.En }

func fileErr(code, en, bn string) *importError { return &importError{Code: code, En: en, Bn: bn} }

// parsedFile is a header row plus data rows. Rows[i] is padded to len(Headers); RowNums[i] is
// the 1-based line/row number in the original file, used in error messages.
type parsedFile struct {
	Headers []string
	Rows    [][]string
	RowNums []int
}

var zipMagic = []byte("PK\x03\x04")

// parseUpload validates the bytes (type by content, not just extension) and returns the rows.
func parseUpload(fileName string, data []byte) (*parsedFile, *importError) {
	if len(data) == 0 {
		return nil, fileErr("empty_file", "The file is empty", "ফাইলটি খালি")
	}
	if len(data) > MaxFileBytes {
		return nil, fileErr("file_too_large", "The file is larger than 5 MB", "ফাইলটি ৫ MB এর বেশি বড়")
	}
	ext := strings.ToLower(filepath.Ext(fileName))
	isZip := bytes.HasPrefix(data, zipMagic)
	var grid [][]string
	var rowNums []int
	var perr *importError
	switch {
	case ext == ".xlsx" && isZip:
		grid, perr = readXLSX(data)
	case ext == ".csv" && !isZip:
		grid, rowNums, perr = readCSV(data)
	default:
		return nil, fileErr("bad_file_type", "Only .csv or .xlsx files are accepted",
			"শুধু .csv বা .xlsx ফাইল দেওয়া যাবে (নাম ও ভেতরের ধরন মিলতে হবে)")
	}
	if perr != nil {
		return nil, perr
	}
	return buildParsed(grid, rowNums)
}

// buildParsed turns a raw grid into a parsedFile. nums[i] is the original line number of grid[i];
// when nil (spreadsheets keep blank rows) the grid index is the row number.
func buildParsed(grid [][]string, nums []int) (*parsedFile, *importError) {
	lineOf := func(i int) int {
		if i < len(nums) {
			return nums[i]
		}
		return i + 1
	}
	headerIdx := -1
	for i, r := range grid {
		if !blankRow(r) {
			headerIdx = i
			break
		}
	}
	if headerIdx < 0 {
		return nil, fileErr("empty_file", "The file has no data", "ফাইলে কোনো তথ্য নেই")
	}
	headers := make([]string, len(grid[headerIdx]))
	seen := map[string]bool{}
	for i, h := range grid[headerIdx] {
		headers[i] = normalizeHeader(h)
		if headers[i] != "" && seen[headers[i]] {
			return nil, fileErr("duplicate_column", "Column \""+headers[i]+"\" appears twice",
				"\""+headers[i]+"\" কলামটি দুইবার আছে")
		}
		seen[headers[i]] = true
	}
	pf := &parsedFile{Headers: headers}
	for i := headerIdx + 1; i < len(grid); i++ {
		if blankRow(grid[i]) {
			continue
		}
		if len(pf.Rows) >= MaxImportRows {
			return nil, fileErr("too_many_rows", "More than 10,000 rows. Split the file and import in parts",
				"১০,০০০ সারির বেশি। ফাইলটি ভাগ করে আলাদাভাবে ইমপোর্ট করুন")
		}
		row := make([]string, len(headers))
		for c := range headers {
			if c < len(grid[i]) {
				row[c] = strings.TrimSpace(grid[i][c])
			}
		}
		pf.Rows = append(pf.Rows, row)
		pf.RowNums = append(pf.RowNums, lineOf(i))
	}
	if len(pf.Rows) == 0 {
		return nil, fileErr("empty_file", "The file has a header but no data rows", "ফাইলে শুধু হেডার আছে, কোনো সারি নেই")
	}
	return pf, nil
}

func blankRow(r []string) bool {
	for _, c := range r {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func readCSV(data []byte) ([][]string, []int, *importError) {
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return nil, nil, fileErr("unreadable_file", "The file is not valid UTF-8 text. Save it as CSV UTF-8",
			"ফাইলটি UTF-8 টেক্সট নয়। \"CSV UTF-8\" হিসেবে সেভ করে আবার দিন")
	}
	data = bytes.TrimPrefix(data, []byte("ï»¿"))
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = detectDelimiter(data)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	var grid [][]string
	var nums []int
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fileErr("unreadable_file", "The CSV could not be read: "+err.Error(), "CSV ফাইলটি পড়া যায়নি")
		}
		line, _ := r.FieldPos(0) // encoding/csv skips blank lines, so keep the real line number
		grid = append(grid, rec)
		nums = append(nums, line)
	}
	return grid, nums, nil
}

func detectDelimiter(data []byte) rune {
	line := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		line = data[:i]
	}
	best, bestN := ',', bytes.Count(line, []byte(","))
	for _, d := range []rune{';', '\t'} {
		if n := bytes.Count(line, []byte(string(d))); n > bestN {
			best, bestN = d, n
		}
	}
	return best
}

func readXLSX(data []byte) ([][]string, *importError) {
	if hasFormulas(data) {
		return nil, fileErr("formulas_not_allowed", "Formulas are not allowed. Paste values only and save again",
			"ফাইলে ফর্মুলা আছে, যা অনুমোদিত নয়। শুধু মান (values) রেখে আবার সেভ করুন")
	}
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{
		UnzipSizeLimit: 64 << 20, UnzipXMLSizeLimit: 32 << 20,
	})
	if err != nil {
		return nil, fileErr("unreadable_file", "The Excel file could not be read", "Excel ফাইলটি পড়া যায়নি")
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fileErr("empty_file", "The workbook has no sheet", "ওয়ার্কবুকে কোনো শিট নেই")
	}
	grid, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fileErr("unreadable_file", "The first sheet could not be read", "প্রথম শিটটি পড়া যায়নি")
	}
	return grid, nil
}

// hasFormulas scans worksheet XML for formula elements. Cached formula results look like plain
// values once parsed, so the raw XML is the only reliable place to detect them.
func hasFormulas(data []byte) bool {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, zf := range zr.File {
		if !strings.HasPrefix(zf.Name, "xl/worksheets/") || !strings.HasSuffix(zf.Name, ".xml") {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			continue
		}
		buf, _ := io.ReadAll(io.LimitReader(rc, 32<<20))
		rc.Close()
		if bytes.Contains(buf, []byte("<f>")) || bytes.Contains(buf, []byte("<f ")) {
			return true
		}
	}
	return false
}
