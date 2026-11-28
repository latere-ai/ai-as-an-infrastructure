// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v5"

	"github.com/latere-ai/ai-as-an-infrastructure/internal/store"
)

var errDB = errors.New("connection reset")

// ptrTo matches a *string argument by its pointed-to text, and nil when want is
// nil: the store passes optional columns as *string, and a bare string would
// not match the pointer by identity.
type ptrTo struct{ want *string }

func (m ptrTo) Match(v any) bool {
	got, ok := v.(*string)
	if !ok {
		return false
	}
	if m.want == nil || got == nil {
		return m.want == got
	}
	return *m.want == *got
}

func ptr(s string) ptrTo { return ptrTo{want: &s} }

var nilPtr = ptrTo{}

func noteCols() []string {
	return []string{"id", "lang", "path", "body_md", "anchor_exact", "anchor_prefix",
		"anchor_suffix", "anchor_section", "created_at", "updated_at"}
}

func metExpectations(t *testing.T, mock pgxmock.PgxPoolIface) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

func TestToggleBookmark(t *testing.T) {
	ctx := context.Background()

	t.Run("adds when absent", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into bookmarks").WithArgs("u1", "en", "p").
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		on, err := store.New(mock).ToggleBookmark(ctx, "u1", "en", "p")
		if err != nil || !on {
			t.Fatalf("on=%v err=%v, want the bookmark set", on, err)
		}
		metExpectations(t, mock)
	})

	t.Run("removes when present", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into bookmarks").WithArgs("u1", "en", "p").
			WillReturnResult(pgxmock.NewResult("INSERT", 0))
		mock.ExpectExec("delete from bookmarks").WithArgs("u1", "en", "p").
			WillReturnResult(pgxmock.NewResult("DELETE", 1))
		on, err := store.New(mock).ToggleBookmark(ctx, "u1", "en", "p")
		if err != nil || on {
			t.Fatalf("on=%v err=%v, want the bookmark cleared", on, err)
		}
		metExpectations(t, mock)
	})

	t.Run("insert error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into bookmarks").WithArgs("u1", "en", "p").WillReturnError(errDB)
		if _, err := store.New(mock).ToggleBookmark(ctx, "u1", "en", "p"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
		metExpectations(t, mock)
	})

	t.Run("delete error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into bookmarks").WithArgs("u1", "en", "p").
			WillReturnResult(pgxmock.NewResult("INSERT", 0))
		mock.ExpectExec("delete from bookmarks").WithArgs("u1", "en", "p").WillReturnError(errDB)
		on, err := store.New(mock).ToggleBookmark(ctx, "u1", "en", "p")
		if !errors.Is(err, errDB) || on {
			t.Fatalf("on=%v err=%v, want %v and not set", on, err, errDB)
		}
		metExpectations(t, mock)
	})
}

func TestIsBookmarked(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		arrange func(m pgxmock.PgxPoolIface)
		want    bool
		wantErr error
	}{
		{"present", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("select 1 from bookmarks").WithArgs("u1", "en", "p").
				WillReturnRows(pgxmock.NewRows([]string{"one"}).AddRow(1))
		}, true, nil},
		{"absent", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("select 1 from bookmarks").WithArgs("u1", "en", "p").
				WillReturnRows(pgxmock.NewRows([]string{"one"}))
		}, false, nil},
		{"database error", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("select 1 from bookmarks").WithArgs("u1", "en", "p").WillReturnError(errDB)
		}, false, errDB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock(t)
			tc.arrange(mock)
			got, err := store.New(mock).IsBookmarked(ctx, "u1", "en", "p")
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Fatalf("got=%v err=%v, want %v and %v", got, err, tc.want, tc.wantErr)
			}
			metExpectations(t, mock)
		})
	}
}

func TestListBookmarks(t *testing.T) {
	ctx := context.Background()
	cols := []string{"lang", "path", "created_at"}
	t0 := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

	t.Run("rows in order", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from bookmarks").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(cols).AddRow("en", "a", t0).AddRow("zh", "b", t0.Add(-time.Hour)))
		got, err := store.New(mock).ListBookmarks(ctx, "u1")
		if err != nil {
			t.Fatalf("ListBookmarks: %v", err)
		}
		want := []store.PageRef{{Lang: "en", Path: "a", CreatedAt: t0}, {Lang: "zh", Path: "b", CreatedAt: t0.Add(-time.Hour)}}
		if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		metExpectations(t, mock)
	})

	t.Run("none", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from bookmarks").WithArgs("u1").WillReturnRows(pgxmock.NewRows(cols))
		got, err := store.New(mock).ListBookmarks(ctx, "u1")
		if err != nil || len(got) != 0 {
			t.Fatalf("got %+v err=%v, want no bookmarks", got, err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from bookmarks").WithArgs("u1").WillReturnError(errDB)
		if _, err := store.New(mock).ListBookmarks(ctx, "u1"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := newMock(t)
		// A NULL path cannot scan into a string.
		mock.ExpectQuery("from bookmarks").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(cols).AddRow("en", nil, t0))
		if _, err := store.New(mock).ListBookmarks(ctx, "u1"); err == nil {
			t.Fatal("ListBookmarks() = nil error, want the scan failure")
		}
	})

	t.Run("row error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from bookmarks").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(cols).AddRow("en", "a", t0).RowError(0, errDB))
		if _, err := store.New(mock).ListBookmarks(ctx, "u1"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})
}

func TestCreateNote(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)

	t.Run("with an anchor", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into notes").
			WithArgs("u1", "en", "p", "mine", ptr("exact"), ptr("pre"), ptr("suf"), ptr("sec")).
			WillReturnRows(pgxmock.NewRows(noteCols()).AddRow(
				"n1", "en", "p", "mine", new("exact"), new("pre"), new("suf"), new("sec"), now, now))
		got, err := store.New(mock).CreateNote(ctx, &store.Note{
			Lang: "en", Path: "p", BodyMD: "mine",
			Anchor: &store.Anchor{Exact: "exact", Prefix: "pre", Suffix: "suf", Section: "sec"},
		}, "u1")
		if err != nil {
			t.Fatalf("CreateNote: %v", err)
		}
		want := store.Anchor{Exact: "exact", Prefix: "pre", Suffix: "suf", Section: "sec"}
		if got.ID != "n1" || got.Anchor == nil || *got.Anchor != want {
			t.Fatalf("got %+v anchor %+v, want n1 with anchor %+v", got, got.Anchor, want)
		}
		metExpectations(t, mock)
	})

	t.Run("without an anchor", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into notes").
			WithArgs("u1", "en", "p", "mine", nilPtr, nilPtr, nilPtr, nilPtr).
			WillReturnRows(pgxmock.NewRows(noteCols()).AddRow(
				"n2", "en", "p", "mine", nil, nil, nil, nil, now, now))
		got, err := store.New(mock).CreateNote(ctx, &store.Note{Lang: "en", Path: "p", BodyMD: "mine"}, "u1")
		if err != nil {
			t.Fatalf("CreateNote: %v", err)
		}
		if got.Anchor != nil {
			t.Fatalf("anchor = %+v, want none", got.Anchor)
		}
		metExpectations(t, mock)
	})

	t.Run("anchor with only a quote", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into notes").
			WithArgs("u1", "en", "p", "mine", ptr("q"), ptr(""), ptr(""), ptr("")).
			WillReturnRows(pgxmock.NewRows(noteCols()).AddRow(
				"n3", "en", "p", "mine", new("q"), nil, nil, nil, now, now))
		got, err := store.New(mock).CreateNote(ctx, &store.Note{
			Lang: "en", Path: "p", BodyMD: "mine", Anchor: &store.Anchor{Exact: "q"},
		}, "u1")
		if err != nil {
			t.Fatalf("CreateNote: %v", err)
		}
		if got.Anchor == nil || *got.Anchor != (store.Anchor{Exact: "q"}) {
			t.Fatalf("anchor = %+v, want only the quote", got.Anchor)
		}
	})

	t.Run("database error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into notes").WithArgs("u1", "en", "p", "mine", nilPtr, nilPtr, nilPtr, nilPtr).
			WillReturnError(errDB)
		got, err := store.New(mock).CreateNote(ctx, &store.Note{Lang: "en", Path: "p", BodyMD: "mine"}, "u1")
		if !errors.Is(err, errDB) || got != nil {
			t.Fatalf("got %+v err=%v, want nil and %v", got, err, errDB)
		}
	})
}

func TestListNotes(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)

	t.Run("one page", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes where user_sub = .* and lang").WithArgs("u1", "en", "p").
			WillReturnRows(pgxmock.NewRows(noteCols()).
				AddRow("n1", "en", "p", "first", new("x"), new("a"), new("b"), new("s"), now, now).
				AddRow("n2", "en", "p", "second", nil, nil, nil, nil, now, now))
		got, err := store.New(mock).ListNotes(ctx, "u1", "en", "p")
		if err != nil {
			t.Fatalf("ListNotes: %v", err)
		}
		if len(got) != 2 || got[0].ID != "n1" || got[0].Anchor == nil || got[1].Anchor != nil {
			t.Fatalf("got %+v, want n1 anchored then n2 unanchored", got)
		}
		metExpectations(t, mock)
	})

	t.Run("query error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes").WithArgs("u1", "en", "p").WillReturnError(errDB)
		if _, err := store.New(mock).ListNotes(ctx, "u1", "en", "p"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes").WithArgs("u1", "en", "p").WillReturnRows(
			pgxmock.NewRows(noteCols()).AddRow("n1", "en", "p", nil, nil, nil, nil, nil, now, now))
		if _, err := store.New(mock).ListNotes(ctx, "u1", "en", "p"); err == nil {
			t.Fatal("ListNotes() = nil error, want the scan failure")
		}
	})
}

func TestListAllNotes(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)

	t.Run("across pages", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes where user_sub = .* order by created_at desc").WithArgs("u1").
			WillReturnRows(pgxmock.NewRows(noteCols()).
				AddRow("n9", "zh", "q", "later", nil, nil, nil, nil, now, now).
				AddRow("n1", "en", "p", "earlier", nil, nil, nil, nil, now, now))
		got, err := store.New(mock).ListAllNotes(ctx, "u1")
		if err != nil {
			t.Fatalf("ListAllNotes: %v", err)
		}
		if len(got) != 2 || got[0].ID != "n9" || got[1].ID != "n1" {
			t.Fatalf("got %+v, want n9 then n1", got)
		}
		metExpectations(t, mock)
	})

	t.Run("query error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes").WithArgs("u1").WillReturnError(errDB)
		if _, err := store.New(mock).ListAllNotes(ctx, "u1"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from notes").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(noteCols()).AddRow("n1", "en", "p", nil, nil, nil, nil, nil, now, now))
		if _, err := store.New(mock).ListAllNotes(ctx, "u1"); err == nil {
			t.Fatal("ListAllNotes() = nil error, want the scan failure")
		}
	})
}

func TestDeleteNote(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		arrange func(m pgxmock.PgxPoolIface)
		wantErr error
	}{
		{"deleted", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("delete from notes").WithArgs("n1", "u1").WillReturnResult(pgxmock.NewResult("DELETE", 1))
		}, nil},
		{"someone else's note is not found", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("delete from notes").WithArgs("n1", "u1").WillReturnResult(pgxmock.NewResult("DELETE", 0))
		}, store.ErrNotFound},
		{"database error", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("delete from notes").WithArgs("n1", "u1").WillReturnError(errDB)
		}, errDB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock(t)
			tc.arrange(mock)
			if err := store.New(mock).DeleteNote(ctx, "n1", "u1"); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			metExpectations(t, mock)
		})
	}
}

func TestListByAuthor(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 11, 3, 8, 0, 0, 0, time.UTC)

	t.Run("marks every comment as mine", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments\\s+where author_sub").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(commentCols()).
				AddRow("c1", "en", "p", nil, "u1", "Ann", "", "one", nil, nil, nil, nil, now, now, nil).
				AddRow("c2", "zh", "q", new("c1"), "u1", "Ann", "", "two", new("x"), nil, nil, nil, now, now, nil))
		got, err := store.New(mock).ListByAuthor(ctx, "u1")
		if err != nil {
			t.Fatalf("ListByAuthor: %v", err)
		}
		if len(got) != 2 || !got[0].Mine || !got[1].Mine {
			t.Fatalf("got %+v, want two comments marked mine", got)
		}
		if got[1].ParentID == nil || *got[1].ParentID != "c1" || got[1].Anchor == nil || got[1].Anchor.Exact != "x" {
			t.Fatalf("second comment = %+v, want parent c1 and anchor x", got[1])
		}
		metExpectations(t, mock)
	})

	t.Run("query error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments").WithArgs("u1").WillReturnError(errDB)
		if _, err := store.New(mock).ListByAuthor(ctx, "u1"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments").WithArgs("u1").WillReturnRows(
			pgxmock.NewRows(commentCols()).AddRow("c1", "en", "p", nil, "u1", nil, "", "one", nil, nil, nil, nil, now, now, nil))
		if _, err := store.New(mock).ListByAuthor(ctx, "u1"); err == nil {
			t.Fatal("ListByAuthor() = nil error, want the scan failure")
		}
	})
}

func TestRecordView(t *testing.T) {
	ctx := context.Background()

	t.Run("counts the view then the visitor", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into page_stats").WithArgs("en", "p").
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectExec("insert into page_visitors").WithArgs("en", "p", "v:abc").
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		if err := store.New(mock).RecordView(ctx, "en", "p", "v:abc"); err != nil {
			t.Fatalf("RecordView: %v", err)
		}
		metExpectations(t, mock)
	})

	t.Run("stats error stops before the visitor", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into page_stats").WithArgs("en", "p").WillReturnError(errDB)
		if err := store.New(mock).RecordView(ctx, "en", "p", "v:abc"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
		metExpectations(t, mock)
	})

	t.Run("visitor error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into page_stats").WithArgs("en", "p").
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectExec("insert into page_visitors").WithArgs("en", "p", "v:abc").WillReturnError(errDB)
		if err := store.New(mock).RecordView(ctx, "en", "p", "v:abc"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})
}

func TestPageStats(t *testing.T) {
	ctx := context.Background()

	t.Run("counts", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("select coalesce").WithArgs("en", "p").
			WillReturnRows(pgxmock.NewRows([]string{"views", "visitors"}).AddRow(int64(12), int64(5)))
		got, err := store.New(mock).PageStats(ctx, "en", "p")
		if err != nil {
			t.Fatalf("PageStats: %v", err)
		}
		if got != (store.Stats{Views: 12, Visitors: 5}) {
			t.Fatalf("got %+v, want 12 views and 5 visitors", got)
		}
		metExpectations(t, mock)
	})

	t.Run("database error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("select coalesce").WithArgs("en", "p").WillReturnError(errDB)
		if _, err := store.New(mock).PageStats(ctx, "en", "p"); !errors.Is(err, errDB) {
			t.Fatalf("err = %v, want %v", err, errDB)
		}
	})
}
