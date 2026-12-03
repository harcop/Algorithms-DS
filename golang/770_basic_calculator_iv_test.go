package leetcode

import "testing"

func TestBasicCalculatorIVExamples(t *testing.T) {
	got := basicCalculatorIV("e + 8 - a + 5", []string{"e"}, []int{1})
	want := []string{"-1*a", "14"}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("basicCalculatorIV() = %v, want %v", got, want)
	}
	got = basicCalculatorIV("e - 8 + temperature - pressure", []string{"e", "temperature"}, []int{1, 12})
	want = []string{"-1*pressure", "5"}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("basicCalculatorIV() = %v, want %v", got, want)
	}
	got = basicCalculatorIV("(e + 8) * (e - 8)", nil, nil)
	want = []string{"1*e*e", "-64"}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("basicCalculatorIV() = %v, want %v", got, want)
	}
	got = basicCalculatorIV("a * b * c + b * a * c * 4", nil, nil)
	want = []string{"5*a*b*c"}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("basicCalculatorIV() = %v, want %v", got, want)
	}
	if got := basicCalculatorIV("7 - 7", nil, nil); len(got) != 0 {
		t.Fatalf("basicCalculatorIV() = %v, want none", got)
	}
}

func sameOrderedStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
