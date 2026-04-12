package graph

// ============================================================
// INCISO 4 — Grafo extendido completo
// ============================================================
//
// Nodos:
//   Person:Actor        — name, tmdbId, born, died, bornIn, url, imdbId, bio, poster
//   Person:Director     — mismas propiedades
//   Person:Actor:Director — mismas propiedades (múltiples labels)
//   Movie               — title, tmdbId, released, imdbRating, movieId, year, imdbId,
//                         runtime, countries, imdbVotes, revenue, plot, poster,
//                         budget, languages, url
//   Genre               — name
//   User                — name, userId (integer)
//
// Relaciones:
//   (Person:Actor)-[:ACTED_IN {role: string}]->(Movie)
//   (Person:Director)-[:DIRECTED {role: string}]->(Movie)
//   (Movie)-[:IN_GENRE]->(Genre)
//   (User)-[:RATED {rating: 0-5, timestamp: integer}]->(Movie)

import (
	"context"
	"fmt"
	"log"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// PersonParams holds all fields for any Person node.
type PersonParams struct {
	Name    string
	TmdbId  int
	Born    string // ISO datetime string, e.g. "1964-09-02T00:00:00Z"
	Died    string // empty string = null / not set
	BornIn  string
	URL     string
	ImdbId  int
	Bio     string
	Poster  string
}

// MovieParams holds all fields for a Movie node (extended schema).
type MovieParams struct {
	Title       string
	TmdbId      int
	Released    string // ISO datetime string
	ImdbRating  float64
	MovieId     int
	Year        int
	ImdbId      int
	Runtime     int
	Countries   []string
	ImdbVotes   int
	Revenue     int
	Plot        string
	Poster      string
	Budget      int
	Languages   []string
	URL         string
}

// ------------------------------------------------------------------
// Create helpers for extended graph
// ------------------------------------------------------------------

// CreateActor creates a node with labels Person and Actor.
func CreateActor(ctx context.Context, driver neo4j.DriverWithContext, p PersonParams) error {
	return createPerson(ctx, driver, p, []string{"Person", "Actor"})
}

// CreateDirector creates a node with labels Person and Director.
func CreateDirector(ctx context.Context, driver neo4j.DriverWithContext, p PersonParams) error {
	return createPerson(ctx, driver, p, []string{"Person", "Director"})
}

// CreateActorDirector creates a node with labels Person, Actor, and Director.
func CreateActorDirector(ctx context.Context, driver neo4j.DriverWithContext, p PersonParams) error {
	return createPerson(ctx, driver, p, []string{"Person", "Actor", "Director"})
}

// createPerson is the internal implementation shared by the three helpers above.
// It uses dynamic label composition via apoc-style label string (supported in Neo4j 5).
func createPerson(ctx context.Context, driver neo4j.DriverWithContext, p PersonParams, labels []string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	// Build the label string for the MERGE clause, e.g. "Person:Actor:Director"
	labelStr := ""
	for i, l := range labels {
		if i > 0 {
			labelStr += ":"
		}
		labelStr += l
	}

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		// Use string interpolation for labels (safe — we control the label values).
		query := fmt.Sprintf(`
			MERGE (p:%s {tmdbId: $tmdbId})
			SET p.name   = $name,
			    p.born   = datetime($born),
			    p.bornIn = $bornIn,
			    p.url    = $url,
			    p.imdbId = $imdbId,
			    p.bio    = $bio,
			    p.poster = $poster
		`, labelStr)

		params := map[string]any{
			"tmdbId": p.TmdbId,
			"name":   p.Name,
			"born":   p.Born,
			"bornIn": p.BornIn,
			"url":    p.URL,
			"imdbId": p.ImdbId,
			"bio":    p.Bio,
			"poster": p.Poster,
		}

		// died is optional — only set if provided
		if p.Died != "" {
			query += `
			WITH p
			SET p.died = datetime($died)
			`
			params["died"] = p.Died
		}

		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("createPerson(%s labels=%v): %w", p.Name, labels, err)
	}
	log.Printf("  [+] Person(%s) created → tmdbId=%d  name=%s", labelStr, p.TmdbId, p.Name)
	return nil
}

// CreateExtendedMovie creates a Movie node with the full extended schema.
func CreateExtendedMovie(ctx context.Context, driver neo4j.DriverWithContext, m MovieParams) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MERGE (m:Movie {movieId: $movieId})
			SET m.title       = $title,
			    m.tmdbId      = $tmdbId,
			    m.released    = datetime($released),
			    m.imdbRating  = $imdbRating,
			    m.year        = $year,
			    m.imdbId      = $imdbId,
			    m.runtime     = $runtime,
			    m.countries   = $countries,
			    m.imdbVotes   = $imdbVotes,
			    m.revenue     = $revenue,
			    m.plot        = $plot,
			    m.poster      = $poster,
			    m.budget      = $budget,
			    m.languages   = $languages,
			    m.url         = $url
		`
		params := map[string]any{
			"movieId":    m.MovieId,
			"title":      m.Title,
			"tmdbId":     m.TmdbId,
			"released":   m.Released,
			"imdbRating": m.ImdbRating,
			"year":       m.Year,
			"imdbId":     m.ImdbId,
			"runtime":    m.Runtime,
			"countries":  m.Countries,
			"imdbVotes":  m.ImdbVotes,
			"revenue":    m.Revenue,
			"plot":       m.Plot,
			"poster":     m.Poster,
			"budget":     m.Budget,
			"languages":  m.Languages,
			"url":        m.URL,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateExtendedMovie(%s): %w", m.Title, err)
	}
	log.Printf("  [+] Movie(extended) → movieId=%d  title=%s  year=%d", m.MovieId, m.Title, m.Year)
	return nil
}

// CreateGenre creates a Genre node.
func CreateGenre(ctx context.Context, driver neo4j.DriverWithContext, name string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `MERGE (:Genre {name: $name})`
		_, err := tx.Run(ctx, query, map[string]any{"name": name})
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateGenre(%s): %w", name, err)
	}
	log.Printf("  [+] Genre created  → name=%s", name)
	return nil
}

// CreateExtendedUser creates a User node with an integer userId (extended schema).
func CreateExtendedUser(ctx context.Context, driver neo4j.DriverWithContext, userId int, name string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MERGE (u:User {userId: $userId})
			SET u.name = $name
		`
		_, err := tx.Run(ctx, query, map[string]any{"userId": userId, "name": name})
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateExtendedUser(%d): %w", userId, err)
	}
	log.Printf("  [+] User(ext) created → userId=%d  name=%s", userId, name)
	return nil
}

// ------------------------------------------------------------------
// Relationship helpers — extended graph
// ------------------------------------------------------------------

// CreateActedIn creates an ACTED_IN relationship between a Person:Actor and a Movie.
func CreateActedIn(ctx context.Context, driver neo4j.DriverWithContext, actorTmdbId, movieId int, role string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (a:Actor  {tmdbId:  $actorTmdbId})
			MATCH (m:Movie  {movieId: $movieId})
			MERGE (a)-[r:ACTED_IN]->(m)
			SET r.role = $role
		`
		params := map[string]any{
			"actorTmdbId": actorTmdbId,
			"movieId":     movieId,
			"role":        role,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateActedIn(actor=%d, movie=%d): %w", actorTmdbId, movieId, err)
	}
	log.Printf("  [+] ACTED_IN → actorTmdbId=%d  movieId=%d  role=%s", actorTmdbId, movieId, role)
	return nil
}

// CreateDirected creates a DIRECTED relationship between a Person:Director and a Movie.
func CreateDirected(ctx context.Context, driver neo4j.DriverWithContext, directorTmdbId, movieId int, role string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (d:Director {tmdbId:  $directorTmdbId})
			MATCH (m:Movie    {movieId: $movieId})
			MERGE (d)-[r:DIRECTED]->(m)
			SET r.role = $role
		`
		params := map[string]any{
			"directorTmdbId": directorTmdbId,
			"movieId":        movieId,
			"role":           role,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateDirected(director=%d, movie=%d): %w", directorTmdbId, movieId, err)
	}
	log.Printf("  [+] DIRECTED → directorTmdbId=%d  movieId=%d  role=%s", directorTmdbId, movieId, role)
	return nil
}

// CreateInGenre creates an IN_GENRE relationship between a Movie and a Genre.
func CreateInGenre(ctx context.Context, driver neo4j.DriverWithContext, movieId int, genreName string) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (m:Movie {movieId: $movieId})
			MATCH (g:Genre {name:    $genreName})
			MERGE (m)-[:IN_GENRE]->(g)
		`
		params := map[string]any{
			"movieId":   movieId,
			"genreName": genreName,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateInGenre(movie=%d, genre=%s): %w", movieId, genreName, err)
	}
	log.Printf("  [+] IN_GENRE → movieId=%d  genre=%s", movieId, genreName)
	return nil
}

// CreateExtendedRating creates a RATED relationship in the extended graph (userId is integer).
func CreateExtendedRating(ctx context.Context, driver neo4j.DriverWithContext, userId, movieId, rating, timestamp int) error {
	session := driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MATCH (u:User  {userId:  $userId})
			MATCH (m:Movie {movieId: $movieId})
			MERGE (u)-[r:RATED]->(m)
			SET r.rating    = $rating,
			    r.timestamp = $timestamp
		`
		params := map[string]any{
			"userId":    userId,
			"movieId":   movieId,
			"rating":    rating,
			"timestamp": timestamp,
		}
		_, err := tx.Run(ctx, query, params)
		return nil, err
	})
	if err != nil {
		return fmt.Errorf("CreateExtendedRating(user=%d, movie=%d): %w", userId, movieId, err)
	}
	log.Printf("  [+] RATED(ext) → userId=%d  movieId=%d  rating=%d", userId, movieId, rating)
	return nil
}
