package grade_calculator

import "testing"

func TestGradeTypeString(t *testing.T) {
	if Assignment.String() != "assignment" {
		t.Fatalf("Assignment.String() = %q", Assignment.String())
	}
	if Exam.String() != "exam"		{
		t.Fatalf("Exam.String() = %q", Exam.String())
	}
	if Essay.String() != "essay"		{
		t.Fatalf("Essay.String() = %q", Essay.String())
	}
}
func TestEmptyCalculatorIsF(t *testing.T) {
	g := NewGradeCalculator()
	if got := g.GetFinalGrade(); got != "F" {
		t.Fatalf("expected F for empty calculator, got %s", got)
	}
}

func TestGetFinalGrade_CD(t *testing.T) {
	type tc struct{
		assign int
		exam int
		essay int
		want string
	}

	cases := []tc{
		{70,70,70,"C"},
		{60, 60, 60, "D"},
	}

	for _, c := range cases {
		g := NewGradeCalculator()
		g.AddGrade("a1", c.assign, Assignment)
		g.AddGrade("e1", c.exam, Exam)
		g.AddGrade("s1", c.essay, Essay)

		if got := g.GetFinalGrade(); got != c.want {
			t.Errorf("with %d/%d/%d expected %s, got %s",
				c.assign, c.exam, c.essay, c.want, got)
		}
	}
}
