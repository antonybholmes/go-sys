package dataframe

import (
	"io"
	"strconv"
	"strings"

	"github.com/antonybholmes/go-sys/log"
	basemath "github.com/antonybholmes/go-sys/math"
	"github.com/xuri/excelize/v2"
)

type (
	DataFrame struct {
		IndexNames []string   `json:"indexNames"`
		Index      [][]string `json:"index"`
		Columns    [][]string `json:"columns"`
		Data       [][]any    `json:"data"`
	}

	XlsxReq struct {
		Sheet   int `json:"sheet" form:"sheet,default=0" binding:"min=0"`
		Headers int `json:"headers" form:"headers,default=0" binding:"min=0"`
		Indexes int `json:"indexes" form:"indexes,default=0" binding:"min=0"`
		// Number of rows to skip at the beginning of the sheet
		Skip int  `json:"skip" form:"skip,default=0" binding:"min=0"`
		Trim bool `json:"trim" form:"trim,default=true"`
		//Xlsx           string `json:"b64xlsx"`
	}
)

func XlsxSheetNames(reader io.Reader) ([]string, error) {

	f, err := excelize.OpenReader(reader) // .OpenFile("Book1.xlsx")

	if err != nil {
		return nil, err
	}

	defer func() {
		// Close the spreadsheet.
		err := f.Close()

		if err != nil {
			log.Debug().Msgf("err closing xlsx: %s", err)
		}
	}()

	// Always pick the first sheet
	sheets := f.GetSheetList()

	return sheets, nil
}

// Convert the first sheet of an excel file into a json representation
func XlsxToDataFrame(reader io.Reader,
	params *XlsxReq) (*DataFrame, error) {

	f, err := excelize.OpenReader(reader) // .OpenFile("Book1.xlsx")

	if err != nil {
		return nil, err
	}

	defer func() {
		// Close the spreadsheet.
		err := f.Close()

		if err != nil {
			log.Debug().Msgf("err closing xlsx: %s", err)
		}
	}()

	// Always pick the first sheet

	sheetName := f.GetSheetName(params.Sheet)

	// To be safe, if the requested sheet index is invalid, default to the first sheet.
	if sheetName == "" {
		sheetName = f.GetSheetName(0)
	}

	// Get all the rows in the Sheet1.
	rows, err := f.Rows(sheetName)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	//params.Headers = max(0, params.Headers)
	//params.Indexes = max(0, params.Indexes)
	//params.SkipRows = max(0, params.SkipRows)

	// rows we don't care about but we stop
	// one before the header row
	for i := 0; i < params.Skip && rows.Next(); i++ {
		// Advance to the next row to skip it
	}

	//
	// deal with the header
	//

	row, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	colStart := params.Indexes
	colCount := len(row) - colStart

	//dataStart := max(header+1, 0)

	columns := make([][]string, 0, colCount)

	if params.Headers > 0 {
		for range colCount {
			columns = append(columns, make([]string, params.Headers))
		}

		for r := range params.Headers {
			if !rows.Next() {
				break
			}

			row, err := rows.Columns()
			if err != nil {
				return nil, err
			}

			for c := range colCount {
				idx := colStart + c

				// skip col if cols missing in this row
				if idx >= len(row) {
					continue
				}

				v := row[idx]

				if params.Trim {
					v = strings.TrimSpace(v)
				}

				columns[c][r] = v
			}

		}
	}

	indexNames := make([]string, 0, params.Indexes)

	if params.Headers > 0 && params.Indexes > 0 {
		indexNames = row[0:params.Indexes]
	}

	indexData := make([][]string, 0, 1000)

	data := make([][]any, 0, 1000)

	for rows.Next() {
		row, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		if colStart > 0 {
			indexData = append(indexData, row[0:colStart])
		}

		rowData := make([]any, colCount)

		// if users stupidly miss values we can still process
		// row by row, we only process up to the available columns
		rowColCount := basemath.Min(len(row)-colStart, colCount)

		for ci := range rowColCount {
			v := row[colStart+ci]
			if params.Trim {
				v = strings.TrimSpace(v)
			}

			// Try to use correct numeric type if possible
			if num, err := strconv.ParseInt(v, 10, 64); err == nil {
				rowData[ci] = num
			} else if num, err := strconv.ParseFloat(v, 64); err == nil {
				rowData[ci] = num
			} else {
				rowData[ci] = v
			}
		}

		// append rowData to data
		data = append(data, rowData)
	}

	if err := rows.Error(); err != nil {
		return nil, err
	}

	ret := DataFrame{
		IndexNames: indexNames,
		Index:      indexData,
		Columns:    columns,
		Data:       data}

	return &ret, nil
}

// func MakeXlsxReader(b64data string) (*bytes.Reader, error) {
// 	return files.Base64UrlReader(b64data)
// }
