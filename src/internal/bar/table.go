package bar

import "scriptboard/src/internal/controlmodel"

type TableColumn = controlmodel.TableColumn

type TableRow = controlmodel.TableRow

type Table = controlmodel.Table

func ParseTable(props map[string]any) Table {
	return controlmodel.ParseTable(props)
}
