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

var reactionCols = []string{"comment_id", "emoji", "count", "mine"}

// TestListByPageBuildsTheTree checks the whole shape a reader gets: ownership
// marks for the viewer, one level of replies in time order, a deleted reply
// dropped, a deleted top-level comment with a surviving reply blanked into a
// tombstone, an anchor with every field, and reactions attached with the
// viewer's own marked.
func TestListByPageBuildsTheTree(t *testing.T) {
	mock := newMock(t)
	now := time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
	del := now
	rows := pgxmock.NewRows(commentCols()).
		AddRow("a", "en", "p", nil, "viewer", "Ann", "av", "top", new("quote"), new("pre"), new("suf"), new("sec"), now, now, nil).
		AddRow("r1", "en", "p", new("a"), "other", "Bob", "", "reply", nil, nil, nil, nil, now, now, nil).
		AddRow("r2", "en", "p", new("a"), "other", "Bob", "", "gone", nil, nil, nil, nil, now, now, &del).
		AddRow("orphan", "en", "p", new("missing"), "other", "Eve", "", "stray", nil, nil, nil, nil, now, now, nil)
	mock.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(rows)
	mock.ExpectQuery("from reactions").WithArgs("viewer", pgxmock.AnyArg()).WillReturnRows(
		pgxmock.NewRows(reactionCols).
			AddRow("a", "🎉", 2, true).
			AddRow("a", "👍", 1, false).
			AddRow("unknown-comment", "👍", 9, true))

	got, err := store.New(mock).ListByPage(context.Background(), "en", "p", "viewer")
	if err != nil {
		t.Fatalf("ListByPage: %v", err)
	}
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("top-level = %+v, want only comment a (the orphan has a parent that is not on the page)", got)
	}
	a := got[0]
	if !a.Mine {
		t.Error("comment a is the viewer's own and should be marked mine")
	}
	if a.Anchor == nil || *a.Anchor != (store.Anchor{Exact: "quote", Prefix: "pre", Suffix: "suf", Section: "sec"}) {
		t.Errorf("anchor = %+v, want all four fields", a.Anchor)
	}
	if len(a.Replies) != 1 || a.Replies[0].ID != "r1" || a.Replies[0].Mine {
		t.Errorf("replies = %+v, want only r1, not the viewer's", a.Replies)
	}
	wantReactions := []store.Reaction{{Emoji: "🎉", Count: 2, Mine: true}, {Emoji: "👍", Count: 1}}
	if len(a.Reactions) != 2 || a.Reactions[0] != wantReactions[0] || a.Reactions[1] != wantReactions[1] {
		t.Errorf("reactions = %+v, want %+v", a.Reactions, wantReactions)
	}
	metExpectations(t, mock)
}

// TestListByPageAnonymousViewerOwnsNothing: with no viewer, no comment and no
// reaction is marked as theirs, even though the empty subject would equal an
// author whose sub is empty.
func TestListByPageAnonymousViewerOwnsNothing(t *testing.T) {
	mock := newMock(t)
	now := time.Now()
	mock.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(
		pgxmock.NewRows(commentCols()).
			AddRow("a", "en", "p", nil, "", "Ann", "", "top", nil, nil, nil, nil, now, now, nil))
	mock.ExpectQuery("from reactions").WithArgs("", pgxmock.AnyArg()).WillReturnRows(
		pgxmock.NewRows(reactionCols).AddRow("a", "👍", 1, true))

	got, err := store.New(mock).ListByPage(context.Background(), "en", "p", "")
	if err != nil {
		t.Fatalf("ListByPage: %v", err)
	}
	if len(got) != 1 || got[0].Mine || len(got[0].Reactions) != 1 || got[0].Reactions[0].Mine {
		t.Fatalf("got %+v, want one comment with nothing marked mine", got)
	}
}

// TestListByPageEmptyPageSkipsReactions: a page with no comments costs one
// query, not two.
func TestListByPageEmptyPageSkipsReactions(t *testing.T) {
	mock := newMock(t)
	mock.ExpectQuery("from comments where lang").WithArgs("en", "p").
		WillReturnRows(pgxmock.NewRows(commentCols()))
	got, err := store.New(mock).ListByPage(context.Background(), "en", "p", "v")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %+v err=%v, want an empty page", got, err)
	}
	metExpectations(t, mock)
}

func TestListByPageErrors(t *testing.T) {
	now := time.Now()
	oneComment := func() *pgxmock.Rows {
		return pgxmock.NewRows(commentCols()).
			AddRow("a", "en", "p", nil, "u", "Ann", "", "top", nil, nil, nil, nil, now, now, nil)
	}
	for _, tc := range []struct {
		name    string
		arrange func(m pgxmock.PgxPoolIface)
	}{
		{"comments query", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnError(errDB)
		}},
		{"comment scan", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(
				pgxmock.NewRows(commentCols()).
					AddRow("a", "en", "p", nil, "u", nil, "", "top", nil, nil, nil, nil, now, now, nil))
		}},
		{"comment rows", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(oneComment().RowError(0, errDB))
		}},
		{"reactions query", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(oneComment())
			m.ExpectQuery("from reactions").WithArgs("u", pgxmock.AnyArg()).WillReturnError(errDB)
		}},
		{"reaction scan", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(oneComment())
			m.ExpectQuery("from reactions").WithArgs("u", pgxmock.AnyArg()).WillReturnRows(
				pgxmock.NewRows(reactionCols).AddRow("a", nil, 1, false))
		}},
		{"reaction rows", func(m pgxmock.PgxPoolIface) {
			m.ExpectQuery("from comments where lang").WithArgs("en", "p").WillReturnRows(oneComment())
			m.ExpectQuery("from reactions").WithArgs("u", pgxmock.AnyArg()).WillReturnRows(
				pgxmock.NewRows(reactionCols).AddRow("a", "👍", 1, false).RowError(0, errDB))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock(t)
			tc.arrange(mock)
			got, err := store.New(mock).ListByPage(context.Background(), "en", "p", "u")
			if err == nil || got != nil {
				t.Fatalf("got %+v err=%v, want nil and an error", got, err)
			}
		})
	}
}

func TestCreateCarriesAnchorAndFailsCleanly(t *testing.T) {
	now := time.Now()
	t.Run("anchor columns", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into comments").
			WithArgs("en", "p", ptrTo{}, "u", "Ann", "av", "hi",
				ptr("x"), ptr("a"), ptr("b"), ptr("s")).
			WillReturnRows(pgxmock.NewRows(commentCols()).AddRow(
				"c1", "en", "p", nil, "u", "Ann", "av", "hi", new("x"), new("a"), new("b"), new("s"), now, now, nil))
		got, err := store.New(mock).Create(context.Background(), &store.Comment{
			Lang: "en", Path: "p", AuthorSub: "u", AuthorName: "Ann", AuthorAvatar: "av", BodyMD: "hi",
			Anchor: &store.Anchor{Exact: "x", Prefix: "a", Suffix: "b", Section: "s"},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if got.Anchor == nil || got.Anchor.Section != "s" {
			t.Fatalf("anchor = %+v, want the stored anchor back", got.Anchor)
		}
		metExpectations(t, mock)
	})

	t.Run("database error is wrapped", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("insert into comments").WithArgs(
			"en", "p", ptrTo{}, "u", "Ann", "", "hi", ptrTo{}, ptrTo{}, ptrTo{}, ptrTo{}).WillReturnError(errDB)
		got, err := store.New(mock).Create(context.Background(), &store.Comment{
			Lang: "en", Path: "p", AuthorSub: "u", AuthorName: "Ann", BodyMD: "hi",
		})
		if !errors.Is(err, errDB) || got != nil {
			t.Fatalf("got %+v err=%v, want nil and a wrapped %v", got, err, errDB)
		}
	})
}

func TestGetByID(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	t.Run("found", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments where id").WithArgs("c1").WillReturnRows(
			pgxmock.NewRows(commentCols()).
				AddRow("c1", "en", "p", nil, "u", "Ann", "", "hi", nil, nil, nil, nil, now, now, &now))
		got, err := store.New(mock).GetByID(ctx, "c1")
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ID != "c1" || !got.Deleted {
			t.Fatalf("got %+v, want c1 flagged deleted from deleted_at", got)
		}
	})

	t.Run("missing is ErrNotFound", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments where id").WithArgs("nope").
			WillReturnRows(pgxmock.NewRows(commentCols()))
		if _, err := store.New(mock).GetByID(ctx, "nope"); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})

	t.Run("database error passes through", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("from comments where id").WithArgs("c1").WillReturnError(errDB)
		if _, err := store.New(mock).GetByID(ctx, "c1"); !errors.Is(err, errDB) || errors.Is(err, store.ErrNotFound) {
			t.Fatalf("err = %v, want %v and not ErrNotFound", err, errDB)
		}
	})
}

func TestUpdateBody(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		arrange func(m pgxmock.PgxPoolIface)
		wantErr error
	}{
		{"updated", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("update comments set body_md").WithArgs("new", "c1").
				WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		}, nil},
		{"deleted or missing", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("update comments set body_md").WithArgs("new", "c1").
				WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		}, store.ErrNotFound},
		{"database error", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("update comments set body_md").WithArgs("new", "c1").WillReturnError(errDB)
		}, errDB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock(t)
			tc.arrange(mock)
			if err := store.New(mock).UpdateBody(ctx, "c1", "new"); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			metExpectations(t, mock)
		})
	}
}

func TestSoftDelete(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		arrange func(m pgxmock.PgxPoolIface)
		wantErr error
	}{
		{"deleted", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("update comments set deleted_at").WithArgs("c1").
				WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		}, nil},
		{"database error", func(m pgxmock.PgxPoolIface) {
			m.ExpectExec("update comments set deleted_at").WithArgs("c1").WillReturnError(errDB)
		}, errDB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := newMock(t)
			tc.arrange(mock)
			if err := store.New(mock).SoftDelete(ctx, "c1"); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			metExpectations(t, mock)
		})
	}
}

func TestToggleReactionErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("insert error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into reactions").WithArgs("c1", "u1", "👍").WillReturnError(errDB)
		added, err := store.New(mock).ToggleReaction(ctx, "c1", "u1", "👍")
		if !errors.Is(err, errDB) || added {
			t.Fatalf("added=%v err=%v, want %v", added, err, errDB)
		}
	})

	t.Run("delete error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectExec("insert into reactions").WithArgs("c1", "u1", "👍").
			WillReturnResult(pgxmock.NewResult("INSERT", 0))
		mock.ExpectExec("delete from reactions").WithArgs("c1", "u1", "👍").WillReturnError(errDB)
		added, err := store.New(mock).ToggleReaction(ctx, "c1", "u1", "👍")
		if !errors.Is(err, errDB) || added {
			t.Fatalf("added=%v err=%v, want %v", added, err, errDB)
		}
	})
}

func TestCountRecentByAuthor(t *testing.T) {
	ctx := context.Background()
	since := time.Date(2026, 11, 4, 9, 50, 0, 0, time.UTC)

	t.Run("count", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("select count").WithArgs("u1", since).
			WillReturnRows(pgxmock.NewRows([]string{"count"}).AddRow(7))
		n, err := store.New(mock).CountRecentByAuthor(ctx, "u1", since)
		if err != nil || n != 7 {
			t.Fatalf("n=%d err=%v, want 7", n, err)
		}
		metExpectations(t, mock)
	})

	t.Run("database error", func(t *testing.T) {
		mock := newMock(t)
		mock.ExpectQuery("select count").WithArgs("u1", since).WillReturnError(errDB)
		n, err := store.New(mock).CountRecentByAuthor(ctx, "u1", since)
		if !errors.Is(err, errDB) || n != 0 {
			t.Fatalf("n=%d err=%v, want 0 and %v", n, err, errDB)
		}
	})
}
