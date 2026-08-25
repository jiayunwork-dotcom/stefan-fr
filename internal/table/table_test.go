package table

import (
	"testing"

	"stefan-fr/internal/stefan"
)

func TestFromFronts(t *testing.T) {
	result := stefan.FrontResult{T: 1, LambdaResult: stefan.LambdaResult{Ste: 1, Lambda: 1}, Position: 1, WallHeat: 1}
	table := FromFronts([]stefan.FrontResult{result})
	if Rows(table) != 1 || Columns(table) != 5 {
		t.Fatalf("table=%+v", table)
	}
}

func TestPositionColumn(t *testing.T) {
	result := stefan.FrontResult{T: 1, LambdaResult: stefan.LambdaResult{Ste: 1, Lambda: 1}, Position: 0.5, WallHeat: 1}
	table := FromFronts([]stefan.FrontResult{result})
	values, err := PositionColumn(table)
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 1 || values[0] != 0.5 {
		t.Fatalf("values=%v", values)
	}
}

func TestMaxPosition(t *testing.T) {
	table := Table{Header: []string{"t", "Ste", "lambda", "s", "q"},
		Rows: [][]string{{"1", "1", "1", "2", "1"}, {"2", "1", "1", "3", "1"}}}
	max, err := MaxPosition(table)
	if err != nil {
		t.Fatal(err)
	}
	if max != 3 {
		t.Fatalf("max=%g", max)
	}
}

func TestValidate(t *testing.T) {
	table := Table{Header: []string{"a"}, Rows: [][]string{{"1"}}}
	if err := Validate(table); err != nil {
		t.Fatal(err)
	}
}

func TestTextAndSummary(t *testing.T) {
	table := Table{Header: []string{"a"}, Rows: [][]string{{"1"}}}
	if Text(table) == "" || Summary(table) == "" {
		t.Fatal("empty output")
	}
}
