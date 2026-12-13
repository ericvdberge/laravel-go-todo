package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func seedSearch(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	create(t, client, &models.Todo{Title: "Buy milk"})
	create(t, client, &models.Todo{Title: "Book dentist appointment"})
	create(t, client, &models.Todo{Title: "Change car oil", Completed: true})
}

// find gets the search page and returns the titles it found, best first.
func find(client *laraveltest.Client, query string) []string {
	var titles []string
	for _, todo := range client.Get("/search?" + query).AssertOK().Prop[[]models.Todo]("results.data") {
		titles = append(titles, todo.Title)
	}

	return titles
}

func TestTheSearchPageRendersEmpty(t *testing.T) {
	client := tests.New(t)

	client.Get("/search").
		AssertOK().
		AssertInertia("Search/Index").
		AssertProp("q", "").
		AssertProp("mode", "hybrid").
		AssertProp("results.data", []any{}).
		AssertProp("results.next_page_url", nil)
}

func TestSearchResultsArePagedForInfiniteScroll(t *testing.T) {
	client := tests.New(t)
	for i := 1; i <= 25; i++ {
		create(t, client, &models.Todo{Title: fmt.Sprintf("errand %d", i)})
	}

	next := client.Get("/search?q=errand&mode=text").AssertOK().
		AssertProp("notices", []string{}).
		Prop[string]("results.next_page_url")
	if got := len(find(client, "q=errand&mode=text")); got != 20 {
		t.Fatalf("the first page holds %d results, want 20", got)
	}

	page, err := url.Parse(next)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(page.RequestURI()).AssertOK().
		AssertProp("results.next_page_url", nil).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("results.data", 5).Etc()
		})
}

func TestTextSearchMatchesPartOfTheTitle(t *testing.T) {
	client := tests.New(t)
	seedSearch(t, client)

	client.Get("/search?q=MIL&mode=text").AssertProp("mode", "text").AssertProp("notices", []string{})
	if got := find(client, "q=MIL&mode=text"); len(got) != 1 || got[0] != "Buy milk" {
		t.Errorf("text search for MIL found %v, want [Buy milk]", got)
	}
}

func TestAnUnknownModeFallsBackToHybrid(t *testing.T) {
	client := tests.New(t)

	client.Get("/search?q=milk&mode=psychic").AssertOK().AssertProp("mode", "hybrid")
}

func TestSavingATodoStoresItsEmbedding(t *testing.T) {
	if !tests.OnPostgres() {
		t.Skip("embeddings are stored on PostgreSQL with pgvector: set TEST_DATABASE_URL")
	}
	client := tests.New(t)
	todo := &models.Todo{Title: "Buy milk"}
	create(t, client, todo)

	client.AssertDatabaseMissing("todos", map[string]any{"id": todo.ID, "embedding": nil})

	// Through the web form too, and again when the title changes.
	client.From("/").Post("/todos", url.Values{"title": {"Call mom"}}).AssertRedirect("/")
	client.AssertDatabaseMissing("todos", map[string]any{"title": "Call mom", "embedding": nil})
}

func TestSemanticSearchFindsTodosByMeaning(t *testing.T) {
	if !tests.OnPostgres() {
		t.Skip("semantic search needs PostgreSQL with pgvector: set TEST_DATABASE_URL")
	}
	client := tests.New(t)
	seedSearch(t, client)

	client.Get("/search?q=groceries&mode=semantic").AssertProp("notices", []string{})
	if got := find(client, "q=groceries&mode=semantic"); len(got) != 1 || got[0] != "Buy milk" {
		t.Errorf("semantic search for groceries found %v, want [Buy milk]", got)
	}

	// A text search can't: no title contains "groceries".
	if got := find(client, "q=groceries&mode=text"); len(got) != 0 {
		t.Errorf("text search for groceries found %v, want nothing", got)
	}
}

func TestHybridSearchFindsWordsAndMeaning(t *testing.T) {
	if !tests.OnPostgres() {
		t.Skip("hybrid search needs PostgreSQL with pgvector: set TEST_DATABASE_URL")
	}
	client := tests.New(t)
	seedSearch(t, client)
	create(t, client, &models.Todo{Title: "Phone mechanic"})

	// "car" is in one title, and means the same as "mechanic" in another.
	client.Get("/search?q=car").AssertProp("notices", []string{})
	if got := find(client, "q=car"); len(got) != 2 || got[0] != "Change car oil" {
		t.Errorf("hybrid search for car found %v, want [Change car oil, Phone mechanic]", got)
	}
}

func TestSemanticSearchFallsBackToTextWithoutPgvector(t *testing.T) {
	if tests.OnPostgres() {
		t.Skip("SQLite only: PostgreSQL has pgvector")
	}
	client := tests.New(t)
	seedSearch(t, client)

	if got := find(client, "q=milk&mode=semantic"); len(got) != 1 || got[0] != "Buy milk" {
		t.Errorf("fallback search for milk found %v, want [Buy milk]", got)
	}
	if notices := client.Get("/search?q=milk&mode=semantic").Prop[[]string]("notices"); len(notices) != 1 {
		t.Errorf("got notices %v, want one that semantic search is unavailable", notices)
	}
}
