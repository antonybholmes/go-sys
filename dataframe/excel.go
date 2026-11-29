package dataframe

import (
	"io"
	"strings"

	"github.com/antonybholmes/go-sys/log"
	"github.com/xuri/excelize/v2"
)

type (
	DataFrame struct {
		IndexNames []string   `json:"indexNames"`
		Index      [][]string `json:"index"`
		Columns    [][]string `json:"columns"`
		Data       [][]string `json:"data"`
	}

	XlsxReq struct {
		Sheet          int  `json:"sheet" form:"sheet,default=0" binding:"min=0"`
		Headers        int  `json:"headers" form:"headers,default=0" binding:"min=0"`
		Indexes        int  `json:"indexes" form:"indexes,default=0" binding:"min=0"`
		SkipRows       int  `json:"skipRows" form:"skipRows,default=0" binding:"min=0"`
		TrimWhitespace bool `json:"trimWhitespace" form:"trimWhitespace,default=true"`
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
	rows, err := f.GetRows(sheetName)

	if err != nil {
		return nil, err
	}

	//params.Headers = max(0, params.Headers)
	//params.Indexes = max(0, params.Indexes)
	//params.SkipRows = max(0, params.SkipRows)

	// rows we don't care about
	rows = rows[params.SkipRows:]

	colStart := params.Indexes
	colCount := len(rows[0]) - colStart

	//dataStart := max(header+1, 0)

	columns := make([][]string, 0, colCount)

	if params.Headers > 0 {
		for c := range colCount {
			columns = append(columns, make([]string, params.Headers))

			for r := range params.Headers {
				columns[c][r] = rows[r][colStart+c]

				if params.TrimWhitespace {
					columns[c][r] = strings.TrimSpace(columns[c][r])
				}
			}
		}
	}

	indexNames := make([]string, 0, params.Indexes)

	if params.Headers > 0 && params.Indexes > 0 {
		indexNames = rows[params.Headers-1][0:params.Indexes]
	}

	// remove headers
	rows = rows[params.Headers:]
	rowCount := len(rows)

	//log.Debug().Msgf("xlsx: %d %d %d", len(rows), params.Headers, params.Indexes)

	indexData := make([][]string, 0, rowCount)

	// for i := range rowCount {
	// 	indexData[i] = make([]string, indexes)
	// }

	data := make([][]string, rowCount)

	for ri, row := range rows {
		if params.Indexes > 0 {
			indexData = append(indexData, row[0:params.Indexes])
		}

		data[ri] = row[params.Indexes:]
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
