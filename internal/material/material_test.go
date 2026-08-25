package material

import "testing"

func TestCatalogValidation(t *testing.T) {
	if err := ValidateCatalog(); err != nil {
		t.Fatal(err)
	}
}

func TestLookup(t *testing.T) {
	ice, ok := Lookup("ice")
	if !ok || ice.Name != "ice" {
		t.Fatalf("ice=%+v", ice)
	}
	if _, ok := Lookup("missing"); ok {
		t.Fatal("lookup found missing")
	}
}

func TestSortByDiffusivity(t *testing.T) {
	sorted := SortByDiffusivity(Catalog())
	if sorted[0].Params.Alpha < sorted[len(sorted)-1].Params.Alpha {
		t.Fatal("not sorted descending")
	}
}

func TestStefanFor(t *testing.T) {
	ste, err := StefanFor(Ice(), -10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ste <= 0 {
		t.Fatalf("Ste=%g", ste)
	}
}

func TestIsCatalogComplete(t *testing.T) {
	if !IsCatalogComplete() {
		t.Fatal("catalog incomplete")
	}
}

func TestDescribeAll(t *testing.T) {
	if DescribeAll() == "" {
		t.Fatal("empty catalog text")
	}
}

func TestFrontFor(t *testing.T) {
	result, err := FrontFor(Ice(), -10, 0, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if result.Position <= 0 {
		t.Fatalf("s=%g", result.Position)
	}
}
