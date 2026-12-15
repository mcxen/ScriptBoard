package bar

import (
	"fmt"
	"strconv"
)

type TableColumn struct {
	Key, Label, Align string
	Weight            float64
}

type TableRow struct {
	ID    string
	Cells []string
}

type Table struct {
	Columns []TableColumn
	Rows    []TableRow
	Empty   string
}

func ParseTable(props map[string]any) Table {
	table := Table{Empty: asString(props["emptyText"])}
	columns, _ := props["columns"].([]any)
	for _, raw := range columns[:min(12, len(columns))] {
		column := TableColumn{Key: asString(raw), Weight: 1}
		if spec, ok := raw.(map[string]any); ok {
			column.Key = asString(spec["key"])
			column.Label = asString(spec["label"])
			column.Align = asString(spec["align"])
			if weight, ok := toFloat64(spec["weight"]); ok && weight > 0 && weight <= 100 {
				column.Weight = weight
			}
		}
		if column.Label == "" {
			column.Label = column.Key
		}
		table.Columns = append(table.Columns, column)
	}
	if len(table.Columns) == 0 {
		return table
	}
	rows, _ := props["rows"].([]any)
	for index, raw := range rows[:min(200, len(rows))] {
		values, array := raw.([]any)
		fields, object := raw.(map[string]any)
		if !array && !object {
			continue
		}
		row := TableRow{ID: asString(fields["id"])}
		if row.ID == "" {
			row.ID = strconv.Itoa(index)
		}
		for pos, column := range table.Columns {
			cell := fields[column.Key]
			if pos < len(values) {
				cell = values[pos]
			}
			text := ""
			if cell != nil {
				text = fmt.Sprint(cell)
			}
			row.Cells = append(row.Cells, text)
		}
		table.Rows = append(table.Rows, row)
	}
	return table
}
