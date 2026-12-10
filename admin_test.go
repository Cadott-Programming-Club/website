package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"website/store"
)

func TestBuildEmail(t *testing.T) {
	m := store.Meeting{Date: "2026-11-10", StartTime: "15:00", EndTime: "15:30"}
	e := buildEmail(m, []store.Student{{FirstName: "Ada", LastName: "Lovelace", Grade: 7}, {FirstName: "Alan", LastName: "Turing"}}, "Grace Hopper")
	if e.To != "boonea@cadott.k12.wi.us" {
		t.Errorf("to = %q", e.To)
	}
	if e.Subject != "Programming Club resource attendance - Tuesday, November 10, 2026" {
		t.Errorf("subject = %q", e.Subject)
	}
	want := "Programming Club resource attendance for Tuesday, November 10, 2026, 3:00 to 3:30 PM.\n\nPresent (2):\nAda Lovelace, grade 7\nAlan Turing\n\nGrace Hopper\n"
	if e.Body != want {
		t.Errorf("body =\n%s\nwant\n%s", e.Body, want)
	}
}

func TestParseStudentLine(t *testing.T) {
	tests := []struct {
		in          string
		first, last string
		grade       int
		err         bool
	}{
		{"Jordan Smith, 7", "Jordan", "Smith", 7, false},
		{"Calvin Arneson-Bazal", "Calvin", "Arneson-Bazal", 0, false},
		{"Mary Jo Van Dyke, grade 9", "Mary", "Jo Van Dyke", 9, false},
		{"Cher", "", "", 0, true},
	}
	for _, tt := range tests {
		first, last, grade, err := parseStudentLine(tt.in)
		if (err != nil) != tt.err || first != tt.first || last != tt.last || grade != tt.grade {
			t.Errorf("parseStudentLine(%q) = %q %q %d %v", tt.in, first, last, grade, err)
		}
	}
}

func TestImportData(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	in := "student,Ada,Lovelace,7\nstudent,Alan,Turing,\nmeeting,2026-11-03,15:00,17:30,Linus Torvalds\npresent,2026-11-03,Ada,Lovelace\n"
	for range 2 {
		if err := importData(ctx, st, strings.NewReader(in)); err != nil {
			t.Fatal(err)
		}
	}
	ms, _ := st.Meetings(ctx, 0)
	if len(ms) != 1 || ms[0].Present != 1 || ms[0].TakenBy != "Linus Torvalds" {
		t.Fatalf("meetings = %+v", ms)
	}
	rows, total, _ := st.Report(ctx)
	if total != 1 || len(rows) != 2 || rows[0].Attended != 1 {
		t.Fatalf("report = %+v total %d", rows, total)
	}
}

func TestNewStudents(t *testing.T) {
	got := newStudents(map[string][]string{
		"new_first": {"Jordan", "", "Sam"},
		"new_last":  {"Smith", "", ""},
		"new_grade": {"7", "", "8"},
	})
	if len(got) != 2 || got[0] != (newStudent{"Jordan", "Smith", 7}) || got[1] != (newStudent{"Sam", "", 8}) {
		t.Fatalf("newStudents = %+v", got)
	}
}

func TestMeetingsListPage(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	sid, err := st.UpsertStudent(ctx, "Ada", "Lovelace", 7, 2026)
	if err != nil {
		t.Fatal(err)
	}
	resID, err := st.SaveMeeting(ctx, store.Meeting{
		Date:      "2026-11-10", // Tuesday
		StartTime: "15:00",
		EndTime:   "15:30",
		TakenBy:   "Grace Hopper",
	}, []int64{sid})
	if err != nil {
		t.Fatal(err)
	}
	afterID, err := st.SaveMeeting(ctx, store.Meeting{
		Date:      "2026-11-12", // Thursday
		StartTime: "15:30",
		EndTime:   "17:30",
		TakenBy:   "Grace Hopper",
	}, []int64{sid})
	if err != nil {
		t.Fatal(err)
	}

	ad := &admin{store: st, loc: time.UTC}
	a := &auth{devUser: "advisor@example.test", allowed: []string{"advisor@example.test"}}
	mux := http.NewServeMux()
	ad.routes(mux, a)

	w := httptest.NewRecorder()
	a.withAccount(mux).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/meetings?year=2026", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{
		"Past attendance",
		"/admin/meetings/1",
		"/admin/meetings/2",
		"/admin/meetings/1/email",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("meetings page missing %q (resID=%d afterID=%d)", want, resID, afterID)
		}
	}
	if strings.Contains(body, "/admin/meetings/2/email") {
		t.Errorf("non-resource meeting should not have an Email Amber link")
	}
}

func TestMeetingFormLastFirstSortedAndFilter(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	for _, s := range []struct {
		first, last string
		grade       int
	}{
		{"Alan", "Turing", 8},
		{"Zoe", "Adams", 7},
		{"Ada", "Lovelace", 7},
		{"Ben", "Adams", 6},
	} {
		if _, err := st.UpsertStudent(ctx, s.first, s.last, s.grade, 2026); err != nil {
			t.Fatal(err)
		}
	}

	ad := &admin{store: st, loc: time.UTC}
	a := &auth{devUser: "advisor@example.test", allowed: []string{"advisor@example.test"}}
	mux := http.NewServeMux()
	ad.routes(mux, a)

	w := httptest.NewRecorder()
	a.withAccount(mux).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/meetings/new?date=2026-11-10&session=resource", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, "data-student-filter") {
		t.Errorf("meeting form missing student filter input")
	}
	wantOrder := []string{"Adams, Ben", "Adams, Zoe", "Lovelace, Ada", "Turing, Alan"}
	prev := -1
	for _, name := range wantOrder {
		idx := strings.Index(body, name)
		if idx == -1 {
			t.Fatalf("meeting form missing %q", name)
		}
		if idx <= prev {
			t.Errorf("%q appeared out of last-name order (idx=%d <= prev=%d)", name, idx, prev)
		}
		prev = idx
	}
}
